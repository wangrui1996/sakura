<script setup>
import { useChanges } from '../stores/mutations.js'
import { ref, shallowRef, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRoute } from 'vue-router'
import { auth } from '../stores/auth.js'
import { learningNames, learningLevel, catalogPath, stateOptions } from '../utils/learning.js'
import { useLearningSession } from '../composables/useLearningSession.js'
import { useItemProgress } from '../composables/useItemProgress.js'
import LearningPanel from '../components/LearningPanel.vue'

const learning = useLearningSession()
const route = useRoute(), skill = route.params.skill, level = learningLevel(route.query.level, auth.level)
const state = ref(Object.hasOwn(stateOptions, route.query.state) ? route.query.state : 'all')
const entry = shallowRef(null), loading = ref(true), error = ref('')
const { error:saveError, update } = useItemProgress()
let seq = 0
async function load() {
  const ticket = ++seq
  loading.value = true
  error.value = ''
  try {
    const result = await learning.collectionFor(skill, level, state.value)
    if (seq === ticket) entry.value = result
  } catch (e) {
    if (seq === ticket) error.value = e.message
  } finally {
    if (seq === ticket) loading.value = false
  }
}
useChanges(event=>{
  if (event.kind===skill && event.level===level && (event.remote || event.detached)) load()
})
onMounted(() => {
  watch(state, load)
  load()
})
onBeforeUnmount(() => { seq++ })
</script>
<template>
  <LearningPanel v-model:state="state" :rows="entry?.rows || []" :counts="entry?.summary"
    :loading="loading" :load-error="error" @retry="load" :skill="skill" personal show-unit
    :title="level+' · 我的'+learningNames[skill]" :back="catalogPath(skill,level,auth.level)"
    :error="saveError" @toggle="(row,field)=>update(skill,row,field)"/>
</template>
