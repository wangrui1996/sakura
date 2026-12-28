import {onBeforeUnmount,ref,watch} from 'vue'

// 加载、出错和结束期间卸载哨兵。仍有可见按钮供手动翻页。
export function usePageTail(more){
  const tail=ref(null)
  if(typeof IntersectionObserver==="undefined")return tail
  const observer=new IntersectionObserver(entries=>{
    if(entries.some(e=>e.isIntersecting && e.target===tail.value))more()
  },{rootMargin:'600px 0px'})
  watch(tail,el=>{observer.disconnect();if(el)observer.observe(el)},{flush:'post'})
  onBeforeUnmount(()=>observer.disconnect())
  return tail
}
