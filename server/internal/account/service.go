package account

import (
	"context"
	"net"
	"os"
	delivery "sakura/server/internal/mail"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
	"strings"
)

type options struct {
	Verify bool `json:"register_email_verify"`
}

type sender interface {
	Send(string, string, string) error
}

type service struct {
	options
	lifecycle context.Context
	codes     v.Store
	smtp      sender
	trusted   []*net.IPNet
	slots     chan struct{}
}

func load() (*service, error) {
	s := &service{slots: make(chan struct{}, 12)}
	for _, cidr := range strings.Split(os.Getenv("TRUSTED_PROXY_CIDRS"), ",") {
		if strings.TrimSpace(cidr) == "" {
			continue
		}
		_, block, e := net.ParseCIDR(strings.TrimSpace(cidr))
		if e != nil {
			return nil, e
		}
		s.trusted = append(s.trusted, block)
	}
	store, e := v.NewStore()
	if e != nil {
		return nil, e
	}
	s.codes = store
	return s, nil
}

// Each request gets a snapshot. Existing sends finish with their original settings.
func (s *service) configured(fn func(*service) p.Handler) p.Handler {
	return func(r p.Request) (any, error) {
		cfg, e := delivery.Read(r)
		if e != nil {
			return nil, e
		}
		local := *s
		local.Verify = cfg.Mail.Verify
		if local.Verify {
			local.smtp, e = cfg.VerificationSender()
			if e != nil {
				return nil, e
			}
		}
		return fn(&local)(r)
	}
}
