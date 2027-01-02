import { createResource } from '../core/resource/resource.js'
import { api, request } from '../api/client.js'
import { setAccess } from './access.js'
import { setSite } from './site.js'

// Transfer the initial notice once. Later route/focus checks use the lightweight endpoint.
export const noticeResource=createResource(signal=>request('/notice',{signal}))
let initial
export function takeInitialNotice() {
  const notice = initial
  initial = undefined
  return notice
}

export function resetBootstrap() {
  pending = null
  noticeResource.clear()
  initial = undefined
  setAccess(null)
  setSite(null)
}

// Only concurrent callers for the same session share work. Completed results are not cached.
let pending
export function bootstrap(state) {
  if (pending) return pending.promise
  const run = {}
  pending = run
  state.error = ''
  run.promise = api.bootstrap()
    .then(data => {
      if (pending !== run) return
      state.user = data.user
      setAccess(data.access)
      setSite(data.site)
      initial = data.notice ?? null
      state.ready = true
    })
    .catch(error => {
      if (pending !== run) return
      state.error = error.message
      state.ready = true
    })
    .finally(() => { if (pending === run) pending = null })
  return run.promise
}
