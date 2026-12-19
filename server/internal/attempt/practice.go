package attempt

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
	"slices"
)

//go:embed stream.sql
var streamSQL string

type filter struct {
	Question int64  `json:"question_id,omitempty"`
	Min      int    `json:"min_wrong,omitempty"`
	Days     int    `json:"days,omitempty"`
	Skill    string `json:"skill"`
	Type     string `json:"type_code"`
	Scope    string `json:"scope"`
	Order    string `json:"order"`
}
type batch struct {
	Filter  filter  `json:"filter"`
	Mode    string  `json:"mode"`
	ID      int64   `json:"id"`
	Page    int     `json:"page"`
	Restart bool    `json:"restart"`
	Exclude []int64 `json:"exclude"`
}

func registerPractice(a p.API) {
	a.Route("GET /api/v1/me/practice", true, func(r p.Request) (any, error) {
		return r.List("select settings from practice_preferences where user_id=$1 and level=$2 order by updated_at desc", r.User.ID, r.User.Level)
	})
	a.Route("POST /api/v1/me/practice", true, stream(true))
	a.Route("POST /api/v1/practice", false, stream(false))
	a.Route("POST /api/v1/attempts/{id}/items/{item}/retry", true, retry)
	a.Route("POST /api/v1/attempts/{id}/end", true, end)
}

func (b batch) validate(personal bool) error {
	f := b.Filter
	if f.Question < 0 || (f.Question != 0 && b.Mode == "specialized") || (b.Mode != "mistakes" && (f.Min != 0 || f.Days != 0 || f.Order == "recent")) || !slices.Contains([]int{0, 2, 3}, f.Min) || !slices.Contains([]int{0, 7, 30}, f.Days) {
		return p.Bad("复习筛选参数无效")
	}
	if b.Page < 1 || b.ID < 0 || (personal && (len(b.Exclude) > 0 || b.Page > 1 && b.ID == 0)) || b.Restart && b.Page != 1 {
		return p.Bad("分页参数无效")
	}
	if !slices.Contains([]string{"vocabulary", "grammar", "reading", "listening"}, f.Skill) && !(f.Skill == "" && b.Mode != "specialized") {
		return p.Bad("请选择科目")
	}
	if !slices.Contains([]string{"random", "sequence", "errors", "recent"}, f.Order) {
		return p.Bad("无效顺序")
	}
	if !personal && (b.Mode != "specialized" || f.Scope != "all" || f.Order == "errors" || b.ID != 0) {
		return p.Bad("该筛选需要登录")
	}
	switch b.Mode {
	case "specialized":
		if slices.Contains([]string{"smart", "new", "wrong", "exclude_correct", "all", "favorites"}, f.Scope) {
			return nil
		}
	case "mistakes":
		if f.Scope == "pending" {
			return nil
		}
	case "favorites":
		if f.Scope == "favorites" {
			return nil
		}
	}
	return p.Bad("练习范围无效")
}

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
		err := r.Tx(func(tx *sql.Tx) error {
			var err error
			out, err = b.loadPage(r, tx, query, args)
			return err
		})
		return out, err
	}
}

func (b batch) prepare(r p.Request, tx *sql.Tx, key string) error {
	ctx, user, level, f := r.Context(), r.User.ID, r.User.Level, b.Filter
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

func (b batch) round(r p.Request, tx *sql.Tx, key string) (int64, error) {
	ctx, user, level := r.Context(), r.User.ID, r.User.Level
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
		if err := closeStream(r, tx, id); err != nil {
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

func (b batch) loadPage(r p.Request, tx *sql.Tx, query string, args []any) (any, error) {
	ctx, user := r.Context(), r.User.ID
	data, err := json.Marshal(b.Filter)
	if err != nil {
		return nil, err
	}
	key := string(data)
	if err := b.prepare(r, tx, key); err != nil {
		return nil, err
	}
	id, err := b.round(r, tx, key)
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
		result, err := tx.ExecContext(ctx, query+`
 insert into attempt_items(attempt_id,question_id,correct_option_id,position,option_order,practice_page)
 select $10,s.id,(select id from question_options where question_id=s.id and is_correct),
 $16::int+s.pos,array(select id from question_options where question_id=s.id order by source_no),$15 from selection s`, append(args, b.Page, offset)...)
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
		return map[string]any{"items": []any{}}, closeStream(r, tx, id)
	}
	return p.Object(ctx, tx, detailSQL, id, user, offset, n)
}

// 未作答的预加载题不计入学习记录。
func closeStream(r p.Request, tx *sql.Tx, id int64) error {
	ctx := r.Context()
	if _, err := tx.ExecContext(ctx, "delete from attempt_items where attempt_id=$1 and result is null", id); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `with removed as (delete from attempts where id=$1 and not exists(select from attempt_items where attempt_id=$1) returning id)
 update attempts set status='submitted',submitted_at=clock_timestamp() where id=$1 and not exists(select from removed)`, id)
	return err
}
func end(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	err = r.Tx(func(tx *sql.Tx) error {
		var ok bool
		if err := tx.QueryRowContext(r.Context(), "select coalesce(practice_filter ? 'scope',false) from attempts where user_id=$1 and id=$2 and status='active' for update", r.User.ID, id).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return p.Bad("仅适用于连续练习")
		}
		return closeStream(r, tx, id)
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
	var correct bool
	err = r.DB.QueryRowContext(r.Context(), `insert into practice_retries(item_id,option_id,correct)
 select i.id,$4,$4=i.correct_option_id from attempt_items i join attempts a on i.attempt_id=a.id
 where a.user_id=$1 and a.id=$2 and i.id=$3 and a.status='active' and (i.practice_page is not null or a.mode='unit_practice')
 and i.result in ('correct','wrong') and $4=any(i.option_order) returning correct`, r.User.ID, id, item, b.Option).Scan(&correct)
	return map[string]any{"correct": correct}, err
}
