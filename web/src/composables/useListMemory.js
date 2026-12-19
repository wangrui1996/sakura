import { onMounted, nextTick } from 'vue'
import { useRoute,onBeforeRouteLeave } from 'vue-router'
import { auth } from '../stores/auth.js'

// 仅从知识点详情返回时恢复，不污染主动从导航进入的页面。
const saved=new Map()
export function useListMemory(fields){
  const route=useRoute()
  const key=[auth.state.user?.id||'guest',auth.level,route.fullPath].join(':')
  const state=saved.get(key)
  saved.delete(key)
  if(state)for(const [k,v] of Object.entries(fields))v.value=state.values[k]
  onBeforeRouteLeave(to=>{
    if(to.name!=='learning-item')return
    const values=Object.fromEntries(Object.entries(fields).map(([k,v])=>[k,v.value]))
    saved.set(key,{values,y:scrollY,id:Number(to.params.id),skill:to.params.skill})
    if(saved.size>12)saved.delete(saved.keys().next().value)
  })
  async function restore(){
    if(!state)return
    await nextTick()
    requestAnimationFrame(()=>{
      if([auth.state.user?.id||'guest',auth.level,route.fullPath].join(':')!==key)return
      window.scrollTo(0,state.y)
      const el=document.getElementById('entry-'+state.skill+'-'+state.id)
      if(!el)return
      const rect=el.getBoundingClientRect()
      if(rect.top<(document.querySelector('.exam-bar')?.offsetHeight||0)||rect.bottom>innerHeight)el.scrollIntoView({block:'center'})
      el.classList.add('returned')
    })
  }
  return restore
}
