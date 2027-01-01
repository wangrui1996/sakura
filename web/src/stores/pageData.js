import { createPositionQueue } from './positionQueue.js'
import { toast } from './feedback.js'
import { connectChanges, flushChanges, publishChange, observeChanges } from './mutations.js'
import { refreshAccess } from './access.js'
import { resetPrefetch } from '../prefetch/index.js'
import { clearEntryData, updatePaperCount } from './entryData.js'
import { watch } from 'vue'
import { api, onWrite } from '../api/client.js'
import { auth } from './auth.js'
import { access } from './access.js'
import { invalidateDashboard, resetDashboard } from './dashboard.js'
import { invalidatePractice, resetCatalogs } from './learningCatalog.js'

export const positions=createPositionQueue({
  storage:()=>localStorage, online:()=>navigator.onLine!==false, save:api.remember,
  warn:()=>toast('浏览位置暂未同步，将自动重试')
})

// Installed once by the app. No private data survives a session or level change.
export function installPageData() {
  watch(()=>auth.state.user?.session_scope,positions.connect,{immediate:true,flush:'sync'})
  window.addEventListener('online',positions.flushAll)
  window.addEventListener('pagehide',positions.flushAll)
  document.addEventListener('visibilitychange',()=>{ if(document.hidden) positions.flushAll() })
  watch(()=>auth.state.user?.id,connectChanges,{immediate:true,flush:'sync'})
  document.addEventListener('visibilitychange',flushChanges)
  observeChanges(event=>{
    if (!event.remote && !event.detached) return
    if (event.kind==='membership') void refreshAccess()
    if (event.kind==='mistake') invalidateDashboard(['mistakes'])
    if (['grammar','vocabulary'].includes(event.kind)) {
      invalidatePractice(event.level,event.kind)
      if (event.field==='is_learned' && event.level===auth.level) invalidateDashboard(['learning'])
    }
  })
  watch([() => auth.state.user?.id, () => auth.level], () => {
    resetPrefetch()
    clearEntryData()
    resetDashboard()
    resetCatalogs()
  }, { flush: 'sync' })
  watch([() => access.audio, () => access.statistics, () => access.history_days], () => {
    clearEntryData('papers:')
    invalidateDashboard(['abilities', 'history'])
  })
  onWrite((path,result,body) => {
    if (path === '/me/redeem') publishChange({kind:'membership'})
    if (path.startsWith('/me/mistakes/') || (path.endsWith('/answer') && result?.result) || (path.endsWith('/submit') && result?.status==='submitted'))
      publishChange({kind:'mistake'})
    if (path === '/me/practice') clearEntryData('preferences:')
    if (path.startsWith('/me/mistakes/')) invalidateDashboard(['mistakes'])
    if (path==='/me/practice' || path==='/attempts') {
      invalidateDashboard(['history'])
      if (result?.exam_session) clearEntryData('papers:'+auth.level+':'+(body.mode==='past_exam'?'past':'mock'))
      if (body?.mode==='unit_practice') invalidatePractice()
      return
    }
    if (!path.startsWith('/attempts/') || path.endsWith('/session')) return
    if (path.endsWith('/answer')) {
      if (result?.result) invalidateDashboard(['history','mistakes','summary','abilities'])
      else {
        updatePaperCount(Number(path.split('/')[2]),result?.answered_delta)
        invalidateDashboard(['history'])
      }
      return
    }
    if (result?.status==='active') {
      invalidateDashboard(['history'])
      return
    }
    if (path.endsWith('/submit') || path.endsWith('/end')) {
      invalidateDashboard(['summary','mistakes','history','abilities'])
      if (result?.mode==='unit_practice') invalidatePractice(result.level,result.unit_skill)
      if (result?.mode==='past_exam' || result?.mode==='mock_exam')
        clearEntryData('papers:'+result.level+':'+(result.mode==='past_exam'?'past':'mock'))
    }
  })
}
