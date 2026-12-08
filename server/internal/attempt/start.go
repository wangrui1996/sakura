package attempt

import (
	"database/sql"
	p "sakura/server/internal/platform"
)

type startInput struct {
	Mode    string `json:"mode"`
	PaperID int64  `json:"paper_id"`
	Type    string `json:"type_code"`
	Skill   string `json:"skill"`
	Limit   int    `json:"limit"`
}

func exam(mode string) bool { return mode == "mock_exam" || mode == "past_exam" }
func start(r p.Request) (any, error) {
	var b startInput
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if b.Limit == 0 {
		b.Limit = 20
	}
	if b.Limit < 1 || b.Limit > 100 {
		return nil, p.Bad("limit 范围为 1 到 100")
	}
	var paper any
	switch b.Mode {
	case "specialized", "mistakes", "favorites":
		if b.PaperID != 0 {
			return nil, p.Bad("训练无需 paper_id")
		}
	case "mock_exam", "past_exam":
		if b.PaperID <= 0 {
			return nil, p.Bad("请选择试卷")
		}
		paper = b.PaperID
	default:
		return nil, p.Bad("未知训练模式")
	}
	var id int64
	err := r.Tx(func(tx *sql.Tx) error {
		ctx := r.Context()
		if paper != nil {
			kind := "mock"
			if b.Mode == "past_exam" {
				kind = "past"
			}
			var ok bool
			if e := tx.QueryRowContext(ctx, "select exists(select from papers where id=$1 and level=$2 and kind=$3 and status='published')", paper, r.User.Level, kind).Scan(&ok); e != nil {
				return e
			}
			if !ok {
				return sql.ErrNoRows
			}
		}
		if e := tx.QueryRowContext(ctx, "insert into attempts(user_id,level,mode,paper_id) values($1,$2,$3,$4) returning id", r.User.ID, r.User.Level, b.Mode, paper).Scan(&id); e != nil {
			return e
		}
		var result sql.Result
		var e error
		if paper != nil {
			_, e = tx.ExecContext(ctx, `insert into attempt_sections(attempt_id,paper_section_id,started_at,deadline_at)
 select $1,id,now()+(finish-duration_seconds)*interval '1 second',now()+finish*interval '1 second' from
 (select id,duration_seconds,sum(duration_seconds) over(order by position) finish from paper_sections where paper_id=$2) s`, id, paper)
			if e != nil {
				return e
			}
			result, e = tx.ExecContext(ctx, `
                INSERT INTO attempt_items (attempt_id, paper_item_id, question_id, correct_option_id, position, option_order)
                SELECT $1, i.id, i.question_id,
                       (SELECT id FROM question_options WHERE question_id = i.question_id AND is_correct),
                       row_number() OVER (ORDER BY s.position, g.position, i.position),
                       ARRAY(SELECT id FROM question_options WHERE question_id = i.question_id ORDER BY source_no)
                FROM paper_sections s
                JOIN paper_groups g ON g.section_id = s.id
                JOIN paper_items i ON i.group_id = g.id
                WHERE s.paper_id = $2`, id, paper)
		} else {
			result, e = tx.ExecContext(ctx, `
                WITH chosen AS (
                    SELECT q.id,
                           CASE WHEN $2 = 'mistakes' THEN m.last_wrong_at
                                WHEN $2 = 'favorites' THEN f.created_at END AS priority,
                           random() AS tie
                    FROM questions q
                    JOIN question_types t ON t.code = q.type_code
                    LEFT JOIN user_mistakes m ON m.question_id = q.id AND m.user_id = $3 AND m.resolved_at IS NULL
                    LEFT JOIN user_favorites f ON f.question_id = q.id AND f.user_id = $3
                    WHERE (q.status = 'published' OR (q.status = 'archived' AND $2 IN ('mistakes', 'favorites')))
                      AND q.level = $4
                      AND ($5 = '' OR q.type_code = $5) AND ($6 = '' OR t.skill = $6)
                      AND ($2 <> 'mistakes' OR m.question_id IS NOT NULL)
                      AND ($2 <> 'favorites' OR f.question_id IS NOT NULL)
                    ORDER BY priority DESC NULLS LAST, tie LIMIT $7
                )
                INSERT INTO attempt_items (attempt_id, question_id, correct_option_id, position, option_order)
                SELECT $1, chosen.id,
                       (SELECT id FROM question_options WHERE question_id = chosen.id AND is_correct),
                       row_number() OVER (ORDER BY priority DESC NULLS LAST, tie),
                       ARRAY(SELECT id FROM question_options WHERE question_id = chosen.id ORDER BY source_no)
                FROM chosen`, id, b.Mode, r.User.ID, r.User.Level, b.Type, b.Skill, b.Limit)
		}
		if e != nil {
			return e
		}
		n, e := result.RowsAffected()
		if e != nil {
			return e
		}
		if n == 0 {
			return p.Conflict("没有符合条件的题目")
		}
		return nil
	})
	return map[string]any{"id": id}, err
}
