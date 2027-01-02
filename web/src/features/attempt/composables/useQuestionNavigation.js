import {computed,ref,watch} from 'vue'
import {isExam,results} from '../../../utils/domain.js'
import {paperNumbers} from '../../../utils/examPaper.js'
import {answerGroups} from '../../../utils/practice.js'

export function useAnswerSummary(items) {
  const answered=computed(()=>items.value.filter(i=>i.selected_option_id!=null).length)
  const typeSummary=computed(()=>{
    const map=new Map()
    for(const item of items.value){
      const row=map.get(item.type_code)||{code:item.type_code,total:0,correct:0,wrong:0,unanswered:0}
      row.total++
      if(item.result in results)row[item.result]++
      map.set(row.code,row)
    }
    return [...map.values()]
  })
  return {answered,typeSummary}
}

export function useQuestionNavigation(attempt) {
  const currentId=ref(null),draft=ref(null),showWrong=ref(false)
  const items=computed(()=>attempt.value.items)
  const visible=computed(()=>showWrong.value?items.value.filter(i=>i.result!=='correct'):items.value)
  const current=computed(()=>visible.value.find(item=>item.id===currentId.value))
  const index=computed(()=>visible.value.indexOf(current.value))
  const exam=computed(()=>isExam(attempt.value.mode))
  const groups=computed(()=>answerGroups(visible.value,exam.value||attempt.value.mode==='unit_practice'))
  const numbers=computed(()=>exam.value?paperNumbers(items.value).byId:null)
  function numberOf(item){
    if(numbers.value)return numbers.value.get(item.id)
    const listening=item.skill==='listening'||item.type_code?.startsWith('listening_')
    const number=String(item.item_no || item.position)
    const text=listening ? number+' 番' : number
    return {number,text,listening,label:listening ? text : '第 '+text+' 题'}
  }
  function select(item) {
    currentId.value=item?.id??null
    draft.value=item?.selected_option_id??null
  }
  watch([items,showWrong],()=>{
    const rows=visible.value
    select(current.value || rows.find(i=>i.selected_option_id==null && !i.result) || rows[0])
  },{immediate:true})
  function move(delta){select(visible.value[index.value+delta])}
  return {items,visible,currentId,current,index,draft,groups,showWrong,numberOf,select,move}
}
