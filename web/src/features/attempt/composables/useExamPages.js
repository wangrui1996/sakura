import {mergeQuestions,pageSize} from '../services/attemptService.js'

// A page response fills details, never answers, for the current section only.
export function useExamPages({attempt,stage,service,local,run,signal,reconcile,apply}){
  return async offset=>{
    const section=stage.value?.paper_section_id
    const source=attempt.value
    const limit=Math.min(pageSize,source.items.length-offset)
    const lifetime=signal()
    const data=await run(owner=>service.page(source,offset,limit,lifetime,owner))
    if(lifetime.aborted || section!==stage.value?.paper_section_id)return
    if(data.status==='submitted'){apply(data);return}
    reconcile(data.items)
    mergeQuestions(attempt.value.items.slice(offset,offset+limit),data.items,local)
  }
}
