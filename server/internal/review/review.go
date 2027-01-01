package review

import (
	"database/sql"
	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
)

func Register(a p.API) {
	a.Route("GET /api/v1/me/mistakes/{id}/explanation", true, explanation)
	a.Route("GET /api/v1/me/favorites/{id}", true, func(r p.Request) (any, error) {
		id, err := r.ID("id")
		if err != nil {
			return nil, err
		}
		var saved bool
		err = r.DB.QueryRowContext(r.Context(), `select exists(
            select 1 from user_favorites where user_id=$1 and question_id=$2
        )`, r.User.ID, id).Scan(&saved)
		return saved, err
	})
	a.Route("PUT /api/v1/me/favorites/{id}", true, func(r p.Request) (any, error) {
		id, e := r.ID("id")
		if e != nil {
			return nil, e
		}
		var exists bool
		if e = r.DB.QueryRowContext(r.Context(), `SELECT EXISTS (
            SELECT 1 FROM questions q WHERE q.id = $1 AND (
                q.status = 'published' OR (q.status = 'archived' AND EXISTS (
                    SELECT 1 FROM attempt_items i JOIN attempts a ON a.id = i.attempt_id
                    WHERE i.question_id = q.id AND a.user_id = $2
                ))
            )
        )`, id, r.User.ID).Scan(&exists); e != nil {
			return nil, e
		}
		if !exists {
			return nil, sql.ErrNoRows
		}
		_, e = r.DB.ExecContext(r.Context(), "insert into user_favorites(user_id,question_id) values($1,$2) on conflict do nothing", r.User.ID, id)
		return true, e
	})
	a.Route("DELETE /api/v1/me/favorites/{id}", true, func(r p.Request) (any, error) {
		id, e := r.ID("id")
		if e != nil {
			return nil, e
		}
		_, e = r.DB.ExecContext(r.Context(), "delete from user_favorites where user_id=$1 and question_id=$2", r.User.ID, id)
		return true, e
	})
	a.Route("GET /api/v1/me/favorites", true, favorites)
	a.Route("GET /api/v1/me/mistakes", true, mistakes)
	a.Route("PATCH /api/v1/me/mistakes/{id}", true, func(r p.Request) (any, error) {
		id, e := r.ID("id")
		if e != nil {
			return nil, e
		}
		var b struct {
			Resolved *bool `json:"resolved"`
		}
		if e = r.Decode(&b); e != nil {
			return nil, e
		}
		if b.Resolved == nil {
			return nil, p.Bad("需要 resolved")
		}
		var found int64
		e = r.DB.QueryRowContext(r.Context(), "update user_mistakes set resolved_at=case when $3 then now() else null end where user_id=$1 and question_id=$2 returning question_id", r.User.ID, id, *b.Resolved).Scan(&found)
		return found, e
	})
	a.Route("GET /api/v1/me/attempts", true, history)
	a.Route("GET /api/v1/me/statistics/summary", true, summary)
	a.Route("GET /api/v1/me/statistics/daily", true, permission.Detailed(daily))
	a.Route("GET /api/v1/me/statistics", true, permission.Detailed(stats))
}

const scoreCounts = `count(*) total,count(*) filter(where i.result='correct') correct,count(*) filter(where i.result='wrong') wrong,count(*) filter(where i.result='unanswered') unanswered `

func stats(r p.Request) (any, error) {
	v := r.URL.Query()
	level := v.Get("level")
	if level == "" {
		level = r.User.Level
	}
	if !p.Level(level) {
		return nil, p.Bad("无效等级")
	}
	return r.List(`select a.level,a.mode,t.skill,t.code type_code,`+scoreCounts+`,
 round(100.0*count(*) filter(where i.result='correct')/count(*),2) accuracy_percent
`+scored+` group by grouping sets ((a.level,a.mode,t.skill,t.code),(a.level)) order by a.mode nulls first,t.skill,t.code`, r.User.ID, level, v.Get("mode"), v.Get("skill"), v.Get("type_code"))
}

// One aggregate, without mode, skill or question filters.
func summary(r p.Request) (any, error) {
	level, e := r.CatalogLevel()
	if e != nil {
		return nil, e
	}
	return Summary(r, level)
}
func Summary(r p.Request, level string) (any, error) {
	return p.Object(r.Context(), r.DB, `select row_to_json(c) from (select `+scoreCounts+`
 from attempts a join attempt_items i on i.attempt_id=a.id where `+settled+`) c`, r.User.ID, level)
}
