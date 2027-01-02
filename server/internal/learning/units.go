package learning

import (
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
)

// $1 is the session user (zero for guests). Scope the shared aggregates
// before joining any items, papers or attempt history.
const catalogScope = `with selected_units as (
    select *, $1::bigint as viewer_id from learning_units where level=$2 and ($3='' or skill=$3)
)`
const detailScope = `with selected_units as (
    select *, $1::bigint as viewer_id from learning_units where id=$2
)`

// available_papers already checks the entire paper's publication, level
// and skill. Counting layout rows needs no question ordering or window.
const paperCounts = `, unit_papers as (
    select p.unit_id,p.id as paper_id,count(*) as question_count
    from selected_units u join available_papers p on p.unit_id=u.id
    join paper_layout l on l.paper_id=p.id
    where p.kind='unit'
    group by p.unit_id,p.id
)`

const practiceCounts = `, scored as (
    select a.unit_id,a.id,a.submitted_at,
        ` + question.AccuracyPercent + ` accuracy
    from selected_units u join attempts a on a.unit_id=u.id and a.level=u.level
    join attempt_items i on i.attempt_id=a.id
    where a.user_id=$1 and a.mode='unit_practice' and a.practice_filter is null
        and a.status='submitted'
    group by a.unit_id,a.id,a.submitted_at
), ranked as (
    select *,row_number() over(partition by unit_id order by submitted_at desc nulls last,id desc) as recency
    from scored
), practice as (
    select unit_id,count(*) practice_count,max(accuracy) best_accuracy_percent,
        max(accuracy) filter(where recency=1) latest_accuracy_percent
    from ranked group by unit_id
), active as (
    select a.unit_id,max(a.id) active_attempt_id
    from unit_papers p join attempts a on a.paper_id=p.paper_id and a.unit_id=p.unit_id
    where a.user_id=$1 and a.mode='unit_practice' and a.practice_filter is null and a.status='active'
    group by a.unit_id
)`

const unitColumns = `u.id,u.level,u.skill,u.position,u.title,u.description,
    coalesce(c.total,0) item_count,coalesce(p.question_count,0) question_count`
const unitFrom = ` from selected_units u
    left join counts c on c.unit_id=u.id
    left join unit_papers p on p.unit_id=u.id`

var personalUnits = progressCounts + paperCounts + practiceCounts + " select " + personalSelect

var personalSelect = unitColumns + `,
        coalesce(c.learned,0) learned_count,coalesce(c.favorite,0) favorite_count,
        ` + completionPercent("c.learned", "c.total") + ` completion_percent,
        coalesce(c.total>0 and c.learned=c.total,false) is_completed,
        pos.viewed_at,` + positionOrder + `,coalesce(pos.vocabulary_id,pos.grammar_id) last_item_id,
        coalesce(s.practice_count,0) practice_count,a.active_attempt_id,
        s.latest_accuracy_percent,s.best_accuracy_percent` + unitFrom + `
    left join learning_positions pos on pos.user_id=u.viewer_id and pos.unit_id=u.id
    left join practice s on s.unit_id=u.id
    left join active a on a.unit_id=u.id`

// Guests do not need any joins with user data.
func (k itemKind) publicCounts() string {
	return "select i.unit_id,count(*) total from " + k.table + " i join selected_units u on u.id=i.unit_id group by i.unit_id"
}

var publicUnits = ", counts as (" + unionKinds(itemKind.publicCounts) + ")" + paperCounts + ` select ` + unitColumns + unitFrom

func units(r p.Request) (any, error)         { return listUnits(r, publicUnits) }
func progressUnits(r p.Request) (any, error) { return listUnits(r, personalUnits) }
func listUnits(r p.Request, query string) (any, error) {
	level, skill, err := unitFilters(r)
	if err != nil {
		return nil, err
	}
	return r.List(catalogScope+query+` order by u.skill,u.position`, r.User.ID, level, skill)
}

func unitDetail(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	query := publicUnits
	if r.User.ID > 0 {
		query = personalUnits
	}
	return p.Object(r.Context(), r.DB, `select to_jsonb(x) from (`+detailScope+query+`) x`, r.User.ID, id)
}
