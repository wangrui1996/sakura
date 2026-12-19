// Package learning serves public textbook content and private learning progress.
package learning

import (
	"database/sql"
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
	"strconv"
	"strings"
)

func Register(a p.API) {
	a.Route("GET /api/v1/me/learning/positions", true, positions)
	a.Route("PUT /api/v1/me/learning/positions", true, remember)
	a.Route("GET /api/v1/learning/units", false, units)
	a.Route("GET /api/v1/learning/units/{id}", false, unitDetail)
	a.Route("GET /api/v1/learning/units/{id}/items", false, unitItems)
	a.Route("GET /api/v1/learning/units/{id}/questions", false, unitQuestions)
	a.Route("GET /api/v1/vocabulary/{id}", false, func(r p.Request) (any, error) { return itemDetail(r, vocabulary) })
	a.Route("GET /api/v1/grammar/{id}", false, func(r p.Request) (any, error) { return itemDetail(r, grammar) })
	a.Route("GET /api/v1/me/learning/units", true, progressUnits)
	a.Route("GET /api/v1/me/learning/statistics", true, statistics)
	a.Route("GET /api/v1/me/vocabulary", true, func(r p.Request) (any, error) { return progressList(r, vocabulary) })
	a.Route("PATCH /api/v1/me/vocabulary/{id}", true, func(r p.Request) (any, error) { return patchProgress(r, vocabulary) })
	a.Route("GET /api/v1/me/grammar", true, func(r p.Request) (any, error) { return progressList(r, grammar) })
	a.Route("PATCH /api/v1/me/grammar/{id}", true, func(r p.Request) (any, error) { return patchProgress(r, grammar) })
}

// All identifiers below are constants selected by server code, never user input.
type itemKind struct {
	table, progress, key, label, skill, columns string
}

var vocabulary = itemKind{"vocabulary_items", "user_vocabulary_progress", "vocabulary_id", "word", "vocabulary",
	"i.id,i.unit_id,i.source_no,i.position,i.word,i.reading,i.accent,i.part_of_speech,i.meaning"}
var grammar = itemKind{"grammar_points", "user_grammar_progress", "grammar_id", "pattern", "grammar",
	"i.id,i.unit_id,i.source_no,i.position,i.pattern,i.reading,i.meaning"}

// PracticeQueries shares the same eligibility and ordering for public questions and authenticated attempts.
// The first query resolves the source level. The second is a FROM/WHERE fragment, with source ID $1.
func PracticeQueries(kind string) (levelSQL, questionSQL string) {
	switch kind {
	case "vocabulary", "grammar":
		k := vocabulary
		if kind == "grammar" {
			k = grammar
		}
		levelSQL = "select u.level from " + k.table + " i join learning_units u on u.id=i.unit_id where i.id=$1"
		questionSQL = `from ` + k.skill + `_questions l join ` + k.table + ` i on i.id=l.` + k.key + `
            join learning_units u on u.id=i.unit_id join questions q on q.id=l.question_id
            join question_types t on t.code=q.type_code
            where l.` + k.key + `=$1 and q.status='published' and q.level=u.level and t.skill=u.skill`
	}
	return
}

func unitFilters(r p.Request) (string, string, error) {
	level, err := r.CatalogLevel()
	if err != nil {
		return "", "", err
	}
	skill := r.URL.Query().Get("skill")
	if skill != "" && skill != "vocabulary" && skill != "grammar" {
		return "", "", p.Bad("无效学习类型")
	}
	return level, skill, nil
}

const unitColumns = `u.id,u.level,u.skill,u.position,u.title,u.description,
    (case when u.skill='vocabulary' then (select count(*) from vocabulary_items i where i.unit_id=u.id)
        else (select count(*) from grammar_points i where i.unit_id=u.id) end) as item_count,
    (select count(*) from unit_questions l join questions q on q.id=l.question_id
        join question_types t on t.code=q.type_code where l.unit_id=u.id
        and q.status='published' and q.level=u.level and t.skill=u.skill) as question_count`

func units(r p.Request) (any, error) {
	level, skill, err := unitFilters(r)
	if err != nil {
		return nil, err
	}
	return r.List(`select `+unitColumns+` from learning_units u
        where u.level=$1 and ($2='' or u.skill=$2) order by u.skill,u.position`, level, skill)
}

func unitDetail(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	return p.Object(r.Context(), r.DB, `select to_jsonb(x) from (select `+unitColumns+` from learning_units u where u.id=$1) x`, id)
}

func unitItems(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	var skill string
	if err = r.DB.QueryRowContext(r.Context(), "select skill from learning_units where id=$1", id).Scan(&skill); err != nil {
		return nil, err
	}
	k := vocabulary
	if skill == "grammar" {
		k = grammar
	}
	if r.URL.Query().Has("question_id") {
		return linkedItems(r, k, id)
	}
	return r.List(`select `+k.columns+` from `+k.table+` i where i.unit_id=$1
        and ($2='' or strpos(lower(concat_ws(' ',i.`+k.label+`,i.reading,i.meaning)),lower($2))>0)
        order by i.position`, id, strings.TrimSpace(r.URL.Query().Get("q")))
}

// 仅在打开抽屉时读取本题关联的内容。公开请求的 User.ID 为零，不读取个人状态。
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

func itemDetail(r p.Request, k itemKind) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	_, source := PracticeQueries(k.skill)
	return p.Object(r.Context(), r.DB, `select to_jsonb(x) from (
        select `+k.columns+`,u.level,u.skill,u.title as unit_title,i.content,
        coalesce((select jsonb_agg(to_jsonb(e) order by e.position) from (
            select `+question.PublicColumns+`,q.id as question_id,l.position `+source+`
        ) e),'[]'::jsonb) as example_questions
        from `+k.table+` i join learning_units u on u.id=i.unit_id where i.id=$1
    ) x`, id)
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
