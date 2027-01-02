package account

import (
	delivery "sakura/server/internal/mail"
	p "sakura/server/internal/platform"
)

func logout(r p.Request) (any, error) {
	var e error
	switch r.User.Role {
	case "admin":
		_, e = r.DB.ExecContext(r.Context(), "delete from admin_sessions where token_hash=$1", r.SessionHash)
	case "user":
		_, e = r.DB.ExecContext(r.Context(), "delete from user_sessions where token_hash=$1", r.SessionHash)
	}
	if e == nil {
		r.ClearSession()
	}
	return true, e
}

func targetLevel(r p.Request) (any, error) {
	var b struct {
		Level string `json:"target_level"`
	}
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if !p.Level(b.Level) {
		return nil, p.Bad("请选择 N1 至 N5")
	}
	_, e := r.DB.ExecContext(r.Context(), "update users set target_level=$1 where id=$2", b.Level, r.User.ID)
	r.User.Level = b.Level
	return r.User, e
}

func authConfig(r p.Request) (any, error) {
	cfg, err := delivery.Read(r)
	if err != nil {
		return nil, err
	}
	if cfg.Mail.Verify {
		if _, err := cfg.VerificationSender(); err != nil {
			return nil, err
		}
	}
	return options{Verify: cfg.Mail.Verify}, nil
}
