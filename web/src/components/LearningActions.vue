<script setup>
import NavIcon from './NavIcon.vue'
defineProps({ row: {type:Object,required:true}, busy:Boolean })
defineEmits(['toggle'])
</script>
<template>
  <div class="marks" role="group" :aria-label="row.word || row.pattern">
    <button :disabled="busy" :aria-pressed="!!row.is_learned" aria-label="已学习"
      :title="row.is_learned?'取消已学习':'标记已学习'" @click="$emit('toggle','is_learned')">
      <NavIcon :name="row.is_learned?'check':'circle'"/>
    </button>
    <button class="favorite" :disabled="busy" :aria-pressed="!!row.is_favorite" aria-label="收藏"
      :title="row.is_favorite?'取消收藏':'收藏'" @click="$emit('toggle','is_favorite')">
      <NavIcon name="star"/>
    </button>
  </div>
</template>
<style scoped>
.marks{display:flex;flex:none}
button{width:42px;height:44px;padding:0;color:#748078;background:none}
button:hover{background:var(--green-light)}
button[aria-pressed=true]{color:var(--green)}
button[aria-pressed=true] svg{fill:var(--green-light);stroke-width:2.2}
.favorite[aria-pressed=true] svg{color:#a66a10;fill:var(--gold);stroke-width:1.4}
</style>
