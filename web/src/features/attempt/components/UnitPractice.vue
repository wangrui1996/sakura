<script setup>
import {useUnitPractice} from '../composables/useUnitPractice.js'
import {computed,ref} from 'vue'
import {percent,skills} from '../../../utils/domain.js'
import {unitPath} from '../../../utils/learning.js'
import {practicePaper} from '../../../utils/practicePaper.js'
import PaperFrame from '../../../components/PaperFrame.vue'
import PracticeStream from '../../../components/PracticeStream.vue'
import KnowledgeDrawer from '../../../components/KnowledgeDrawer.vue'

const props=defineProps({attempt:Object,personal:Boolean,service:Object})
const emit=defineEmits(['finished'])
const {attempt:a,personal}=props
const question=ref(null)
const {items,summary,answered,saving,loading,restoring,ending,done,error,tail,more,finish,confirm,favorite}
  =useUnitPractice(a,personal,props.service,result=>emit('finished',result))
const paper=computed(()=>practicePaper(items.value,[],true))
</script>
<template>
  <PaperFrame :title="[a.level,skills[a.unit_skill],a.unit_title,a.practice_filter?.wrong_from?'错题重练':'单元练习'].filter(Boolean).join(' · ')"
    :subtitle="'已答 '+answered+' / '+summary.total+'　首次正确 '+summary.correct+'　正确率 '+percent(summary.correct,answered)">
    <template #controls>
      <RouterLink :to="unitPath(a.unit_id)">← 返回单元</RouterLink>
      <button class="primary" :disabled="saving || loading || ending || restoring" @click="finish">{{ending?'正在结算…':'结束练习'}}</button>
    </template>
    <template #notice>
      <progress :max="summary.total" :value="answered" aria-label="答题进度"/>
      <span v-if="error" role="alert" class="error">{{error}} <button class="text-button" @click="error=''">知道了</button></span>
    </template>
    <p v-if="!personal" class="muted">游客练习仅在本页保留，刷新或离开后进度会丢失。</p>
    <PracticeStream unit :personal="personal" :items="items" :paper="paper" :locked="ending || restoring"
      @confirm="confirm" @favorite="favorite" @knowledge="question=$event.question_id"/>
    <div class="tail">
      <span v-if="loading||restoring||ending" role="status">{{restoring?'正在恢复练习…':ending?'正在结算…':'正在加载…'}}</span>
      <button v-else-if="error && !done" class="secondary" @click="more">重试加载</button>
      <button v-else-if="!done" ref="tail" class="secondary" @click="more">继续加载 ↓</button>
      <span v-else>已加载全部 {{summary.total}} 题 · {{summary.total-answered}} 题未确认</span>
    </div>
    <KnowledgeDrawer v-if="question" :question="question" :attempt="a" :personal="personal" @close="question=null"/>
  </PaperFrame>
</template>
<style scoped>
progress{display:block;width:100%;height:4px;accent-color:var(--green);margin:0}
.tail{text-align:center;padding:24px 0;color:var(--muted)}
</style>
