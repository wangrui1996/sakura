import {useFavorite} from './useFavorite.js'
import { api } from '../api/client.js'

// 保留首次作答快照，重做只更新当前展示和独立的重做记录。
export function practiceRow(row){
  return {...row,draft:row.selected_option_id,first:row.result,initialOption:row.selected_option_id}
}
export function usePracticeAnswer(personal,attemptId,summary){
  async function confirm(row){
    if(row.busy || row.result || !row.draft)return
    const selected=row.draft
    row.busy=true
    row.error=''
    try{
      if(!personal && !row.first)Object.assign(row,await api.questionAnswer(row.question_id ?? row.id))
      if(personal){
        if(row.first)await api.retry(attemptId(),row.id,selected)
        else Object.assign(row,await api.answer(attemptId(),row.id,selected))
      }
      row.selected_option_id=selected
      row.result=row.correct_option_id===selected?'correct':'wrong'
      if(!row.first){
        row.first=row.result
        row.initialOption=selected
        summary.value[row.result]++
      }
    }catch(e){row.error=e.message}
    finally{row.busy=false}
  }
  const {toggle:favorite}=useFavorite()
  return {confirm,favorite}
}
