// One browser subscription. Run independent tasks in priority order without
// waiting for a slow page read. Only session-dependent work waits for the probe.
let shared
export function lifecycle() { return shared ??= createLifecycle(window,document) }
export function createLifecycle(win,doc,now=Date.now) {
  const jobs=new Set()
  let generation=0, last=-Infinity, away
  function subscribe(job) {
    jobs.add(job)
    return ()=>jobs.delete(job)
  }
  function run(job,fn,event) {
    if (!jobs.has(job)) return
    try { return Promise.resolve(fn?.(event)).catch(console.error) }
    catch (error) { console.error(error) }
  }
  function suspend(event) {
    generation++
    last=-Infinity
    away??=now()
    for (const job of jobs) run(job,job.pause,event)
  }
  async function resume(event) {
    if (doc.hidden || win.navigator.onLine===false) return
    const time=now()
    if (time-last<400) return
    last=time
    const ticket=++generation
    const info={reason:event.type,elapsed:away==null ? 0 : time-away}
    away=undefined
    const tasks=[...jobs].sort((a,b)=>a.priority-b.priority)
    const guard=tasks.filter(job=>job.priority===0)
    await Promise.all(guard.map(job=>run(job,job.resume,info)))
    if (ticket!==generation || doc.hidden || win.navigator.onLine===false) return
    for (const job of tasks) if (job.priority!==0) run(job,job.resume,info)
  }
  function visible(event){ return doc.hidden?suspend(event):resume(event) }
  const events=[[win,'offline',suspend],[win,'pagehide',suspend],[win,'online',resume],
    [win,'focus',resume],[doc,'visibilitychange',visible],[win,'pageshow',e=>{if(e.persisted)resume(e)}]]
  for (const [target,name,fn] of events) target.addEventListener(name,fn)
  return {subscribe,dispose(){
    generation++
    jobs.clear()
    for (const [target,name,fn] of events) target.removeEventListener(name,fn)
  }}
}
