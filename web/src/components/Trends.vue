<script setup>
import { useRequestScope } from '../composables/useRequestScope.js'
const reads = useRequestScope()
import { ref, watch,computed } from 'vue'
import { api } from '../api/client.js'
import { percent } from '../utils/domain.js'
import PageState from './PageState.vue'
const props=defineProps({filters:Object})
const days=ref(30), rows=ref([]),loading=ref(true),error=ref(''),focus=ref(null)
const max=computed(()=>Math.max(1,...rows.value.map(r=>r.answered)))
let seq=0
async function load(){
  const n=++seq
  loading.value=true;error.value=''
  try{
    const data=await api.daily({...props.filters,days:days.value},reads.replace())
    if(n===seq){rows.value=data;focus.value=data.at(-1)}
  }catch(e){if(n===seq)error.value=e.message}finally{if(n===seq)loading.value=false}
}
watch([days,()=>props.filters],load,{immediate:true})
</script>
<template>
  <section class="panel">
    <div class="section-heading"><h2>答题日历</h2><select v-model.number="days" aria-label="统计区间"><option v-for="n in [7,30,90]" :key="n" :value="n">近 {{n}} 天</option></select></div>
    <PageState :loading="loading" :error="error" @retry="load">
      <p class="muted">上海时间 · 已答题 {{rows.filter(r=>r.answered).length}} 天 · 颜色越深，答题越多</p>
      <div class="series" role="group" aria-label="每日答题量与正确率">
        <button v-for="r in rows" :key="r.day" :title="r.day+' · '+r.answered+' 题 · '+percent(r.correct,r.total)"
          :aria-label="r.day+' · '+r.answered+' 题 · '+percent(r.correct,r.total)" :aria-pressed="r===focus"
          @focus="focus=r" @click="focus=r" @mouseenter="focus=r">
          <i :style="{height:(100*r.answered/max)+'%'}"/>
          <b v-if="r.total" :style="{bottom:(100*r.correct/r.total)+'%'}"/>
        </button>
      </div>
      <div class="legend"><small>{{rows[0]?.day}}</small><small>▮ 已答题数　<span>● 正确率</span></small><small>{{rows.at(-1)?.day}}</small></div>
      <div class="calendar">
        <button v-for="r in rows" :key="r.day" :aria-pressed="focus===r" :aria-label="r.day+'，已答 '+r.answered+' 题'"
          :style="{'--tone':r.answered?Math.round(25+75*r.answered/max)+'%':'0%'}"
          @click="focus=r" @focus="focus=r" @mouseenter="focus=r">{{r.day.slice(-2)}}</button>
      </div>
      <p v-if="focus" aria-live="polite">{{focus.day}}　已答 {{focus.answered}} 题 · 正确 {{focus.correct}} 题 · 正确率 {{percent(focus.correct,focus.total)}}</p>
    </PageState>
  </section>
</template>
<style scoped>
.series{display:flex;height:105px;gap:1px;background:linear-gradient(transparent 49%,#edf1ed 50%,transparent 51%);border-bottom:1px solid var(--line)}
.series button{position:relative;flex:1;min-width:0;border:0;background:none;padding:0}
.series button[aria-pressed=true]{background:#f2f5ee}
.series i,.series b{position:absolute;bottom:0;left:50%;transform:translateX(-50%);width:min(80%,32px);background:#79ad8b;border-radius:3px 3px 0 0}
.series b{width:6px;height:6px;background:#ad611b;border-radius:50%;transform:translate(-50%,50%)}
.legend{display:flex;flex-wrap:wrap;justify-content:space-between;margin-top:6px}
.legend span{color:#985018}
select{width:auto}
.calendar{display:grid;grid-template-columns:repeat(15,1fr);gap:5px;margin:15px 0}
button{padding:6px 0;border-radius:5px;color:var(--ink);background:color-mix(in srgb,#93c6a4 var(--tone),#f2f4ef);font-size:13px}
button[aria-pressed=true]{border-color:var(--green)}
@media(max-width:720px){.calendar{grid-template-columns:repeat(7,1fr)}}
</style>
