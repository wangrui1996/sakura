<script setup>
import UnitPractice from '../components/UnitPractice.vue'
import {duration} from '../utils/domain.js'
import {ask,toast} from '../stores/feedback.js'
import { computed, ref, onMounted, onBeforeUnmount, provide } from 'vue'
import { useRoute,useRouter,onBeforeRouteLeave } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { modes,results,percent,isExam,canAnswer } from '../utils/domain.js'
import { practiceLink, practiceSummary, answerGroups } from '../utils/practice.js'
import PageState from '../components/PageState.vue'
import ExamStage from '../components/ExamStage.vue'
import { pendingSection, sectionTime, domains, clock, paperName } from '../utils/exam.js'
import ExamStream from '../components/ExamStream.vue'
import QuestionItem from '../components/QuestionItem.vue'
import AnswerExplanation from '../components/AnswerExplanation.vue'
import { paperNumbers } from '../utils/examPaper.js'
import { guest, guestDetail, advanceGuest, answerGuest, submitGuest } from '../utils/guestAttempt.js'
import { learningReturn } from '../utils/learning.js'
import { createAudioCache } from '../utils/mediaCache.js'
const audioCache=createAudioCache(api.media)
provide('attemptAudioCache',audioCache)
const route=useRoute(),router=useRouter(),id=route.params.id, isGuest=route.name==='guest-practice'
const attempt=ref(null),loading=ref(true),error=ref(''),actionError=ref(''),favoriteError=ref(''),busy=ref(false),favBusy=ref(false),favorites=ref(new Set()),favLoaded=ref(false),currentId=ref(null),draft=ref(null),now=ref(Date.now()),showWrong=ref(false)
const exam=computed(()=>isExam(attempt.value?.mode)), submitted=computed(()=>attempt.value?.status==='submitted'), sections=computed(()=>attempt.value?.sections||[]), items=computed(()=>attempt.value?.items||[]), visible=computed(()=>showWrong.value&&submitted.value?items.value.filter(i=>i.result!=='correct'):items.value)
const current=computed(()=>visible.value.find(i=>i.id===currentId.value)), index=computed(()=>visible.value.findIndex(i=>i.id===currentId.value)), writable=computed(()=>canAnswer(attempt.value,current.value)), answered=computed(()=>items.value.filter(i=>i.selected_option_id!=null).length), summary=computed(()=>attempt.value?.summary||{})
const stage=computed(()=>attempt.value && pendingSection(attempt.value))
const focused=ref(null)
const serverOffset=ref(0)
const elapsed=computed(()=>sections.value.reduce((ms,s)=>ms+sectionTime(s,now.value+serverOffset.value),0))
const typeSummary=computed(()=>{const map=new Map();for(const item of items.value){const t=map.get(item.type_code)||{code:item.type_code,total:0,correct:0,wrong:0,unanswered:0};t.total++;if(item.result in results)t[item.result]++;map.set(item.type_code,t)}return [...map.values()]})
const grouped=computed(()=>exam.value || attempt.value?.mode==='unit_practice')
const groups=computed(()=>answerGroups(visible.value,grouped.value))
// 复盘时按全卷求编号，筛选错题不会改变原来的题号。
const reviewNumbers=computed(()=>exam.value && submitted.value ? paperNumbers(items.value).byId : null)
function numberOf(item){
  if(reviewNumbers.value)return reviewNumbers.value.get(item.id)
  const listening=item.skill==='listening'||item.type_code?.startsWith('listening_')
  const number=String(item.item_no || item.position)
  const text=listening ? number+' 番' : number
  return {number,text,listening,label:listening ? text : '第 '+text+' 题'}
}
const returnToLearning=computed(()=>learningReturn(attempt.value))
const currentType=computed(()=>typeNames.value[current.value?.type_code]||current.value?.type_code||''), typeNames=ref({})
const stream=ref(null)
const pageSize=10
const saving=ref(new Set())
const saveErrors=ref(new Map())
const fetching=ref(false)
let timer,disposed=false,lastPoll=0
const unit=computed(()=>attempt.value?.mode==='unit_practice')
const unitActive=computed(()=>unit.value && !submitted.value)
async function retryWrong(){
  if(busy.value)return
  busy.value=true
  actionError.value=''
  try{
    const a=attempt.value
    if(!isGuest){
      const next=await api.start({mode:'unit_practice',unit_id:a.unit_id,wrong_from:a.id})
      if(!disposed)await router.push('/attempts/'+next.id)
    }else{
      const questions=a.items.filter(q=>q.result==='wrong').map(q=>({
        ...q,correct_option_id:null,first:null,initialOption:null,draft:null
      }))
      guest.start({level:a.level,mode:a.mode,source:a,questions})
      Object.assign(guest.get(),{unit_skill:a.unit_skill,unit_title:a.unit_title,started_at:new Date().toISOString(),practice_filter:{wrong_from:true}})
      showWrong.value=false
      apply(guestDetail(guest.get()))
      window.scrollTo(0,0)
    }
  }catch(e){actionError.value=e.message}
  finally{busy.value=false}
}
function select(item){currentId.value=item?.id??null;draft.value=item?.selected_option_id??null;actionError.value=''}
function pick(data){const all=data.items||[]
  if(data.status==='active' && isExam(data.mode)){
    const last=all.filter(i=>i.answered_at).sort((a,b)=>Date.parse(b.answered_at)-Date.parse(a.answered_at))[0]
    if(last)return last
  }
  if(showWrong.value&&data.status==='submitted')return all.find(i=>i.result!=='correct');return all.find(i=>i.selected_option_id==null&&i.result==null)||all[0]}
function apply(data){
  if(disposed)return
  if(!isGuest && data.status==='active' && isExam(data.mode)){
    // 轮询只更新答题卡和分段信息，保留已加载的题目与页面位置。
    const cache=new Map([...items.value,...data.items].map(i=>[i.id,i]))
    data.items=data.item_index.map(row=>({...cache.get(row.id),...row}))
  }
  if(stage.value?.paper_section_id !== pendingSection(data)?.paper_section_id)saveErrors.value.clear()
  if(data.server_now) serverOffset.value=Date.parse(data.server_now)-Date.now()
  attempt.value=data;now.value=Date.now();lastPoll=now.value;const old=data.items.find(i=>i.id===currentId.value);if(!old)select(pick(data));else draft.value=old.selected_option_id??null;if(!isGuest&&data.status==='submitted'&&route.name!=='result')router.replace(`/attempts/${id}/result`)}
async function fetchPage(offset){
  const page={offset,limit:Math.min(pageSize,items.value.length-offset)}
  const section=stage.value?.paper_section_id
  const data=isGuest ? await api.paper(attempt.value.paper_id,{...page,offset:items.value[offset].position-1}) : await api.attempt(id,page)
  if(section!==stage.value?.paper_section_id)return
  if(disposed || submitted.value)return
  if(!isGuest && data.status==='submitted'){apply(data);return}
  mergePage(items.value.slice(offset,offset+page.limit),data.items)
}
function mergePage(target,details){
  // 只补齐详情，不用在途请求的旧答案覆盖本地新选择。
  const rows=new Map(details.map(row=>[isGuest?row.paper_item_id:row.id,row]))
  for(const item of target){
    const row=rows.get(item.id)
    if(!row?.options)throw new Error('试题列表已变化，请刷新后重试')
    Object.assign(item,row,{id:item.id,selected_option_id:item.selected_option_id})
  }
}
async function finishGuest(local){
  // 游客判分和复盘需要所有选项。只补齐未加载的连续题目，失败重试可复用已获取的部分。
  if(isExam(local.mode)){
    for(let offset=0;offset<local.items.length;){
      if(local.items[offset].options){offset++;continue}
      let end=offset+1
      while(end<local.items.length && end-offset<pageSize && !local.items[end].options)end++
      const page=await api.paper(local.paper_id,{offset,limit:end-offset})
      mergePage(local.items.slice(offset,end),page.items)
      offset=end
    }
  }
  await submitGuest(local,api.questionAnswer)
}
async function saveExam(item,option){
  if(busy.value || fetching.value || saving.value.has(item.id) || !canAnswer(attempt.value,item))return
  saving.value.add(item.id)
  saveErrors.value.delete(item.id)
  try{
    if(isGuest)await answerGuest(guest.get(),item.id,option,api.questionAnswer)
    else await api.answer(id,item.id,option)
    item.selected_option_id=option
  }catch(e){saveErrors.value.set(item.id,e.message)}
  finally{saving.value.delete(item.id)}
}
async function load(initial=true){
  if(fetching.value || disposed || saving.value.size)return
  fetching.value=true
  if(initial){loading.value=true;error.value=''}
  try{
    let data
    if(isGuest){
      data=guestDetail(guest.get())
    }else if(route.name==='result'){
      data=await api.result(id)
    }else{
      data=await api.attempt(id,initial?{offset:0,limit:pageSize}:{index_only:1})
    }
    if(disposed)return
    apply(data)
    if(!initial)actionError.value=''
  }catch(e){
    if(!disposed){
      if(initial)error.value=e.message
      else actionError.value=e.message
    }
  }finally{
    fetching.value=false
    if(!disposed)loading.value=false
  }
}
async function loadFavorites(){favLoaded.value=false;favoriteError.value='';try{const rows=await api.favorites();if(!disposed){favorites.value=new Set(rows.map(r=>r.question_id));favLoaded.value=true}}catch(e){if(!disposed)favoriteError.value=e.message}}
async function save(option){if(busy.value||fetching.value||!writable.value||option==null)return;busy.value=true;actionError.value='';const item=current.value;try{if(isGuest){const local=guest.get();await answerGuest(local,item.id,option,api.questionAnswer);if(!disposed)apply(guestDetail(local))}else{await api.answer(id,item.id,option);if(disposed)return;const data=await api.attempt(id);apply(data)}}catch(e){if(!disposed){const msg=e.message;await load(false);actionError.value=msg}}finally{busy.value=false}}
function selectOption(option){draft.value=option;if(exam.value)save(option)}
async function toggleFavorite(item=current.value){if(favBusy.value||!item)return;favBusy.value=true;favoriteError.value='';const qid=item.question_id, value=!favorites.value.has(qid);try{await api.favorite(qid,value);if(value)favorites.value.add(qid);else favorites.value.delete(qid);toast(value?'已收藏':'已取消收藏')}catch(e){favoriteError.value=e.message}finally{favBusy.value=false}}
async function submit(){if(busy.value||fetching.value||submitted.value||saving.value.size)return;
if(saveErrors.value.size && !await ask('有答案保存失败，继续交卷将按已保存的答案判分。确认继续？'))return;
if(!await ask(`确认交卷？目前已答 ${answered.value} / ${summary.value.total??0} 题，未作答题目将记为未答。`))return;busy.value=true;actionError.value='';try{if(isGuest){const local=guest.get();await finishGuest(local);apply(guestDetail(local))}else apply(await api.submit(id))}catch(e){actionError.value=e.message}finally{busy.value=false}}
async function advance(action){
  if(busy.value || fetching.value || saving.value.size || saveErrors.value.size || !stage.value)return
  busy.value=true
  actionError.value=''
  try{
    const section=stage.value.paper_section_id
    const data=isGuest ? await advanceGuest(guest.get(),section,action,finishGuest) : await api.examSection(id,section,action)
    apply(data)
    window.scrollTo(0,0)
  }catch(e){actionError.value=e.message}
  finally{busy.value=false}
}
function tick(){
  if(!exam.value || submitted.value)return
  now.value=Date.now()
  // 仅同步其他设备上的作答和交卷状态，不根据用时跳题或交卷。
  if(isGuest || busy.value || saving.value.size || fetching.value || now.value-lastPoll<15000)return
  lastPoll=now.value
  load(false)
}
function filterWrong(){showWrong.value=!showWrong.value;if(!visible.value.some(i=>i.id===currentId.value))select(visible.value[0])}
function move(delta){const i=index.value+delta;if(i>=0&&i<visible.value.length)select(visible.value[i])}
onMounted(async()=>{await load();if(disposed)return;if(unitActive.value)return;if(!isGuest)loadFavorites();api.types(attempt.value?.level||auth.level).then(rows=>{if(!disposed)typeNames.value=Object.fromEntries(rows.map(t=>[t.code,t.name_zh]))}).catch(()=>{});timer=setInterval(tick,1000)})
onBeforeUnmount(()=>{disposed=true;clearInterval(timer);audioCache.dispose();if(isGuest)guest.clear()})
onBeforeRouteLeave(async()=>{if(isGuest&&attempt.value&&!submitted.value)return await ask('游客练习不会保存，离开后本次进度将丢失。确认离开？');if(auth.state.user&&exam.value&&stage.value?.started_at&&!submitted.value&&!disposed&&attempt.value&&route.name!=='result')return await ask('离开后考试仍会计时，可以从学习记录继续。确认离开？')})
</script>
<template>
<UnitPractice v-if="unitActive" :attempt="attempt" :personal="!isGuest" @finished="apply"/>
<template v-else>
<div v-if="!exam || submitted" class="page-heading"><RouterLink v-if="returnToLearning" :to="returnToLearning">← 返回学习内容</RouterLink><p class="eyebrow" lang="ja">{{submitted?'結果と解説':'練習問題'}}</p><h1>{{exam ? paperName(attempt) : attempt ? `${attempt.level} · ${modes[attempt.mode]}` : '练习详情'}}</h1>
<p v-if="attempt?.practice_filter?.scope" class="muted">{{ practiceSummary(attempt.practice_filter,typeNames) }}</p>
<p>{{submitted?(isGuest?'查看本次判分结果，登录后练习可查看解析。':'查看判分结果、听力原文和答案解析。'):exam?'考试期间不显示正确答案，交卷后统一判分。':isGuest?'选择答案后确认，立即显示判分。':'选择答案后确认，立即显示判分与解析。'}}</p><p v-if="isGuest" class="muted">游客模式 · {{exam?'浏览器计时 · ':''}}本次成绩仅在当前页面显示，刷新或离开后不保留。</p></div><PageState :loading="loading" :error="error" @retry="load()"><template v-if="attempt"><div v-if="submitted" class="metric-grid result-metrics"><div class="panel metric"><span>正确率（非 JLPT 换算分）</span><strong>{{percent(summary.correct,summary.total)}}</strong></div><div class="panel metric"><span>正确 / 总题数</span><strong>{{summary.correct}} / {{summary.total}}</strong></div><div class="panel metric"><span>错误</span><strong>{{summary.wrong}}</strong></div><div class="panel metric"><span>未答</span><strong>{{summary.unanswered}}</strong></div></div><div v-else-if="!exam" class="panel progress-panel"><div><strong>作答进度 {{answered}} / {{summary.total}}</strong><progress :max="summary.total||1" :value="answered"></progress></div><button class="primary" :disabled="busy||fetching||saving.size>0" @click="submit">交卷</button></div><section v-if="submitted&&typeSummary.length" class="panel table-scroll"><h2>各题型作答统计</h2><table><thead><tr><th>题型</th><th>总数</th><th>正确</th><th>错误</th><th>未答</th><th>正确率</th></tr></thead><tbody><tr v-for="row in typeSummary" :key="row.code"><td>{{typeNames[row.code]||row.code}}</td><td>{{row.total}}</td><td>{{row.correct}}</td><td>{{row.wrong}}</td><td>{{row.unanswered}}</td><td>{{percent(row.correct,row.total)}}</td></tr></tbody></table></section>
<div v-if="unit && submitted" class="learning-actions">
  <span class="muted">{{attempt.unit_title}} · 首次成绩 <template v-if="attempt.submitted_at">· 用时 {{duration(Date.parse(attempt.submitted_at)-Date.parse(attempt.started_at))}}</template></span>
  <button v-if="summary.wrong" class="primary" :disabled="busy" @click="retryWrong">仅重练错题（{{summary.wrong}}）</button>
</div>
<section v-if="exam&&submitted" class="panel">
  <h2>考试用时 {{clock(elapsed)}}</h2>
  <p v-for="s in sections" :key="s.id">{{s.title}} · {{clock(sectionTime(s,now))}} / {{clock(s.duration_seconds*1000)}}</p>
  <div class="metric-grid">
    <div v-for="row in domains(items)" :key="row.name" class="metric">
      <span>{{row.name}} · 答对 {{row.correct}} / {{row.total}}</span><strong>{{percent(row.correct,row.total)}}</strong>
    </div>
  </div>
</section>
<p v-if="actionError" class="error" role="alert">{{actionError}} <button class="text-button" :disabled="busy" @click="load(false)">刷新</button></p>
<template v-if="exam && !submitted">
  <p v-if="favoriteError" class="error">{{favoriteError}} <button @click="loadFavorites">重试</button></p>
  <ExamStage :attempt="attempt" :now="now+serverOffset" :focused="focused" :message="actionError"
    :busy="busy||fetching||saving.size>0" :errors="saveErrors" @advance="advance"
    @jump="stream?.jump($event)" @pause="stream?.pause()">
  <ExamStream ref="stream" :key="stage.paper_section_id" :attempt="attempt" @focus-item="focused=$event" :page-size="pageSize"
    :initial-id="currentId" :fetch-page="fetchPage" :busy="busy||fetching"
    :saving="saving" :errors="saveErrors" :types="typeNames" :guest="isGuest"
    :favorites="favorites" :fav-busy="favBusy||(!favLoaded&&attempt.level===auth.level)"
    @answer="saveExam" @favorite="toggleFavorite" />
  </ExamStage>
</template>
<div v-else class="attempt-grid">
  <div class="panel question-panel study-paper" v-if="current" :key="current.id">
    <header class="study-heading">
      <strong v-if="current.group" lang="ja">{{current.group}}</strong>
      <span v-if="!current.group || !current.group.includes(currentType)">{{currentType}}</span>

    </header>
    <p v-if="favoriteError" class="error">{{favoriteError}} <button class="text-button" @click="loadFavorites">重试</button></p>
    <p v-if="current.instructions" class="pre instructions" lang="ja">{{current.instructions}}</p>
    <QuestionItem :item="current" :number="numberOf(current)" :selected="draft"
      :personal="!isGuest && !!auth.state.user" :favorite="favorites.has(current.question_id)"
      :fav-busy="favBusy||(!favLoaded&&attempt.level===auth.level)" :disabled="!writable||busy||fetching"
      @choose="selectOption" @favorite="toggleFavorite()" />
    <div v-if="!submitted&&writable&&!exam" class="answer-actions"><button class="primary" :disabled="draft==null||busy||fetching" @click="save(draft)">{{busy?'提交中…':'确认答案'}}</button></div><p v-if="!submitted&&!writable&&!current.result" class="muted">本题已锁定，不能修改答案。</p>
    <AnswerExplanation v-if="current.result!=null" :item="current" :guest="isGuest" :personal="!!auth.state.user" />
    <div class="question-nav"><button class="secondary" :disabled="index<=0||busy" @click="move(-1)">← 上一题</button><button class="secondary" :disabled="index>=visible.length-1||busy" @click="move(1)">下一题 →</button></div></div><div v-else class="panel state">{{submitted?'没有符合条件的题目。':'暂无试题。'}}</div><aside class="panel answer-sheet"><h2>答题卡</h2><label v-if="submitted" class="check-label"><input type="checkbox" :checked="showWrong" @change="filterWrong"> 仅看错题及未答</label><div v-for="group in groups" :key="group.items[0].id" class="sheet-group">
<strong v-if="group.label" class="sheet-label">{{group.label}}</strong>
<div class="answer-grid"><button v-for="item in group.items" :key="item.id" :class="[item.result|| (item.selected_option_id!=null?'done':''), {current:item.id===currentId}]" :disabled="busy" @click="select(item)" :aria-current="currentId===item.id?'step':undefined">{{numberOf(item).number}}</button></div></div>
<p class="muted">{{submitted?'绿色：正确；红色：错误；灰色：未答。':'绿色代表正确，红色代表错误。'}}</p><RouterLink v-if="submitted && attempt.practice_filter?.scope" class="primary button retry-practice" :to="practiceLink(attempt)">{{attempt.practice_filter.random || isGuest ? '按相同条件再练' : '继续专项训练'}}</RouterLink>
<RouterLink v-if="submitted&&isGuest" class="secondary button" to="/">返回首页</RouterLink><RouterLink v-else-if="submitted" class="secondary button" to="/history">返回学习记录</RouterLink></aside></div></template></PageState><RouterLink v-if="isGuest&&error" class="secondary button" to="/training/specialized">重新开始训练</RouterLink></template></template>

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
