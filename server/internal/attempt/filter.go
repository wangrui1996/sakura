package attempt

import (
	p "sakura/server/internal/platform"
	"slices"
)

func (b batch) validate(personal bool) error {
	f := b.Filter
	if f.Question < 0 || (f.Question != 0 && b.Mode == "specialized") || (b.Mode != "mistakes" && (f.Min != 0 || f.Days != 0 || f.Order == "recent")) || !slices.Contains([]int{0, 2, 3}, f.Min) || !slices.Contains([]int{0, 7, 30}, f.Days) {
		return p.Bad("复习筛选参数无效")
	}
	if b.Page < 1 || b.ID < 0 || (personal && (len(b.Exclude) > 0 || b.Page > 1 && b.ID == 0)) || b.Restart && b.Page != 1 {
		return p.Bad("分页参数无效")
	}
	if !slices.Contains([]string{"vocabulary", "grammar", "reading", "listening"}, f.Skill) && !(f.Skill == "" && b.Mode != "specialized") {
		return p.Bad("请选择科目")
	}
	if !slices.Contains([]string{"random", "sequence", "errors", "recent"}, f.Order) {
		return p.Bad("无效顺序")
	}
	if !personal && (b.Mode != "specialized" || f.Scope != "all" || f.Order == "errors" || b.ID != 0) {
		return p.Bad("该筛选需要登录")
	}
	switch b.Mode {
	case "specialized":
		if slices.Contains([]string{"smart", "new", "wrong", "exclude_correct", "all", "favorites"}, f.Scope) {
			return nil
		}
	case "mistakes":
		if f.Scope == "pending" {
			return nil
		}
	case "favorites":
		if f.Scope == "favorites" {
			return nil
		}
	}
	return p.Bad("练习范围无效")
}
