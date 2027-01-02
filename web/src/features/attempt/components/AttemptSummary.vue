<script setup>
import {computed} from 'vue'
import {percent,isExam} from '../../../utils/domain.js'
import {domains,clock,sectionTime} from '../../../utils/exam.js'
import {useAnswerSummary} from '../composables/useQuestionNavigation.js'
const props=defineProps({attempt:Object,typeNames:Object})
const items=computed(()=>props.attempt.items)
const {typeSummary}=useAnswerSummary(items)
const exam=computed(()=>isExam(props.attempt.mode))
const summary=computed(()=>props.attempt.summary)
const sections=computed(()=>props.attempt.sections||[])
const now=Date.now()
const elapsed=computed(()=>sections.value.reduce((n,s)=>n+sectionTime(s,now),0))
</script>
<template>
  <div class="metric-grid result-metrics">
    <div class="panel metric">
      <span>正确率（非 JLPT 换算分）</span>
      <strong>{{percent(summary.correct,summary.total)}}</strong>
    </div>
    <div class="panel metric">
      <span>正确 / 总题数</span>
      <strong>{{summary.correct}} / {{summary.total}}</strong>
    </div>
    <div class="panel metric">
      <span>错误</span>
      <strong>{{summary.wrong}}</strong>
    </div>
    <div class="panel metric">
      <span>未答</span>
      <strong>{{summary.unanswered}}</strong>
    </div>
  </div>
  <section v-if="typeSummary.length" class="panel table-scroll">
    <h2>各题型作答统计</h2>
    <table>
      <thead>
        <tr>
          <th>题型</th>
          <th>总数</th>
          <th>正确</th>
          <th>错误</th>
          <th>未答</th>
          <th>正确率</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in typeSummary" :key="row.code">
          <td>{{typeNames[row.code]||row.code}}</td>
          <td>{{row.total}}</td>
          <td>{{row.correct}}</td>
          <td>{{row.wrong}}</td>
          <td>{{row.unanswered}}</td>
          <td>{{percent(row.correct,row.total)}}</td>
        </tr>
      </tbody>
    </table>
  </section>
  <section v-if="exam" class="panel">
    <h2>考试用时 {{clock(elapsed)}}</h2>
    <p v-for="s in sections" :key="s.id">{{s.title}} · {{clock(sectionTime(s,now))}} / {{clock(s.duration_seconds*1000)}}</p>
    <div class="metric-grid">
      <div v-for="row in domains(items)" :key="row.name" class="metric">
        <span>{{row.name}} · 答对 {{row.correct}} / {{row.total}}</span>
        <strong>{{percent(row.correct,row.total)}}</strong>
      </div>
    </div>
  </section>
</template>
