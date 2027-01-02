<script setup>
import {api} from '../../../api/client.js'
import {access} from '../../../stores/access.js'
import PageState from '../../../components/PageState.vue'
import ExamStage from './ExamStage.vue'
import ExamStream from './ExamStream.vue'
import {Phase} from '../model/examState.js'
import {pageSize} from '../services/attemptService.js'
import {useExamSession} from '../composables/useExamSession.js'
const props=defineProps({id:String,initial:Object,service:Object,local:Boolean,lost:Boolean})
const emit=defineEmits(['finished'])
const {phase,attempt,stage,stream,focused,currentId,items,typeNames,now,offset,saving,dirty,errors,
  rights,message,loadError,open,claiming,reclaim,answer,advance,fetchPage,toggle,retry}=
  useExamSession(props,data=>emit('finished',data))
</script>
<template>
  <section v-if="phase===Phase.revoked" class="panel" role="status">
    <h1>当前页面已退出考试</h1>
    <p>本页没有有效的考试会话。重新接管将退出其他设备，并以服务器已保存的答案为准。</p>
    <p v-if="message" class="error">{{message}}</p>
    <div class="learning-actions">
      <RouterLink to="/">返回首页</RouterLink>
      <button v-if="message && api.pendingClaim(id)" class="secondary" :disabled="claiming" @click="reclaim(false)">重试上次接管</button>
      <button class="primary" :disabled="claiming || !rights.canTakeover" @click="reclaim(true)">重新接管考试</button>
    </div>
  </section>
  <RouterLink v-else-if="phase===Phase.finished && !local" :to="{name:'result',params:{id}}">查看成绩</RouterLink>
  <PageState v-else :loading="!attempt && !loadError" :error="loadError" @retry="open">
    <template v-if="stage && phase!==Phase.finished">
      <p v-if="!access.audio && !attempt.without_listening && items.some(i=>i.audio_clips?.length)" class="error">当前无法播放音频。本场仍按完整试卷计分，可从试卷列表另开非听力考试。</p>
      <ExamStage :attempt="attempt" :now="now+offset" :focused="focused" :message="message"
        :saving="saving.size" :pending="local?saving:dirty" :errors="errors" :busy="rights.busy"
        :readonly="phase===Phase.recovering" :controls="rights"
        @retry="retry" @advance="advance" @jump="stream?.jump($event)" @pause="stream?.pause()">
        <ExamStream ref="stream" :key="stage.paper_section_id" :attempt="attempt" @focus-item="focused=$event"
          :page-size="pageSize" :initial-id="currentId" :fetch-page="fetchPage" :busy="!rights.canAnswer"
          :saving="saving" :errors="errors" :types="typeNames" :guest="local" @answer="answer" @favorite="toggle"/>
      </ExamStage>
    </template>
  </PageState>
</template>
