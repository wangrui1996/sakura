package platform

import (
	"crypto/hmac"
	"crypto/sha256"
	"net/http"
	"os"
	"strconv"
)

// Bind sessions to the deployment password without storing it in PostgreSQL.
func AdminHash(token []byte) []byte {
	key := os.Getenv("ADMIN_TOKEN")
	if key == "" || len(token) == 0 {
		return nil
	}
	h := hmac.New(sha256.New, []byte(key))
	h.Write(token)
	return h.Sum(nil)
}
func (a API) Admin(method, path string, h Handler) {
	a.AdminLimit(method, path, 64<<10, h)
}
func (a API) AdminLimit(method, path string, n int64, h Handler) {
	a.RouteLimit(method+" /api/v1/admin/"+path, false, n, func(r Request) (any, error) {
		if r.User.Role == "" {
			return nil, Failure{401, "请先登录"}
		}
		if r.User.Role != "admin" {
			return nil, Failure{http.StatusForbidden, "需要管理员权限"}
		}
		return h(r)
	})
}
func (r Request) Page() int {
	n, _ := strconv.Atoi(r.URL.Query().Get("page"))
	return (min(1000000, max(1, n)) - 1) * 30
}
