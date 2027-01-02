// Every request belongs to one login generation. Invalidate it before notifying
// reactive consumers so a late response cannot overwrite the next identity.
export function createSessionLifecycle(state, reset, notify) {
  let revision = 0
  let lifetime = new AbortController()

  function replace(user, ended = false, broadcast = true) {
    const previous = lifetime
    revision++
    lifetime = new AbortController()
    previous.abort()
    reset()
    state.ready = false
    state.error = ''
    state.ended = ended
    state.user = user
    if (broadcast) notify()
  }

  function invalidate(error) {
    if (!state.user) return false
    replace(null, error.code === 'SESSION_EXPIRED'
      ? '登录已过期，请重新登录。'
      : '当前登录已失效或账号已在其他设备登录，请重新登录。')
    return true
  }

  async function current(task, apply) {
    const version = revision
    const data = await task()
    if (version !== revision) throw new DOMException('登录会话已变更', 'AbortError')
    return apply(data)
  }

  return {
    version: () => revision,
    signal: () => lifetime.signal,
    scope: () => state.user?.session_scope,
    replace, invalidate, current,
  }
}
