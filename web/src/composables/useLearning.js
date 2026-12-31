import { applyProgress } from '../stores/learningCatalog.js'
import { learning } from './useLearningSession.js'
import { toast } from '../stores/feedback.js'
import { ref, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { guest } from '../utils/guestAttempt.js'
import { practiceInput } from '../utils/learning.js'

export function myItems(skill, filters) { return api.myLearningItems(skill, filters) }
export function patchItem(skill, id, body) { return (skill === 'grammar' ? api.patchGrammar : api.patchVocabulary)(id, body) }
// 路由或登录状态变化时旧组件会卸载；避免旧异步请求触发跳转或改写页面。
export function useLearningPractice() {
  const router = useRouter(), busy = ref(false), error = ref('')
  let disposed = false
  onBeforeUnmount(() => { disposed = true })
  async function start(kind, id, level) {
    if (busy.value) return
    busy.value = true; error.value = ''
    try {
      const body = practiceInput(kind, id)
      if (auth.state.user) {
        const { id: attemptId } = await api.start(body)
        if (!disposed) await router.push(`/attempts/${attemptId}`)
      } else {
        const page = kind === 'unit' ? await api.unitQuestions(id) : null
        const rows = page ? page.item_index.map((q,i)=>page.items[i] || q) : await api.itemQuestions(kind, id)
        if (disposed) return
        if (!rows.length) throw new Error('暂无可用练习题')
        guest.start({ level, mode: body.mode, questions: rows, source: body })
        if(page)Object.assign(guest.get(),{unit_title:page.unit_title,unit_skill:page.unit_skill,started_at:new Date().toISOString()})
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
      const user = auth.state.user
      const sync = learning.progressTarget(skill, row.id)
      const updated = await patchItem(skill, row.id, { [field]: !row[field] })
      if (user !== auth.state.user) return null
      applyProgress(skill, row, updated, auth.level)
      sync(updated)
      if (!disposed) {
        toast(field==='is_learned'?(updated.is_learned?'已标记学习':'已取消学习标记'):(updated.is_favorite?'已收藏':'已取消收藏'))
        return updated
      }
    } catch (e) { if (!disposed) error.value = e.message }
    finally { if (!disposed) busy.value = null }
    return null
  }
  return { busy, error, update }
}
