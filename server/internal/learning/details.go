package learning

import (
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
)

func unitKind(r p.Request, id any) (itemKind, error) {
	var skill string
	if err := r.DB.QueryRowContext(r.Context(), "select skill from learning_units where id=$1", id).Scan(&skill); err != nil {
		return itemKind{}, err
	}
	if skill == "grammar" {
		return grammar, nil
	}
	return vocabulary, nil
}

// Only server-defined predicates are used. Counts and practice must agree.
func (k itemKind) questionSource(filter string) string {
	return `from ` + k.skill + `_questions l join ` + k.table + ` i on i.id=l.` + k.key + `
            join learning_units u on u.id=i.unit_id join questions q on q.id=l.question_id
            join question_types t on t.code=q.type_code
            where ` + filter + ` and q.status='published' and q.level=u.level and t.skill=u.skill`
}

// Lists already carry the headword, meaning and user state. Fetch only the
// supplementary fields, with one grouped count query for the whole unit.
func (k itemKind) details(filter string) string {
	return `select i.id,i.content,coalesce(c.total,0) as question_count
 from ` + k.table + ` i left join (
 select i.id,count(*) total ` + k.questionSource(filter) + ` group by i.id
 ) c on c.id=i.id where ` + filter
}

func unitItemDetails(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	k, err := unitKind(r, id)
	if err != nil {
		return nil, err
	}
	return r.List(k.details("i.unit_id=$1")+" order by i.position", id)
}

func itemDetail(r p.Request, k itemKind) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	return p.Object(r.Context(), r.DB, `select to_jsonb(x) from (
 select `+k.progressColumns()+`,u.skill,d.content,d.question_count
 from (`+k.details("i.id=$1")+`) d join `+k.table+` i on i.id=d.id
 join learning_units u on u.id=i.unit_id
 left join `+k.progress+` s on s.`+k.key+`=i.id and s.user_id=$2 and $2>0
 ) x`, id, r.User.ID)
}

func itemQuestions(r p.Request, k itemKind) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	_, source := PracticeQueries(k.skill)
	return r.List("select "+question.PublicColumns+",q.id as question_id,l.position "+source+" order by l.position", id)
}
