<script setup>
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api } from '../api/client.js'
import { duration } from '../utils/domain.js'
import { buildTracks, timeline, locate } from '../utils/examAudio.js'

const props = defineProps({ items:Array, following:Boolean, practice:Boolean })
const emit = defineEmits(['position','locate','running'])
const numbers = inject('paperNumbers')
const cache = inject('attemptAudioCache', null)
// 作答记录的题序固定，轮询时不要重建播放器或重设 currentTime。
const fixedTracks = props.practice ? null : buildTracks(props.items)
const tracks = computed(()=>fixedTracks || buildTracks(props.items,true))
const ids = computed(()=>[...new Set(tracks.value.flatMap(t=>t.clips.flatMap(c=>c.ids)))])
const answered = computed(()=>props.items.filter(i=>i.selected_option_id!=null).length)
const audio = ref(null), lengths = ref({}), index = ref(0), time = ref(0)
const pending = ref(false)
const ready = ref(false), playing = ref(false), started = ref(false), finished = ref(false)
const skip = ref(false), error = ref(''), waiting = ref(false)
const canSkip = computed(()=>tracks.value.some(t=>t.clips.some(c=>c.end!=null)))
const plan = computed(()=>timeline(tracks.value,lengths.value,skip.value))
const part = computed(()=>finished.value ? null : locate(plan.value.parts,index.value,time.value))
const target = computed(()=>part.value?.ids.length ? part.value :
  plan.value.parts.find(p=>p.ids.length && p.offset >= (part.value?.offset ?? 0)))
const label = computed(()=>{
  if(finished.value)return '听解播放完毕'
  if(!part.value?.ids.length)return target.value ? '说明 / 题间音频' : '结束提示'
  return part.value.ids.map(id=>numbers.value.byId.get(id).label).join('、')
})
const elapsed = computed(()=>{
  const p=part.value
  if(!p)return plan.value.total || 0
  return p.offset+Math.max(0,Math.min(time.value,p.end)-p.start)
})
const percent = computed(()=>plan.value.total ? Math.min(100,100*elapsed.value/plan.value.total) : 0)
const status = computed(()=>finished.value?'已结束':error.value?'播放中断':!ready.value||waiting.value?'加载中…':
  playing.value?'正在播放':started.value?'已暂停':'准备播放')
const stamp = t=>Number.isFinite(t)?duration(Math.floor(t)*1000):'--:--'
let disposed=false, wanted=false, blobURL='', serial=0, timer, resumeAt=0, fallback=false
function clearBlob(){
  if(blobURL)URL.revokeObjectURL(blobURL)
  blobURL=''
}
function loadTrack(i, at=0){
  serial++
  pending.value=false
  playing.value=false
  clearBlob()
  ready.value=false
  fallback=false
  waiting.value=false
  error.value=''
  index.value=i
  time.value=resumeAt=at
  audio.value.src=api.mediaUrl(tracks.value[i].asset)
  audio.value.load()
}
function fail(msg){
  wanted=false
  playing.value=false
  waiting.value=false
  error.value=msg
  audio.value?.pause()
}
async function unavailable(){
  if(disposed)return
  if(!fallback && cache && api.hasToken()){
    const token=serial
    fallback=true
    ready.value=false
    resumeAt=time.value
    try{
      const blob=await cache.get(tracks.value[index.value].asset)
      if(disposed || token!==serial)return
      blobURL=URL.createObjectURL(blob)
      audio.value.src=blobURL
      audio.value.load()
      return
    }catch{if(disposed || token!==serial)return}
  }
  fail('音频加载失败，请检查网络后点击播放重试。')
}
function metadata(){
  const a=audio.value
  if(!a || !Number.isFinite(a.duration) || a.duration<=0)return
  const track=tracks.value[index.value]
  lengths.value[track.asset]=a.duration
  if(track.clips.some(c=>c.start>=a.duration)){
    fail('题目起点超出音频时长，请核对试卷时间段。')
    return
  }
  if(ready.value)return
  ready.value=true
  if(resumeAt>0)a.currentTime=resumeAt
  sync()
  if(wanted && ready.value)play()
}
async function play(){
  const token=serial
  pending.value=true
  try{await audio.value.play()}
  catch(e){
    if(!disposed && wanted && token===serial && !audio.value.error && e.name!=='AbortError')
      fail('播放未能启动，请再次点击播放。')
  }finally{ if(token===serial)pending.value=false }
}
function finish(){
  wanted=false
  finished.value=true
  playing.value=false
  waiting.value=false
  audio.value.pause()
}
function advance(){
  const i=index.value+1
  if(i<tracks.value.length)loadTrack(i)
  else finish()
}
function sync(){
  const a=audio.value
  if(!ready.value || disposed || finished.value || !a || a.seeking)return
  const t=a.currentTime
  const next=locate(plan.value.parts,index.value,t)
  if(!next || next.index!==index.value){
    if(wanted || (started.value && !next))advance()
    return
  }
  // 完整模式下同一 MP3 自然连续播放，仅在跳过非题目区间时 seek。
  if(t<next.start-0.002)a.currentTime=next.start
  time.value=Math.max(t,next.start)
}
function toggle(){
  if(wanted && !error.value){
    wanted=false
    playing.value=false
    waiting.value=false
    audio.value.pause()
    return
  }
  wanted=true
  started.value=true
  if(error.value){ loadTrack(index.value,time.value); return }
  if(finished.value){
    finished.value=false
    if(index.value!==0){loadTrack(0);return}
    time.value=0
    audio.value.currentTime=(skip.value || props.practice)?tracks.value[0].clips[0].start:0
  }
  if(ready.value){sync();if(ready.value && wanted)play()}
}
function onPause(){
  playing.value=false
  if(ready.value && !audio.value?.ended && !audio.value?.error)wanted=false
}
function setSkip(){
  if(finished.value || !ready.value)return
  if(!started.value){
    audio.value.currentTime=skip.value ? tracks.value[0].clips[0].start : 0
    time.value=audio.value.currentTime
    return
  }
  sync()
}
function onPlaying(){playing.value=true;waiting.value=false}
function locateNow(){emit('locate',target.value?.ids[0] ?? ids.value.at(-1))}
watch(playing, v=>emit('running',v))
watch(()=>started.value && !finished.value ? part.value?.ids.join(',') : '',()=>{
  emit('position',started.value && !finished.value ? part.value?.ids || [] : [])
})
onMounted(()=>{
  loadTrack(0)
  timer=setInterval(()=>{if(playing.value)sync()},50)
})
onBeforeUnmount(()=>{
  disposed=true
  serial++
  clearInterval(timer)
  audio.value.pause()
  audio.value.removeAttribute('src')
  audio.value.load()
  clearBlob()
})
// 专项可以定位到任意已加载片段。追加分页时保留原播放器和当前进度。
function selectItem(id){
  const i=tracks.value.findIndex(t=>t.clips.some(c=>c.ids.includes(id)))
  if(i<0 || !props.practice)return
  finished.value=false
  started.value=true
  wanted=true
  loadTrack(i,tracks.value[i].clips[0].start)
}
watch(ids,(now,old)=>{
  if(props.practice && finished.value && now.length>old.length){
    finished.value=false
    loadTrack(index.value+1)
  }
})
defineExpose({ selectItem,pause() { if (wanted && !error.value) toggle() } })
</script>

<template>
  <div class="panel listening">
    <audio ref="audio" preload="metadata" @loadedmetadata="metadata" @durationchange="metadata"
      @playing="onPlaying" @pause="onPause" @timeupdate="sync" @seeked="sync"
      @waiting="waiting=true" @canplay="waiting=false" @ended="ready && !finished && advance()" @error="unavailable"/>
    <div class="controls">
      <button class="primary round" :aria-label="(playing || pending)?'暂停':'播放'" :title="(playing || pending)?'暂停':'播放'"
        :disabled="!ready&&!error" @click="toggle">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path :d="(playing || pending)?'M5 4h5v16H5z M14 4h5v16h-5z':'M6 3L21 12 6 21Z'"/></svg>
      </button>
      <div class="title"><strong>{{label}}</strong><small>{{status}} · 已答 {{answered}} / {{ids.length}}</small></div>
      <small v-if="practice">按题序播放</small>
      <label v-else class="switch"><input v-model="skip" type="checkbox" :disabled="!canSkip" @change="setSkip">跳过说明和例题</label>
    </div>
    <div v-if="plan.total" class="segments" role="progressbar" aria-label="听解整体播放进度" :aria-valuenow="Math.floor(percent)">
      <div v-for="(p,k) of plan.parts" :key="k" :class="{gap:!p.ids.length}" :style="{flex:p.end-p.start}">
        <span :style="{width:Math.max(0,Math.min(100,100*(elapsed-p.offset)/(p.end-p.start)))+'%'}"></span>
      </div>
    </div>
    <div class="foot">
      <button v-if="started && !finished" class="text-button" @click="locateNow">{{following?'定位当前题':'回到当前题并跟随'}}</button>
      <small v-else>{{practice?(finished?'当前列表播放完毕':'已加载题目进度'):finished?'请检查答案，手动交卷':skip?'按题目时间段播放':'完整音频'}}</small>
      <b>{{stamp(elapsed)}} / {{stamp(plan.total)}} <template v-if="plan.total">· {{Math.floor(percent)}}%</template></b>
    </div>
    <small v-if="skip">按题目标记跳过片段外的前后内容和超过 3 秒的间隔。</small>
    <small v-if="!canSkip && !practice">未标注题目时间段，仅支持完整播放。</small>
    <small v-if="error" role="alert" class="error">{{error}}</small>
  </div>
</template>
<style scoped>
.listening{padding:14px 18px;display:grid;gap:9px;box-shadow:0 4px 14px #203e3110}
.controls,.foot,.switch{display:flex;align-items:center;gap:12px}
.round{flex-shrink:0;border-radius:50%;padding:0;width:46px;height:46px}
.title{display:grid;color:#4e52b4}
small{color:var(--muted)}
.switch{margin-left:auto;gap:6px;font-size:14px;cursor:pointer}
.switch input{appearance:none;margin:0;cursor:pointer;border:0;background:#c9d1ce;border-radius:20px;width:36px;height:21px;padding:3px}
.switch input:before{display:block;content:'';height:15px;width:15px;background:white;border-radius:50%}
.switch input:checked{background:var(--green)}
.switch input:checked:before{transform:translateX(15px)}
.switch input:disabled{cursor:default;opacity:.45}
.segments{display:flex;gap:2px;height:7px}
.segments div{background:#e1e2f7;border-radius:3px;overflow:hidden}
.segments span{display:block;height:100%;background:#5256be}
.segments .gap{background:#f5dfb9}
.gap span{background:#c08c38}
.foot{justify-content:space-between;font-size:13px;flex-wrap:wrap;gap:3px;font-variant-numeric:tabular-nums}
.foot button{padding:0}
@media(max-width:640px){.controls{gap:8px;flex-wrap:wrap}.switch{font-size:12px}.round{width:38px;height:38px}.listening{padding:10px}.title{font-size:14px}.foot{font-size:12px}}
</style>
