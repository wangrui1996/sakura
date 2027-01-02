package review

import (
	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
	"slices"
	"strconv"
)

func history(r p.Request) (any, error) {
	grant, e := permission.For(r)
	if e != nil {
		return nil, e
	}
	v := r.URL.Query()
	level, mode, status := v.Get("level"), v.Get("mode"), v.Get("status")
	if level != "" && !p.Level(level) ||
		!slices.Contains([]string{"", "specialized", "mistakes", "favorites", "mock_exam", "past_exam", "unit_practice", "example_practice"}, mode) ||
		!slices.Contains([]string{"", "active", "submitted"}, status) {
		return nil, p.Bad("记录筛选条件无效")
	}
	w, e := p.ReadWindow(r, "history", 20)
	if e != nil {
		return nil, e
	}
	return w.Fetch(r, p.PageQuery{
		Select: "a.*", From: "from attempts a where " + visibleHistory + ` and ($3='' or a.level=$3) and ($4='' or a.mode=$4) and ($5='' or a.status=$5)`,
		Args: []any{r.User.ID, grant.HistoryDays, level, mode, status}, Keys: []p.Key{p.Number("a.id")},
		Enrich: func(base, orderBy string) string {
			return historyColumns + ",a.page_key,t.name_zh type_name from (" + base + ") a " + historyJoins + " left join question_types t on t.code=a.practice_filter->>'type_code'" + orderBy
		},
	})
}

const historyColumns = `select a.id,a.without_listening,a.level,a.mode,a.status,a.started_at,a.submitted_at,a.paper_id,a.unit_id,a.vocabulary_id,a.grammar_id,a.practice_filter,
 coalesce(p.title,u.title,v.word,g.pattern) title,p.exam_year,p.exam_month,
 c.total,c.answered,case when a.status='submitted' then c.correct end as correct,
 case when a.mode in ('past_exam','mock_exam') then
   coalesce((select sum(extract(epoch from coalesce(s.submitted_at,now())-s.started_at)) from attempt_sections s where s.attempt_id=a.id),0)
 else extract(epoch from coalesce(a.submitted_at,now())-a.started_at) end as elapsed_seconds
`
const historyJoins = ` left join papers p on p.id=a.paper_id left join learning_units u on u.id=a.unit_id
 left join vocabulary_items v on v.id=a.vocabulary_id left join grammar_points g on g.id=a.grammar_id
 cross join lateral (select count(*) total,count(i.selected_option_id) answered,
 ` + question.CorrectCount + ` correct from attempt_items i where i.attempt_id=a.id) c`
const visibleHistory = ` a.user_id=$1 and (a.status='active' or $2::int=0 or a.submitted_at>=now()-$2::int*interval '24 hours') and (not coalesce(a.practice_filter ? 'scope',false) or exists(select from attempt_items x where x.attempt_id=a.id and x.result is not null))`

// 与累计统计共用结算范围，避免计入未批改的考试及重复试答。
const settled = `a.user_id=$1 and a.level=$2 and (a.status='submitted' or (a.practice_filter ? 'scope' and i.result is not null))`
const scored = ` from attempts a join attempt_items i on i.attempt_id=a.id join questions q on q.id=i.question_id join question_types t on t.code=q.type_code
 where ` + settled + ` and ($3='' or a.mode=$3) and ($4='' or t.skill=$4) and ($5='' or t.code=$5) `

func daily(r p.Request) (any, error) {
	level, err := r.CatalogLevel()
	if err != nil {
		return nil, err
	}
	v := r.URL.Query()
	days, _ := strconv.Atoi(v.Get("days"))
	if days != 7 && days != 30 && days != 90 {
		return nil, p.Bad("请选择 7、30 或 90 天")
	}
	return r.List(`with calendar as (select (now() at time zone 'Asia/Shanghai')::date - n AS day from generate_series(0,$6::int-1) n),
 answers as (select (coalesce(i.answered_at,a.submitted_at) at time zone 'Asia/Shanghai')::date AS day,i.result`+scored+`
 and coalesce(i.answered_at,a.submitted_at)>=((select min(day) from calendar)::timestamp at time zone 'Asia/Shanghai'))
 select to_char(c.day,'YYYY-MM-DD') AS day,count(a.result) total,count(*) filter(where a.result='correct') correct,
 count(*) filter(where a.result in ('correct','wrong')) answered from calendar c left join answers a using(day)
 group by c.day order by c.day`, r.User.ID, level, v.Get("mode"), v.Get("skill"), v.Get("type_code"), days)
}

const contextColumns = `,m.title material_title,coalesce(q.presentation->>'question_no',src.item_no) item_no,src.title source_title `
const contextJoins = ` left join materials m on m.id=q.material_id
 left join lateral (select p.title,i.item_no from paper_items i join paper_groups g on g.id=i.group_id
 join paper_sections s on s.id=g.section_id join papers p on p.id=s.paper_id
 where i.question_id=q.id order by p.id desc,i.position limit 1) src on true `

// 只读取当前用户已判错的记录，不通过错题列表提前返回答案。
func explanation(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	return p.Object(r.Context(), r.DB, `select json_build_object(
 'result',i.result,'selected_option_id',i.selected_option_id,'correct_option_id',i.correct_option_id,
 'explanation',q.explanation,'transcript',m.transcript,
 'options',(select json_agg(json_build_object('id',o.id,'source_no',o.source_no) order by o.source_no) from question_options o where o.question_id=q.id))
 from user_mistakes w join questions q on q.id=w.question_id
 join attempt_items i on i.question_id=q.id join attempts a on a.id=i.attempt_id and a.user_id=w.user_id
 left join materials m on m.id=q.material_id
 where w.user_id=$1 and w.question_id=$2 and w.resolved_at is null and i.result='wrong'
 order by i.answered_at desc nulls last,i.id desc limit 1`, r.User.ID, id)
}
