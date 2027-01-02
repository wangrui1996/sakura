import { useChanges, overlayRows } from '../stores/mutations.js'
import { api } from '../api/client.js'
import { toast } from '../stores/feedback.js'
import { useFlagMutation } from './useFlagMutation.js'

export function useFavorite(items, level) {
  const mutate = useFlagMutation()
  const edits = new Map()

  function reconcile(rows) {
    overlayRows(rows, 'question')
    for (const row of rows) {
      if (edits.has(row.question_id)) row.favorite = edits.get(row.question_id)
    }
  }
  if (items) useChanges(event => {
    if (event.kind !== 'question' || (!event.remote && !event.detached)) return
    edits.set(event.id, event.value)
    reconcile(items.value || [])
  })

  function setFavorite(row, target) {
    const id = row.question_id
    const event = { kind:'question', id, level:level?.(), field:'favorite' }
    return mutate(event, row, {
      // Favorites list rows omit the flag. Their membership implies true.
      initial: row.favorite ?? (target === false),
      target,
      save: value => api.favorite(id, value),
      verify: async value => (await api.favoriteState(id)) === value ? true : undefined,
      apply(value) {
        if (items) edits.set(id, value)
        row.favorite = value
      }
    })
  }

  async function toggle(row) {
    if (!row) return
    const result = await setFavorite(row)
    if (result?.error) toast('收藏保存失败，已恢复原状态。' + result.error.message)
  }

  return { toggle, reconcile, setFavorite, removeFavorite: row => setFavorite(row, false) }
}
