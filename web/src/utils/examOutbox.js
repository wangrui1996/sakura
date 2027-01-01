// Persist only the choice, its previous value and stage identity. Writes are
// synchronous so a reload immediately after tapping cannot lose an enqueued edit.
export function examJournal(storage, user, attempt, warn, version=()=>0) {
  const root = 'sakura.pending.' + user + '.' + attempt + '.'
  const prefix = () => root + version() + '.'
  function access(fn) {
    try { return fn(storage()) }
    catch { warn() }
  }
  return {
    list() {
      const entries = []
      access(db => {
        const current=prefix()
        for (let i=db.length-1; i>=0; i--) {
          const key = db.key(i)
          if (!key?.startsWith(root)) continue
          // Prune abandoned drafts only after the new session is verified.
          if (Number(key.slice(root.length).split('.')[0])<version()) db.removeItem(key)
          if (!key.startsWith(current)) continue
          try {
            const data = JSON.parse(db.getItem(key))
            if (Number.isSafeInteger(data.id) && key === current+data.id &&
                Number.isSafeInteger(data.option) && Number.isSafeInteger(data.base)) entries.push(data)
          } catch { warn() }
        }
      })
      return entries
    },
    put(entry) { access(db => db.setItem(prefix()+entry.id, JSON.stringify(entry))) },
    remove(entry) {
      access(db => {
        const key = prefix()+entry.id
        if (db.getItem(key) === JSON.stringify(entry)) db.removeItem(key)
      })
    }
  }
}

export function createExamOutbox({ journal, send, saving, errors, valid, online }) {
  const pending = new Map()
  let stage, initialized = false, closed = false
  const offline = '网络已断开，联网后将自动核对答案'
  const conflict = '其他页面已修改本题，请核对后重新选择'
  function finish(entry) {
    journal.remove(entry)
    pending.delete(entry.id)
    errors.delete(entry.id)
  }
  function pump() {
    if (closed || !valid()) return
    for (const entry of pending.values()) {
      if (saving.size >= 3) break
      if (saving.has(entry.id) || errors.has(entry.id)) continue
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
      if (entry.option === option) finish(entry)
      else {
        entry.base = option
        delete entry.sent
        journal.put(entry)
      }
    } catch (e) {
      if (pending.get(id) === entry && valid()) {
        if (e.status >= 400 && e.status < 500 && ![408,409,429].includes(e.status)) {
          entry.conflicted = true
          journal.put(entry)
        }
        errors.set(id, online() ? '保存未确认，将核对服务器记录' : offline)
      }
    } finally {
      saving.delete(id)
      pump()
    }
  }
  function choose(row,option) {
    if (closed || !stage || !valid() || row.section_id !== stage) return
    const entry = pending.get(row.id) || { id:row.id, stage, base:row.selected_option_id ?? 0 }
    delete entry.conflicted
    entry.option = option
    pending.set(row.id,entry)
    row.selected_option_id = option
    journal.put(entry)
    errors.delete(row.id)
    pump()
  }
  // Called only for authoritative snapshots (initial load, polls or section changes).
  function reconcile(section, rows) {
    if (closed || !valid()) return
    stage = section
    if (!initialized) {
      initialized = true
      for (const entry of journal.list()) pending.set(entry.id,entry)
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
      if (entry.conflicted || (remote !== entry.base && remote !== entry.sent)) {
        // Keep the server choice visible and require a conscious replacement.
        entry.conflicted = true
        entry.base = remote
        journal.put(entry)
        errors.set(entry.id,conflict)
        continue
      }
      entry.base = remote
      row.selected_option_id = entry.option
      errors.delete(entry.id)
    }
    pump()
  }
  return {
    choose,
    reconcile,
    count:()=>pending.size,
    hasDrafts:()=>pending.size>0 || journal.list().length>0,
    reset() {
      pending.clear()
      errors.clear()
      stage=null
      initialized=false
    },
    close(){ closed=true }
  }
}
