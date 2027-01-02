package review

import (
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
)

const scoreCounts = `count(*) total,` + question.CorrectCount + ` correct,count(*) filter(where i.result='wrong') wrong,count(*) filter(where i.result='unanswered') unanswered `

func stats(r p.Request) (any, error) {
	v := r.URL.Query()
	level, err := r.CatalogLevel()
	if err != nil {
		return nil, err
	}
	return r.List(`select a.level,a.mode,t.skill,t.code type_code,`+scoreCounts+`,
 `+question.AccuracyPercent+` accuracy_percent
`+scored+` group by grouping sets ((a.level,a.mode,t.skill,t.code),(a.level)) order by a.mode nulls first,t.skill,t.code`, r.User.ID, level, v.Get("mode"), v.Get("skill"), v.Get("type_code"))
}

// One aggregate, without mode, skill or question filters.
func summary(r p.Request) (any, error) {
	level, e := r.CatalogLevel()
	if e != nil {
		return nil, e
	}
	return Summary(r, level)
}
func Summary(r p.Request, level string) (any, error) {
	return p.Object(r.Context(), r.DB, `select row_to_json(c) from (select `+scoreCounts+`
 from attempts a join attempt_items i on i.attempt_id=a.id where `+settled+`) c`, r.User.ID, level)
}
