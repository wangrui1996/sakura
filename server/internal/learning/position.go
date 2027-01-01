package learning

import p "sakura/server/internal/platform"

func positions(r p.Request) (any, error) {
	level, err := r.CatalogLevel()
	if err != nil {
		return nil, err
	}
	return r.List(positionSQL+" order by x.viewed_at desc", r.User.ID, level)
}

func LatestPositions(r p.Request) (any, error) {
	return r.List(`select * from (select distinct on (skill) * from (`+positionSQL+`) items
 order by skill,viewed_at desc,unit_id desc) latest order by viewed_at desc`, r.User.ID, r.User.Level)
}

const positionSQL = `select u.id unit_id,u.skill,u.title,u.level,x.viewed_at,
 coalesce(v.id,g.id) item_id,coalesce(v.word,g.pattern) label
 from learning_positions x join learning_units u on u.id=x.unit_id
 left join vocabulary_items v on v.id=x.vocabulary_id and v.unit_id=u.id
 left join grammar_points g on g.id=x.grammar_id and g.unit_id=u.id
 where x.user_id=$1 and u.level=$2 and coalesce(v.id,g.id) is not null
`

func remember(r p.Request) (any, error) {
	var b struct {
		Skill string `json:"skill"`
		Seq   int64  `json:"viewed_seq"`
		ID    int64  `json:"id"`
	}
	if err := r.Decode(&b); err != nil {
		return nil, err
	}
	if b.Seq <= 0 || b.ID < 1 || (b.Skill != "vocabulary" && b.Skill != "grammar") {
		return nil, p.Bad("无效知识点")
	}
	res, err := r.DB.ExecContext(r.Context(), `insert into learning_positions(user_id,unit_id,vocabulary_id,grammar_id,login_scope,viewed_seq)
 select $1::bigint,unit_id,id,null::bigint,$4::uuid,$5::bigint from vocabulary_items where id=$2 and $3::text='vocabulary'
 union all select $1::bigint,unit_id,null::bigint,id,$4::uuid,$5::bigint from grammar_points where id=$2 and $3='grammar'
 on conflict(user_id,unit_id) do update set vocabulary_id=excluded.vocabulary_id,grammar_id=excluded.grammar_id,viewed_at=clock_timestamp(),login_scope=excluded.login_scope,viewed_seq=excluded.viewed_seq
 where learning_positions.login_scope is distinct from excluded.login_scope or learning_positions.viewed_seq<excluded.viewed_seq`, r.User.ID, b.ID, b.Skill, r.User.Scope, b.Seq)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if n == 0 {
		return false, nil
	}
	return true, err
}
