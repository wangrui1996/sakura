import { backgroundRead } from '../../api/requestPolicy.js'

export const ttl={normal:60000,site:600000,types:1800000}

// Shared transport lifetime for a single resource or a group of related fields.
export function flight(background) {
  const controller=new AbortController()
  const signals=[controller.signal,AbortSignal.timeout(15000)]
  if (background) signals.push(background)
  const signal=AbortSignal.any(signals)
  return {controller,signal:background ? backgroundRead(signal) : signal,background}
}

export function createResource(load,{lifetime=ttl.normal,now=Date.now}={}) {
  let value,ready=false,expires=0,current,disposed=false
  function cancel(){
    current?.controller.abort()
    current=undefined
  }
  function set(data){
    cancel()
    ready=true
    value=data
    expires=now()+lifetime
    return data
  }
  function clear(){
    cancel()
    ready=false
    expires=0
    value=undefined
  }
  function read(background,force=false){
    if(disposed) return Promise.reject(new DOMException('资源已释放','AbortError'))
    if(current && !current.signal.aborted) {
      const task=current
      if(task.background && !background) return task.promise.catch(error=>{
        if(task.controller.signal.aborted || disposed) throw error
        return read()
      })
      return task.promise
    }
    if(!force && ready && expires>now()) return Promise.resolve(value)
    const task=current=flight(background)
    task.promise=(async()=>{
      const data=await load(task.signal)
      task.signal.throwIfAborted()
      if(task!==current) throw new DOMException('请求已失效','AbortError')
      value=data
      ready=true
      expires=now()+lifetime
      return data
    })().finally(()=>{if(current===task) current=undefined})
    return task.promise
  }
  return {load:read,refresh:()=>read(undefined,true),set,clear,cancel,
    invalidate(){cancel();expires=0},
    dispose(){clear();disposed=true},
    get data(){return value},get ready(){return ready},get expired(){return expires<=now()},
    get pending(){return !!current}}
}
