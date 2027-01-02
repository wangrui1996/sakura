package learning

import (
	"encoding/json"
	p "sakura/server/internal/platform"
)

// Login transitions serialize writes. The last server write orders scopes;
// the browser sequence orders units within each scope, even across batches.
// Null scopes predate single login and have only a server timestamp.
const positionOrder = `case when pos.login_scope is null then pos.viewed_at
 else max(pos.viewed_at) over(partition by pos.login_scope) end as scope_at,
 pos.viewed_seq as viewed_seq`

func positions(r p.Request) (any, error) {
	level, err := r.CatalogLevel()
	if err != nil {
		return nil, err
	}
	return r.List(positionSQL+" order by scope_at desc,viewed_seq desc,unit_id desc", r.User.ID, level)
}

func LatestPositions(r p.Request) (any, error) {
	return r.List(`select * from (select distinct on (skill) * from (`+positionSQL+`) items
 order by skill,scope_at desc,viewed_seq desc,unit_id desc) latest
 order by scope_at desc,viewed_seq desc,unit_id desc`, r.User.ID, r.User.Level)
}

const positionSQL = `select u.id unit_id,u.skill,u.title,u.level,pos.viewed_at,` + positionOrder + `,
 coalesce(v.id,g.id) item_id,coalesce(v.word,g.pattern) label
 from learning_positions pos join learning_units u on u.id=pos.unit_id
 left join vocabulary_items v on v.id=pos.vocabulary_id and v.unit_id=u.id
 left join grammar_points g on g.id=pos.grammar_id and g.unit_id=u.id
 where pos.user_id=$1 and u.level=$2 and coalesce(v.id,g.id) is not null`

type position struct {
	Skill string `json:"skill"`
	ID    int64  `json:"id"`
	Seq   int64  `json:"viewed_seq"`
}

func remember(r p.Request) (any, error) {
	var b struct {
		Items []position `json:"items"`
	}
	if err := r.Decode(&b); err != nil {
		return nil, err
	}
	if len(b.Items) < 1 || len(b.Items) > 50 {
		return nil, p.Bad("每批需包含 1 至 50 条浏览位置")
	}
	var invalid []int
	for i, x := range b.Items {
		if x.ID < 1 || x.Seq < 1 || !IsSkill(x.Skill) {
			invalid = append(invalid, i)
		}
	}
	if len(invalid) > 0 {
		return nil, p.InvalidRows{Indices: invalid}
	}
	payload, err := json.Marshal(b.Items)
	if err != nil {
		return nil, err
	}
	// Derive units from the catalog. Ignore deleted items and stale observations.
	res, err := r.DB.ExecContext(r.Context(), `with input as (
 select * from jsonb_to_recordset($3::jsonb) as t(skill text,id bigint,viewed_seq bigint)
 ), resolved as (
 select v.unit_id,v.id vocabulary_id,null::bigint grammar_id,i.viewed_seq from input i
 join vocabulary_items v on v.id=i.id where i.skill='vocabulary'
 union all
 select g.unit_id,null::bigint,g.id,i.viewed_seq from input i
 join grammar_points g on g.id=i.id where i.skill='grammar'
 )
 insert into learning_positions(user_id,unit_id,vocabulary_id,grammar_id,login_scope,viewed_seq)
 select distinct on(unit_id) $1,unit_id,vocabulary_id,grammar_id,$2,viewed_seq from resolved
 order by unit_id,viewed_seq desc,vocabulary_id desc,grammar_id desc
 on conflict(user_id,unit_id) do update set vocabulary_id=excluded.vocabulary_id,
 grammar_id=excluded.grammar_id,viewed_at=clock_timestamp(),login_scope=excluded.login_scope,viewed_seq=excluded.viewed_seq
 where learning_positions.login_scope is distinct from excluded.login_scope or learning_positions.viewed_seq<excluded.viewed_seq`, r.User.ID, r.User.Scope, payload)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	return map[string]int64{"updated": n}, err
}
