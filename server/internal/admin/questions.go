package admin

import (
	"encoding/json"
	"fmt"
	p "sakura/server/internal/platform"
	"strconv"
	"strings"
)

type attachment struct {
	AssetID int64  `json:"asset_id"`
	Role    string `json:"role"`
	Start   *int   `json:"start_ms"`
	End     *int   `json:"end_ms"`
}
type material struct {
	Code       string       `json:"code"`
	Title      string       `json:"title"`
	Content    any          `json:"content"`
	Transcript string       `json:"transcript"`
	Media      []attachment `json:"media"`
}
type question struct {
	Status       string         `json:"status"`
	Code         string         `json:"code"`
	Type         string         `json:"type_code"`
	Material     string         `json:"material_code"`
	Stem         string         `json:"stem"`
	Choices      []string       `json:"choices"`
	Answer       int            `json:"answer"`
	Explanation  string         `json:"explanation"`
	Presentation map[string]any `json:"presentation"`
	Position     *int           `json:"practice_position"`
}

func (d *importer) material(m material) error {
	if !valid(m.Code) || d.result.Materials[m.Code] != 0 {
		return p.Bad("材料 code 为空、过长或重复")
	}
	if m.Content == nil {
		m.Content = []any{}
	}
	var id int64
	content, err := json.Marshal(m.Content)
	if err != nil {
		return err
	}
	err = d.row(`insert into materials(import_code,title,content,transcript) values($1,$2,$3,$4)
 on conflict(import_code) do update set title=excluded.title,content=excluded.content,transcript=excluded.transcript returning id`, m.Code, m.Title, string(content), m.Transcript).Scan(&id)
	if err != nil {
		return err
	}
	d.result.Materials[m.Code] = id
	if m.Media == nil {
		return nil
	}
	if err = d.exec("delete from material_media where material_id=$1", id); err != nil {
		return err
	}
	for i, v := range m.Media {
		var typ string
		if err = d.row("select mime_type from media_assets where id=$1", v.AssetID).Scan(&typ); err != nil {
			return at(fmt.Sprintf("media[%d]", i), err)
		}
		prefix := map[string]string{"image": "image/", "audio": "audio/", "subtitle": "text/"}[v.Role]
		if prefix == "" || !strings.HasPrefix(typ, prefix) || (v.Role != "audio" && (v.Start != nil || v.End != nil)) {
			return p.Bad("媒体角色与文件类型或切片不符")
		}
		if err = d.exec(`insert into material_media(material_id,asset_id,role,position,start_ms,end_ms)
   values($1,$2,$3,$4,$5,$6)`, id, v.AssetID, v.Role, i+1, v.Start, v.End); err != nil {
			return at(fmt.Sprintf("media[%d]", i), err)
		}
	}
	return nil
}

func (d *importer) question(q question) error {
	if strings.HasPrefix(q.Code, "#") || !valid(q.Code) || d.result.Questions[q.Code] != 0 {
		return p.Bad("题目 code 为空、过长或重复")
	}
	if q.Status == "" {
		q.Status = "published"
	}
	if q.Status != "published" && q.Status != "draft" {
		return p.Bad("status 只能是 draft 或 published")
	}
	if len(q.Choices) < 2 || len(q.Choices) > 10 || q.Answer < 1 || q.Answer > len(q.Choices) {
		return p.Bad("choices 需 2 至 10 项，answer 从 1 开始")
	}
	var skill string
	if err := d.row(`select t.skill from level_question_types l join question_types t on t.code=l.type_code
 where l.level=$1 and l.type_code=$2`, d.level, q.Type).Scan(&skill); err != nil {
		return err
	}
	var mid any
	if q.Material != "" {
		var id int64
		if err := d.row("select id from materials where import_code=$1", q.Material).Scan(&id); err != nil {
			return at("material_code", err)
		}
		mid = id
	} else if strings.TrimSpace(q.Stem) == "" {
		return p.Bad("题干和材料不能同时为空")
	}
	if skill != "listening" {
		for _, v := range q.Choices {
			if strings.TrimSpace(v) == "" {
				return p.Bad("非听力题选项不能为空")
			}
		}
	}
	if q.Presentation == nil {
		q.Presentation = map[string]any{}
	}
	// 旧版听力脚本只在 presentation 中保存批次题号。多条匹配时唯一约束使整批回滚。
	if skill == "listening" && q.Presentation["import_key"] == q.Code {
		if err := d.exec(`update questions set import_code=$1
    where import_code is null and level=$2 and type_code=$3 and presentation->>'import_key'=$1`,
			q.Code, d.level, q.Type); err != nil {
			return err
		}
	}
	var id int64
	var current string
	err := d.row(`insert into questions(import_code,level,type_code,material_id,prompt,presentation,explanation,practice_position)
 values($1,$2,$3,$4,$5,$6,$7,$8)
 on conflict(import_code) do update set material_id=excluded.material_id,prompt=excluded.prompt,
 presentation=excluded.presentation,explanation=excluded.explanation,
 practice_position=coalesce(excluded.practice_position,questions.practice_position)
 where questions.level=excluded.level and questions.type_code=excluded.type_code and questions.status<>'archived'
 returning id,status`, q.Code, d.level, q.Type, mid, q.Stem, q.Presentation, q.Explanation, q.Position).Scan(&id, &current)
	if err != nil {
		return err
	}
	if current == "published" && q.Status == "draft" {
		return p.Conflict("草稿不能覆盖已发布题目")
	}
	var n int
	if err = d.row("select count(*) from question_options where question_id=$1", id).Scan(&n); err != nil {
		return err
	}
	if n != 0 && n != len(q.Choices) {
		return p.Conflict("更改选项数量请使用新题目编码")
	}
	// 先清除旧正确标记，避免切换答案时触发部分唯一索引。原选项 ID 保留。
	if err = d.exec("update question_options set is_correct=false where question_id=$1 and is_correct", id); err != nil {
		return err
	}
	if err = d.exec(`insert into question_options(question_id,source_no,content,is_correct)
 select $1,ord::int,value,ord=$3 from unnest($2::text[]) with ordinality as x(value,ord)
 on conflict(question_id,source_no) do update set content=excluded.content,is_correct=excluded.is_correct`, id, q.Choices, q.Answer); err != nil {
		return err
	}
	d.result.Questions[q.Code] = id
	if q.Status == "draft" {
		return nil
	}
	return d.exec("update questions set status='published' where id=$1 and status='draft'", id)
}

// 只引用已有题时无需再次提供题干。旧题也可以通过 #数字 ID 引用。
func (d *importer) resolve(code, skill string) (int64, error) {
	var id int64
	if !valid(code) {
		return 0, p.Bad("无效题目引用")
	}
	column := "q.import_code"
	var ref any = code
	if strings.HasPrefix(code, "#") {
		n, e := strconv.ParseInt(code[1:], 10, 64)
		if e != nil || n <= 0 {
			return 0, p.Bad("无效的旧题 ID")
		}
		column = "q.id"
		ref = n
	}
	err := d.row(`select q.id from questions q join question_types t on t.code=q.type_code
 where `+column+`=$1 and q.level=$2 and q.status='published'
 and ($3='' or t.skill=$3)`, ref, d.level, skill).Scan(&id)
	if err != nil {
		return 0, at("题目 "+code, err)
	}
	return id, nil
}
