package attempt

import (
	"database/sql"
	"encoding/json"
	p "sakura/server/internal/platform"
)

func (s service) changeSection(id, section int64, submit bool, page p.ItemPage) (json.RawMessage, error) {
	var data json.RawMessage
	var final bool
	err := s.write(id, func(tx *sql.Tx, st attemptState) error {
		if !st.policy.exam || !st.active() {
			return errFinished
		}
		var next sectionState
		err := tx.QueryRowContext(s.ctx, nextSectionSQL, id).Scan(&next.id, &next.started, &next.last)
		if err == sql.ErrNoRows {
			return errStage
		}
		if err != nil {
			return err
		}
		if err = next.transition(section, submit); err != nil {
			return err
		}
		query := "update attempt_sections set started_at=clock_timestamp() where attempt_id=$1 and paper_section_id=$2"
		if submit {
			query = "update attempt_sections set submitted_at=clock_timestamp() where attempt_id=$1 and paper_section_id=$2"
		}
		if _, err = tx.ExecContext(s.ctx, query, id, section); err != nil {
			return err
		}
		final = submit && next.last
		if final {
			return s.finish(tx, id)
		}
		// Return the exact stage being acknowledged, even if a takeover is waiting.
		data, err = loadPage(s.ctx, tx, id, s.user.ID, &page)
		return err
	})
	if err != nil {
		return nil, err
	}
	if final {
		return s.result(id)
	}
	return data, nil
}
