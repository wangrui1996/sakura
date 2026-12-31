import { reactive, shallowReactive } from 'vue'

// A single active unit. Rows are shared by the list and detail views.
// Supplementary content never owns progress fields or full practice questions.
export function createLearningSession(api) {
  let current, collection
  function discard() {
    current?.controller.abort()
    current = undefined
  }
  function clear() {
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
      session.ready = Promise.all([api.learningUnit(id, signal), api.learningItems(id, {}, signal)])
        .then(([unit, rows]) => {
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
  function prefetch(session) {
    if (current !== session || session.batch || !session.rows.length) return
    session.batch = api.unitDetails(session.id, session.controller.signal).then(rows => {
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
  return { clear, loaded, open, prefetch, find, supplement, fromDirect, collect, progressTarget }
}
