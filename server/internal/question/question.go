package question

import (
	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
	"strconv"
	"strings"
)

func Register(a p.API) {
	a.Route("GET /api/v1/question-types", false, func(r p.Request) (any, error) {
		level, err := r.CatalogLevel()
		if err != nil {
			return nil, err
		}
		return r.List("select t.* from question_types t join level_question_types l on l.type_code=t.code where l.level=$1 order by t.skill,t.code", level)
	})
	a.Route("GET /api/v1/questions", false, list)
	a.Route("GET /api/v1/questions/{id}", false, detail)
	a.Route("GET /api/v1/questions/{id}/answer", false, answer)
	a.Route("GET /api/v1/materials/{id}", false, material)
	a.Route("GET /api/v1/materials/{id}/analysis", false, analysis)
}

// MaterialJSON 只返回作答前可见的材料；解析、原文和字幕由登录后的作答接口返回。
const MaterialJSON = `jsonb_build_object(
 'id', m.id, 'has_analysis', exists(select from reading_analyses ra where ra.material_id=m.id), 'title', m.title, 'content', m.content,
 'media', coalesce((select jsonb_agg(jsonb_build_object(
  'asset_id', mm.asset_id, 'role', mm.role, 'start_ms', mm.start_ms, 'end_ms', mm.end_ms, 'duration_ms', (SELECT duration_ms FROM media_assets WHERE id=mm.asset_id)
 ) order by mm.position) from material_media mm where mm.material_id=m.id and mm.role<>'subtitle'), '[]'::jsonb)
)`

// PublicColumns 供公共题库和试卷共用，调用方必须限制 q.status='published'。
// 选项使用原卷顺序，不返回 is_correct、explanation 或 transcript。
const PublicColumns = `q.id, q.level, q.type_code, q.material_id, q.prompt, q.presentation,
 (select ` + MaterialJSON + ` from materials m where m.id=q.material_id) as material,
 coalesce((select jsonb_agg(jsonb_build_object('id', o.id, 'source_no', o.source_no, 'content', o.content)
  order by o.source_no) from question_options o where o.question_id=q.id), '[]'::jsonb) as options`

func number(s string, fallback, min, max int) (int, error) {
	if s == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < min || n > max {
		return 0, p.Bad("分页参数无效")
	}
	return n, nil
}

func list(r p.Request) (any, error) {
	level, err := r.CatalogLevel()
	if err != nil {
		return nil, err
	}
	v := r.URL.Query()
	skill, typ := v.Get("skill"), v.Get("type_code")
	switch skill {
	case "", "vocabulary", "grammar", "reading", "listening":
	default:
		return nil, p.Bad("无效能力分类")
	}
	random := false
	if raw := v.Get("random"); raw != "" {
		random, err = strconv.ParseBool(raw)
		if err != nil {
			return nil, p.Bad("random 参数无效")
		}
	}
	limit, err := number(v.Get("limit"), 20, 1, 100)
	if err != nil {
		return nil, err
	}
	offset, err := number(v.Get("offset"), 0, 0, 1000000)
	if err != nil {
		return nil, err
	}
	var rawSources []string
	if v.Has("sources") {
		rawSources = strings.Split(v.Get("sources"), ",")
	}
	sources, err := Sources(rawSources)
	if err != nil {
		return nil, err
	}
	byMaterial := v.Get("material_limit") != ""
	if byMaterial {
		if skill == "" {
			skill = "reading"
		}
		if skill != "reading" && skill != "listening" {
			return nil, p.Bad("material_limit 仅适用于阅读或听力")
		}
		if v.Get("limit") != "" {
			return nil, p.Bad("limit 与 material_limit 不可同时使用")
		}
		limit, err = number(v.Get("material_limit"), 1, 1, 20)
		if err != nil {
			return nil, err
		}
	}
	return r.List(PracticeSQL+`SELECT `+PublicColumns+` FROM selection s JOIN questions q ON q.id=s.id ORDER BY s.pos`,
		level, skill, typ, sources, random, limit, offset, byMaterial, []int64{})
}

func detail(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	return p.Object(r.Context(), r.DB, `select to_jsonb(x) from (
  select `+PublicColumns+` from questions q where q.id=$1 and q.status='published'
 ) x`, id)
}

func answer(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	return p.Object(r.Context(), r.DB, `select jsonb_build_object(
  'question_id', q.id, 'correct_option_id', o.id, 'correct_source_no', o.source_no
 ) from questions q join question_options o on o.question_id=q.id and o.is_correct
 where q.id=$1 and q.status='published'`, id)
}

func material(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	return p.Object(r.Context(), r.DB, `select `+MaterialJSON+` from materials m
  where m.id=$1 and exists(select 1 from questions q where q.material_id=m.id and q.status='published')`, id)
}

func analysis(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	access, err := permission.For(r)
	if err != nil {
		return nil, err
	}
	if !access.CanViewAnalysis {
		return nil, p.BusinessError(403, "MEMBERSHIP_REQUIRED", "当前账号没有精读权限")
	}
	return p.Object(r.Context(), r.DB, `select json_build_object('content',a.content)
 from reading_analyses a where a.material_id=$1 and exists(
 select from questions q join question_types t on t.code=q.type_code
 where q.material_id=a.material_id and t.skill='reading' and q.status='published')
 and not exists (
 select from attempts e join attempt_items i on i.attempt_id=e.id join questions q on q.id=i.question_id
 where e.user_id=$2 and e.mode in ('past_exam','mock_exam') and e.status='active' and q.material_id=a.material_id)`, id, r.User.ID)
}
