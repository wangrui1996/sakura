import { watch } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { toast } from '../stores/feedback.js'
import { createLearningSession } from '../stores/learningSession.js'

export const learning = createLearningSession(api)
const destinations = new Set(['learning-unit', 'learning-item', 'learning-collection'])
watch([() => auth.state.user?.id, () => auth.level], learning.clear, { flush: 'sync' })

export function useLearningSession() {
  onBeforeRouteLeave(to => {
    if (!destinations.has(to.name)) learning.clear()
  })
  return learning
}

// Give the list its first paint before downloading additional data and code.
export function warmUnit(session) {
  requestAnimationFrame(() => requestAnimationFrame(() => {
    learning.prefetch(session)
    if (!session.controller.signal.aborted) import('../views/LearningItemView.vue').catch(() => {})
  }))
}

// Serialize location writes and collapse intermediate flips while a save is pending.
export async function rememberPosition(session, id) {
  session.last = id
  if (!auth.state.user) return
  session.queued = id
  if (session.saving) return
  session.saving = true
  const user = auth.state.user
  try {
    while (session.queued && user === auth.state.user) {
      const next = session.queued
      session.queued = null
      try { await api.remember(session.skill, next) }
      catch { if (!session.queued && user === auth.state.user) toast('浏览位置同步失败') }
    }
  } finally {
    session.saving = false
  }
}
