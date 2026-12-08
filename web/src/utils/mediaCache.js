// Cache only within a single attempt view; never persist protected assets.
export function createAudioCache(fetchBlob, maxBytes = 64 * 1024 * 1024, maxEntries = 2) {
  const entries = new Map(), pending = new Map(), controller = new AbortController()
  let bytes = 0
  async function get(id) {
    if (controller.signal.aborted) throw new DOMException('Cache closed', 'AbortError')
    if (entries.has(id)) { const blob = entries.get(id); entries.delete(id); entries.set(id, blob); return blob }
    if (pending.has(id)) return pending.get(id)
    const task = (async () => {
      const blob = await fetchBlob(id, controller.signal)
      if (!controller.signal.aborted && blob.size <= maxBytes) {
        while (entries.size && (entries.size >= maxEntries || bytes + blob.size > maxBytes)) { const key = entries.keys().next().value; bytes -= entries.get(key).size; entries.delete(key) }
        entries.set(id, blob); bytes += blob.size
      }
      return blob
    })()
    pending.set(id, task)
    try { return await task } finally { pending.delete(id) }
  }
  function dispose() { controller.abort(); entries.clear(); pending.clear(); bytes = 0 }
  return { get, dispose }
}
