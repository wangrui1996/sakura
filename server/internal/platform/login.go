package platform

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"
	"time"
)

// A guarded handler uses one connection, including existing independent transactions
// and verification counters which must survive unsuccessful operations.
type Database interface {
	Queryer
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
}

func SessionReplaced() error {
	return CodedFailure{Failure: Failure{401, "登录已失效，请重新登录"}, Code: "SESSION_REPLACED"}
}

// Negative advisory keys are reserved for login transitions. Zero denotes admin.
func LockLogin(ctx context.Context, tx *sql.Tx, id int64) error {
	_, e := tx.ExecContext(ctx, "select pg_advisory_xact_lock($1)", -id)
	return e
}

func (a API) dispatch(r Request, h Handler) (any, error) {
	if r.Method == "GET" || r.Method == "HEAD" || r.User.Role == "" ||
		(strings.HasPrefix(r.URL.Path, "/api/v1/auth/") && r.URL.Path != "/api/v1/auth/logout") {
		return h(r)
	}
	ctx := r.Context()
	conn, e := a.DB.Conn(ctx)
	if e != nil {
		return nil, e
	}
	defer conn.Close()
	lock := "pg_advisory_lock_shared"
	unlock := "pg_advisory_unlock_shared"
	if r.URL.Path == "/api/v1/auth/logout" {
		lock = "pg_advisory_lock"
		unlock = "pg_advisory_unlock"
	}
	// Never return a connection with uncertain lock ownership to the pool.
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		var released bool
		if err := conn.QueryRowContext(cleanup, "select "+unlock+"($1)", -r.User.ID).Scan(&released); err != nil || !released {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}()
	if _, e = conn.ExecContext(ctx, "select "+lock+"($1)", -r.User.ID); e != nil {
		return nil, e
	}
	table := "user_sessions"
	if r.User.Role == "admin" {
		table = "admin_sessions"
	}
	var ok bool
	e = conn.QueryRowContext(ctx, "select exists(select from "+table+" where token_hash=$1 and expires_at>clock_timestamp())", r.SessionHash).Scan(&ok)
	if e != nil {
		return nil, e
	}
	if !ok {
		return nil, SessionReplaced()
	}
	r.DB = conn
	return h(r)
}
