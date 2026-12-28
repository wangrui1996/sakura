package learning

import (
	"encoding/json"
	p "sakura/server/internal/platform"
	"strings"
)

func progressList(r p.Request, k itemKind) (any, error) {
	level, err := r.CatalogLevel()
	if err != nil {
		return nil, err
	}
	unit, err := optionalUnitID(r)
	if err != nil {
		return nil, err
	}
	if err = requireUnit(r, unit, k, level); err != nil {
		return nil, err
	}
	if r.URL.Query().Has("question_id") {
		return linkedItems(r, k, unit)
	}
	state := r.URL.Query().Get("state")
	switch state {
	case "", "all", "learned", "unlearned", "favorite":
	default:
		return nil, p.Bad("无效学习状态")
	}
	return r.List(`select `+k.progressColumns()+`
        from `+k.table+` i join learning_units u on u.id=i.unit_id
        left join `+k.progress+` s on s.`+k.key+`=i.id and s.user_id=$1
        where u.level=$2 and ($3::bigint is null or u.id=$3)
        and ($4 in ('','all') or ($4='learned' and coalesce(s.is_learned,false))
            or ($4='unlearned' and not coalesce(s.is_learned,false)) or ($4='favorite' and coalesce(s.is_favorite,false)))
        and `+k.matches("$5")+`
        order by u.position,i.position`, r.User.ID, level, unit, state, strings.TrimSpace(r.URL.Query().Get("q")))
}

type progressInput struct {
	Learned  *bool `json:"is_learned"`
	Favorite *bool `json:"is_favorite"`
}

func patchProgress(r p.Request, k itemKind) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	var b progressInput
	if err = r.Decode(&b); err != nil {
		return nil, err
	}
	if b.Learned == nil && b.Favorite == nil {
		return nil, p.Bad("至少需要 is_learned 或 is_favorite")
	}
	// INSERT SELECT returns no row for a nonexistent item. ON CONFLICT updates only supplied fields,
	// so independent favorite/learned actions cannot overwrite one another; retain first completion time.
	return p.Object(r.Context(), r.DB, `with changed as (
        insert into `+k.progress+` as s (user_id,`+k.key+`,is_learned,is_favorite,learned_at,favorite_at)
        select $1,i.id,coalesce($3::boolean,false),coalesce($4::boolean,false),
            case when $3::boolean then now() else null end,case when $4::boolean then now() end from `+k.table+` i where i.id=$2
        on conflict (user_id,`+k.key+`) do update set
            is_learned=coalesce($3::boolean,s.is_learned),
            is_favorite=coalesce($4::boolean,s.is_favorite),
            learned_at=case when $3::boolean is null then s.learned_at
                when $3::boolean then coalesce(s.learned_at,now()) else null end,
            favorite_at=case when $4::boolean is null then s.favorite_at
                when $4::boolean then coalesce(s.favorite_at,now()) else null end,
            updated_at=now()
        returning `+k.key+` as id,is_learned,is_favorite,learned_at,updated_at,favorite_at
    ) select to_jsonb(changed) from changed`, r.User.ID, id, b.Learned, b.Favorite)
}

// Count actual knowledge points; absent progress means false. Unit completion is derived, not stored.
const countsCTE = `with selected_units as (
    select id from learning_units where level=$2 and ($3='' or skill=$3)
), item_states as (
    select i.unit_id,coalesce(s.is_learned,false) learned,coalesce(s.is_favorite,false) favorite
    from vocabulary_items i join selected_units u on u.id=i.unit_id left join user_vocabulary_progress s on s.vocabulary_id=i.id and s.user_id=$1
    union all
    select i.unit_id,coalesce(s.is_learned,false),coalesce(s.is_favorite,false)
    from grammar_points i join selected_units u on u.id=i.unit_id left join user_grammar_progress s on s.grammar_id=i.id and s.user_id=$1
), counts as (
    select unit_id,count(*) as total,count(*) filter(where learned) as learned,
        count(*) filter(where favorite) as favorite from item_states group by unit_id
)`

func progressUnits(r p.Request) (any, error) {
	level, skill, err := unitFilters(r)
	if err != nil {
		return nil, err
	}
	// Only submitted unit attempts contribute. Latest is ordered by submission time and id.
	return r.List(countsCTE+`, scored as (
        select a.id,a.unit_id,a.submitted_at,round(100.0*count(*) filter(where i.result='correct')/count(*),2) accuracy
        from attempts a join attempt_items i on i.attempt_id=a.id
        where a.user_id=$1 and a.level=$2 and a.mode='unit_practice' and a.practice_filter is null and a.status='submitted'
        group by a.id,a.unit_id,a.submitted_at
    ) select `+unitColumns+`,coalesce(c.learned,0) as learned_count,coalesce(c.favorite,0) as favorite_count,
        coalesce(round(100.0*c.learned/nullif(c.total,0),2),0) as completion_percent,
        coalesce(c.total>0 and c.learned=c.total,false) as is_completed,
        pos.viewed_at,coalesce(pos.vocabulary_id,pos.grammar_id) as last_item_id,
        (select count(*) from scored s where s.unit_id=u.id) as practice_count,
        (select a.id from attempts a join available_papers p on p.id=a.paper_id where a.user_id=$1 and a.unit_id=u.id and a.mode='unit_practice' and a.practice_filter is null and a.status='active' order by a.id desc limit 1) active_attempt_id,
        (select s.accuracy from scored s where s.unit_id=u.id order by s.submitted_at desc nulls last,s.id desc limit 1) as latest_accuracy_percent,
        (select max(s.accuracy) from scored s where s.unit_id=u.id) as best_accuracy_percent
        from learning_units u left join counts c on c.unit_id=u.id
        left join learning_positions pos on pos.user_id=$1 and pos.unit_id=u.id
        where u.level=$2 and ($3='' or u.skill=$3) order by u.skill,u.position`, r.User.ID, level, skill)
}

func statistics(r p.Request) (any, error) {
	level, skill, err := unitFilters(r)
	if err != nil {
		return nil, err
	}
	return Statistics(r, level, skill)
}
func Statistics(r p.Request, level, skill string) (any, error) {
	return r.List(countsCTE+` select $2::text as level,k.skill,count(u.id) as unit_count,
        count(u.id) filter(where c.total>0 and c.learned=c.total) as completed_unit_count,
        coalesce(sum(c.total),0) as total,coalesce(sum(c.learned),0) as learned,
        coalesce(sum(c.favorite),0) as favorite,
        coalesce(round(100.0*sum(c.learned)/nullif(sum(c.total),0),2),0) as completion_percent
        from (values ('vocabulary'),('grammar')) k(skill)
        left join learning_units u on u.skill=k.skill and u.level=$2
        left join counts c on c.unit_id=u.id where ($3='' or k.skill=$3)
        group by k.skill order by k.skill`, r.User.ID, level, skill)
}

// FavoritePage uses the same fields and search predicate as the learning list.
func FavoritePage(r p.Request, w p.Window, name, level, term, order string, countOnly bool) (p.Page, error) {
	k := vocabulary
	if name == "grammar" {
		k = grammar
	}
	from := "from " + k.progress + " s join " + k.table + " i on i.id=s." + k.key + " join learning_units u on u.id=i.unit_id where s.user_id=$1 and s.is_favorite and u.level=$2 and " + k.matches("$3")
	args := []any{r.User.ID, level, term}
	var total *int
	if len(w.Cursor.Keys) == 0 {
		total = new(int)
		if e := r.DB.QueryRowContext(r.Context(), "select count(*) "+from, args...).Scan(total); e != nil {
			return p.Page{}, e
		}
		if countOnly || *total == 0 {
			return p.Page{Total: total, Items: []json.RawMessage{}}, nil
		}
	}
	keys := []p.Key{p.Instant("coalesce(s.favorite_at,'1970-01-01'::timestamptz)"), p.Number("i.id")}
	if order == "sequence" {
		keys = []p.Key{p.Number("u.position"), p.Number("i.position"), p.Number("i.id")}
	}
	page, e := w.Fetch(r, p.PageQuery{Select: k.progressColumns(), From: from, Args: args, Keys: keys, Asc: order == "sequence"})
	page.Total = total
	return page, e
}

func (k itemKind) progressColumns() string {
	return k.columns + `,u.level,u.position as unit_position,u.title as unit_title,
        coalesce(s.is_learned,false) as is_learned,coalesce(s.is_favorite,false) as is_favorite,s.learned_at,s.updated_at,s.favorite_at`
}
func (k itemKind) matches(arg string) string {
	return `(` + arg + `='' or strpos(lower(concat_ws(' ',i.` + k.label + `,i.reading,i.meaning,i.source_no)),lower(` + arg + `))>0)`
}
