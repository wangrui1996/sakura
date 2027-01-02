import {computed,ref,onMounted,onScopeDispose} from 'vue'
import {onBeforeRouteLeave,useRouter} from 'vue-router'
import {api,currentSession} from '../../../api/client.js'
import {attemptChanged} from '../../../api/changes.js'
import {auth} from '../../../stores/auth.js'
import {ask} from '../../../stores/feedback.js'
import {useFavorite} from '../../../composables/useFavorite.js'
import {useExamOwnership} from './useExamOwnership.js'
import {useRequestScope} from '../../../composables/useRequestScope.js'
import {createExamOutbox,examJournal} from '../model/examOutbox.js'
import {pendingSection} from '../../../utils/exam.js'
import {canAnswer} from '../../../utils/domain.js'
import {Phase,controls,snapshotPhase} from '../model/examState.js'
import {useExamPages} from './useExamPages.js'
import {useExamRecovery} from './useExamRecovery.js'
import {useTypeNames} from './useAttempt.js'

export function useExamSession({initial,id,local,service,lost},completed){
  const router=useRouter()
  const phase=ref(lost?Phase.revoked:Phase.loading)
  const attempt=ref(null),stream=ref(null),focused=ref(null),currentId=ref(null)
  const stage=computed(()=>attempt.value && pendingSection(attempt.value))
  const items=computed(()=>attempt.value?.items || [])
  const typeNames=useTypeNames(attempt)
  const {toggle,reconcile}=useFavorite(items,()=>attempt.value?.level)
  const now=ref(Date.now()),offset=ref(0)
  const saving=ref(new Set()),dirty=ref(new Set()),errors=ref(new Map())
  const warning=ref(''),error=ref(''),loadError=ref('')
  const rights=computed(()=>controls(phase.value,dirty.value.size,saving.value.size,errors.value.size))
  const {signal}=useRequestScope()
  const scope=auth.state.user?.session_scope,session=currentSession()
  let writes=new AbortController()
  function revoke(){
    phase.value=Phase.revoked
    stream.value?.pause()
    recovery?.interrupt()
    writes.abort()
    outbox?.reset()
    attempt.value=null
    error.value=''
  }
  const ownership=local?null:useExamOwnership(scope,id,revoke)
  const run=task=>local?task():ownership.run(task)
  const outbox=local?null:createExamOutbox({
    journal:examJournal(()=>localStorage,scope,id,()=>{
      warning.value='草稿暂存于当前页面，同步完成前请勿刷新或关闭。'
    },ownership.version),
    valid:()=>currentSession()===session && ownership.check(),
    online:()=>navigator.onLine!==false,dirty:dirty.value,saving:saving.value,errors:errors.value,
    async send(item,option,base){
      await run(owner=>service.answer(item,option,base,owner,writes.signal))
      recovery.touch()
    }
  })
  const recovery=local?null:useExamRecovery({id,service,attempt,phase,rights,ownership,outbox,apply,finish,warning,error})
  const message=computed(()=>error.value || warning.value || recovery?.message.value || '')
  const fetchPage=useExamPages({attempt,stage,service,local,run,
    signal:()=>AbortSignal.any([signal,writes.signal]),reconcile,apply})

  function finish(data){
    phase.value=Phase.finished
    outbox?.submitted()
    ownership?.stop(true)
    if(data)completed(data)
    else router.replace({name:'result',params:{id}})
  }

  function apply(data,manual=false){
    if(signal.aborted || phase.value===Phase.revoked || phase.value===Phase.finished)return
    const next=snapshotPhase(data)
    if(next===Phase.finished)return finish(data)
    const section=pendingSection(data)
    if(!local){
      if(!ownership.check())return revoke()
      const cache=new Map([...items.value,...data.items].map(item=>[item.id,item]))
      data.items=data.item_index.map(row=>({...cache.get(row.id),...row}))
      outbox.reconcile(section.started_at?section.paper_section_id:null,data.items,manual)
    }
    reconcile(data.items)
    if(data.server_now) offset.value=Date.parse(data.server_now)-Date.now()
    if(!data.items.some(i=>i.id===currentId.value)){
      const latest=data.items.filter(i=>i.answered_at).sort((a,b)=>Date.parse(b.answered_at)-Date.parse(a.answered_at))[0]
      currentId.value=(latest || data.items.find(i=>i.selected_option_id==null) || data.items[0])?.id
    }
    attempt.value=data
    phase.value=next
    now.value=Date.now()
    recovery?.touch()
  }
  async function open(){
    loadError.value=''
    try{
      const data=initial || (ownership?.check() ? null : await ownership?.open(signal))
      if(signal.aborted || ownership?.revoked.value)return
      apply(data ?? await run(owner=>service.load(signal,owner)))
    }catch(e){if(!signal.aborted)loadError.value=e.message}
  }
  const claiming=ref(false)
  async function reclaim(fresh){
    if(!rights.value.canTakeover || claiming.value)return
    claiming.value=true
    error.value=''
    try{
      const data=await ownership.takeover(signal,undefined,undefined,fresh)
      if(signal.aborted || !ownership.check())return
      writes=new AbortController()
      phase.value=Phase.loading
      apply(data)
    }catch(e){error.value=e.message}
    finally{claiming.value=false}
  }
  async function answer(item,option){
    if(!rights.value.canAnswer || !canAnswer(attempt.value,item))return
    recovery?.interrupt()
    if(outbox){outbox.choose(item,option);return}
    if(saving.value.has(item.id))return
    saving.value.add(item.id)
    errors.value.delete(item.id)
    try{
      await service.answer(item.id,option)
      item.selected_option_id=option
    }catch(e){errors.value.set(item.id,{blocked:true,message:e.message})}
    finally{saving.value.delete(item.id)}
  }
  async function advance(action){
    const submit=action==='submit'
    if(!(submit?rights.value.canSubmit:action==='start' && rights.value.canStart))return
    recovery?.interrupt()
    const before=phase.value,section=stage.value.paper_section_id
    phase.value=submit?Phase.submitting:Phase.starting
    error.value=''
    try{
      const data=await run(owner=>service.advance(section,action,owner,writes.signal))
      if(signal.aborted)return
      apply(data)
      window.scrollTo(0,0)
    }catch(e){
      if(signal.aborted || phase.value===Phase.revoked)return
      error.value=e.message
      if(local){phase.value=before;return}
      phase.value=Phase.recovering
      try{
        const data=await run(owner=>service.load(signal,owner,true))
        if(signal.aborted || !ownership.check())return
        attemptChanged(data)
        apply(data)
        if(phase.value!==before || stage.value?.paper_section_id!==section)error.value=''
      }catch{ /* Monitor retries an authoritative read, never a stage write. */ }
    }
  }
  function warn(event){
    if(currentSession()===session && outbox?.count()){event.preventDefault();event.returnValue=''}
  }
  let timer
  onMounted(()=>{
    if(!lost)void open()
    if(!local)window.addEventListener('beforeunload',warn)
    timer=setInterval(()=>{if(phase.value===Phase.answering)now.value=Date.now()},1000)
  })
  onScopeDispose(()=>{
    window.removeEventListener('beforeunload',warn)
    clearInterval(timer)
    writes.abort()
    outbox?.close()
  })
  onBeforeRouteLeave(()=>{
    if(local || currentSession()!==session || !ownership.check() || !stage.value?.started_at)return true
    if(outbox.count())return ask(warning.value?'草稿无法持久保存，离开将丢失未同步的答案。确认离开？':'还有未同步的答案，请在同一浏览器恢复本场考试。离开后仍会计时，确认离开？')
    return ask('离开后考试仍会计时，可以从学习记录继续。确认离开？')
  })
  return {phase,attempt,stage,stream,focused,currentId,items,typeNames,now,offset,saving,dirty,errors,
    rights,message,loadError,open,claiming,reclaim,answer,advance,fetchPage,toggle,
    retry:()=>recovery?.reconnect(true)}
}
