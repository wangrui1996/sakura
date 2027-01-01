<script setup>
import { useChanges } from '../stores/mutations.js'
import { useRequestScope } from '../composables/useRequestScope.js'
const reads = useRequestScope()
import { ref, watch } from 'vue'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { learningNames, catalogPath } from '../utils/learning.js'
import PageState from './PageState.vue'
const props=defineProps({level:{type:String,required:true}})
const rows=ref([]),loading=ref(true),error=ref('')
let seq=0
async function load(){const n=++seq;loading.value=true;error.value='';try{const data=await api.learningStatistics({level:props.level},reads.replace());if(n===seq)rows.value=data}catch(e){if(n===seq)error.value=e.message}finally{if(n===seq)loading.value=false}}
useChanges(event=>{
  if (event.level===props.level && ['grammar','vocabulary'].includes(event.kind)) load()
})
watch(()=>props.level,load,{immediate:true})
</script>
<template>
  <section class="panel learning-overview"><h2>{{level}} 知识点学习进度</h2><p class="muted">根据主动标记的已学习状态统计，与题目正确率分别计算。</p>
    <PageState :loading="loading" :error="error" :empty="!rows.length" @retry="load">
      <div class="learning-stat-grid"><article v-for="row in rows" :key="row.skill" class="learning-stat-card"><h3>{{learningNames[row.skill]}}</h3><strong class="learning-stat-number mono">{{row.learned}} / {{row.total}}</strong><progress :max="row.total||1" :value="row.learned"></progress><p>{{row.total?row.completion_percent+'%':'暂无知识点'}}</p><small>已完成单元 {{row.completed_unit_count}} / {{row.unit_count}} · 收藏 {{row.favorite}}</small><RouterLink :to="catalogPath(row.skill,level,auth.level)">进入学习 →</RouterLink></article></div>
    </PageState>
  </section>
</template>
