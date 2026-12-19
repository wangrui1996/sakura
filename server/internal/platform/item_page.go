package platform

import (
	"strconv"
	"strings"
)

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

// BlockLimit 以 all_visible 的连续 position 为页码基准。仅当页尾落在
// 材料内部时延伸到下一组之前，返回的实际条数作为下一页偏移增量。
// 参数仅为调用方指定的 SQL 占位符。NULL 表示完整复盘，0 仅获取索引。
func BlockLimit(offset, limit string) string {
	return strings.NewReplacer("@offset", offset, "@limit", limit).Replace(`(case when @limit::int is null or @limit::int=0 then @limit::int else coalesce(
 (select @limit::bigint + coalesce((
    select min(n.position)-edge.position-1 from all_visible n
    where n.position>edge.position and n.block_material is distinct from edge.block_material
 ),(select max(position) from all_visible)-edge.position)
 from all_visible edge where edge.position=@offset::bigint+@limit::bigint and edge.block_material is not null),@limit::bigint)
 end)`)
}
