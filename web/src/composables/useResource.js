import { backgroundRead } from '../api/transport.js'
import { onBeforeUnmount, onMounted, shallowReactive } from 'vue'

// One request can hydrate several sections. Each section expires and retries
// independently. A mounted consumer never needs to discard usable data.
export function createResources(definitions, fetchGroup, ttl = 60000) {
  const entries = new Map()
  const resources = {}
  const requests = new Map()
  const visible = new Map()
  let disposed = false

  for (const [key, [label, initial, select = result => result[key]]] of Object.entries(definitions)) {
    const state = shallowReactive({
      data: initial, loading: true, error: '', label,
      retry: () => refresh([key], true)
    })
    entries.set(key, { state, select, expires: 0, ready: false, version: 0 })
    resources[key] = state
  }

  async function refresh(keys = [...entries.keys()], force = false, background) {
    if (disposed) return
    const selected = keys.filter(key => {
      const entry = entries.get(key)
      return !entry.pending && (force || entry.expires <= Date.now())
    })
    if (!selected.length) return
    const controller = new AbortController()
    requests.set(controller, { selected, background })
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(15000), ...(background ? [background] : [])])
    for (const key of selected) {
      const entry = entries.get(key)
      entry.pending = { version: entry.version }
      entry.state.loading = !entry.ready
      entry.state.error = ''
    }
    let result
    try {
      result = await fetchGroup(selected, background ? backgroundRead(signal) : signal)
    } catch {
      // Preserve previous values on transient failures. Cold sections get a retry.
    } finally {
      requests.delete(controller)
    }
    if (disposed) return
    const changed = []
    for (const key of selected) {
      const entry = entries.get(key)
      const { state, pending } = entry
      entry.pending = null
      if (controller.signal.aborted || pending.version !== entry.version || (background && (!result || signal.aborted))) {
        changed.push(key)
        continue
      }
      if (result && !result.errors?.[key]) {
        state.data = entry.select(result)
        entry.ready = true
        entry.expires = Date.now() + ttl
      } else if (!entry.ready) {
        state.error = state.label + (signal.aborted ? '加载超时' : '加载失败') + '，请重试。'
      }
      state.loading = false
    }
    if (changed.length) void refresh(changed.filter(key => visible.has(key)))
  }

  function invalidate(keys = [...entries.keys()]) {
    for (const key of keys) {
      const entry = entries.get(key)
      entry.version++
      entry.expires = 0
    }
    void refresh(keys.filter(key => visible.has(key)))
  }
  function update(key, transform) {
    const entry = entries.get(key)
    // A read crossing a write may already include the change. Reconcile instead
    // of allowing an older response to overwrite a successful local mutation.
    if (entry.pending) invalidate([key])
    if (entry.ready) entry.state.data = transform(entry.state.data)
  }
  function use(keys = [...entries.keys()]) {
    const check = () => { if (!document.hidden) void refresh(keys) }
    onMounted(() => {
      keys.forEach(key => visible.set(key, (visible.get(key) || 0) + 1))
      void refresh(keys)
      document.addEventListener('visibilitychange', check)
    })
    onBeforeUnmount(() => {
      for (const key of keys) {
        const count = visible.get(key) - 1
        if (count) visible.set(key,count)
        else visible.delete(key)
      }
      for (const [controller, job] of requests) {
        if (!job.background && !job.selected.some(key => visible.has(key))) controller.abort()
      }
      document.removeEventListener('visibilitychange', check)
    })
    return resources
  }
  function dispose() {
    disposed = true
    for (const request of requests.keys()) request.abort()
  }
  return { resources, refresh, invalidate, update, use, dispose }
}
