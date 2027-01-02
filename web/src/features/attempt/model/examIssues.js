import { retryTime,failureKind } from '../../../api/retryPolicy.js'
// Terminal errors require a new choice. Ambiguous writes are reconciled
// against a server snapshot before they can be sent again.
export function answerIssue(error, failures=1, now=Date.now()) {
  const {status,code,message}=error
  const kind=failureKind(error)
  if (kind==='session')
    return {blocked:true,message:'会话已失效，请重新进入考试'}
  if (code==='QUESTION_LOCKED') return {blocked:true,message:message || '本题已锁定'}
  if (kind==='conflict') return {verify:true,message:message || '答案状态已变化，请核对后重新选择'}
  if (kind==='invalid' || kind==='forbidden' || kind==='cancelled')
    return {blocked:true,message:status===403 ? '没有保存权限，请检查账号权限' : message || '答案无效，请重新选择'}
  return {retryAt:retryTime(error,failures,now),limited:kind==='limited',
    message:status===429 ? '请求过于频繁，稍后自动核对' : '保存未确认，将核对服务器记录'}
}

export function answerState(row,errors,pending) {
  const error=errors.get(row.id)
  if (error?.blocked) return 'failed'
  if (error || pending.has(row.id)) return 'pending'
  return row.selected_option_id==null ? 'empty' : 'done'
}

export function nextIssue(items,errors,after) {
  const ids=items.filter(row=>errors.has(row.id)).map(row=>row.id)
  if (!ids.length) return
  return ids[(ids.indexOf(after)+1)%ids.length]
}
