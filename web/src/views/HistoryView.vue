<script setup>
import {groupHistory,recordTitle} from '../utils/records.js'
import {duration,percent} from '../utils/domain.js'
import { attemptPath } from '../utils/navigation.js'
import { computed,ref,onMounted } from 'vue'
import { api } from '../api/client.js'
import { levels,modes,dateText,isExam } from '../utils/domain.js'
import { learningReturn } from '../utils/learning.js'
import { practiceLink } from '../utils/practice.js'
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
<template><div class="page-heading"><p class="eyebrow">STUDY HISTORY</p><h1>学习记录</h1><p>按等级、模式和状态筛选练习与考试，或继续未完成的作答。</p></div><div class="panel filter-bar"><label>等级<select v-model="level"><option value="">全部</option><option v-for="l in levels" :key="l">{{l}}</option></select></label><label>模式<select v-model="mode"><option value="">全部</option><option v-for="(name,code) in modes" :key="code" :value="code">{{name}}</option></select></label><label>状态<select v-model="status"><option value="">全部</option><option value="active">未交卷</option><option value="submitted">已交卷</option></select></label><button class="secondary" @click="load">刷新</button></div><PageState :loading="loading" :error="error" :empty="!filtered.length" empty-text="没有匹配记录，可调整筛选条件。" @retry="load">
  <section v-for="[label,group] in groupHistory(filtered)" :key="label">
    <h2>{{label}}</h2>
    <div class="panel">
      <article class="list-row" v-for="row in group" :key="row.id">
        <div class="name">
          <strong>{{recordTitle(row,names[row.level])}}</strong>
          <small>{{dateText(row.started_at)}}<span v-if="row.submitted_at"> 至 {{dateText(row.submitted_at)}}</span></small>
          <RouterLink v-if="learningReturn(row)" :to="learningReturn(row)">查看学习内容</RouterLink>
        </div>
        <div>已答 {{row.answered}} / {{row.total}} · {{duration(row.elapsed_seconds*1000)}}
          <small>{{row.status==='active'?'未交卷':'正确率 '+percent(row.correct,row.total)}}</small>
        </div>
        <div class="actions">
          <RouterLink :to="attemptPath(row)">{{row.status==='submitted'?'查看结果':'继续作答'}} →</RouterLink>
          <RouterLink v-if="row.practice_filter?.scope && row.status==='submitted'" :to="practiceLink(row)">按相同条件练习</RouterLink>
        </div>
      </article>
    </div>
  </section>
</PageState>
<p class="muted">考试阶段之间的休息不计时。普通练习按开始至交卷或查询时的经过时间展示。</p>
</template>
<style scoped>
.list-row{flex-wrap:wrap;gap:12px}
.name{flex:1 1 260px;overflow-wrap:anywhere}
.actions{display:grid;gap:4px}
@media(max-width:600px){.name{flex-basis:100%}}
</style>
