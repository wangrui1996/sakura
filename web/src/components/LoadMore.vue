<script setup>
import {usePageTail} from '../composables/usePageTail.js'
const props=defineProps({list:{type:Object,required:true},auto:Boolean})
const tail=usePageTail(()=>{if(props.auto)props.list.next()})
</script>
<template>
  <div v-if="list.error || list.loading || list.cursor" class="page-tail" aria-live="polite">
    <span v-if="list.loading">加载中…</span>
    <template v-else-if="list.error">
      <span class="error">{{list.error}}</span>
      <button class="secondary" @click="list.next()">重试</button>
    </template>
    <button v-else ref="tail" class="secondary" @click="list.next()">加载更多</button>
  </div>
</template>
<style scoped>
.page-tail{display:flex;justify-content:center;align-items:center;gap:12px;padding:16px;color:var(--muted)}
</style>
