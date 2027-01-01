export class ApiError extends Error {
  constructor(message, status = 0, kind = 'http') {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.kind = kind
  }
}

const backgroundSignals = new WeakSet()
export function backgroundRead(signal) {
  backgroundSignals.add(signal)
  return signal
}
export function requestPolicy(path, method, blob, signal) {
  if (signal && backgroundSignals.has(signal)) return { timeout:15000, retries:0 }
  if (blob) return { timeout:60000, retries:0 }
  if (method === 'GET') {
    if (path === '/auth/captcha') return { timeout:10000, retries:0 }
    return { timeout:path === '/bootstrap' ? 8000 : 10000, retries:1 }
  }
  let timeout = 15000
  if (path.endsWith('/answer')) timeout = 10000
  if (/^\/me\/(favorites|grammar|vocabulary)\//.test(path)) timeout = 8000
  if (/\/(submit|end)$/.test(path)) timeout = 20000
  return { timeout, retries:0 }
}

export function transient(error) {
  return ['network','timeout'].includes(error.kind) || [408,502,503,504].includes(error.status)
}

function pause(signal) {
  return new Promise((resolve,reject) => {
    const stop = () => { clearTimeout(timer); reject(signal.reason) }
    const timer = setTimeout(() => {
      signal.removeEventListener('abort',stop)
      resolve()
    },250)
    signal.addEventListener('abort',stop,{once:true})
    if (signal.aborted) stop()
  })
}

// The deadline covers body reads and retry backoff, not just response headers.
export async function transport(url, init, policy, blob, valid) {
  const deadline = AbortSignal.timeout(policy.timeout)
  const signal = init.signal ? AbortSignal.any([init.signal,deadline]) : deadline
  for (let n=0; ; n++) {
    try {
      if (n) await pause(signal)
      signal.throwIfAborted()
      if (!valid()) throw new DOMException('会话已变更','AbortError')
      const response = await fetch(url,{...init,signal})
      signal.throwIfAborted()
      if (!response.ok) {
        let message = '请求失败（HTTP '+response.status+'）'
        let code
        try {
          const body = await response.json()
          message = body.error || message
          code = body.code
        } catch {}
        throw Object.assign(new ApiError(message,response.status),{code})
      }
      const data = blob ? await response.blob() : await response.json()
      signal.throwIfAborted()
      return data
    } catch (error) {
      if (signal.aborted) {
        if (signal.reason?.name === 'TimeoutError') throw new ApiError('网络请求超时，请重试',0,'timeout')
        throw signal.reason
      }
      if (error.name === 'AbortError') throw error
      if (error instanceof SyntaxError) throw new ApiError('服务器返回的数据格式异常',0,'format')
      const failure = error instanceof ApiError ? error : new ApiError('无法连接服务器，请检查网络',0,'network')
      if (n >= policy.retries || !transient(failure) || !valid()) throw failure
    }
  }
}
