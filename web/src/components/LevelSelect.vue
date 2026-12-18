<script setup>
import { ref } from 'vue'
import { auth } from '../stores/auth.js'
import { levels } from '../utils/domain.js'
defineProps({disabled:Boolean})
const emit=defineEmits(['error'])
const changing=ref(false)
async function change(event){
  const select=event.target
  changing.value=true
  emit('error','')
  try{await auth.changeLevel(select.value)}
  catch(e){select.value=auth.level;emit('error',e.message)}
  finally{changing.value=false}
}
</script>
<template>
  <label>目标等级 <select :value="auth.level" :disabled="changing || disabled" @change="change">
    <option v-for="level in levels" :key="level">{{level}}</option>
  </select></label>
</template>
