package account

import (
	"log"
	delivery "sakura/server/internal/mail"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
)

func (s *service) dispatch(r p.Request, c delivery.Settings, purpose, subject, addr string) error {
	if e := v.Limit(r, "console:"+purpose, 60, 1); e != nil {
		return e
	}
	sender, e := c.Sender()
	if e != nil {
		return e
	}
	return s.deliver(r, sender, mailCode{purpose, subject, addr, purpose}, false)
}

type mailCode struct{ purpose, subject, address, action string }

// Admin configuration needs synchronous delivery confirmation. Public requests
// must not reveal whether a reset address exists via SMTP response timing.
func (s *service) deliver(r p.Request, client sender, m mailCode, async bool) error {
	if s.lifecycle != nil && s.lifecycle.Err() != nil {
		return errMailBusy
	}
	select {
	case s.slots <- struct{}{}:
	default:
		return errMailBusy
	}
	release := func() { <-s.slots }
	code, err := v.Digits(6)
	if err != nil {
		release()
		return err
	}
	store := func() error { return s.codes.Put(r, m.purpose, m.subject, code, 5, 300) }
	if !async {
		defer release()
		if err := client.Send(m.address, m.action, code); err != nil {
			return p.Bad("发送失败，请检查 SMTP 配置、证书及收件地址")
		}
		return store()
	}
	if err := store(); err != nil {
		release()
		return err
	}
	go func() {
		defer release()
		if err := client.Send(m.address, m.action, code); err != nil {
			log.Printf("SMTP delivery failed (%s): %v", m.purpose, err)
		}
	}()
	return nil
}
