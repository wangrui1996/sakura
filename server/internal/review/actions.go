package review

import p "sakura/server/internal/platform"

func questionAction(action func(p.Request, int64) (any, error)) func(p.Request) (any, error) {
	return func(r p.Request) (any, error) {
		id, err := r.ID("id")
		if err != nil {
			return nil, err
		}
		return action(r, id)
	}
}

func isFavorite(r p.Request, id int64) (any, error) {
	var saved bool
	err := r.DB.QueryRowContext(r.Context(), `select exists(select 1 from user_favorites where user_id=$1 and question_id=$2)`, r.User.ID, id).Scan(&saved)
	return saved, err
}

// A missing or inaccessible question yields no row. Duplicate saves still succeed.
func saveFavorite(r p.Request, id int64) (any, error) {
	var allowed bool
	err := r.DB.QueryRowContext(r.Context(), `with visible as (
   select q.id from questions q where q.id=$2 and (
    q.status='published' or (q.status='archived' and exists(
     select 1 from attempt_items i join attempts a on a.id=i.attempt_id
     where i.question_id=q.id and a.user_id=$1)))
 ), saved as (
   insert into user_favorites(user_id,question_id)
   select $1,id from visible on conflict do nothing
 ) select true from visible`, r.User.ID, id).Scan(&allowed)
	return allowed, err
}

func removeFavorite(r p.Request, id int64) (any, error) {
	_, err := r.DB.ExecContext(r.Context(), "delete from user_favorites where user_id=$1 and question_id=$2", r.User.ID, id)
	return true, err
}

func resolveMistake(r p.Request, id int64) (any, error) {
	var b struct {
		Resolved *bool `json:"resolved"`
	}
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if b.Resolved == nil {
		return nil, p.Bad("需要 resolved")
	}
	var found int64
	e := r.DB.QueryRowContext(r.Context(), "update user_mistakes set resolved_at=case when $3 then coalesce(resolved_at,now()) else null end where user_id=$1 and question_id=$2 returning question_id", r.User.ID, id, *b.Resolved).Scan(&found)
	return found, e
}
