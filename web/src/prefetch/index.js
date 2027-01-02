import { lifecycle } from '../stores/pageLifecycle.js'
import { onBeforeUnmount, watch, ref } from 'vue'
import { useRouter } from 'vue-router'
import { createScheduler, allowed } from './scheduler.js'

let queue
const revision=ref(0)
export function installPrefetch(router) {
  queue = createScheduler(window)
  let pending
  function finish(to, failed) {
    if (pending && pending !== to) return
    pending = undefined
    queue.navigate(failed ? router.currentRoute.value : to)
    if (failed) revision.value++
  }
  router.beforeEach(to => {
    pending = to
    queue.begin(to)
  })
  router.afterEach((to, from, failure) => finish(to, !!failure))
  router.onError((error, to) => finish(to, true))
  function replan() {
    if (allowed(window)) revision.value++
  }
  lifecycle().subscribe({priority:4,resume:({reason})=>{if(reason==='online') replan();queue.resume()}})
  navigator.connection?.addEventListener?.('change', replan)
}
export function resetPrefetch() { queue?.navigate() }

// Scheduling is a view lifecycle action. Fetching data cannot schedule children.
export function useNextLayer(ready, plan) {
  const router = useRouter()
  let frame
  watch([ready,revision], ([value]) => {
    cancelAnimationFrame(frame)
    if (!value) return
    frame = requestAnimationFrame(() => {
      frame = requestAnimationFrame(() => {
        const page = name => {
          const load = router.getRoutes().find(r => r.name === name)?.components?.default
          if (typeof load === 'function') queue.add('page:' + name, () => load())
        }
        plan(queue, page)
      })
    })
  }, { immediate:true, flush:'post' })
  onBeforeUnmount(() => cancelAnimationFrame(frame))
}
