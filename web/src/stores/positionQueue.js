// Keep one pending position per unit. Timers coalesce navigation, never answers.
export function createPositionQueue({save, storage, online, warn, clock=globalThis}) {
  const jobs=new Map()
  let prefix, currentKey, seq=0
  function persist(key,value) {
    try {
      if (value) storage().setItem(key,JSON.stringify(value))
      else storage().removeItem(key)
    } catch { /* In-memory queue remains available in private browsing. */ }
  }
  function storageMatches(key,value) {
    try { return storage().getItem(key)===JSON.stringify(value) }
    catch { return false }
  }
  function cancel(job) {
    clock.clearTimeout(job.idle)
    clock.clearTimeout(job.deadline)
    job.deadline=null
  }
  async function flush(key,job) {
    cancel(job)
    if (!online() || jobs.get(key)!==job) return
    if (job.running) { job.again=true; return }
    const value=job.value
    job.running=true
    try {
      await save(value.skill,value.id,value.seq)
      if (jobs.get(key)!==job || job.value!==value) return
      jobs.delete(key)
      if (storageMatches(key,value)) persist(key,null)
    } catch (error) {
      if (jobs.get(key)===job && value===job.value && online()) {
        if ([400,404].includes(error.status)) {
          jobs.delete(key)
          if (storageMatches(key,value)) persist(key,null)
          return
        }
        warn()
        job.idle=clock.setTimeout(()=>flush(key,job),30000)
      }
    } finally {
      job.running=false
      if (job.again && jobs.get(key)===job && job.value!==value) void flush(key,job)
      job.again=false
    }
  }
  function flushAll() {
    for (const [key,job] of jobs) void flush(key,job)
  }
  function connect(user) {
    for (const job of jobs.values()) cancel(job)
    jobs.clear()
    currentKey=null
    prefix=user==null ? null : 'sakura.position.'+user+'.'
    if (!prefix) return
    try {
      const db=storage()
      for (let i=0;i<db.length;i++) {
        const key=db.key(i)
        if (!key?.startsWith(prefix)) continue
        let value
        try { value=JSON.parse(db.getItem(key)) } catch { continue }
        if (Number.isSafeInteger(value?.id) && ['grammar','vocabulary'].includes(value.skill))
          jobs.set(key,{value})
      }
    } catch {}
    flushAll()
  }
  function enqueue(skill,unit,id) {
    if (!prefix) return
    const key=prefix+unit
    if (currentKey!==key && jobs.has(currentKey)) void flush(currentKey,jobs.get(currentKey))
    currentKey=key
    const job=jobs.get(key) || {}
    seq=Math.max(seq+1,Math.floor((performance.timeOrigin+performance.now())*1000))
    job.value={skill,id,seq}
    jobs.set(key,job)
    persist(key,job.value)
    clock.clearTimeout(job.idle)
    job.idle=clock.setTimeout(()=>flush(key,job),2000)
    job.deadline??=clock.setTimeout(()=>flush(key,job),15000)
  }
  return {connect,flushAll,enqueue}
}
