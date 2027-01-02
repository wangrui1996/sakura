package account

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"os"
	delivery "sakura/server/internal/mail"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
)

func passwordMatches(password string) bool {
	key := os.Getenv("ADMIN_TOKEN")
	a, b := sha256.Sum256([]byte(password)), sha256.Sum256([]byte(key))
	return key != "" && subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

func subject(c delivery.Settings, ticket string) string {
	return fmt.Sprintf("%d:%s:%s", c.Revision, c.Email, ticket)
}

func (s *service) adminLogin(r p.Request, password string) (any, error) {
	if !passwordMatches(password) {
		return nil, errCredentials
	}
	c, e := delivery.Read(r)
	if e != nil {
		return nil, e
	}
	if !c.MFA {
		return issueAdmin(r, c)
	}
	if _, err := c.VerificationSender(); err != nil {
		return nil, err
	}
	ticket := rand.Text()
	e = s.dispatch(r, c, "管理员登录", subject(c, ticket), c.Email)
	return map[string]string{"challenge": ticket}, e
}

func (s *service) complete(r p.Request) (any, error) {
	var b struct{ Challenge, Code string }
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if e := v.Limit(r, "login-code:"+s.ip(r.Request), 60, 20); e != nil {
		return nil, e
	}
	c, e := delivery.Read(r)
	if e != nil {
		return nil, e
	}
	if !c.MFA || b.Challenge == "" {
		return nil, p.Bad("请重新登录")
	}
	if e = s.codes.Check(r, "管理员登录", subject(c, b.Challenge), b.Code); e != nil {
		return nil, e
	}
	return issueAdmin(r, c)
}
