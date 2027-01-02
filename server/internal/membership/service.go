package membership

import (
	"context"
	"database/sql"
	p "sakura/server/internal/platform"
	"time"
)

var (
	errDisabled = p.Bad("暂未开放兑换")
	errStack    = p.Bad("会员有效期内无法续费")
	errInvalid  = p.Bad("激活码无效、已兑换或已过期")
)

// All redemptions lock settings, then user, then code in that order.
// Losing the race for a code must roll back the entire operation.
func activate(ctx context.Context, db p.Database, user int64, code string) (time.Time, error) {
	var end time.Time
	e := p.WithTx(ctx, db, nil, func(tx *sql.Tx) error {
		c, err := loadSettings(ctx, tx, true)
		if err != nil {
			return err
		}
		if !c.Enabled || !c.Redeem {
			return errDisabled
		}
		var prev sql.NullTime
		var active bool
		if err = tx.QueryRowContext(ctx, "select membership_expires_at,coalesce(membership_expires_at>clock_timestamp(),false) from users where id=$1 for update", user).Scan(&prev, &active); err != nil {
			return err
		}
		if active && !c.Stack {
			return errStack
		}
		var id int64
		var days int
		err = tx.QueryRowContext(ctx, `update membership_codes m set redeemed_at=clock_timestamp(),redeemed_by=$1 from membership_batches b
 where b.id=m.batch_id and m.digest=$2 and m.redeemed_at is null and m.revoked_at is null and (b.deadline is null or b.deadline>clock_timestamp()) returning m.id,b.days`, user, digest(code)).Scan(&id, &days)
		if err == sql.ErrNoRows {
			return errInvalid
		}
		if err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, `update users set membership_expires_at=greatest(clock_timestamp(),membership_expires_at)+$2::int*interval '24 hours' where id=$1 returning membership_expires_at`, user, days).Scan(&end); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "insert into membership_records(code_id,user_id,previous_end,new_end) values($1,$2,$3,$4)", id, user, prev, end)
		return err
	})
	if e != nil {
		return time.Time{}, e
	}
	return end, nil
}
