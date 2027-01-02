import { learningSkills as skills } from '../utils/learning.js'
import { updateUnitProgress } from '../utils/progress.js'

import { api } from '../api/client.js'
import { createResources } from '../core/resource/useResource.js'
import { adjustLearning, setRecent } from './dashboard.js'

const catalogs = new Map()

function catalog(level, personal) {
  const key=(personal?'user:':'public:')+level
  if (!catalogs.has(key)) {
    const load = personal ? api.learningProgress : api.learningUnits
    const sections = Object.fromEntries(skills.map(skill => [skill,
      ['单元目录', [], rows => rows.filter(row => row.skill === skill)]]))
    catalogs.set(key, createResources(sections, (keys, signal) =>
      load(keys.length === 1 ? {level, skill: keys[0]} : {level}, signal)))
  }
  return catalogs.get(key)
}

export function preloadCatalogs(level, personal, signal) {
  return catalog(level, personal).refresh(skills, false, signal)
}

// An explicit navigation may arrive before the home idle queue exists.
// createResources reuses a running combined read or an unexpired section.
export function prepareCatalog(level, personal, skill) {
  return catalog(level, personal).refresh([skill], false, AbortSignal.timeout(15000))
}

export function useLearningCatalog(level, skill, personal) {
  return catalog(level, personal).use([skill])[skill]
}

export function resetCatalogs() {
  for (const catalog of catalogs.values()) catalog.dispose()
  catalogs.clear()
}

export function invalidatePractice(level,skill) {
  if (level) return catalogs.get('user:'+level)?.invalidate(skill?[skill]:undefined)
  for (const catalog of catalogs.values()) catalog.invalidate()
}

function changeUnit(skill, row, change) {
  catalogs.get('user:'+row.level)?.update(skill, units =>
    units.map(unit => unit.id === row.unit_id ? change(unit) : unit))
}

export function applyProgress(skill, row, saved, targetLevel) {
  const learned = Number(saved.is_learned) - Number(!!row.is_learned)
  const favorite = Number(saved.is_favorite) - Number(!!row.is_favorite)
  let completed
  changeUnit(skill, row, unit => {
    const next = updateUnitProgress(unit, learned, favorite)
    completed = Number(next.is_completed) - Number(!!unit.is_completed)
    return next
  })
  if (row.level === targetLevel) adjustLearning(skill, learned, favorite, completed)
}

export function applyPosition(skill, row, targetLevel, viewed_seq) {
  const viewed_at = new Date().toISOString()
  changeUnit(skill, row, unit => ({ ...unit, viewed_at, viewed_seq, localPosition:true, last_item_id: row.id }))
  if (row.level === targetLevel) setRecent(skill, row, viewed_at)
}
