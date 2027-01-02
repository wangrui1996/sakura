package account

import (
	"database/sql"
	"errors"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
	"strings"
)

func (s *service) signup(r p.Request) (any, error) {
	var b registration
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	b.Name = strings.TrimSpace(b.Name)
	if strings.EqualFold(b.Name, "admin") {
		return nil, p.Bad("管理员账号为保留名称")
	}
	if strings.Contains(b.Name, "@") {
		return nil, p.Bad("用户名不能包含 @，请在邮箱栏填写邮箱")
	}
	if len(b.Name) < 1 || len(b.Name) > 80 || passwordOK(b.Password) != nil || !p.Level(b.Level) {
		return nil, p.Bad("请输入用户名、8 至 72 字节密码和有效等级")
	}
	addr, e := email(b.Email)
	if e != nil {
		return nil, e
	}
	if e = v.Limit(r, "register:"+s.ip(r.Request), 600, 30); e != nil {
		return nil, e
	}
	if s.Verify {
		e = s.codes.Check(r, "register", addr, b.Code)
	} else {
		e = s.checkImage(r, b.Proof)
	}
	if e != nil {
		return nil, e
	}
	hash, e := passwordHash(b.Password)
	if e != nil {
		return nil, e
	}
	u := p.User{Name: b.Name, Level: b.Level, Email: addr, Verified: s.Verify}
	return issueUser(r, 0, func(tx *sql.Tx) (p.User, error) {
		err := tx.QueryRowContext(r.Context(), "insert into users(login_name,password_hash,target_level,email,email_verified) values ($1,$2,$3,$4,$5) on conflict do nothing returning id", u.Name, hash, u.Level, u.Email, u.Verified).Scan(&u.ID)
		if errors.Is(err, sql.ErrNoRows) {
			return u, p.Conflict("用户名或邮箱已被使用")
		}
		return u, err
	})
}
