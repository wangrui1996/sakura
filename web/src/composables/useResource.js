import { onBeforeUnmount, onMounted, shallowReactive } from 'vue'

// 一个区块一份状态。切换用户、等级或页面时终止旧请求。
export function useResource(load, initial, label) {
  let controller
  const state = shallowReactive({ data: initial, loading: true, error: '', label, retry })
  async function retry() {
    controller?.abort()
    const current = controller = new AbortController()
    const signal = AbortSignal.any([current.signal, AbortSignal.timeout(15000)])
    state.loading = true
    state.error = ''
    try {
      const data = await load(signal)
      if (!current.signal.aborted) state.data = data
    } catch (error) {
      if (!current.signal.aborted) {
        state.error = label + (signal.aborted ? '加载超时' : '加载失败') + '，请重试。'
      }
    } finally {
      if (!current.signal.aborted) state.loading = false
    }
  }
  onMounted(retry)
  onBeforeUnmount(() => controller?.abort())
  return state
}
