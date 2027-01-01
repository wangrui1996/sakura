package account

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"

	"log"
	"net"
	"net/http"
	"net/mail"
	"os"
	"regexp"
	"sakura/server/internal/captcha"
	delivery "sakura/server/internal/mail"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"

	"strings"
	"time"
)

type options struct {
	Verify bool `json:"register_email_verify"`
}
type sender interface {
	Send(string, string, string) error
}
type service struct {
	options
	codes   v.Store
	smtp    sender
	trusted []*net.IPNet
	slots   chan struct{}
}

func load() (*service, error) {
	s := &service{slots: make(chan struct{}, 12)}
	for _, cidr := range strings.Split(os.Getenv("TRUSTED_PROXY_CIDRS"), ",") {
		if strings.TrimSpace(cidr) == "" {
			continue
		}
		_, block, e := net.ParseCIDR(strings.TrimSpace(cidr))
		if e != nil {
			return nil, e
		}
		s.trusted = append(s.trusted, block)
	}
	store, e := v.NewStore()
	if e != nil {
		return nil, e
	}
	s.codes = store
	return s, nil
}
func (s *service) ip(r *http.Request) string {
	ip, _, e := net.SplitHostPort(r.RemoteAddr)
	if e != nil {
		ip = r.RemoteAddr
	}
	chain := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for i := len(chain) - 1; i >= 0; i-- {
		trusted := false
		for _, b := range s.trusted {
			if b.Contains(net.ParseIP(ip)) {
				trusted = true
				break
			}
		}
		if !trusted {
			break
		}
		next := net.ParseIP(strings.TrimSpace(chain[i]))
		if next == nil {
			break
		}
		ip = next.String()
	}
	return ip
}

var domain = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

func email(raw string) (string, error) {
	invalid := p.Bad("请输入有效邮箱，例如 123456@qq.com")
	addr := strings.TrimSpace(raw)
	if len(addr) > 254 || strings.ContainsAny(addr, "\"<> \t\r\n") {
		return "", invalid
	}
	for _, c := range addr {
		if c > 127 {
			return "", invalid
		}
	}
	addr = strings.ToLower(addr)
	a, e := mail.ParseAddress(addr)
	local, host, _ := strings.Cut(addr, "@")
	if e != nil || a.Address != addr || len(local) > 64 || !strings.Contains(host, ".") {
		return "", invalid
	}
	for _, part := range strings.Split(host, ".") {
		if !domain.MatchString(part) {
			return "", invalid
		}
	}
	return addr, nil
}
func (s *service) image(r p.Request) (any, error) {
	if e := v.Limit(r, "img:"+s.ip(r.Request), 60, 40); e != nil {
		return nil, e
	}
	var id [16]byte
	if _, e := rand.Read(id[:]); e != nil {
		return nil, e
	}
	key := hex.EncodeToString(id[:])
	code, e := v.Digits(4)
	if e != nil {
		return nil, e
	}
	if e = s.codes.Put(r, "image", key, code, 1, 120); e != nil {
		return nil, e
	}
	return map[string]string{"captcha_id": key, "image": captcha.Image(code)}, nil
}

type Proof struct {
	ID     string `json:"captcha_id"`
	Answer string `json:"captcha_answer"`
}

func (s *service) checkImage(r p.Request, b Proof) error {
	return s.codes.Check(r, "image", b.ID, b.Answer)
}

type sendRequest struct {
	Proof
	Email   string `json:"email"`
	Purpose string `json:"purpose"`
}

func (s *service) send(private bool) p.Handler {
	return func(r p.Request) (any, error) {
		var b sendRequest
		if e := r.Decode(&b); e != nil {
			return nil, e
		}
		action := ""
		switch {
		case private && s.smtp != nil && !r.User.Verified:
			b.Purpose = "verify"
			b.Email = r.User.Email
			action = "验证邮箱"
		case !private && b.Purpose == "register" && s.Verify:
			action = "注册"
		case !private && b.Purpose == "reset" && s.Verify:
			action = "重置密码"
		default:
			return nil, p.Bad("该验证方式不可用")
		}
		addr, e := email(b.Email)
		if e != nil {
			return nil, e
		}
		if e = s.checkImage(r, b.Proof); e != nil {
			return nil, e
		}
		if e = v.Limit(r, "send:"+s.ip(r.Request), 3600, 30); e != nil {
			return nil, e
		}
		if e = v.Limit(r, "cool:"+addr, 60, 1); e != nil {
			return nil, e
		}
		if e = v.Limit(r, "mail:"+addr, 3600, 8); e != nil {
			return nil, e
		}
		var allowed bool
		switch b.Purpose {
		case "register":
			e = r.DB.QueryRowContext(r.Context(), "select not exists(select 1 from users where email=$1)", addr).Scan(&allowed)
		case "reset":
			e = r.DB.QueryRowContext(r.Context(), "select exists(select 1 from users where email=$1 and email_verified)", addr).Scan(&allowed)
		case "verify":
			allowed = true
		}
		if e != nil {
			return nil, e
		}
		if !allowed {
			return true, nil
		}
		select {
		case s.slots <- struct{}{}:
		default:
			return nil, p.Failure{Status: 503, Msg: "邮件服务繁忙，请稍后再试"}
		}
		code, e := v.Digits(6)
		if e == nil {
			e = s.codes.Put(r, b.Purpose, addr, code, 5, 300)
		}
		if e != nil {
			<-s.slots
			return nil, e
		}
		// SMTP latency must not expose whether a reset address exists.
		go func() {
			defer func() { <-s.slots }()
			if err := s.smtp.Send(addr, action, code); err != nil {
				log.Printf("SMTP delivery failed (%s): %v", b.Purpose, err)
			}
		}()
		return true, nil
	}
}
func (s *service) confirm(r p.Request) (any, error) {
	if s.smtp == nil || r.User.Verified {
		return nil, p.Bad("无需验证")
	}
	var b struct {
		Code string `json:"email_code"`
	}
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if e := s.codes.Check(r, "verify", r.User.Email, b.Code); e != nil {
		return nil, e
	}
	_, e := r.DB.ExecContext(r.Context(), "update users set email_verified=true where id=$1 and email=$2", r.User.ID, r.User.Email)
	return true, e
}
func (s *service) reset(r p.Request) (any, error) {
	if !s.Verify {
		return nil, p.Bad("暂未启用密码找回")
	}
	var b struct {
		Email    string `json:"email"`
		Code     string `json:"email_code"`
		Password string `json:"password"`
	}
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	addr, e := email(b.Email)
	if e != nil {
		return nil, e
	}
	if e = passwordOK(b.Password); e != nil {
		return nil, e
	}
	if e = v.Limit(r, "reset:"+s.ip(r.Request), 600, 40); e != nil {
		return nil, e
	}
	if e = s.codes.Check(r, "reset", addr, b.Code); e != nil {
		return nil, e
	}
	hash, e := passwordHash(b.Password)
	if e != nil {
		return nil, e
	}
	return true, r.Tx(func(tx *sql.Tx) error {
		var id int64
		if e := tx.QueryRowContext(r.Context(), "select id from users where email=$1 and email_verified", addr).Scan(&id); e != nil {
			return e
		}
		if e := p.LockLogin(r.Context(), tx, id); e != nil {
			return e
		}
		if e := tx.QueryRowContext(r.Context(), "update users set password_hash=$1 where email=$2 and email_verified and id=$3 returning id", hash, addr, id).Scan(&id); e != nil {
			return e
		}
		_, e := tx.ExecContext(r.Context(), "delete from user_sessions where user_id=$1", id)
		return e
	})
}
func cleanup(ctx context.Context, db *sql.DB) {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		for _, q := range []string{"delete from exam_claims c where not exists(select from user_sessions s where s.scope=c.scope and s.expires_at>now())", "delete from admin_sessions where expires_at<=now()", "delete from auth_challenges where expires_at<=now()", "delete from auth_limits where expires_at<=now()"} {
			if _, e := db.ExecContext(ctx, q); e != nil {
				if ctx.Err() != nil {
					return
				}
				log.Print("auth cleanup failed")
			}
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}

// Each request gets a snapshot. Existing sends finish with their original settings.
func (s *service) configured(fn func(*service) p.Handler) p.Handler {
	return func(r p.Request) (any, error) {
		cfg, e := delivery.Read(r)
		if e != nil {
			return nil, e
		}
		local := *s
		local.Verify = cfg.Mail.Enabled && cfg.Mail.Verify
		if local.Verify && r.URL.Path != "/api/v1/auth/config" {
			local.smtp, e = cfg.Sender()
			if e != nil {
				return nil, e
			}
		}
		return fn(&local)(r)
	}
}
