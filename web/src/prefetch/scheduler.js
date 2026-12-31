// A unit header + list costs both background slots. Foreground requests
// never enter this queue. Dynamic imports cannot be aborted once started.
export function allowed(browser) {
  const link = browser.navigator.connection
  return !link?.saveData && !['slow-2g','2g'].includes(link?.effectiveType)
}

export function createScheduler(browser) {
  const waiting = new Map(), running = new Map()
  let cancel, used = 0
  function pump() {
    if (cancel || !waiting.size || used >= 2 || browser.document.hidden || !allowed(browser)) return
    const run = () => {
      cancel = null
      if (browser.document.hidden || !allowed(browser)) return
      for (const [key, job] of waiting) {
        if (job.cost + used > 2) break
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
    if (!allowed(browser) || running.has(key)) return
    waiting.set(key, { load, keep, cost })
    pump()
  }
  function remove(key) {
    waiting.delete(key)
    running.get(key)?.controller.abort()
    running.delete(key)
  }
  function navigate(to) {
    cancel?.()
    cancel = null
    waiting.clear()
    for (const [key, job] of running) {
      if (!to || !job.keep?.(to)) remove(key)
    }
  }
  return { add, remove, navigate, resume: pump }
}
