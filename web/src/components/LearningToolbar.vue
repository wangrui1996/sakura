<script setup>
import {ref,nextTick} from 'vue'
import NavIcon from './NavIcon.vue'
import {stateOptions} from '../utils/learning.js'
defineProps({personal:Boolean,modes:Object,count:Number})
const state=defineModel('state')
const mode=defineModel('mode')
const search=defineModel('search')
const searching=defineModel('searching')
const field=ref(null)
async function toggleSearch(){
  const open=!searching.value
  searching.value=open
  if (!open) search.value = ''
  await nextTick()
  if (searching.value) field.value?.focus()
}
</script>
<template>
      <div class="filters">
        <template v-if="personal">
          <div class="tabs" role="group" aria-label="学习状态">
            <button v-for="(label,key) in stateOptions" :key="key"
              :aria-pressed="state===key" @click="state=key">{{label}}</button>
          </div>
          <select v-model="state" aria-label="学习状态">
            <option v-for="(label,key) in stateOptions" :key="key" :value="key">{{label}}</option>
          </select>
        </template>
        <select v-model="mode" class="display" aria-label="显示模式">
          <option v-for="(label,k) in modes" :value="k" :key="k">{{label}}</option>
        </select>
        <button class="search-toggle text-button" :aria-expanded="searching" :aria-label="searching?'关闭搜索':'展开搜索'" @click="toggleSearch">
          <NavIcon :name="searching?'close':'search'"/>
        </button>
        <input ref="field" :class="{open:searching}" v-model="search" type="search" aria-label="搜索知识点" placeholder="搜索知识点" title="按编号、日语、读音或中文搜索">
        <small class="muted">{{count}} 项</small>
      </div>
</template>
<style scoped>
.filters,.tabs{display:flex;align-items:center;gap:14px}
.filters{flex:0 0 100%;min-width:0;border-top:1px solid var(--line);padding-top:8px}
.tabs button,.filters select{background:transparent;color:var(--ink);border:0;border-radius:0;padding:6px 3px}
.tabs button{border-bottom:3px solid transparent}
.tabs button[aria-pressed=true]{color:var(--green);font-weight:700;border-color:currentColor}
.filters select:not(.display){display:none}.filters .display{width:auto;color:var(--green);font-weight:600}
.filters input[type=search]{width:min(210px,25vw);min-height:36px;min-width:0;margin-left:auto;padding:6px 10px}
.filters small{white-space:nowrap}
.search-toggle{display:none}
@media(max-width:700px){
  .tabs{display:none}
  .filters{gap:4px;flex-wrap:wrap;padding-top:3px}
  .filters select:not(.display){display:block;width:auto;flex:none}
  .search-toggle{display:flex;margin-left:auto}
  .filters input[type=search]{display:none;flex:1;font-size:16px}
  .filters input.open{display:block}
  .filters:has(.open) .display,.filters:has(.open) small{display:none}
}
</style>
