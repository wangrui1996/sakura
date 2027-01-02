package learning

import (
	"encoding/json"
	p "sakura/server/internal/platform"
)

// FavoritePage uses the same fields and search predicate as the learning list.
func FavoritePage(r p.Request, w p.Window, name, level, term, order string, countOnly bool) (p.Page, error) {
	k, err := kindFor(name)
	if err != nil {
		return p.Page{}, err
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
