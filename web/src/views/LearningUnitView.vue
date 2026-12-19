<script setup>
import { computed, nextTick, ref, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { learningNames, itemPath, catalogPath } from '../utils/learning.js'
import { myItems, useItemProgress, useLearningPractice } from '../composables/useLearning.js'
import PageState from '../components/PageState.vue'
import LearningPanel from '../components/LearningPanel.vue'
const route=useRoute(), id=Number(route.params.id)
const unit=ref(null),rows=ref([]),loading=ref(true),error=ref(''),practiceStats=ref(null),statsError=ref('')
const personal=computed(()=>!!auth.state.user), learned=computed(()=>rows.value.filter(r=>r.is_learned).length)
const resume=ref(null)
const nextItem=computed(()=>rows.value.find(r=>r.id===resume.value)||rows.value.find(r=>!r.is_learned)||rows.value[0])
const {busy:saveBusy,error:saveError,update}=useItemProgress(), {busy:practiceBusy,error:practiceError,start}=useLearningPractice()
function jumpToPractice(){ document.getElementById('unit-practice')?.scrollIntoView({block:'center'}) }
let seq=0
async function load(){
  const n=++seq
  loading.value=true
  error.value=statsError.value=''
  practiceStats.value=null
  try{
    const u=await api.learningUnit(id)
    if(n!==seq)return
    const filters={level:u.level,skill:u.skill}
    const [data,stats]=await Promise.all([
      personal.value?myItems(u.skill,{level:u.level,unit_id:id}):api.learningItems(id),
      personal.value?api.learningProgress(filters).catch(e=>{statsError.value=e.message;return []}):[],
    ])
    if(n!==seq)return
    unit.value=u
    rows.value=data
    practiceStats.value=stats.find(r=>r.id===id)
    resume.value=practiceStats.value?.last_item_id
  }catch(e){if(n===seq)error.value=e.message}
  finally{if(n===seq)loading.value=false}
}
async function toggle(row,field){const changed=await update(unit.value.skill,row,field);if(changed)rows.value=rows.value.map(r=>r.id===changed.id?{...r,...changed}:r)}
onMounted(async () => {
  await load()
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
        :back="catalogPath(unit.skill,unit.level,auth.level)" :busy="saveBusy" :error="saveError" @toggle="toggle">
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
        <section id="unit-practice" class="learning-overview"><h2>单元练习</h2><p>共 {{unit.question_count}} 题，按教材的大题和小题顺序作答。不限时，确认后立即判分。</p><p v-if="personal&&practiceStats?.practice_count" class="muted">已交卷 {{practiceStats.practice_count}} 次 · 最近正确率 {{practiceStats.latest_accuracy_percent==null?'—':practiceStats.latest_accuracy_percent+'%'}} · 最高 {{practiceStats.best_accuracy_percent==null?'—':practiceStats.best_accuracy_percent+'%'}}</p><p v-if="statsError" class="error">练习统计暂不可用：{{statsError}}</p><p v-if="practiceError" class="error" role="alert">{{practiceError}}</p><div class="learning-actions"><button class="primary" :disabled="!unit.question_count||practiceBusy" @click="start('unit',unit.id,unit.level)">{{practiceBusy?'正在准备…':practiceStats?.active_attempt_id?'继续单元练习':'开始单元练习'}}</button><span v-if="!unit.question_count" class="muted">暂无已发布的单元题目</span></div></section>
      </LearningPanel>
    </template>
  </PageState>
</template>
<style scoped>
#unit-practice{border-top:1px solid var(--line);padding-top:20px;scroll-margin-top:var(--exam-height)}
@media(max-width:440px){.wide{display:none}}
</style>
