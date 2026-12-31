<script setup>
import { computed, watchEffect } from 'vue'
import { useDashboard } from '../stores/dashboard.js'
import { attemptPath } from '../utils/navigation.js'
import { percent, dateText } from '../utils/domain.js'
import { itemPath, learningNames } from '../utils/learning.js'
import { recordTitle } from '../utils/records.js'
import ResourcePanel from './ResourcePanel.vue'
import AbilityBars from './AbilityBars.vue'

const props = defineProps({ level: { type: String, required: true } })
const { learning, positions, summary, mistakes, history, abilities } = useDashboard(props.level)
const emit = defineEmits(['ready'])
watchEffect(() => {
  if (![learning, positions, summary, mistakes, history, abilities].some(section => section.loading)) emit('ready')
})
const active = computed(() => history.data.active)
</script>

<template>
  <div class="metric-grid">
    <ResourcePanel :resource="learning" v-slot="{ data }">
      <RouterLink class="panel metric" v-for="r in data" :key="r.skill" :to="'/learning/'+r.skill">
        <span>{{ learningNames[r.skill] }}</span><strong>{{ r.learned }} / {{ r.total }}</strong>
        <progress :aria-label="learningNames[r.skill]" :value="r.learned" :max="r.total || 1"/>
      </RouterLink>
    </ResourcePanel>
    <ResourcePanel :resource="summary" v-slot="{ data }">
      <RouterLink class="panel metric" to="/statistics">
        <span>累计正确率</span><strong>{{ percent(data.correct, data.total) }}</strong>
        <small>已结算 {{ data.total || 0 }} 题</small>
      </RouterLink>
    </ResourcePanel>
    <ResourcePanel :resource="mistakes" v-slot="{ data }">
      <RouterLink class="panel metric" to="/review/mistakes">
        <span>待复习错题</span><strong>{{ data }}</strong><small>进入错题本 →</small>
      </RouterLink>
    </ResourcePanel>
  </div>
  <ResourcePanel :resource="positions" v-slot="{ data }">
    <section v-if="data.length" class="panel">
      <h2>继续学习</h2>
      <RouterLink class="list-row" v-for="r in data" :key="r.skill" :to="itemPath(r.skill,r.item_id)">
        <span>{{ r.title }} · <b lang="ja">{{ r.label }}</b></span>继续浏览 →
      </RouterLink>
    </section>
  </ResourcePanel>
  <section v-if="active.length" class="panel">
    <h2>继续作答</h2>
    <RouterLink v-for="r in active" :key="r.id" class="list-row" :to="attemptPath(r)">
      <span>{{ recordTitle(r) }} · 已答 {{ r.answered }} / {{ r.total }}</span>继续作答 →
    </RouterLink>
  </section>
  <ResourcePanel :resource="history" v-slot="{ data }">
    <section class="panel">
      <div class="section-heading"><h2>最近记录</h2><RouterLink to="/history">全部记录 →</RouterLink></div>
      <p v-if="!data.recent.length" class="muted">完成第一次练习后，这里会显示作答记录。</p>
      <RouterLink v-for="r in data.recent" :key="r.id" class="list-row" :to="attemptPath(r)">
        <span>{{ recordTitle(r) }}<small>{{ dateText(r.started_at) }}</small></span>
        {{ r.status === 'active' ? '继续作答' : percent(r.correct,r.total) }}
      </RouterLink>
    </section>
  </ResourcePanel>
  <ResourcePanel :resource="abilities" v-slot="{ data }">
    <AbilityBars v-if="data" :rows="data"/>
  </ResourcePanel>
</template>

<style scoped>
.list-row span{flex:1;overflow-wrap:anywhere;color:var(--ink)}
.metric-grid > :deep(.placeholder:first-child),.metric-grid > :deep(.state:first-child){grid-column:span 2}
</style>
