<script setup>
import { inject, onBeforeUnmount, onMounted, ref } from 'vue'
import NavIcon from './NavIcon.vue'
defineProps({title:String, subtitle:String})
const layout=inject('examLayout')
const bar=ref(null), height=ref(0)
let observer
onMounted(()=>{
  layout.enter(true)
  const measure=()=>{height.value=bar.value.offsetHeight}
  observer=new ResizeObserver(measure)
  observer.observe(bar.value)
  measure()
})
onBeforeUnmount(()=>{
  observer?.disconnect()
  layout.enter(false)
})
</script>
<template>
  <div class="paper-frame" :style="{'--exam-height':height+'px'}">
    <header ref="bar" class="exam-bar">
      <div class="identity">
        <button class="secondary" aria-label="切换导航" @click="layout.toggle"><NavIcon name="menu"/></button>
        <div><strong>{{title}}</strong><small>{{subtitle}}</small></div>
      </div>
      <slot name="controls"/>
    </header>
    <slot/>
  </div>
</template>
<style scoped>
.paper-frame{min-width:0}
.exam-bar,.identity{display:flex;align-items:center;gap:12px}
.exam-bar{position:sticky;top:0;z-index:8;flex-wrap:wrap;background:white;padding:12px 16px;border-bottom:1px solid var(--line);box-shadow:0 4px 12px #25372d09;margin-bottom:10px}
.identity{flex:1;min-width:0;overflow-wrap:anywhere}
.identity small,.exam-bar :deep(.time small){display:block;font-size:12px;color:var(--muted)}
.exam-bar :deep(.time){color:var(--paper-time,var(--green));font-weight:700;font-variant-numeric:tabular-nums;white-space:nowrap}
@media(max-width:680px){
  .exam-bar{padding:8px;gap:6px;font-size:14px;justify-content:space-between}
  .identity{flex:0 0 100%}
  .exam-bar :deep(button){padding:7px 10px}
}
</style>
