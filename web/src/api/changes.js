// Emit only committed operation metadata. Never publish credentials or answers.
const listeners=new Set()
export function observeOperations(fn){
  listeners.add(fn)
  return ()=>listeners.delete(fn)
}
export function committed(kind,result,metadata={}) {
  const event={kind,...metadata}
  for (const fn of listeners) {
    try { fn(event) } catch (err) { console.error('更新页面状态失败',err) }
  }
  return result
}
export function attemptChanged(data) {
  const {mode,status,level,unit_skill}=data
  return committed(status==='submitted'?'attempt.completed':'attempt.changed',data,{mode,level,unit_skill})
}
