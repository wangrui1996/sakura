import {ref,watch} from 'vue'
import { types } from '../../../stores/catalogEntries.js'
import { useRequestScope } from '../../../composables/useRequestScope.js'

export function useAttempt(load) {
  const reads=useRequestScope()
  const data=ref(null),loading=ref(true),error=ref('')
  async function retry(){
    const signal=reads.replace()
    loading.value=true
    error.value=''
    try{
      const result=await load(signal)
      if(!signal.aborted) data.value=result
    } catch(e){
      if(!signal.aborted) error.value=e.message
    } finally{
      if(!signal.aborted) loading.value=false
    }
  }
  void retry()
  return {data,loading,error,retry}
}
export function useTypeNames(attempt) {
  const names=ref({})
  watch(()=>attempt.value?.level,(level,_,onCleanup)=>{
    if(!level)return
    let active=true
    onCleanup(()=>{active=false})
    types(level).then(rows=>{
      if(active) names.value=Object.fromEntries(rows.map(t=>[t.code,t.name_zh]))
    }).catch(()=>{})
  },{immediate:true})
  return names
}
