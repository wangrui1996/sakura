import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { practiceSettings } from '../utils/practice.js'
import { skills } from '../utils/domain.js'

export function usePractice(){
  const route=useRoute(), router=useRouter(), mode=route.params.mode
  const personal=!!auth.state.user, level=auth.level, specialized=mode==='specialized'
  const key='sakura.practice.'+level
  const filter=ref(practiceSettings(route.query,personal,mode))
  const types=ref([]), items=ref([]), loading=ref(false), ready=ref(false), done=ref(false), error=ref('')
  const summary=ref({correct:0,wrong:0}), saving=computed(()=>items.value.some(i=>i.busy))
  const answered=computed(()=>summary.value.correct+summary.value.wrong)
  const controller=new AbortController()
  let id=0, page=0, stored=[]
  onBeforeUnmount(()=>controller.abort())
  function saveLocal(){
    stored=[filter.value,...stored.filter(f=>f.skill!==filter.value.skill)]
    try{localStorage.setItem(key,JSON.stringify(stored))}catch{}
  }
  async function init(){
    loading.value=true
    error.value=''
    try{
      if(personal && route.query.round){
        if(route.query.level!==level)throw new Error('请先在顶栏切换至 '+route.query.level+'，再继续本轮练习。')
        id=Number(route.query.round)
      }
      if(specialized){
        if(personal) stored=(await api.preferences()).map(row=>row.settings)
        else {
          try{const data=JSON.parse(localStorage.getItem(key));if(Array.isArray(data))stored=data.filter(f=>f&&Object.hasOwn(skills,f.skill))}catch{}
        }
        if(controller.signal.aborted)return
        if(!Object.hasOwn(skills,route.query.skill)){
          await router.replace({path:route.path,query:{skill:stored[0]?.skill || 'vocabulary'}})
          return
        }
        const saved=stored.find(f=>f.skill===route.query.skill)
        filter.value=practiceSettings({...saved,...route.query},personal,mode)
      }
      const f=filter.value
      types.value=(await api.types(level)).filter(t=>!f.skill || t.skill===f.skill)
      if(!types.value.some(t=>t.code===f.type_code)) f.type_code=''
      ready.value=true
    }catch(e){error.value=e.message}
    finally{loading.value=false}
    if(ready.value)await more()
  }
  onMounted(init)
  async function more(restart=false){
    if(loading.value || done.value || controller.signal.aborted)return
    loading.value=true
    error.value=''
    try{
      const body={filter:filter.value,mode,id,page:page+1,restart}
      if(!personal)body.exclude=items.value.map(i=>i.question_id)
      const response=await api.batch(body,level,personal,controller.signal)
      if(controller.signal.aborted)return
      if(!personal && !page)saveLocal()
      const rows=personal?response.items:response.map(i=>({...i,question_id:i.id}))
      if(personal){
        id=response.id || 0
        if(response.summary) summary.value=response.summary
      }
      for(const row of rows)items.value.push({...row,draft:row.selected_option_id,first:row.result})
      page++
      done.value=!rows.length
    }catch(e){if(e.name!=='AbortError')error.value=e.message}
    finally{loading.value=false}
  }
  async function reset(defaults=false,restart=false){
    if(loading.value || saving.value)return
    if(defaults)filter.value=practiceSettings({skill:filter.value.skill},personal,mode)
    page=0
    if(!restart)id=0
    items.value=[]
    summary.value={correct:0,wrong:0}
    done.value=false
    window.scrollTo(0,0)
    // 切换筛选只重建目标条件下的题单，其他科目进度保留。
    await more(personal || restart)
    if(!error.value && route.query.scope && !controller.signal.aborted){
      await router.replace({path:route.path,query:specialized?{skill:filter.value.skill}:{...filter.value}})
    }
  }
  async function confirm(row){
    if(row.busy || row.result || !row.draft)return
    row.busy=true
    row.error=''
    try{
      if(!personal && !row.first)Object.assign(row,await api.questionAnswer(row.id))
      if(personal){
        if(row.first)await api.retry(id,row.id,row.draft)
        else Object.assign(row,await api.answer(id,row.id,row.draft))
      }
      row.selected_option_id=row.draft
      row.result=row.correct_option_id===row.draft?'correct':'wrong'
      if(!row.first){
        row.first=row.result
        summary.value[row.result]++
      }
    }catch(e){row.error=e.message}
    finally{row.busy=false}
  }
  async function favorite(row){
    if(row.favBusy)return
    row.favBusy=true
    row.error=''
    try{await api.favorite(row.question_id,!row.favorite);row.favorite=!row.favorite}
    catch(e){row.error=e.message}
    finally{row.favBusy=false}
  }
  async function end(){
    if(loading.value || saving.value)return
    loading.value=true
    try{
      if(personal && id)await api.endPractice(id)
      await router.push(personal && answered.value?'/attempts/'+id+'/result':'/')
    }catch(e){error.value=e.message}
    finally{loading.value=false}
  }
  return {personal,level,mode,specialized,types,filter,items,summary,answered,loading,saving,ready,done,error,
    init,more,reset,confirm,favorite,end}
}
