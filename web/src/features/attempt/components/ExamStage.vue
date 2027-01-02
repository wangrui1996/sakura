<script setup>
import { useAnswerSummary } from '../composables/useQuestionNavigation.js'
import { answerState,nextIssue } from '../model/examIssues.js'
import PaperFrame from '../../../components/PaperFrame.vue'
import { computed, provide, ref, watch } from 'vue'
import { clock, domain, domains, paperName, pendingSection, sectionTime } from '../../../utils/exam.js'

import { paperNumbers } from '../../../utils/examPaper.js'

const props = defineProps({
  controls:Object, readonly:Boolean, attempt: Object, now: Number, focused: Number, busy: Boolean, saving:Number, pending:Set, errors: Map, message: String,
})
const emit = defineEmits(['advance', 'jump', 'pause', 'retry'])
const numbers = computed(() => paperNumbers(props.attempt.items))
provide('paperNumbers', numbers)
const stage = computed(() => pendingSection(props.attempt))
const number = computed(() => props.attempt.sections.indexOf(stage.value) + 1)
const final = computed(() => number.value === props.attempt.sections.length)
const used = computed(() => sectionTime(stage.value, props.now))
const limit = computed(() => stage.value.duration_seconds * 1000)
const tabs = computed(() => domains(props.attempt.items))
const selected = computed(() => domain(props.attempt.items.find(i => i.id === props.focused) || {}))
const {answered} = useAnswerSummary(computed(() => props.attempt.items))
const dialog = ref(null)
const states={empty:'未答',done:'已答',pending:'同步中',failed:'需处理'}
const state=row=>answerState(row,props.errors,props.pending)
const retryable=computed(()=>[...props.errors.values()].some(e=>!e.blocked && !e.limited))
const failed=computed(()=>[...props.errors.values()].filter(e=>e.blocked).length)
const lastIssue=ref()
watch(()=>props.errors.size,n=>{if (!n) lastIssue.value=undefined})
watch(()=>stage.value?.paper_section_id,()=>{dialog.value?.close();lastIssue.value=undefined})
function locate(after) {
  const id=nextIssue(props.attempt.items,props.errors,after)
  if (id!=null) { lastIssue.value=id; jump(id) }
}
watch(()=>props.readonly,locked=>{if(locked) dialog.value?.close()})
function review() {
  emit('pause')
  dialog.value.showModal()
}
function jump(id) {
  dialog.value?.close()
  emit('jump', id)
}
</script>

<template>
  <PaperFrame :title="paperName(attempt)" :subtitle="`${attempt.without_listening?'非听力 · ':''}第 ${number} / ${attempt.sections.length} 阶段 · ${stage.title}`">
    <template #controls>
      <template v-if="stage.started_at">
        <div class="time" :class="{warn:limit-used<=600000,over:used>=limit}" role="timer">
          <small>{{used>=limit?'已超时，可继续作答':'已用时间 / 建议时长'}}</small>
          {{clock(used)}} / {{clock(limit)}}
        </div>
        <button class="primary" :disabled="busy || readonly" @click="review">{{final?'提交试卷':'提交本阶段'}}</button>
        <nav v-if="tabs.length>1">
          <button v-for="tab in tabs" :key="tab.name" :aria-pressed="selected===tab.name"
            @click="emit('jump',tab.first)">{{tab.name}}</button>
        </nav>
        <progress aria-label="本阶段答题进度" :max="attempt.items.length||1" :value="answered" style="height:4px"/>
      </template>
    </template>
    <template #notice>
      <div v-if="readonly" class="sync" role="status">
        正在核对答题状态…
      </div>
      <div v-if="errors.size || message" class="sync" role="status">
        <template v-if="errors.size">
          <button class="text-button" @click="locate()">{{errors.size}} 题待同步 · 定位首题</button>
          <button v-if="errors.size>1" class="text-button" @click="locate(lastIssue ?? focused)">下一异常题</button>
          <span v-if="failed">{{failed}} 题需重新选择或检查权限</span>
          <button v-if="retryable" class="text-button" :disabled="busy || !!saving" @click="emit('retry')">重新核对</button>
        </template>
        <span v-if="message">{{message}}</span>
      </div>
    </template>
    <section v-if="!stage.started_at" class="panel rest">
      <p class="eyebrow">第 {{number-1}} 阶段已提交 · 休息中</p>
      <h2>{{stage.title}}</h2>
      <p>建议用时 {{clock(limit)}}。休息时间不计入考试，点击开始后计时。</p>
      <button class="primary" :disabled="!controls.canStart" @click="emit('advance','start')">开始{{stage.title}}</button>
    </section>
    <slot v-else />
    <dialog ref="dialog" aria-labelledby="review-title">
      <h2 id="review-title">{{stage.title}} · 提交检查</h2>
      <p><b>已答 {{answered}}</b>　<span>未答 {{attempt.items.length-answered}}</span>　点击题号返回作答</p>
      <div class="legend"><span v-for="(label,key) in states" :key="key" :class="key">{{label}}</span></div>
      <div class="review-list">
        <section v-for="group in numbers.groups" :key="group.id">
          <strong lang="ja">{{group.title}}</strong>
          <div class="checks">
            <button v-for="q in group.items" :key="q.id" :class="state(q)"
              :aria-label="numbers.byId.get(q.id).label+'，'+states[state(q)]"
              @click="jump(q.id)">{{numbers.byId.get(q.id).number}}</button>
          </div>
        </section>
      </div>
      <p v-if="errors.size" class="error">{{[...errors.keys()].map(id=>numbers.byId.get(id)?.label).join('、')}} 尚未同步。点击题号查看原因。</p>
      <p v-else-if="saving">正在同步答案，请稍候…</p>
      <p v-else>提交后无法修改本阶段答案，{{final?'将统一判分。':'可休息后开始下一阶段。'}}</p>
      <p v-if="message" class="error">{{message}}</p>
      <footer>
        <button class="secondary" @click="dialog.close()">继续检查</button>
        <button class="primary" :disabled="!controls.canSubmit" @click="emit('advance','submit')">{{final?'确认交卷':'确认提交'}}</button>
      </footer>
    </dialog>
  </PaperFrame>
</template>

<style scoped>
.sync{flex:1 0 100%;font-size:14px;color:var(--ink)}
nav,footer{display:flex;align-items:center;gap:12px}
.time.warn{--paper-time:#a45504}
.time.over{--paper-time:#b42d39}.time.over small,span{color:#b42d39}
nav{width:100%;gap:6px}
nav button{border:0;background:transparent;padding:6px 12px;color:var(--muted);border-radius:7px}
nav button[aria-pressed=true]{background:var(--green-light);color:var(--green);font-weight:bold}
.rest{text-align:center;margin:10vh auto;max-width:540px;padding:36px 18px}
dialog{width:min(580px,94vw);max-height:90dvh;border:0;border-radius:16px;color:inherit;padding:22px}
dialog::backdrop{background:#162a245e}
.review-list{max-height:42dvh;overflow:auto}
.checks{margin:6px 0 14px;display:grid;grid-template-columns:repeat(auto-fill,minmax(38px,1fr));gap:7px}
.checks button{height:38px;border-radius:7px;border:1px solid #d3d9de;background:#f3f5f7;color:#56626c}
.sync,.legend{display:flex;align-items:center;gap:6px 12px;flex-wrap:wrap}
.legend span{font-size:13px;display:inline-flex;align-items:center;gap:5px;color:#56626c}
.legend span::before{content:"";width:10px;height:10px;background:currentColor;border-radius:3px}
.legend .pending,.checks .pending{color:#954900}
.legend .failed,.checks .failed{color:#ad2034}
.legend .done{color:#175abc}
.checks .failed{background:#ffe7ea;border-color:#de8290}
.checks .pending{background:#fff2d8;border-color:#e7ac52}
.checks .done{background:#e7f1ff;color:#175abc;border-color:#95bffc}
b{color:#175abc}
footer{justify-content:flex-end}
@media(max-width:680px){
footer button{padding:7px 10px}
dialog{padding:14px}
}
</style>
