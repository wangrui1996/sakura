package attempt

import "database/sql"

// Only rows without a result participate in scoring and mistake aggregation.
func (s service) grade(tx *sql.Tx, id int64, item *int64) error {
	_, err := tx.ExecContext(s.ctx, gradeSQL, id, item, s.user.ID)
	return err
}

func (s service) finish(tx *sql.Tx, id int64) error {
	if err := s.grade(tx, id, nil); err != nil {
		return err
	}
	_, err := tx.ExecContext(s.ctx, "update attempts set status='submitted',exam_key_hash=null,submitted_at=clock_timestamp() where id=$1", id)
	return err
}

func (s service) submit(id int64) (bool, error) {
	fresh := false
	err := s.write(id, func(tx *sql.Tx, st attemptState) error {
		if !st.active() {
			return nil
		}
		if err := st.canSubmit(); err != nil {
			return err
		}
		fresh = true
		return s.finish(tx, id)
	})
	return fresh && err == nil, err
}
