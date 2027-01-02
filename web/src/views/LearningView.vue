<script setup>
import { useUnitPrediction } from '../prefetch/units.js'
import { useListMemory } from '../composables/useListMemory.js'
import CatalogEntry from '../components/CatalogEntry.vue'
import { unitState, unitTitle, unitGroups } from '../utils/unitCatalog.js'
import { computed, ref, toRefs, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useLearningCatalog } from '../stores/learningCatalog.js'
import { auth } from '../stores/auth.js'
import { learningNames, unitPath, learningLevel, recentUnit } from '../utils/learning.js'
import PageState from '../components/PageState.vue'
const route=useRoute(), skill=route.params.skill, level=learningLevel(route.query.level,auth.level)
const personal=computed(()=>!!auth.state.user)
const { data: rows, loading, error, retry: load } = toRefs(useLearningCatalog(level, skill, personal.value))
const total=computed(()=>rows.value.reduce((sum,u)=>sum+Number(u.item_count||0),0))
const learned=computed(()=>rows.value.reduce((sum,u)=>sum+Number(u.learned_count||0),0))
const recent = computed(()=>{
  const last=rows.value.filter(row=>row.viewed_at).sort((a,b)=>Number(!!b.localPosition)-Number(!!a.localPosition) ||
    (!b.localPosition && (b.scope_at||b.viewed_at).localeCompare(a.scope_at||a.viewed_at)) ||
    (b.viewed_seq||0)-(a.viewed_seq||0) || b.id-a.id)[0]
  return last?.id || recentUnit(auth.state.user?.id,level,skill)
})
const { hover, leave } = useUnitPrediction(rows, recent)
const selected = ref(''), state = ref('')
const restore = useListMemory({ selected, state }, ['learning-unit','learning-collection'])
function restoreReady() { if (!loading.value && !error.value) restore() }
onMounted(restoreReady)
watch(loading, restoreReady, { flush: 'post' })
const groups = computed(() => unitGroups(rows.value, selected.value, state.value))
const lastUnit = computed(() => rows.value.find(unit => unit.id === recent.value))
function reset() {
  selected.value = ''
  state.value = ''
}
function progress(unit) {
  return unit.item_count ? Math.min(100, Math.floor(100 * (unit.learned_count || 0) / unit.item_count)) : 0
}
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
  <div v-if="rows.length" class="panel filter-bar" role="search" aria-label="筛选学习单元">
    <label>单元
      <select v-model="selected">
        <option value="">全部单元</option>
        <option v-for="unit in rows" :key="unit.id" :value="unit.id">{{ unitTitle(unit) }}</option>
      </select>
    </label>
    <label v-if="personal">学习状态
      <select v-model="state">
        <option value="">全部状态</option>
        <option v-for="name in ['未开始','学习中','已完成']" :key="name">{{ name }}</option>
      </select>
    </label>
    <button class="secondary" type="button" @click="reset">重置</button>
    <RouterLink v-if="lastUnit" class="recent" :to="unitPath(lastUnit.id)">
      最近浏览 · 第 {{ lastUnit.position }} 单元 →
    </RouterLink>
  </div>
  <PageState :loading="loading" :error="error" :empty="!groups.length" @retry="load">
    <template #empty>
      <template v-if="rows.length">
        没有符合条件的单元。
        <button class="secondary" @click="reset">显示全部单元</button>
      </template>
      <span v-else>当前等级暂无学习单元，请先导入教材资料。</span>
    </template>
    <section v-for="group in groups" :key="group.index">
      <h2 v-if="group.units.length > 1 || groups.length > 1">{{ group.label }}</h2>
      <div class="panel">
        <CatalogEntry v-for="unit in group.units" :key="unit.id" :data-list-anchor="unit.id" :title="unitTitle(unit)"
          @mouseenter="hover(unit.id)" @mouseleave="leave" @focusin="hover(unit.id)" @focusout="leave">
          <template #caption>
            {{ level }} · {{ skill === 'grammar' ? '语法' : '词汇' }}
            <strong v-if="unit.id === recent"> · 最近浏览</strong>
          </template>
          {{ unit.item_count }} 个知识点 · {{ unit.question_count || 0 }} 道练习题
          <span v-if="unit.favorite_count"> · 收藏 {{ unit.favorite_count }}</span>
          <small v-if="unit.practice_count">
            已练习 {{ unit.practice_count }} 次<span v-if="unit.latest_accuracy_percent != null"> · 最近正确率 {{ unit.latest_accuracy_percent }}%</span>
          </small>
          <template v-if="personal" #status>
            <div class="progress-info">
              <span class="pill">{{ unitState(unit) }}</span>
              <template v-if="unit.item_count">
                <small>已学 {{ unit.learned_count || 0 }} / {{ unit.item_count }} · {{ progress(unit) }}%</small>
                <progress :max="unit.item_count" :value="unit.learned_count || 0" :aria-label="unitTitle(unit)+'学习进度'" />
              </template>
            </div>
          </template>
          <template #actions>
            <RouterLink class="button" :class="unit.is_completed ? 'secondary' : 'primary'" :to="unitPath(unit.id)">
              {{ unit.is_completed ? '复习单元' : unit.learned_count || unit.id === recent ? '继续学习' : '开始学习' }}
            </RouterLink>
          </template>
        </CatalogEntry>
      </div>
    </section>
  </PageState>
</template>
<style scoped>
.summary{display:flex;align-items:center;justify-content:space-between;gap:6px 12px;flex-wrap:wrap;font-size:14px;color:var(--muted)}
.filter-bar label{min-width:min(130px,100%)}
.recent{margin-left:auto;align-self:center;font-size:14px}
strong{color:var(--green)}
.progress-info{display:grid;gap:4px;width:168px;max-width:100%;font-variant-numeric:tabular-nums}
progress{height:5px}
@media(max-width:600px){
  .progress-info{width:136px}
  .recent{flex-basis:100%}
}
</style>
