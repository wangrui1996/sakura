package attempt

import (
	"database/sql"
	p "sakura/server/internal/platform"
)

func locked(r p.Request, tx *sql.Tx, id int64) (mode, status string, err error) {
	err = tx.QueryRowContext(r.Context(), "select mode,status from attempts where id=$1 and user_id=$2 for update", id, r.User.ID).Scan(&mode, &status)
	return
}
func grade(r p.Request, tx *sql.Tx, attemptID int64, itemID any) error {
	_, err := tx.ExecContext(r.Context(), `with graded as (
 update attempt_items i set result=case when i.selected_option_id is null then 'unanswered' when i.selected_option_id=i.correct_option_id then 'correct' else 'wrong' end
 where i.attempt_id=$1 and ($2::bigint is null or i.id=$2) and i.result is null returning i.question_id,i.result)
 insert into user_mistakes(user_id,question_id,wrong_count,last_wrong_at)
 select $3,question_id,count(*)::int,now() from graded where result='wrong' group by question_id order by question_id
 on conflict(user_id,question_id) do update set wrong_count=user_mistakes.wrong_count+excluded.wrong_count,last_wrong_at=excluded.last_wrong_at,resolved_at=null`, attemptID, itemID, r.User.ID)
	return err
}
func answer(r p.Request) (any, error) {
	id, e := r.ID("id")
	if e != nil {
		return nil, e
	}
	item, e := r.ID("item")
	if e != nil {
		return nil, e
	}
	var b struct {
		Option int64 `json:"option_id"`
	}
	if e = r.Decode(&b); e != nil {
		return nil, e
	}
	var result sql.NullString
	e = r.Tx(func(tx *sql.Tx) error {
		mode, status, e := locked(r, tx, id)
		if e != nil {
			return e
		}
		var valid, open bool
		var previous sql.NullInt64
		e = tx.QueryRowContext(r.Context(), `select $3=any(i.option_order),i.selected_option_id,i.result,(s.id is null or (clock_timestamp()>=s.started_at and clock_timestamp()<s.deadline_at))
 from attempt_items i left join paper_items pi on pi.id=i.paper_item_id left join paper_groups g on g.id=pi.group_id left join attempt_sections s on s.paper_section_id=g.section_id and s.attempt_id=i.attempt_id where i.attempt_id=$1 and i.id=$2`, id, item, b.Option).Scan(&valid, &previous, &result, &open)
		if e != nil {
			return e
		}
		if !valid {
			return p.Bad("选项不属于本题")
		}
		if previous.Valid && previous.Int64 == b.Option {
			return nil
		}
		if status != "active" || result.Valid || !open {
			return p.Conflict("本题已锁定")
		}
		_, e = tx.ExecContext(r.Context(), "update attempt_items set selected_option_id=$1,answered_at=now() where id=$2", b.Option, item)
		if e != nil {
			return e
		}
		if exam(mode) {
			return nil
		}
		if e = grade(r, tx, id, item); e != nil {
			return e
		}
		return tx.QueryRowContext(r.Context(), "select result from attempt_items where id=$1", item).Scan(&result)
	})
	var value any
	if result.Valid {
		value = result.String
	}
	return map[string]any{"result": value}, e
}
func submit(r p.Request) (any, error) {
	id, e := r.ID("id")
	if e != nil {
		return nil, e
	}
	e = r.Tx(func(tx *sql.Tx) error {
		_, status, e := locked(r, tx, id)
		if e != nil || status == "submitted" {
			return e
		}
		if e = grade(r, tx, id, nil); e != nil {
			return e
		}
		_, e = tx.ExecContext(r.Context(), "update attempts set status='submitted',submitted_at=now() where id=$1", id)
		return e
	})
	if e != nil {
		return nil, e
	}
	return detail(r)
}
