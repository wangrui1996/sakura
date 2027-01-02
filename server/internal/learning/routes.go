package learning

import p "sakura/server/internal/platform"

func Register(a p.API) {
	a.Route("GET /api/v1/me/learning/positions", true, positions)
	a.Route("PUT /api/v1/me/learning/positions", true, remember)
	a.Route("GET /api/v1/learning/units", false, units)
	a.Route("GET /api/v1/learning/units/{id}", false, unitDetail)
	a.Route("GET /api/v1/learning/units/{id}/page", false, p.LargeJSON(unitPage))
	a.Route("GET /api/v1/learning/units/{id}/items", false, unitItems)
	a.Route("GET /api/v1/learning/units/{id}/item-details", false, p.LargeJSON(unitItemDetails))
	a.Route("GET /api/v1/learning/units/{id}/questions", false, unitQuestions)
	a.Route("GET /api/v1/me/learning/units", true, progressUnits)
	a.Route("GET /api/v1/me/learning/statistics", true, statistics)
	for _, k := range kinds {
		a.Route("GET /api/v1/"+k.skill+"/{id}", false, func(r p.Request) (any, error) { return itemDetail(r, k) })
		a.Route("GET /api/v1/"+k.skill+"/{id}/questions", false, func(r p.Request) (any, error) { return itemQuestions(r, k) })
		a.Route("GET /api/v1/me/"+k.skill, true, func(r p.Request) (any, error) { return progressList(r, k) })
		a.Route("PATCH /api/v1/me/"+k.skill+"/{id}", true, func(r p.Request) (any, error) { return patchProgress(r, k) })
	}
}
