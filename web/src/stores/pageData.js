import { isLearningSkill } from '../utils/learning.js'
import { installOperationEffects } from './operationEffects.js'
import { lifecycle } from './pageLifecycle.js'
import { createPositionQueue } from './positionQueue.js'
import { toast } from './feedback.js'
import { connectChanges, flushChanges, observeChanges } from './mutations.js'
import { access, refreshAccess } from './access.js'
import { resetPrefetch } from '../prefetch/index.js'
import { clearEntryData } from './catalogEntries.js'
import { watch } from 'vue'
import { api } from '../api/client.js'
import { auth } from './auth.js'
import { invalidateDashboard, resetDashboard } from './dashboard.js'
import { invalidatePractice, resetCatalogs } from './learningCatalog.js'

export const positions=createPositionQueue({
  storage:()=>localStorage, online:()=>navigator.onLine!==false, save:api.remember,
  warn:message=>toast(message)
})

// Installed once by the app. No private data survives a session or level change.
export function installPageData() {
  watch(()=>auth.state.user?.session_scope,positions.connect,{immediate:true,flush:'sync'})
  lifecycle().subscribe({
    priority:1, resume:({reason})=>{flushChanges();if(reason==='online') return positions.reconnect();if(reason!=='focus') return positions.flushAll()},
    pause:event=>{if(event.type!=='offline') return positions.flushAll()}
  })
  lifecycle().subscribe({priority:3,resume:({elapsed,reason})=>{
    if(auth.state.ready && auth.state.user?.role!=='admin' && (elapsed>=60000 || reason==='online')) return refreshAccess(false)
  }})
  watch(()=>auth.state.user?.session_scope,()=>connectChanges(auth.state.user?.id),{immediate:true,flush:'sync'})
  observeChanges(event=>{
    if (!event.remote && !event.detached) return
    if (event.kind==='membership') void refreshAccess()
    if (event.kind==='mistake') invalidateDashboard(['mistakes'])
    if (isLearningSkill(event.kind)) {
      invalidatePractice(event.level,event.kind)
      if (event.level===auth.level) invalidateDashboard(['learning'])
    }
  })
  watch([() => auth.state.user?.session_scope, () => auth.level], () => {
    resetPrefetch()
    clearEntryData()
    resetDashboard()
    resetCatalogs()
  }, { flush: 'sync' })
  watch([() => access.audio, () => access.statistics, () => access.history_days], () => {
    clearEntryData('papers:')
    invalidateDashboard(['abilities', 'history'])
  })
  watch(() => access.status, status => {
    if (status === 'ready' && auth.state.user?.role === 'user') auth.state.user.is_member = access.member
  }, {flush:'sync'})
  installOperationEffects(()=>auth.level)
}
