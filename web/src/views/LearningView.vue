<script setup>
import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { learningNames, unitPath, learningLevel, recentUnit } from '../utils/learning.js'
import PageState from '../components/PageState.vue'
const route=useRoute(), skill=route.params.skill, level=learningLevel(route.query.level,auth.level)
const rows=ref([]),loading=ref(true),error=ref('')
const personal=computed(()=>!!auth.state.user)
const total=computed(()=>rows.value.reduce((sum,u)=>sum+Number(u.item_count||0),0))
const learned=computed(()=>rows.value.reduce((sum,u)=>sum+Number(u.learned_count||0),0))
const recent = computed(()=>{
  const last=rows.value.filter(row=>row.viewed_at).sort((a,b)=>Date.parse(b.viewed_at)-Date.parse(a.viewed_at))[0]
  return last?.id || recentUnit(auth.state.user?.id,level,skill)
})
const units = computed(() => {
  const last = rows.value.find(unit => unit.id === recent.value)
  return last ? [last, ...rows.value.filter(unit => unit !== last)] : rows.value
})
function progress(unit) {
  return unit.item_count ? Math.min(100, Math.floor(100 * unit.learned_count / unit.item_count)) : 0
}
let seq=0
async function load(){
  const n=++seq
  loading.value=true
  error.value=''
  try{
    const filters={level,skill}
    const data=await (personal.value?api.learningProgress(filters):api.learningUnits(filters))
    if(n===seq)rows.value=data
  }catch(e){if(n===seq)error.value=e.message}
  finally{if(n===seq)loading.value=false}
}
onMounted(load)
onBeforeUnmount(()=>seq++)
</script>
<template>
  <div class="page-heading">
    <p class="eyebrow">{{level}}　/　{{skill==='grammar'?'文法':'語彙'}}</p>
    <h1>{{learningNames[skill]}}</h1>
    <div class="summary">
      <span v-if="!loading && !error">{{rows.length}} 个单元 · {{total}} 个知识点
        <span v-if="personal"> · 已学习 {{learned}} / {{total}}</span>
      </span>
      <RouterLink v-if="personal" :to="{name:'learning-collection',params:{skill},query:{state:'favorite',...(level!==auth.level?{level}:{})}}">我的收藏与学习状态 →</RouterLink>
      <RouterLink v-else :to="{name:'login',query:{next:route.fullPath}}">登录后保存学习进度 →</RouterLink>
    </div>
    <p v-if="level!==auth.level">目标等级 {{auth.level}} · <RouterLink :to="'/learning/'+skill">返回目标等级</RouterLink></p>
  </div>
  <PageState :loading="loading" :error="error" :empty="!rows.length" empty-text="当前等级暂无学习单元，请先导入教材资料。" @retry="load">
    <div class="card-grid">
      <article v-for="unit in units" :key="unit.id" class="panel paper-card learning-unit-card"
        :class="{active:unit.learned_count && !unit.is_completed, recent:unit.id===recent}">
        <div class="summary">
          <span class="unit-no">第 {{String(unit.position).padStart(2,'0')}} 单元</span>
          <small v-if="unit.id===recent">最近浏览</small>
          <small v-else-if="unit.is_completed">✓ 已完成</small>
          <small v-else-if="unit.learned_count">学习中</small>
        </div>
        <h2 lang="ja">{{unit.title}}</h2>
        <p v-if="unit.description" class="pre muted">{{unit.description}}</p>
        <div class="summary counts">
          <span>{{unit.item_count}} 个知识点<span v-if="unit.question_count"> · {{unit.question_count}} 道练习题</span></span>
          <span v-if="unit.favorite_count">收藏 {{unit.favorite_count}}</span>
        </div>
        <template v-if="personal && unit.item_count">
          <div class="summary"><span>{{unit.is_completed?'已完成':'已学习'}} {{unit.learned_count}} / {{unit.item_count}}</span><b>{{progress(unit)}}%</b></div>
          <progress :max="unit.item_count" :value="unit.learned_count" aria-label="单元学习进度"/>
        </template>
        <small v-if="unit.practice_count">已练习 {{unit.practice_count}} 次<span v-if="unit.latest_accuracy_percent!=null"> · 最近正确率 {{unit.latest_accuracy_percent}}%</span></small>
        <RouterLink class="button" :class="unit.is_completed?'secondary':'primary'"
          :to="unitPath(unit.id)">进入单元</RouterLink>
      </article>
    </div>
  </PageState>
</template>
<style scoped>
.summary{display:flex;align-items:center;justify-content:space-between;gap:6px 12px;flex-wrap:wrap;font-size:14px}
.summary{color:var(--muted)}
.summary b,.summary small,.unit-no{color:var(--green);font-weight:600}
.unit-no{letter-spacing:.07em}
.learning-unit-card{display:flex;flex-direction:column;overflow-wrap:anywhere;gap:10px}
.learning-unit-card.active,.learning-unit-card.recent{border-color:#98bba5}
.learning-unit-card.recent{box-shadow:inset 0 3px var(--green)}
.learning-unit-card h2{font-size:23px;line-height:1.55}
.counts{margin-top:auto;padding-top:6px}
.learning-unit-card .button{margin-top:8px}
</style>
