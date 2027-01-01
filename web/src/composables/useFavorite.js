import { onScopeDispose } from 'vue'
import { previewChange, finishChange, useChanges, overlayRows } from '../stores/mutations.js'
import { api, currentSession } from '../api/client.js'
import { createFlagQueue } from './optimisticFlag.js'
import { toast } from '../stores/feedback.js'

const toggleFlag = createFlagQueue()
export function useFavorite(items,level) {
  let disposed=false
  onScopeDispose(()=>{disposed=true})
  useChanges(event=>{
    if (event.kind!=='question' || (!event.remote && !event.detached)) return
    edits.set(event.id,event.value)
    reconcile(items?.value || [])
  })
  const edits = new Map()
  function reconcile(rows) {
    overlayRows(rows,'question')
    for (const row of rows) {
      if (edits.has(row.question_id)) row.favorite = edits.get(row.question_id)
    }
  }
  async function toggle(row) {
    if (!row) return
    const session = currentSession(), id = row.question_id
    const event={kind:'question',id,level:level?.(),field:'favorite'}
    const result = await toggleFlag(session+':'+id, row.favorite, {
      valid: () => currentSession() === session,
      save: value => api.favorite(id, value),
      verify: async value => (await api.favoriteState(id)) === value ? true : undefined,
      apply(value) {
        event.value=value
        previewChange(event,row)
        edits.set(id,value)
        row.favorite = value
      }
    })
    if (!result || session!==currentSession()) return
    finishChange(event,!!result.error,disposed)
    if (result.error) toast('收藏保存失败，已恢复原状态。' + result.error.message)
  }
  return { toggle, reconcile }
}
