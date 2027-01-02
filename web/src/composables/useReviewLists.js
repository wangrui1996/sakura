import { computed, ref, onMounted, onBeforeUnmount, watch } from 'vue'
import { useChanges, overlayFavorites } from '../stores/mutations.js'
import { useListMemory } from './useListMemory.js'
import { useCursorList } from './useCursorList.js'
import { learningSkills } from '../utils/learning.js'
import { api } from '../api/client.js'

export function useReviewLists(mistakes, level) {
  const selected = ref('all')
  const search=ref(''),min=ref(0),days=ref(0),order=ref('recent')
  const loading=ref(true),error=ref('')
  const filters=computed(()=>({
    level,skill:selected.value,order:order.value,
    ...(mistakes?{min_wrong:min.value,days:days.value}:{q:search.value.trim()})
  }))
  function section(name){
    return useCursorList((cursor,signal)=>mistakes
      ?api.mistakes({...filters.value,cursor},signal)
      :api.favorites({...filters.value,section:name,cursor},signal),
      name==='questions'?'question_id':'id',
      mistakes ? undefined : (rows,state) => overlayFavorites(rows,state,name,level,selected.value,search.value))
  }
  const questions=section('questions')
  const entries = mistakes ? {} : Object.fromEntries(learningSkills.map(skill => [skill, section(skill)]))
  const lists={questions,...entries}
  let depths={}
  const pages=computed({
    get:()=>Object.fromEntries(Object.entries(lists).map(([key,list])=>[key,list.pages])),
    set:value=>{depths=value}
  })
  const restore=useListMemory({selected,search,min,days,order,pages},['learning-item','personal-training'])
  function count(skill){
    const n=skill==='all'?Object.values(questions.counts).reduce((a,b)=>a+b,0):questions.counts[skill]||0
    return n+(skill==='all'?Object.values(entries).reduce((a,b)=>a+b.total,0):entries[skill]?.total||0)
  }
  const incomplete=computed(()=>Object.values(lists).some(list=>!list.pages))
  let controller,timer
  function invalidate(){
    clearTimeout(refreshTimer)
    changed.clear()
    clearTimeout(timer)
    controller?.abort()
    for(const list of Object.values(lists))list.reset()
    loading.value=true
    error.value=''
  }
  async function load(saved={}){
    invalidate()
    const {signal}=controller=new AbortController()
    try{
      if(mistakes)await questions.next()
      else{
        const data=await api.favorites(filters.value,signal)
        if(signal.aborted)return
        for(const [name,list] of Object.entries(lists)){
          if(data[name]) list.accept(data[name])
          else list.error='该分类暂时加载失败'
        }
      }
      if(signal.aborted)return
      await Promise.all(Object.entries(lists).map(([name,list])=>list.fill(saved[name]||1)))
    }catch(e){if(!signal.aborted)error.value=e.message}
    finally{if(!signal.aborted)loading.value=false}
  }
  const changed=new Set()
  let refreshTimer
  useChanges(event=>{
    if ((!event.remote && !event.detached) || mistakes!==(event.kind==='mistake')) return
    if (event.level && event.level!==level) return
    const list=mistakes || event.kind==='question' ? questions : entries[event.kind]
    if (!list) return
    changed.add(list)
    clearTimeout(refreshTimer)
    refreshTimer=setTimeout(()=>{
      if (loading.value) { void load(); changed.clear(); return }
      for (const section of changed) {
        const depth=Math.max(section.pages,1)
        section.reset()
        void section.fill(depth)
      }
      changed.clear()
    },100)
  })
  watch([selected,min,days,order],()=>load())
  watch(search,()=>{
    invalidate()
    timer=setTimeout(()=>load(),300)
  })
  onMounted(async()=>{await load(depths);restore()})
  onBeforeUnmount(invalidate)
  return { selected, search, min, days, order, loading, error, load, questions, entries, count, incomplete }
}
