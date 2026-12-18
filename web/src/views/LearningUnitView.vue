<script setup>
import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { learningNames, filterItems, stateOptions, itemPath, catalogPath } from '../utils/learning.js'
import { myItems, useItemProgress, useLearningPractice } from '../composables/useLearning.js'
import PageState from '../components/PageState.vue'
import LearningItemList from '../components/LearningItemList.vue'
const route=useRoute(), id=Number(route.params.id)
const unit=ref(null),rows=ref([]),loading=ref(true),error=ref(''),search=ref(''),state=ref('all'),practiceStats=ref(null),statsError=ref('')
const personal=computed(()=>!!auth.state.user), filtered=computed(()=>filterItems(rows.value,state.value,search.value)), learned=computed(()=>rows.value.filter(r=>r.is_learned).length), favorites=computed(()=>rows.value.filter(r=>r.is_favorite).length)
const nextItem=computed(()=>rows.value.find(r=>!r.is_learned)||rows.value[0])
const {busy:saveBusy,error:saveError,update}=useItemProgress(), {busy:practiceBusy,error:practiceError,start}=useLearningPractice()
function jumpToPractice(){ document.getElementById('unit-practice')?.scrollIntoView({block:'center'}) }
let seq=0
async function load(){const n=++seq;loading.value=true;error.value='';statsError.value='';practiceStats.value=null;try{const u=await api.learningUnit(id);if(n!==seq)return;const data=await (personal.value?myItems(u.skill,{level:u.level,unit_id:id}):api.learningItems(id));if(n!==seq)return;unit.value=u;rows.value=data;if(personal.value){try{const all=await api.learningProgress({level:u.level,skill:u.skill});if(n===seq)practiceStats.value=all.find(x=>x.id===id)||null}catch(e){if(n===seq)statsError.value=e.message}}}catch(e){if(n===seq)error.value=e.message}finally{if(n===seq)loading.value=false}}
async function toggle(row,field){const changed=await update(unit.value.skill,row,field);if(changed)rows.value=rows.value.map(r=>r.id===changed.id?{...r,...changed}:r)}
onMounted(load);onBeforeUnmount(()=>seq++)
</script>
<template>
  <PageState :loading="loading" :error="error" @retry="load">
    <template v-if="unit">
      <div class="page-heading"><RouterLink :to="catalogPath(unit.skill,unit.level,auth.level)">← {{learningNames[unit.skill]}}单元列表</RouterLink><p class="eyebrow" lang="ja">{{unit.level}}　第{{unit.position}}課</p><h1 lang="ja">{{unit.title}}</h1><p v-if="unit.description" class="pre">{{unit.description}}</p><p v-if="unit.level!==auth.level" class="muted">当前内容属于 {{unit.level}}，目标等级仍为 {{auth.level}}。</p></div>
      <section class="panel learning-overview"><h2>知识点学习</h2><p v-if="personal">已学习 {{learned}} / {{rows.length}} · 已收藏 {{favorites}}</p><p v-else>{{rows.length}} 个知识点 · <RouterLink :to="{name:'login',query:{next:route.fullPath}}">登录后标记已学习及收藏</RouterLink></p><progress v-if="personal" :max="rows.length||1" :value="learned"></progress><div class="learning-actions"><RouterLink v-if="nextItem" class="primary button" :to="itemPath(unit.skill,nextItem.id)">{{personal&&learned<rows.length?'继续学习':'从头学习'}} →</RouterLink><button v-if="unit.question_count" class="secondary" @click="jumpToPractice">前往单元练习 · {{unit.question_count}} 题</button></div></section>
      <div class="panel filter-bar"><label>搜索知识点<input v-model="search" placeholder="编号、日语、读音、中文"></label><label v-if="personal">学习状态<select v-model="state"><option v-for="(label,key) in stateOptions" :key="key" :value="key">{{label}}</option></select></label><span class="muted">{{filtered.length}} / {{rows.length}} 项</span></div>
      <p v-if="saveError" class="error" role="alert">{{saveError}}</p>
      <LearningItemList v-if="filtered.length" :rows="filtered" :skill="unit.skill" :personal="personal" :busy="saveBusy" @toggle="toggle"/>
      <div v-else class="panel state">没有符合条件的知识点。</div>
      <section id="unit-practice" class="panel learning-overview"><h2>单元练习</h2><p>共 {{unit.question_count}} 题，按教材的大题和小题顺序作答。不限时，确认后立即判分。</p><p v-if="personal&&practiceStats" class="muted">已交卷 {{practiceStats.practice_count}} 次 · 最近正确率 {{practiceStats.latest_accuracy_percent==null?'—':practiceStats.latest_accuracy_percent+'%'}} · 最高 {{practiceStats.best_accuracy_percent==null?'—':practiceStats.best_accuracy_percent+'%'}}</p><p v-if="statsError" class="error">练习统计暂不可用：{{statsError}}</p><p v-if="practiceError" class="error" role="alert">{{practiceError}}</p><div class="learning-actions"><button class="primary" :disabled="!unit.question_count||practiceBusy" @click="start('unit',unit.id,unit.level)">{{practiceBusy?'正在创建…':'开始单元练习'}}</button><span v-if="!unit.question_count" class="muted">暂无已发布的单元题目</span></div></section>
    </template>
  </PageState>
</template>
