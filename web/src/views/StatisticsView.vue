<script setup>
import { useRequestScope } from '../composables/useRequestScope.js'
const reads = useRequestScope()
import { access } from '../stores/access.js'
import BenefitHint from '../components/BenefitHint.vue'
import Trends from '../components/Trends.vue'
import AbilityBars from '../components/AbilityBars.vue'

import { computed,ref,onMounted,watch } from 'vue'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { levels,modes,skills,percent } from '../utils/domain.js'
import LearningStatistics from '../components/LearningStatistics.vue'
import PageState from '../components/PageState.vue'
const rows=ref([]),types=ref({}),level=ref(auth.state.user.target_level),mode=ref(''),skill=ref(''),loading=ref(true),error=ref('')
const filters=ref(null)
const learningLevel=ref(level.value)
const total=computed(()=>rows.value.find(r=>r.mode==null)||{}), detail=computed(()=>rows.value.filter(r=>r.mode!=null))
const byType=computed(()=>{const map=new Map();for(const r of detail.value){const key=r.type_code;const t=map.get(key)||{type_code:key,skill:r.skill,total:0,correct:0,wrong:0,unanswered:0};for(const k of ['total','correct','wrong','unanswered'])t[k]+=Number(r[k]||0);map.set(key,t)}return [...map.values()].sort((a,b)=>a.correct/a.total-b.correct/b.total)})
let seq=0
async function load(){learningLevel.value=level.value;const n=++seq, signal=reads.replace();loading.value=true;error.value='';try{const query={level:level.value,mode:mode.value,skill:skill.value};const [data,dict]=access.statistics?await Promise.all([api.statistics(query,signal),api.types(query.level,signal)]):[[await api.summary(query.level,signal)],[]]
if(n===seq){rows.value=data;types.value=Object.fromEntries(dict.map(t=>[t.code,t.name_zh]));filters.value=query}}catch(e){if(n===seq)error.value=e.message}finally{if(n===seq)loading.value=false}}
watch(() => access.statistics, enabled => {
  if (!enabled) { mode.value=''; skill.value=''; rows.value=[]; types.value={} }
  load()
})
onMounted(load)
</script>
<template><div class="page-heading"><p class="eyebrow">LEARNING INSIGHTS</p><h1>学习统计</h1><p>包含已交卷记录和连续训练中已判分的首答。未答计入分母，重做不重复计分。</p></div><form class="panel filter-bar" @submit.prevent="load"><label>等级<select v-model="level"><option v-for="l in levels" :key="l">{{l}}</option></select></label><template v-if="access.statistics"><label>练习模式<select v-model="mode"><option value="">全部</option><option v-for="(name,code) in modes" :key="code" :value="code">{{name}}</option></select></label><label>能力<select v-model="skill"><option value="">全部</option><option v-for="(name,code) in skills" :key="code" :value="code">{{name}}</option></select></label></template><button class="primary" :disabled="loading">查询</button></form><LearningStatistics :level="learningLevel"/><Trends v-if="filters && access.statistics" :filters="filters"/><div class="section-heading"><h2>答题统计</h2></div><PageState :loading="loading" :error="error" :empty="!total.total" empty-text="暂无符合条件的答题记录。" @retry="load"><AbilityBars v-if="access.statistics" :rows="rows"/><div class="metric-grid"><div class="panel metric"><span>累计正确率</span><strong>{{percent(total.correct,total.total)}}</strong></div><div class="panel metric"><span>累计题数</span><strong>{{total.total}}</strong></div><div class="panel metric"><span>正确 / 错误</span><strong>{{total.correct}} / {{total.wrong}}</strong></div><div class="panel metric"><span>未答</span><strong>{{total.unanswered}}</strong></div></div></PageState><BenefitHint v-if="!access.statistics" kind="statistics"/><template v-else-if="!loading&&!error&&total.total"><section class="panel"><h2>薄弱题型 · 按正确率从低到高</h2><div v-for="row in byType" :key="row.type_code" class="stat-row"><div><strong>{{types[row.type_code]||row.type_code}}</strong><small>{{skills[row.skill]||row.skill}} · {{row.correct}} / {{row.total}} 题</small></div><progress :value="row.correct" :max="row.total||1"></progress><strong>{{percent(row.correct,row.total)}}</strong></div></section><section class="panel table-scroll"><h2>按模式与题型明细</h2><table><thead><tr><th>模式</th><th>题型</th><th>总数</th><th>正确</th><th>错误</th><th>未答</th><th>正确率</th></tr></thead><tbody><tr v-for="row in detail" :key="`${row.mode}:${row.type_code}`"><td>{{modes[row.mode]}}</td><td>{{types[row.type_code]||row.type_code}}</td><td>{{row.total}}</td><td>{{row.correct}}</td><td>{{row.wrong}}</td><td>{{row.unanswered}}</td><td>{{percent(row.correct,row.total)}}</td></tr></tbody></table></section></template></template>
