import {pendingSection} from '../../../utils/exam.js'

export const Phase=Object.freeze({
  loading:'loading', answering:'answering', submitting:'submitting',
  resting:'resting', starting:'starting', recovering:'recovering',
  revoked:'revoked', finished:'finished'
})

export function snapshotPhase(attempt) {
  if(attempt.status==='submitted')return Phase.finished
  const section=pendingSection(attempt)
  if(!section) throw new Error('考试阶段信息缺失，请重新核对')
  return section.started_at ? Phase.answering : Phase.resting
}

export function controls(phase,dirty,saving,errors) {
  const busy=phase===Phase.starting || phase===Phase.submitting
  const settled=!dirty && !saving && !errors
  return {
    busy,canAnswer:phase===Phase.answering,
    canSubmit:phase===Phase.answering && settled,
    canStart:phase===Phase.resting && settled,
    canTakeover:phase===Phase.revoked && !saving,
    canSync:!saving && [Phase.answering,Phase.resting,Phase.recovering].includes(phase)
  }
}
