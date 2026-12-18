<script setup>
import { attemptPath } from '../utils/navigation.js'
import { computed,ref,onMounted } from 'vue'
import { api } from '../api/client.js'
import { levels,modes,dateText,isExam } from '../utils/domain.js'
import { learningReturn } from '../utils/learning.js'
import { practiceLink, practiceSummary } from '../utils/practice.js'
import PageState from '../components/PageState.vue'
const names=ref({})
const rows=ref([]),loading=ref(true),error=ref(''),level=ref(''),mode=ref(''),status=ref('')
const filtered=computed(()=>rows.value.filter(r=>(!level.value||r.level===level.value)&&(!mode.value||r.mode===mode.value)&&(!status.value||r.status===status.value)))
async function load(){loading.value=true;error.value='';try{rows.value=await api.history()
  for(const l of new Set(rows.value.filter(r=>r.practice_filter?.type_code).map(r=>r.level))){
    if(!names.value[l]) api.types(l).then(types=>{ names.value[l]=Object.fromEntries(types.map(t=>[t.code,t.name_zh])) }).catch(()=>{})
  }}catch(e){error.value=e.message}finally{loading.value=false}}
onMounted(load)
</script>
<template><div class="page-heading"><p class="eyebrow">STUDY HISTORY</p><h1>学习记录</h1><p>按等级、模式和状态筛选练习与考试，或继续未完成的作答。</p></div><div class="panel filter-bar"><label>等级<select v-model="level"><option value="">全部</option><option v-for="l in levels" :key="l">{{l}}</option></select></label><label>模式<select v-model="mode"><option value="">全部</option><option v-for="(name,code) in modes" :key="code" :value="code">{{name}}</option></select></label><label>状态<select v-model="status"><option value="">全部</option><option value="active">未交卷</option><option value="submitted">已交卷</option></select></label><button class="secondary" @click="load">刷新</button></div><PageState :loading="loading" :error="error" :empty="!filtered.length" empty-text="没有符合筛选条件的学习记录。" @retry="load"><div class="panel table-scroll"><table><thead><tr><th>等级 / 模式</th><th>开始时间</th><th>交卷时间</th><th>状态</th><th>操作</th></tr></thead><tbody><tr v-for="row in filtered" :key="row.id"><td><strong>{{row.level}}</strong> · {{modes[row.mode]||row.mode}}<small v-if="row.practice_filter" class="muted">{{practiceSummary(row.practice_filter,names[row.level])}}</small>
<small v-if="row.paper_id && isExam(row.mode)">试卷 #{{row.paper_id}}</small>
<small v-if="learningReturn(row)"><RouterLink :to="learningReturn(row)">查看学习内容</RouterLink></small></td><td>{{dateText(row.started_at)}}</td><td>{{dateText(row.submitted_at)}}</td><td><span class="pill">{{row.status==='submitted'?'已交卷':'未交卷'}}</span></td><td><RouterLink :to="attemptPath(row)">{{row.status==='submitted'?'查看结果':'继续作答'}}</RouterLink>
<small v-if="row.practice_filter && row.status==='submitted'"><RouterLink :to="practiceLink(row)">按相同条件练习</RouterLink></small></td></tr></tbody></table></div></PageState><p class="muted">真题和模拟考试不限时，作答期间离开仍计时，阶段间休息不计时。</p></template>
