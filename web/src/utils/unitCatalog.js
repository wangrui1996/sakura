const groupSize = 5

export function unitState(unit) {
  if (unit.is_completed) return '已完成'
  return unit.learned_count > 0 ? '学习中' : '未开始'
}

export function unitTitle(unit) {
  const title = unit.title?.trim()
  if (!title || /^第\s*\d+\s*单元$/.test(title)) return '第 ' + unit.position + ' 单元'
  return title.replace(/\s+/g, '').startsWith('第' + unit.position + '单元') ? title : '第 ' + unit.position + ' 单元 · ' + title
}

export function unitGroups(rows, selected, state) {
  const groups = new Map()
  for (const unit of rows) {
    if (selected !== '' && unit.id !== selected) continue
    if (state && unitState(unit) !== state) continue
    const index = Math.floor((unit.position - 1) / groupSize)
    if (!groups.has(index)) groups.set(index, [])
    groups.get(index).push(unit)
  }
  return [...groups.keys()].sort((a,b) => a-b).map(index => {
    const units = groups.get(index).sort((a,b) => a.position - b.position)
    const first = units[0].position, last = units.at(-1).position
    return { index, label: first === last ? '第 ' + first + ' 单元' : '第 ' + first + '–' + last + ' 单元', units }
  })
}

export function predictUnit(rows, recent) {
  const available = rows.filter(row => row.item_count > 0)
  return available.find(row => row.id === recent) ??
    available.find(row => row.learned_count > 0 && !row.is_completed) ??
    available.find(row => !row.is_completed) ?? available[0]
}
