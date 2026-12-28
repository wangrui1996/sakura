package notice

import (
	"database/sql"
	p "sakura/server/internal/platform"
)

func Register(a p.API) {
	a.Route("GET /api/v1/notice", false, Current)
	a.Route("POST /api/v1/notice/{id}/read", true, func(r p.Request) (any, error) {
		id, e := r.ID("id")
		if e != nil {
			return nil, e
		}
		_, e = r.DB.ExecContext(r.Context(), "insert into notice_reads(notice_id,user_id) select id,$2 from notices where id=$1 and active on conflict do nothing", id, r.User.ID)
		return true, e
	})
	a.Admin("GET", "notices", func(r p.Request) (any, error) {
		// Keep the active announcement visible on every page without duplicating it in history.
		return p.Object(r.Context(), r.DB, `
 with visible as (
   select * from notices where active
   union all
   (select * from notices where not active order by id desc limit 30 offset $1)
 ), counted as (
   select v.*, (select count(*) from notice_reads where notice_id=v.id) as reads from visible v
 )
 select json_build_object(
   'active',(select row_to_json(c) from counted c where active),
   'rows',array(select row_to_json(c) from counted c where not active order by id desc),
   'total',(select count(*) from notices where not active)
 )`, r.Page())
	})
	a.Admin("POST", "notices", save)
	a.Admin("PUT", "notices/{id}", save)
	a.Admin("POST", "notices/{id}/{action}", func(r p.Request) (any, error) {
		id, e := r.ID("id")
		if e != nil {
			return nil, e
		}
		return true, write(r, func(tx *sql.Tx) error {
			switch r.PathValue("action") {
			case "publish":
				return publish(r, tx, id)
			case "withdraw":
				_, e = tx.ExecContext(r.Context(), "update notices set active=false where id=$1", id)
			case "delete":
				_, e = tx.ExecContext(r.Context(), "delete from notices where id=$1", id)
			default:
				return p.Bad("无效操作")
			}
			return e
		})
	})
}
func write(r p.Request, fn func(*sql.Tx) error) error {
	return r.Tx(func(tx *sql.Tx) error {
		if _, e := tx.ExecContext(r.Context(), "select pg_advisory_xact_lock(73216032)"); e != nil {
			return e
		}
		return fn(tx)
	})
}
func publish(r p.Request, tx *sql.Tx, id int64) error {
	if _, e := tx.ExecContext(r.Context(), "update notices set active=false where active"); e != nil {
		return e
	}
	return tx.QueryRowContext(r.Context(), "update notices set active=true,published_at=now() where id=$1 and published_at is null returning id", id).Scan(&id)
}

func Current(r p.Request) (any, error) {
	return p.Object(r.Context(), r.DB, `select coalesce((select json_build_object('id',id,'title',title,'content',content,'kind',kind,'link_url',link_url,'link_text',link_text,'published_at',published_at) from notices where active and not exists(select from notice_reads where notice_id=notices.id and user_id=$1)),'null'::json)`, r.User.ID)
}
