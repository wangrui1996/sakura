import { onBeforeUnmount, watch } from 'vue'
import { useRouter } from 'vue-router'
import { createScheduler } from './scheduler.js'

let queue
export function installPrefetch(router) {
  queue = createScheduler(window)
  router.afterEach((to, from, failure) => {
    if (!failure) queue.navigate(to)
  })
  document.addEventListener('visibilitychange', queue.resume)
  navigator.connection?.addEventListener?.('change', queue.resume)
}
export function resetPrefetch() { queue?.navigate() }

// Scheduling is a view lifecycle action. Fetching data cannot schedule children.
export function useNextLayer(ready, plan) {
  const router = useRouter()
  let frame
  watch(ready, value => {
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
