package attempt

import (
	"context"
	"database/sql"
	p "sakura/server/internal/platform"
)

// The database may be the connection guarded by platform.dispatch.
// Never switch back to the pool while executing a command.
type service struct {
	ctx          context.Context
	db           p.Database
	user         p.User
	key, version string
}

func newService(r p.Request) service {
	return service{ctx: r.Context(), db: r.DB, user: r.User, key: r.Header.Get("X-Exam-Key"), version: r.Header.Get("X-Exam-Version")}
}

func (s service) transaction(fn func(*sql.Tx) error) error {
	return p.WithTx(s.ctx, s.db, nil, fn)
}

// Answer, retry, close and section changes serialize with a takeover on the same row.
func (s service) write(id int64, fn func(*sql.Tx, attemptState) error) error {
	return s.transaction(func(tx *sql.Tx) error {
		st, err := s.state(tx, id, writeLock, 0)
		if err != nil {
			return err
		}
		return fn(tx, st)
	})
}
