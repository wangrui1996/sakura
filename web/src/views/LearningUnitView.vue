<script setup>
import { useNextLayer } from '../prefetch/index.js'
import { useLearningSession } from '../composables/useLearningSession.js'
import { computed, nextTick, ref, onMounted, onBeforeUnmount } from 'vue'
import { onBeforeRouteLeave, useRoute } from 'vue-router'
import { auth } from '../stores/auth.js'
import { learningNames, itemPath, catalogPath } from '../utils/learning.js'
import { useLearningPractice } from '../composables/useLearningPractice.js'
import { useItemProgress } from '../composables/useItemProgress.js'
import PageState from '../components/PageState.vue'
import LearningPanel from '../components/LearningPanel.vue'
const learning = useLearningSession()
const route=useRoute(), id=Number(route.params.id)
const cached = learning.loaded(id)
const unit = ref(cached?.unit), rows = ref(cached?.rows || [])
const loading = ref(!cached), error = ref('')
const personal=computed(()=>!!auth.state.user), learned=computed(()=>rows.value.filter(r=>r.is_learned).length)
const resume = ref(cached?.last ?? cached?.unit.last_item_id)
const nextItem=computed(()=>rows.value.find(r=>r.id===resume.value)||rows.value.find(r=>!r.is_learned)||rows.value[0])
const {error:saveError,update}=useItemProgress(), {busy:practiceBusy,error:practiceError,start}=useLearningPractice()
function jumpToPractice(){ document.getElementById('unit-practice')?.scrollIntoView({block:'center'}) }
// A fast tap may precede the first idle callback. Reuse the same batch as
// the background path so the next word is also ready after navigation.
onBeforeRouteLeave(to => {
  const session = learning.loaded(id)
  if (session && to.name === 'learning-item' && to.params.skill === session.skill &&
      session.index.has(Number(to.params.id))) learning.prefetch(session)
})
useNextLayer(() => !!unit.value && !loading.value, (queue, page) => {
  const session = learning.loaded(id)
  if (!session) return
  page('learning-item')
  queue.add('details', signal => learning.prefetch(session, signal),
    to => to.name === 'learning-item' && to.params.skill === session.skill &&
      session.index.has(Number(to.params.id)))
})
let seq=0
async function load(){
  const n=++seq
  loading.value=true
  error.value=''
  try{
    const session = await learning.open(id)
    if(n!==seq)return
    unit.value = session.unit
    rows.value = session.rows
    resume.value = session.last ?? session.unit.last_item_id
  }catch(e){if(n===seq)error.value=e.message}
  finally{if(n===seq)loading.value=false}
}
function toggle(row, field) { return update(unit.value.skill, row, field) }
onMounted(async () => {
  if (!cached) await load()
  if (route.hash === '#unit-practice') {
    await nextTick()
    jumpToPractice()
  }
})
onBeforeUnmount(()=>seq++)
</script>
<template>
  <PageState :loading="loading" :error="error" @retry="load">
    <template v-if="unit">
      <LearningPanel :rows="rows" :skill="unit.skill" :personal="personal"
        :title="unit.level+' · '+learningNames[unit.skill]+' · '+unit.title"
        :back="catalogPath(unit.skill,unit.level,auth.level)" :error="saveError" @toggle="toggle">
        <template #actions>
          <button v-if="unit.question_count" class="secondary" @click="jumpToPractice">单元练习<span class="wide"> · {{unit.question_count}} 题</span></button>
          <RouterLink v-if="nextItem" class="primary button" :to="itemPath(unit.skill,nextItem.id)">
            {{personal && (resume||learned<rows.length)?'继续学习':'从头学习'}}<span class="wide"> →</span>
          </RouterLink>
        </template>
        <template #intro>
          <p v-if="unit.description" class="pre muted">{{unit.description}}</p>
          <p v-if="unit.level!==auth.level" class="muted">当前内容属于 {{unit.level}}，目标等级仍为 {{auth.level}}。</p>
          <p v-if="!personal"><RouterLink :to="{name:'login',query:{next:route.fullPath}}">登录后标记已学习及收藏 →</RouterLink></p>
        </template>
        <section id="unit-practice" class="learning-overview"><h2>单元练习</h2><p>共 {{unit.question_count}} 题，按教材的大题和小题顺序作答。不限时，确认后立即判分。</p><p v-if="personal&&unit.practice_count" class="muted">已交卷 {{unit.practice_count}} 次 · 最近正确率 {{unit.latest_accuracy_percent==null?'—':unit.latest_accuracy_percent+'%'}} · 最高 {{unit.best_accuracy_percent==null?'—':unit.best_accuracy_percent+'%'}}</p><p v-if="practiceError" class="error" role="alert">{{practiceError}}</p><div class="learning-actions"><button class="primary" :disabled="!unit.question_count||practiceBusy" @click="start('unit',unit.id,unit.level)">{{practiceBusy?'正在准备…':unit.active_attempt_id?'继续单元练习':'开始单元练习'}}</button><span v-if="!unit.question_count" class="muted">暂无已发布的单元题目</span></div></section>
      </LearningPanel>
    </template>
  </PageState>
</template>
<style scoped>
#unit-practice{border-top:1px solid var(--line);padding-top:20px;scroll-margin-top:var(--exam-height)}
@media(max-width:440px){.wide{display:none}}
</style>
