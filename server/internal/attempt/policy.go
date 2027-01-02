package attempt

import p "sakura/server/internal/platform"

// Immediate grading also locks the first answer. Retries are separate records.
type modePolicy struct {
	exam, stream, paged, retry bool
}

func policyFor(mode string) (modePolicy, error) {
	switch mode {
	case "past_exam", "mock_exam":
		return modePolicy{exam: true, paged: true}, nil
	case "unit_practice":
		return modePolicy{paged: true, retry: true}, nil
	case "example_practice":
		return modePolicy{}, nil
	case "specialized", "mistakes", "favorites":
		return modePolicy{stream: true, retry: true}, nil
	default:
		return modePolicy{}, p.Bad("未知训练模式")
	}
}

func (s attemptState) active() bool { return s.status == "active" }

func (s attemptState) canSubmit() error {
	if s.policy.stream {
		return p.Conflict("请使用结束练习接口")
	}
	if s.policy.exam {
		return p.Conflict("请按阶段提交考试")
	}
	return nil
}

func (s attemptState) canView(resultOnly bool) error {
	if s.expired {
		return errHistory
	}
	if resultOnly && s.status != "submitted" {
		return errNotSubmitted
	}
	return nil
}

func (s sectionState) transition(id int64, submit bool) error {
	if s.id != id || s.started != submit {
		return errStage
	}
	return nil
}
