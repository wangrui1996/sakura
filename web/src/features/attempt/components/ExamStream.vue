<script setup>
import { useVisibleItems } from '../../../composables/useVisibleItems.js'
import {access} from '../../../stores/access.js'

import { computed, inject, ref, nextTick, onMounted, onBeforeUnmount, watch } from 'vue'
import { canAnswer } from '../../../utils/domain.js'
import PaperHeading from '../../../components/PaperHeading.vue'
import QuestionItem from '../../../components/QuestionItem.vue'
import ExamAudio from './ExamAudio.vue'


const props = defineProps({
  attempt: Object, pageSize: Number, initialId: Number, fetchPage: Function,
  busy: Boolean, saving: Set, errors: Map, types: Object, guest: Boolean,
})
const emit = defineEmits(['answer', 'favorite', 'focusItem'])
const items = computed(() => props.attempt.items)
const first = ref(0), end = ref(0), active = ref(props.initialId)
const rows = computed(() => items.value.slice(first.value, end.value))
watch(active, id => emit('focusItem', id), { immediate:true })
const player = ref(null)
const list = ref(null), loading = ref(false), failure = ref('')
const requests = new Map()
let retry, generation = 0, frame, disposed = false
const size = props.pageSize
const audioItems = computed(()=>items.value.filter(i=>i.audio_clips?.length))
const currentAudio = ref([]), running = ref(false), follow = ref(true)
const dock = ref(null), dockHeight = ref(0)
// 首次进入听解才创建音频元素；翻页和手动回看时保持同一播放器。
const nearAudio = ref(false), entered = ref(false)
const showPlayer = computed(()=>running.value || currentAudio.value.length>0 || nearAudio.value ||
  audioItems.value.some(q=>q.id===active.value))
watch(showPlayer, value=>{ if(value)entered.value=true },{immediate:true})
const visibleItems = useVisibleItems(list,schedule)
const topMarker=ref(null), bottomMarker=ref(null)
let edgeObserver, barHeight=0
const topEdge = ()=>barHeight + dockHeight.value + 12
function manual(){ if(running.value || currentAudio.value.length)follow.value=false }
function manualKey(e){
  if(['PageDown','PageUp','Home','End','ArrowDown','ArrowUp'].includes(e.key))manual()
}
const numbers = inject('paperNumbers')
const numberOf = item => numbers.value.byId.get(item.id)
async function locateAudio(id){
  follow.value=true

  if(id)await openPage(items.value.findIndex(i=>i.id===id),0,true,true)
}
function onPosition(ids){
  currentAudio.value=ids
  if(!ids.length)return
  const index=items.value.findIndex(item=>item.id===ids[0])
  if(index<0)return
  const el=node(ids[0]), rect=el?.getBoundingClientRect()
  if(follow.value && (!rect || rect.top<topEdge()-5 || rect.bottom>innerHeight-12)){
    openPage(index,0,true,true)
  }
  // 当前页接近末尾时预取后一页。自动定位仍复用同一个请求，失败允许重试。
  const next=(Math.floor(index/size)+1)*size
  if(follow.value && next-index<=2 && next<items.value.length)ensure(next).catch(()=>{})
}
let observer

// 已加载题目缓存在作答对象中。只对缺失的详情发请求，去重并发跳转。
async function ensure(start) {
  if (!items.value.slice(start,start+size).some(i => !i.options)) return
  if (!requests.has(start)) requests.set(start,props.fetchPage(start).finally(() => requests.delete(start)))
  await requests.get(start)
}
function node(id) { return list.value?.querySelector('[data-item="'+id+'"]') }
async function openPage(index, direction = 0, scroll = true, automatic = false) {
  const item = items.value[index]
  if (!item) return
  const token = ++generation
  const start = Math.floor(index/size)*size
  loading.value = true
  failure.value = ''
  try {
    await ensure(start)
    if (disposed || token !== generation) return
    if(automatic && !follow.value)return
    const anchor = direction < 0 && node(rows.value[0]?.id)
    const top = anchor && anchor.getBoundingClientRect().top
    const stop = Math.min(start+size,items.value.length)
    // 跳过未加载的中间页时，从目标页向两个方向续载。
    if (start > end.value || stop < first.value || !end.value) {
      first.value = start
      end.value = stop
    } else {
      first.value = Math.min(first.value,start)
      end.value = Math.max(end.value,stop)
    }
    await nextTick()
    if (disposed || token !== generation) return
    if (anchor) window.scrollBy(0,anchor.getBoundingClientRect().top-top)
    if (!direction) {
      active.value = item.id
      if (scroll) {
        await nextTick()
        if(disposed || token!==generation || (automatic && !follow.value))return
        const el=node(item.id)
        if(el)window.scrollBy(0,el.getBoundingClientRect().top-topEdge())
      }
    }
    lastY = window.scrollY
    schedule()
  } catch (e) {
    if (token !== generation) return
    failure.value = e.message
    retry = () => openPage(index,direction,scroll)
  } finally {
    if (token === generation) loading.value = false
  }
}
function jump(id) {
  if(running.value || currentAudio.value.length) manual()
  return openPage(items.value.findIndex(i => i.id === id))
}
defineExpose({ jump, pause: () => player.value?.pause() })
let lastY = 0
function track() {
  const upward = window.scrollY < lastY
  lastY = window.scrollY
  frame = null
  if (!list.value || !rows.value.length) return
  const edge=topEdge()
  const visible=visibleItems(edge,innerHeight)
  const at=el=>rows.value[Number(el.dataset.index)]
  let current = rows.value[0]
  let audio=false
  for (const {el,rect} of visible) {
    const row=at(el)
    if (!row) continue
    if (rect.top<=edge+60 || el===visible[0].el) current=row
    if (row.audio_clips?.length) audio=true
  }
  if (window.scrollY > 0 && window.scrollY+innerHeight >= document.documentElement.scrollHeight-2)
    current = rows.value.at(-1)
  nearAudio.value = audio
  active.value = current.id
  if (failure.value || loading.value) return
  const rect = list.value.getBoundingClientRect()
  if (upward && first.value && rect.top > -240 && rect.top < innerHeight) openPage(first.value-1,-1)
  else if (end.value < items.value.length && rect.bottom < innerHeight+550) openPage(end.value,1)
}
function schedule() { if (!frame && !disposed) frame = requestAnimationFrame(track) }
watch(() => items.value.length, schedule)
onMounted(() => {
  const index = Math.max(0,items.value.findIndex(i => i.id === props.initialId))
  openPage(index,0,index>0)
  const bar=document.querySelector('.exam-bar')
  function measure() {
    dockHeight.value=dock.value?.offsetHeight || 0
    barHeight=bar?.offsetHeight || 0
    schedule()
  }
  measure()
  observer=new ResizeObserver(measure)
  if (bar) observer.observe(bar)
  if (window.IntersectionObserver) {
    edgeObserver=new IntersectionObserver(schedule,{rootMargin:'240px 0px 550px'})
    for (const el of [topMarker.value,bottomMarker.value]) if(el)edgeObserver.observe(el)
  }
  if(dock.value)observer.observe(dock.value)
  for(const event of ['wheel','touchmove'])window.addEventListener(event,manual,{passive:true})
  window.addEventListener('keydown',manualKey)
  window.addEventListener('scroll',schedule,{passive:true})
  window.addEventListener('resize',schedule)
})
onBeforeUnmount(() => {
  disposed = true
  observer?.disconnect()
  edgeObserver?.disconnect()
  for(const event of ['wheel','touchmove'])window.removeEventListener(event,manual)
  window.removeEventListener('keydown',manualKey)
  cancelAnimationFrame(frame)
  window.removeEventListener('scroll',schedule)
  window.removeEventListener('resize',schedule)
})
function sameGroup(a,b) {
  return b && a.section_id === b.section_id && (a.group_id ?? a.group) === (b.group_id ?? b.group)
}
function shared(a,b) {
  return a.material_id && a.material_id === b?.material_id && sameGroup(a,b)
    && !a.material?.media?.some(m => m.role === 'audio')
}
function readAgain(index) {
  manual()
  while (index>0 && shared(rows.value[index],rows.value[index-1])) index--
  node(rows.value[index].id)?.scrollIntoView({block:'start'})
}
</script>

<template>
  <div v-if="!items.length" class="panel state">暂无试题。</div>
  <div v-else class="attempt-grid">
    <div v-if="failure" role="alert" class="panel error load-error">{{failure}} <button @click="retry()">重试加载</button></div>
    <div class="stream" :style="{'--dock-height':dockHeight+'px'}">
      <div ref="dock" class="audio-dock" v-show="showPlayer">
        <ExamAudio ref="player" v-if="entered && audioItems.length && access.audio" :items="audioItems" :following="follow"
          @position="onPosition" @running="running=$event" @locate="locateAudio" />
      </div>
      <button v-if="first" class="secondary" :disabled="loading" @click="openPage(first-1,-1)">↑ 加载前面的题目</button>
      <div ref="topMarker" aria-hidden="true"></div>
      <div ref="list" class="exam-paper" lang="ja">
        <article v-for="(item,i) in rows" :key="item.id" class="question-panel" :data-item="item.id" :data-index="i" :class="{listening:currentAudio.includes(item.id)}">
          <PaperHeading v-if="!sameGroup(item,rows[i-1])" :title="numberOf(item).title" :instructions="item.instructions"/>
          <QuestionItem taking-exam :item="item" :number="numberOf(item)" :selected="item.selected_option_id"
            :material-visible="!shared(item,rows[i-1])" :disabled="busy || (guest && saving.has(item.id)) || !canAnswer(attempt,item)"
            :personal="!guest" :favorite="item.favorite" stream
            @choose="$emit('answer',item,$event)" @favorite="$emit('favorite',item)">
            <span v-if="currentAudio.includes(item.id)" class="signal" :class="{running}">
              <i></i><i></i><i></i>{{running?'正在播放':'已暂停'}}
            </span>
            <button v-if="shared(item,rows[i-1])" class="text-button" @click="readAgain(i)">↑ 回看材料</button>
            <span v-if="saving.has(item.id)" class="muted">保存中…</span>
          </QuestionItem>
          <p v-if="errors.has(item.id)" role="alert" class="error">{{errors.get(item.id).message}}</p>
          <small v-if="!canAnswer(attempt,item)" class="muted">本题已锁定，不能修改答案。</small>
        </article>
      </div>
      <div ref="bottomMarker" aria-hidden="true"></div>
      <p v-if="loading" role="status">正在加载题目…</p>
      <button v-else-if="!failure && end<items.length" class="secondary" @click="openPage(end,1)">继续加载 ↓</button>
      <p v-else-if="!failure" class="muted">已到本阶段末尾</p>
    </div>
  </div>
</template>

<style scoped>
.attempt-grid{display:block}
.signal{white-space:nowrap;font-size:13px;display:inline-flex;gap:3px;align-items:center;font-weight:600;color:#4e52bb}
.signal i{width:3px;height:7px;background:currentColor;border-radius:3px}
.signal.running i{animation:pulse .6s infinite alternate}
.signal i:nth-child(2){height:16px;animation-delay:-.4s}
.signal i:nth-child(3){height:11px;animation-delay:-.2s;margin-right:4px}
@keyframes pulse{to{transform:scaleY(.4)}}
@media(prefers-reduced-motion:reduce){.signal.running i{animation:none}}


.load-error{position:fixed;bottom:80px;left:50%;transform:translateX(-50%);z-index:14}
.stream{min-width:0;overflow-anchor:none}
</style>
