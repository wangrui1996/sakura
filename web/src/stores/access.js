import { reactive } from 'vue'
import { request } from '../api/client.js'

const unavailable = () => ({
  membership: {},
  member: false,
  audio: false,
  analysis: false,
  statistics: false,
  history_days: 0,
  unavailable: true,
})
export const access = reactive(unavailable())
let revision = 0, freshUntil = 0, pending
const lifetime = 60000

export function setAccess(value) {
  revision++
  pending?.controller.abort()
  pending = undefined
  freshUntil = value ? Date.now() + lifetime : 0
  Object.assign(access, unavailable(), value || {}, { unavailable: !value })
}

// UI snapshot only. The API checks the caller on every protected operation.
export function refreshAccess(force = true) {
  if (!force && Date.now() < freshUntil) return Promise.resolve()
  if (!force && pending) return pending.promise
  pending?.controller.abort()
  const controller = new AbortController()
  const id = ++revision
  const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(10000)])
  const promise = request('/access', { signal })
    .then(data => { if (revision === id) setAccess(data) })
    .catch(() => {
      if (revision !== id) return
      setAccess(null)
      freshUntil = Date.now() + 5000
    })
  pending = { controller, promise }
  return promise
}
