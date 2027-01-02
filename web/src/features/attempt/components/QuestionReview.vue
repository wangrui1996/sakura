<script setup>
import {computed,toRef} from 'vue'
import {auth} from '../../../stores/auth.js'
import {useFavorite} from '../../../composables/useFavorite.js'
import {useQuestionNavigation} from '../composables/useQuestionNavigation.js'
import {canAnswer,isExam,modes} from '../../../utils/domain.js'
import {learningReturn} from '../../../utils/learning.js'
import {practiceLink,practiceSummary} from '../../../utils/practice.js'
import {paperName} from '../../../utils/exam.js'
import QuestionItem from '../../../components/QuestionItem.vue'
import AnswerExplanation from '../../../components/AnswerExplanation.vue'
const props=defineProps({attempt:Object,isGuest:Boolean,typeNames:Object,busy:Boolean})
const emit=defineEmits(['confirm'])
const {items,visible,currentId,current,index,draft,groups,showWrong,numberOf,select,move}=useQuestionNavigation(toRef(props,'attempt'))
const {toggle}=useFavorite(items,()=>props.attempt.level)
const submitted=computed(()=>props.attempt.status==='submitted')
const writable=computed(()=>canAnswer(props.attempt,current.value))
const exam=computed(()=>isExam(props.attempt.mode))
const returnToLearning=computed(()=>learningReturn(props.attempt))
const currentType=computed(()=>props.typeNames[current.value?.type_code]||current.value?.type_code||'')
</script>
<template>
  <div class="page-heading">
    <RouterLink v-if="returnToLearning" :to="returnToLearning">← 返回学习内容</RouterLink>
    <p class="eyebrow" lang="ja">{{submitted?'結果と解説':'練習問題'}}</p>
    <h1>{{exam ? paperName(attempt) : attempt ? `${attempt.level} · ${modes[attempt.mode]}` : '练习详情'}}</h1>
    <p v-if="attempt?.without_listening">本次仅统计非听力题，听力未计入成绩。</p>
    <p v-if="attempt?.practice_filter?.scope" class="muted">{{ practiceSummary(attempt.practice_filter,typeNames) }}</p>
    <p>{{submitted?(isGuest?'查看本次判分结果，登录后练习可查看解析。':'查看判分结果、听力原文和答案解析。'):exam?'考试期间不显示正确答案，交卷后统一判分。':isGuest?'选择答案后确认，立即显示判分。':'选择答案后确认，立即显示判分与解析。'}}</p>
    <p v-if="isGuest" class="muted">游客模式 · {{exam?'浏览器计时 · ':''}}本次成绩仅在当前页面显示，刷新或离开后不保留。</p>
  </div>
  <slot/>
  <div class="attempt-grid">
    <div class="panel question-panel study-paper" v-if="current" :key="current.id">
      <header class="study-heading">
        <strong v-if="current.group" lang="ja">{{current.group}}</strong>
        <span v-if="!current.group || !current.group.includes(currentType)">{{currentType}}</span>
      </header>
      <p v-if="current.instructions" class="pre instructions" lang="ja">{{current.instructions}}</p>
      <QuestionItem :item="current" :number="numberOf(current)" :selected="draft"
      :personal="!isGuest && !!auth.state.user" :favorite="current.favorite"
      :disabled="!writable||busy"
      @choose="draft=$event" @favorite="toggle(current)" />
      <div v-if="!submitted&&writable&&!exam" class="answer-actions">
        <button class="primary" :disabled="draft==null||busy" @click="emit('confirm',current,draft)">{{busy?'提交中…':'确认答案'}}</button>
      </div>
      <p v-if="!submitted&&!writable&&!current.result" class="muted">本题已锁定，不能修改答案。</p>
      <AnswerExplanation v-if="current.result!=null" :item="current" :guest="isGuest" :personal="!!auth.state.user" />
      <div class="question-nav">
        <button class="secondary" :disabled="index<=0||busy" @click="move(-1)">← 上一题</button>
        <button class="secondary" :disabled="index>=visible.length-1||busy" @click="move(1)">下一题 →</button>
      </div>
    </div>
    <div v-else class="panel state">{{submitted?'没有符合条件的题目。':'暂无试题。'}}</div>
    <aside class="panel answer-sheet">
      <h2>答题卡</h2>
      <label v-if="submitted" class="check-label">
        <input type="checkbox" :checked="showWrong" @change="showWrong=!showWrong">
         仅看错题及未答
      </label>
      <div v-for="group in groups" :key="group.items[0].id" class="sheet-group">
        <strong v-if="group.label" class="sheet-label">{{group.label}}</strong>
        <div class="answer-grid">
          <button v-for="item in group.items" :key="item.id" :class="[item.result|| (item.selected_option_id!=null?'done':''), {current:item.id===currentId}]" :disabled="busy" @click="select(item)" :aria-current="currentId===item.id?'step':undefined">{{numberOf(item).number}}</button>
        </div>
      </div>
      <p class="muted">{{submitted?'绿色：正确；红色：错误；灰色：未答。':'绿色代表正确，红色代表错误。'}}</p>
      <RouterLink v-if="submitted && attempt.practice_filter?.scope" class="primary button retry-practice" :to="practiceLink(attempt)">{{attempt.practice_filter.random || isGuest ? '按相同条件再练' : '继续专项训练'}}</RouterLink>
      <RouterLink v-if="submitted&&isGuest" class="secondary button" to="/">返回首页</RouterLink>
      <RouterLink v-else-if="submitted" class="secondary button" to="/history">返回学习记录</RouterLink>
    </aside>
  </div>
</template>
<style scoped>
.study-paper{container:practice / inline-size;min-width:0;grid-template-columns:minmax(0,1fr);border-radius:6px;gap:20px;overflow-wrap:anywhere}
.study-heading{display:flex;flex-wrap:wrap;align-items:baseline;gap:12px;padding-bottom:12px;border-bottom:1px solid #adbbb3;color:var(--green)}
.study-heading strong{font-size:21px}
.instructions{line-height:1.9}
.question-nav{border-top:1px solid var(--line);padding-top:16px}


.sheet-group + .sheet-group{margin-top:16px}
.sheet-label{display:block;font-size:13px;margin:8px 0;color:var(--muted)}
.answer-grid button{min-width:0;overflow-wrap:anywhere}
.retry-practice{margin-bottom:10px}
</style>
