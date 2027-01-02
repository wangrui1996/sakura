package membership

import (
	"context"
	"encoding/json"
	p "sakura/server/internal/platform"
	"slices"
	"strings"
)

type Benefits struct {
	Analysis    string `json:"analysis_access"`
	Audio       string `json:"audio_access"`
	Statistics  string `json:"statistics_access"`
	HistoryDays int    `json:"history_days"`
}

func (b Benefits) valid() bool {
	return slices.Contains([]string{"public", "login", "member"}, b.Audio) &&
		slices.Contains([]string{"public", "login", "member"}, b.Analysis) &&
		slices.Contains([]string{"login", "member"}, b.Statistics) &&
		slices.Contains([]int{0, 7, 30, 90}, b.HistoryDays)
}

type Settings struct {
	Benefits                        Benefits `json:"benefits"`
	Enabled, Redeem, Stack, Show    bool
	Name, Description, How, Success string
}

func Snapshot(r p.Request) (Settings, error) {
	return loadSettings(r.Context(), r.DB, false)
}

func loadSettings(ctx context.Context, db p.Queryer, lock bool) (Settings, error) {
	query := "select config from membership_settings"
	if lock {
		query += " for share"
	}
	var data []byte
	e := db.QueryRowContext(ctx, query).Scan(&data)
	return parse(data, e)
}

func defaults() Settings {
	return Settings{Redeem: true, Stack: true, Show: true, Name: "会员", Success: "会员激活成功", Benefits: Benefits{Analysis: "public", Audio: "member", Statistics: "member", HistoryDays: 30}}
}

func parse(data []byte, e error) (Settings, error) {
	c := defaults()
	if e == nil {
		e = json.Unmarshal(data, &c)
	}
	return c, e
}

func updateSettings(r p.Request) (any, error) {
	c := defaults()
	if e := r.Decode(&c); e != nil {
		return nil, e
	}
	if strings.TrimSpace(c.Name) == "" || len([]rune(c.Name)) > 20 {
		return nil, p.Bad("请填写 20 字以内的会员名称")
	}
	if !c.Benefits.valid() {
		return nil, p.Bad("请检查精读、音频、详细统计或历史记录设置")
	}
	data, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	e := p.UpdateSetting(r.Context(), r.DB, p.Conflict("会员配置不存在，请刷新"), "update membership_settings set config=$1", data)
	return true, e
}
