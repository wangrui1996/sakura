package membership

import (
	p "sakura/server/internal/platform"
)

func myMembership(r p.Request) (any, error) {
	return p.Object(r.Context(), r.DB, `select json_build_object('expires',membership_expires_at,'active',coalesce(membership_expires_at>now(),false),
 'records',array(select row_to_json(x) from (select c.suffix,b.days,h.created_at,h.new_end from membership_records h join membership_codes c on c.id=h.code_id join membership_batches b on b.id=c.batch_id where h.user_id=$1 order by h.created_at desc limit 30 offset $2)x)) from users where id=$1`, r.User.ID, r.Page())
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
