<script setup>
import PaperHeading from './PaperHeading.vue'
import QuestionItem from './QuestionItem.vue'
import AnswerExplanation from './AnswerExplanation.vue'
defineProps({
  items:Array, paper:Object, personal:Boolean, loading:Boolean, locked:Boolean, unit:Boolean,
  active:{type:Array,default:()=>[]}, dockHeight:{type:Number,default:0}, audio:Boolean
})
const emit=defineEmits(['favorite','confirm','listen','manual','knowledge'])
function again(row){
  row.result=null
  row.draft=null
  row.selected_option_id=null
}
function readAgain(id){
  emit('manual')
  document.getElementById('exercise-'+id)?.scrollIntoView({block:'start'})
}
</script>
<template>
    <div v-if="items.length" class="exam-paper" lang="ja" :style="{'--dock-height':dockHeight+'px'}">
      <article v-for="(row,i) in paper.rows" :key="row.id" :id="'exercise-'+row.id"
        class="question-panel exercise" :data-item="row.id" :class="{listening:active.includes(row.id)}">
        <PaperHeading v-if="row.startsGroup" :title="paper.numbers.byId.get(row.id).title" :instructions="row.instructions"/>
        <QuestionItem stream :item="row" :number="paper.numbers.byId.get(row.id)" :selected="row.draft"
          :material-visible="!row.shared" :personal="personal" :favorite="row.favorite" :fav-busy="row.favBusy"
          @favorite="$emit('favorite',items[i])" :disabled="!!row.result || row.busy || locked" @choose="items[i].draft=$event">
          <button v-if="row.shared && row.skill!=='listening'" lang="zh" class="text-button" @click="readAgain(items[row.materialStart].id)">↑ 回看材料</button>
          <button v-if="audio && row.audio_clips.length" lang="zh" class="text-button" @click="$emit('listen',row.id)">从本题听</button>
        </QuestionItem>
        <AnswerExplanation v-if="row.result" :collapse-correct="unit" :item="row" :guest="!personal" :personal="personal" lang="zh"/>
        <div class="actions" lang="zh">
          <button v-if="row.result && row.has_points" class="text-button point-link" @click="$emit('knowledge',row)">关联知识点 ›</button>
          <small v-if="row.first" class="muted">首次{{row.first==='correct'?'正确':'错误'}} · 重做不影响首次成绩</small>
          <button v-if="row.result" class="secondary" :disabled="locked" @click="again(items[i])">重新作答</button>
          <button v-else class="primary" :disabled="!row.draft || row.busy || loading || locked" @click="$emit('confirm',items[i])">确认答案</button>
        </div>
        <p v-if="row.error" role="alert" class="error">{{row.error}}</p>
      </article>
    </div>
</template>
<style scoped>
.point-link{margin-right:auto}
.exercise{scroll-margin-top:calc(var(--exam-height) + var(--dock-height) + 12px)}
.actions{display:flex;flex-wrap:wrap;align-items:center;justify-content:flex-end;gap:12px}
.actions button{padding:7px 14px;font-size:14px}
</style>
