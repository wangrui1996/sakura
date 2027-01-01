<script setup>
import { ref } from 'vue'
import VirtualList from './VirtualList.vue'
import { registerList } from '../composables/useListMemory.js'
import {useRoute} from 'vue-router'
import {itemPath} from '../utils/learning.js'
import LearningActions from './LearningActions.vue'
import RevealText from './RevealText.vue'
const props=defineProps({rows:Array,skill:String,personal:Boolean,showUnit:Boolean,mode:{default:'full'}})
defineEmits(['toggle'])
const list = ref(null)
registerList(props.skill, list)
const route=useRoute()
const detail=id=>({path:itemPath(props.skill,id),query:{from:route.fullPath}})
</script>
<template>
  <VirtualList ref="list" class="learning-list" :rows="rows" :estimate="showUnit ? 110 : 86" v-slot="{row}">
    <article class="learning-row" :id="'entry-'+skill+'-'+row.id" :class="{learned:row.is_learned}">
      <div class="learning-row-main" :class="skill">
        <RouterLink class="number mono" :to="detail(row.id)" :aria-label="'查看详情 '+row.source_no">{{row.source_no}}</RouterLink>
        <div class="word">
          <small v-if="showUnit">{{row.unit_title}}</small>
          <RevealText :hidden="mode==='zh'" label="日语"><strong lang="ja">{{row.word||row.pattern}}</strong></RevealText>
        </div>
        <span v-if="skill==='vocabulary'||row.reading" class="reading" lang="ja">
          <RevealText v-if="row.reading||row.accent||row.part_of_speech" :hidden="['reading','ja','zh'].includes(mode)" :reset="mode" label="读音">
            {{[row.reading,row.accent,row.part_of_speech].filter(Boolean).join(' · ')}}
          </RevealText>
        </span>
        <span class="pre meaning"><RevealText :hidden="['ja','meaning'].includes(mode)" :reset="mode" label="释义">{{row.meaning}}</RevealText></span>
      </div>
      <LearningActions v-if="personal" :row="row" @toggle="$emit('toggle',row,$event)"/>
    </article>
  </VirtualList>
</template>
<style scoped>
.learning-row{position:relative;scroll-margin-top:calc(var(--exam-height,0px) + 10px)}
.number::after{content:"";position:absolute;inset:0}
.learning-row :deep(button){position:relative}
.learning-row.returned{background:#edf5ef;box-shadow:inset 3px 0 var(--green)}
.learning-row{display:flex;align-items:center;gap:10px;border-bottom:1px solid var(--line);padding:0 10px;margin:0 -10px}

.learning-row:focus-within,.learning-row:hover{background:#f4f8f4}
.learning-row-main{flex:1;min-width:0;display:grid;align-items:center;gap:4px 16px;grid-template-columns:4em 1fr 1.2fr 1.6fr;color:var(--ink);padding:17px 0;text-decoration:none}
.grammar:not(:has(.reading)){grid-template-columns:4em 1fr 1.4fr}
.learning-row-main>*{min-width:0;overflow-wrap:anywhere}
.number{font-size:13px;color:var(--green);font-weight:600}
.word strong{font-size:21px;line-height:1.55}
.reading,.meaning{color:#4a5a50;line-height:1.8}
.learned .word,.learned .number{color:#627268}
.learning-row-main:hover strong{color:var(--green);text-decoration:underline;text-underline-offset:4px}
@media(max-width:700px){
  .learning-row{gap:2px}
  .learning-row-main,.grammar:not(:has(.reading)){grid-template-columns:auto minmax(0,1fr);gap:0 8px;padding:12px 0}
  .number{max-width:4em;font-size:11px}
  .word strong{font-size:19px}
  .reading,.meaning{grid-column:1/-1;font-size:14px}
  .reading{color:var(--muted)}
}
</style>
