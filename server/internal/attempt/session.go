package attempt

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	p "sakura/server/internal/platform"
	"strconv"
)

type examSession struct {
	Version int64  `json:"session_version"`
	Key     string `json:"session_key"`
}

func replaced() error {
	return p.CodedFailure{Failure: p.Failure{Status: 409, Msg: "本场考试已在其他页面或设备继续"}, Code: "EXAM_SESSION_REPLACED"}
}

// A random claim key is generated once per explicit action. Only its digest
// is persisted. Retrying a superseded claim must never evict the new owner.
func claim(r p.Request, tx *sql.Tx, id int64) (*examSession, error) {
	key := r.Header.Get("X-Claim-Key")
	if key == "" {
		key = rand.Text()
	} else if raw, e := hex.DecodeString(key); e != nil || len(raw) != 32 {
		return nil, p.Bad("接管标识无效")
	}
	digest := sha256.Sum256([]byte(key))
	var version int64
	var current, repeated bool
	e := tx.QueryRowContext(r.Context(), `select session_version,
 coalesce(exam_scope=$3 and exam_key_hash=sha256(convert_to($4,'UTF8')) and session_version::text=$5,false),
 coalesce(exam_scope=$3 and exam_key_hash=$6,false)
 from attempts where id=$1 and user_id=$2 and status='active' and mode in ('past_exam','mock_exam') for update`,
		id, r.User.ID, r.User.Scope, r.Header.Get("X-Exam-Key"), r.Header.Get("X-Exam-Version"), digest[:]).Scan(&version, &current, &repeated)
	if e == sql.ErrNoRows {
		return nil, p.Conflict("考试已结束或不可接管")
	}
	if e != nil {
		return nil, e
	}
	if repeated {
		return &examSession{Version: version, Key: key}, nil
	}
	action := r.Header.Get("X-Exam-Resume")
	if action == "refresh" && !current {
		return nil, replaced()
	}
	issued := version + 1
	// Rotate the writer key on resume, preserving the draft namespace. Copied
	// tabs without Web Locks can no longer keep writing with the previous key.
	if current && (action == "refresh" || action == "continue") {
		issued = version
	}
	res, e := tx.ExecContext(r.Context(), `insert into exam_claims(scope,request_id,attempt_id,version) values($1,$2,$3,$4)
 on conflict(scope,request_id) do nothing`, r.User.Scope, digest[:], id, issued)
	if e != nil {
		return nil, e
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, replaced()
	}
	_, e = tx.ExecContext(r.Context(), `update attempts set session_version=$2,exam_key_hash=$3,exam_scope=$4 where id=$1`, id, issued, digest[:], r.User.Scope)
	return &examSession{Version: issued, Key: key}, e
}

type entry struct {
	ID      int64           `json:"id"`
	Session *examSession    `json:"exam_session,omitempty"`
	Attempt json.RawMessage `json:"attempt,omitempty"`
}

func (out *entry) open(r p.Request, tx *sql.Tx) error {
	var e error
	out.Session, e = claim(r, tx, out.ID)
	if e != nil {
		return e
	}
	page, e := r.ItemPage()
	if e != nil {
		return e
	}
	out.Attempt, e = p.Object(r.Context(), tx, detailSQL, out.ID, r.User.ID, page.Offset, page.Limit)
	return e
}

func takeover(r p.Request) (any, error) {
	id, e := r.ID("id")
	if e != nil {
		return nil, e
	}
	out := entry{ID: id}
	e = r.Tx(func(tx *sql.Tx) error { return out.open(r, tx) })
	return struct {
		*examSession
		Attempt json.RawMessage `json:"attempt"`
	}{out.Session, out.Attempt}, e
}

type reader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Heartbeats never lock or fetch item data. Writes validate after acquiring the lock.
func readSession(r p.Request, db reader, id int64, lock bool) (mode, status string, err error) {
	query := `select mode,status,session_version,
 coalesce(exam_scope=$4 and exam_key_hash=sha256(convert_to($3,'UTF8')),false)
 from attempts where id=$1 and user_id=$2`
	if lock {
		query += " for update"
	}
	var version int64
	var matches bool
	err = db.QueryRowContext(r.Context(), query, id, r.User.ID, r.Header.Get("X-Exam-Key"), r.User.Scope).Scan(&mode, &status, &version, &matches)
	if err == nil && exam(mode) && status == "active" && (!matches || strconv.FormatInt(version, 10) != r.Header.Get("X-Exam-Version")) {
		err = replaced()
	}
	return
}

func locked(r p.Request, tx *sql.Tx, id int64) (string, string, error) {
	return readSession(r, tx, id, true)
}

func heartbeat(r p.Request) (any, error) {
	id, e := r.ID("id")
	if e != nil {
		return nil, e
	}
	mode, status, e := readSession(r, r.DB, id, false)
	if e != nil {
		return nil, e
	}
	return map[string]bool{"active": exam(mode) && status == "active"}, nil
}
