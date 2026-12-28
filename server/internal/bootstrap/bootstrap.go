package bootstrap

import (
	"sakura/server/internal/notice"
	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
	"sakura/server/internal/site"
	"time"
)

func Register(a p.API) {
	a.Route("GET /api/v1/bootstrap", false, load)
}
func load(r p.Request) (any, error) {
	out := map[string]any{"user": nil}
	if r.User.Role != "" {
		out["user"] = r.User
	}
	if r.User.Role == "admin" {
		return out, nil
	}
	return p.Collect(r, out, []p.Section{
		p.Field("access", permission.Snapshot),
		p.Field("site", site.Public),
		p.Field("notice", notice.Current),
	}, 2*time.Second), nil
}
