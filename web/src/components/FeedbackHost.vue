<script setup>
import { ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { message, promptText, answer } from '../stores/feedback.js'
function scrollTop(){window.scrollTo(0,0)}
const box=ref(null), top=ref(false)
function measure(){top.value=scrollY>innerHeight*1.4}
onMounted(()=>window.addEventListener('scroll',measure,{passive:true}))
onBeforeUnmount(()=>window.removeEventListener('scroll',measure))
watch(promptText,text=>text?box.value.showModal():box.value.close(),{flush:'post'})
</script>
<template>
  <dialog ref="box" aria-labelledby="ask" @cancel.prevent="answer(false)">
    <h2 id="ask">请确认</h2><p>{{promptText}}</p>
    <footer><button class="secondary" autofocus @click="answer(false)">取消</button><button class="primary" @click="answer(true)">确认</button></footer>
  </dialog>
  <div role="status" class="toast" v-show="message">{{message}}</div>
  <button v-if="top" class="secondary top" aria-label="返回顶部" @click="scrollTop">↑</button>
</template>
<style scoped>
dialog{width:min(420px,92vw);border:1px solid var(--line);border-radius:14px;padding:24px;color:var(--ink)}
dialog::backdrop{background:#172b2359}
footer{display:flex;gap:12px;justify-content:flex-end;margin-top:20px}
.toast,.top{position:fixed;bottom:24px;z-index:12;box-shadow:0 4px 22px #10291f1c}
.toast{pointer-events:none;left:50%;transform:translateX(-50%);background:#234535;color:white;padding:9px 18px;border-radius:10px}
.top{right:16px;width:42px;height:42px;border-radius:50%;font-size:20px}
</style>
