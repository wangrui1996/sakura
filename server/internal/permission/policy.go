// Package permission computes resource entitlements. Authentication, ownership
// and exam answer visibility remain the responsibility of the owning handlers.
package permission

import (
	"sakura/server/internal/membership"
	p "sakura/server/internal/platform"
)

type Access struct {
	Analysis    bool `json:"analysis"`
	Audio       bool `json:"audio"`
	Statistics  bool `json:"statistics"`
	HistoryDays int  `json:"history_days"`
}

func resolve(c membership.Settings, u p.User) Access {
	signed := u.ID > 0
	b := c.Benefits
	if !c.Enabled {
		b = membership.Benefits{Analysis: "public", Audio: "public", Statistics: "login"}
	}
	allowed := func(rule string) bool {
		return rule == "public" || signed && (rule == "login" || u.Member)
	}
	a := Access{
		Analysis:   allowed(b.Analysis),
		Audio:      allowed(b.Audio),
		Statistics: signed && (b.Statistics == "login" || u.Member),
	}
	if signed && !u.Member {
		a.HistoryDays = b.HistoryDays
	}
	return a
}

func For(r p.Request) (Access, error) {
	c, e := membership.Snapshot(r)
	if e != nil {
		return Access{}, e
	}
	return resolve(c, r.User), nil
}

func Detailed(next p.Handler) p.Handler {
	return func(r p.Request) (any, error) {
		a, e := For(r)
		if e != nil {
			return nil, e
		}
		if !a.Statistics {
			return nil, p.Failure{Status: 403, Msg: "详细学习统计需要会员权限"}
		}
		return next(r)
	}
}

func Register(a p.API) {
	a.Route("GET /api/v1/access", false, Snapshot)
}

func Snapshot(r p.Request) (any, error) {
	c, e := membership.Snapshot(r)
	if e != nil {
		return nil, e
	}
	return struct {
		Access
		Membership membership.Settings `json:"membership"`
		Member     bool                `json:"member"`
	}{resolve(c, r.User), c, r.User.Member}, nil
}
