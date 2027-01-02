// Package verification manages expiring codes, atomic consumption and request quotas.
package verification

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	p "sakura/server/internal/platform"
	"strings"
)

// Each API process owns its ephemeral verification key. Restarting invalidates
// outstanding challenges, without changing passwords or login sessions.
type Store struct{ key [32]byte }

func NewStore() (Store, error) {
	var s Store
	_, err := rand.Read(s.key[:])
	return s, err
}

func Digits(n int) (string, error) {
	v, e := rand.Int(rand.Reader, big.NewInt(int64Pow10(n)))
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%0*d", n, v), nil
}
func int64Pow10(n int) int64 {
	v := int64(1)
	for range n {
		v *= 10
	}
	return v
}
func (s Store) digest(purpose, subject, code string) []byte {
	m := hmac.New(sha256.New, s.key[:])
	fmt.Fprintf(m, "%s\x00%s\x00%s", purpose, subject, code)
	return m.Sum(nil)
}
func (s Store) Put(r p.Request, purpose, subject, code string, tries, seconds int) error {
	_, e := r.DB.ExecContext(r.Context(), `insert into auth_challenges values($1,$2,$3,$4,now()+make_interval(secs=>$5))
 on conflict(purpose,subject) do update set digest=excluded.digest,remaining=excluded.remaining,expires_at=excluded.expires_at`, purpose, subject, s.digest(purpose, subject, code), tries, seconds)
	return e
}

// One statement consumes a correct code or deducts an attempt even if the caller later fails.
func (s Store) Check(r p.Request, purpose, subject, code string) error {
	var ok bool
	e := r.DB.QueryRowContext(r.Context(), `update auth_challenges set remaining=case when digest=$3 then 0 else remaining-1 end
 where purpose=$1 and subject=$2 and expires_at>now() and remaining>0 returning digest=$3`, purpose, subject, s.digest(purpose, subject, strings.TrimSpace(code))).Scan(&ok)
	if errors.Is(e, sql.ErrNoRows) || e == nil && !ok {
		if purpose == "image" {
			return p.Bad("图形验证码错误或已过期，请重新输入")
		}
		return p.Bad("邮箱验证码错误或已失效，请检查邮箱和验证码")
	}
	return e
}
func hit(r p.Request, key string, seconds int) (int, int, error) {
	var count, wait int
	e := r.DB.QueryRowContext(r.Context(), `insert into auth_limits values($1,1,now()+make_interval(secs=>$2))
 on conflict(bucket) do update set hits=case when auth_limits.expires_at<=now() then 1 else auth_limits.hits+1 end,
 expires_at=case when auth_limits.expires_at<=now() then excluded.expires_at else auth_limits.expires_at end returning hits,greatest(1,ceil(extract(epoch from expires_at-now()))::int)`, key, seconds).Scan(&count, &wait)
	return count, wait, e
}
func Limit(r p.Request, key string, seconds, max int) error {
	n, wait, e := hit(r, key, seconds)
	if e != nil {
		return e
	}
	if n > max {
		return r.RateLimited(wait)
	}
	return nil
}
