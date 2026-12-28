package platform

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"
)

type Page struct {
	Items   []json.RawMessage `json:"items"`
	HasMore bool              `json:"has_more"`
	Next    string            `json:"next_cursor,omitempty"`
	Total   *int              `json:"total,omitempty"`
	Counts  map[string]int    `json:"counts,omitempty"`
}

type Cursor struct {
	Scope uint64
	Seed  int64
	Keys  []string
}

type Window struct {
	Limit  int
	Cursor Cursor
}

func ReadWindow(r Request, section string, size int) (Window, error) {
	v := r.URL.Query()
	if v.Has("limit") {
		n, e := strconv.Atoi(v.Get("limit"))
		if e != nil || n < 1 || n > 50 {
			return Window{}, Bad("每页数量须为 1 至 50")
		}
		size = n
	}
	raw := v.Get("cursor")
	for _, key := range []string{"limit", "cursor", "section"} {
		v.Del(key)
	}
	// The scope prevents accidental reuse. Every query still checks ownership.
	h := fnv.New64a()
	fmt.Fprintf(h, "%d/%s/%s/%s/%s", r.User.ID, r.User.Level, r.URL.Path, section, v.Encode())
	w := Window{size, Cursor{Scope: h.Sum64(), Seed: rand.Int64()}}
	if raw != "" {
		var c Cursor
		if len(raw) > 1024 {
			return Window{}, Bad("分页参数无效")
		}
		b, e := base64.RawURLEncoding.DecodeString(raw)
		if e != nil || json.Unmarshal(b, &c) != nil || c.Scope != h.Sum64() || len(c.Keys) == 0 {
			return Window{}, Bad("分页参数与筛选条件不符")
		}
		w.Cursor = c
	}
	return w, nil
}

// Order expressions are server constants. The final key must break ties.
type Key struct {
	Expr      string
	Timestamp bool
}

func Number(expr string) Key  { return Key{Expr: expr} }
func Instant(expr string) Key { return Key{expr, true} }

type PageQuery struct {
	Select, From string
	Args         []any
	Keys         []Key
	Asc          bool
	// Enrich joins expensive display fields only after limiting the base rows.
	Enrich func(base, orderBy string) string
}

func (w Window) Fetch(r Request, q PageQuery) (Page, error) {
	page := Page{Items: []json.RawMessage{}}
	keys := w.Cursor.Keys
	if len(keys) > 0 && len(keys) != len(q.Keys) {
		return page, Bad("分页字段无效")
	}
	dir, op := " desc", " < "
	if q.Asc {
		dir, op = " asc", " > "
	}
	var fields, params, order, encoded []string
	for i, k := range q.Keys {
		fields = append(fields, k.Expr)
		if k.Timestamp {
			encoded = append(encoded, k.Expr)
		} else {
			encoded = append(encoded, "("+k.Expr+")::text")
		}
		order = append(order, k.Expr+dir)
		if len(keys) == 0 {
			continue
		}
		var value any
		var err error
		if k.Timestamp {
			value, err = time.Parse(time.RFC3339Nano, keys[i])
		} else {
			value, err = strconv.ParseInt(keys[i], 10, 64)
		}
		if err != nil {
			return page, Bad("分页位置无效")
		}
		q.Args = append(q.Args, value)
		params = append(params, fmt.Sprintf("$%d", len(q.Args)))
	}
	if len(keys) > 0 {
		q.From += " and (" + strings.Join(fields, ",") + ")" + op + "(" + strings.Join(params, ",") + ")"
	}
	orderBy := " order by " + strings.Join(order, ",")
	sql := "select " + q.Select + ",json_build_array(" + strings.Join(encoded, ",") + ") as page_key " + q.From + orderBy + fmt.Sprintf(" limit %d", w.Limit+1)
	if q.Enrich != nil {
		sql = q.Enrich(sql, orderBy)
	}
	rows, e := r.DB.QueryContext(r.Context(), "select to_jsonb(t)-'page_key',page_key from ("+sql+") t", q.Args...)
	if e != nil {
		return page, e
	}
	defer rows.Close()
	var last []byte
	for rows.Next() {
		if len(page.Items) == w.Limit {
			page.HasMore = true
			if e = json.Unmarshal(last, &w.Cursor.Keys); e != nil {
				return page, e
			}
			b, e := json.Marshal(w.Cursor)
			if e != nil {
				return page, e
			}
			page.Next = base64.RawURLEncoding.EncodeToString(b)
			break
		}
		var row []byte
		if e = rows.Scan(&row, &last); e != nil {
			return page, e
		}
		page.Items = append(page.Items, row)
	}
	return page, rows.Err()
}
