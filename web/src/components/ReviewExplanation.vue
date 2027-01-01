<script setup>
import { useRequestScope } from '../composables/useRequestScope.js'
const reads = useRequestScope()
import {ref} from 'vue'
import {api} from '../api/client.js'
import AnswerExplanation from './AnswerExplanation.vue'
const props=defineProps({id:Number})
const data=ref(null),loading=ref(false),error=ref('')
async function open(event){
  if(!event.target.open || data.value || loading.value)return
  loading.value=true;error.value=''
  try{data.value=await api.mistakeExplanation(props.id,reads.signal)}
  catch(e){error.value=e.message}
  finally{loading.value=false}
}
</script>
<template>
  <details @toggle="open">
    <summary>查看上次错答解析</summary>
    <p v-if="error" role="alert">{{error}}</p>
    <p v-else-if="loading">正在读取解析…</p>
    <AnswerExplanation v-if="data" :item="data" personal/>
  </details>
</template>
<style scoped>
details{width:100%}
summary{cursor:pointer;color:var(--green);font-size:14px}
</style>
