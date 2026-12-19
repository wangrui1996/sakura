import { ref } from 'vue'
export const message=ref(''), promptText=ref('')
let timer, resolve
export function toast(text){
  clearTimeout(timer)
  message.value=text
  timer=setTimeout(()=>{message.value=''},2400)
}
export function ask(text){
  if(resolve)return Promise.resolve(false)
  promptText.value=text
  return new Promise(done=>{resolve=done})
}
export function answer(ok){
  resolve?.(ok)
  resolve=null
  promptText.value=''
}
