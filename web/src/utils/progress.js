const clamp = (value, limit) => Math.max(0, Math.min(value, limit))

function totals(total, learned, favorite) {
  learned = clamp(learned, total)
  return {
    learned, favorite: clamp(favorite, total),
    completion_percent: total ? Math.round(10000 * learned / total) / 100 : 0
  }
}

export function updateProgress(row, learned, favorite, completed = 0) {
  return {
    ...row, ...totals(row.total, row.learned + learned, row.favorite + favorite),
    completed_unit_count: clamp(row.completed_unit_count + completed, row.unit_count)
  }
}

export function updateUnitProgress(unit, learned, favorite) {
  const next = totals(unit.item_count, unit.learned_count + learned, unit.favorite_count + favorite)
  return {
    ...unit, learned_count: next.learned, favorite_count: next.favorite,
    completion_percent: next.completion_percent,
    is_completed: unit.item_count > 0 && next.learned === unit.item_count
  }
}
