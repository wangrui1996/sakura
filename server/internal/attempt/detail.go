package attempt

import (
	"database/sql"
	_ "embed"
	p "sakura/server/internal/platform"
	"strings"
)

//go:embed detail.sql
var detailTemplate string

var detailSQL = strings.Replace(detailTemplate, "/*unit_limit*/", p.BlockLimit("$3", "$4"), 1)

func Register(a p.API) {
	registerPractice(a)
	a.Route("POST /api/v1/attempts", true, start)
	a.Route("GET /api/v1/attempts/{id}", true, detail)
	a.Route("PUT /api/v1/attempts/{id}/items/{item}/answer", true, answer)
	a.Route("POST /api/v1/attempts/{id}/sections/{section}/start", true, changeSection(false))
	a.Route("POST /api/v1/attempts/{id}/sections/{section}/submit", true, changeSection(true))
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
		mode, status, e := locked(r, tx, id)
		if e != nil {
			return e
		}
		if r.Pattern == "GET /api/v1/attempts/{id}/result" && status != "submitted" {
			return p.Conflict("请先交卷")
		}
		// 例题、专项和已提交的复盘需要全部题目，PostgreSQL LIMIT NULL 不限制行数。
		var limit *int
		var offset int
		if (exam(mode) || mode == "unit_practice") && status == "active" {
			page, err := r.ItemPage()
			if err != nil {
				return err
			}
			offset, limit = page.Offset, &page.Limit
		}
		result, e = p.Object(r.Context(), tx, detailSQL, id, r.User.ID, offset, limit)
		return e
	})
	return result, e
}
