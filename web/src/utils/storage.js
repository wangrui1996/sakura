// Only manage Sakura's transient state. Preferences, training filters and
// other apps' keys are deliberately outside this lifecycle.
export const week=7*86400000

export function records(storage, warn=()=>{}) {
  // Only retain writes the browser rejected. Tombstones prevent a deleted
  // draft from resurfacing while persistent storage remains unavailable.
  const deferred=new Map()
  function write(key,value) {
    try {
      const db=storage()
      if (value===null) db.removeItem(key)
      else db.setItem(key,value)
      deferred.delete(key)
      return true
    } catch {
      deferred.set(key,value)
      warn()
      return false
    }
  }
  function recover() {
    for (const [key,value] of deferred) {
      if (!write(key,value)) break
    }
    return deferred.size===0
  }
  function raw(key) {
    if (deferred.has(key)) return deferred.get(key)
    try { return storage().getItem(key) }
    catch { warn(); return null }
  }
  function get(key) {
    try { return JSON.parse(raw(key) || 'null') }
    catch { return null }
  }
  function set(key,value) { return write(key,JSON.stringify(value)) }
  function remove(key,expected) {
    if (expected===undefined || raw(key)===JSON.stringify(expected)) write(key,null)
  }
  function keys(prefix) {
    const found=new Set()
    try {
      const db=storage()
      for (let i=0;i<db.length;i++) {
        const key=db.key(i)
        if (key?.startsWith(prefix)) found.add(key)
      }
    } catch { warn() }
    for (const [key,value] of deferred) {
      if (key.startsWith(prefix)) value===null ? found.delete(key) : found.add(key)
    }
    return [...found]
  }
  function read(key,now=Date.now()) {
    const row=get(key)
    if (row?.expires>now) return row.value
    remove(key,row || undefined)
  }
  function put(key,value,ttl=week) { return set(key,{value,expires:Date.now()+ttl}) }
  function clear(prefix) { for (const key of keys(prefix)) remove(key) }
  return {get,set,remove,keys,read,put,clear,recover,raw,write}
}
export const local=records(()=>localStorage)
export const tab=records(()=>sessionStorage)

export function maintainStorage(scope,db=local,session=tab,now=Date.now()) {
  for (const key of db.keys('sakura.')) {
    if (key.startsWith('sakura.unit.scroll.')) db.read(key,now)
    const match=/^sakura\.(pending|position)\.([^.]+)\./.exec(key)
    if (!match || match[2]===scope) continue
    const data=db.get(key)
    if (match[1]==='position' || !data || data.retiredAt<=now-week) db.remove(key,data || undefined)
    else if (!data.retiredAt) db.set(key,{...data,retiredAt:now})
  }
  for (const key of session.keys('sakura.')) {
    const match=/^sakura\.(claim|exam)\.([^:]+):/.exec(key)
    if (!match) continue
    if (match[2]!==scope) session.remove(key)
    else if (match[1]==='claim') session.read(key,now)
  }
}
