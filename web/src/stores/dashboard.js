import { api } from '../api/client.js'
import { createResources } from '../composables/useResource.js'

const definitions = {
  learning: ['学习进度', []],
  positions: ['继续学习', []],
  mistakes: ['待复习错题', 0],
  summary: ['累计正确率', null],
  abilities: ['专项能力', null],
  history: ['最近记录', { active: [], recent: [] }, data => ({
    active: data.active_attempts, recent: data.recent_attempts
  })]
}

let home
export function useDashboard(level) {
  if (!home) {
    home = createResources(definitions, async (keys, signal) => {
      const all = keys.length === Object.keys(definitions).length
      const data = await api.dashboard(all ? null : keys.join(','), signal)
      if (data.level !== level) throw new Error('等级已变化')
      return data
    })
  }
  return home.use()
}

export function resetDashboard() {
  home?.dispose()
  home = undefined
}
export function invalidateDashboard(keys) {
  home?.invalidate(keys)
}
export function adjustLearning(skill, delta) {
  if (!delta) return
  home?.update('learning', rows => rows.map(row => {
    if (row.skill !== skill) return row
    const learned = Math.min(row.total, Math.max(0, row.learned + delta))
    return { ...row, learned, completion_percent: row.total ? 100 * learned / row.total : 0 }
  }))
}
export function setRecent(skill, row, viewed_at) {
  home?.update('positions', rows => [{
    skill, unit_id: row.unit_id, item_id: row.id, level: row.level,
    label: row.word || row.pattern, title: row.unit_title, viewed_at
  }, ...rows.filter(entry => entry.skill !== skill)])
}
