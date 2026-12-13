package question

import (
	_ "embed"
	p "sakura/server/internal/platform"
	"slices"
)

// PracticeSQL 由公开目录与创建专项答卷共用，调用方从 selection 读取 id、pos。
//
//go:embed practice.sql
var PracticeSQL string

func Sources(values []string) ([]string, error) {
	if values == nil {
		return []string{"example", "independent", "unit"}, nil
	}
	if len(values) == 0 {
		return nil, p.Bad("至少选择一种题目来源")
	}
	for _, value := range values {
		switch value {
		case "independent", "example", "unit", "past", "mock":
		default:
			return nil, p.Bad("无效题目来源")
		}
	}
	slices.Sort(values)
	return slices.Compact(values), nil
}
