import { createSessionLifecycle } from './sessionLifecycle.js'
import { lifecycle } from './pageLifecycle.js'
import { createSessionMonitor } from './sessionMonitor.js'
import { local,tab,maintainStorage } from '../utils/storage.js'
import { bootstrap, resetBootstrap } from './bootstrap.js'
import { reactive } from 'vue'
import { levels } from '../utils/domain.js'
import { api, configureAuth, markInteraction, lastSessionActivity } from '../api/client.js'
const sessionEvent = 'sakura.session.' + import.meta.env.BASE_URL
// Share only a change signal. The server owns the HttpOnly credential.
window.addEventListener('storage', e => { if (e.key === sessionEvent) { session.replace(null, false, false); location.reload() } })
function notifyTabs() { try { localStorage.setItem(sessionEvent, String(Date.now())) } catch {} }
const LEVEL_KEY = 'sakura.guestLevel'
const storedLevel = local.raw(LEVEL_KEY)
const state = reactive({ user: null, ended:false, ready: false, error: '', guestLevel: levels.includes(storedLevel) ? storedLevel : 'N3' })
let invalidated = () => {}
const session = createSessionLifecycle(state, resetBootstrap, notifyTabs)
configureAuth(session.version, error => {
  if (!session.invalidate(error)) return
  invalidated()
  void auth.init()
}, session.scope, session.signal)

for (const event of ['pointerdown','keydown','wheel','touchstart'])
  window.addEventListener(event,markInteraction,{capture:true,passive:true})
export const monitor=createSessionMonitor({
  events:lifecycle(), enabled:()=>!!state.user, lastActivity:lastSessionActivity, verify:api.session
})
function restoreStorage() {
  if (!document.hidden) { local.recover(); tab.recover() }
}
lifecycle().subscribe({priority:1,resume:restoreStorage})
function sweep() {
  if (state.ready && !state.error) maintainStorage(state.user?.session_scope)
}
setInterval(sweep,86400000)
async function authenticate(task) {
  return session.current(task, result => {
    if (result.challenge) return result.challenge
    session.replace(result.user)
  })
}

export const auth = {
  state,
  get level() { return state.user?.target_level || state.guestLevel },
  onInvalidated(fn) { invalidated = fn },
  get restoring() { return !state.ready },
  async init(retry = false) {
    if (retry && state.error) state.ready = false
    if (state.ready) return
    await bootstrap(state)
    if (window.requestIdleCallback) window.requestIdleCallback(sweep,{timeout:2000})
    else setTimeout(sweep,0)
  },
  login(body) { return authenticate(() => api.login(body)) },
  complete(challenge, code) { return authenticate(() => api.completeAdmin(challenge, code)) },
  register(body) { return authenticate(() => api.register(body)) },
  async logout() {
    await session.current(api.logout, () => session.replace(null))
  },
  async changeLevel(level) {
    if (!levels.includes(level)) throw new Error('无效等级')
    if (state.user) await session.current(() => api.setLevel(level), user => { state.user = user })
    else { state.guestLevel = level; local.write(LEVEL_KEY,level) }
  },
}
