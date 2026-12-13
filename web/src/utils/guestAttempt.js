import { isExam, canAnswer, sectionState } from './domain.js'

// 游客作答只保存在当前页面所在的 JS 进程内，不使用数据库或持久化存储。
export function createGuestAttempt({ level, mode, questions, paper, filter, source: origin, now = Date.now() }) {
  const exam = isExam(mode)
  const source = exam ? paper?.items : questions
  if (!Array.isArray(source) || !source.length) throw new Error('没有符合条件的题目')
  let cursor = now
  const sections = exam ? (paper.sections || []).map(s => {
    const start = cursor
    cursor += s.duration_seconds * 1000
    return { ...s, paper_section_id: s.id, started_at: new Date(start).toISOString(), deadline_at: new Date(cursor).toISOString() }
  }) : []
  if (exam && (!sections.length || source.some(q => !sections.some(s => s.id === q.section_id)))) throw new Error('试卷分段数据不完整')
  return {
    level: exam ? paper.level : level, mode, ...(filter ? { practice_filter: filter } : {}), ...(mode === 'unit_practice' ? { unit_id: origin?.unit_id, paper_id: source[0].paper_id } : mode === 'example_practice' ? { vocabulary_id: origin?.vocabulary_id, grammar_id: origin?.grammar_id } : {}), status: 'active', sections,
    items: source.map((q, i) => ({
      ...q, id: exam ? q.paper_item_id : q.id, question_id: q.question_id ?? q.id,
      position: i + 1, selected_option_id: null, result: null,
    })),
  }
}

export function guestDetail(attempt, now = Date.now()) {
  const { items, sections, status, mode } = attempt
  return {
    ...attempt,
    items: items.filter(i => !isExam(mode) || status === 'submitted' || sections.some(s => s.id === i.section_id && sectionState(s, now) !== 'pending')),
    summary: { total: items.length, correct: items.filter(i => i.result === 'correct').length, wrong: items.filter(i => i.result === 'wrong').length, unanswered: items.filter(i => i.result === 'unanswered').length },
  }
}

function graded(item, review, selected = item.selected_option_id) {
  if (review.question_id !== item.question_id || !item.options.some(o => o.id === review.correct_option_id)) throw new Error('服务器返回的答案与题目不一致')
  return {
    ...item, selected_option_id: selected, correct_option_id: review.correct_option_id,
    result: selected == null ? 'unanswered' : selected === review.correct_option_id ? 'correct' : 'wrong',
  }
}

export async function answerGuest(attempt, itemID, optionID, getAnswer, now = Date.now()) {
  const index = attempt.items.findIndex(i => i.id === itemID), item = attempt.items[index]
  if (!canAnswer(attempt, item, now)) throw new Error('本题已锁定')
  if (!item.options.some(o => o.id === optionID)) throw new Error('选项不属于本题')
  attempt.items[index] = isExam(attempt.mode) ? { ...item, selected_option_id: optionID } : graded(item, await getAnswer(item.question_id), optionID)
}

export async function submitGuest(attempt, getAnswer) {
  if (attempt.status === 'submitted') return
  // 分批并发查询公开答案，失败时不提交部分结果，可以重试。
  const next = [], cache = new Map()
  function answer(id) {
    if (!cache.has(id)) cache.set(id, getAnswer(id))
    return cache.get(id)
  }
  for (let i = 0; i < attempt.items.length; i += 6) {
    next.push(...await Promise.all(attempt.items.slice(i, i + 6).map(async item => item.result != null ? item : graded(item, await answer(item.question_id)))))
  }
  attempt.items = next
  attempt.status = 'submitted'
}

let current = null
export const guest = {
  start(input) { current = createGuestAttempt(input) },
  get() { if (!current) throw new Error('游客练习已结束或页面已刷新，请重新开始训练。'); return current },
  clear() { current = null },
}
