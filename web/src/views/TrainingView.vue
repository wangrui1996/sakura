<script setup>
import {access} from '../stores/access.js'
import BenefitHint from '../components/BenefitHint.vue'

import {usePageTail} from '../composables/usePageTail.js'
import PracticeStream from '../components/PracticeStream.vue'
import {ask} from '../stores/feedback.js'
import { computed, ref } from 'vue'
import { usePractice } from '../composables/usePractice.js'
import { modes, percent } from '../utils/domain.js'
import { practicePaper } from '../utils/practicePaper.js'
import { usePracticeAudio } from '../composables/usePracticeAudio.js'
import PaperFrame from '../components/PaperFrame.vue'
import PracticeControls from '../components/PracticeControls.vue'
import ExamAudio from '../features/attempt/components/ExamAudio.vue'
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
const tail=usePageTail(()=>{if(!saving.value)more()})
async function restart(){
  if(!items.value.length || await ask('结束本轮并重新抽题？已确认的首次成绩会保留。'))reload(false,true)
}
</script>
<template>
  <PaperFrame :title="[level,modes[mode],labels[filter.skill]].filter(Boolean).join(' · ')"
    :subtitle="`已答 ${answered} 题 · 首次正确率 ${percent(summary.correct,answered)}`">
    <template #controls>
      <button v-if="filter.question_id" class="primary" :disabled="loading||saving" @click="end">结束单题练习</button>
      <PracticeControls v-else :filter="filter" :personal="personal" :specialized="specialized" :types="types"
        :round="round" :disabled="loading||saving" :ready="ready" @end="end" @restart="restart"
        @defaults="reload(true)" @change="change"/>
    </template>
    <BenefitHint v-if="audioItems.length && !access.audio"/>
    <div v-if="audioItems.length && access.audio" class="audio-dock" ref="dock">
      <ExamAudio practice :key="round" ref="player" :items="audioItems" :following="follow"
        @position="position" @locate="locate"/>
    </div>
    <PracticeStream :items="items" :paper="paper" :personal="personal" :loading="loading" :audio="access.audio"
      :active="active" :dock-height="dockHeight" @manual="manual" @listen="player?.selectItem($event)"
      @confirm="confirm" @favorite="favorite"/>
    <div class="bottom">
      <template v-if="error"><p class="error" role="alert">{{error}}</p><button class="secondary" @click="ready?more():init()">重试</button></template>
      <span v-else-if="loading">正在加载…</span>
      <template v-else-if="done">
        <p>{{!items.length?'当前条件下暂无题目，请调整筛选条件。':items.every(i=>i.result)?'当前条件下的题目已练习完成。':'本轮题目已全部加载，可继续作答。'}}</p>
        <button v-if="items.length && !filter.question_id" class="secondary" :disabled="saving" @click="restart">再练一轮</button>
      </template>
      <button v-else-if="ready && !saving" ref="tail" class="secondary" @click="more()">加载更多</button>
    </div>
  </PaperFrame>
</template>
<style scoped>
.bottom{text-align:center;color:var(--muted);padding:24px 0}
</style>
