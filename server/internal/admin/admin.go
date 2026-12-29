// Package admin provides token-protected, transactional catalog imports.
package admin

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	p "sakura/server/internal/platform"
	"sakura/server/internal/storage"
)

func Register(a p.API, root *storage.Store) error {
	return register(a, root, func(r p.Request) error {
		res, e := r.DB.ExecContext(r.Context(), "update console_settings set last_used=now() where import_enabled and import_hash=$1", p.ImportTokenHash(r.Request))
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return p.Failure{Status: 401, Msg: "需要管理员导入令牌"}
		}
		return nil
	})
}
func register(a p.API, root *storage.Store, authorize func(p.Request) error) error {
	route := func(path string, limit int64, h p.Handler) {
		a.Authorized("POST /api/v1/admin/"+path, limit, func(r *p.Request) error { return authorize(*r) }, func(r p.Request) (any, error) {
			if r.ContentLength > limit {
				return nil, p.Failure{Status: 413, Msg: "请求体过大"}
			}
			return h(r)
		})
	}
	route("media", 65<<20, func(r p.Request) (any, error) { return upload(r, root) })
	for _, kind := range []string{"questions", "reading-analysis", "learning/vocabulary", "learning/grammar", "papers"} {
		route("import/"+kind, 16<<20, func(r p.Request) (any, error) { return run(r, kind) })
	}
	return nil
}

type batch struct {
	Analyses      []analysisEntry `json:"analyses"`
	Level         string          `json:"level"`
	Materials     []material      `json:"materials"`
	Questions     []question      `json:"questions"`
	Unit          *unit           `json:"unit"`
	Items         []item          `json:"items"`
	UnitQuestions []string        `json:"unit_questions"`
	UnitGroups    []group         `json:"unit_groups"`
	Papers        []paper         `json:"papers"`
}
type result struct {
	Analyses  []string         `json:"analyses,omitempty"`
	Materials map[string]int64 `json:"materials"`
	Questions map[string]int64 `json:"questions"`
	UnitID    int64            `json:"unit_id,omitempty"`
	Items     map[string]int64 `json:"items"`
	Papers    map[string]int64 `json:"papers"`
}
type importer struct {
	ctx    context.Context
	tx     *sql.Tx
	level  string
	result result
}

func (d *importer) row(q string, args ...any) *sql.Row {
	return d.tx.QueryRowContext(d.ctx, q, args...)
}
func (d *importer) exec(q string, args ...any) error {
	_, err := d.tx.ExecContext(d.ctx, q, args...)
	return err
}
func valid(s string) bool { return strings.TrimSpace(s) == s && len(s) > 0 && len(s) <= 160 }
func at(where string, err error) error {
	var failure p.Failure
	var pg *pgconn.PgError
	switch {
	case errors.As(err, &failure):
		failure.Msg = where + " · " + failure.Msg
		return failure
	case errors.Is(err, sql.ErrNoRows):
		return p.Bad(where + " · 编码不存在或等级、题型不匹配")
	case errors.As(err, &pg):
		switch pg.Code {
		case "23505":
			return p.Conflict(where + " · 编号或排序冲突")
		case "23503", "23514", "23502", "P0001", "22003", "22P02", "22P05":
			return p.Bad(where + " · 请检查关联、数值范围及发布条件")
		}
	}
	return fmt.Errorf("%s: %w", where, err)
}
func run(r p.Request, kind string) (any, error) {
	typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if typ != "application/json" {
		return nil, p.Failure{Status: 415, Msg: "需要 application/json"}
	}
	var b batch
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if err := dec.Decode(&b); err != nil {
		var large *http.MaxBytesError
		if errors.As(err, &large) {
			return nil, err
		}
		return nil, p.Bad("JSON 参数无效 · " + err.Error())
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		var large *http.MaxBytesError
		if errors.As(err, &large) {
			return nil, err
		}
		return nil, p.Bad("只接受一个 JSON 对象")
	}
	if kind == "reading-analysis" && (len(b.Analyses) == 0 || b.Materials != nil || b.Questions != nil || b.Papers != nil) ||
		len(b.Analyses) > 0 && kind != "reading-analysis" && kind != "questions" {
		return nil, p.Bad("精读请随阅读题或单独导入")
	}
	learning := strings.HasPrefix(kind, "learning/")
	if !p.Level(b.Level) || (kind == "papers") != (len(b.Papers) > 0) ||
		(learning && b.Unit == nil) || (!learning && (b.Unit != nil || b.Items != nil || b.UnitQuestions != nil || b.UnitGroups != nil)) ||
		(kind == "questions" && len(b.Questions) == 0) {
		return nil, p.Bad("请检查 level 及当前接口要求的导入内容")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	r.Request = r.WithContext(ctx)
	d := importer{ctx: ctx, level: b.Level, result: result{Materials: map[string]int64{}, Questions: map[string]int64{}, Items: map[string]int64{}, Papers: map[string]int64{}}}
	err := r.Tx(func(tx *sql.Tx) error {
		d.tx = tx
		// 防止两个批次同时改写同一份卷或题目。普通答题不使用此锁。
		if err := d.exec("select pg_advisory_xact_lock(73216032)"); err != nil {
			return err
		}
		for i, m := range b.Materials {
			if err := d.material(m); err != nil {
				return at(fmt.Sprintf("materials[%d]", i), err)
			}
		}
		for i, q := range b.Questions {
			if err := d.question(q); err != nil {
				return at(fmt.Sprintf("questions[%d]", i), err)
			}
		}
		if len(b.Analyses) > 0 {
			if err := d.saveAnalyses(b.Analyses); err != nil {
				return err
			}
		}
		if learning {
			return d.learning(strings.TrimPrefix(kind, "learning/"), b)
		}
		for i, v := range b.Papers {
			if v.Kind != "past" && v.Kind != "mock" {
				return p.Bad("试卷 kind 仅支持 past 或 mock")
			}
			if err := d.paper(v, nil); err != nil {
				return at(fmt.Sprintf("papers[%d]", i), err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, at("导入失败", err)
	}
	return d.result, nil
}
