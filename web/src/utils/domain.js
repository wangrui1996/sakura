export const levels = ['N1', 'N2', 'N3', 'N4', 'N5']
export const skills = { vocabulary: '文字词汇', grammar: '语法', reading: '阅读', listening: '听力' }
export const modes = { specialized: '专项训练', mistakes: '错题训练', favorites: '收藏训练', mock_exam: '模拟考试', past_exam: '历年真题', unit_practice: '单元练习', example_practice: '知识点例题' }
export const results = { correct: '正确', wrong: '错误', unanswered: '未答' }
export const isExam = mode => ['mock_exam', 'past_exam'].includes(mode)
export const percent = (correct, total) => total ? (100 * correct / total).toFixed(1) + '%' : '—'
export function dateText(value) { return value ? new Date(value).toLocaleString('zh-CN', { hour12: false }) : '—' }
export function duration(ms) { const n = Math.max(0, Math.ceil(ms / 1000)); return `${Math.floor(n / 3600) ? String(Math.floor(n / 3600)).padStart(2,'0') + ':' : ''}${String(Math.floor(n / 60) % 60).padStart(2,'0')}:${String(n % 60).padStart(2,'0')}` }
export function sectionState(section, now = Date.now()) { if (now < Date.parse(section.started_at)) return 'pending'; if (now >= Date.parse(section.deadline_at)) return 'closed'; return 'open' }
export function canAnswer(attempt, item, now = Date.now()) { if (!attempt || !item || attempt.status !== 'active' || item.result != null) return false; if (!isExam(attempt.mode)) return true; const s = attempt.sections.find(s => s.paper_section_id === item.section_id); return !!s && sectionState(s, now) === 'open' }
export function sectionSignature(sections, now) { return sections.map(s => `${s.id}:${sectionState(s, now)}`).join('|') }
export function chooseNumber(item, option, index) { return option.source_no ?? index + 1 }
export function trainingInput(mode, skill, type, limit) { return { mode, skill, type_code: type, limit: Number(limit) } }
export function clipBounds(media, durationSeconds) { const start = (media.start_ms ?? 0) / 1000; const end = Math.min(media.end_ms == null ? Infinity : media.end_ms / 1000, Number.isFinite(durationSeconds) ? durationSeconds : Infinity); return { start, end } }
