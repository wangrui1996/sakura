<script setup>
import { abilities } from '../utils/records.js'
defineProps({rows:Array})
</script>
<template>
  <section class="panel"><h2>专项能力</h2>
    <div v-for="r in abilities(rows)" :key="r.skill" class="bar">
      <span>{{r.name}}</span><progress :aria-label="r.name" :value="r.correct" :max="r.total||1"/>
      <b>{{r.accuracy}}</b><small>{{r.total}} 题</small>
    </div>
  </section>
</template>
<style scoped>
.bar{display:grid;align-items:center;grid-template-columns:5em 1fr 4em 4em;gap:10px;margin-top:14px}
.bar b,.bar small{text-align:right;font-variant-numeric:tabular-nums}
.bar progress{height:8px;min-width:0}
@media(max-width:450px){.bar{font-size:13px;gap:4px;grid-template-columns:4em 1fr 4em 4em}}
</style>
