// Register text leaves in display order. Inline tags may split a single sentence.
export function sentenceIndex() {
  const sentences = []
  let text = '', leaves = []
  function add(value) {
    const parts = []
    leaves.push({ start: text.length, value, parts })
    text += value
    return parts
  }
  function flush() {
    if (!text) return
    let cursor = 0
    for (const match of text.matchAll(/[^。！？!?\r\n]*[。！？!?]+[」』）】”’〉》]*|[^。！？!?\r\n]+|[\r\n]+/gu)) {
      const content = match[0].trim()
      const id = /[\p{L}\p{N}]/u.test(content) ? sentences.push(content) - 1 : -1
      const end = match.index + match[0].length
      while (cursor < leaves.length && leaves[cursor].start < end) {
        const { start, value, parts } = leaves[cursor]
        parts.push({ id, value: value.slice(Math.max(0,match.index-start), end-start) })
        if (start + value.length > end) break
        cursor++
      }
    }
    leaves = []
    text = ''
  }
  return { sentences, add, flush }
}
