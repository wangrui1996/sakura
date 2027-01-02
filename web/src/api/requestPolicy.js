const backgrounds=new WeakSet()
export function backgroundRead(signal) { backgrounds.add(signal); return signal }
const profiles={
  read:{timeout:10000,retries:1}, write:{timeout:15000},
  bootstrap:{timeout:8000,retries:1,passive:true},
  probe:{timeout:10000,retries:1,passive:true},
  auth:{timeout:10000,passive:true},
  prefetch:{timeout:15000,passive:true},
  toggle:{timeout:8000}, position:{timeout:10000},
  answer:{timeout:10000}, submit:{timeout:20000},
  media:{timeout:60000}, claim:{timeout:15000,retries:1}
}
export function requestPolicy(name,method,blob,signal) {
  const key=backgrounds.has(signal)?'prefetch':blob?'media':name || (method==='GET'?'read':'write')
  const profile=profiles[key]
  if (!profile) throw new TypeError('未知请求策略 '+key)
  return {...profile,retries:method==='GET'||key==='claim' ? profile.retries || 0 : 0}
}
