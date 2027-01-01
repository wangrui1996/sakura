package account

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	delivery "sakura/server/internal/mail"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
	"strings"
)

func passwordMatches(password string) bool {
	key := os.Getenv("ADMIN_TOKEN")
	a, b := sha256.Sum256([]byte(password)), sha256.Sum256([]byte(key))
	return key != "" && subtle.ConstantTimeCompare(a[:], b[:]) == 1
}
func (s *service) registerAdmin(a p.API) {
	a.Route("POST /api/v1/auth/admin-code", false, s.complete)
	a.Admin("GET", "security", func(r p.Request) (any, error) { return delivery.Read(r) })
	a.Admin("POST", "security/{action}", s.change)
}
func (s *service) dispatch(r p.Request, c delivery.Settings, purpose, subject, addr string) error {
	if e := v.Limit(r, "console:"+purpose, 60, 1); e != nil {
		return e
	}
	sender, e := c.Sender()
	if e != nil {
		return e
	}
	code, e := v.Digits(6)
	if e != nil {
		return e
	}
	if e = sender.Send(addr, purpose, code); e != nil {
		return p.Bad("发送失败，请检查 SMTP 配置、证书及收件地址")
	}
	return s.codes.Put(r, purpose, subject, code, 5, 300)
}
func subject(c delivery.Settings, ticket string) string {
	return fmt.Sprintf("%d:%s:%s", c.Revision, c.Email, ticket)
}
func (s *service) adminLogin(r p.Request, password string) (any, error) {
	if !passwordMatches(password) {
		return nil, p.Failure{Status: 401, Msg: "用户名、邮箱或密码错误"}
	}
	c, e := delivery.Read(r)
	if e != nil {
		return nil, e
	}
	if !c.MFA {
		return issueAdmin(r, c)
	}
	ticket := rand.Text()
	e = s.dispatch(r, c, "管理员登录", subject(c, ticket), c.Email)
	return map[string]string{"challenge": ticket}, e
}
func (s *service) complete(r p.Request) (any, error) {
	var b struct{ Challenge, Code string }
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if e := v.Limit(r, "login-code:"+s.ip(r.Request), 60, 20); e != nil {
		return nil, e
	}
	c, e := delivery.Read(r)
	if e != nil {
		return nil, e
	}
	if !c.MFA || b.Challenge == "" {
		return nil, p.Bad("请重新登录")
	}
	if e = s.codes.Check(r, "管理员登录", subject(c, b.Challenge), b.Code); e != nil {
		return nil, e
	}
	return issueAdmin(r, c)
}
func issueAdmin(r p.Request, c delivery.Settings) (any, error) {
	session := p.NewSession(true)
	var scope string
	e := r.Tx(func(tx *sql.Tx) error {
		if err := p.LockLogin(r.Context(), tx, 0); err != nil {
			return err
		}
		err := tx.QueryRowContext(r.Context(), `insert into admin_sessions(token_hash,expires_at)
 select $1,now()+make_interval(secs=>$3) from (select revision from console_settings where revision=$2 for share) c
 on conflict ((true)) do update set token_hash=excluded.token_hash,expires_at=excluded.expires_at,scope=excluded.scope returning scope::text`, session.Hash, c.Revision, session.Seconds).Scan(&scope)
		if err == sql.ErrNoRows {
			return p.Conflict("配置已修改，请重新登录")
		}
		return err
	})
	if e != nil {
		return nil, e
	}
	r.StartSession(session)
	return map[string]any{"user": p.User{Name: "admin", Role: "admin", Scope: scope}}, nil
}

type changeRequest struct {
	Password, SMTPPassword, Recipient, Email, Code string
	Mail                                           delivery.Config
	MFA                                            bool
	Revision                                       int64
}

func (s *service) change(r p.Request) (any, error) {
	var b changeRequest
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if e := v.Limit(r, "security:"+s.ip(r.Request), 60, 15); e != nil {
		return nil, e
	}
	if !passwordMatches(b.Password) {
		return nil, p.Bad("管理员密码错误")
	}
	c, e := delivery.Read(r)
	if e != nil {
		return nil, e
	}
	if c.Revision != b.Revision {
		return nil, p.Conflict("配置已更新，请刷新")
	}
	action := r.PathValue("action")
	switch action {
	case "mail", "test":
		if c.MFA && !b.Mail.Enabled {
			return nil, p.Bad("请先关闭登录邮箱验证")
		}
		c.SetPassword(b.SMTPPassword)
		c.Mail = b.Mail
		if !c.Mail.Enabled {
			c.Mail.Verify = false
		}
		if c.Mail.Enabled || action == "test" {
			if _, e = c.Sender(); e != nil {
				return nil, e
			}
		}
		if action == "test" {
			addr, e := email(b.Recipient)
			if e != nil {
				return nil, e
			}
			return true, s.dispatch(r, c, "邮件测试", mailSubject(c, b, addr), addr)
		}
		if c.MFA {
			if e = s.codes.Check(r, "邮件测试", mailSubject(c, b, c.Email), b.Code); e != nil {
				return nil, e
			}
		}
	case "account", "verify":
		if strings.TrimSpace(b.Email) != "" {
			b.Email, e = email(b.Email)
			if e != nil {
				return nil, e
			}
		}
		if c.MFA && c.Email != b.Email {
			return nil, p.Bad("请先关闭验证，再更换管理员邮箱")
		}
		c.Email = b.Email
		if b.MFA || action == "verify" {
			if !c.Mail.Enabled || c.Email == "" {
				return nil, p.Bad("请先配置邮件服务和管理员邮箱")
			}
			if action == "verify" {
				return true, s.dispatch(r, c, "启用邮箱验证", subject(c, "setup"), c.Email)
			}
			if !c.MFA {
				if e = s.codes.Check(r, "启用邮箱验证", subject(c, "setup"), b.Code); e != nil {
					return nil, e
				}
			}
		}
		c.MFA = b.MFA
	default:
		return nil, p.Bad("无效操作")
	}
	data, _ := json.Marshal(c.Mail)
	return true, r.Tx(func(tx *sql.Tx) error {
		res, e := tx.ExecContext(r.Context(), `update console_settings set email=$1,mfa=$2,smtp=$3,secret=$4,revision=revision+1 where revision=$5`, c.Email, c.MFA, data, c.Secret, c.Revision)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return p.Conflict("请刷新配置")
		}
		_, e = tx.ExecContext(r.Context(), "delete from admin_sessions where token_hash<>$1", r.SessionHash)
		return e
	})
}
func mailSubject(c delivery.Settings, b changeRequest, addr string) string {
	data, _ := json.Marshal(b.Mail)
	return fmt.Sprintf("%d:%s:%x", c.Revision, addr, sha256.Sum256(append(data, b.SMTPPassword...)))
}
