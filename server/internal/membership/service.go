package membership

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
	"slices"
	"strings"
	"time"
)

type Benefits struct {
	Analysis    string `json:"analysis_access"`
	Audio       string `json:"audio_access"`
	Statistics  string `json:"statistics_access"`
	HistoryDays int    `json:"history_days"`
}

func (b Benefits) valid() bool {
	return slices.Contains([]string{"public", "login", "member"}, b.Audio) &&
		slices.Contains([]string{"public", "login", "member"}, b.Analysis) &&
		slices.Contains([]string{"login", "member"}, b.Statistics) &&
		slices.Contains([]int{0, 7, 30, 90}, b.HistoryDays)
}

type Settings struct {
	Benefits                        Benefits `json:"benefits"`
	Enabled, Redeem, Stack, Show    bool
	Name, Description, How, Success string
}

func Snapshot(r p.Request) (Settings, error) {
	var data []byte
	e := r.DB.QueryRowContext(r.Context(), "select config from membership_settings").Scan(&data)
	return parse(data, e)
}
func defaults() Settings {
	return Settings{Redeem: true, Stack: true, Show: true, Name: "会员", Success: "会员激活成功", Benefits: Benefits{Analysis: "public", Audio: "member", Statistics: "member", HistoryDays: 30}}
}
func parse(data []byte, e error) (Settings, error) {
	c := defaults()
	if e == nil {
		e = json.Unmarshal(data, &c)
	}
	return c, e
}
func Register(a p.API) {
	a.Admin("GET", "membership", func(r p.Request) (any, error) { return Snapshot(r) })
	a.Admin("PUT", "membership", func(r p.Request) (any, error) {
		c := defaults()
		if e := r.Decode(&c); e != nil {
			return nil, e
		}
		if strings.TrimSpace(c.Name) == "" || len([]rune(c.Name)) > 20 {
			return nil, p.Bad("请填写 20 字以内的会员名称")
		}
		if !c.Benefits.valid() {
			return nil, p.Bad("请检查精读、音频、详细统计或历史记录设置")
		}
		data, _ := json.Marshal(c)
		_, e := r.DB.ExecContext(r.Context(), "update membership_settings set config=$1", data)
		return true, e
	})
	a.Admin("POST", "codes", generate)
	a.Admin("POST", "codes/{id}/revoke", func(r p.Request) (any, error) {
		id, e := r.ID("id")
		if e != nil {
			return nil, e
		}
		res, e := r.DB.ExecContext(r.Context(), "update membership_codes set revoked_at=now() where id=$1 and redeemed_at is null and revoked_at is null", id)
		if e != nil {
			return nil, e
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return nil, p.Conflict("无法作废该激活码")
		}
		return true, nil
	})
	a.Admin("GET", "codes", list(false))
	a.Admin("GET", "records", list(true))
	a.Route("POST /api/v1/me/redeem", true, redeem)
	a.Route("GET /api/v1/me/membership", true, func(r p.Request) (any, error) {
		return p.Object(r.Context(), r.DB, `select json_build_object('expires',membership_expires_at,'active',coalesce(membership_expires_at>now(),false),
 'records',array(select row_to_json(x) from (select c.suffix,b.days,h.created_at,h.new_end from membership_records h join membership_codes c on c.id=h.code_id join membership_batches b on b.id=c.batch_id where h.user_id=$1 order by h.created_at desc limit 30 offset $2)x)) from users where id=$1`, r.User.ID, r.Page())
	})
}
func list(records bool) p.Handler {
	return func(r p.Request) (any, error) {
		q := r.URL.Query()
		return r.List(`with rows as(select c.id,c.suffix,b.name,b.channel,b.days,b.deadline,b.note,b.id batch,u.login_name,c.redeemed_at,h.previous_end,h.new_end,
 case when c.redeemed_at is not null then 'used' when revoked_at is not null then 'revoked' when b.deadline<=now() then 'expired' else 'unused' end state
 from membership_codes c join membership_batches b on b.id=c.batch_id left join users u on u.id=c.redeemed_by left join membership_records h on h.code_id=c.id)
 select *,count(*) over() total from rows where (not $1 or state='used') and ($2='' or state=$2)
 and ($3='' or concat_ws(' ',name,channel,login_name,suffix,batch) ilike '%'||$3||'%') order by case when $1 then redeemed_at end desc,id desc limit 30 offset $4`, records, q.Get("state"), q.Get("q"), r.Page())
	}
}

const alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

func newCode() string {
	var buf [24]byte
	rand.Read(buf[:])
	var out strings.Builder
	out.WriteString("SK")
	for i, v := range buf {
		if i%4 == 0 {
			out.WriteByte('-')
		}
		out.WriteByte(alphabet[v&31])
	}
	return out.String()
}
func digest(code string) []byte {
	clean := strings.NewReplacer("-", "", " ", "", "\n", "", "\r", "", "\t", "").Replace(strings.ToUpper(code))
	sum := sha256.Sum256([]byte(clean))
	return sum[:]
}
func generate(r p.Request) (any, error) {
	var b struct {
		Name, Channel, Note string
		Count, Days         int
		Deadline            *time.Time
	}
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if b.Count < 1 || b.Count > 1000 || b.Days < 1 || b.Days > 36500 || strings.TrimSpace(b.Name) == "" || b.Deadline != nil && !b.Deadline.After(time.Now()) {
		return nil, p.Bad("请检查批次名称、数量（1–1000）、天数及截止时间")
	}
	codes := make([]string, b.Count)
	e := r.Tx(func(tx *sql.Tx) error {
		var id int64
		if e := tx.QueryRowContext(r.Context(), `insert into membership_batches(name,channel,note,days,deadline) values($1,$2,$3,$4,$5) returning id`, b.Name, b.Channel, b.Note, b.Days, b.Deadline).Scan(&id); e != nil {
			return e
		}
		for i := range codes {
			code := newCode()
			codes[i] = code
			if _, e := tx.ExecContext(r.Context(), "insert into membership_codes(batch_id,digest,suffix) values($1,$2,$3)", id, digest(code), code[len(code)-4:]); e != nil {
				return e
			}
		}
		return nil
	})
	return codes, e
}
func redeem(r p.Request) (any, error) {
	var b struct{ Code string }
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if e := v.Limit(r, fmt.Sprintf("redeem:%d", r.User.ID), 60, 10); e != nil {
		return nil, e
	}
	var end time.Time
	e := r.Tx(func(tx *sql.Tx) error {
		ctx := r.Context()
		var data []byte
		err := tx.QueryRowContext(ctx, "select config from membership_settings for share").Scan(&data)
		c, err := parse(data, err)
		if err != nil {
			return err
		}
		if !c.Enabled || !c.Redeem {
			return p.Bad("暂未开放兑换")
		}
		var prev sql.NullTime
		var active bool
		if err = tx.QueryRowContext(ctx, "select membership_expires_at,coalesce(membership_expires_at>now(),false) from users where id=$1 for update", r.User.ID).Scan(&prev, &active); err != nil {
			return err
		}
		if active && !c.Stack {
			return p.Bad("会员有效期内无法续费")
		}
		var id int64
		var days int
		err = tx.QueryRowContext(ctx, `update membership_codes m set redeemed_at=now(),redeemed_by=$1 from membership_batches b
 where b.id=m.batch_id and m.digest=$2 and m.redeemed_at is null and m.revoked_at is null and (b.deadline is null or b.deadline>clock_timestamp()) returning m.id,b.days`, r.User.ID, digest(b.Code)).Scan(&id, &days)
		if err == sql.ErrNoRows {
			return p.Bad("激活码无效、已兑换或已过期")
		}
		if err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, `update users set membership_expires_at=greatest(now(),membership_expires_at)+$2::int*interval '24 hours' where id=$1 returning membership_expires_at`, r.User.ID, days).Scan(&end); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "insert into membership_records(code_id,user_id,previous_end,new_end) values($1,$2,$3,$4)", id, r.User.ID, prev, end)
		return err
	})
	return end, e
}
