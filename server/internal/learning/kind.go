package learning

import (
	p "sakura/server/internal/platform"
	"strings"
)

// All identifiers below are constants selected by server code, never user input.
type itemKind struct {
	table, progress, key, label, skill, columns string
}

var vocabulary = itemKind{"vocabulary_items", "user_vocabulary_progress", "vocabulary_id", "word", "vocabulary",
	"i.id,i.unit_id,i.source_no,i.position,i.word,i.reading,i.accent,i.part_of_speech,i.meaning"}
var grammar = itemKind{"grammar_points", "user_grammar_progress", "grammar_id", "pattern", "grammar",
	"i.id,i.unit_id,i.source_no,i.position,i.pattern,i.reading,i.meaning"}

var kinds = []itemKind{vocabulary, grammar}

func kindFor(skill string) (itemKind, error) {
	for _, k := range kinds {
		if k.skill == skill {
			return k, nil
		}
	}
	return itemKind{}, p.Bad("无效学习类型")
}

func (k itemKind) selectedItems() string {
	return " from selected_units u join " + k.table + " i on i.unit_id=u.id left join " + k.progress + " s on s." + k.key + "=i.id and s.user_id=u.viewer_id and u.viewer_id>0"
}

func (k itemKind) progressColumns() string {
	return k.columns + `,u.level,u.position as unit_position,u.title as unit_title,
        coalesce(s.is_learned,false) as is_learned,coalesce(s.is_favorite,false) as is_favorite,s.learned_at,s.updated_at,s.favorite_at`
}
func (k itemKind) matches(arg string) string {
	return `(` + arg + `='' or strpos(lower(concat_ws(' ',i.` + k.label + `,i.reading,i.meaning,i.source_no)),lower(` + arg + `))>0)`
}

// Skills returns a fresh slice so callers can safely append section names.
func Skills() []string {
	names := make([]string, len(kinds))
	for i, k := range kinds {
		names[i] = k.skill
	}
	return names
}

func IsSkill(skill string) bool {
	_, err := kindFor(skill)
	return err == nil
}

// Only server-owned itemKind descriptors can supply table or column names.
func unionKinds(build func(itemKind) string) string {
	queries := make([]string, len(kinds))
	for i, k := range kinds {
		queries[i] = build(k)
	}
	return strings.Join(queries, " union all ")
}
