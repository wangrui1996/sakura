package account

import (
	"net"
	"net/http"
	"strings"
)

func (s *service) ip(r *http.Request) string {
	ip, _, e := net.SplitHostPort(r.RemoteAddr)
	if e != nil {
		ip = r.RemoteAddr
	}
	chain := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for i := len(chain) - 1; i >= 0; i-- {
		trusted := false
		for _, b := range s.trusted {
			if b.Contains(net.ParseIP(ip)) {
				trusted = true
				break
			}
		}
		if !trusted {
			break
		}
		next := net.ParseIP(strings.TrimSpace(chain[i]))
		if next == nil {
			break
		}
		ip = next.String()
	}
	return ip
}
