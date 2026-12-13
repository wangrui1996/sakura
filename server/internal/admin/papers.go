package admin

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	p "sakura/server/internal/platform"
	"strconv"
	"strings"
)

type paper struct {
	Code     string    `json:"code"`
	Kind     string    `json:"kind"`
	Title    string    `json:"title"`
	Year     *int      `json:"exam_year"`
	Month    *int      `json:"exam_month"`
	Sections []section `json:"sections"`
}
type section struct {
	Title    string  `json:"title"`
	Duration *int    `json:"duration_seconds"`
	Groups   []group `json:"groups"`
}
type group struct {
	Label        string   `json:"label"`
	Instructions string   `json:"instructions"`
	Questions    []string `json:"questions"`
	Numbers      []string `json:"item_nos"`
}

func (d *importer) paper(v paper, uid *int64) error {
	if !valid(v.Code) || d.result.Papers[v.Code] != 0 || strings.TrimSpace(v.Title) == "" || len(v.Sections) == 0 {
		return p.Bad("试卷 code 重复或缺少 code、title、sections")
	}
	var skill string
	if uid != nil {
		if err := d.row("select skill from learning_units where id=$1", *uid).Scan(&skill); err != nil {
			return err
		}
	}
	ids := map[string]int64{}
	used := map[int64]bool{}
	for _, s := range v.Sections {
		if len(s.Groups) == 0 || strings.TrimSpace(s.Title) == "" || uid == nil && (s.Duration == nil || *s.Duration <= 0) {
			return p.Bad("分段必须有标题和大题，考试分段需要正整数 duration_seconds")
		}
		for _, g := range s.Groups {
			if strings.TrimSpace(g.Label) == "" || len(g.Questions) == 0 || g.Numbers != nil && len(g.Numbers) != len(g.Questions) {
				return p.Bad("请检查大题名称、题目数量与原题号")
			}
			for _, code := range g.Questions {
				id, err := d.resolve(code, skill)
				if err != nil {
					return err
				}
				if used[id] {
					return p.Bad("同一份卷内题目重复 " + code)
				}
				used[id] = true
				ids[code] = id
			}
		}
	}
	// 已发布卷不可原位改编排。相同请求复用已有卷，改变编排时保留历史版本。
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(raw))
	var old, pid int64
	var previous sql.NullString
	var version int
	err = d.row(`select id,layout_hash,version from papers where level=$1 and kind=$2 and status='published'
  and ((unit_id=$3) or ($3::bigint is null and import_code=$4)) for update`, d.level, v.Kind, uid, v.Code).Scan(&old, &previous, &version)
	if err == nil {
		if previous.String == hash {
			d.result.Papers[v.Code] = old
			return nil
		}
		if err = d.exec("update papers set status='archived' where id=$1", old); err != nil {
			return err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	err = d.row(`insert into papers(level,kind,title,exam_year,exam_month,unit_id,import_code,layout_hash,version)
 values($1,$2,$3,$4,$5,$6,$7,$8,$9) returning id`, d.level, v.Kind, v.Title, v.Year, v.Month, uid, v.Code, hash, version+1).Scan(&pid)
	if err != nil {
		return err
	}
	number := 0
	for i, s := range v.Sections {
		var sid int64
		if err = d.row("insert into paper_sections(paper_id,title,position,duration_seconds) values($1,$2,$3,$4) returning id", pid, s.Title, i+1, s.Duration).Scan(&sid); err != nil {
			return err
		}
		for j, g := range s.Groups {
			var gid int64
			if err = d.row("insert into paper_groups(section_id,label,instructions,position) values($1,$2,$3,$4) returning id", sid, g.Label, g.Instructions, j+1).Scan(&gid); err != nil {
				return err
			}
			for k, code := range g.Questions {
				number++
				no := strconv.Itoa(number)
				if g.Numbers != nil {
					no = g.Numbers[k]
					if !valid(no) {
						return p.Bad("无效原题号")
					}
				}
				if err = d.exec("insert into paper_items(group_id,question_id,item_no,position) values($1,$2,$3,$4)", gid, ids[code], no, k+1); err != nil {
					return err
				}
			}
		}
	}
	if err = d.exec("update papers set status='published' where id=$1", pid); err != nil {
		return err
	}
	d.result.Papers[v.Code] = pid
	return nil
}
