package attempt

import (
	"database/sql"
	"sakura/server/internal/learning"
	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
)

type startInput struct {
	WrongFrom    int64  `json:"wrong_from"`
	Mode         string `json:"mode"`
	PaperID      int64  `json:"paper_id"`
	UnitID       int64  `json:"unit_id"`
	VocabularyID int64  `json:"vocabulary_id"`
	GrammarID    int64  `json:"grammar_id"`
}

func exam(mode string) bool { return mode == "mock_exam" || mode == "past_exam" }
func start(r p.Request) (any, error) {
	var b startInput
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if b.WrongFrom < 0 || b.WrongFrom != 0 && b.Mode != "unit_practice" {
		return nil, p.Bad("错题来源无效")
	}
	var paper, unit, vocabulary, grammar any
	var sourceKind string
	var sourceID int64
	if b.Mode != "unit_practice" && b.UnitID != 0 || b.Mode != "example_practice" && (b.VocabularyID != 0 || b.GrammarID != 0) {
		return nil, p.Bad("学习来源与练习模式不匹配")
	}
	switch b.Mode {
	case "unit_practice", "example_practice":
		if b.PaperID != 0 {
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
	// A paper may contain mixed sections. Skip individual listening items and
	// suppress only sections that have no remaining questions.
	withoutListening := false
	if exam(b.Mode) {
		grant, e := permission.For(r)
		if e != nil {
			return nil, e
		}
		if !grant.Audio {
			e = r.DB.QueryRowContext(r.Context(), "select exists(select from exam_layout where paper_id=$1 and skill='listening')", paper).Scan(&withoutListening)
			if e != nil {
				return nil, e
			}
		}
	}
	var id int64
	var out entry
	activate := func(tx *sql.Tx) error {
		if !exam(b.Mode) {
			return nil
		}
		out.ID = id
		return out.open(r, tx)
	}
	err := r.Tx(func(tx *sql.Tx) error {
		ctx := r.Context()
		level := r.User.Level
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
		if paper != nil {
			if _, err := tx.ExecContext(ctx, "select id from users where id=$1 for update", r.User.ID); err != nil {
				return err
			}
			err := tx.QueryRowContext(ctx, "select id from attempts where user_id=$1 and paper_id=$2 and mode=$3 and level=$4 and status='active' and coalesce((practice_filter->>'wrong_from')::bigint,0)=$5 and without_listening=$6 order by id desc limit 1", r.User.ID, paper, b.Mode, level, b.WrongFrom, withoutListening).Scan(&id)
			if err == nil {
				return activate(tx)
			}
			if err != sql.ErrNoRows {
				return err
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
		if e := tx.QueryRowContext(ctx, "insert into attempts(user_id,level,mode,paper_id,unit_id,vocabulary_id,grammar_id,without_listening) values($1,$2,$3,$4,$5,$6,$7,$8) returning id", r.User.ID, level, b.Mode, paper, unit, vocabulary, grammar, withoutListening).Scan(&id); e != nil {
			return e
		}
		if b.WrongFrom > 0 {
			if _, err := tx.ExecContext(ctx, `update attempts set practice_filter=jsonb_build_object('wrong_from',$2::bigint) where id=$1`, id, b.WrongFrom); err != nil {
				return err
			}
		}
		var result sql.Result
		var e error
		if paper != nil {
			if exam(b.Mode) {
				_, e = tx.ExecContext(ctx, `insert into attempt_sections(attempt_id,paper_section_id,started_at)
 select $1,id,case when row_number() over(order by position)=1 then now() end
 from paper_sections s where s.paper_id=$2 and (not $3::boolean or exists(select from exam_layout x where x.section_id=s.id and x.skill<>'listening'))`, id, paper, withoutListening)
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
                FROM exam_layout i JOIN available_papers p ON p.id=i.paper_id
                WHERE i.paper_id=$2 and (not $5::boolean or i.skill<>'listening') and ($3::bigint=0 or exists(
                    select from attempts src join attempt_items old on old.attempt_id=src.id
                    where src.id=$3 and src.user_id=$4 and src.mode='unit_practice' and src.paper_id=$2
                      and src.status='submitted' and old.paper_item_id=i.paper_item_id and old.result='wrong'
                ))`, id, paper, b.WrongFrom, r.User.ID, withoutListening)
		} else if sourceKind != "" {
			// 固定教材顺序，不随机抽题，也不受 limit 截断。公开题目与开练共用筛选条件。
			result, e = tx.ExecContext(ctx, `INSERT INTO attempt_items
                (attempt_id,question_id,correct_option_id,position,option_order)
                SELECT $2,q.id,(SELECT id FROM question_options WHERE question_id=q.id AND is_correct),
                    l.position,ARRAY(SELECT id FROM question_options WHERE question_id=q.id ORDER BY source_no)
                `+sourceSQL, sourceID, id)
		}
		if e != nil {
			return e
		}
		n, e := result.RowsAffected()
		if e != nil {
			return e
		}
		if n == 0 && withoutListening {
			return p.Conflict("本卷仅含听力题，需先获得音频播放权限")
		}
		if n == 0 {
			return p.Conflict("没有符合条件的题目")
		}
		return activate(tx)
	})
	out.ID = id
	return out, err
}
