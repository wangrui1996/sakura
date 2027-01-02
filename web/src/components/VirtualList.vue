<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { listBuffer, offsetsFor, rangeFor, rowAt } from '../utils/virtualRows.js'

const props = defineProps({ rows: { type:Array, required:true }, estimate: { type:Number, default:80 } })
const root = ref(null), heights = new Map()
const keys = computed(() => props.rows.map(row => row.id))
const range = shallowRef({ start:0, end:30, before:0, after:0 })
const visible = computed(() => props.rows.slice(range.value.start, range.value.end))
let offsets, frame, observer, width, measureFrame
const nodes = new Map()

function update() {
  frame = null
  const y = -(root.value?.getBoundingClientRect().top || 0)
  const next = rangeFor(offsets, y, innerHeight, listBuffer(innerWidth, innerHeight, props.estimate))
  if (Object.keys(next).some(k => next[k] !== range.value[k])) range.value = next
}
function schedule() {
  if (!frame) frame = requestAnimationFrame(update)
}
function rebuild() {
  offsets = offsetsFor(keys.value, heights, props.estimate)
  update()
}
watch(keys, rebuild, { immediate:true })
function observe(el, id) {
  const old = nodes.get(id)
  if (old === el) return
  if (old) observer?.unobserve(old)
  if (!el) { nodes.delete(id); return }
  el.rowKey = id
  nodes.set(id,el)
  observer?.observe(el)
}
function measure() {
  measureFrame = 0
  if (!root.value) return
  const y = -root.value.getBoundingClientRect().top
  const anchor = rowAt(offsets, y)
  const w = root.value.clientWidth
  let changed = false
  if (w !== width) {
    width = w
    heights.clear()
    changed = true
  }
  for (const [id, el] of nodes) {
    const height = el.getBoundingClientRect().height
    if (height && heights.get(id) !== height) {
      heights.set(id, height)
      changed = true
    }
  }
  if (changed) {
    const previous = offsets[anchor]
    offsets = offsetsFor(keys.value, heights, props.estimate)
    const delta = offsets[anchor] - previous
    if (delta && y > 0) nextTick(() => { if (root.value) { window.scrollBy(0,delta); update() } })
  }
  update()
}
async function reveal(id, top) {
  const index = keys.value.indexOf(id)
  if (index < 0 || !root.value) return false
  window.scrollBy(0, root.value.getBoundingClientRect().top + offsets[index] - top)
  update()
  await nextTick()
  await new Promise(requestAnimationFrame)
  await new Promise(requestAnimationFrame)
  return !!root.value
}
defineExpose({ reveal })
onMounted(() => {
  observer = new ResizeObserver(() => {
    if (!measureFrame) measureFrame = requestAnimationFrame(measure)
  })
  observer.observe(root.value)
  for (const el of nodes.values()) observer.observe(el)
  window.addEventListener('scroll',schedule,{passive:true})
  window.addEventListener('resize',schedule)
  update()
})
onBeforeUnmount(() => {
  observer?.disconnect()
  window.removeEventListener('scroll',schedule)
  window.removeEventListener('resize',schedule)
  cancelAnimationFrame(measureFrame)
  cancelAnimationFrame(frame)
})
</script>
<template>
  <div ref="root" class="viewport" :style="{paddingTop:range.before+'px', paddingBottom:range.after+'px'}">
    <div v-for="(row,i) in visible" :key="row.id" :ref="el=>observe(el,row.id)" class="measured">
      <slot :row="row" :index="range.start+i"/>
    </div>
  </div>
</template>
<style scoped>
.viewport{overflow-anchor:none}
.measured{display:flow-root}
</style>
