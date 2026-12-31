import { resetPrefetch } from '../prefetch/index.js'
import { clearEntryData } from './entryData.js'
import { watch } from 'vue'
import { onWrite } from '../api/client.js'
import { auth } from './auth.js'
import { access } from './access.js'
import { invalidateDashboard, resetDashboard } from './dashboard.js'
import { invalidatePractice, resetCatalogs } from './learningCatalog.js'

// Installed once by the app. No private data survives a session or level change.
export function installPageData() {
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
  onWrite(path => {
    if (path === '/me/practice') clearEntryData('preferences:')
    if (path.startsWith('/attempts')) clearEntryData('papers:')
    if (path.startsWith('/me/mistakes/')) invalidateDashboard(['mistakes'])
    if (path === '/me/practice' || path === '/attempts' || path.startsWith('/attempts/')) {
      invalidateDashboard(['summary', 'mistakes', 'history', 'abilities'])
      if (path === '/attempts' || path.endsWith('/submit') || path.endsWith('/end')) {
        invalidatePractice()
      }
    }
  })
}
