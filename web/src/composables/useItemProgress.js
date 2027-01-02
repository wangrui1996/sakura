import { ref } from 'vue'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { applyProgress } from '../stores/learningCatalog.js'
import { toast } from '../stores/feedback.js'
import { learning } from './useLearningSession.js'
import { useFlagMutation } from './useFlagMutation.js'

export function useItemProgress() {
  const error = ref('')
  const mutate = useFlagMutation()
  async function update(skill, row, field) {
    if (!auth.state.user) return
    error.value = ''
    const event = { kind:skill, id:row.id, level:row.level, field }
    const result = await mutate(event, row, {
      save: value => api.patchLearning(skill, row.id, { [field]:value }),
      async verify(value) {
        const latest = await api.itemDetail(skill, row.id)
        if (latest[field] === value) return latest
      },
      apply(value, saved) {
        // Another field may have a newer write in progress.
        const patch = { [field]:value }
        const timestamp = field === 'is_learned' ? 'learned_at' : 'favorite_at'
        if (saved) patch[timestamp] = saved[timestamp]
        if (!!row[field] !== value) applyProgress(skill, row, { ...row, ...patch }, auth.level)
        learning.progressTarget(skill, row.id)(patch)
        Object.assign(row, patch)
      }
    })
    if (!result) return
    if (result.error) {
      const message = '保存失败，已恢复原状态。' + result.error.message
      if (result.detached) toast(message)
      else error.value = message
      return
    }
    if (!result.detached) return { [field]:result.value }
  }
  return { error, update }
}
