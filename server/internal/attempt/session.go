package attempt

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	p "sakura/server/internal/platform"
)

// A random claim key is generated once per explicit action. Only its digest
// is persisted. Retrying a superseded claim must never evict the new owner.
type claimInput struct {
	key, action string
	page        p.ItemPage
}

func parseClaim(r p.Request) (claimInput, error) {
	page, err := r.ItemPage()
	return claimInput{r.Header.Get("X-Claim-Key"), r.Header.Get("X-Exam-Resume"), page}, err
}

func (s service) claim(tx *sql.Tx, id int64, in claimInput) (*examSession, error) {
	key := in.key
	if key == "" {
		key = rand.Text()
	} else if raw, e := hex.DecodeString(key); e != nil || len(raw) != 32 {
		return nil, p.Bad("接管标识无效")
	}
	digest := sha256.Sum256([]byte(key))
	var version int64
	var current, repeated bool
	e := tx.QueryRowContext(s.ctx, claimSQL,
		id, s.user.ID, s.user.Scope, s.key, s.version, digest[:]).Scan(&version, &current, &repeated)
	if e == sql.ErrNoRows {
		return nil, p.BusinessError(409, "EXAM_FINISHED", "考试已结束或不可接管")
	}
	if e != nil {
		return nil, e
	}
	if repeated {
		return &examSession{Version: version, Key: key}, nil
	}
	action := in.action
	// Passive recovery may only replay the current receipt.
	if action == "recover" || (action == "refresh" && !current) {
		return nil, replaced()
	}
	issued := version + 1
	// Rotate the writer key on resume, preserving the draft namespace. Copied
	// tabs without Web Locks can no longer keep writing with the previous key.
	if current && (action == "refresh" || action == "continue") {
		issued = version
	}
	res, e := tx.ExecContext(s.ctx, `insert into exam_claims(scope,request_id,attempt_id,version) values($1,$2,$3,$4)
 on conflict(scope,request_id) do nothing`, s.user.Scope, digest[:], id, issued)
	if e != nil {
		return nil, e
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, replaced()
	}
	_, e = tx.ExecContext(s.ctx, `update attempts set session_version=$2,exam_key_hash=$3,exam_scope=$4 where id=$1`, id, issued, digest[:], s.user.Scope)
	return &examSession{Version: issued, Key: key}, e
}

func (s service) open(tx *sql.Tx, out *entry, in claimInput) error {
	var e error
	out.Session, e = s.claim(tx, out.ID, in)
	if e != nil {
		return e
	}
	out.Attempt, e = loadPage(s.ctx, tx, out.ID, s.user.ID, &in.page)
	return e
}

func takeover(r p.Request) (any, error) {
	id, e := r.ID("id")
	if e != nil {
		return nil, e
	}
	in, e := parseClaim(r)
	if e != nil {
		return nil, e
	}
	s := newService(r)
	out := entry{ID: id}
	e = s.transaction(func(tx *sql.Tx) error { return s.open(tx, &out, in) })
	return struct {
		*examSession
		Attempt json.RawMessage `json:"attempt"`
	}{out.Session, out.Attempt}, e
}

func heartbeat(r p.Request) (any, error) {
	id, e := r.ID("id")
	if e != nil {
		return nil, e
	}
	state, e := newService(r).state(r.DB, id, probeRead, 0)
	if e != nil {
		return nil, e
	}
	state.phase.Active = state.policy.exam && state.active()
	return state.phase, nil
}
