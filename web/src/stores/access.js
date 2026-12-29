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
let revision = 0

export function setAccess(value) {
  revision++
  Object.assign(access, unavailable(), value || {}, { unavailable: !value })
}

function readAccess(signal = AbortSignal.timeout(10000)) {
  return request('/access', { signal })
}

export async function refreshAccess() {
  const n = ++revision
  try {
    const result = await readAccess()
    if (n === revision) setAccess(result)
  } catch {
    if (n === revision) setAccess(null)
  }
}
