// Package learning serves public textbook content and private learning progress.
package learning

import (
	"database/sql"
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
	"strconv"
	"strings"
)

// PracticeQueries shares the same eligibility and ordering for public questions and authenticated attempts.
// The first query resolves the source level. The second is a FROM/WHERE fragment, with source ID $1.
func PracticeQueries(kind string) (levelSQL, questionSQL string) {
	if k, err := kindFor(kind); err == nil {
		levelSQL = "select u.level from " + k.table + " i join learning_units u on u.id=i.unit_id where i.id=$1"
		questionSQL = k.questionSource("l." + k.key + "=$1")
	}
	return
}

func unitFilters(r p.Request) (string, string, error) {
	level, err := r.CatalogLevel()
	if err != nil {
		return "", "", err
	}
	skill := r.URL.Query().Get("skill")
	if skill != "" {
		_, err = kindFor(skill)
	}
	return level, skill, err
}

func unitItems(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	k, err := unitKind(r, id)
	if err != nil {
		return nil, err
	}
	if r.URL.Query().Has("question_id") {
		return linkedItems(r, k, id)
	}
	return r.List(`select `+k.progressColumns()+` from `+k.table+` i
        join learning_units u on u.id=i.unit_id
        left join `+k.progress+` s on s.`+k.key+`=i.id and s.user_id=$2 and $2>0
        where i.unit_id=$1 and `+k.matches("$3")+` order by i.position`,
		id, r.User.ID, strings.TrimSpace(r.URL.Query().Get("q")))
}

// 仅在打开抽屉时读取本题关联的内容。游客请求的 User.ID 为零，不读取个人状态。
func linkedItems(r p.Request, k itemKind, unit any) (any, error) {
	q, err := strconv.ParseInt(r.URL.Query().Get("question_id"), 10, 64)
	if err != nil || q <= 0 || unit == nil {
		return nil, p.Bad("请指定单元和题目")
	}
	return r.List(`select `+k.columns+`,i.content,
        coalesce(s.is_learned,false) is_learned,coalesce(s.is_favorite,false) is_favorite
        from `+k.table+` i
        join `+k.skill+`_questions link on link.`+k.key+`=i.id
        join questions q on q.id=link.question_id
        left join `+k.progress+` s on s.`+k.key+`=i.id and s.user_id=$3 and $3>0
        where i.unit_id=$1 and q.id=$2 and q.status='published' order by i.position`, unit, q, r.User.ID)
}

func unitQuestions(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	page, err := r.ItemPage()
	if err != nil {
		return nil, err
	}
	return p.Object(r.Context(), r.DB, `with all_visible as (
      select l.*,q.material_id block_material from unit_questions l join questions q on q.id=l.question_id
      where l.unit_id=$1 and q.status='published'
    ), page as (select * from all_visible order by position limit `+p.BlockLimit("$2", "$3")+` offset $2::int)
    select jsonb_build_object('unit_title',u.title,'unit_skill',u.skill,'level',u.level,
      'item_index',coalesce((select jsonb_agg(jsonb_build_object('id',l.question_id,'position',l.position,'material_id',l.block_material) order by l.position) from all_visible l),'[]'::jsonb),
      'items',coalesce((select jsonb_agg(to_jsonb(x) order by position) from (
        select `+question.PublicColumns+`,exists(select from example_sources e where e.unit_id=u.id and e.question_id=q.id) as has_points,l.position,l.group_id,l.label as "group",l.instructions,l.item_no,u.skill
        from page l join questions q on q.id=l.question_id) x),'[]'::jsonb))
    from learning_units u where u.id=$1`, id, page.Offset, page.Limit)
}

func optionalUnitID(r p.Request) (any, error) {
	raw := r.URL.Query().Get("unit_id")
	if raw == "" {
		return nil, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return nil, p.Bad("无效单元 ID")
	}
	return id, nil
}

// A missing item or unit returns the same 404 as other catalog endpoints.
func requireUnit(r p.Request, id any, k itemKind, level string) error {
	if id == nil {
		return nil
	}
	var exists bool
	err := r.DB.QueryRowContext(r.Context(), `select exists(select 1 from learning_units where id=$1 and skill=$2 and level=$3)`, id, k.skill, level).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return sql.ErrNoRows
	}
	return nil
}
