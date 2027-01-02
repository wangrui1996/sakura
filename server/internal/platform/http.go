package platform

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type User struct {
	Scope    string `json:"session_scope,omitempty"`
	Role     string `json:"role"`
	Member   bool   `json:"is_member"`
	Email    string `json:"email"`
	Verified bool   `json:"email_verified"`
	ID       int64  `json:"id"`
	Name     string `json:"login_name"`
	Level    string `json:"target_level"`
}
type Request struct {
	*http.Request
	DB          Database
	User        User
	writer      http.ResponseWriter
	SessionHash []byte
}
type Handler func(Request) (any, error)
type API struct {
	Mux *http.ServeMux
	DB  *sql.DB
}
type Failure struct {
	Status int
	Msg    string
}

type CodedFailure struct {
	Failure
	Code string
}

func (e CodedFailure) Unwrap() error { return e.Failure }

func (e Failure) Error() string { return e.Msg }
func Bad(msg string) error      { return Failure{400, msg} }
func Conflict(msg string) error { return Failure{409, msg} }
func ImportTokenHash(r *http.Request) []byte {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		return nil
	}
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
func (a API) Route(pattern string, private bool, h Handler) {
	a.RouteLimit(pattern, private, 64<<10, h)
}

func (a API) RouteLimit(pattern string, private bool, limit int64, h Handler) {
	a.Authorized(pattern, limit, func(r *Request) error { return r.identify(private) }, h)
}

// Authorized shares body limits, request decoding and error handling between
// independent authentication schemes. The handler only sees authorized requests.
func (a API) Authorized(pattern string, limit int64, check func(*Request) error, h Handler) {

	a.Mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		r, report := Measure(r, pattern)
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		req := Request{Request: r, DB: a.DB, writer: w}
		var err error
		var out any
		err = check(&req)

		if err == nil {
			out, err = a.dispatch(req, h)
		}
		status := 200
		if err != nil {
			status = 500
			message := "服务暂时不可用"
			var large *http.MaxBytesError
			var f Failure
			var pg *pgconn.PgError
			switch {
			case errors.As(err, &large):
				status, message = 413, "请求体过大"
			case errors.As(err, &f):
				status, message = f.Status, f.Msg
			case errors.Is(err, sql.ErrNoRows):
				status, message = 404, "记录不存在"
			case errors.As(err, &pg) && pg.Code == "23505":
				status, message = 409, "记录已存在"
			default:
				log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
			}
			out = problem(err, status, message)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		report(w, status)
		writeJSON(w, r, status, out)
	})
}
func (r Request) Decode(v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return Bad("JSON 参数无效")
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return Bad("只允许一个 JSON 对象")
	}
	return nil
}
func (r Request) ID(key string) (int64, error) {
	n, e := strconv.ParseInt(r.PathValue(key), 10, 64)
	if e != nil || n <= 0 {
		return 0, Bad("无效 ID")
	}
	return n, nil
}
func Level(s string) bool { return len(s) == 2 && s[0] == 'N' && s[1] >= '1' && s[1] <= '5' }

// CatalogLevel 公共题库优先使用显式等级；未指定时使用有效登录账号的目标等级，游客默认 N3。
// 公共接口不强制登录；无效或过期会话 不影响公开资源的读取。
func (r Request) CatalogLevel() (string, error) {
	if level := r.URL.Query().Get("level"); level != "" {
		if !Level(level) {
			return "", Bad("无效等级")
		}
		return level, nil
	}
	if r.User.Level != "" {
		return r.User.Level, nil
	}
	return "N3", nil
}

type Queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func Object(ctx context.Context, q Queryer, query string, args ...any) (json.RawMessage, error) {
	var b json.RawMessage
	e := q.QueryRowContext(ctx, query, args...).Scan(&b)
	return b, e
}
func (r Request) List(query string, args ...any) (json.RawMessage, error) {
	return Object(r.Context(), r.DB, fmt.Sprintf("select coalesce(json_agg(row_to_json(x)),'[]') from (%s) x", query), args...)
}
func (r Request) Tx(fn func(*sql.Tx) error) error {
	return WithTx(r.Context(), r.DB, nil, fn)
}

// WithTx runs a transaction on the caller's database or login-guarded connection.
func WithTx(ctx context.Context, db Database, opts *sql.TxOptions, fn func(*sql.Tx) error) error {
	tx, e := db.BeginTx(ctx, opts)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = fn(tx); e != nil {
		return e
	}
	return tx.Commit()
}

func (r *Request) loadUser(hash []byte) error {
	u := &r.User
	var renew, touch bool
	e := r.DB.QueryRowContext(r.Context(), `select s.scope::text,(u.last_active_at is null or u.last_active_at<now()-interval '60 seconds'),(s.expires_at<now()+interval '7 days' and s.expires_at<s.absolute_expiry),u.id,u.login_name,u.target_level,u.email,u.email_verified,coalesce(u.membership_expires_at>now(),false) from users u join user_sessions s on u.id=s.user_id where s.token_hash=$1 and s.expires_at>now()`, hash).Scan(&u.Scope, &touch, &renew, &u.ID, &u.Name, &u.Level, &u.Email, &u.Verified, &u.Member)
	if errors.Is(e, sql.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	u.Role = "user"
	// Identity checks, background reads and heartbeats do not extend a login.
	if r.Header.Get("X-Session-Scope") != u.Scope || r.Header.Get("X-Sakura-Activity") != "1" ||
		strings.HasPrefix(r.URL.Path, "/api/v1/auth/") || r.URL.Path == "/api/v1/bootstrap" ||
		(r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/session")) {
		return nil
	}
	if renew {
		_, e = r.DB.ExecContext(r.Context(), `update user_sessions set expires_at=least(absolute_expiry,now()+interval '30 days')
 where token_hash=$1 and expires_at>now() and expires_at<now()+interval '7 days'`, hash)
		if e != nil {
			return e
		}
	}
	if !touch {
		return nil
	}
	_, e = r.DB.ExecContext(r.Context(), `update users set last_active_at=now() where id=$1 and (last_active_at is null or last_active_at<now()-interval '60 seconds') and exists(select from user_sessions where token_hash=$2 and expires_at>now())`, u.ID, hash)
	return e
}

func (a API) Identify(r *Request) error { return r.identify(false) }

func (r Request) RateLimited(seconds int) error {
	if r.writer != nil {
		r.writer.Header().Set("Retry-After", strconv.Itoa(seconds))
	}
	return Failure{429, "请求过于频繁，请稍后再试"}
}
