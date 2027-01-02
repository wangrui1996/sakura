package account

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	delivery "sakura/server/internal/mail"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
	"strings"
)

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
		if c.Mail.Verify && b.Email == "" {
			return nil, p.Bad("请先关闭注册邮箱验证和密码找回")
		}
		c.Email = b.Email
		if b.MFA || action == "verify" {
			if _, err := c.VerificationSender(); err != nil {
				return nil, err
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
	return true, c.Save(r)
}

func mailSubject(c delivery.Settings, b changeRequest, addr string) string {
	data, _ := json.Marshal(b.Mail)
	return fmt.Sprintf("%d:%s:%x", c.Revision, addr, sha256.Sum256(append(data, b.SMTPPassword...)))
}
