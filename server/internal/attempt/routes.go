package attempt

import (
	p "sakura/server/internal/platform"
)

func Register(a p.API) {
	registerPractice(a)
	a.Route("POST /api/v1/attempts/{id}/session", true, takeover)
	a.Route("GET /api/v1/attempts/{id}/session", true, heartbeat)
	a.Route("POST /api/v1/attempts", true, start)
	a.Route("GET /api/v1/attempts/{id}", true, detail(false))
	a.Route("PUT /api/v1/attempts/{id}/items/{item}/answer", true, answer)
	a.Route("POST /api/v1/attempts/{id}/sections/{section}/start", true, changeSection(false))
	a.Route("POST /api/v1/attempts/{id}/sections/{section}/submit", true, changeSection(true))
	a.Route("POST /api/v1/attempts/{id}/submit", true, submit)
	a.Route("GET /api/v1/attempts/{id}/result", true, detail(true))
}

func registerPractice(a p.API) {
	a.Route("GET /api/v1/me/practice", true, func(r p.Request) (any, error) {
		return r.List("select settings from practice_preferences where user_id=$1 and level=$2 order by updated_at desc", r.User.ID, r.User.Level)
	})
	a.Route("POST /api/v1/me/practice", true, stream(true))
	a.Route("POST /api/v1/practice", false, stream(false))
	a.Route("POST /api/v1/attempts/{id}/items/{item}/retry", true, retry)
	a.Route("POST /api/v1/attempts/{id}/end", true, end)
}
