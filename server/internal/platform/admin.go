package platform

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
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

// UpdateSetting checks the singleton row and any preconditions in the UPDATE.
// Callers can pass the guarded connection or an existing transaction.
func UpdateSetting(ctx context.Context, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, rejected error, query string, args ...any) error {
	res, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return rejected
	}
	return nil
}
