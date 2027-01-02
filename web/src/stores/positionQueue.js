import { isLearningSkill } from '../utils/learning.js'
import { failureKind,retryTime } from '../api/retryPolicy.js'
import { records } from '../utils/storage.js'

// One in-flight batch per login. A response acknowledges only the exact
// observations sent, never a newer position enqueued during the request.
export function createPositionQueue({save,storage,online,warn,clock=globalThis,now=Date.now}) {
  const db=records(storage)
  const pending=new Map()
  let prefix, seq=0, idle, deadline, running, generation=0
  let failures=0,retryAt=0,limited=false,blocked=false
  function acknowledge(batch) {
    for (const [key,value] of batch) {
      if (pending.get(key)!==value) continue
      pending.delete(key)
      db.remove(key,value)
    }
  }
  function reconnect() {
    if (!limited) retryAt=0
    return flushAll()
  }
  function cancel() {
    clock.clearTimeout(idle)
    clock.clearTimeout(deadline)
    idle=deadline=null
  }
  function flushAll() {
    cancel()
    db.recover()
    if (blocked || !online() || !pending.size) return
    if (retryAt>now()) {
      idle=clock.setTimeout(flushAll,Math.min(retryAt-now(),2147483647))
      return
    }
    const ticket=generation
    if (running) return running.then(()=>ticket===generation && pending.size && idle==null ? flushAll() : undefined)
    running=drain(ticket).finally(()=>{ if (ticket===generation) running=null })
    return running
  }
  async function drain(ticket) {
    while (ticket===generation && online() && pending.size) {
      const batch=[...pending].slice(0,50)
      try {
        await save(batch.map(([,value])=>value))
      } catch (error) {
        if (ticket!==generation) return
        const kind=failureKind(error)
        if (error.status===400 && Array.isArray(error.invalidIndices)) {
          const invalid=batch.filter((_,i)=>error.invalidIndices.includes(i))
          if (invalid.length) {
            acknowledge(invalid)
            warn('已跳过无效浏览位置，其余位置继续同步')
            continue
          }
        }
        if (kind==='cancelled') return
        if (kind==='session' || kind==='forbidden' || kind==='invalid' || kind==='conflict') {
          blocked=true
          cancel()
          if (kind!=='session') warn(error.message || '浏览位置同步已暂停')
          return
        }
        limited=kind==='limited'
        retryAt=retryTime(error,++failures,now())
        cancel()
        if (online()) {
          if (failures===1) warn('浏览位置暂未同步，将自动重试')
          idle=clock.setTimeout(flushAll,Math.min(retryAt-now(),2147483647))
        }
        return
      }
      if (ticket!==generation) return
      retryAt=failures=0
      limited=false
      acknowledge(batch)
      if (pending.size<50 && deadline!=null) return
    }
  }
  function connect(scope) {
    generation++
    cancel()
    running=null
    pending.clear()
    retryAt=failures=0
    limited=blocked=false
    prefix=scope==null ? null : 'sakura.position.'+scope+'.'
    if (!prefix) return
    for (const key of db.keys(prefix)) {
      const value=db.get(key)
      if (!Number.isSafeInteger(value?.id) || value.id<1 || !Number.isSafeInteger(value.viewed_seq)
          || value.viewed_seq<1 || !isLearningSkill(value.skill)) {
        db.remove(key)
        continue
      }
      seq=Math.max(seq,value.viewed_seq)
      pending.set(key,value)
    }
    return flushAll()
  }
  function enqueue(skill,unit,id) {
    if (!prefix) return
    const key=prefix+unit
    seq=Math.max(seq+1,Math.floor((performance.timeOrigin+performance.now())*1000))
    const value={skill,id,viewed_seq:seq}
    pending.set(key,value)
    db.set(key,value)
    if (blocked || !online()) return seq
    if (pending.size>=50) { void flushAll(); return seq }
    clock.clearTimeout(idle)
    idle=clock.setTimeout(flushAll,2000)
    deadline??=clock.setTimeout(flushAll,15000)
    return seq
  }
  return {connect,flushAll,enqueue,reconnect}
}
