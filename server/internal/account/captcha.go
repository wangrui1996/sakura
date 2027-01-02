package account

import (
	"crypto/rand"
	"encoding/hex"
	"sakura/server/internal/captcha"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
)

func (s *service) image(r p.Request) (any, error) {
	if e := v.Limit(r, "img:"+s.ip(r.Request), 60, 40); e != nil {
		return nil, e
	}
	var id [16]byte
	if _, e := rand.Read(id[:]); e != nil {
		return nil, e
	}
	key := hex.EncodeToString(id[:])
	code, e := v.Digits(4)
	if e != nil {
		return nil, e
	}
	if e = s.codes.Put(r, "image", key, code, 1, 120); e != nil {
		return nil, e
	}
	return map[string]string{"captcha_id": key, "image": captcha.Image(code)}, nil
}

func (s *service) checkImage(r p.Request, b Proof) error {
	return s.codes.Check(r, "image", b.ID, b.Answer)
}
