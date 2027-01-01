import { onBeforeUnmount, onMounted } from 'vue'

// Intersection callbacks maintain a small working set. A binary search handles
// large jumps before the next callback, without measuring every mounted node.
export function visibleRange(nodes, visible, top, bottom) {
  if (!nodes.length) return []
  const entries=[]
  for (const el of visible) {
    if (!el.isConnected) continue
    const rect=el.getBoundingClientRect()
    if (rect.bottom>top && rect.top<bottom) entries.push({el,rect})
  }
  if (entries.length) return entries.sort((a,b)=>a.rect.top-b.rect.top)
  let lo=0, hi=nodes.length
  while(lo<hi) {
    const mid=(lo+hi)>>>1
    if(nodes[mid].getBoundingClientRect().bottom<=top) lo=mid+1
    else hi=mid
  }
  for(let i=lo;i<nodes.length;i++) {
    const rect=nodes[i].getBoundingClientRect()
    if(rect.top>=bottom) break
    entries.push({el:nodes[i],rect})
  }
  return entries
}

export function useVisibleItems(list,schedule) {
  const visible=new Set()
  let observer, changes
  onMounted(()=>{
    if (!list.value || !window.IntersectionObserver) return
    observer=new IntersectionObserver(entries=>{
      for(const entry of entries) {
        if(entry.isIntersecting)visible.add(entry.target)
        else visible.delete(entry.target)
      }
      schedule()
    },{rootMargin:'180px 0px'})
    changes=new MutationObserver(records=>{
      for(const record of records) {
        for(const el of record.removedNodes) if(el.nodeType===1) {
          observer.unobserve(el)
          visible.delete(el)
        }
        for(const el of record.addedNodes) if(el.nodeType===1)observer.observe(el)
      }
      schedule()
    })
    changes.observe(list.value,{childList:true})
    for(const el of list.value.children)observer.observe(el)
  })
  onBeforeUnmount(()=>{observer?.disconnect();changes?.disconnect();visible.clear()})
  return (top,bottom)=>visibleRange(list.value.children,visible,top,bottom)
}
