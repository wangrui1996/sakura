package attempt

import (
	"encoding/json"
)

type examSession struct {
	Version int64  `json:"session_version"`
	Key     string `json:"session_key"`
}

type entry struct {
	ID      int64           `json:"id"`
	Session *examSession    `json:"exam_session,omitempty"`
	Attempt json.RawMessage `json:"attempt,omitempty"`
}

type phase struct {
	Active   bool   `json:"active"`
	Section  int64  `json:"section_id"`
	Status   string `json:"section_status"`
	Revision int64  `json:"revision"`
}

type startInput struct {
	WrongFrom    int64  `json:"wrong_from"`
	Mode         string `json:"mode"`
	PaperID      int64  `json:"paper_id"`
	UnitID       int64  `json:"unit_id"`
	VocabularyID int64  `json:"vocabulary_id"`
	GrammarID    int64  `json:"grammar_id"`
}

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

type answerInput struct {
	Option   *int64 `json:"option_id"`
	Expected *int64 `json:"expected_option_id"`
}

type attemptState struct {
	phase        phase
	mode, status string
	policy       modePolicy
	expired      bool
}

type sectionState struct {
	id            int64
	started, last bool
}
