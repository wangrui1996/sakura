package platform

import "strconv"

// 考试默认每页 10 题。仅请求索引时，内部使用 LIMIT 0。
type ItemPage struct {
	Offset int
	Limit  int
}

func (r Request) ItemPage() (ItemPage, error) {
	q := r.URL.Query()
	page := ItemPage{Limit: 10}
	for key, dst := range map[string]*int{"offset": &page.Offset, "limit": &page.Limit} {
		if !q.Has(key) {
			continue
		}
		v, err := strconv.ParseInt(q.Get(key), 10, 32)
		if err != nil || len(q[key]) != 1 || v < 0 || (key == "limit" && (v < 1 || v > 50)) {
			return ItemPage{}, Bad("offset 须为非负整数，limit 范围为 1～50")
		}
		*dst = int(v)
	}
	if q.Has("index_only") && (len(q["index_only"]) != 1 || q.Get("index_only") != "1") {
		return ItemPage{}, Bad("index_only 仅支持 1")
	}
	if q.Get("index_only") == "1" {
		page.Limit = 0
	}
	return page, nil
}
