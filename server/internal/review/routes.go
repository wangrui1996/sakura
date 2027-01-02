package review

import (
	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
)

func Register(a p.API) {
	a.Route("GET /api/v1/me/mistakes/{id}/explanation", true, explanation)
	a.Route("GET /api/v1/me/favorites/{id}", true, questionAction(isFavorite))
	a.Route("PUT /api/v1/me/favorites/{id}", true, questionAction(saveFavorite))
	a.Route("DELETE /api/v1/me/favorites/{id}", true, questionAction(removeFavorite))
	a.Route("PATCH /api/v1/me/mistakes/{id}", true, questionAction(resolveMistake))
	a.Route("GET /api/v1/me/favorites", true, favorites)
	a.Route("GET /api/v1/me/mistakes", true, mistakes)
	a.Route("GET /api/v1/me/attempts", true, history)
	a.Route("GET /api/v1/me/statistics/summary", true, summary)
	a.Route("GET /api/v1/me/statistics/daily", true, permission.Detailed(daily))
	a.Route("GET /api/v1/me/statistics", true, permission.Detailed(stats))
}
