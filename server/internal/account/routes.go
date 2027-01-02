package account

import (
	"context"
	delivery "sakura/server/internal/mail"
	p "sakura/server/internal/platform"
)

func Register(ctx context.Context, a p.API) error {
	s, e := load()
	if e != nil {
		return e
	}
	s.lifecycle = ctx
	a.Route("GET /api/v1/auth/session", false, func(r p.Request) (any, error) {
		if r.User.Role == "" {
			return nil, p.SessionReplaced()
		}
		return true, nil
	})
	s.registerAdmin(a)
	a.Route("GET /api/v1/auth/config", false, authConfig)
	a.Route("GET /api/v1/auth/captcha", false, s.image)
	a.Route("POST /api/v1/auth/email-code", false, s.configured(func(s *service) p.Handler { return s.send(false) }))
	a.Route("POST /api/v1/auth/reset-password", false, s.configured(func(s *service) p.Handler { return s.reset }))
	a.Route("POST /api/v1/me/email-code", true, s.configured(func(s *service) p.Handler { return s.send(true) }))
	a.Route("POST /api/v1/me/verify-email", true, s.configured(func(s *service) p.Handler { return s.confirm }))
	a.Route("POST /api/v1/auth/register", false, s.configured(func(s *service) p.Handler { return s.signup }))
	a.Route("POST /api/v1/auth/login", false, s.login)
	a.Route("POST /api/v1/auth/logout", false, logout)
	a.Route("PATCH /api/v1/me/target-level", true, targetLevel)
	return nil
}

func (s *service) registerAdmin(a p.API) {
	a.Route("POST /api/v1/auth/admin-code", false, s.complete)
	a.Admin("GET", "security", func(r p.Request) (any, error) { return delivery.Read(r) })
	a.Admin("POST", "security/{action}", s.change)
}
