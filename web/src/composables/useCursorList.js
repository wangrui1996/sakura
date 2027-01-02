import { reactive, onScopeDispose } from 'vue'

// One independent request stream per section. A stale response cannot advance a new filter.
export function useCursorList(fetchPage, key='id', project){
  const empty=()=>({items:[],pages:0,total:0,counts:{},cursor:'',loading:false,error:''})
  const state=reactive(empty())
  let request, generation=0
  const seen=new Set()
  function reset(){
    generation++
    request?.abort()
    request=null
    seen.clear()
    Object.assign(state,empty())
  }
  function accept(page){
    if(!page)throw new Error('加载失败，请重试')
    if(!state.pages){
      state.total=page.total??0
      state.counts=page.counts??{}
    }
    project?.(page.items, state)
    for(const row of page.items){
      if(seen.has(row[key]))continue
      seen.add(row[key])
      state.items.push(row)
    }
    state.cursor=page.has_more?page.next_cursor:''
    state.pages++
  }
  async function next(){
    if(state.loading || (state.pages&&!state.cursor))return
    const controller=request=new AbortController()
    state.loading=true
    state.error=''
    try{
      const page=await fetchPage(state.cursor,controller.signal)
      if(!controller.signal.aborted)accept(page)
    }catch(e){if(!controller.signal.aborted)state.error=e.message}
    finally{if(request===controller)state.loading=false}
  }
  async function fill(depth){
    const current=generation
    while(current===generation && state.pages<depth && (!state.pages||state.cursor) && !state.error && !state.loading)await next()
  }
  function remove(row){
    const i=state.items.indexOf(row)
    if(i<0)return
    state.items.splice(i,1)
    state.total=Math.max(0,state.total-1)
    if(state.counts[row.skill])state.counts[row.skill]--
    if(!state.items.length && state.cursor)next()
  }
  onScopeDispose(reset)
  return Object.assign(state,{reset,accept,next,fill,remove})
}
