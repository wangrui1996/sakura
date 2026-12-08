package account

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"golang.org/x/crypto/bcrypt"
	p "sakura/server/internal/platform"
	"strings"
)

type credentials struct {
	Name     string `json:"login_name"`
	Password string `json:"password"`
	Level    string `json:"target_level"`
}

func Register(a p.API) {
	a.Route("POST /api/v1/auth/register", false, signup)
	a.Route("POST /api/v1/auth/login", false, login)
	a.Route("GET /api/v1/me", true, func(r p.Request) (any, error) { return r.User, nil })
	a.Route("POST /api/v1/auth/logout", true, func(r p.Request) (any, error) {
		_, e := r.DB.ExecContext(r.Context(), "delete from user_sessions where token_hash=$1", p.TokenHash(r.Request))
		return true, e
	})
	a.Route("PATCH /api/v1/me/target-level", true, func(r p.Request) (any, error) {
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
	})
}
func signup(r p.Request) (any, error) {
	var b credentials
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	b.Name = strings.TrimSpace(b.Name)
	if len(b.Name) < 1 || len(b.Name) > 80 || len(b.Password) < 8 || len(b.Password) > 72 || !p.Level(b.Level) {
		return nil, p.Bad("请输入用户名、8 至 72 字节密码和有效等级")
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(b.Password), bcrypt.DefaultCost)
	if e != nil {
		return nil, e
	}
	u := p.User{Name: b.Name, Level: b.Level}
	e = r.DB.QueryRowContext(r.Context(), "insert into users(login_name,password_hash,target_level) values ($1,$2,$3) returning id", b.Name, string(hash), b.Level).Scan(&u.ID)
	return u, e
}
func login(r p.Request) (any, error) {
	var b credentials
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	var u p.User
	var hash string
	e := r.DB.QueryRowContext(r.Context(), "select id,login_name,target_level,password_hash from users where login_name=$1", strings.TrimSpace(b.Name)).Scan(&u.ID, &u.Name, &u.Level, &hash)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	if e != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(b.Password)) != nil {
		return nil, p.Failure{Status: 401, Msg: "用户名或密码错误"}
	}
	var raw [32]byte
	if _, e = rand.Read(raw[:]); e != nil {
		return nil, e
	}
	token := hex.EncodeToString(raw[:])
	sum := sha256.Sum256([]byte(token))
	_, e = r.DB.ExecContext(r.Context(), "insert into user_sessions values($1,$2,now()+interval '30 days')", sum[:], u.ID)
	return map[string]any{"token": token, "user": u}, e
}
