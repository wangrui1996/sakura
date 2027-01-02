<script setup>
import { enterExam } from '../features/attempt/composables/useExamOwnership.js'
import { useRequestScope } from '../composables/useRequestScope.js'
const reads = useRequestScope()
import { papers as defaultPapers } from '../stores/catalogEntries.js'
import { useNextLayer } from '../prefetch/index.js'
import { useListMemory } from '../composables/useListMemory.js'
import CatalogEntry from '../components/CatalogEntry.vue'
import BenefitHint from '../components/BenefitHint.vue'

import {access} from '../stores/access.js'
import {percent} from '../utils/domain.js'
import {attemptPath} from '../utils/navigation.js'
import {ask} from '../stores/feedback.js'
import { computed, ref, onMounted, watch } from 'vue'
import { useRoute,useRouter } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { guest } from '../features/attempt/services/guestAttempt.js'
import PageState from '../components/PageState.vue'
const route=useRoute(), router=useRouter(), kind=computed(()=>route.params.kind), title=computed(()=>kind.value==='mock'?'模拟考试':'历年真题')
const year=ref(''), month=ref(''), rows=ref([]), loading=ref(true), error=ref(''), actionError=ref(''), busy=ref(false)
useNextLayer(() => !loading.value && !error.value && rows.value.length > 0, (_, page) => {
  page(auth.state.user ? 'attempt' : 'guest-practice')
})
let seq=0
const groups=computed(()=>{
  const map=new Map()
  for(const row of rows.value){
    const label=kind.value==='mock'?'模拟试卷':row.exam_year?row.exam_year+' 年':'其他年份'
    if(!map.has(label))map.set(label,[])
    map.get(label).push(row)
  }
  return [...map]
})
async function load(){
  const n=++seq, signal=reads.replace()
  loading.value=true; error.value=''
  try{
    const papers = year.value || month.value
      ? await api.papers({level:auth.level,kind:kind.value,year:year.value,month:month.value},signal)
      : await defaultPapers(auth.level, kind.value)
    if(n===seq)rows.value=papers
  }catch(e){if(n===seq)error.value=e.message}
  finally{if(n===seq)loading.value=false}
}
async function start(paper){if(busy.value||!await ask((auth.state.user?"离开页面仍会计时。":"游客刷新或离开页面将丢失进度。")+"按阶段计时，超时可继续作答。提交后不能返回，阶段间休息不计时。确认开始？"))return;busy.value=true;actionError.value='';try{const mode=kind.value==='mock'?'mock_exam':'past_exam';if(auth.state.user){const {id,exam_session,attempt}=await api.start({mode,paper_id:paper.id});enterExam(auth.state.user.session_scope,id,exam_session,attempt);await router.push(`/attempts/${id}`)}else{const data=await api.paper(paper.id,{index_only:1},reads.signal);guest.start({level:auth.level,mode,paper:data});await router.push('/guest/practice')}}catch(e){actionError.value=e.message}finally{busy.value=false}}
const restore = useListMemory({year, month}, ['attempt','guest-practice','result'])
watch([()=>access.audio,()=>access.history_days],load)
onMounted(async () => { await load(); restore() })
</script>
<template><div class="page-heading"><p class="eyebrow">EXAM PRACTICE</p><h1>{{title}}</h1><p>当前等级 {{auth.level}} · {{auth.state.user?'考试由服务端计时，交卷后显示答案。':'游客考试由浏览器计时，交卷后显示答案，不保存历史。'}}</p></div>
<BenefitHint v-if="!access.audio && rows.some(p=>p.without_listening)" kind="exam"/>
<form v-if="kind==='past'" class="panel filter-bar" @submit.prevent="load"><label>年份<input v-model="year" type="number" min="1" placeholder="全部年份"></label><label>月份<select v-model="month"><option value="">全部月份</option><option v-for="m in 12" :key="m" :value="m">{{m}} 月</option></select></label><button class="primary" :disabled="loading">筛选</button><button type="button" class="secondary" @click="year='';month='';load()">重置</button></form><p v-if="actionError" class="error">{{actionError}}</p><PageState :loading="loading" :error="error" :empty="!rows.length" empty-text="当前等级没有符合条件的已发布试卷。" @retry="load">
    <section v-for="[label,papers] in groups" :key="label">
      <h2>{{label}}</h2>
      <div :class="kind==='mock'?'card-grid':'panel'">
        <CatalogEntry v-for="paper in papers" :key="paper.id" :data-list-anchor="paper.id" :card="kind==='mock'" :title="paper.title">
          <template v-if="kind==='past'" #caption>{{paper.exam_month?paper.exam_month+' 月 · ':''}}{{paper.level}}</template>
          {{paper.sections?.map(s=>s.title+' '+Math.ceil(s.seconds/60)+' 分钟').join(' · ')}}
          <template #status>
            <span class="pill">{{paper.active?'进行中':paper.submitted?'已完成':'未开始'}}</span>
            <small v-if="paper.active">已答 {{paper.active.answered}} / {{paper.active.total}}</small>
            <small v-if="paper.submitted">最近{{paper.submitted.without_listening?'非听力':''}}正确率 {{percent(paper.submitted.correct,paper.submitted.total)}}</small>
          </template>
          <template #actions>
            <RouterLink v-if="paper.active" class="primary button" :to="attemptPath({...paper.active,mode:kind==='mock'?'mock_exam':'past_exam'})">继续考试</RouterLink>
            <button v-else-if="paper.without_listening&&!paper.sections?.length" disabled>仅含听力题</button>
            <button v-else :class="paper.submitted?'secondary':'primary'" :disabled="busy" @click="start(paper)">{{paper.without_listening?'开始非听力部分':paper.submitted?'重新考试':'开始考试'}}</button>
            <RouterLink v-if="paper.submitted" :to="attemptPath(paper.submitted)">查看结果</RouterLink>
          </template>
        </CatalogEntry>
      </div>
    </section>
  </PageState>
</template>
