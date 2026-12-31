import { reactive, shallowReactive } from 'vue'

// A single active unit. Rows are shared by the list and detail views.
// Supplementary content never owns progress fields or full practice questions.
export function createLearningSession(api) {
  let current, collection, prepared
  function discard() {
    current?.controller.abort()
    current = undefined
  }
  function dropPrepared() {
    prepared?.controller.abort()
    prepared = undefined
  }
  // Reuse the last list when returning to its parent. Keep at most one
  // candidate and cancel any unfinished detail work.
  function park() {
    const session = current
    clear()
    if (!session?.unit || session.expires <= Date.now()) return
    const unit = { ...session.unit, last_item_id: session.last ?? session.unit.last_item_id }
    prepared = {
      id: session.id, controller: new AbortController(), expires: session.expires,
      promise: Promise.resolve([unit, session.rows])
    }
  }
  function readUnit(id, signal) {
    return Promise.all([api.learningUnit(id, signal), api.learningItems(id, {}, signal)])
  }
  function prepare(id, signal) {
    if (prepared?.id === id && prepared.expires > Date.now()) return prepared.promise
    dropPrepared()
    const controller = new AbortController()
    const entry = { id, controller, expires: Date.now() + 60000 }
    prepared = entry
    const combined = AbortSignal.any([controller.signal, signal, AbortSignal.timeout(15000)])
    entry.promise = readUnit(id, combined).catch(error => {
      controller.abort()
      if (prepared === entry) prepared = undefined
      throw error
    })
    return entry.promise
  }
  function acquire(id, signal) {
    if (prepared?.id !== id || prepared.expires <= Date.now()) {
      dropPrepared()
      return readUnit(id, signal)
    }
    const entry = prepared
    prepared = undefined
    const cancel = () => entry.controller.abort()
    signal.addEventListener('abort', cancel, { once: true })
    return entry.promise.catch(error => {
      if (signal.aborted) throw error
      return readUnit(id, signal)
    }).finally(() => signal.removeEventListener('abort', cancel))
  }
  function clear() {
    dropPrepared()
    discard()
    collection = undefined
  }
  function select(id) {
    if (current?.id === id) return current
    discard()
    current = shallowReactive({
      id, controller: new AbortController(), details: shallowReactive(new Map()),
      pending: new Map(), index: new Map(), rows: reactive([])
    })
    return current
  }
  function seed(session, rows) {
    const initial = session.direct && session.rows[0]
    if (initial) rows = rows.map(row => row.id === initial.id ? initial : row)
    session.rows = reactive(rows)
    session.index = new Map(session.rows.map(row => [row.id, row]))
  }
  function open(id) {
    const session = select(id)
    if (!session.ready) {
      const { signal } = session.controller
      session.ready = acquire(id, signal)
        .then(([unit, rows]) => {
          session.expires = Date.now() + 60000
          session.unit = unit
          session.skill = unit.skill
          seed(session, rows)
          session.direct = false
          return session
        }).catch(error => {
          session.ready = null
          throw error
        })
    }
    return session.ready
  }
  function prefetch(session, signal) {
    if (current !== session || session.batch || !session.rows.length) return
    const signals = [session.controller.signal, AbortSignal.timeout(15000)]
    if (signal) signals.push(signal)
    session.batch = api.unitDetails(session.id, AbortSignal.any(signals)).then(rows => {
      if (current !== session) return
      for (const row of rows) {
        if (session.index.has(row.id)) session.details.set(row.id, row)
      }
    }).catch(() => {
      // Fall back to single reads. Do not retry the entire unit on every click.
    })
    return session.batch
  }
  function find(skill, id) {
    if (current?.skill === skill && current.index.has(id)) return current
    if (!collection?.index || collection.skill !== skill) return
    const row = collection.index.get(id)
    if (!row) return
    const session = select(row.unit_id)
    session.skill = skill
    seed(session, collection.rows.filter(r => r.unit_id === row.unit_id))
    return session
  }
  function supplement(session, id) {
    if (session.details.has(id)) return Promise.resolve()
    if (!session.pending.has(id)) {
      const request = api.itemDetail(session.skill, id, session.controller.signal)
        .then(row => {
          if (current !== session) return
          if (row.unit_id !== session.id || row.id !== id) throw new Error('教材已更新，请重新进入单元')
          session.details.set(id, { id, content: row.content, question_count: row.question_count })
        }).finally(() => session.pending.delete(id))
      session.pending.set(id, request)
    }
    return session.pending.get(id)
  }
  function fromDirect(row) {
    const session = select(row.unit_id)
    session.skill = row.skill
    seed(session, [row])
    session.direct = true
    session.details.set(row.id, { id: row.id, content: row.content, question_count: row.question_count })
    return session
  }
  async function collect(skill, level) {
    if (collection?.index && collection.skill === skill && collection.level === level) return collection.rows
    clear()
    const entry = { skill, level }
    collection = entry
    const rows = await api.myLearningItems(skill, { level })
    seed(entry, rows)
    return entry.rows
  }
  function progressTarget(skill, id) {
    const rows = [current, collection].filter(s => s?.skill === skill)
      .map(s => s.index?.get(id)).filter(Boolean)
    return patch => {
      for (const row of rows) Object.assign(row, patch)
    }
  }
  function loaded(id) {
    return current?.id === id && current.unit ? current : undefined
  }
  return { clear, park, prepare, dropPrepared, loaded, open, prefetch, find, supplement, fromDirect, collect, progressTarget }
}
