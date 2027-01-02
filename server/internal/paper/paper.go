package paper

import (
	"sakura/server/internal/permission"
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
		grant, e := permission.For(r)
		if e != nil {
			return nil, e
		}
		return r.List(`with catalog as (select id,title,kind,level,exam_year,exam_month,version,
 (not $5::boolean and exists(select from exam_layout x where x.paper_id=p.id and x.skill='listening')) without_listening,
 (select json_agg(json_build_object('title',s.title,'seconds',s.duration_seconds) order by s.position)
  from paper_sections s where s.paper_id=p.id and ($5::boolean or exists(select from exam_layout x where x.section_id=s.id and x.skill<>'listening'))) sections
 from available_papers p where kind in ('past','mock') and level=$1 and ($2='' or kind=$2) and ($3::int is null or exam_year=$3) and ($4::int is null or exam_month=$4)
 )
 select p.*,`+attemptSummary("active")+` as active,`+attemptSummary("submitted")+` as submitted
 from catalog p order by exam_year desc nulls last,exam_month desc nulls last,id desc`, level, kind, year, month, grant.CanPlayAudio, r.User.ID, grant.HistoryDays)
	})
	a.Route("GET /api/v1/papers/{id}", false, detail)
}

func detail(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	page, err := r.ItemPage()
	if err != nil {
		return nil, err
	}
	grant, e := permission.For(r)
	if e != nil {
		return nil, e
	}
	full := grant.CanPlayAudio && r.URL.Query().Get("written_only") != "1"
	return p.Object(r.Context(), r.DB, `with layout as (
   select l.*,q.material_id,
          row_number() over(partition by section_id order by group_pos,item_pos,paper_item_id) as section_no,
          row_number() over(order by section_pos,group_pos,item_pos,paper_item_id) as position
   from exam_layout l join questions q on q.id=l.question_id
   where l.paper_id=$1 and q.status='published' and ($4::boolean or l.skill<>'listening')
 ), page as (
   select * from layout order by position
   limit $3::int offset $2::int
 )
 select jsonb_build_object(
  'id', p.id, 'title', p.title,
 'without_listening',not $4::boolean and exists(select from exam_layout x where x.paper_id=p.id and x.skill='listening'), 'kind', p.kind, 'level', p.level,
  'exam_year', p.exam_year, 'exam_month', p.exam_month, 'version', p.version,
  'sections', coalesce((select jsonb_agg(jsonb_build_object(
   'id', s.id, 'title', s.title, 'position', s.position, 'duration_seconds', s.duration_seconds
  ) order by s.position)
  from paper_sections s where s.paper_id=p.id and exists(select from layout l where l.section_id=s.id)), '[]'::jsonb),
  'items', coalesce((select jsonb_agg(to_jsonb(x) order by x.position) from (
   select `+question.PublicColumns+`, q.id as question_id, i.paper_item_id,
    i.section_id, i.section_no, i.group_id, i.label as "group", i.instructions, i.item_no, i.position
   from page i join questions q on q.id=i.question_id
  ) x), '[]'::jsonb),
   'item_index',coalesce((select jsonb_agg(jsonb_build_object(
      'paper_item_id',paper_item_id,'section_id',section_id,'skill',skill,'position',position,
      'section_no',section_no,'group_id',group_id,'group',label,'item_no',item_no,
      'audio_clips',(select jsonb_agg(jsonb_build_object(
         'asset_id',m.asset_id,'start_ms',m.start_ms,'end_ms',m.end_ms,'duration_ms',a.duration_ms
      ) order by m.position) from material_media m join media_assets a on a.id=m.asset_id
        where m.material_id=layout.material_id and m.role='audio')
   ) order by position) from layout),'[]'::jsonb)
 ) from available_papers p where p.id=$1 and p.kind in ('past','mock')`, id, page.Offset, page.Limit, full)
}

// Limit each status before counting answers. Never expose scores during an exam.
func attemptSummary(status string) string {
	filter := `a.status='active' and a.without_listening=p.without_listening`
	if status == "submitted" {
		filter = `a.status='submitted' and ($7::int=0 or a.submitted_at>=now()-$7::int*interval '24 hours')`
	}
	return `(select json_build_object('id',x.id,'status',x.status,'without_listening',x.without_listening,
 'total',c.total,'answered',c.answered,'correct',case when x.status='submitted' then c.correct end)
 from (select a.id,a.status,a.without_listening from attempts a
 where a.user_id=$6 and a.paper_id=p.id and a.mode in ('past_exam','mock_exam') and ` + filter + `
 order by a.id desc limit 1) x
 cross join lateral (select count(*) total,count(selected_option_id) answered,
 count(*) filter(where result='correct') correct from attempt_items where attempt_id=x.id) c)`
}
