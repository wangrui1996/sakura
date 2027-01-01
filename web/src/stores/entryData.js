import { backgroundRead } from '../api/transport.js'
import { api } from '../api/client.js'

// Read-only options and default paper lists. A real page can adopt a running
// read. If speculative work fails, retry once as a normal foreground request.
export function createEntryCache() {
  const entries = new Map()
  function read(key, load, background) {
    const existing = entries.get(key)
    if (existing?.pending && !existing.signal.aborted) {
      if (existing.background && !background) {
        return existing.pending.catch(error => {
          if (existing.controller.signal.aborted) throw error
          return read(key, load)
        })
      }
      return existing.pending
    }
    if (existing?.expires > Date.now()) return Promise.resolve(existing.data)
    const controller = new AbortController()
    const signals = [controller.signal, AbortSignal.timeout(15000)]
    if (background) signals.push(background)
    const signal = AbortSignal.any(signals)
    const entry = { controller, signal, background }
    entries.set(key, entry)
    entry.pending = load(background ? backgroundRead(signal) : signal).then(data => {
      signal.throwIfAborted()
      entry.data = data
      entry.expires = Date.now() + 60000
      return data
    }).finally(() => { entry.pending = null })
    return entry.pending
  }
  function clear(prefix = '') {
    for (const [key, entry] of entries) {
      if (!key.startsWith(prefix)) continue
      entries.delete(key)
      entry.controller.abort()
    }
  }
  function updatePaperCount(id,delta) {
    if (!delta) return
    for (const [key,entry] of entries) {
      if (!key.startsWith('papers:')) continue
      if (entry.pending) { entries.delete(key); continue }
      const active=entry.data?.find(row=>row.active?.id===id)?.active
      if (active) active.answered=Math.max(0,Math.min(active.total,active.answered+delta))
    }
  }
  return { read, clear, updatePaperCount }
}

const cache = createEntryCache()
export const updatePaperCount = cache.updatePaperCount
export const clearEntryData = cache.clear
export const papers = (level, kind, signal) => cache.read('papers:'+level+':'+kind,
  s => api.papers({level,kind}, s), signal)
export const types = (level, signal) => cache.read('types:'+level, s => api.types(level,s), signal)
export const preferences = (level, signal) => cache.read('preferences:'+level, s => api.preferences(s), signal)
