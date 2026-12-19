<script setup>
import { computed, ref, onMounted, watch } from 'vue'
import { stateOptions, filterItems } from '../utils/learning.js'
import LearningItemList from './LearningItemList.vue'
import { useListMemory } from '../composables/useListMemory.js'
import { auth } from '../stores/auth.js'
import LearningToolbar from './LearningToolbar.vue'
import PaperFrame from './PaperFrame.vue'

const props = defineProps({
  rows: { type: Array, required: true },
  skill: { type: String, required: true },
  title: String, back: String, error: String,
  personal: Boolean, busy: { default: null }, showUnit: Boolean,
  initialState: { type: String, default: 'all' }
})
defineEmits(['toggle'])
const state = ref(Object.hasOwn(stateOptions, props.initialState) ? props.initialState : 'all')
const search = ref('')
const searching = ref(false)
const modes={full:'完整模式',meaning:'隐藏释义',reading:'隐藏读音',ja:'日语自测',zh:'中文自测'}
const key='sakura.display.'+(auth.state.user?.id||'guest')+'.'+props.skill
const mode=ref('full')
try{
  const value=localStorage.getItem(key)
  if(Object.hasOwn(modes,value))mode.value=value
}catch{}
watch(mode,v=>{try{localStorage.setItem(key,v)}catch{}})
const restore=useListMemory({state,search,searching,mode})
onMounted(restore)
const filtered = computed(() => filterItems(props.rows, state.value, search.value))
const summary = computed(() => {
  const total = props.rows.length
  if (!props.personal) return total + ' 个知识点'
  const learned = props.rows.filter(row => row.is_learned).length
  const stars = props.rows.filter(row => row.is_favorite).length
  return '已学习 ' + learned + ' / ' + total + ' · 已收藏 ' + stars
})
</script>
<template>
  <PaperFrame collapsible :title="title" :subtitle="summary">
    <template #controls>
      <RouterLink :to="back">← <span class="wide">单元</span>列表</RouterLink>
      <slot name="actions"/>
      <LearningToolbar :personal="personal" :modes="modes" :count="filtered.length"
        v-model:state="state" v-model:mode="mode" v-model:search="search" v-model:searching="searching"/>
    </template>
    <template #notice><p v-if="error" class="error" role="alert">{{error}}</p></template>
    <div class="exam-paper learning-list">
      <slot name="intro"/>
      <p v-if="!filtered.length" class="state">没有符合条件的知识点。</p>
      <LearningItemList :rows="filtered" :skill="skill" :personal="personal" :busy="busy"
        :show-unit="showUnit" :mode="mode" @toggle="(row,key)=>$emit('toggle',row,key)"/>
      <slot/>
    </div>
  </PaperFrame>
</template>
<style scoped>
.error{flex-basis:100%;margin:0}
@media(max-width:380px){.wide{display:none}}
</style>
