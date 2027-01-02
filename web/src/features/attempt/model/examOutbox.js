import { answerIssue } from './examIssues.js'
import { records } from '../../../utils/storage.js'
// Persist only the choice, its previous value and stage identity. Writes are
// synchronous so a reload immediately after tapping cannot lose an enqueued edit.
export function examJournal(storage, user, attempt, warn, version=()=>0) {
  const root = 'sakura.pending.' + user + '.' + attempt + '.'
  const prefix = () => root + version() + '.'
  const db=records(storage,warn)
  return {
    recover:db.recover,
    clear:()=>db.clear(root),
    list() {
      const entries=[]
      const current=prefix()
      for (const key of db.keys(root)) {
        if (Number(key.slice(root.length).split('.')[0])<version()) db.remove(key)
        if (!key.startsWith(current)) continue
        const data=db.get(key)
        if (!data?.retiredAt && Number.isSafeInteger(data?.id) && key===current+data.id &&
            Number.isSafeInteger(data.option) && Number.isSafeInteger(data.base)) entries.push(data)
      }
      return entries
    },
    put(entry) { db.set(prefix()+entry.id,entry) },
    remove(entry) { db.remove(prefix()+entry.id,entry) }
  }
}

export function createExamOutbox({ journal, send, saving, errors, valid, online, dirty=new Set(), now=Date.now }) {
  const pending = new Map()
  let stage, initialized = false, closed = false
  let limitedUntil=0, serverFailures=0
  function gate(entry) {
    if (limitedUntil<=now()) return false
    if (!entry.issue?.blocked && !entry.issue?.verify) {
      entry.issue={limited:true,retryAt:limitedUntil,message:'提交频率受限，答案已排队'}
      errors.set(entry.id,entry.issue)
      journal.put(entry)
    }
    return true
  }
  const offline = {message:'网络已断开，联网后将自动核对答案'}
  const conflict = '其他页面已修改本题，请核对后重新选择'
  function finish(entry) {
    journal.remove(entry)
    dirty.delete(entry.id)
    pending.delete(entry.id)
    errors.delete(entry.id)
  }
  function pump() {
    if (closed || !valid()) return
    for (const entry of pending.values()) {
      if (saving.size >= (serverFailures>=2 ? 1 : 3)) break
      if (saving.has(entry.id) || errors.has(entry.id)) continue
      if (gate(entry)) continue
      if (!online()) errors.set(entry.id,offline)
      else void write(entry)
    }
  }
  async function write(entry) {
    const {id, option, base} = entry
    saving.add(id)
    entry.sent = option
    journal.put(entry)
    try {
      await send(id,option,base)
      if (pending.get(id) !== entry || !valid()) return
      serverFailures=0
      if (entry.option === option) finish(entry)
      else {
        entry.base = option
        delete entry.sent
        journal.put(entry)
      }
    } catch (e) {
      if (pending.get(id) === entry && valid()) {
        // A rejection applies to the sent choice, not a later edit.
        if (entry.option!==option && e.status===400) return
        entry.failures=(entry.failures||0)+1
        if (e.status>=500) serverFailures++
        entry.issue=online() || e.status ? answerIssue(e,Math.max(serverFailures,entry.failures),now()) : offline
        if (entry.issue.limited) limitedUntil=Math.max(limitedUntil,entry.issue.retryAt)
        if (entry.issue.blocked) delete entry.sent
        journal.put(entry)
        errors.set(id,entry.issue)
      }
    } finally {
      saving.delete(id)
      pump()
    }
  }
  function choose(row,option) {
    if (closed || !stage || !valid() || row.section_id !== stage) return
    const entry = pending.get(row.id) || { id:row.id, stage, base:row.selected_option_id ?? 0 }
    // A different choice does not cancel a server rate limit.
    const limited=entry.issue?.limited && entry.issue.retryAt>now()
    if (!limited) {
      delete entry.issue
      delete entry.failures
      errors.delete(row.id)
    }
    dirty.add(row.id)
    entry.option = option
    pending.set(row.id,entry)
    row.selected_option_id = option
    if (!gate(entry)) journal.put(entry)
    pump()
  }
  // Called only for authoritative snapshots (initial load, polls or section changes).
  function eligible(issue,manual=false) {
    return limitedUntil<=now() && !issue?.blocked && (!issue?.retryAt || issue.retryAt<=now() || (manual && !issue.limited))
  }
  function due(manual=false) {
    return [...errors.values()].some(issue=>eligible(issue,manual))
  }
  function reconcile(section, rows, manual=false) {
    if (closed || !valid()) return
    stage = section
    if (!initialized) {
      initialized = true
      for (const entry of journal.list()) {
        pending.set(entry.id,entry)
        dirty.add(entry.id)
        if (entry.issue?.limited) limitedUntil=Math.max(limitedUntil,entry.issue.retryAt)
      }
    }
    const index = new Map(rows.map(row=>[row.id,row]))
    for (const entry of pending.values()) {
      const row = index.get(entry.id)
      if (!stage || entry.stage !== stage || row?.section_id !== stage) {
        finish(entry)
        continue
      }
      if (saving.has(entry.id)) {
        row.selected_option_id = entry.option
        continue
      }
      const remote = row.selected_option_id ?? 0
      if (remote === entry.option) { finish(entry); continue }
      if (entry.issue?.blocked || entry.issue?.verify || (remote !== entry.base && remote !== entry.sent)) {
        if (!entry.issue?.blocked) entry.issue={blocked:true,message:entry.issue?.verify ? entry.issue.message : conflict}
        entry.base=remote
        delete entry.sent
        journal.put(entry)
        errors.set(entry.id,entry.issue)
        continue
      }
      if (gate(entry)) {
        row.selected_option_id=entry.option
        continue
      }
      if (!eligible(entry.issue,manual)) {
        row.selected_option_id=entry.option
        errors.set(entry.id,entry.issue)
        continue
      }
      delete entry.issue
      entry.base = remote
      row.selected_option_id = entry.option
      errors.delete(entry.id)
    }
    pump()
  }
  return {
    choose, due, recover:journal.recover,
    reconcile,
    count:()=>pending.size,
    submitted(){ this.reset(); journal.clear() },
    hasDrafts:()=>pending.size>0 || journal.list().length>0,
    reset() {
      limitedUntil=serverFailures=0
      dirty.clear()
      pending.clear()
      errors.clear()
      stage=null
      initialized=false
    },
    close(){ closed=true }
  }
}
