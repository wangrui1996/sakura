// 使用完整阶段索引而非当前加载页，跨页跳题也保留原编号。
export function paperNumbers(items) {
  const groups = [], byId = new Map()
  for (const q of items) {
    let group = groups.at(-1)
    if (!group || group.id !== q.group_id) {
      const label = String(q.group || '').normalize('NFKC')
      const number = label.match(/(?:問題|问题|問|问)\s*(\d+)/)?.[1]
        || label.match(/\d+/)?.[0] || groups.length + 1
      group = { id: q.group_id, title: '問題' + number, items: [] }
      groups.push(group)
    }
    const listening = q.skill === 'listening'
    const raw = String(q.item_no || q.position).trim()
    // 共用一段录音的多个设问沿用 3-1、3-2 等原卷编号。
    const sub = listening && raw.normalize('NFKC').match(/^(\d+)[-−](\d+)$/)
    const number = listening ? (sub ? sub[1] + '-' + sub[2] : String(group.items.length + 1))
      : String(q.section_no ?? q.position)
    const text = sub ? sub[1] + ' 番　質問' + sub[2] : listening ? number + ' 番' : number
    byId.set(q.id, { listening, number, text, title: group.title, label: group.title + ' · ' + text })
    group.items.push(q)
  }
  return { groups, byId }
}

// 只过滤自动生成的编号标题，保留真正的文章标题、题干和说明。
export function isNumberTitle(value) {
  return /^(?:聴解|听解|听力|読解|阅读|語彙|词汇|文字[・·]?語彙|文法|语法|問題|问题)\s*\d+\s*[-‐‑–—ー.・]\s*\d+\s*(?:番|题|題)?$/u
    .test(String(value || '').normalize('NFKC').trim())
}

export function paperMaterial(material, hideAudio = true) {
  if (!material) return null
  const title = isNumberTitle(material.title) || /^(?:問題\s*\d+|読解|情報検索)\s+\d+(?:[～〜-]\d+)?$/.test(material.title || '') ? '' : material.title
  const media = (material.media || []).filter(m => !hideAudio || m.role !== 'audio')
  if (!title && !media.length && !material.content?.length) return null
  return { ...material, title, media }
}

// 只对相应题型解释导入标记，题干仍由 Vue 以纯文本渲染。
export function promptParts(item, standalone = false) {
  const text = item.prompt || ''
  if (isNumberTitle(text) || (!standalone && item.type_code === 'grammar_text' &&
      /^【\d+】に入る最もよいものはどれか。$/.test(text)) ||
      (!standalone && item.skill === 'listening' && /^\d+-\d+$/.test(item.item_no) &&
       text === '質問' + item.item_no.split('-')[1])) return []
  if (!text) return []
  if (/^vocab_(reading|spelling|paraphrase)$/.test(item.type_code))
    return text.split(/【([^【】]+)】/).map((value,i) => ({value, underline:i%2===1}))
  return [{value:text}]
}

export function optionLayout(options) {
  const longest = Math.max(0,...options.map(o => Array.from(o.content || '').length))
  if (longest <= 8) return options.length === 3 ? 'three' : 'four'
  return longest <= 19 ? 'two' : 'one'
}
