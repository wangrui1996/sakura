package review

import (
	"encoding/json"
	p "sakura/server/internal/platform"
)

func MistakeCount(r p.Request) (any, error) {
	var count int
	err := r.DB.QueryRowContext(r.Context(), `select count(*) from user_mistakes w
 join questions q on q.id=w.question_id where w.user_id=$1 and q.level=$2 and w.resolved_at is null`, r.User.ID, r.User.Level).Scan(&count)
	return count, err
}

// Select at most eight IDs before counting answers. Recent history covers
// all levels; the resume list is restricted to the current target level.
func Recent(r p.Request, days int) (map[string]any, error) {
	var recent, active json.RawMessage
	err := r.DB.QueryRowContext(r.Context(), `with
 recent as (select a.id from attempts a where `+visibleHistory+` order by a.id desc limit 5),
 active as (select a.id from attempts a where `+visibleHistory+` and a.level=$3 and a.status='active' order by a.id desc limit 3),
 cards as (`+historyColumns+` from attempts a join (select id from recent union select id from active) ids on ids.id=a.id `+historyJoins+`)
 select coalesce(json_agg(c order by c.id desc) filter(where c.id in (select id from recent)),'[]'),
 coalesce(json_agg(c order by c.id desc) filter(where c.id in (select id from active)),'[]')
 from cards c`, r.User.ID, days, r.User.Level).Scan(&recent, &active)
	return map[string]any{"recent_attempts": recent, "active_attempts": active}, err
}

// One scan supplies both the total and per-skill bars for entitled learners.
func Breakdown(r p.Request) (map[string]any, error) {
	var total, skills json.RawMessage
	err := r.DB.QueryRowContext(r.Context(), `with counts as (
 select t.skill, `+scoreCounts+scored+` group by grouping sets ((),(t.skill))
 )
 select (select to_jsonb(c)-'skill' from counts c where skill is null),
 coalesce(json_agg(c order by skill) filter(where skill is not null),'[]') from counts c`,
		r.User.ID, r.User.Level, "", "", "").Scan(&total, &skills)
	return map[string]any{"summary": total, "abilities": skills}, err
}
