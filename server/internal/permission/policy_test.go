package permission

import (
	m "sakura/server/internal/membership"
	p "sakura/server/internal/platform"
	"testing"
)

func TestBenefits(t *testing.T) {
	guest, user, member := p.User{}, p.User{ID: 1}, p.User{ID: 2, Member: true}
	for _, tc := range []struct {
		enabled      bool
		audio, stats string
		viewer       p.User
		want         Access
	}{
		{false, "member", "member", guest, Access{true, false, 0}},
		{false, "member", "member", user, Access{true, true, 0}},
		{true, "login", "login", guest, Access{false, false, 0}},
		{true, "login", "login", user, Access{true, true, 30}},
		{true, "public", "member", guest, Access{true, false, 0}},
		{true, "member", "member", user, Access{false, false, 30}},
		{true, "member", "member", member, Access{true, true, 0}},
	} {
		got := resolve(m.Settings{Enabled: tc.enabled, Benefits: m.Benefits{Audio: tc.audio, Statistics: tc.stats, HistoryDays: 30}}, tc.viewer)
		if got != tc.want {
			t.Errorf("%+v got %+v", tc, got)
		}
	}
}
