package account

import (
	"database/sql"
	"errors"
	"golang.org/x/crypto/bcrypt"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
	"strings"
)

// Names cannot contain @, so an identifier always maps to one unique index.
func lookup(raw string) (string, string, error) {
	id := strings.TrimSpace(raw)
	if strings.Contains(id, "@") {
		addr, e := email(id)
		return "email", addr, e
	}
	if id == "" || len(id) > 80 {
		return "", "", p.Bad("请输入用户名或邮箱")
	}
	return "login_name", id, nil
}

func (s *service) login(r p.Request) (any, error) {
	var b credentials
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if e := v.Limit(r, "login:"+s.ip(r.Request), 60, 60); e != nil {
		return nil, e
	}
	if e := s.checkImage(r, b.Proof); e != nil {
		return nil, e
	}
	if strings.TrimSpace(b.Identifier) == "admin" {
		return s.adminLogin(r, b.Password)
	}
	field, id, e := lookup(b.Identifier)
	if e != nil {
		return nil, e
	}
	if passwordOK(b.Password) != nil {
		return nil, errCredentials
	}
	var u p.User
	var hash string
	// field is selected exclusively from the two constants in lookup.
	e = r.DB.QueryRowContext(r.Context(), "select id,login_name,password_hash from users where "+field+"=$1", id).Scan(&u.ID, &u.Name, &hash)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	if e != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(b.Password)) != nil {
		return nil, errCredentials
	}
	return issueUser(r, u.ID, func(tx *sql.Tx) (p.User, error) {
		err := tx.QueryRowContext(r.Context(), "select email_verified,target_level,email from users where id=$1 and password_hash=$2 for update", u.ID, hash).Scan(&u.Verified, &u.Level, &u.Email)
		if errors.Is(err, sql.ErrNoRows) {
			return u, errCredentials
		}
		return u, err
	})
}
