package attempt

import (
	"context"
	"database/sql"
	"encoding/json"
)

type sequenceState struct {
	filter   string
	resume   int64
	excluded []int64
}

// 顺序练习以最近一次重开为分界。只跳过本轮已提交的题目，调整每批数量不清空进度。
func practiceState(ctx context.Context, tx *sql.Tx, user int64, level string, b startInput) (sequenceState, error) {
	state := sequenceState{excluded: []int64{}}
	key, err := json.Marshal(map[string]any{
		"skill": b.Skill, "type_code": b.Type, "sources": b.Sources, "random": b.Random,
		"by_material": b.MaterialLimit != 0, "restart": b.Restart,
	})
	if err != nil {
		return state, err
	}
	state.filter = string(key)
	if b.Random {
		return state, nil
	}
	// 同一用户并发开练时，后一个请求复用前一个刚创建的答卷。
	if _, err = tx.ExecContext(ctx, "select id from users where id=$1 for update", user); err != nil || b.Restart {
		return state, err
	}
	rows, err := tx.QueryContext(ctx, `
        WITH history AS (
            SELECT id,status,practice_filter->>'restart'='true' AS reset
            FROM attempts WHERE user_id=$1 AND level=$2 AND mode='specialized'
              AND practice_filter IS NOT NULL AND practice_filter-'restart'=$3::jsonb-'restart'
        )
        SELECT h.id,h.status,i.question_id FROM history h
        JOIN attempt_items i ON i.attempt_id=h.id
        WHERE h.id>=coalesce((SELECT max(id) FROM history WHERE reset),0)
        ORDER BY h.id DESC`, user, level, state.filter)
	if err != nil {
		return state, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, qid int64
		var status string
		if err = rows.Scan(&id, &status, &qid); err != nil {
			return state, err
		}
		if status == "active" {
			state.resume = id
			break
		}
		state.excluded = append(state.excluded, qid)
	}
	return state, rows.Err()
}
