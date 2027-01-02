import {useFavorite} from '../../../composables/useFavorite.js'
import { api } from '../../../api/client.js'

// 保留首次作答快照，重做只更新当前展示和独立的重做记录。
export function practiceRow(row){
  return {...row,draft:row.selected_option_id,first:row.result,initialOption:row.selected_option_id}
}
// Only a confirmed first answer changes totals. Retrying keeps the original score.
export function applyGrade(row, selected, grade, summary) {
  if (row.result) return
  if (!['correct','wrong'].includes(grade?.result)) throw new Error('判分结果异常，请刷新后重试')
  const { subtitles, ...review } = grade
  Object.assign(row, review, { selected_option_id:selected })
  if (subtitles?.length && row.material) {
    const media = (row.material.media || []).filter(m => m.role !== 'subtitle')
    row.material = { ...row.material, media:media.concat(subtitles) }
  }
  if (!row.first) {
    row.first = row.result
    row.initialOption = selected
    summary[row.result] = (summary[row.result] ?? 0) + 1
  }
}

export function usePracticeAnswer(personal,attemptId,summary,items,level){
  async function confirm(row){
    if(row.busy || row.result || !row.draft)return
    const selected=row.draft
    row.busy=true
    row.error=''
    try{
      if (personal && !row.first) {
        applyGrade(row, selected, await api.answer(attemptId(),row.id,selected), summary.value)
      } else {
        if (personal) await api.retry(attemptId(),row.id,selected)
        const review = row.first ? {} : await api.questionAnswer(row.question_id ?? row.id)
        const correct = review.correct_option_id ?? row.correct_option_id
        applyGrade(row, selected, { ...review, result:correct===selected?'correct':'wrong' }, summary.value)
      }
    }catch(e){row.error=e.message}
    finally{row.busy=false}
  }
  const {toggle:favorite}=useFavorite(items,level)
  return {confirm,favorite}
}
