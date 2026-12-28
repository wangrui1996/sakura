import { takeInitialNotice } from './bootstrap.js'
import { shallowRef, watch, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { request } from '../api/client.js'
import { auth } from './auth.js'

export const noticeKinds = Object.freeze({
  info: '普通通知',
  update: '功能更新',
  important: '重要提醒',
  maintenance: '系统维护',
})

// Route paths are relative to the app root, not the reverse proxy's BASE_PATH.
export function noticePath(value, router) {
  const path = value?.trim()
  if (!path || !/^\/(?!\/)/.test(path) || /[\\\s]/.test(path)) return ''
  try {
    const decoded = decodeURIComponent(path.split(/[?#]/)[0])
    if (
      /[\\%\x00-\x1f\x7f]/.test(decoded) ||
      decoded.includes('//') ||
      decoded.split('/').some((s) => s === '.' || s === '..')
    )
      return ''
    const target = router.resolve(path)
    if (!target.name || target.meta.admin) return ''
    return path
  } catch {
    return ''
  }
}

const guestKey = 'sakura.notice'
let guestRead = ''
try {
  guestRead = sessionStorage.getItem(guestKey) || ''
} catch {}
const pending = new Set()
export function useNotice() {
  const route = useRoute()
  const current = shallowRef(null),
    failure = shallowRef('')
  const viewer = () => auth.state.user?.id || 0
  let controller,
    disposed = false
  async function refresh(seed) {
    controller?.abort()
    const requestController = (controller = new AbortController())
    const owner = viewer()
    try {
      const item = seed === undefined ? await request('/notice', { signal: controller.signal }) : seed
      if (
        requestController.signal.aborted ||
        disposed ||
        controller !== requestController ||
        owner !== viewer()
      )
        return
      const hidden = !item || (!owner && guestRead === String(item.id)) || pending.has(owner + ':' + item.id)
      if (hidden || current.value?.id !== item.id) failure.value = ''
      current.value = hidden ? null : item
    } catch {
      /* A failed refresh must not interrupt learning. */
    }
  }
  async function dismiss() {
    const item = current.value,
      owner = viewer()
    if (!item) return
    controller?.abort()
    current.value = null
    failure.value = ''
    if (!owner) {
      guestRead = String(item.id)
      try {
        sessionStorage.setItem(guestKey, guestRead)
      } catch {}
      return
    }
    const key = owner + ':' + item.id
    pending.add(key)
    try {
      await request('/notice/' + item.id + '/read', { method: 'POST' })
    } catch {
      if (!disposed && owner === viewer() && !current.value) {
        current.value = item
        failure.value = '未能保存已读状态，请再试一次。'
      }
    } finally {
      pending.delete(key)
    }
  }
  watch(viewer, () => {
    current.value = null
    failure.value = ''
    refresh()
  })
  watch(
    () => route.fullPath,
    () => {
      if (route.meta.notice) refresh()
    },
  )
  const focus = () => refresh()
  onMounted(() => {
    refresh(takeInitialNotice())
    window.addEventListener('focus', focus)
  })
  onUnmounted(() => {
    disposed = true
    controller?.abort()
    window.removeEventListener('focus', focus)
  })
  return { current, failure, dismiss }
}
