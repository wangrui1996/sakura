import { levels } from './domain.js'
// 学习内容与题目练习分离，所有编号保留为字符串。
export const learningNames = Object.freeze({ vocabulary: '词汇学习', grammar: '语法学习' })
export const learningSkills = Object.freeze(Object.keys(learningNames))
export const isLearningSkill = skill => learningSkills.includes(skill)
export const relatedNames = { synonym: '近义词', antonym: '反义词', related: '关联词', homophone: '同音词', idiom: '惯用表达', derivative: '派生词' }
export const stateOptions = { all: '全部', unlearned: '待学习', learned: '已学习', favorite: '已收藏' }
export function learningLevel(requested, target) { return levels.includes(requested) ? requested : target }
export function catalogPath(skill, level, target) { return `/learning/${skill}${level !== target ? '?level=' + level : ''}` }
export const itemPath = (skill, id) => `/learning/${skill}/items/${id}`
export const unitPath = id => `/learning/units/${id}`
export function learningOrigin(from) {
  if (typeof from !== 'string') return ''
  const path = from.split('?', 1)[0]
  if (path === '/review/favorites' || /^\/learning\/units\/\d+$/.test(path)) return from
  return learningSkills.some(skill => path === `/learning/${skill}/my`) ? from : ''
}
export function filterItems(rows, state = 'all', search = '') {
  const q = search.trim().toLowerCase()
  return rows.filter(row => (state === 'all' || (state === 'learned' && row.is_learned) || (state === 'unlearned' && !row.is_learned) || (state === 'favorite' && row.is_favorite)) && (!q || [row.word, row.pattern, row.reading, row.meaning, row.source_no].some(value => String(value ?? '').toLowerCase().includes(q))))
}
export function learningReturn(attempt) {
  if (attempt?.mode === 'unit_practice' && attempt.unit_id) return unitPath(attempt.unit_id)
  if (attempt?.mode === 'example_practice') {
    for (const skill of learningSkills) {
      const id = attempt[skill + '_id']
      if (id) return itemPath(skill, id)
    }
  }
  return null
}
export function practiceInput(kind, id) {
  if (!Number.isSafeInteger(id) || id <= 0) throw new Error('无效学习内容 ID')
  if (kind === 'unit') return { mode: 'unit_practice', unit_id: id }
  if (isLearningSkill(kind)) return { mode: 'example_practice', [kind + '_id']: id }
  throw new Error('无效学习类型')
}
export function listValue(value) { return Array.isArray(value) ? value : [] }

// 最近浏览仅用于单元排序，不参与已学习统计。
export function recentUnit(userId, level, skill, unitId) {
  if (!userId) return null
  const key = 'sakura.lastUnit.' + [userId, level, skill].join('.')
  try {
    if (unitId) sessionStorage.setItem(key, String(unitId))
    return Number(sessionStorage.getItem(key)) || null
  } catch { return null }
}

export function matchRelated(rows, currentId, word) {
  const matches = rows.filter(row => row.id !== currentId && row.word && row.word === word.word &&
    (!word.reading || !row.reading || row.reading === word.reading))
  return matches.length === 1 ? matches[0].id : null
}
