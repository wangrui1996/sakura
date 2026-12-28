package console

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	p "sakura/server/internal/platform"
	"strings"
)

func Register(a p.API) {
	a.Admin("GET", "overview", func(r p.Request) (any, error) {
		return p.Object(r.Context(), r.DB, `with d as(select date_trunc('day',now(),'Asia/Shanghai') as since)
 select json_build_object('total',count(*),'today',count(*) filter(where created_at>=since),'online',count(*) filter(where last_active_at>now()-interval '5 minutes'),'active',count(*) filter(where last_active_at>=since),'verified',count(*) filter(where email_verified),'members',count(*) filter(where membership_expires_at>now())) from users,d`)
	})
	a.Admin("GET", "users", users)
	a.Admin("GET", "import", func(r p.Request) (any, error) {
		return p.Object(r.Context(), r.DB, `select json_build_object('enabled',import_enabled,'suffix',suffix,'modified',modified,'used',last_used) from console_settings`)
	})
	a.Admin("POST", "generate", func(r p.Request) (any, error) {
		b := make([]byte, 32)
		rand.Read(b)
		return "sk_import_" + hex.EncodeToString(b), nil
	})
	a.Admin("PUT", "import", func(r p.Request) (any, error) {
		var b struct {
			Enabled bool
			Token   string
		}
		if e := r.Decode(&b); e != nil {
			return nil, e
		}
		if b.Token == "" {
			res, e := r.DB.ExecContext(r.Context(), `update console_settings set import_enabled=$1,modified=now() where not $1 or import_hash is not null`, b.Enabled)
			if e != nil {
				return nil, e
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return nil, p.Bad("请设置导入令牌")
			}
			return true, nil
		}
		if len(b.Token) < 32 || len(b.Token) > 256 || strings.IndexFunc(b.Token, func(c rune) bool { return c < 33 || c > 126 }) >= 0 {
			return nil, p.Bad("请输入 32–256 位可见 ASCII 字符")
		}
		sum := sha256.Sum256([]byte(b.Token))
		_, e := r.DB.ExecContext(r.Context(), `update console_settings set import_enabled=$1,import_hash=$2,suffix=$3,modified=now(),last_used=null`, b.Enabled, sum[:], b.Token[len(b.Token)-4:])
		return true, e
	})
}
func users(r p.Request) (any, error) {
	q := r.URL.Query()
	order := map[string]string{"login": "last_login_at desc nulls last", "old": "created_at asc", "recent": "created_at desc"}[q.Get("sort")]
	if order == "" {
		order = "created_at desc"
	}
	return r.List(`select id,login_name,email,target_level,email_verified,created_at,last_login_at,last_active_at,membership_expires_at,coalesce(membership_expires_at>now(),false) as member,count(*) over() as total from users where
 ($1='' or id::text=$1 or login_name ilike '%'||$1||'%' or email ilike '%'||$1||'%')
 and ($2='' or email_verified::text=$2) and ($3='' or coalesce(membership_expires_at>now(),false)::text=$3) order by `+order+`,id desc limit 30 offset $4`, strings.TrimSpace(q.Get("q")), q.Get("verified"), q.Get("member"), r.Page())
}
