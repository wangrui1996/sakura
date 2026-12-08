package paper

import (
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
	"strconv"
)

func Register(a p.API) {
	a.Route("GET /api/v1/papers", false, func(r p.Request) (any, error) {
		level, err := r.CatalogLevel()
		if err != nil {
			return nil, err
		}
		v := r.URL.Query()
		kind := v.Get("kind")
		if kind != "" && kind != "mock" && kind != "past" {
			return nil, p.Bad("无效试卷类别")
		}
		var year, month any
		for _, key := range []string{"year", "month"} {
			if s := v.Get(key); s != "" {
				n, e := strconv.Atoi(s)
				if e != nil || n < 1 || (key == "month" && n > 12) {
					return nil, p.Bad("年月无效")
				}
				if key == "year" {
					year = n
				} else {
					month = n
				}
			}
		}
		return r.List(`select id,title,kind,level,exam_year,exam_month,version from papers p where `+publicPaper+` and level=$1 and ($2='' or kind=$2) and ($3::int is null or exam_year=$3) and ($4::int is null or exam_month=$4) order by exam_year desc nulls last,exam_month desc nulls last,id desc`, level, kind, year, month)
	})
	a.Route("GET /api/v1/papers/{id}", false, detail)
}

// 一旦卷内存在未公开题目，整卷暂不公开，避免返回残缺试卷或泄露归档内容。
const publicPaper = `p.status='published' and not exists (
 select 1 from paper_sections s join paper_groups g on g.section_id=s.id
 join paper_items i on i.group_id=g.id join questions q on q.id=i.question_id
 where s.paper_id=p.id and q.status<>'published'
)`

func detail(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	return p.Object(r.Context(), r.DB, `select jsonb_build_object(
  'id', p.id, 'title', p.title, 'kind', p.kind, 'level', p.level,
  'exam_year', p.exam_year, 'exam_month', p.exam_month, 'version', p.version,
  'sections', coalesce((select jsonb_agg(jsonb_build_object(
   'id', s.id, 'title', s.title, 'position', s.position, 'duration_seconds', s.duration_seconds
  ) order by s.position) from paper_sections s where s.paper_id=p.id), '[]'::jsonb),
  'items', coalesce((select jsonb_agg(to_jsonb(x) order by x.position) from (
   select `+question.PublicColumns+`, q.id as question_id, i.id as paper_item_id,
    s.id as section_id, g.id as group_id, g.label as "group", g.instructions, i.item_no,
    row_number() over(order by s.position,g.position,i.position) as position
   from paper_sections s join paper_groups g on g.section_id=s.id
   join paper_items i on i.group_id=g.id join questions q on q.id=i.question_id
   where s.paper_id=p.id and q.status='published'
  ) x), '[]'::jsonb)
 ) from papers p where p.id=$1 and `+publicPaper, id)
}
