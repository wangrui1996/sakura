package account

import (
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
)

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
		return true, s.deliver(r, s.smtp, mailCode{b.Purpose, addr, addr, action}, true)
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
