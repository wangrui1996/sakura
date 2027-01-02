// Prefix offsets are rebuilt only when heights or membership change.
export function offsetsFor(keys, heights, estimate) {
  const offsets = new Float64Array(keys.length + 1)
  for (let i = 0; i < keys.length; i++) offsets[i+1] = offsets[i] + (heights.get(keys[i]) || estimate)
  return offsets
}

export function rowAt(offsets, y) {
  let lo = 0, hi = offsets.length - 1
  while (lo < hi) {
    const mid = (lo + hi) >>> 1
    if (offsets[mid + 1] <= y) lo = mid + 1
    else hi = mid
  }
  return lo
}

// Keep roughly half a screen outside the mobile viewport. Small lists and
// wide layouts retain the original rendering behaviour.
export function listBuffer(width, height, estimate) {
  return width <= 680 ? Math.max(3, Math.min(8, Math.ceil(height / (2 * estimate)))) : 10
}

export function rangeFor(offsets, y, height, buffer = 10) {
  const length = offsets.length - 1
  if (length <= Math.min(40, 4 * buffer)) return { start:0, end:length, before:0, after:0 }
  const start = Math.max(0, rowAt(offsets, y) - buffer)
  const end = Math.min(length, rowAt(offsets, y + height) + buffer + 1)
  return { start, end, before:offsets[start], after:offsets[length] - offsets[end] }
}
