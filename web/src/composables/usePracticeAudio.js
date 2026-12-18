import {ref,computed,provide,onBeforeUnmount,watch,nextTick} from 'vue'
import {api} from '../api/client.js'
import {createAudioCache} from '../utils/mediaCache.js'

export function usePracticeAudio(paper,round,more){
  const player=ref(null), dock=ref(null), dockHeight=ref(0), active=ref([]), follow=ref(true)
  const audioItems=computed(()=>paper.value.rows.filter(row=>row.audio_clips.length))
  const cache=createAudioCache(api.media)
  provide('attemptAudioCache',cache)
  provide('paperNumbers',computed(()=>paper.value.numbers))
  const observer=new ResizeObserver(entries=>{dockHeight.value=entries[0].target.offsetHeight})
  watch(dock,el=>{observer.disconnect();dockHeight.value=0;if(el)observer.observe(el)},{flush:'post'})
  watch(round,()=>{active.value=[];follow.value=true})
  function manual(){if(active.value.length)follow.value=false}
  function locate(id){
    follow.value=true
    document.getElementById('exercise-'+id)?.scrollIntoView({block:'start'})
  }
  async function position(ids){
    active.value=ids
    if(!ids.length)return
    if(ids.includes(audioItems.value.at(-1)?.id))more()
    await nextTick()
    if(!follow.value)return
    const el=document.getElementById('exercise-'+ids[0])
    if(!el)return
    const rect=el.getBoundingClientRect()
    if(rect.top<parseFloat(getComputedStyle(el).scrollMarginTop)-4 || rect.bottom>innerHeight)locate(ids[0])
  }
  for(const event of ['wheel','touchmove'])window.addEventListener(event,manual,{passive:true})
  onBeforeUnmount(()=>{
    for(const event of ['wheel','touchmove'])window.removeEventListener(event,manual)
    observer.disconnect()
    cache.dispose()
  })
  return {player,dock,dockHeight,active,follow,audioItems,position,locate,manual}
}
