<script setup>
import { computed, watch, ref, onBeforeUnmount } from 'vue'
import { usePractice } from '../composables/usePractice.js'
import { modes, percent } from '../utils/domain.js'
import { practicePaper } from '../utils/practicePaper.js'
import { usePracticeAudio } from '../composables/usePracticeAudio.js'
import PaperFrame from '../components/PaperFrame.vue'
import PaperHeading from '../components/PaperHeading.vue'
import PracticeControls from '../components/PracticeControls.vue'
import ExamAudio from '../components/ExamAudio.vue'
import QuestionItem from '../components/QuestionItem.vue'
import AnswerExplanation from '../components/AnswerExplanation.vue'
const {personal,level,mode,specialized,types,filter,items,summary,answered,loading,saving,ready,done,error,
  init,more,reset,confirm,favorite,end}=usePractice()
const labels={vocabulary:'文字・語彙',grammar:'文法',reading:'読解',listening:'聴解'}
const round=ref(0)
const paper=computed(()=>practicePaper(items.value,types.value))
const {player,dock,dockHeight,active,follow,audioItems,position,locate,manual}=usePracticeAudio(paper,round,more)
function reload(defaults=false,restart=false){
  round.value++
  reset(defaults,restart)
}
function change(key,value){
  filter.value[key]=value
  reload()
}
function again(row){
  row.result=null
  row.draft=null
  row.selected_option_id=null
}
function readAgain(id){
  manual()
  document.getElementById('exercise-'+id)?.scrollIntoView({block:'start'})
}
const tail=ref(null)
const observer=new IntersectionObserver(entries=>{
  if(entries.some(e=>e.isIntersecting && e.target===tail.value) && !saving.value)more()
},{rootMargin:'300px'})
watch(tail,el=>{observer.disconnect();if(el)observer.observe(el)},{flush:'post'})
onBeforeUnmount(()=>observer.disconnect())
function restart(){
  if(!items.value.length || window.confirm('结束本轮并重新抽题？已确认的首次成绩会保留。'))reload(false,true)
}
</script>
<template>
  <PaperFrame :title="[level,modes[mode],labels[filter.skill]].filter(Boolean).join(' · ')"
    :subtitle="`已答 ${answered} 题 · 首次正确率 ${percent(summary.correct,answered)}`">
    <template #controls>
      <PracticeControls :filter="filter" :personal="personal" :specialized="specialized" :types="types"
        :round="round" :disabled="loading||saving" :ready="ready" @end="end" @restart="restart"
        @defaults="reload(true)" @change="change"/>
    </template>
    <div v-if="audioItems.length" class="audio-dock" ref="dock">
      <ExamAudio practice :key="round" ref="player" :items="audioItems" :following="follow"
        @position="position" @locate="locate"/>
    </div>
    <div v-if="items.length" class="exam-paper" lang="ja" :style="{'--dock-height':dockHeight+'px'}">
      <article v-for="(row,i) in paper.rows" :key="row.id" :id="'exercise-'+row.id"
        class="question-panel exercise" :class="{listening:active.includes(row.id)}">
        <PaperHeading v-if="row.startsGroup" :title="paper.numbers.byId.get(row.id).title" :instructions="row.instructions"/>
        <QuestionItem stream :item="row" :number="paper.numbers.byId.get(row.id)" :selected="row.draft"
          :material-visible="!row.shared" :personal="personal" :favorite="row.favorite" :fav-busy="row.favBusy"
          @favorite="favorite(items[i])" :disabled="!!row.result || row.busy" @choose="items[i].draft=$event">
          <button v-if="row.shared && row.skill!=='listening'" lang="zh" class="text-button" @click="readAgain(items[row.materialStart].id)">↑ 回看材料</button>
          <button v-if="row.audio_clips.length" lang="zh" class="text-button" @click="player.selectItem(row.id)">从本题听</button>
        </QuestionItem>
        <AnswerExplanation v-if="row.result" :item="row" :guest="!personal" :personal="personal" lang="zh"/>
        <div class="actions" lang="zh">
          <small v-if="row.first" class="muted">首次{{row.first==='correct'?'正确':'错误'}} · 重做不影响首次成绩</small>
          <button v-if="row.result" class="secondary" @click="again(items[i])">重新作答</button>
          <button v-else class="primary" :disabled="!row.draft || row.busy || loading" @click="confirm(items[i])">确认答案</button>
        </div>
        <p v-if="row.error" role="alert" class="error">{{row.error}}</p>
      </article>
    </div>
    <div class="bottom">
      <template v-if="error"><p class="error" role="alert">{{error}}</p><button class="secondary" @click="ready?more():init()">重试</button></template>
      <span v-else-if="loading">正在加载…</span>
      <template v-else-if="done">
        <p>{{!items.length?'当前条件下暂无题目，请调整筛选条件。':items.every(i=>i.result)?'当前条件下的题目已练习完成。':'本轮题目已全部加载，可继续作答。'}}</p>
        <button v-if="items.length" class="secondary" :disabled="saving" @click="restart">再练一轮</button>
      </template>
      <button v-else-if="ready && !saving" ref="tail" class="secondary" @click="more()">加载更多</button>
    </div>
  </PaperFrame>
</template>
<style scoped>
.actions{display:flex;flex-wrap:wrap;align-items:center;justify-content:flex-end;gap:12px}
.actions button{padding:7px 14px;font-size:14px}
.bottom{text-align:center;color:var(--muted);padding:24px 0}
</style>
