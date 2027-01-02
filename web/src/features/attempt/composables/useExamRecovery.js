import {ref,onScopeDispose} from 'vue'
import {createExamSync,phaseChanged} from '../model/examSync.js'
import {api} from '../../../api/client.js'
import {monitor} from '../../../stores/auth.js'
import {attemptChanged} from '../../../api/changes.js'
import {Phase} from '../model/examState.js'

export function useExamRecovery({id,service,attempt,phase,rights,ownership,outbox,apply,finish,warning,error}){
  const message=ref('')
  let last=Date.now()
  const touch=()=>{last=Date.now()}
  const sync=createExamSync(
    (signal,manual)=>ownership.run(async owner=>{
      const snapshot=()=>service.load(signal,owner,true)
      if(phase.value===Phase.recovering || outbox.due(manual))return snapshot()
      const probe=await api.examStatus(id,owner,signal)
      return phaseChanged(attempt.value,probe)?snapshot():probe
    }),
    (data,manual)=>{
      if(!rights.value.canSync || !ownership.check())return
      message.value=''
      if(data.active===false){
        attemptChanged({...attempt.value,status:'submitted'})
        finish()
      }else if(data.active!==true){
        if(data.status==='submitted' || phase.value===Phase.recovering)attemptChanged(data)
        apply(data,manual)
        error.value=''
      }
    },
    ()=>{touch();message.value='考试状态同步暂时失败，将自动重试。'}
  )
  function reconnect(manual=false){
    if(!rights.value.canSync || !ownership.check() || document.hidden || !navigator.onLine)return
    touch()
    if(outbox.recover())warning.value=''
    return sync.poll(manual)
  }
  const unbind=monitor.bindExam({
    active:()=>ownership.check() && phase.value!==Phase.finished,
    due(time){
      if(phase.value===Phase.recovering || message.value)return time-last>=5000
      return outbox.due() || time-last>=30000
    },
    poll:reconnect,interrupt:sync.interrupt
  })
  onScopeDispose(()=>{unbind();sync.interrupt()})
  return {message,touch,reconnect,interrupt:sync.interrupt}
}
