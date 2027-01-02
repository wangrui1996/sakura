import { pendingSection } from '../../../utils/exam.js'

export function phaseChanged(attempt,probe) {
  const stage=pendingSection(attempt)
  const revision=attempt.sections.reduce((n,s)=>n+Number(!!s.started_at)+Number(!!s.submitted_at),0)
  return probe.active && (probe.section_id!==stage?.paper_section_id ||
    probe.section_status!==(stage?.started_at ? 'started' : 'waiting') || probe.revision!==revision)
}

// Polls are read-only. Invalidate a snapshot before any answer or phase change,
// including when the transport has already handed a late response to JS.
export function createExamSync(read, apply, report) {
  let active
  function interrupt() {
    active?.abort()
    active = undefined
  }
  async function poll(manual=false) {
    if (active) return
    const owner = active = new AbortController()
    try {
      const data = await read(AbortSignal.any([owner.signal, AbortSignal.timeout(10000)]),manual)
      if (owner === active) apply(data,manual)
    } catch {
      if (owner === active) report()
    } finally {
      if (owner === active) active = undefined
    }
  }
  return { poll, interrupt }
}
