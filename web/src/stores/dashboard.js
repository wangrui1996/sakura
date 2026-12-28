import { onBeforeUnmount } from 'vue'
import { api } from '../api/client.js'
import { useResource } from '../composables/useResource.js'

// One instance per keyed HomeProgress (account and level). All first loads
// share a single request; a retry asks only for its own section.
export function useDashboard(level) {
  const owner = new AbortController()
  onBeforeUnmount(() => owner.abort())
  let pending
  function initial() {
    if (!pending) {
      const signal = AbortSignal.any([owner.signal, AbortSignal.timeout(15000)])
      pending = api.dashboard(null, signal).finally(() => { pending = null })
    }
    return pending
  }
  function section(key, empty, label, select = data => data[key]) {
    let first = true
    return useResource(async signal => {
      const request = first ? initial() : api.dashboard(key, signal)
      first = false
      const data = await request
      if (data.level !== level || data.errors?.[key]) throw new Error(label)
      return select(data)
    }, empty, label)
  }
  return {
    learning: section('learning', [], '学习进度'),
    positions: section('positions', [], '继续学习'),
    mistakes: section('mistakes', 0, '待复习错题'),
    summary: section('summary', null, '累计正确率'),
    abilities: section('abilities', null, '专项能力'),
    history: section('history', { active: [], recent: [] }, '最近记录', data => ({
      active: data.active_attempts, recent: data.recent_attempts,
    })),
  }
}
