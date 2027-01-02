import { tab } from './storage.js'

const ttl=10*60*1000
function randomKey(){
  const bytes=crypto.getRandomValues(new Uint8Array(32))
  return Array.from(bytes,b=>b.toString(16).padStart(2,'0')).join('')
}

export function createClaims(scope,store=tab,generate=randomKey) {
  const keyFor=target=>'sakura.claim.'+scope()+':'+target
  const pending=target=>!!store.read(keyFor(target))
  async function run(target,send,{fresh=false,resume}={}) {
    const key=keyFor(target)
    const saved=!fresh && store.read(key)
    if (!saved && resume==='recover') throw new Error('上次接管已过期，请重新接管')
    const operation=saved || {claim:generate(),resume}
    if (!saved) store.put(key,operation,ttl)
    function finish(){
      const current=store.get(key)
      if(current?.value?.claim===operation.claim) store.remove(key,current)
    }
    try {
      const result=await send(operation.claim,resume==='recover' ? resume : operation.resume)
      finish()
      return result
    } catch(e) {
      if (e.status>=400 && e.status<500 && ![408,429].includes(e.status)) finish()
      throw e
    }
  }
  return {pending,run}
}
