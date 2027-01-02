<script setup>
import {defineAsyncComponent,ref,onBeforeUnmount} from 'vue'
import {useRouter,useRoute,onBeforeRouteLeave} from 'vue-router'
import {auth} from '../stores/auth.js'
import {ask} from '../stores/feedback.js'
import {isExam} from '../utils/domain.js'
import {guest} from '../features/attempt/services/guestAttempt.js'
import {hasExamEntry} from '../features/attempt/composables/useExamOwnership.js'
import {attemptService,passResult} from '../features/attempt/services/attemptService.js'
import {useAttempt} from '../features/attempt/composables/useAttempt.js'
import PageState from '../components/PageState.vue'
const Exam=defineAsyncComponent(()=>import('../features/attempt/components/ExamSession.vue'))
const Practice=defineAsyncComponent(()=>import('../features/attempt/components/PracticeSession.vue'))
const Unit=defineAsyncComponent(()=>import('../features/attempt/components/UnitPractice.vue'))
const Review=defineAsyncComponent(()=>import('../features/attempt/components/ResultReview.vue'))
const router=useRouter(), route=useRoute(), id=route.params.id
const local=route.name==='guest-practice'
const service=attemptService(id,local)
const examEntry=!local && hasExamEntry(auth.state.user?.session_scope,id)
const lost=ref(false)
const {data,loading,error,retry}=useAttempt(async signal=>{
  if(examEntry)return null
  try{
    const initial=await service.load(signal)
    if(!local && initial.status==='submitted' && !signal.aborted) finish(initial)
    return initial
  } catch(e){
    if(e.code!=='EXAM_SESSION_REPLACED')throw e
    lost.value=true
    return null
  }
})
function finish(result) {
  if(local){data.value=result;return}
  const clear=passResult(id,result)
  router.replace({name:'result',params:{id}}).then(failure=>{if(failure)clear()},clear)
}
onBeforeRouteLeave(()=>!local || !data.value || data.value.status==='submitted' ||
  ask('游客练习不会保存，离开后本次进度将丢失。确认离开？'))
onBeforeUnmount(()=>{if(local)guest.clear()})
</script>
<template>
  <PageState :loading="loading" :error="error" @retry="retry">
    <Review v-if="data?.status==='submitted'" :attempt="data" :is-guest="local" @repeat="data=$event"/>
    <Exam v-else-if="examEntry || lost || isExam(data?.mode)" :id="id" :initial="data" :lost="lost"
      :service="service" :local="local" @finished="finish"/>
    <Unit v-else-if="data?.mode==='unit_practice'" :attempt="data" :personal="!local" :service="service" @finished="finish"/>
    <Practice v-else-if="data" :initial="data" :service="service" :local="local" @finished="finish"/>
  </PageState>
  <RouterLink v-if="local && error" class="secondary button" to="/training/specialized">重新开始训练</RouterLink>
</template>
