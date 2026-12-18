<script setup>
import { computed } from 'vue'
import { promptParts } from '../utils/examPaper.js'

const props = defineProps({ item: Object, text: String, highlight: String, standalone: Boolean })
const parts = computed(() => {
  if (props.item) return promptParts(props.item, props.standalone)
  const text = props.text || ''
  if (!props.highlight) return [{value:text}]
  return text.split(props.highlight).flatMap((value,i) => i
    ? [{value:props.highlight, underline:true}, {value}] : [{value}])
})
</script>
<template>
  <span v-if="parts.length" class="japanese-text pre" lang="ja"><span
    v-for="(part,k) in parts" :key="k" :class="{target:part.underline}">{{part.value}}</span></span>
</template>
<style scoped>
.japanese-text{font-family:var(--mincho);line-height:1.9;line-break:strict;overflow-wrap:anywhere}
.target{text-decoration:underline;text-underline-offset:.22em;text-decoration-thickness:1px}
</style>
