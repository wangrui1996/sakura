import { isLearningSkill } from '../utils/learning.js'
import { observeChanges } from '../stores/mutations.js'
import { applyPosition } from '../stores/learningCatalog.js'
import { watch } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { positions } from '../stores/pageData.js'
import { createLearningSession } from '../stores/learningSession.js'

export const learning = createLearningSession(api)
observeChanges(event=>{
  if ((event.remote || event.detached) && isLearningSkill(event.kind))
    learning.invalidateItem(event)
})
const destinations = new Set(['learning-unit', 'learning-item', 'learning-collection'])
watch([() => auth.state.user?.id, () => auth.state.user?.session_scope, () => auth.level], learning.clear, { flush: 'sync' })

export function useLearningSession() {
  onBeforeRouteLeave(to => {
    if (to.name !== 'learning-item') positions.flushAll()
    if (to.name === 'learning') learning.park()
    else if (!destinations.has(to.name)) learning.clear()
  })
  return learning
}

export function rememberPosition(session, id) {
  session.last = id
  const row=session.index.get(id)
  if (!auth.state.user || !row) return
  const seq=positions.enqueue(session.skill,row.unit_id,id)
  applyPosition(session.skill,row,auth.level,seq)
}
