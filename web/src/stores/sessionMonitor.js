import { createLifecycle } from './pageLifecycle.js'
import { retryTime } from '../api/retryPolicy.js'
// The active exam probe also validates login. Only one probe may run at a time.
export function createSessionMonitor({enabled,lastActivity,verify,now=Date.now,win=window,doc=document,events}) {
  let failures=0, exam, running, queued=false, retryAt=0, lastWake=-Infinity
  function check(force=false) {
    if (doc.hidden || win.navigator.onLine===false || !enabled()) {
      lastWake=-Infinity
      queued=false
      exam?.interrupt()
      return
    }
    const time=now()
    const owner=exam?.active() ? exam : null
    if (running) {
      if (force && time-lastWake>=500) queued=true
      return running
    }
    if (force && time-lastWake<500) return
    if (!force && !(owner ? owner.due(time) : time>=retryAt && time-lastActivity()>=60000)) return
    lastWake=time
    running=Promise.resolve().then(()=>owner ? owner.poll() : verify())
      .then(()=>{retryAt=failures=0},error=>{retryAt=retryTime(error,++failures,now()) ?? now()+60000})
      .finally(()=>{
        running=null
        if (queued) { queued=false; wake() }
      })
    return running
  }
  function wake(){return check(true)}
  const browser=events || createLifecycle(win,doc,now)
  const unbind=browser.subscribe({priority:0,resume:wake,pause(){
    lastWake=-Infinity
    queued=false
    exam?.interrupt()
  }})
  const timer=win.setInterval(()=>check(),1000)
  return {
    wake,
    bindExam(binding){
      exam=binding
      return ()=>{if(exam===binding) exam=null}
    },
    dispose(){
      win.clearInterval(timer)
      unbind()
      if (!events) browser.dispose()
    }
  }
}
