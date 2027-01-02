import { overlayRows, overlayLearning, pendingLearningIds, adjustTotals } from './mutations.js'
import { backgroundRead } from '../api/transport.js'
import { reactive, shallowReactive } from 'vue'

// A single active unit. Rows are shared by the list and detail views.
// Supplementary content never owns progress fields or full practice questions.
export function createLearningSession(api, batchGraceMs = 65) {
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
      promise: Promise.resolve({unit, items: session.rows})
    }
  }
  function readUnit(id, signal) {
    return api.learningUnitPage(id, signal)
  }
  function prepare(id, signal) {
    if (prepared?.id === id && prepared.expires > Date.now()) return prepared.promise
    dropPrepared()
    const controller = new AbortController()
    const entry = { id, controller, expires: Date.now() + 60000 }
    prepared = entry
    const sources = [controller.signal, AbortSignal.timeout(15000)]
    if (signal) sources.push(signal)
    const combined = AbortSignal.any(sources)
    entry.promise = readUnit(id, signal ? backgroundRead(combined) : combined).catch(error => {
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
    collection?.controller.abort()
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
    if (session.summary) overlayLearning(rows,session.skill,session.level,session.summary)
    else overlayRows(rows,session.skill)
    session.rows = reactive(rows)
    session.index = new Map(session.rows.map(row => [row.id, row]))
  }
  function open(id) {
    const session = select(id)
    if (!session.ready) {
      const { signal } = session.controller
      session.ready = acquire(id, signal)
        .then(({unit, items: rows}) => {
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
    session.batch = api.unitDetails(session.id, backgroundRead(AbortSignal.any(signals))).then(rows => {
      if (current !== session) return
      for (const row of rows) {
        if (!session.index.has(row.id)) continue
        if (!session.details.has(row.id)) session.details.set(row.id, row)
        session.pending.get(row.id)?.controller.abort()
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
    seed(session, [row])
    session.direct = true
    return session
  }
  async function readDetail(session, id, controller) {
    // A slow bulk read must never hold up the selected word indefinitely.
    if (session.batch) {
      let timer
      const grace = new Promise(resolve => { timer = setTimeout(resolve, batchGraceMs) })
      try { await Promise.race([session.batch, grace]) }
      finally { clearTimeout(timer) }
    }
    if (current !== session || session.details.has(id)) return
    const signal = AbortSignal.any([controller.signal, session.controller.signal, AbortSignal.timeout(15000)])
    try {
      const row = await api.itemDetail(session.skill, id, signal)
      if (current !== session || session.details.has(id)) return
      if (row.unit_id !== session.id || row.id !== id) throw new Error('教材已更新，请重新进入单元')
      session.details.set(id, { id, content:row.content, question_count:row.question_count })
    } catch (error) {
      if (current === session && !session.details.has(id)) throw error
    }
  }
  function supplement(session, id) {
    if (session.details.has(id)) return Promise.resolve()
    if (!session.pending.has(id)) {
      const controller = new AbortController()
      const promise = readDetail(session, id, controller).finally(() => session.pending.delete(id))
      session.pending.set(id, { controller, promise })
    }
    return session.pending.get(id).promise
  }
  function fromDirect(row) {
    const session = select(row.unit_id)
    session.skill = row.skill
    seed(session, [row])
    session.direct = true
    session.details.set(row.id, { id: row.id, content: row.content, question_count: row.question_count })
    return session
  }
  // Keep only the current subset. The server returns totals for the entire level.
  async function collectionFor(skill, level, state) {
    if (collection?.index && collection.skill === skill && collection.level === level &&
        collection.state === state && !collection.dirty) return collection
    clear()
    const entry = { skill, level, state, controller:new AbortController() }
    collection = entry
    const query={level,state,summary:state ? 1 : undefined}
    if (state && state!=='all') {
      const ids=pendingLearningIds(skill,level)
      if (ids.length) query.pending=ids.join(',')
    }
    const data=await api.myLearningItems(skill,query,entry.controller.signal)
    entry.controller.signal.throwIfAborted()
    if (state) entry.summary=reactive(data.summary)
    seed(entry,state ? data.items : data)
    return entry
  }
  async function collect(skill, level) {
    return (await collectionFor(skill, level)).rows
  }
  function progressTarget(skill, id) {
    const source = [current, collection].find(s => s?.skill === skill && s.index?.has(id))
    const row = source?.index.get(id)
    return patch => {
      const group = collection
      if (group?.skill === skill && row && group.level === row.level) {
        if (group.summary) {
          adjustTotals(group.summary,group.index.get(id) || row,patch)
          if (!group.index.has(id)) group.dirty = true
        } else group.dirty = true
      }
      for (const target of [source, current, group]) {
        const existing = target?.skill === skill && target.index?.get(id)
        if (existing) Object.assign(existing, patch)
      }
    }
  }
  function invalidateItem({kind,id,field,value,level}) {
    if (collection?.skill===kind && collection.level===level) collection.dirty=true
    if (current?.skill===kind && current.index.get(id)?.level===level) progressTarget(kind,id)({[field]:value})
    if (prepared) dropPrepared()
  }
  function loaded(id) {
    return current?.id === id && current.unit ? current : undefined
  }
  return { invalidateItem, clear, park, prepare, dropPrepared, loaded, open, prefetch, find, supplement, fromDirect, collect, collectionFor, progressTarget }
}
