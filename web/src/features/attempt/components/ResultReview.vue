<script setup>
import {ref,toRef} from 'vue'
import {useRouter} from 'vue-router'
import {api} from '../../../api/client.js'
import {duration} from '../../../utils/domain.js'
import {guest,guestDetail} from '../services/guestAttempt.js'
import {useRequestScope} from '../../../composables/useRequestScope.js'
import {useTypeNames} from '../composables/useAttempt.js'
import QuestionReview from './QuestionReview.vue'
import AttemptSummary from './AttemptSummary.vue'
const props=defineProps({attempt:Object,isGuest:Boolean})
const emit=defineEmits(['repeat'])
const typeNames=useTypeNames(toRef(props,'attempt'))
const reads=useRequestScope(),router=useRouter()
const busy=ref(false),actionError=ref('')
async function retryWrong(){
  if(busy.value)return
  busy.value=true
  actionError.value=''
  try{
    const a=props.attempt
    if(!props.isGuest){
      const next=await api.start({mode:'unit_practice',unit_id:a.unit_id,wrong_from:a.id})
      if(!reads.signal.aborted)await router.push('/attempts/'+next.id)
    }else{
      const questions=a.items.filter(q=>q.result==='wrong').map(q=>({
        ...q,correct_option_id:null,first:null,initialOption:null,draft:null
      }))
      guest.start({level:a.level,mode:a.mode,source:a,questions})
      Object.assign(guest.get(),{unit_skill:a.unit_skill,unit_title:a.unit_title,started_at:new Date().toISOString(),practice_filter:{wrong_from:true}})
      emit('repeat',guestDetail(guest.get()))
      window.scrollTo(0,0)
    }
  }catch(e){actionError.value=e.message}
  finally{busy.value=false}
}
</script>
<template>
  <QuestionReview :attempt="attempt" :type-names="typeNames" :is-guest="isGuest" :busy="busy">
    <AttemptSummary :attempt="attempt" :type-names="typeNames" />
<div v-if="attempt.mode==='unit_practice'" class="learning-actions">
  <span class="muted">{{attempt.unit_title}} · 首次成绩 <template v-if="attempt.submitted_at">· 用时 {{duration(Date.parse(attempt.submitted_at)-Date.parse(attempt.started_at))}}</template></span>
  <button v-if="attempt.summary.wrong" class="primary" :disabled="busy" @click="retryWrong">仅重练错题（{{attempt.summary.wrong}}）</button>
</div>
    <p v-if="actionError" role="alert" class="error">{{actionError}}</p>
  </QuestionReview>
</template>
