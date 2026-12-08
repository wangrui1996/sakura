<script setup>
import { ref, computed, onMounted, onBeforeUnmount, watch, inject } from 'vue'
import { api } from '../api/client.js'
import { clipBounds, duration } from '../utils/domain.js'
const props=defineProps({ media:{type:Object,required:true}, exam:Boolean, disabled:Boolean })
const audioCache=inject('attemptAudioCache',null)
const url=ref(''), text=ref(''), error=ref(''), loading=ref(false), audio=ref(null), playing=ref(false), current=ref(0), length=ref(0)
let controller, disposed=false
const bounds=computed(()=>clipBounds(props.media,length.value||Infinity))
const clipLength=computed(()=>Number.isFinite(bounds.value.end)?Math.max(0,bounds.value.end-bounds.value.start):0)
async function load(){ if(loading.value||disposed)return; error.value='';loading.value=true;controller=new AbortController();try{const blob=await (props.media.role==='audio'&&audioCache?audioCache.get(props.media.asset_id):api.media(props.media.asset_id,controller.signal));if(disposed)return;if(props.media.role==='subtitle'){const value=await blob.text();if(!disposed)text.value=value}else{if(url.value)URL.revokeObjectURL(url.value);url.value=URL.createObjectURL(blob)}}catch(e){if(!disposed&&e.name!=='AbortError')error.value=e.message}finally{if(!disposed)loading.value=false}}
function metadata(){if(!audio.value)return;length.value=audio.value.duration;audio.value.currentTime=bounds.value.start;current.value=0}
function update(){const a=audio.value;if(!a)return;const {start,end}=bounds.value;if(a.currentTime<start){a.currentTime=start}if(a.currentTime>=end){a.pause();if(Number.isFinite(end)&&Math.abs(a.currentTime-end)>0.05)a.currentTime=end}current.value=Math.max(0,Math.min(a.currentTime-start,clipLength.value||Infinity))}
async function toggle(){const a=audio.value;if(!a||props.disabled)return;if(!a.paused){a.pause();return}if(a.currentTime>=bounds.value.end-0.03||a.currentTime<bounds.value.start)a.currentTime=bounds.value.start;try{await a.play()}catch(e){error.value='播放失败：'+e.message}}
function seek(e){if(!audio.value||props.disabled)return;audio.value.currentTime=bounds.value.start+Number(e.target.value)}
function replay(){if(!audio.value||props.disabled)return;audio.value.currentTime=bounds.value.start;if(audio.value.paused)toggle()}
watch(()=>props.disabled, value=>{if(value)audio.value?.pause()})
onMounted(()=>{if(props.media.role==='image')load()})
onBeforeUnmount(()=>{disposed=true;controller?.abort();audio.value?.pause();if(url.value)URL.revokeObjectURL(url.value)})
</script>
<template><div class="media-block"><template v-if="media.role==='audio'"><div class="audio-head"><span class="tile-icon small">♫</span><div><strong>听力音频</strong><small v-if="media.start_ms!=null">原音频 {{duration(media.start_ms)}} – {{duration(media.end_ms)}}</small></div></div><button v-if="!url" class="secondary" :disabled="loading||disabled" @click="load">{{loading?'正在下载音频…':'加载音频'}}</button><template v-else><audio ref="audio" :src="url" preload="metadata" @loadedmetadata="metadata" @timeupdate="update" @seeking="update" @play="playing=true" @pause="playing=false" @ended="playing=false" @error="error='音频无法解码，请检查资源格式'" /><div class="audio-controls"><button class="primary" :disabled="disabled||!clipLength" @click="toggle">{{playing?'暂停':'播放'}}</button><button class="secondary" :disabled="disabled||!clipLength" @click="replay">重听</button><span class="mono">{{duration(current*1000)}} / {{duration(clipLength*1000)}}</span></div><input type="range" aria-label="音频进度" min="0" :max="clipLength" step="0.1" :value="current" :disabled="disabled||!clipLength" @input="seek"></template><small v-if="exam" class="muted">音频操作不暂停考试计时。</small></template><template v-else-if="media.role==='image'"><span v-if="loading" class="muted">加载图片…</span><img v-if="url" :src="url" alt="题目附图" class="question-image"><button v-if="error&&!loading" class="secondary" @click="load">重试图片</button></template><template v-else-if="media.role==='subtitle'"><button v-if="!text" class="secondary" :disabled="loading" @click="load">{{loading?'加载中…':'查看字幕文件'}}</button><pre v-else class="transcript" lang="ja">{{text}}</pre></template><p v-if="error" class="error" role="alert">{{error}}</p></div></template>
