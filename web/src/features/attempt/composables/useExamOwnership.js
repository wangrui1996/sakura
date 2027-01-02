import { tab } from '../../../utils/storage.js'
import { ref, onScopeDispose } from 'vue'
import { crossTab } from '../../../utils/crossTab.js'
import { api } from '../../../api/client.js'

// Secrets never travel in URLs, router state or cross-tab messages.
const keyFor = (user,id) => 'sakura.exam.'+user+':'+id
const arriving = new Map()
export function enterExam(user,id,session,attempt) {
  const key = keyFor(user,id)
  arriving.set(key,{session,attempt})
  tab.set(key,session)
  const bus = crossTab(key,()=>{})
  bus.post(session.session_version)
  bus.close()
}

export function useExamOwnership(user,id,lost) {
  const key = keyFor(user,id)
  const revoked = ref(false)
  let session, bus, release, stopped=false, latest=0
  function stop(forget=false) {
    bus?.close()
    release?.()
    release=null
    if (forget && session) tab.remove(key,session)
    session=null
  }
  function revoke() {
    if (revoked.value || stopped) return
    revoked.value=true
    stop(true)
    lost()
  }
  function check() { return !!session && !revoked.value && !stopped }
  // A duplicate tab can inherit sessionStorage. Don't let it share the original lock.
  async function attach(value) {
    if (!value || stopped) return
    session=value
    bus=crossTab(key,version=>{
      latest=Math.max(latest,Number(version)||0)
      if (latest>=value.session_version) revoke()
    })
    if (navigator.locks) {
      const ok=await new Promise(resolve=>{
        navigator.locks.request(key+':'+value.session_version,{ifAvailable:true},lock=>{
          if (!lock || stopped || revoked.value) return resolve(false)
          return new Promise(done=>{ release=done; resolve(true) })
        }).catch(()=>resolve(false))
      })
      if (!ok) revoke()
    }
  }
  async function takeover(signal,saved,resume=saved?'continue':undefined,fresh=false) {
    let data
    try { data=await api.claimExam(id,signal,saved,resume,fresh) }
    catch (error) {
      if (error.code==='EXAM_SESSION_REPLACED') revoke()
      throw error
    }
    const {attempt,...next}=data
    if (stopped) return
    stop(true)
    revoked.value=false
    enterExam(user,id,next)
    arriving.delete(key)
    await attach(next)
    if (next.session_version<latest) revoke()
    if (check()) return attempt
  }
  async function open(signal) {
    const fresh=arriving.get(key)
    arriving.delete(key)
    const intent=history.state?.continueExam
    if (intent) history.replaceState({...history.state,continueExam:null},'')
    if (fresh) {
      await attach(fresh.session)
      if (check()) return fresh.attempt
      return
    }
    let saved=tab.get(key)
    if (String(intent)===String(id)) {
      // Reuse the original grant, including on browsers without Web Locks.
      // The server grants a new version only for an explicit, non-current owner.
      if (saved && navigator.locks) {
        await attach(saved)
        if (!check()) saved=undefined
        else stop()
      }
      return takeover(signal,saved)
    }
    if (api.pendingClaim(id)) return takeover(signal,saved,'recover')
    if (saved && !navigator.locks) return takeover(signal,saved,'refresh')
    if (saved) await attach(saved)
  }
  async function run(task) {
    const current=session
    try {
      const data=await task(current)
      if (current!==session || stopped) throw new DOMException('考试会话已结束','AbortError')
      return data
    } catch(e) {
      if (current===session && e.code==='EXAM_SESSION_REPLACED') revoke()
      throw e
    }
  }
  onScopeDispose(()=>{ stopped=true; stop() })
  return { open, takeover, stop, check, run, revoked, version:()=>session?.session_version }
}

// Select the exam branch without consuming the grant or changing ownership.
export function hasExamEntry(user,id) {
  const key=keyFor(user,id)
  return arriving.has(key) || !!tab.get(key) || api.pendingClaim(id) ||
    String(history.state?.continueExam)===String(id)
}
