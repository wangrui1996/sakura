package attempt

import (
	"database/sql"
	"sakura/server/internal/learning"
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
)

type startInput struct {
	Level         string   `json:"level"`
	Sources       []string `json:"sources"`
	All           bool     `json:"all"`
	Random        bool     `json:"random"`
	Restart       bool     `json:"restart"`
	MaterialLimit int      `json:"material_limit"`
	Mode          string   `json:"mode"`
	PaperID       int64    `json:"paper_id"`
	UnitID        int64    `json:"unit_id"`
	VocabularyID  int64    `json:"vocabulary_id"`
	GrammarID     int64    `json:"grammar_id"`
	Type          string   `json:"type_code"`
	Skill         string   `json:"skill"`
	Limit         int      `json:"limit"`
}

func exam(mode string) bool { return mode == "mock_exam" || mode == "past_exam" }
func start(r p.Request) (any, error) {
	var b startInput
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if b.Mode == "specialized" {
		var err error
		b.Sources, err = question.Sources(b.Sources)
		if err != nil {
			return nil, err
		}
		if b.Level != "" && !p.Level(b.Level) {
			return nil, p.Bad("无效等级")
		}
		switch b.Skill {
		case "", "vocabulary", "grammar", "listening", "reading":
		default:
			return nil, p.Bad("无效能力分类")
		}
		if b.Random && b.Restart {
			return nil, p.Bad("随机练习无需重置进度")
		}
		if b.All && (b.Limit != 0 || b.MaterialLimit != 0) {
			return nil, p.Bad("全部练习不能同时指定题数或材料数")
		}
		if b.MaterialLimit != 0 {
			if b.Skill == "" {
				b.Skill = "reading"
			}
			if b.Limit != 0 || b.MaterialLimit < 1 || b.MaterialLimit > 20 || (b.Skill != "reading" && b.Skill != "listening") {
				return nil, p.Bad("按材料练习仅支持阅读和听力，数量 1 到 20，不能指定 limit")
			}
			b.Limit = b.MaterialLimit
		}
	} else if b.Level != "" || b.Sources != nil || b.All || b.Random || b.Restart || b.MaterialLimit != 0 {
		return nil, p.Bad("专项筛选参数与模式不匹配")
	}
	if b.Limit == 0 {
		b.Limit = 20
	}
	if b.Limit < 1 || b.Limit > 100 {
		return nil, p.Bad("limit 范围为 1 到 100")
	}
	if b.All {
		b.Limit = 2147483647
	}
	var paper, unit, vocabulary, grammar any
	var sourceKind string
	var sourceID int64
	if b.Mode != "unit_practice" && b.UnitID != 0 || b.Mode != "example_practice" && (b.VocabularyID != 0 || b.GrammarID != 0) {
		return nil, p.Bad("学习来源与练习模式不匹配")
	}
	switch b.Mode {
	case "specialized", "mistakes", "favorites":
		if b.PaperID != 0 {
			return nil, p.Bad("训练无需 paper_id")
		}
	case "unit_practice", "example_practice":
		if b.PaperID != 0 || b.Type != "" || b.Skill != "" {
			return nil, p.Bad("固定练习无需试卷或题型筛选")
		}
		if b.Mode == "unit_practice" {
			if b.UnitID <= 0 {
				return nil, p.Bad("请选择学习单元")
			}
			unit, sourceKind, sourceID = b.UnitID, "unit", b.UnitID
		} else {
			switch {
			case b.VocabularyID > 0 && b.GrammarID == 0:
				vocabulary, sourceKind, sourceID = b.VocabularyID, "vocabulary", b.VocabularyID
			case b.GrammarID > 0 && b.VocabularyID == 0:
				grammar, sourceKind, sourceID = b.GrammarID, "grammar", b.GrammarID
			default:
				return nil, p.Bad("请选择一个词汇或语法知识点")
			}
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
		level := r.User.Level
		if b.Level != "" {
			level = b.Level
		}
		var filter any
		var excluded []int64
		if b.Mode == "specialized" {
			state, e := practiceState(ctx, tx, r.User.ID, level, b)
			if e != nil {
				return e
			}
			if state.resume != 0 {
				id = state.resume
				return nil
			}
			filter = state.filter
			excluded = state.excluded
		}
		var sourceSQL string
		if sourceKind == "unit" {
			var pid int64
			if err := tx.QueryRowContext(ctx, `select level from learning_units where id=$1`, sourceID).Scan(&level); err != nil {
				return err
			}
			if err := tx.QueryRowContext(ctx, `select id from available_papers where kind='unit' and unit_id=$1`, sourceID).Scan(&pid); err != nil {
				if err == sql.ErrNoRows {
					return p.Conflict("该单元暂无可用练习")
				}
				return err
			}
			paper = pid
		} else if sourceKind != "" {
			levelSQL, query := learning.PracticeQueries(sourceKind)
			sourceSQL = query
			// 单元及例题采用教材等级，不必先改变账号目标等级。
			if e := tx.QueryRowContext(ctx, levelSQL, sourceID).Scan(&level); e != nil {
				return e
			}
		}
		if exam(b.Mode) {
			kind := "mock"
			if b.Mode == "past_exam" {
				kind = "past"
			}
			var ok bool
			if e := tx.QueryRowContext(ctx, "select exists(select from available_papers where id=$1 and level=$2 and kind=$3 and status='published')", paper, r.User.Level, kind).Scan(&ok); e != nil {
				return e
			}
			if !ok {
				return sql.ErrNoRows
			}
		}
		if e := tx.QueryRowContext(ctx, "insert into attempts(user_id,level,mode,paper_id,unit_id,vocabulary_id,grammar_id,practice_filter) values($1,$2,$3,$4,$5,$6,$7,$8) returning id", r.User.ID, level, b.Mode, paper, unit, vocabulary, grammar, filter).Scan(&id); e != nil {
			return e
		}
		var result sql.Result
		var e error
		if paper != nil {
			if exam(b.Mode) {
				_, e = tx.ExecContext(ctx, `insert into attempt_sections(attempt_id,paper_section_id,started_at,deadline_at)
 select $1,id,now()+(finish-duration_seconds)*interval '1 second',now()+finish*interval '1 second' from
 (select id,duration_seconds,sum(duration_seconds) over(order by position) finish from paper_sections where paper_id=$2) s`, id, paper)
				if e != nil {
					return e
				}
			}
			result, e = tx.ExecContext(ctx, `
                INSERT INTO attempt_items (attempt_id, paper_item_id, question_id, correct_option_id, position, option_order)
                SELECT $1, i.paper_item_id, i.question_id,
                       (SELECT id FROM question_options WHERE question_id = i.question_id AND is_correct),
                       row_number() OVER (ORDER BY i.section_pos,i.group_pos,i.item_pos),
                       ARRAY(SELECT id FROM question_options WHERE question_id = i.question_id ORDER BY source_no)
                FROM paper_layout i JOIN available_papers p ON p.id=i.paper_id
                WHERE i.paper_id=$2`, id, paper)
		} else if sourceKind != "" {
			// 固定教材顺序，不随机抽题，也不受 limit 截断。公开题目与开练共用筛选条件。
			result, e = tx.ExecContext(ctx, `INSERT INTO attempt_items
                (attempt_id,question_id,correct_option_id,position,option_order)
                SELECT $2,q.id,(SELECT id FROM question_options WHERE question_id=q.id AND is_correct),
                    l.position,ARRAY(SELECT id FROM question_options WHERE question_id=q.id ORDER BY source_no)
                `+sourceSQL, sourceID, id)
		} else if b.Mode == "specialized" {
			result, e = tx.ExecContext(ctx, question.PracticeSQL+`
                INSERT INTO attempt_items(attempt_id,question_id,correct_option_id,position,option_order)
                SELECT $10,id,(SELECT o.id FROM question_options o WHERE o.question_id=selection.id AND o.is_correct),
                       pos,ARRAY(SELECT o.id FROM question_options o WHERE o.question_id=selection.id ORDER BY source_no)
                FROM selection`, level, b.Skill, b.Type, b.Sources, b.Random, b.Limit, 0, b.MaterialLimit != 0, excluded, id)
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
			if len(excluded) > 0 {
				return p.Conflict("本轮已练完，可设置 restart=true 从头开始")
			}
			return p.Conflict("没有符合条件的题目")
		}
		return nil
	})
	return map[string]any{"id": id}, err
}
