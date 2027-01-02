// A unit header + list costs both background slots. Foreground requests
// never enter this queue. Dynamic imports cannot be aborted once started.
export function allowed(browser) {
  const link = browser.navigator.connection
  return browser.navigator.onLine !== false && !link?.saveData && !['slow-2g','2g'].includes(link?.effectiveType)
}

export function createScheduler(browser) {
  const waiting = new Map(), running = new Map()
  let cancel, used = 0, limit = 2, navigating = false
  function pump() {
    if (navigating || cancel || !waiting.size || used >= limit || browser.document.hidden || !allowed(browser)) return
    const run = () => {
      cancel = null
      if (navigating || browser.document.hidden || !allowed(browser)) return
      for (const [key, job] of waiting) {
        if (job.cost + used > limit) break
        waiting.delete(key)
        const controller = new AbortController()
        used += job.cost
        running.set(key, { ...job, controller })
        Promise.resolve().then(() => {
          if (!controller.signal.aborted) return job.load(controller.signal)
        }).catch(() => {}).finally(() => {
          if (running.get(key)?.controller === controller) running.delete(key)
          used -= job.cost
          pump()
        })
      }
    }
    if (browser.requestIdleCallback) {
      const id = browser.requestIdleCallback(run)
      cancel = () => browser.cancelIdleCallback(id)
    } else {
      const id = browser.setTimeout(run, 150)
      cancel = () => browser.clearTimeout(id)
    }
  }
  function add(key, load, keep, cost = 1) {
    if (running.has(key)) return
    waiting.set(key, { load, keep, cost })
    pump()
  }
  function remove(key) {
    waiting.delete(key)
    running.get(key)?.controller.abort()
    running.delete(key)
  }
  // Stop competing idle work while the router is still fetching the next view.
  // Retain reads that the destination can adopt, even when both slots are busy.
  function begin(to) {
    navigating = true
    reset(to)
  }
  function navigate(to) {
    navigating = false
    reset(to)
  }
  function reset(to) {
    cancel?.()
    cancel = null
    limit = 2
    waiting.clear()
    for (const [key, job] of running) {
      if (!to || !job.keep?.(to)) remove(key)
    }
  }
  function prioritize(keys) {
    const remaining = [...waiting].filter(([key])=>!keys.includes(key))
    for (const [key] of remaining) waiting.delete(key)
    for (const [key,job] of remaining) waiting.set(key,job)
    pump()
  }
  function budget(value) {
    limit=value
    pump()
  }
  return { add, remove, begin, navigate, resume:pump, prioritize, budget }
}
