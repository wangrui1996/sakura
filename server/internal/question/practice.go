package question

import (
	_ "embed"
	p "sakura/server/internal/platform"
	"slices"
)

// 目录与连续练习复用来源判定及材料分组。
//
//go:embed practice.sql
var catalogSQL string

//go:embed pool.sql
var PoolSQL string

var PracticeSQL = PoolSQL + catalogSQL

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
