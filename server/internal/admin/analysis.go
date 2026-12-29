package admin

import (
	"encoding/xml"
	"io"
	p "sakura/server/internal/platform"
	"strings"
)

type analysisEntry struct {
	Code    string `json:"material_code"`
	Content string `json:"content"`
}

// Restrict model output to balanced, attribute-free fragments. Never interpret
// links, inline styles or external resources. The UI independently filters nodes.
func validateAnalysis(s string) error {
	if len(s) > 256<<10 {
		return p.Bad("单篇精读超过 256 KiB")
	}
	dec := xml.NewDecoder(strings.NewReader(s))
	dec.Entity = map[string]string{"nbsp": "\u00a0"}
	depth, nodes := 0, 0
	var quote, prose, note bool
	for {
		token, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return p.Bad("精读 HTML 格式错误，请闭合标签并转义特殊字符")
		}
		switch t := token.(type) {
		case xml.StartElement:
			depth++
			nodes++
			if depth > 24 || nodes > 5000 || len(t.Attr) != 0 || t.Name.Space != "" {
				return p.Bad("精读标签过多、嵌套过深或带有属性")
			}
			switch t.Name.Local {
			case "blockquote":
				if depth != 1 {
					return p.Bad("请将解析放在顶层 blockquote 中")
				}
				quote = true
			case "p", "strong", "b", "em", "i", "u", "br", "ul", "ol", "li", "ruby", "rt", "rp", "span", "small", "mark", "sub", "sup":
			default:
				return p.Bad("精读包含不允许的标签")
			}
		case xml.EndElement:
			if t.Name.Local == "blockquote" {
				quote = false
			}
			depth--
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				if depth == 0 {
					return p.Bad("请用 p 标签包裹原句")
				}
				if quote {
					note = true
				} else {
					prose = true
				}
			}
		default:
			return p.Bad("精读只接受 HTML 正文片段")
		}
	}
	if !prose || !note {
		return p.Bad("精读需要日文原句和非空的 blockquote 解析")
	}
	return nil
}

func (d *importer) saveAnalyses(entries []analysisEntry) error {
	seen := make(map[string]bool)
	for _, a := range entries {
		if !valid(a.Code) || seen[a.Code] {
			return p.Bad("精读材料编码无效或重复")
		}
		seen[a.Code] = true
		body := strings.TrimSpace(a.Content)
		if err := validateAnalysis(body); err != nil {
			return at(a.Code, err)
		}
		var id int64
		err := d.row(`insert into reading_analyses(material_id,content)
 select m.id,$3 from materials m where m.import_code=$1 and exists(
 select from questions q join question_types t on t.code=q.type_code
 where q.material_id=m.id and q.level=$2 and t.skill='reading')
 on conflict(material_id) do update set content=excluded.content,updated_at=now()
 returning material_id`, a.Code, d.level, body).Scan(&id)
		if err != nil {
			return at(a.Code, err)
		}
		d.result.Analyses = append(d.result.Analyses, a.Code)
	}
	return nil
}
