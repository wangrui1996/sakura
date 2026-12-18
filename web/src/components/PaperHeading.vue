<script setup>
defineProps({title:String,instructions:String})
</script>
<template>
  <div class="heading" lang="ja">
    <strong>{{title}}</strong>
    <p v-if="instructions" class="pre">{{instructions}}</p>
  </div>
</template>
<style scoped>
.heading{display:flex;align-items:baseline;gap:18px;margin:18px 0 8px;border-bottom:1px solid #adb5b1;padding-bottom:12px;font-family:var(--mincho)}
.heading strong{white-space:nowrap;font-size:20px;letter-spacing:.04em}
.heading p{margin:6px 0 0;line-height:1.8}
@media(max-width:680px){.heading{display:block}}
</style>
