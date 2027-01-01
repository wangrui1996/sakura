// Polls are read-only. Invalidate a snapshot before any answer or phase change,
// including when the transport has already handed a late response to JS.
export function createExamSync(read, apply, report) {
  let active
  function interrupt() {
    active?.abort()
    active = undefined
  }
  async function poll() {
    if (active) return
    const owner = active = new AbortController()
    try {
      const data = await read(AbortSignal.any([owner.signal, AbortSignal.timeout(10000)]))
      if (owner === active) apply(data)
    } catch {
      if (owner === active) report()
    } finally {
      if (owner === active) active = undefined
    }
  }
  return { poll, interrupt }
}
