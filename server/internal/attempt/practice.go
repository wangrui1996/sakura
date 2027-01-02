package attempt

import (
	"database/sql"
	"encoding/json"
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
)

func stream(personal bool) p.Handler {
	return func(r p.Request) (any, error) {
		var b batch
		if err := r.Decode(&b); err != nil {
			return nil, err
		}
		if err := b.validate(personal); err != nil {
			return nil, err
		}
		level := r.User.Level
		user := r.User.ID
		if !personal {
			var err error
			level, err = r.CatalogLevel()
			if err != nil {
				return nil, err
			}
			user = 0
		}
		f := b.Filter
		limit := 10
		if f.Skill == "reading" || f.Skill == "listening" || f.Skill == "" {
			limit = 3
		}
		if b.Exclude == nil {
			b.Exclude = []int64{}
		}
		args := []any{level, f.Skill, f.Type, []string{"independent", "example", "unit", "mock"}, user, f.Scope, f.Order, limit, b.Exclude, b.ID, b.Mode, f.Question, f.Min, f.Days}
		query := question.PoolSQL + streamSQL
		if !personal {
			return r.List(query+" SELECT "+question.PublicColumns+" FROM selection s JOIN questions q ON q.id=s.id ORDER BY s.pos", args...)
		}
		var out any
		s := newService(r)
		err := s.transaction(func(tx *sql.Tx) error {
			var err error
			out, err = b.loadPage(s, tx, query, args)
			return err
		})
		return out, err
	}
}

func (b batch) prepare(s service, tx *sql.Tx, key string) error {
	ctx, user, level, f := s.ctx, s.user.ID, s.user.Level, b.Filter
	// 第一页按用户串行创建，翻页仅锁当前答卷。重复请求返回相同批次。
	if b.Page == 1 {
		if _, err := tx.ExecContext(ctx, "select id from users where id=$1 for update", user); err != nil {
			return err
		}
		if f.Type != "" {
			var ok bool
			if err := tx.QueryRowContext(ctx, "select exists(select from level_question_types l join question_types t on l.type_code=t.code where l.level=$1 and t.code=$2 and ($3='' or t.skill=$3))", level, f.Type, f.Skill).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return p.Bad("该等级或科目没有此题型")
			}
		}
		if b.Mode == "specialized" {
			if _, err := tx.ExecContext(ctx, `insert into practice_preferences(user_id,level,skill,settings) values($1,$2,$3,$4)
 on conflict(user_id,level,skill) do update set settings=excluded.settings,updated_at=clock_timestamp()`, user, level, f.Skill, key); err != nil {
				return err
			}
		}
	}
	return nil
}

func (b batch) round(s service, tx *sql.Tx, key string) (int64, error) {
	ctx, user, level := s.ctx, s.user.ID, s.user.Level
	var id int64
	err := tx.QueryRowContext(ctx, `select id from attempts where user_id=$1 and level=$2 and mode=$3 and practice_filter=$4 and status='active'
 and ($5::bigint=0 or id=$5) order by id desc limit 1 for update`, user, level, b.Mode, key, b.ID).Scan(&id)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}
	if id == 0 && b.ID != 0 {
		return 0, p.Conflict("练习已结束或等级已改变，请重新进入")
	}
	if id != 0 && b.Restart {
		if err := closeStream(s, tx, id); err != nil {
			return 0, err
		}
		id = 0
	}
	if id == 0 {
		if err := tx.QueryRowContext(ctx, "insert into attempts(user_id,level,mode,practice_filter) values($1,$2,$3,$4) returning id", user, level, b.Mode, key).Scan(&id); err != nil {
			return 0, err
		}
	}
	return id, nil
}

func (b batch) loadPage(s service, tx *sql.Tx, query string, args []any) (any, error) {
	ctx, user := s.ctx, s.user.ID
	data, err := json.Marshal(b.Filter)
	if err != nil {
		return nil, err
	}
	key := string(data)
	if err := b.prepare(s, tx, key); err != nil {
		return nil, err
	}
	id, err := b.round(s, tx, key)
	if err != nil {
		return nil, err
	}
	var offset, n, last int
	if err := tx.QueryRowContext(ctx, `select count(*) filter(where practice_page<$2),count(*) filter(where practice_page=$2),coalesce(max(practice_page),0) from attempt_items where attempt_id=$1`, id, b.Page).Scan(&offset, &n, &last); err != nil {
		return nil, err
	}
	if b.Page > last+1 {
		return nil, p.Bad("请顺序加载")
	}
	if n == 0 {
		args[9] = id
		result, err := tx.ExecContext(ctx, query+appendItemsSQL, append(args, b.Page, offset)...)
		if err != nil {
			return nil, err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return nil, err
		}
		n = int(count)
	}
	if n == 0 && offset == 0 {
		return map[string]any{"items": []any{}}, closeStream(s, tx, id)
	}
	return loadPage(ctx, tx, id, user, &p.ItemPage{Offset: offset, Limit: n})
}

// 未作答的预加载题不计入学习记录。
func closeStream(s service, tx *sql.Tx, id int64) error {
	ctx := s.ctx
	if _, err := tx.ExecContext(ctx, "delete from attempt_items where attempt_id=$1 and result is null", id); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, closeStreamSQL, id)
	return err
}

func end(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	s := newService(r)
	return s.end(id)
}
func (s service) end(id int64) (bool, error) {
	err := s.write(id, func(tx *sql.Tx, state attemptState) error {
		if !state.policy.stream {
			return p.Bad("仅适用于连续练习")
		}
		if !state.active() {
			return nil
		}
		return closeStream(s, tx, id)
	})
	return true, err
}

func retry(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	item, err := r.ID("item")
	if err != nil {
		return nil, err
	}
	var b struct {
		Option int64 `json:"option_id"`
	}
	if err = r.Decode(&b); err != nil {
		return nil, err
	}
	return newService(r).retry(id, item, b.Option)
}
func (s service) retry(id, item, option int64) (any, error) {
	var correct bool
	err := s.write(id, func(tx *sql.Tx, state attemptState) error {
		if !state.active() || !state.policy.retry {
			return errLocked
		}
		return tx.QueryRowContext(s.ctx, retrySQL, s.user.ID, id, item, option).Scan(&correct)
	})
	return map[string]any{"correct": correct}, err
}
