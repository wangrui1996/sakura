<script setup>
import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { auth } from '../stores/auth.js'
import { learningNames, filterItems, stateOptions, learningLevel, catalogPath } from '../utils/learning.js'
import { myItems, useItemProgress } from '../composables/useLearning.js'
import PageState from '../components/PageState.vue'
import LearningItemList from '../components/LearningItemList.vue'
const route=useRoute(),skill=route.params.skill,level=learningLevel(route.query.level,auth.level)
const state=ref(Object.hasOwn(stateOptions,route.query.state)?route.query.state:'all'),search=ref(''),rows=ref([]),loading=ref(true),error=ref('')
const filtered=computed(()=>filterItems(rows.value,state.value,search.value)),learned=computed(()=>rows.value.filter(r=>r.is_learned).length),favorites=computed(()=>rows.value.filter(r=>r.is_favorite).length)
const {busy,error:saveError,update}=useItemProgress()
let seq=0
async function load(){const n=++seq;loading.value=true;error.value='';try{const data=await myItems(skill,{level});if(n===seq)rows.value=data}catch(e){if(n===seq)error.value=e.message}finally{if(n===seq)loading.value=false}}
async function toggle(row,field){const changed=await update(skill,row,field);if(changed)rows.value=rows.value.map(r=>r.id===changed.id?{...r,...changed}:r)}
onMounted(load);onBeforeUnmount(()=>seq++)
</script>
<template>
  <div class="page-heading"><RouterLink :to="catalogPath(skill,level,auth.level)">← 返回单元列表</RouterLink><p class="eyebrow" lang="ja">学習ノート　{{level}}</p><h1>我的{{learningNames[skill]}}</h1><p>跨单元查看已学习、待学习及收藏的知识点。</p></div>
  <PageState :loading="loading" :error="error" @retry="load">
    <section class="panel learning-overview"><h2>学习进度</h2><p>已学习 {{learned}} / {{rows.length}} · 已收藏 {{favorites}}</p><progress :max="rows.length||1" :value="learned"></progress></section>
    <div class="panel filter-bar"><label>搜索<input v-model="search" placeholder="编号、日语、读音、中文"></label><label>学习状态<select v-model="state"><option v-for="(label,key) in stateOptions" :key="key" :value="key">{{label}}</option></select></label><span class="muted">{{filtered.length}} 项</span></div>
    <p v-if="saveError" class="error" role="alert">{{saveError}}</p>
    <LearningItemList v-if="filtered.length" :rows="filtered" :skill="skill" personal show-unit :busy="busy" @toggle="toggle"/>
    <div v-else class="panel state">没有符合条件的知识点。</div>
  </PageState>
</template>
