package account

import (
	"database/sql"
	"golang.org/x/crypto/bcrypt"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
)

func passwordOK(password string) error {
	if len(password) < 8 || len(password) > 72 {
		return p.Bad("密码长度需为 8–72 字节")
	}
	return nil
}

func passwordHash(password string) (string, error) {
	hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), e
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
