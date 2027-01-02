package attempt

import (
	_ "embed"
	p "sakura/server/internal/platform"
	"strings"
)

//go:embed sql/answer.sql
var answerSQL string

//go:embed sql/append_items.sql
var appendItemsSQL string

//go:embed sql/claim.sql
var claimSQL string

//go:embed sql/close_stream.sql
var closeStreamSQL string

//go:embed sql/detail.sql
var detailTemplate string

//go:embed sql/examples.sql
var examplesSQL string

//go:embed sql/feedback.sql
var feedbackSQL string

//go:embed sql/grade.sql
var gradeSQL string

//go:embed sql/next_section.sql
var nextSectionSQL string

//go:embed sql/paper_items.sql
var paperItemsSQL string

//go:embed sql/probe.sql
var probeSQL string

//go:embed sql/retry.sql
var retrySQL string

//go:embed sql/sections.sql
var sectionsSQL string

//go:embed sql/session.sql
var sessionSQL string

//go:embed sql/stream.sql
var streamSQL string

var detailSQL = strings.Replace(detailTemplate, "/*unit_limit*/", p.BlockLimit("$3", "$4"), 1)
