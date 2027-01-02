import { transient } from '../api/retryPolicy.js'

// One in-flight write per flag. Only the last caller publishes completion.
// A failed write may have reached the server, so a newer intent always retries.
export function createFlagQueue() {
  const jobs = new Map()
  return function toggle(key, initial, { apply, save, verify, target, valid = () => true }) {
    let job = jobs.get(key)
    if (!job) {
      job = { confirmed:!!initial, desired:!!initial, revision:0 }
      jobs.set(key,job)
    }
    const revision = ++job.revision
    job.desired = target ?? !job.desired
    job.apply = apply
    job.save = save
    apply(job.desired)
    if (!job.done) job.done = drain()
    return job.done.then(result => revision === job.revision ? result : undefined)

    async function drain() {
      try {
        while (valid()) {
          const value = job.desired, sent = job.revision
          try {
            let saved
            try { saved = await job.save(value) }
            catch (error) {
              if (!verify || !valid() || !transient(error)) throw error
              // On a lost response check the authoritative flag before repeating the write.
              saved = await verify(value)
              if (!valid()) return
              if (saved === undefined) {
                if (sent !== job.revision) continue
                saved = await job.save(value)
              }
            }
            if (!valid()) return
            job.confirmed = value
            if (job.desired === value) {
              job.apply(value, saved)
              return { value }
            }
          } catch (error) {
            if (!valid()) return
            if (sent !== job.revision) continue
            job.apply(job.confirmed)
            return { error }
          }
        }
      } finally {
        jobs.delete(key)
      }
    }
  }
}
