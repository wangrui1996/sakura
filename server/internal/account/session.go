package account

import (
	"database/sql"
	delivery "sakura/server/internal/mail"
	p "sakura/server/internal/platform"
)

// A new registration has no row visible to a competing login until commit.
// All existing identities use the same lock as password reset and guarded writes.
func issue(r p.Request, admin bool, id int64, save func(*sql.Tx, p.Session) (p.User, error)) (any, error) {
	session := p.NewSession(admin)
	var user p.User
	err := r.Tx(func(tx *sql.Tx) error {
		if admin || id != 0 {
			if err := p.LockLogin(r.Context(), tx, id); err != nil {
				return err
			}
		}
		var err error
		user, err = save(tx, session)
		return err
	})
	if err != nil {
		return nil, err
	}
	r.StartSession(session)
	return map[string]any{"user": user}, nil
}

func issueUser(r p.Request, id int64, identify func(*sql.Tx) (p.User, error)) (any, error) {
	return issue(r, false, id, func(tx *sql.Tx, session p.Session) (p.User, error) {
		user, err := identify(tx)
		if err != nil {
			return user, err
		}
		user.Role = "user"
		if err = tx.QueryRowContext(r.Context(), "update users set last_login_at=now(),last_active_at=now() where id=$1 returning coalesce(membership_expires_at>now(),false)", user.ID).Scan(&user.Member); err != nil {
			return user, err
		}
		err = tx.QueryRowContext(r.Context(), `insert into user_sessions(token_hash,user_id,expires_at) values($1,$2,now()+make_interval(secs=>$3))
 on conflict(user_id) do update set token_hash=excluded.token_hash,scope=excluded.scope,
 expires_at=excluded.expires_at,absolute_expiry=excluded.absolute_expiry returning scope::text`, session.Hash, user.ID, session.Seconds).Scan(&user.Scope)
		return user, err
	})
}

func issueAdmin(r p.Request, c delivery.Settings) (any, error) {
	return issue(r, true, 0, func(tx *sql.Tx, session p.Session) (p.User, error) {
		user := p.User{Name: "admin", Role: "admin"}
		err := tx.QueryRowContext(r.Context(), `insert into admin_sessions(token_hash,expires_at)
 select $1,now()+make_interval(secs=>$3) from (select revision from console_settings where revision=$2 for share) c
 on conflict ((true)) do update set token_hash=excluded.token_hash,expires_at=excluded.expires_at,scope=excluded.scope returning scope::text`, session.Hash, c.Revision, session.Seconds).Scan(&user.Scope)
		if err == sql.ErrNoRows {
			return user, p.Conflict("配置已修改，请重新登录")
		}
		return user, err
	})
}
