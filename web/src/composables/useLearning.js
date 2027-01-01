import { previewChange, finishChange } from '../stores/mutations.js'
import { applyProgress } from '../stores/learningCatalog.js'
import { learning } from './useLearningSession.js'
import { toast } from '../stores/feedback.js'
import { ref, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { createFlagQueue } from './optimisticFlag.js'
import { api, currentSession } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { guest } from '../utils/guestAttempt.js'
import { practiceInput } from '../utils/learning.js'

import { useRequestScope } from './useRequestScope.js'
export function myItems(skill, filters, signal) { return api.myLearningItems(skill, filters, signal) }
export function patchItem(skill, id, body) { return (skill === 'grammar' ? api.patchGrammar : api.patchVocabulary)(id, body) }
// 路由或登录状态变化时旧组件会卸载；避免旧异步请求触发跳转或改写页面。
export function useLearningPractice() {
  const reads = useRequestScope()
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
        const page = kind === 'unit' ? await api.unitQuestions(id,undefined,reads.signal) : null
        const rows = page ? page.item_index.map((q,i)=>page.items[i] || q) : await api.itemQuestions(kind, id,reads.signal)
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

const toggleProgress = createFlagQueue()

export function useItemProgress() {
  const error = ref('')
  let disposed = false
  onBeforeUnmount(() => { disposed = true })
  async function update(skill, row, field) {
    if (!auth.state.user) return
    const session = currentSession()
    error.value = ''
    const event={kind:skill,id:row.id,level:row.level,field}
    const result = await toggleProgress([session,skill,row.id,field].join(':'), row[field], {
      valid: () => session === currentSession(),
      save: value => patchItem(skill, row.id, { [field]:value }),
      async verify(value) {
        const latest = await api.itemDetail(skill,row.id)
        if (latest[field] === value) return latest
      },
      apply(value, saved) {
        // The other flag may still have a newer local write in progress.
        event.value=value
        previewChange(event,row)
        const patch = { [field]:value }
        const timestamp = field === 'is_learned' ? 'learned_at' : 'favorite_at'
        if (saved) patch[timestamp] = saved[timestamp]
        if (!!row[field] !== value) applyProgress(skill, row, { ...row, ...patch }, auth.level)
        learning.progressTarget(skill, row.id)(patch)
        Object.assign(row, patch)
      }
    })
    if (!result || session!==currentSession()) return
    finishChange(event,!!result.error,disposed)
    if (result.error) {
      const message = '保存失败，已恢复原状态。' + result.error.message
      if (disposed) toast(message)
      else error.value = message
      return
    }
    return { [field]:result.value }
  }
  return { error, update }
}
