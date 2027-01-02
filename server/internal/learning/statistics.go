package learning

import p "sakura/server/internal/platform"

const countFields = "count(*) total,count(*) filter(where is_learned) learned,count(*) filter(where is_favorite) favorite"

func (k itemKind) unitCounts() string {
	return "select i.unit_id," + countFields + k.selectedItems() + " group by i.unit_id"
}

var progressCounts = ", counts as (" + unionKinds(itemKind.unitCounts) + ") "

// Numerator and denominator are internal SQL expressions, never request values.
func completionPercent(learned, total string) string {
	return "coalesce(round(100.0*" + learned + "/nullif(" + total + ",0),2),0)"
}

func statistics(r p.Request) (any, error) {
	level, skill, err := unitFilters(r)
	if err != nil {
		return nil, err
	}
	return Statistics(r, level, skill)
}
func Statistics(r p.Request, level, skill string) (any, error) {
	return r.List(catalogScope+progressCounts+` select $2::text as level,k.skill,count(u.id) as unit_count,
        count(u.id) filter(where c.total>0 and c.learned=c.total) as completed_unit_count,
        coalesce(sum(c.total),0) as total,coalesce(sum(c.learned),0) as learned,
        coalesce(sum(c.favorite),0) as favorite,
        `+completionPercent("sum(c.learned)", "sum(c.total)")+` as completion_percent
        from unnest($4::text[]) k(skill)
        left join selected_units u on u.skill=k.skill
        left join counts c on c.unit_id=u.id where ($3='' or k.skill=$3)
        group by k.skill order by k.skill`, r.User.ID, level, skill, Skills())
}
