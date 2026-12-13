package admin

import (
	"fmt"
	p "sakura/server/internal/platform"
	"strings"
)

type unit struct {
	ExistingID  *int64 `json:"existing_id"`
	Code        string `json:"code"`
	Title       string `json:"title"`
	Position    int    `json:"sort_order"`
	Description string `json:"description"`
}
type item struct {
	Code      string         `json:"code"`
	Position  int            `json:"sort_order"`
	Word      string         `json:"word"`
	Reading   string         `json:"reading"`
	Accent    string         `json:"accent"`
	Part      string         `json:"part_of_speech"`
	Grammar   string         `json:"grammar"`
	Meaning   string         `json:"meaning"`
	Content   map[string]any `json:"content"`
	Questions []string       `json:"questions"`
}

func (d *importer) learning(skill string, b batch) error {
	u := b.Unit
	if !valid(u.Code) || u.Position <= 0 || strings.TrimSpace(u.Title) == "" {
		return p.Bad("请填写单元 code、title 和正整数 sort_order")
	}
	// 旧库单元只能按显式 ID 绑定一次，避免按同名或同位置误合并。
	if u.ExistingID != nil {
		var bound int64
		if err := d.row(`update learning_units set import_code=$1 where id=$2 and level=$3 and skill=$4
    and (import_code is null or import_code=$1) returning id`, u.Code, *u.ExistingID, d.level, skill).Scan(&bound); err != nil {
			return at("unit.existing_id", err)
		}
	}
	var uid int64
	err := d.row(`insert into learning_units(import_code,level,skill,position,title,description)
 values($1,$2,$3,$4,$5,$6) on conflict(level,skill,import_code) do update set
 position=excluded.position,title=excluded.title,description=excluded.description returning id`, u.Code, d.level, skill, u.Position, u.Title, u.Description).Scan(&uid)
	if err != nil {
		return at("unit", err)
	}
	d.result.UnitID = uid
	for i, v := range b.Items {
		if err = d.item(uid, skill, v); err != nil {
			return at(fmt.Sprintf("items[%d]", i), err)
		}
	}
	groups := b.UnitGroups
	if b.UnitQuestions != nil {
		if groups != nil {
			return p.Bad("unit_groups 与 unit_questions 不能同时提供")
		}
		groups = []group{{Label: "单元练习", Questions: b.UnitQuestions}}
	}
	if groups == nil {
		return nil
	}
	return d.paper(paper{Code: u.Code, Kind: "unit", Title: u.Title, Sections: []section{{Title: u.Title, Groups: groups}}}, &uid)
}
func (d *importer) item(uid int64, skill string, v item) error {
	if !valid(v.Code) || d.result.Items[v.Code] != 0 || v.Position <= 0 || strings.TrimSpace(v.Meaning) == "" {
		return p.Bad("请检查知识点 code、sort_order 及 meaning")
	}
	if v.Content == nil {
		v.Content = map[string]any{}
	}
	var id int64
	var err error
	var clear, link string
	if skill == "vocabulary" {
		if strings.TrimSpace(v.Word) == "" || v.Grammar != "" {
			return p.Bad("请填写 word")
		}
		err = d.row(`insert into vocabulary_items(unit_id,source_no,position,word,reading,accent,part_of_speech,meaning,content)
    values($1,$2,$3,$4,$5,$6,$7,$8,$9) on conflict(unit_id,source_no) do update set
    position=excluded.position,word=excluded.word,reading=excluded.reading,accent=excluded.accent,
    part_of_speech=excluded.part_of_speech,meaning=excluded.meaning,content=excluded.content returning id`,
			uid, v.Code, v.Position, v.Word, v.Reading, v.Accent, v.Part, v.Meaning, v.Content).Scan(&id)
		clear = "delete from vocabulary_questions where vocabulary_id=$1"
		link = "insert into vocabulary_questions(vocabulary_id,question_id,position) values($1,$2,$3)"
	} else {
		if strings.TrimSpace(v.Grammar) == "" || v.Word != "" {
			return p.Bad("请填写 grammar")
		}
		err = d.row(`insert into grammar_points(unit_id,source_no,position,pattern,reading,meaning,content)
    values($1,$2,$3,$4,$5,$6,$7) on conflict(unit_id,source_no) do update set
    position=excluded.position,pattern=excluded.pattern,reading=excluded.reading,
    meaning=excluded.meaning,content=excluded.content returning id`,
			uid, v.Code, v.Position, v.Grammar, v.Reading, v.Meaning, v.Content).Scan(&id)
		clear = "delete from grammar_questions where grammar_id=$1"
		link = "insert into grammar_questions(grammar_id,question_id,position) values($1,$2,$3)"
	}
	if err != nil {
		return err
	}
	d.result.Items[v.Code] = id
	if v.Questions == nil {
		return nil
	}
	if err = d.exec(clear, id); err != nil {
		return err
	}
	for i, code := range v.Questions {
		qid, e := d.resolve(code, skill)
		if e != nil {
			return e
		}
		if e = d.exec(link, id, qid, i+1); e != nil {
			return e
		}
	}
	return nil
}
