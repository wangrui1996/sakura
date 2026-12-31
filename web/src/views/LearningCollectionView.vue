<script setup>
import { useLearningSession } from '../composables/useLearningSession.js'
import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { auth } from '../stores/auth.js'
import { learningNames, learningLevel, catalogPath } from '../utils/learning.js'
import { useItemProgress } from '../composables/useLearning.js'
import PageState from '../components/PageState.vue'
import LearningPanel from '../components/LearningPanel.vue'
const learning = useLearningSession()
const route=useRoute(),skill=route.params.skill,level=learningLevel(route.query.level,auth.level)
const rows=ref([]),loading=ref(true),error=ref('')
const {busy,error:saveError,update}=useItemProgress()
let seq=0
async function load(){const n=++seq;loading.value=true;error.value='';try{const data=await learning.collect(skill, level);if(n===seq)rows.value=data}catch(e){if(n===seq)error.value=e.message}finally{if(n===seq)loading.value=false}}
function toggle(row, field) { return update(skill, row, field) }
onMounted(load);onBeforeUnmount(()=>seq++)
</script>
<template>
  <PageState :loading="loading" :error="error" @retry="load">
    <LearningPanel :rows="rows" :skill="skill" personal show-unit
      :title="level+' · 我的'+learningNames[skill]" :back="catalogPath(skill,level,auth.level)"
      :initial-state="typeof route.query.state==='string' ? route.query.state : 'all'"
      :busy="busy" :error="saveError" @toggle="toggle"/>
  </PageState>
</template>
