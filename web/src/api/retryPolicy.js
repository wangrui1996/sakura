// A temporary failure does not make a write safe to replay.
const intervals=[2000,5000,10000,20000,30000]
export function failureKind(error) {
  const {code,status}=error
  if (status===401 || code==='EXAM_SESSION_REPLACED') return 'session'
  if (status===429 || code==='RATE_LIMITED') return 'limited'
  if (status===403) return 'forbidden'
  if (status===409) return 'conflict'
  if (error.name==='AbortError') return 'cancelled'
  if (status>=400 && status<500 && status!==408) return 'invalid'
  return error.retryable===false ? 'invalid' : 'transient'
}
export function retryTime(error,failures=1,now=Date.now()) {
  const kind=failureKind(error)
  if (kind!=='limited' && kind!=='transient') return null
  const delay=intervals[Math.min(intervals.length-1,Math.max(0,failures-1))]
  const fallback=kind==='limited' && !error.retryAt ? Math.max(15000,delay) : delay
  return Math.max(now+fallback,error.retryAt || 0)
}
export const transient=error=>failureKind(error)==='transient'
