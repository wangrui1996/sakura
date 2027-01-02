import { onScopeDispose } from 'vue'
import { crossTab } from '../utils/crossTab.js'

const listeners = new Set(), pending = new Map(), deferred = new Map()
let channel, identity
const key = e => [e.kind,e.id,e.field].join(':')
function dispatch(event) {
  for (const fn of listeners) fn(event)
}
export function observeChanges(fn) {
  listeners.add(fn)
  return ()=>listeners.delete(fn)
}
export function useChanges(fn) { onScopeDispose(observeChanges(fn)) }

export function connectChanges(user) {
  channel?.close()
  channel=null
  identity=user
  pending.clear()
  deferred.clear()
  if (user==null) return
  channel=crossTab('changes.'+user, event=>{
    if (user!==identity || !event?.kind) return
    if (document.hidden) deferred.set(key(event),event)
    else receive(event)
  })
}
function receive(event) {
  if (!pending.has(key(event))) dispatch({...event,remote:true})
}
export function flushChanges() {
  if (document.hidden) return
  for (const event of deferred.values()) receive(event)
  deferred.clear()
}
export function publishChange(event) {
  channel?.post(event)
}
export function previewChange(event,row) {
  pending.set(key(event),{...event,row})
}
export function finishChange(event,failed,detached) {
  pending.delete(key(event))
  if (!failed) publishChange(event)
  dispatch({...event,failed,detached})
}

// Never send row contents (especially question text) to other tabs.
export function overlayRows(rows,kind,level,field,include=false,skill='all') {
  const idKey=kind==='question'?'question_id':'id'
  for (const edit of pending.values()) {
    if (edit.kind!==kind || (level && level!==edit.level)) continue
    if (kind==='question' && skill!=='all' && skill!==edit.row.skill) continue
    const i=rows.findIndex(row=>row[idKey]===edit.id)
    if (field===edit.field && !edit.value && i>=0) rows.splice(i,1)
    else if (i>=0) rows[i][edit.field]=edit.value
    else if (field===edit.field && edit.value && include) rows.unshift({...edit.row,[field]:true})
  }
  return rows
}

export function pendingLearningIds(skill,level) {
  const ids=new Set()
  for (const edit of pending.values()) {
    if (edit.kind===skill && edit.level===level) ids.add(edit.id)
  }
  return [...ids]
}

export function adjustTotals(summary,row,patch) {
  for (const name of ['learned','favorite']) {
    const field='is_'+name
    if (patch[field]==null) continue
    const next=summary[name]+Number(!!patch[field])-Number(!!row[field])
    summary[name]=Math.max(0,Math.min(summary.total,next))
  }
}

// The server includes pending rows even outside the selected subset. Its flags
// and the totals come from the same SQL snapshot, including committed writes.
export function overlayLearning(rows,skill,level,summary) {
  const edits=[...pending.values()].filter(e=>e.kind===skill && e.level===level)
  if (!edits.length) return
  const index=new Map(rows.map(row=>[row.id,row]))
  for (const edit of edits) {
    const row=index.get(edit.id)
    if (!row) continue
    adjustTotals(summary,row,{[edit.field]:edit.value})
    row[edit.field]=edit.value
  }
}

// Apply pending edits on each page. Only the first page may receive additions.
export function overlayFavorites(rows, state, section, level, selected, search) {
  const questions = section === 'questions'
  const key = questions ? 'question_id' : 'id'
  const include = !state.pages && !search.trim() && (questions || selected === 'all' || selected === section)
  const before = new Map(rows.map(row => [row[key], row.skill]))
  overlayRows(rows, questions ? 'question' : section, level,
    questions ? 'favorite' : 'is_favorite', include, selected)
  function adjust(skill, delta) {
    state.total = Math.max(0, state.total + delta)
    if (questions && skill) state.counts[skill] = Math.max(0, (state.counts[skill] || 0) + delta)
  }
  for (const row of rows) {
    if (!before.delete(row[key])) adjust(row.skill, 1)
  }
  for (const skill of before.values()) adjust(skill, -1)
}
