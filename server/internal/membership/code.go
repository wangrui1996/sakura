package membership

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	p "sakura/server/internal/platform"
	"strings"
	"time"
)

const alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

func newCode() string {
	var buf [24]byte
	rand.Read(buf[:])
	var out strings.Builder
	out.WriteString("SK")
	for i, v := range buf {
		if i%4 == 0 {
			out.WriteByte('-')
		}
		out.WriteByte(alphabet[v&31])
	}
	return out.String()
}

func digest(code string) []byte {
	clean := strings.NewReplacer("-", "", " ", "", "\n", "", "\r", "", "\t", "").Replace(strings.ToUpper(code))
	sum := sha256.Sum256([]byte(clean))
	return sum[:]
}

func generate(r p.Request) (any, error) {
	var b struct {
		Name, Channel, Note string
		Count, Days         int
		Deadline            *time.Time
	}
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if b.Count < 1 || b.Count > 1000 || b.Days < 1 || b.Days > 36500 || strings.TrimSpace(b.Name) == "" || b.Deadline != nil && !b.Deadline.After(time.Now()) {
		return nil, p.Bad("请检查批次名称、数量（1–1000）、天数及截止时间")
	}
	codes := make([]string, b.Count)
	e := r.Tx(func(tx *sql.Tx) error {
		var id int64
		if e := tx.QueryRowContext(r.Context(), `insert into membership_batches(name,channel,note,days,deadline) values($1,$2,$3,$4,$5) returning id`, b.Name, b.Channel, b.Note, b.Days, b.Deadline).Scan(&id); e != nil {
			return e
		}
		digests := make([][]byte, len(codes))
		suffixes := make([]string, len(codes))
		for i := range codes {
			code := newCode()
			codes[i] = code
			digests[i] = digest(code)
			suffixes[i] = code[len(code)-4:]
		}
		_, err := tx.ExecContext(r.Context(), `insert into membership_codes(batch_id,digest,suffix)
 select $1,digest,suffix from unnest($2::bytea[],$3::text[]) as codes(digest,suffix)`, id, digests, suffixes)
		return err
	})
	if e != nil {
		return nil, e
	}
	return codes, nil
}

func revoke(r p.Request) (any, error) {
	id, e := r.ID("id")
	if e != nil {
		return nil, e
	}
	res, e := r.DB.ExecContext(r.Context(), "update membership_codes set revoked_at=now() where id=$1 and redeemed_at is null and revoked_at is null", id)
	if e != nil {
		return nil, e
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, p.Conflict("无法作废该激活码")
	}
	return true, nil
}
