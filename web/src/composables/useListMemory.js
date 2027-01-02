import { week } from '../utils/storage.js'
import { inject, provide, nextTick, onBeforeUnmount } from 'vue'
import { useRoute, onBeforeRouteLeave } from 'vue-router'
import { auth } from '../stores/auth.js'

const saved = new Map()
const registry = Symbol('list anchors')

export function registerList(skill, list) {
  const lists = inject(registry, null)
  lists?.set(skill, list)
  onBeforeUnmount(() => lists?.delete(skill))
}

export function useListMemory(fields, destinations = ['learning-item']) {
  const route = useRoute()
  const identity = () => [auth.state.user?.id || 'guest',auth.level,route.fullPath].join(':')
  const key = identity(), lists = new Map()
  provide(registry, lists)
  let state = saved.get(key), disposed = false
  saved.delete(key)
  if (state?.expires<=Date.now()) state=null
  if (state) for (const [name,field] of Object.entries(fields)) field.value = state.values[name]
  onBeforeUnmount(() => { disposed = true })
  onBeforeRouteLeave(to => {
    if (!destinations.includes(to.name) || identity() !== key) return
    const values = Object.fromEntries(Object.entries(fields).map(([name,field])=>[name,field.value]))
    const id = Number(to.params.id), skill = to.params.skill
    const entry = document.getElementById('entry-'+skill+'-'+id)
    const anchor = entry || [...document.querySelectorAll('[data-list-anchor]')].find(el=>el.getBoundingClientRect().bottom>80)
    saved.set(key,{expires:Date.now()+week,values,y:scrollY,id,skill,anchor:anchor?.dataset.listAnchor,top:anchor?.getBoundingClientRect().top})
    if (saved.size>12) saved.delete(saved.keys().next().value)
  })
  return async function restore() {
    if (!state) return
    const snapshot = state
    state = null
    await nextTick()
    requestAnimationFrame(async () => {
      if (disposed || identity() !== key) return
      const {skill,id,y,anchor,top} = snapshot
      const list = lists.get(skill)?.value
      if (top == null || !list || !await list.reveal(id,top)) window.scrollTo(0,y)
      if (disposed || identity() !== key) return
      const el = anchor ? [...document.querySelectorAll('[data-list-anchor]')].find(node=>node.dataset.listAnchor===anchor)
        : document.getElementById('entry-'+skill+'-'+id)
      if (!el) return
      if (top != null) window.scrollBy(0,el.getBoundingClientRect().top-top)
      const rect=el.getBoundingClientRect()
      if (!anchor && (rect.top < (document.querySelector('.exam-bar')?.offsetHeight||0) || rect.bottom > innerHeight))
        el.scrollIntoView({block:'center'})
      el.classList.add('returned')
    })
  }
}
