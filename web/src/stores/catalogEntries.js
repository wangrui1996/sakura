import { createResource,ttl } from '../core/resource/resource.js'
import { createScope } from '../core/resource/resourceScope.js'
import { api } from '../api/client.js'

// Read-only options and default paper lists. A real page can adopt a running
// read. If speculative work fails, retry once as a normal foreground request.
export function createEntryCache() {
  const scope=createScope()
  function read(key,load,background) {
    const resource=scope.get(key,()=>createResource(load,{
      lifetime:key.startsWith('types:')?ttl.types:ttl.normal
    }))
    return resource.load(background)
  }
  function clear(prefix) {scope.clear(prefix)}
  function updatePaperCount(id,delta) {
    if (!delta) return
    scope.each('papers:',entry=>{
      if (entry.pending) entry.invalidate()
      const active=entry.data?.find(row=>row.active?.id===id)?.active
      if (active) active.answered=Math.max(0,Math.min(active.total,active.answered+delta))
    })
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
