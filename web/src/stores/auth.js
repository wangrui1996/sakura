import { bootstrap, resetBootstrap } from './bootstrap.js'
import { reactive } from 'vue'
import { levels } from '../utils/domain.js'
import { api, configureAuth, request } from '../api/client.js'
const sessionEvent = 'sakura.session.' + import.meta.env.BASE_URL
let revision = 0
// Share only a change signal. The server owns the HttpOnly credential.
window.addEventListener('storage', e => { if (e.key === sessionEvent) location.reload() })
function notifyTabs() { localStorage.setItem(sessionEvent, String(Date.now())) }
const LEVEL_KEY = 'sakura.guestLevel'
const storedLevel = localStorage.getItem(LEVEL_KEY)
const state = reactive({ user: null, ready: false, error: '', guestLevel: levels.includes(storedLevel) ? storedLevel : 'N3' })
let invalidated = () => {}
function clear() {
  resetBootstrap()
  state.ready = false
  revision++
  state.user = null
  state.error = ''
}
configureAuth(() => revision, () => {
  clear()
  invalidated()
  void auth.init()
})
function acceptSession(data) {
  resetBootstrap()
  state.ready = false
  revision++
  state.user = data.user
  state.error = ''
  notifyTabs()
}
export const auth = {
  state,
  get level() { return state.user?.target_level || state.guestLevel },
  onInvalidated(fn) { invalidated = fn },
  get restoring() { return !state.ready },
  async init(retry = false) {
    if (retry && state.error) state.ready = false
    if (state.ready) return
    return bootstrap(state)
  },
  async login(body) {
 const result=await api.login(body)
 if(result.challenge)return result.challenge
 acceptSession(result)
 },
 async complete(challenge,code){acceptSession(await request('/auth/admin-code',{method:'POST',handle401:false,body:{challenge,code}}))},
  async register(body) { acceptSession(await api.register(body)) },
  async logout() { await api.logout(); clear(); notifyTabs() },
  async changeLevel(level) {
    if (!levels.includes(level)) throw new Error('无效等级')
    if (state.user) state.user = await api.setLevel(level)
    else { state.guestLevel = level; localStorage.setItem(LEVEL_KEY, level) }
  },
}
