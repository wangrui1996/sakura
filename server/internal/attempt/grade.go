package attempt

import (
	"database/sql"
	p "sakura/server/internal/platform"
)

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
		Option   *int64 `json:"option_id"`
		Expected *int64 `json:"expected_option_id"`
	}
	if e = r.Decode(&b); e != nil {
		return nil, e
	}
	if b.Option == nil {
		return nil, p.Bad("请选择答案")
	}
	option := *b.Option
	var result sql.NullString
	delta := 0
	e = r.Tx(func(tx *sql.Tx) error {
		mode, status, e := locked(r, tx, id)
		if e != nil {
			return e
		}
		if exam(mode) {
			var open bool
			e = tx.QueryRowContext(r.Context(), `select exists (
    select 1 from attempt_items i join paper_items pi on pi.id=i.paper_item_id
    join paper_groups g on g.id=pi.group_id
    join attempt_sections s on s.attempt_id=i.attempt_id and s.paper_section_id=g.section_id
    where i.attempt_id=$1 and i.id=$2 and s.started_at is not null and s.submitted_at is null)`, id, item).Scan(&open)
			if e != nil {
				return e
			}
			if !open {
				return p.Conflict("仅可修改当前阶段的答案")
			}
		}
		var valid bool
		var previous sql.NullInt64
		e = tx.QueryRowContext(r.Context(), `select $3=any(i.option_order),i.selected_option_id,i.result
 from attempt_items i where i.attempt_id=$1 and i.id=$2`, id, item, option).Scan(&valid, &previous, &result)
		if e != nil {
			return e
		}
		if !valid && !(exam(mode) && option == 0) {
			return p.Bad("选项不属于本题")
		}
		if previous.Valid && previous.Int64 == option {
			return nil
		}
		// The attempt lock serializes answers with section changes. Zero means unanswered.
		if exam(mode) && b.Expected != nil && previous.Int64 != *b.Expected {
			return p.Conflict("答案已在其他页面更改，请核对后重新选择")
		}
		if status != "active" || result.Valid {
			return p.Conflict("本题已锁定")
		}
		_, e = tx.ExecContext(r.Context(), "update attempt_items set selected_option_id=nullif($1::bigint,0),answered_at=case when $1::bigint=0 then null else now() end where id=$2", option, item)
		if e != nil {
			return e
		}
		if exam(mode) {
			if !previous.Valid && option != 0 {
				delta = 1
			}
			if previous.Valid && option == 0 {
				delta = -1
			}
			return nil
		}
		if e = grade(r, tx, id, item); e != nil {
			return e
		}
		if e = tx.QueryRowContext(r.Context(), "select result from attempt_items where id=$1", item).Scan(&result); e != nil {
			return e
		}
		if result.String == "correct" {
			_, e = tx.ExecContext(r.Context(), `update user_mistakes set resolved_at=now() where user_id=$1 and question_id=(select question_id from attempt_items where id=$2) and resolved_at is null`, r.User.ID, item)
		}
		return e
	})
	if e == nil && result.Valid {
		return p.Object(r.Context(), r.DB, `select jsonb_build_object(
 'result',i.result,'correct_option_id',i.correct_option_id,
 'explanation',q.explanation,'transcript',m.transcript,
 'subtitles',coalesce((select jsonb_agg(jsonb_build_object(
    'asset_id',mm.asset_id,'role',mm.role,'start_ms',mm.start_ms,
    'end_ms',mm.end_ms,'duration_ms',a.duration_ms) order by mm.position)
    from material_media mm join media_assets a on a.id=mm.asset_id
    where mm.material_id=m.id and mm.role='subtitle'),'[]'::jsonb))
 from attempt_items i join questions q on q.id=i.question_id left join materials m on m.id=q.material_id where i.id=$1`, item)
	}
	return map[string]any{"result": nil, "answered_delta": delta}, e
}
func submit(r p.Request) (any, error) {
	id, e := r.ID("id")
	if e != nil {
		return nil, e
	}
	e = r.Tx(func(tx *sql.Tx) error {
		mode, status, e := locked(r, tx, id)
		if e != nil || status == "submitted" {
			return e
		}
		if mode == "specialized" || mode == "mistakes" || mode == "favorites" {
			return p.Conflict("请使用结束练习接口")
		}
		if exam(mode) {
			return p.Conflict("请按阶段提交考试")
		}
		return finish(r, tx, id)
	})
	if e != nil {
		return nil, e
	}
	return detail(r)
}

func finish(r p.Request, tx *sql.Tx, id int64) error {
	if e := grade(r, tx, id, nil); e != nil {
		return e
	}
	_, e := tx.ExecContext(r.Context(), "update attempts set status='submitted',exam_key_hash=null,submitted_at=clock_timestamp() where id=$1", id)
	return e
}

// 与答题共用考试记录行锁，确保最后一次提交和整卷判分在同一事务中完成。
func changeSection(submitting bool) func(p.Request) (any, error) {
	return func(r p.Request) (any, error) {
		id, e := r.ID("id")
		if e != nil {
			return nil, e
		}
		section, e := r.ID("section")
		if e != nil {
			return nil, e
		}
		e = r.Tx(func(tx *sql.Tx) error {
			mode, status, e := locked(r, tx, id)
			if e != nil {
				return e
			}
			if !exam(mode) || status != "active" {
				return p.Conflict("考试未在进行中")
			}
			var next int64
			var started, last bool
			e = tx.QueryRowContext(r.Context(), `select s.paper_section_id,s.started_at is not null,count(*) over()=1
 from attempt_sections s join paper_sections ps on ps.id=s.paper_section_id
 where s.attempt_id=$1 and s.submitted_at is null order by ps.position limit 1`, id).Scan(&next, &started, &last)
			if e != nil {
				return e
			}
			if next != section || started != submitting {
				return p.Conflict("考试阶段已变化，请刷新")
			}
			query := "update attempt_sections set started_at=clock_timestamp() where attempt_id=$1 and paper_section_id=$2"
			if submitting {
				query = "update attempt_sections set submitted_at=clock_timestamp() where attempt_id=$1 and paper_section_id=$2"
			}
			if _, e = tx.ExecContext(r.Context(), query, id, section); e != nil {
				return e
			}
			if submitting && last {
				return finish(r, tx, id)
			}
			return nil
		})
		if e != nil {
			return nil, e
		}
		return detail(r)
	}
}
