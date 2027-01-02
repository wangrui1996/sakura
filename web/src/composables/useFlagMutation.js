import { onScopeDispose } from 'vue'
import { currentSession } from '../api/client.js'
import { previewChange, finishChange } from '../stores/mutations.js'
import { createFlagQueue } from './optimisticFlag.js'

// Share pending writes between views, but never between accounts, kinds or fields.
const enqueue = createFlagQueue()

export function useFlagMutation() {
  let detached = false
  onScopeDispose(() => { detached = true })

  return async function mutate(event, row, { initial = row[event.field], target, save, verify, apply }) {
    if (detached) return
    const session = currentSession()
    const valid = () => session === currentSession()
    const key = [session, event.kind, event.id, event.field].join(':')
    const result = await enqueue(key, initial, {
      valid, target, save, verify,
      apply(value, saved) {
        event.value = value
        previewChange(event, row)
        apply(value, saved)
      }
    })
    // Only the last intent publishes. An unmounted view may still finish a write.
    if (!result || !valid()) return
    finishChange(event, !!result.error, detached)
    return { ...result, detached }
  }
}
