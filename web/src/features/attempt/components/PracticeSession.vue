<script setup>
import {computed,ref} from 'vue'
import {useTypeNames} from '../composables/useAttempt.js'
import {useAnswerSummary} from '../composables/useQuestionNavigation.js'
import {canAnswer} from '../../../utils/domain.js'
import {applyGrade} from '../composables/usePracticeAnswer.js'
import {useRequestScope} from '../../../composables/useRequestScope.js'
import {ask} from '../../../stores/feedback.js'
import QuestionReview from './QuestionReview.vue'
const props=defineProps({initial:Object,service:Object,local:Boolean})
const emit=defineEmits(['finished'])
const attempt=ref(props.initial),busy=ref(false),error=ref('')
const typeNames=useTypeNames(attempt)
const {answered}=useAnswerSummary(computed(()=>attempt.value.items))
const {signal}=useRequestScope()
async function refresh(){
  const data=await props.service.load(signal)
  if(signal.aborted)return
  if(data.status==='submitted')emit('finished',data)
  else attempt.value=data
}
async function perform(operation){
  if(busy.value || signal.aborted)return
  busy.value=true
  error.value=''
  try {await operation()}
  catch(e){error.value=e.message}
  finally{busy.value=false}
}
function confirm(item,option){
  if(option==null || !canAnswer(attempt.value,item))return
  return perform(async()=>{
    try{
      const grade=await props.service.answer(item.id,option)
      if(!signal.aborted)applyGrade(item,option,grade,attempt.value.summary)
    }catch(e){
      await refresh()
      throw e
    }
  })
}
async function submit(){
  if(busy.value || !await ask(`确认交卷？目前已答 ${answered.value} / ${attempt.value.summary.total} 题，未作答题目将记为未答。`))return
  return perform(async()=>{
    const result=await props.service.submit(signal)
    if(!signal.aborted) emit('finished',result)
  })
}
</script>
<template>
  <QuestionReview :attempt="attempt" :type-names="typeNames" :is-guest="local" :busy="busy" @confirm="confirm">
    <div class="panel progress-panel">
      <div><strong>作答进度 {{answered}} / {{attempt.summary.total}}</strong>
        <progress :max="attempt.summary.total||1" :value="answered"></progress>
      </div>
      <button class="primary" :disabled="busy" @click="submit">交卷</button>
    </div>
    <p v-if="error" class="error" role="alert">{{error}} <button class="text-button" @click="perform(refresh)">刷新</button></p>
  </QuestionReview>
</template>
