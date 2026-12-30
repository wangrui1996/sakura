<script setup>
defineProps({ title: { type: String, required: true }, card: Boolean })
</script>

<template>
  <article :class="card ? 'panel paper-card' : 'list-row'">
    <div class="entry-info">
      <small v-if="$slots.caption"><slot name="caption" /></small>
      <h3 lang="ja">{{ title }}</h3>
      <small><slot /></small>
    </div>
    <div v-if="$slots.status" class="entry-status"><slot name="status" /></div>
    <div class="links"><slot name="actions" /></div>
  </article>
</template>

<style scoped>
.entry-info{flex:1 1 250px;min-width:0;overflow-wrap:anywhere}
h3{font:600 20px/1.6 var(--mincho);margin:4px 0;line-break:strict}
.list-row,.links{display:flex;align-items:center;gap:14px;flex-wrap:wrap}
.entry-status{min-width:0;overflow-wrap:anywhere}
@media(max-width:600px){
  .entry-info{flex-basis:100%}
  .list-row .links{margin-left:auto}
}
</style>
