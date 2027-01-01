
import { api } from '../api/client.js'
import { createResources } from '../composables/useResource.js'
import { adjustLearning, setRecent } from './dashboard.js'

const catalogs = new Map()
const skills = ['vocabulary','grammar']

function catalog(level, personal) {
  if (!catalogs.has(level)) {
    const load = personal ? api.learningProgress : api.learningUnits
    const sections = Object.fromEntries(skills.map(skill => [skill,
      ['单元目录', [], rows => rows.filter(row => row.skill === skill)]]))
    catalogs.set(level, createResources(sections, (keys, signal) =>
      load(keys.length === 1 ? {level, skill: keys[0]} : {level}, signal)))
  }
  return catalogs.get(level)
}

export function preloadCatalogs(level, personal, signal) {
  return catalog(level, personal).refresh(skills, false, signal)
}

export function useLearningCatalog(level, skill, personal) {
  return catalog(level, personal).use([skill])[skill]
}

export function resetCatalogs() {
  for (const catalog of catalogs.values()) catalog.dispose()
  catalogs.clear()
}

export function invalidatePractice(level,skill) {
  if (level) return catalogs.get(level)?.invalidate([skill])
  for (const catalog of catalogs.values()) catalog.invalidate()
}

function changeUnit(skill, row, change) {
  catalogs.get(row.level)?.update(skill, units =>
    units.map(unit => unit.id === row.unit_id ? change(unit) : unit))
}

export function applyProgress(skill, row, saved, targetLevel) {
  const learned = Number(saved.is_learned) - Number(!!row.is_learned)
  const favorite = Number(saved.is_favorite) - Number(!!row.is_favorite)
  if (row.level === targetLevel) adjustLearning(skill, learned)
  changeUnit(skill, row, unit => {
    const count = delta => Math.max(0, Math.min(unit.item_count, delta))
    const learned_count = count(unit.learned_count + learned)
    return {
      ...unit, learned_count, favorite_count: count(unit.favorite_count + favorite),
      completion_percent: unit.item_count ? 100 * learned_count / unit.item_count : 0,
      is_completed: unit.item_count > 0 && learned_count === unit.item_count
    }
  })
}

export function applyPosition(skill, row, targetLevel) {
  const viewed_at = new Date().toISOString()
  changeUnit(skill, row, unit => ({ ...unit, viewed_at, last_item_id: row.id }))
  if (row.level === targetLevel) setRecent(skill, row, viewed_at)
}
