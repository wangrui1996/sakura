import { ref, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { guest } from '../utils/guestAttempt.js'
import { practiceInput } from '../utils/learning.js'

export function myItems(skill, filters) { return (skill === 'grammar' ? api.myGrammar : api.myVocabulary)(filters) }
export function patchItem(skill, id, body) { return (skill === 'grammar' ? api.patchGrammar : api.patchVocabulary)(id, body) }
export function getItem(skill, id) { return (skill === 'grammar' ? api.grammar : api.vocabulary)(id) }

// 路由或登录状态变化时旧组件会卸载；避免旧异步请求触发跳转或改写页面。
export function useLearningPractice() {
  const router = useRouter(), busy = ref(false), error = ref('')
  let disposed = false
  onBeforeUnmount(() => { disposed = true })
  async function start(kind, id, level, questions) {
    if (busy.value) return
    busy.value = true; error.value = ''
    try {
      const body = practiceInput(kind, id)
      if (auth.state.user) {
        const { id: attemptId } = await api.start(body)
        if (!disposed) await router.push(`/attempts/${attemptId}`)
      } else {
        const rows = kind === 'unit' ? await api.unitQuestions(id) : questions
        if (disposed) return
        guest.start({ level, mode: body.mode, questions: rows, source: body })
        await router.push('/guest/practice')
      }
    } catch (e) { if (!disposed) error.value = e.message }
    finally { if (!disposed) busy.value = false }
  }
  return { busy, error, start }
}

export function useItemProgress() {
  const busy = ref(null), error = ref('')
  let disposed = false
  onBeforeUnmount(() => { disposed = true })
  async function update(skill, row, field) {
    if (!auth.state.user || busy.value !== null) return null
    busy.value = row.id; error.value = ''
    try {
      const updated = await patchItem(skill, row.id, { [field]: !row[field] })
      if (!disposed) return updated
    } catch (e) { if (!disposed) error.value = e.message }
    finally { if (!disposed) busy.value = null }
    return null
  }
  return { busy, error, update }
}
