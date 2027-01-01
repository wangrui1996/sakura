import { useRequestScope } from './useRequestScope.js'
import {computed,ref,onBeforeUnmount,onMounted,nextTick} from 'vue'
import {api} from '../api/client.js'
import {ask} from '../stores/feedback.js'
import {guest,guestDetail,submitGuest} from '../utils/guestAttempt.js'
import {usePageTail} from './usePageTail.js'
import {practiceRow,usePracticeAnswer} from './usePracticeAnswer.js'

export function useUnitPractice(a,personal,finished){
  const reads = useRequestScope()
  const index=personal?a.item_index:a.items
  const items=ref((personal?a.items:a.items.filter(q=>q.options)).map(practiceRow))
  const summary=ref({...a.summary})
  const answered=computed(()=>summary.value.correct+summary.value.wrong)
  const saving=computed(()=>items.value.some(q=>q.busy))
  const {confirm,favorite}=usePracticeAnswer(personal,()=>a.id,summary,items,()=>a.level)
  const loading=ref(false),ending=ref(false),error=ref(''),restoring=ref(true)
  const done=computed(()=>items.value.length>=index.length)
  const tail=usePageTail(more)
  const memory='sakura.unit.scroll.'+a.id
  let disposed=false,frame
  function remember(){
    if(!personal || restoring.value || disposed || ending.value || error.value)return
    try{localStorage.setItem(memory,JSON.stringify({y:scrollY,count:items.value.length}))}catch{}
  }
  function track(){
    if(frame)return
    frame=requestAnimationFrame(()=>{frame=null;remember()})
  }
  async function append(){
    const offset=items.value.length
    const page={offset,limit:10}
    const data=personal?await api.attempt(a.id,page,reads.signal):await api.unitQuestions(a.unit_id,page,reads.signal)
    if(disposed)return
    if(data.status==='submitted'){finished(data);disposed=true;return}
    if(!data.items.length || data.items.some((q,i)=>q.id!==index[offset+i]?.id)){
      throw new Error('单元题目已更新，请返回单元重新进入')
    }
    items.value.push(...data.items.map(q=>practiceRow({...q,question_id:q.question_id??q.id})))
  }
  async function more(){
    if(loading.value || ending.value || done.value || restoring.value)return
    loading.value=true
    error.value=''
    try{await append()}catch(e){error.value=e.message}
    finally{loading.value=false}
  }
  async function finish(){
    if(loading.value || ending.value || saving.value || restoring.value)return
    const rest=index.length-answered.value
    if(!await ask(rest?'还有 '+rest+' 题未确认，将记为未答。结束本次练习？':'结束本次练习并查看首次成绩？'))return
    if(disposed || saving.value || loading.value)return
    ending.value=true
    error.value=''
    try{
      let result
      if(personal){
        result=await api.submit(a.id,reads.signal)
        try{localStorage.removeItem(memory)}catch{}
      }else{
        // 游客只在结束时补齐未加载的题目，复盘始终按首次选择计分。
        while(!disposed && !done.value)await append()
        if(disposed)return
        const local=guest.get()
        local.items=items.value.map(q=>({...q,result:q.first,selected_option_id:q.initialOption}))
        await submitGuest(local,api.questionAnswer)
        local.submitted_at=new Date().toISOString()
        result=guestDetail(local)
      }
      if(!disposed){finished(result);window.scrollTo(0,0)}
    }catch(e){error.value=e.message;ending.value=false}
  }
  onMounted(async()=>{
    let saved
    if(personal)try{saved=JSON.parse(localStorage.getItem(memory))}catch{}
    const latest=index.filter(i=>i.answered_at).sort((a,b)=>Date.parse(b.answered_at)-Date.parse(a.answered_at))[0]
    const target=saved?.count || latest?.position || 0
    try{
      while(!disposed && !done.value && items.value.length<target)await append()
      await nextTick()
      if(disposed)return
      if(saved)window.scrollTo(0,saved.y)
      else if(latest)document.getElementById('exercise-'+latest.id)?.scrollIntoView()
    }catch(e){error.value=e.message}
    finally{restoring.value=false}
    if(!disposed && personal){
      window.addEventListener('scroll',track,{passive:true})
      window.addEventListener('pagehide',remember)
    }
  })
  onBeforeUnmount(()=>{
    remember()
    disposed=true
    window.removeEventListener('scroll',track)
    window.removeEventListener('pagehide',remember)
    cancelAnimationFrame(frame)
  })
  return {items,summary,answered,saving,loading,restoring,ending,done,error,tail,more,finish,confirm,favorite}
}
