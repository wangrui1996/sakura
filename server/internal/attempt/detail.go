package attempt

import (
	"database/sql"
	_ "embed"
	p "sakura/server/internal/platform"
)

//go:embed detail.sql
var detailSQL string

func Register(a p.API) {
	a.Route("POST /api/v1/attempts", true, start)
	a.Route("GET /api/v1/attempts/{id}", true, detail)
	a.Route("PUT /api/v1/attempts/{id}/items/{item}/answer", true, answer)
	a.Route("POST /api/v1/attempts/{id}/submit", true, submit)
	a.Route("GET /api/v1/attempts/{id}/result", true, detail)
}
func detail(r p.Request) (any, error) {
	id, e := r.ID("id")
	if e != nil {
		return nil, e
	}
	var result any
	e = r.Tx(func(tx *sql.Tx) error {
		_, status, e := locked(r, tx, id)
		if e != nil {
			return e
		}
		if status == "active" {
			var expired bool
			if e = tx.QueryRowContext(r.Context(), "select coalesce(max(deadline_at)<=clock_timestamp(),false) from attempt_sections where attempt_id=$1", id).Scan(&expired); e != nil {
				return e
			}
			if expired {
				if e = grade(r, tx, id, nil); e != nil {
					return e
				}
				if _, e = tx.ExecContext(r.Context(), "update attempts set status='submitted',submitted_at=(select max(deadline_at) from attempt_sections where attempt_id=$1) where id=$1", id); e != nil {
					return e
				}
				status = "submitted"
			}
		}
		if r.Pattern == "GET /api/v1/attempts/{id}/result" && status != "submitted" {
			return p.Conflict("请先交卷")
		}
		result, e = p.Object(r.Context(), tx, detailSQL, id, r.User.ID)
		return e
	})
	return result, e
}
