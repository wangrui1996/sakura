package platform

import (
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"strings"
	"time"
)

const SessionCookie = "sakura_session"
const SessionPath = "/api/v1/"

type Session struct {
	value   string
	Hash    []byte
	Seconds int
}

func sessionHash(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	if strings.HasPrefix(value, "adm_") {
		return AdminHash(sum[:])
	}
	return sum[:]
}

func NewSession(admin bool) Session {
	value := "usr_" + rand.Text()
	ttl := 30 * 24 * time.Hour
	if admin {
		value = "adm_" + value
		ttl = 12 * time.Hour
	}
	return Session{value, sessionHash(value), int(ttl.Seconds())}
}

// The browser supplies Origin on POST even when TLS terminates at the outer proxy.
func (r Request) setSession(value string, seconds int) {
	secure := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" || strings.HasPrefix(r.Header.Get("Origin"), "https://")
	http.SetCookie(r.writer, &http.Cookie{Name: SessionCookie, Value: value, Path: SessionPath, MaxAge: seconds, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
}

func (r Request) StartSession(s Session) {
	ttl := s.Seconds
	if strings.HasPrefix(s.value, "usr_") {
		ttl = 90 * 86400
	}
	r.setSession(s.value, ttl)
}
func (r Request) ClearSession() { r.setSession("", -1) }

// Cookie routes require a non-simple header on every mutation, including login.
// No cross-origin preflight is allowed. Machine imports use independent authorization.
func checkBrowser(r *http.Request) error {
	if r.Method == "GET" || r.Method == "HEAD" {
		return nil
	}
	site := r.Header.Get("Sec-Fetch-Site")
	if r.Header.Get("X-Sakura-Request") != "1" || (site != "" && site != "same-origin") {
		return Failure{http.StatusForbidden, "请从本站发起请求"}
	}
	return nil
}

func (r *Request) identify(private bool) error {
	if err := checkBrowser(r.Request); err != nil {
		return err
	}
	c, e := r.Cookie(SessionCookie)
	if e == nil && c.Value != "" {
		r.SessionHash = sessionHash(c.Value)
		if strings.HasPrefix(c.Value, "adm_") {
			var scope string
			if e = r.DB.QueryRowContext(r.Context(), "select coalesce((select scope::text from admin_sessions where token_hash=$1 and expires_at>now()),'')", r.SessionHash).Scan(&scope); e != nil {
				return e
			}
			if scope != "" {

				r.User = User{Name: "admin", Role: "admin", Scope: scope}
			}
		} else if strings.HasPrefix(c.Value, "usr_") {
			if e = r.loadUser(r.SessionHash); e != nil {
				return e
			}
		}
	}
	if r.User.Role == "" && r.Header.Get("X-Session-Scope") != "" {
		timedOut := e == http.ErrNoCookie
		// Only query expired records on a failed identity check. A token
		// displaced by a newer login is no longer present in the table.
		if !timedOut && len(r.SessionHash) > 0 {
			const query = `select exists(select from user_sessions where token_hash=$1 and expires_at<=now())
                or exists(select from admin_sessions where token_hash=$1 and expires_at<=now())`
			if err := r.DB.QueryRowContext(r.Context(), query, r.SessionHash).Scan(&timedOut); err != nil {
				return err
			}
		}
		if timedOut {
			return BusinessError(401, "SESSION_EXPIRED", "登录已过期，请重新登录")
		}
	}
	if expected := r.Header.Get("X-Session-Scope"); expected != "" && expected != r.User.Scope {
		return SessionReplaced()
	}
	if private && r.User.Role == "admin" {
		return Failure{403, "请使用学习账号"}
	}
	if private && r.User.ID == 0 {
		return Failure{401, "请先登录"}
	}
	return nil
}
