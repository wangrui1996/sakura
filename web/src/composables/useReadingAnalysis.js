import { ref, shallowRef, watch } from 'vue'
import { api } from '../api/client.js'

// Owned by one mounted passage. Cache the filtered render model, never share
// protected content across sessions, and discard late responses after navigation.
export function useReadingAnalysis(id, allowed, parse) {
  const model = shallowRef(null)
  const open = ref(false)
  const busy = ref(false)
  const error = ref('')
  let pending

  watch([id, allowed], (_, previous, cleanup) => {
    model.value = null
    open.value = busy.value = false
    error.value = ''
    cleanup(() => {
      pending?.abort()
      pending = undefined
    })
  }, { immediate: true, flush: 'sync' })

  async function toggle() {
    if (!id.value || !allowed.value || busy.value) return
    if (model.value) {
      open.value = !open.value
      return
    }
    const controller = new AbortController()
    pending = controller
    busy.value = true
    error.value = ''
    const timer = setTimeout(() => controller.abort(), 10000)
    try {
      const data = await api.analysis(id.value, controller.signal)
      if (pending !== controller) return
      if (!data?.content?.trim()) throw new Error()
      model.value = parse(data.content)
      open.value = true
    } catch (e) {
      if (pending === controller) {
        error.value = e.status === 403 ? e.message : e.status === 404
          ? '精读暂不可用' : '精读加载失败，请重试'
      }
    } finally {
      clearTimeout(timer)
      if (pending === controller) {
        busy.value = false
        pending = undefined
      }
    }
  }
  return { model, open, busy, error, toggle }
}
