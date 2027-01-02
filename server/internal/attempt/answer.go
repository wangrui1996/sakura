package attempt

import (
	"database/sql"
	p "sakura/server/internal/platform"
)

type itemState struct {
	valid        bool
	previous     int64
	graded, open bool
}

func (i itemState) change(st attemptState, option int64, expected *int64) (bool, error) {
	if !st.active() {
		return false, errLocked
	}
	if !i.open {
		return false, errStage
	}
	if !i.valid && !(st.policy.exam && option == 0) {
		return false, p.Bad("选项不属于本题")
	}
	// An identical retry returns the first grade without incrementing mistakes.
	if i.previous == option {
		if !st.policy.exam && !i.graded {
			return false, errLocked
		}
		return false, nil
	}
	if st.policy.exam && expected != nil && *expected != i.previous {
		return false, errConflict
	}
	if i.graded {
		return false, errLocked
	}
	return true, nil
}

func (s service) answer(id, item, option int64, expected *int64) (any, error) {
	var immediate bool
	delta := 0
	err := s.write(id, func(tx *sql.Tx, st attemptState) error {
		var i itemState
		immediate = !st.policy.exam
		err := tx.QueryRowContext(s.ctx, answerSQL, id, item, option, st.policy.exam).Scan(&i.valid, &i.previous, &i.graded, &i.open)
		if err != nil {
			return err
		}
		change, err := i.change(st, option, expected)
		if err != nil || !change {
			return err
		}
		_, err = tx.ExecContext(s.ctx, "update attempt_items set selected_option_id=nullif($1::bigint,0),answered_at=case when $1::bigint=0 then null else now() end where id=$2", option, item)
		if err != nil {
			return err
		}
		if immediate {
			return s.grade(tx, id, &item)
		}
		if i.previous == 0 {
			delta = 1
		} else if option == 0 {
			delta = -1
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if immediate {
		return p.Object(s.ctx, s.db, feedbackSQL, item)
	}
	return map[string]any{"result": nil, "answered_delta": delta}, nil
}
