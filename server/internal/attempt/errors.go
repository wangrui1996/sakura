package attempt

import (
	p "sakura/server/internal/platform"
)

func replaced() error {
	return p.CodedFailure{Failure: p.Failure{Status: 409, Msg: "本场考试已在其他页面或设备继续"}, Code: "EXAM_SESSION_REPLACED"}
}

var (
	errFinished     = p.BusinessError(409, "EXAM_FINISHED", "考试未在进行中")
	errStage        = p.BusinessError(409, "EXAM_STAGE_CHANGED", "考试阶段已变化，请刷新")
	errConflict     = p.BusinessError(409, "ANSWER_CONFLICT", "答案已在其他页面更改，请核对后重新选择")
	errLocked       = p.BusinessError(409, "QUESTION_LOCKED", "本题已锁定")
	errHistory      = p.Failure{Status: 403, Msg: "该记录已超出可查看的历史范围"}
	errNotSubmitted = p.Conflict("请先交卷")
)
