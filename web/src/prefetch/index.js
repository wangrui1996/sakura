import { onBeforeUnmount, watch, ref } from 'vue'
import { useRouter } from 'vue-router'
import { createScheduler, allowed } from './scheduler.js'

let queue
const revision=ref(0)
export function installPrefetch(router) {
  queue = createScheduler(window)
  router.afterEach((to, from, failure) => {
    if (!failure) queue.navigate(to)
    else revision.value++
  })
  function replan() {
    if (allowed(window)) revision.value++
  }
  window.addEventListener('online',replan)
  document.addEventListener('visibilitychange', queue.resume)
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
