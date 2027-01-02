package review

import (
	"encoding/json"
	"sakura/server/internal/learning"
	p "sakura/server/internal/platform"
	"slices"
	"strconv"
	"strings"
	"time"
)

func mistakes(r p.Request) (any, error)  { return collection(r, true) }
func favorites(r p.Request) (any, error) { return collection(r, false) }

func collection(r p.Request, wrong bool) (any, error) {
	v := r.URL.Query()
	skill, order, section := v.Get("skill"), v.Get("order"), v.Get("section")
	if skill == "all" {
		skill = ""
	}
	term := strings.TrimSpace(v.Get("q"))
	if (skill != "" && skill != "reading" && skill != "listening" && !learning.IsSkill(skill)) || len([]rune(term)) > 128 {
		return nil, p.Bad("分类或关键词无效")
	}
	if wrong {
		if section != "" ||
			!slices.Contains([]string{"", "recent", "errors", "random"}, order) ||
			!slices.Contains([]string{"", "0", "2", "3"}, v.Get("min_wrong")) ||
			!slices.Contains([]string{"", "0", "7", "30"}, v.Get("days")) {
			return nil, p.Bad("错题筛选无效")
		}
		section = "questions"
	} else if !slices.Contains([]string{"", "recent", "sequence"}, order) ||
		(section != "" && section != "questions" && !learning.IsSkill(section)) ||
		section == "" && v.Get("cursor") != "" {
		return nil, p.Bad("收藏筛选无效")
	}
	level, e := r.CatalogLevel()
	if e != nil {
		return nil, e
	}
	size := 20
	if !wrong && skill == "" {
		size = 10
	}
	var jobs []p.Section
	for _, name := range append([]string{"questions"}, learning.Skills()...) {
		if section != "" && section != name {
			continue
		}
		w, e := p.ReadWindow(r, name, size)
		if e != nil {
			return nil, e
		}
		load := func(r p.Request) (any, error) {
			if name == "questions" {
				return questionPage(r, w, level, skill, term, order, wrong)
			}
			return learning.FavoritePage(r, w, name, level, term, order, section == "" && skill != "" && skill != name)
		}
		if section != "" {
			return load(r)
		}
		jobs = append(jobs, p.Field(name, load))
	}
	return p.Collect(r, map[string]any{}, jobs, 5*time.Second), nil
}

func questionPage(r p.Request, w p.Window, level, skill, term, order string, wrong bool) (p.Page, error) {
	table, fields, stamp := "user_favorites", "f.created_at", "f.created_at"
	if wrong {
		table, fields, stamp = "user_mistakes", "f.wrong_count,f.last_wrong_at", "f.last_wrong_at"
	}
	from := "from " + table + " f join questions q on q.id=f.question_id join question_types t on t.code=q.type_code "
	if term != "" {
		from += contextJoins
	}
	from += " where f.user_id=$1 and q.level=$2"
	args := []any{r.User.ID, level}
	bind := func(x any) string {
		args = append(args, x)
		return "$" + strconv.Itoa(len(args))
	}
	if wrong {
		from += " and f.resolved_at is null"
		v := r.URL.Query()
		if n := v.Get("min_wrong"); n != "" && n != "0" {
			from += " and f.wrong_count >= " + bind(n) + "::text::int"
		}
		if n := v.Get("days"); n != "" && n != "0" {
			from += " and f.last_wrong_at >= now()-" + bind(n) + "::text::int*interval '24 hours'"
		}
	}
	if term != "" {
		from += ` and strpos(lower(concat_ws(' ',q.prompt,m.title,src.title,t.name_zh)),lower(` + bind(term) + `))>0`
	}
	var counts map[string]int
	var total int
	if len(w.Cursor.Keys) == 0 {
		rows, e := r.DB.QueryContext(r.Context(), "select t.skill,count(*) "+from+" group by t.skill", args...)
		if e != nil {
			return p.Page{}, e
		}
		defer rows.Close()
		counts = map[string]int{}
		for rows.Next() {
			var s string
			var n int
			if e = rows.Scan(&s, &n); e != nil {
				return p.Page{}, e
			}
			counts[s] = n
			if skill == "" || skill == s {
				total += n
			}
		}
		if e = rows.Err(); e != nil {
			return p.Page{}, e
		}
		if total == 0 {
			return p.Page{Total: &total, Counts: counts, Items: []json.RawMessage{}}, nil
		}
	}
	if skill != "" {
		from += " and t.skill=" + bind(skill)
	}
	keys := []p.Key{p.Instant(stamp), p.Number("f.question_id")}
	switch order {
	case "errors":
		keys = append([]p.Key{p.Number("f.wrong_count")}, keys...)
	case "random":
		keys[0] = p.Number("hashtextextended(f.question_id::text," + bind(w.Cursor.Seed) + "::bigint)")
	}
	query := p.PageQuery{Select: "f.question_id," + fields + ",t.skill,t.name_zh type_name", From: from, Args: args, Keys: keys, Asc: order == "sequence"}
	if term != "" {
		query.Select += ",q.type_code,q.prompt" + contextColumns
	} else {
		// Only expand the selected page, even when ordering a large pool randomly.
		query.Enrich = func(base, orderBy string) string {
			return "select f.*,q.type_code,q.prompt" + contextColumns + " from (" + base + ") f join questions q on q.id=f.question_id " + contextJoins + orderBy
		}
	}
	page, e := w.Fetch(r, query)
	if counts != nil {
		page.Counts = counts
		page.Total = &total
	}
	return page, e
}
