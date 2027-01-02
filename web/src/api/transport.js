import { transient } from './retryPolicy.js'
export { backgroundRead,requestPolicy } from './requestPolicy.js'
export class ApiError extends Error {
  constructor(message, status = 0, kind = 'http') {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.kind = kind
  }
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
        let code,retryable,invalidIndices
        try {
          const body = await response.json()
          message = body.error || message
          code = body.code
          retryable = body.retryable
          invalidIndices=body.invalid_indices
        } catch {}
        const delay=response.headers.get('Retry-After')
        const retryAt=delay && (/^\d+$/.test(delay) ? Date.now()+Number(delay)*1000 : Date.parse(delay))
        throw Object.assign(new ApiError(message,response.status),{code,retryAt,retryable,invalidIndices})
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
      if (n >= policy.retries || failure.retryAt>Date.now() || !transient(failure) || !valid()) throw failure
    }
  }
}
