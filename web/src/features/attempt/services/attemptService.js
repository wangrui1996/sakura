import { api,currentSession } from '../../../api/client.js'
import { guest,guestDetail,answerGuest,submitGuest,advanceGuest } from './guestAttempt.js'
import { isExam } from '../../../utils/domain.js'

export const pageSize=10
export function mergeQuestions(target,details,local=false) {
  const rows=new Map(details.map(row=>[local?row.paper_item_id:row.id,row]))
  for(const item of target) {
    const row=rows.get(item.id)
    if(!row?.options) throw new Error('试题列表已变化，请刷新后重试')
    Object.assign(item,row,{id:item.id,selected_option_id:item.selected_option_id})
  }
}
export function attemptService(id,local=false) {
  if(!local) return {
    load:(signal,owner,indexOnly=false)=>api.attempt(id,indexOnly?{index_only:1}:{offset:0,limit:pageSize},signal,owner),
    page:(_,offset,limit,signal,owner)=>api.attempt(id,{offset,limit},signal,owner),
    answer:(item,option,base,owner,signal)=>api.answer(id,item,option,base,owner,signal),
    advance:(section,action,owner,signal)=>api.examSection(id,section,action,owner,signal),
    submit:signal=>api.submit(id,signal),
    result:signal=>api.result(id,signal)
  }
  const get=()=>guest.get()
  const load=()=>guestDetail(get())
  const page=(a,offset,limit,signal)=>a.mode==='unit_practice'
    ? api.unitQuestions(a.unit_id,{offset,limit},signal)
    : api.paper(a.paper_id,{
    written_only:a.without_listening?1:undefined,offset:a.items[offset].position-1,limit
  },signal)
  async function finish(a) {
    if(isExam(a.mode)){
      for(let offset=0;offset<a.items.length;){
        if(a.items[offset].options){offset++;continue}
        let end=offset+1
        while(end<a.items.length && end-offset<pageSize && !a.items[end].options)end++
        const data=await page(a,offset,end-offset)
        mergeQuestions(a.items.slice(offset,end),data.items,true)
        offset=end
      }
    }
    await submitGuest(a,api.questionAnswer)
    if(a.mode==='unit_practice')a.submitted_at=new Date().toISOString()
    return guestDetail(a)
  }
  return {load,page,result:load,submit:(_,items)=>{
      const data=get()
      if(items)data.items=items
      return finish(data)
    },
    answer:async(item,option)=>{
      const data=get()
      await answerGuest(data,item,option,api.questionAnswer)
      return data.items.find(row=>row.id===item)
    },
    advance:(section,action)=>advanceGuest(get(),section,action,finish)}
}

// One navigation only. Never re-use a result after a login change.
let transfer
export function passResult(id,data){
  const token=transfer={id:String(id),scope:currentSession(),data}
  return ()=>{ if(transfer===token) transfer=null }
}
export function takeResult(id){
  const saved=transfer
  transfer=null
  if(saved?.id===String(id) && saved.scope===currentSession()) return saved.data
}
