import { levels, skills, trainingInput } from './domain.js'

export const sourceNames = {
  independent: '独立练习题', example: '知识点例题', unit: '单元练习',
  past: '历年真题', mock: '模拟试卷',
}
export const defaultSources = ['independent', 'example', 'unit']
export const usesMaterials = skill => ['reading', 'listening'].includes(skill)

export function practiceSettings(query, target) {
  const requested = typeof query.sources === 'string' ? query.sources.split(',') : []
  const sources = Object.keys(sourceNames).filter(key => requested.includes(key))
  const skill = Object.hasOwn(skills, query.skill) ? query.skill : ''
  return {
    level: levels.includes(query.level) ? query.level : target,
    skill, type_code: typeof query.type_code === 'string' ? query.type_code : '',
    sources: sources.length ? sources : [...defaultSources],
    random: query.random === 'true',
    count: usesMaterials(skill) && query.count !== 'questions' ? 'materials' : 'questions',
  }
}

export function practiceRequest(mode, settings, limit, loggedIn, restart = false) {
  const { level, skill, type_code, random, sources, count } = settings
  const n = Number(limit)
  const specialized = mode === 'specialized'
  const materials = specialized && count === 'materials'
  const all = specialized && count === 'all'
  const max = materials ? 20 : 100
  if (!all && (!Number.isInteger(n) || n < 1 || n > max)) throw new Error(`数量必须为 1–${max} 的整数`)
  if (!specialized) return trainingInput(mode, skill, type_code, n)
  if (!sources.length) throw new Error('请至少选择一种题目来源')
  if (materials && !usesMaterials(skill)) throw new Error('按材料练习仅支持阅读和听力')
  if (all && !loggedIn) throw new Error('请登录后使用全部题目')
  if (restart && (random || !loggedIn)) throw new Error('只有登录后的顺序训练可以重开')
  const size = all ? { all: true } : materials ? { material_limit: n } : { limit: n }
  const common = { level, skill, type_code, random, ...size }
  if (!loggedIn) return { ...common, sources: sources.join(',') }
  return { mode, ...common, sources: [...sources], ...(restart ? { restart: true } : {}) }
}

export function practiceLink(row) {
  const f = row.practice_filter
  if (!f?.sources?.length) return '/training/specialized'
  return { name: 'training', params: { mode: 'specialized' }, query: {
    level: row.level, skill: f.skill || undefined, type_code: f.type_code || undefined,
    sources: f.sources.join(','), random: String(f.random), count: f.by_material ? 'materials' : 'questions',
  } }
}

export function practiceSummary(f, names = {}) {
  if (!f) return ''
  return [names[f.type_code] || skills[f.skill] || '全部能力', f.random ? '随机' : '顺序',
    f.by_material ? '按材料' : '按题', f.sources?.map(key => sourceNames[key] || key).join('、')].filter(Boolean).join(' · ')
}

export function answerGroups(items, unit) {
  const groups = []
  for (const item of items) {
    const key = unit ? JSON.stringify([item.section_id, item.group_id ?? item.group, item.instructions]) : ''
    if (groups.at(-1)?.key !== key) groups.push({ key, label: unit ? item.group : '', items: [] })
    groups.at(-1).items.push(item)
  }
  return groups
}
