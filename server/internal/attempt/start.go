package attempt

import (
	"database/sql"
	"sakura/server/internal/learning"
	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
)

func start(r p.Request) (any, error) {
	var b startInput
	if e := r.Decode(&b); e != nil {
		return nil, e
	}

	policy, err := policyFor(b.Mode)
	if err != nil {
		return nil, err
	}
	var in claimInput
	var audio bool
	if policy.exam {
		in, err = parseClaim(r)
		if err != nil {
			return nil, err
		}
		grant, err := permission.For(r)
		if err != nil {
			return nil, err
		}
		audio = grant.CanPlayAudio
	}
	return newService(r).create(b, policy, in, audio)
}

type source struct {
	paper, unit, vocabulary, grammar any
	kind                             string
	id                               int64
}

func (b startInput) source() (*source, error) {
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
	return &source{paper, unit, vocabulary, grammar, sourceKind, sourceID}, nil
}

func (s service) create(b startInput, policy modePolicy, in claimInput, audio bool) (any, error) {
	src, err := b.source()
	if err != nil {
		return nil, err
	}
	paper := src.paper
	// A paper may contain mixed sections. Skip individual listening items and
	// suppress only sections that have no remaining questions.
	withoutListening := false
	if policy.exam && !audio {
		e := s.db.QueryRowContext(s.ctx, "select exists(select from exam_layout where paper_id=$1 and skill='listening')", paper).Scan(&withoutListening)
		if e != nil {
			return nil, e
		}
	}
	var id int64
	var out entry
	activate := func(tx *sql.Tx) error {
		if !policy.exam {
			return nil
		}
		out.ID = id
		return s.open(tx, &out, in)
	}
	err = s.transaction(func(tx *sql.Tx) error {
		ctx := s.ctx
		level := s.user.Level
		var sourceSQL string
		if src.kind == "unit" {
			var pid int64
			if err := tx.QueryRowContext(ctx, `select level from learning_units where id=$1`, src.id).Scan(&level); err != nil {
				return err
			}
			if err := tx.QueryRowContext(ctx, `select id from available_papers where kind='unit' and unit_id=$1`, src.id).Scan(&pid); err != nil {
				if err == sql.ErrNoRows {
					return p.Conflict("该单元暂无可用练习")
				}
				return err
			}
			paper = pid
		} else if src.kind != "" {
			levelSQL, query := learning.PracticeQueries(src.kind)
			sourceSQL = query
			// 单元及例题采用教材等级，不必先改变账号目标等级。
			if e := tx.QueryRowContext(ctx, levelSQL, src.id).Scan(&level); e != nil {
				return e
			}
		}
		if paper != nil {
			if _, err := tx.ExecContext(ctx, "select id from users where id=$1 for update", s.user.ID); err != nil {
				return err
			}
			err := tx.QueryRowContext(ctx, "select id from attempts where user_id=$1 and paper_id=$2 and mode=$3 and level=$4 and status='active' and coalesce((practice_filter->>'wrong_from')::bigint,0)=$5 and without_listening=$6 order by id desc limit 1", s.user.ID, paper, b.Mode, level, b.WrongFrom, withoutListening).Scan(&id)
			if err == nil {
				return activate(tx)
			}
			if err != sql.ErrNoRows {
				return err
			}
		}
		if policy.exam {
			kind := "mock"
			if b.Mode == "past_exam" {
				kind = "past"
			}
			var ok bool
			if e := tx.QueryRowContext(ctx, "select exists(select from available_papers where id=$1 and level=$2 and kind=$3 and status='published')", paper, s.user.Level, kind).Scan(&ok); e != nil {
				return e
			}
			if !ok {
				return sql.ErrNoRows
			}
		}
		if e := tx.QueryRowContext(ctx, "insert into attempts(user_id,level,mode,paper_id,unit_id,vocabulary_id,grammar_id,without_listening) values($1,$2,$3,$4,$5,$6,$7,$8) returning id", s.user.ID, level, b.Mode, paper, src.unit, src.vocabulary, src.grammar, withoutListening).Scan(&id); e != nil {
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
			if policy.exam {
				_, e = tx.ExecContext(ctx, sectionsSQL, id, paper, withoutListening)
				if e != nil {
					return e
				}
			}
			result, e = tx.ExecContext(ctx, paperItemsSQL, id, paper, b.WrongFrom, s.user.ID, withoutListening)
		} else if src.kind != "" {
			// 固定教材顺序，不随机抽题，也不受 limit 截断。公开题目与开练共用筛选条件。
			result, e = tx.ExecContext(ctx, examplesSQL+" "+sourceSQL, src.id, id)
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
