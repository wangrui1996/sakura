package attempt

import (
	"context"
	"encoding/json"
	p "sakura/server/internal/platform"
	"strings"
)

type accessPath uint8

const (
	snapshotRead accessPath = iota
	writeLock
	probeRead
)

var heartbeatSQL = strings.NewReplacer("/*phase*/", ",coalesce(s.section,0),coalesce(s.state,'finished'),s.revision", "/*probe*/", probeSQL).Replace(sessionSQL)

func (s service) state(db p.Queryer, id int64, path accessPath, days int) (attemptState, error) {
	var st attemptState
	var matches bool
	query := sessionSQL
	dest := []any{&st.mode, &st.status, &matches, &st.expired}
	switch path {
	case writeLock:
		query += " FOR UPDATE OF a"
	case probeRead:
		query = heartbeatSQL
		dest = append(dest, &st.phase.Section, &st.phase.Status, &st.phase.Revision)
	}
	err := db.QueryRowContext(s.ctx, query, id, s.user.ID, s.key, s.user.Scope, s.version, days).Scan(dest...)
	if err != nil {
		return st, err
	}
	st.policy, err = policyFor(st.mode)
	if err == nil && st.policy.exam && st.active() && !matches {
		return st, replaced()
	}
	return st, err
}

// A nil page requests the full review. A zero limit requests the index alone.
func loadPage(ctx context.Context, db p.Queryer, id, user int64, page *p.ItemPage) (json.RawMessage, error) {
	var offset int
	var limit *int
	if page != nil {
		offset, limit = page.Offset, &page.Limit
	}
	return p.Object(ctx, db, detailSQL, id, user, offset, limit)
}
