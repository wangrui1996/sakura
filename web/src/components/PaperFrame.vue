<script setup>
import { inject, onBeforeUnmount, onMounted, ref } from 'vue'
import NavIcon from './NavIcon.vue'
const props=defineProps({title:String, subtitle:String, collapsible:Boolean})
const compact=ref(false)
const expandedHeight=ref(0)
let lastY=0
function trackScroll(){
  const y=Math.max(0,window.scrollY)
  if(y<64 || y<lastY-16) compact.value=false
  else if(!compact.value && y>150 && y>lastY+16 && !bar.value.querySelector('input:focus,select:focus,:focus-visible')){
    // 保持文档高度，避免浏览器滚动锚定反向触发工具栏展开。
    expandedHeight.value=bar.value.getBoundingClientRect().height
    compact.value=true
  }
  if(Math.abs(y-lastY)>16 || !y) lastY=y
}
const layout=inject('examLayout')
const bar=ref(null), height=ref(0)
let observer
onMounted(()=>{
  layout.enter(true)
  if(props.collapsible) window.addEventListener("scroll",trackScroll,{passive:true})
  let width=bar.value.offsetWidth
  const measure=()=>{
    const currentWidth=bar.value.offsetWidth
    if(currentWidth!==width) compact.value=false
    width=currentWidth
    height.value=bar.value.offsetHeight
  }
  observer=new ResizeObserver(measure)
  observer.observe(bar.value)
  measure()
})
onBeforeUnmount(()=>{
  window.removeEventListener("scroll",trackScroll)
  observer?.disconnect()
  layout.enter(false)
})
</script>
<template>
  <div class="paper-frame" :style="{'--exam-height':height+'px'}">
    <div class="bar-space" :style="{minHeight:compact ? expandedHeight+'px' : undefined}">
      <header ref="bar" class="exam-bar" :class="{compact, study:collapsible}">
        <div class="identity">
          <button class="secondary" aria-label="切换导航" @click="layout.toggle"><NavIcon name="menu"/></button>
          <div class="label"><strong :title="title">{{title}}</strong><small>{{subtitle}}</small></div>
        </div>
        <slot v-if="compact" name="compact"/>
        <button v-if="compact" class="secondary" aria-label="展开工具栏" @click="compact=false"><NavIcon name="down"/></button>
        <slot v-else name="controls"/>
        <slot name="notice"/>
      </header>
    </div>
    <slot/>
  </div>
</template>
<style scoped>
.paper-frame{min-width:0}
.exam-bar,.identity{display:flex;align-items:center;gap:12px}
/* 收起后，透明的占位区不拦截下方知识点的点击与滑动。 */
.bar-space{position:sticky;top:0;z-index:8;margin-bottom:10px;pointer-events:none;overflow-anchor:none}
.exam-bar{pointer-events:auto;flex-wrap:wrap;background:white;padding:12px 16px;border-bottom:1px solid var(--line);box-shadow:0 4px 12px #25372d09}
.identity{flex:1;min-width:0;overflow-wrap:anywhere}
.identity small,.exam-bar :deep(.time small){display:block;font-size:12px;color:var(--muted)}
.exam-bar :deep(.time){color:var(--paper-time,var(--green));font-weight:700;font-variant-numeric:tabular-nums;white-space:nowrap}
@media(max-width:680px){
  .exam-bar{padding:8px;gap:6px;font-size:14px;justify-content:space-between}
  .identity{flex:0 0 100%}
  .exam-bar :deep(button){padding:7px 10px}
}
.study{gap:8px}
.study .label{min-width:0}
.study strong{display:block;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
.study.compact{padding-block:5px}
.study.compact .identity{flex:1}
.study button{padding:7px 11px}
@media(max-width:700px){
  .study{gap:4px 6px;padding:6px 8px;font-size:14px;justify-content:space-between}
  .study .identity{flex:0 0 100%;gap:9px}
  .study :deep(.button),.study :deep(button){padding:6px 9px}
}
</style>
