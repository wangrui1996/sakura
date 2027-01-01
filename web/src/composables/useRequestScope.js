import { onScopeDispose } from 'vue'

// A scope owns only view reads. Shared resources and writes have independent owners.
export function useRequestScope() {
  const lifetime = new AbortController()
  let latest
  onScopeDispose(() => lifetime.abort())
  return {
    signal:lifetime.signal,
    replace() {
      latest?.abort()
      latest = new AbortController()
      return AbortSignal.any([lifetime.signal,latest.signal])
    }
  }
}
