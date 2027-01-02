import { predictUnit } from '../utils/unitCatalog.js'
import { onBeforeUnmount } from 'vue'
import { onBeforeRouteLeave, useRouter } from 'vue-router'
import { useNextLayer } from './index.js'
import { learning } from '../composables/useLearningSession.js'

export function useUnitPrediction(rows, recent) {
  const router = useRouter()
  let queue, timer, target, departing
  function select(id) {
    if (departing || !queue || !id || id === target) return
    queue.remove('unit')
    target = id
    queue.add('unit', signal => learning.prepare(id, signal),
      to => to.name === 'learning-unit' && Number(to.params.id) === id, 2)
  }
  useNextLayer(() => rows.value.length > 0, (scheduler, page) => {
    departing = false
    target = undefined
    queue = scheduler
    page('learning-unit')
    select(predictUnit(rows.value, recent.value)?.id)
  })
  function leave() { clearTimeout(timer) }
  function hover(id) {
    leave()
    timer = setTimeout(() => select(id), 150)
  }
  // Navigation, unlike hover, does not wait for a timer or an idle slot.
  // A matching prediction keeps its original controller and promise.
  onBeforeRouteLeave(to => {
    leave()
    departing = true
    if (to.name !== 'learning-unit') return
    const id = Number(to.params.id)
    if (!Number.isSafeInteger(id) || id <= 0) return
    target = id
    void learning.prepare(id).catch(() => {})
  })
  onBeforeUnmount(() => {
    leave()
    const to = router.currentRoute.value
    if (to.name !== 'learning-unit') learning.dropPrepared()
  })
  return { hover, leave }
}
