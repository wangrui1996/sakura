import { onScopeDispose } from 'vue'

// A scope owns only view reads. Shared resources and writes have independent owners.
export function useRequestScope() {
  const lifetime = new AbortController()
  let latest
  onScopeDispose(() => lifetime.abort())
  function replace() {
    latest?.abort()
    latest = new AbortController()
    return AbortSignal.any([lifetime.signal,latest.signal])
  }
  // Superseded requests cannot publish results, errors or loading state.
  async function runLatest(read, { success, failure, finish }) {
    if (lifetime.signal.aborted) return
    const signal = replace()
    try {
      const data = await read(signal)
      if (!signal.aborted) success(data)
    } catch (error) {
      if (!signal.aborted) failure(error)
    } finally {
      if (!signal.aborted) finish()
    }
  }
  return { signal:lifetime.signal, replace, runLatest }
}
