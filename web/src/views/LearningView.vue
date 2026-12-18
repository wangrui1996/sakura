<script setup>
import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { learningNames, unitPath, learningLevel, catalogPath } from '../utils/learning.js'
import PageState from '../components/PageState.vue'
const route=useRoute(), skill=route.params.skill, level=learningLevel(route.query.level,auth.level)
const rows=ref([]),loading=ref(true),error=ref('')
const personal=computed(()=>!!auth.state.user)
const total=computed(()=>rows.value.reduce((sum,u)=>sum+Number(u.item_count||0),0))
const learned=computed(()=>rows.value.reduce((sum,u)=>sum+Number(u.learned_count||0),0))
let seq=0
async function load(){const n=++seq;loading.value=true;error.value='';try{const filters={level,skill};const data=await (personal.value?api.learningProgress(filters):api.learningUnits(filters));if(n===seq)rows.value=data}catch(e){if(n===seq)error.value=e.message}finally{if(n===seq)loading.value=false}}
onMounted(load)
onBeforeUnmount(()=>seq++)
</script>
<template>
  <div class="page-heading"><p class="eyebrow" lang="ja">{{skill==='vocabulary'?'語彙':'文法'}}　{{level}}</p><h1>{{level}} {{learningNames[skill]}}</h1><p>按教材顺序学习知识点，再通过单元练习巩固。单元可自由选择。</p><p v-if="level!==auth.level">正在浏览 {{level}}，目标等级为 {{auth.level}}。 <RouterLink :to="`/learning/${skill}`">返回目标等级</RouterLink></p></div>
  <div class="learning-actions">
    <RouterLink class="secondary button" :class="{'learning-selected':skill==='vocabulary'}" :to="catalogPath('vocabulary',level,auth.level)">词汇学习</RouterLink>
    <RouterLink class="secondary button" :class="{'learning-selected':skill==='grammar'}" :to="catalogPath('grammar',level,auth.level)">语法学习</RouterLink>
    <RouterLink v-if="personal" class="secondary button" :to="{name:'learning-collection',params:{skill},query:{state:'favorite',...(level!==auth.level?{level}:{})}}">我的收藏与学习状态</RouterLink>
    <RouterLink v-else class="secondary button" :to="{name:'login',query:{next:route.fullPath}}">登录后保存学习进度</RouterLink>
  </div>
  <PageState :loading="loading" :error="error" :empty="!rows.length" empty-text="当前等级暂无学习单元，请先导入教材资料。" @retry="load">
    <section class="panel learning-overview"><div><h2>全部单元</h2><p class="muted">{{rows.length}} 个单元 · {{total}} 个知识点</p></div><template v-if="personal"><strong>{{learned}} / {{total}} 已学习</strong><progress :max="total||1" :value="learned"></progress></template></section>
    <div class="card-grid learning-unit-grid">
      <article class="panel learning-unit-card" v-for="unit in rows" :key="unit.id">
        <div class="section-heading"><span class="pill">单元 {{unit.position}}</span><span v-if="personal && unit.is_completed" class="learning-completed">✓ 已完成</span></div>
        <h2 lang="ja">{{unit.title}}</h2><p v-if="unit.description" class="pre muted">{{unit.description}}</p>
        <p class="muted">{{unit.item_count}} 个知识点 · {{unit.question_count}} 道练习题</p>
        <template v-if="personal"><small>已学习 {{unit.learned_count}} / {{unit.item_count}} · 收藏 {{unit.favorite_count}}</small><progress :max="unit.item_count||1" :value="unit.learned_count"></progress><small>单元练习 {{unit.practice_count}} 次 · 最近正确率 {{unit.latest_accuracy_percent==null?'—':unit.latest_accuracy_percent+'%'}}</small></template>
        <RouterLink class="primary button" :to="unitPath(unit.id)">进入单元 →</RouterLink>
      </article>
    </div>
  </PageState>
</template>
