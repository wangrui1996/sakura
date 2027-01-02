package account

import (
	"net/mail"
	"regexp"
	p "sakura/server/internal/platform"
	"strings"
)

var domain = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

func email(raw string) (string, error) {
	invalid := p.Bad("请输入有效邮箱，例如 123456@qq.com")
	addr := strings.TrimSpace(raw)
	if len(addr) > 254 || strings.ContainsAny(addr, "\"<> \t\r\n") {
		return "", invalid
	}
	for _, c := range addr {
		if c > 127 {
			return "", invalid
		}
	}
	addr = strings.ToLower(addr)
	a, e := mail.ParseAddress(addr)
	local, host, _ := strings.Cut(addr, "@")
	if e != nil || a.Address != addr || len(local) > 64 || !strings.Contains(host, ".") {
		return "", invalid
	}
	for _, part := range strings.Split(host, ".") {
		if !domain.MatchString(part) {
			return "", invalid
		}
	}
	return addr, nil
}
