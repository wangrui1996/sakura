package review

import (
	"database/sql"
	p "sakura/server/internal/platform"
)

func Register(a p.API) {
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
	a.Route("GET /api/v1/me/favorites", true, func(r p.Request) (any, error) {
		return r.List("select f.question_id,f.created_at,q.type_code,q.prompt from user_favorites f join questions q on q.id=f.question_id where f.user_id=$1 and q.level=$2 order by f.created_at desc", r.User.ID, r.User.Level)
	})
	a.Route("GET /api/v1/me/mistakes", true, func(r p.Request) (any, error) {
		return r.List("select m.question_id,m.wrong_count,m.last_wrong_at,q.type_code,q.prompt from user_mistakes m join questions q on q.id=m.question_id where m.user_id=$1 and q.level=$2 and m.resolved_at is null order by m.last_wrong_at desc", r.User.ID, r.User.Level)
	})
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
	a.Route("GET /api/v1/me/attempts", true, func(r p.Request) (any, error) {
		return r.List("select id,level,mode,status,started_at,submitted_at,paper_id,unit_id,vocabulary_id,grammar_id,practice_filter from attempts a where user_id=$1 and (not coalesce(practice_filter ? 'scope',false) or exists(select from attempt_items i where i.attempt_id=a.id and i.result is not null)) order by id desc", r.User.ID)
	})
	a.Route("GET /api/v1/me/statistics", true, stats)
}
func stats(r p.Request) (any, error) {
	v := r.URL.Query()
	level := v.Get("level")
	if level == "" {
		level = r.User.Level
	}
	if !p.Level(level) {
		return nil, p.Bad("无效等级")
	}
	return r.List(`select a.level,a.mode,t.skill,t.code type_code,count(*) total,count(*) filter(where i.result='correct') correct,count(*) filter(where i.result='wrong') wrong,count(*) filter(where i.result='unanswered') unanswered,
 round(100.0*count(*) filter(where i.result='correct')/count(*),2) accuracy_percent
 from attempts a join attempt_items i on i.attempt_id=a.id join questions q on q.id=i.question_id join question_types t on t.code=q.type_code
 where a.user_id=$1 and a.level=$2 and (a.status='submitted' or (a.practice_filter ? 'scope' and i.result is not null)) and ($3='' or a.mode=$3) and ($4='' or t.skill=$4) and ($5='' or t.code=$5)
 group by grouping sets ((a.level,a.mode,t.skill,t.code),(a.level)) order by a.mode nulls first,t.skill,t.code`, r.User.ID, level, v.Get("mode"), v.Get("skill"), v.Get("type_code"))
}
