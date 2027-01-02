import { createResource } from '../core/resource/resource.js'
import { reactive } from 'vue'
import { request } from '../api/client.js'

const unavailable = () => ({
  membership: {},
  member: false,
  audio: false,
  analysis: false,
  statistics: false,
  history_days: 0,
  unavailable: true,
})
export const access=reactive({...unavailable(),status:'unknown'})
const permissions=createResource(signal=>request('/access',{signal,policy:'probe'}))
let generation=0, nextCheck=0

function display(value,status) {
  Object.assign(access,unavailable(),value || {},{unavailable:!value,status})
}

export function setAccess(value) {
  generation++
  nextCheck=0
  if(value) permissions.set(value)
  else permissions.clear()
  display(value,value?'ready':'unknown')
}

// A stale snapshot is for presentation only. The server authorizes each operation.
export async function refreshAccess(force=true) {
  if(!force && (!permissions.expired || Date.now()<nextCheck)) return
  if(force && permissions.pending){
    generation++
    permissions.invalidate()
  }
  const stamp=generation
  access.status='refreshing'
  try {
    const value=await (force?permissions.refresh():permissions.load())
    if(stamp===generation) {
      nextCheck=0
      display(value,'ready')
    }
  } catch(error) {
    if(stamp!==generation) return
    if(error.status===401 || error.status===403) permissions.clear()
    nextCheck=Date.now()+5000
    display(permissions.data,permissions.ready?'stale':'unavailable')
  }
}
