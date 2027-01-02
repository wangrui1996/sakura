package membership

import (
	p "sakura/server/internal/platform"
)

func Register(a p.API) {
	a.Admin("GET", "membership", func(r p.Request) (any, error) { return Snapshot(r) })
	a.Admin("PUT", "membership", updateSettings)
	a.Admin("POST", "codes", generate)
	a.Admin("POST", "codes/{id}/revoke", revoke)
	a.Admin("GET", "codes", list(false))
	a.Admin("GET", "records", list(true))
	a.Route("POST /api/v1/me/redeem", true, redeem)
	a.Route("GET /api/v1/me/membership", true, myMembership)
}
