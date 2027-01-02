import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, currentSession } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { guest } from '../features/attempt/services/guestAttempt.js'
import { practiceInput } from '../utils/learning.js'
import { useRequestScope } from './useRequestScope.js'

export function useLearningPractice() {
  const reads = useRequestScope()
  const router = useRouter(), busy = ref(false), error = ref('')
  async function start(kind, id, level) {
    if (busy.value || reads.signal.aborted) return
    const session = currentSession()
    const active = () => !reads.signal.aborted && currentSession() === session
    busy.value = true; error.value = ''
    try {
      const body = practiceInput(kind, id)
      if (auth.state.user) {
        const { id: attemptId } = await api.start(body)
        if (active()) await router.push(`/attempts/${attemptId}`)
      } else {
        const page = kind === 'unit' ? await api.unitQuestions(id,undefined,reads.signal) : null
        const rows = page ? page.item_index.map((q,i)=>page.items[i] || q) : await api.itemQuestions(kind, id,reads.signal)
        if (!active()) return
        if (!rows.length) throw new Error('暂无可用练习题')
        guest.start({ level, mode: body.mode, questions: rows, source: body })
        if(page)Object.assign(guest.get(),{unit_title:page.unit_title,unit_skill:page.unit_skill,started_at:new Date().toISOString()})
        await router.push('/guest/practice')
      }
    } catch (e) { if (active()) error.value = e.message }
    finally { if (active()) busy.value = false }
  }
  return { busy, error, start }
}
