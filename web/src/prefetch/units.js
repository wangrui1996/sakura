import { predictUnit } from '../utils/unitCatalog.js'
import { onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { useNextLayer } from './index.js'
import { learning } from '../composables/useLearningSession.js'

export function useUnitPrediction(rows, recent) {
  const router = useRouter()
  let queue, timer, target
  function select(id) {
    if (!queue || !id || id === target) return
    queue.remove('unit')
    target = id
    queue.add('unit', signal => learning.prepare(id, signal),
      to => to.name === 'learning-unit' && Number(to.params.id) === id, 2)
  }
  useNextLayer(() => rows.value.length > 0, (scheduler, page) => {
    queue = scheduler
    page('learning-unit')
    select(predictUnit(rows.value, recent.value)?.id)
  })
  function leave() { clearTimeout(timer) }
  function hover(id) {
    leave()
    timer = setTimeout(() => select(id), 150)
  }
  onBeforeUnmount(() => {
    leave()
    const to = router.currentRoute.value
    if (to.name !== 'learning-unit' || Number(to.params.id) !== target) learning.dropPrepared()
  })
  return { hover, leave }
}
