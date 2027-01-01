package account

import (
	"context"
	"database/sql"
	"errors"
	"golang.org/x/crypto/bcrypt"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
	"strings"
)

type credentials struct {
	Proof
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}
type registration struct {
	Proof
	Name     string `json:"login_name"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Code     string `json:"email_code"`
	Level    string `json:"target_level"`
}

func Register(ctx context.Context, a p.API) error {
	s, e := load()
	if e != nil {
		return e
	}
	go cleanup(ctx, a.DB)
	a.Route("GET /api/v1/auth/session", false, func(r p.Request) (any, error) {
		if r.User.Role == "" {
			return nil, p.CodedFailure{Failure: p.Failure{Status: 401, Msg: "登录已失效"}, Code: "SESSION_REPLACED"}
		}
		return true, nil
	})
	s.registerAdmin(a)
	a.Route("GET /api/v1/auth/config", false, s.configured(func(s *service) p.Handler { return func(r p.Request) (any, error) { return s.options, nil } }))
	a.Route("GET /api/v1/auth/captcha", false, s.image)
	a.Route("POST /api/v1/auth/email-code", false, s.configured(func(s *service) p.Handler { return s.send(false) }))
	a.Route("POST /api/v1/auth/reset-password", false, s.configured(func(s *service) p.Handler { return s.reset }))
	a.Route("POST /api/v1/me/email-code", true, s.configured(func(s *service) p.Handler { return s.send(true) }))
	a.Route("POST /api/v1/me/verify-email", true, s.configured(func(s *service) p.Handler { return s.confirm }))
	a.Route("POST /api/v1/auth/register", false, s.configured(func(s *service) p.Handler { return s.signup }))
	a.Route("POST /api/v1/auth/login", false, s.login)
	a.Route("POST /api/v1/auth/logout", false, func(r p.Request) (any, error) {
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
	return nil
}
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
	return issueSession(r, func(tx *sql.Tx) (p.User, error) {
		err := tx.QueryRowContext(r.Context(), "insert into users(login_name,password_hash,target_level,email,email_verified) values ($1,$2,$3,$4,$5) on conflict do nothing returning id", u.Name, hash, u.Level, u.Email, u.Verified).Scan(&u.ID)
		if errors.Is(err, sql.ErrNoRows) {
			return u, p.Conflict("用户名或邮箱已被使用")
		}
		return u, err
	})
}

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
	failed := p.Failure{Status: 401, Msg: "用户名、邮箱或密码错误"}
	if passwordOK(b.Password) != nil {
		return nil, failed
	}
	var u p.User
	var hash string
	// field is selected exclusively from the two constants in lookup.
	e = r.DB.QueryRowContext(r.Context(), "select id,login_name,target_level,email,email_verified,password_hash from users where "+field+"=$1", id).Scan(&u.ID, &u.Name, &u.Level, &u.Email, &u.Verified, &hash)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	if e != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(b.Password)) != nil {
		return nil, failed
	}
	return issueSession(r, func(tx *sql.Tx) (p.User, error) {
		// Serialize with password resets so an old password cannot create a new session.
		if err := p.LockLogin(r.Context(), tx, u.ID); err != nil {
			return u, err
		}
		err := tx.QueryRowContext(r.Context(), "select email_verified from users where id=$1 and password_hash=$2 for update", u.ID, hash).Scan(&u.Verified)
		if errors.Is(err, sql.ErrNoRows) {
			return u, failed
		}
		return u, err
	})
}

func issueSession(r p.Request, identify func(*sql.Tx) (p.User, error)) (any, error) {
	session := p.NewSession(false)
	var user p.User
	e := r.Tx(func(tx *sql.Tx) error {
		var err error
		user, err = identify(tx)
		if err != nil {
			return err
		}
		user.Role = "user"
		if err = tx.QueryRowContext(r.Context(), "update users set last_login_at=now(),last_active_at=now() where id=$1 returning coalesce(membership_expires_at>now(),false)", user.ID).Scan(&user.Member); err != nil {
			return err
		}
		err = tx.QueryRowContext(r.Context(), `insert into user_sessions(token_hash,user_id,expires_at) values($1,$2,now()+make_interval(secs=>$3))
 on conflict(user_id) do update set token_hash=excluded.token_hash,scope=excluded.scope,
 expires_at=excluded.expires_at,absolute_expiry=excluded.absolute_expiry returning scope::text`, session.Hash, user.ID, session.Seconds).Scan(&user.Scope)
		return err
	})
	if e != nil {
		return nil, e
	}
	r.StartSession(session)
	return map[string]any{"user": user}, nil
}
