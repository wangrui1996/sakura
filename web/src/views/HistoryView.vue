<script setup>
import { access } from '../stores/access.js'
import BenefitHint from '../components/BenefitHint.vue'
import {groupHistory,recordTitle} from '../utils/records.js'
import {duration,percent} from '../utils/domain.js'
import { attemptPath } from '../utils/navigation.js'
import { ref,onMounted,watch,computed } from 'vue'
import { api } from '../api/client.js'
import { levels,modes,dateText } from '../utils/domain.js'
import { learningReturn } from '../utils/learning.js'
import { practiceLink } from '../utils/practice.js'
import PageState from '../components/PageState.vue'
import {useCursorList} from '../composables/useCursorList.js'
import {useListMemory} from '../composables/useListMemory.js'
import LoadMore from '../components/LoadMore.vue'

const level=ref(''),mode=ref(''),status=ref('')
const list=useCursorList((cursor,signal)=>api.history({level:level.value,mode:mode.value,status:status.value,cursor},signal))
const groups=computed(()=>groupHistory(list.items))
let depth=1
const pages=computed({get:()=>list.pages,set:n=>{depth=n}})
const restore=useListMemory({level,mode,status,pages},['attempt','result','training','learning-item','learning-unit'])
async function load(){
  list.reset()
  await list.next()
}
watch([level,mode,status,()=>access.history_days],load)
onMounted(async()=>{
  await list.fill(Math.max(1,depth))
  restore()
})
</script>
<template><div class="page-heading"><p class="eyebrow">STUDY HISTORY</p><h1>学习记录</h1><p>按等级、模式和状态筛选练习与考试，或继续未完成的作答。</p></div><BenefitHint v-if="access.history_days" kind="history"/><div class="panel filter-bar"><label>等级<select v-model="level"><option value="">全部</option><option v-for="l in levels" :key="l">{{l}}</option></select></label><label>模式<select v-model="mode"><option value="">全部</option><option v-for="(name,code) in modes" :key="code" :value="code">{{name}}</option></select></label><label>状态<select v-model="status"><option value="">全部</option><option value="active">未交卷</option><option value="submitted">已交卷</option></select></label><button class="secondary" @click="load">刷新</button></div><PageState :loading="!list.pages && list.loading" :error="list.pages?'':list.error" :empty="!list.items.length" empty-text="没有匹配记录，可调整筛选条件。" @retry="load">
  <section v-for="[label,group] in groups" :key="label">
    <h2>{{label}}</h2>
    <div class="panel">
      <article class="list-row" v-for="row in group" :key="row.id" :data-list-anchor="row.id">
        <div class="name">
          <strong>{{recordTitle(row,{[row.practice_filter?.type_code]:row.type_name})}}{{row.without_listening?' · 不含听力':''}}</strong>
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
  <LoadMore :list="list" auto/>
</PageState>
<p class="muted">考试阶段之间的休息不计时。普通练习按开始至交卷或查询时的经过时间展示。</p>
</template>
<style scoped>
.list-row{flex-wrap:wrap;gap:12px}
.name{flex:1 1 260px;overflow-wrap:anywhere}
.actions{display:grid;gap:4px}
@media(max-width:600px){.name{flex-basis:100%}}
</style>
