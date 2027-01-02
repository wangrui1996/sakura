package learning

import p "sakura/server/internal/platform"

// The list and its counters share one snapshot. Content is fetched separately.
func (k itemKind) pageRows() string {
	return "select x.unit_id,x.position,x.is_learned,x.is_favorite,to_jsonb(x) as data from (select " + k.progressColumns() + k.selectedItems() + ") x"
}

func pageQuery(personal bool) string {
	projection, extra := unitColumns+unitFrom, ""
	if personal {
		projection, extra = personalSelect, practiceCounts
	}
	return detailScope + `, entries as materialized (
 ` + unionKinds(itemKind.pageRows) + `
 ), counts as (select unit_id,` + countFields + ` from entries group by unit_id)` + paperCounts + extra + `
 select json_build_object('unit',row_to_json(meta),'items',
    (select coalesce(json_agg(data order by position),'[]') from entries))
 from (select ` + projection + `) meta`
}

var publicPage, personalPage = pageQuery(false), pageQuery(true)

func unitPage(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	query := publicPage
	if r.User.ID > 0 {
		query = personalPage
	}
	return p.Object(r.Context(), r.DB, query, r.User.ID, id)
}
