package attempt

import (
	"database/sql"
	"encoding/json"
	p "sakura/server/internal/platform"
)

// Check ownership and load the page in one MVCC snapshot. READ COMMITTED
// could expose the next writer's answers between the two SELECTs.
func (s service) view(id int64, days int, resultOnly bool, page p.ItemPage) (json.RawMessage, error) {
	var data json.RawMessage
	opts := sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead}
	err := p.WithTx(s.ctx, s.db, &opts, func(tx *sql.Tx) error {
		state, err := s.state(tx, id, snapshotRead, days)
		if err != nil {
			return err
		}
		if err = state.canView(resultOnly); err != nil {
			return err
		}
		var window *p.ItemPage
		if state.active() && state.policy.paged {

			window = &page
		}
		data, err = loadPage(s.ctx, tx, id, s.user.ID, window)
		return err
	})
	return data, err
}

// Only for a newly committed, immutable submission. No row lock during review assembly.
func (s service) result(id int64) (json.RawMessage, error) {
	return loadPage(s.ctx, s.db, id, s.user.ID, nil)
}
