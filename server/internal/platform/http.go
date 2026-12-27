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
	Email    string `json:"email"`
	Verified bool   `json:"email_verified"`
	ID       int64  `json:"id"`
	Name     string `json:"login_name"`
	Level    string `json:"target_level"`
}
type Request struct {
	*http.Request
	DB   *sql.DB
	User User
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

func (e Failure) Error() string { return e.Msg }
func Bad(msg string) error      { return Failure{400, msg} }
func Conflict(msg string) error { return Failure{409, msg} }
func TokenHash(r *http.Request) []byte {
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
	a.Mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		req := Request{Request: r, DB: a.DB}
		var err error
		var out any
		if private {
			err = a.DB.QueryRowContext(r.Context(), `select u.id,u.login_name,u.target_level,u.email,u.email_verified from users u join user_sessions s on u.id=s.user_id where s.token_hash=$1 and s.expires_at>now()`, TokenHash(r)).Scan(&req.User.ID, &req.User.Name, &req.User.Level, &req.User.Email, &req.User.Verified)
			if errors.Is(err, sql.ErrNoRows) {
				err = Failure{401, "请先登录"}
			}
		}
		if err == nil {
			out, err = h(req)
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
			out = map[string]string{"error": message}
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(out)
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
// 公共接口不强制登录；无效或过期 Token 不影响公开资源的读取。
func (r Request) CatalogLevel() (string, error) {
	if level := r.URL.Query().Get("level"); level != "" {
		if !Level(level) {
			return "", Bad("无效等级")
		}
		return level, nil
	}
	if hash := TokenHash(r.Request); hash != nil {
		var level string
		err := r.DB.QueryRowContext(r.Context(), `select u.target_level,u.email,u.email_verified from users u
            join user_sessions s on s.user_id=u.id where s.token_hash=$1 and s.expires_at>now()`, hash).Scan(&level)
		if err == nil {
			return level, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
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
	tx, e := r.DB.BeginTx(r.Context(), nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = fn(tx); e != nil {
		return e
	}
	return tx.Commit()
}
