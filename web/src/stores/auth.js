import { reactive } from 'vue'
import { levels } from '../utils/domain.js'
import { api, configureAuth } from '../api/client.js'
const KEY = 'sakura.token'
const LEVEL_KEY = 'sakura.guestLevel'
const storedLevel = localStorage.getItem(LEVEL_KEY)
const state = reactive({ token: sessionStorage.getItem(KEY) || '', user: null, ready: false, error: '', guestLevel: levels.includes(storedLevel) ? storedLevel : 'N3' })
let invalidated = () => {}
let initialization
function clear() { state.token = ''; state.user = null; sessionStorage.removeItem(KEY) }
configureAuth(() => state.token, () => { clear(); invalidated() })
function acceptSession(data) {
  state.token = data.token
  state.user = data.user
  state.error = ''
  sessionStorage.setItem(KEY, data.token)
}
export const auth = {
  state,
  get level() { return state.user?.target_level || state.guestLevel },
  onInvalidated(fn) { invalidated = fn },
  async init() {
    if (state.ready) return
    if (!initialization) initialization = (async () => {
      try { if (state.token) state.user = await api.me() }
      catch (e) { if (e.status === 401) clear(); else state.error = e.message }
      finally { state.ready = true; initialization = null }
    })()
    return initialization
  },
  async login(body) { acceptSession(await api.login(body)) },
  async register(body) { acceptSession(await api.register(body)) },
  async logout() { try { if (state.token) await api.logout() } finally { clear() } },
  async changeLevel(level) {
    if (!levels.includes(level)) throw new Error('无效等级')
    if (state.user) state.user = await api.setLevel(level)
    else { state.guestLevel = level; localStorage.setItem(LEVEL_KEY, level) }
  },
}
