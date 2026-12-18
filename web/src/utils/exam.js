export const pendingSection = attempt => attempt.sections.find(s => !s.submitted_at)
export function sectionTime(section, now) {
  if (!section.started_at) return 0
  const end = section.submitted_at ? Date.parse(section.submitted_at) : now
  return Math.max(0, end - Date.parse(section.started_at))
}
export function clock(ms) {
  const seconds = Math.floor(ms / 1000)
  return [Math.floor(seconds / 3600), Math.floor(seconds / 60) % 60, seconds % 60]
    .map(n => String(n).padStart(2, '0')).join(':')
}
export function paperName(paper) {
  const date = [paper.exam_year && paper.exam_year + '年', paper.exam_month && paper.exam_month + '月'].filter(Boolean).join('')
  return [paper.level, paper.mode === 'past_exam' ? '真题' : '模拟考试', date || paper.paper_title].filter(Boolean).join(' · ')
}
export function domain(item) {
  if (item.skill === 'listening') return '听力'
  if (item.skill === 'reading') return '阅读'
  return '语言知识'
}
export function domains(items) {
  const groups = new Map()
  for (const item of items) {
    const name = domain(item)
    if (!groups.has(name)) groups.set(name, { name, first: item.id, total: 0, correct: 0 })
    const row = groups.get(name)
    row.total++
    if (item.result === 'correct') row.correct++
  }
  return [...groups.values()]
}
