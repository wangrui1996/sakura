<script setup>
import { useChanges, overlayRows, publishChange } from '../stores/mutations.js'
import {ask,toast} from '../stores/feedback.js'
import {useListMemory} from '../composables/useListMemory.js'
import {useCursorList} from '../composables/useCursorList.js'
import LoadMore from '../components/LoadMore.vue'
import { computed, ref, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { dateText, skills } from '../utils/domain.js'
import { isNumberTitle } from '../utils/examPaper.js'
import { useItemProgress } from '../composables/useLearning.js'
import JapaneseText from '../components/JapaneseText.vue'
import ReviewExplanation from '../components/ReviewExplanation.vue'
import PageState from '../components/PageState.vue'
import LearningItemList from '../components/LearningItemList.vue'

const route=useRoute(), kind=route.params.kind, mistakes=kind==='mistakes'
const level=auth.level
const tabs={all:'全部',...skills,vocabulary:'词汇'}
const selected=ref('all')
const actionError=ref('')
const {error:topicError,update}=useItemProgress()
const search=ref(''),min=ref(0),days=ref(0),order=ref('recent')
const loading=ref(true),error=ref('')
const filters=computed(()=>({
  level,skill:selected.value,order:order.value,
  ...(mistakes?{min_wrong:min.value,days:days.value}:{q:search.value.trim()})
}))
function section(name){
  return useCursorList((cursor,signal)=>mistakes
    ?api.mistakes({...filters.value,cursor},signal)
    :api.favorites({...filters.value,section:name,cursor},signal),
    name==='questions'?'question_id':'id')
}
const questions=section('questions')
const entries=mistakes?{}:{vocabulary:section('vocabulary'),grammar:section('grammar')}
const lists={questions,...entries}
let depths={}
const pages=computed({
  get:()=>Object.fromEntries(Object.entries(lists).map(([key,list])=>[key,list.pages])),
  set:value=>{depths=value}
})
const restore=useListMemory({selected,search,min,days,order,pages},['learning-item','personal-training'])
function count(skill){
  const n=skill==='all'?Object.values(questions.counts).reduce((a,b)=>a+b,0):questions.counts[skill]||0
  return n+(skill==='all'?Object.values(entries).reduce((a,b)=>a+b.total,0):entries[skill]?.total||0)
}
const incomplete=computed(()=>Object.values(lists).some(list=>!list.pages))
let controller,timer
function invalidate(){
  clearTimeout(timer)
  controller?.abort()
  for(const list of Object.values(lists))list.reset()
  loading.value=true
  error.value=''
}
async function load(saved={}){
  invalidate()
  const {signal}=controller=new AbortController()
  try{
    if(mistakes)await questions.next()
    else{
      const data=await api.favorites(filters.value,signal)
      if(signal.aborted)return
      for(const [name,list] of Object.entries(lists)){
        if(data[name]) {
          const page=data[name]
          const before=page.items.length
          if (name==='questions') {
            const original=new Set(page.items.map(row=>row.question_id))
            overlayRows(page.items,'question',level,'favorite',!search.value,selected.value)
            for (const row of page.items) {
              if (!original.has(row.question_id) && row.skill && page.counts)
                page.counts[row.skill]=(page.counts[row.skill]||0)+1
            }
            page.total=Math.max(0,page.total+page.items.length-before)
          } else {
            overlayRows(page.items,name,level,'is_favorite',!search.value && (selected.value==='all'||selected.value===name))
            page.total=Math.max(0,page.total+page.items.length-before)
          }
          list.accept(page)
        }
        else list.error='该分类暂时加载失败'
      }
    }
    if(signal.aborted)return
    await Promise.all(Object.entries(lists).map(([name,list])=>list.fill(saved[name]||1)))
  }catch(e){if(!signal.aborted)error.value=e.message}
  finally{if(!signal.aborted)loading.value=false}
}
const changed=new Set()
let refreshTimer
useChanges(event=>{
  if ((!event.remote && !event.detached) || mistakes!==(event.kind==='mistake')) return
  if (event.level && event.level!==level) return
  const list=mistakes || event.kind==='question' ? questions : entries[event.kind]
  if (!list) return
  changed.add(list)
  clearTimeout(refreshTimer)
  refreshTimer=setTimeout(()=>{
    if (loading.value) { void load(); changed.clear(); return }
    for (const section of changed) {
      const depth=Math.max(section.pages,1)
      section.reset()
      void section.fill(depth)
    }
    changed.clear()
  },100)
})
onBeforeUnmount(()=>clearTimeout(refreshTimer))
watch([selected,min,days,order],()=>load())
watch(search,()=>{
  invalidate()
  timer=setTimeout(()=>load(),300)
})
onMounted(async()=>{await load(depths);restore()})
onBeforeUnmount(invalidate)
function training(id){
  const query=selected.value==='all'?{}:{skill:selected.value}
  if(mistakes)Object.assign(query,{min_wrong:min.value,days:days.value,order:order.value})
  if(id)query.question_id=id
  return {path:'/training/'+kind,query}
}
async function toggle(skill,row,field){
  if(field==='is_favorite' && !await ask('确认取消收藏？'))return
  const changed=await update(skill,row,field)
  if(!changed)return
  const list=entries[skill]
  const current=list.items.find(item=>item.id===row.id)
  if(!current)return
  Object.assign(current,changed)
  if(field==='is_favorite' && !current.is_favorite)list.remove(current)
}
async function remove(row){
  if(row.removing || !await ask(mistakes?'确认将本题标记为已掌握？':'确认取消收藏？'))return
  row.removing=true
  actionError.value=''
  try{
    if(mistakes)await api.resolve(row.question_id)
    else {
      await api.favorite(row.question_id,false)
      publishChange({kind:'question',id:row.question_id,field:'favorite',value:false})
    }
    toast(mistakes?'已标记掌握':'已取消收藏')
    const current=questions.items.find(item=>item.question_id===row.question_id)
    if(current)questions.remove(current)
  }catch(e){
    actionError.value=e.message
    toast('操作失败，已恢复列表。' + e.message)
  }finally{row.removing=false}
}

</script>
<template>
  <div class="page-heading">
    <p class="eyebrow" lang="ja">{{mistakes?'復習ノート':'お気に入り'}}</p>
    <h1>{{mistakes?'错题本':'我的收藏'}}</h1>
    <p>当前等级 {{level}} · {{mistakes?'尚未掌握的错题':'单词和语法可直接查看，收藏的试题可集中训练。'}}</p>
  </div>
    <div class="panel filter-bar">
      <template v-if="mistakes">
        <label>错误次数<select v-model.number="min"><option value="0">全部</option><option value="2">至少 2 次</option><option value="3">至少 3 次</option></select></label>
        <label>答错时间<select v-model.number="days"><option value="0">不限</option><option value="7">近 7 天</option><option value="30">近 30 天</option></select></label>
        <label>排序<select v-model="order"><option value="recent">最近答错</option><option value="errors">错误最多</option><option value="random">随机</option></select></label>
      </template>
      <template v-else>
        <label>搜索收藏<input v-model="search" type="search" maxlength="128" placeholder="词汇、语法、材料、题干"></label>
        <label>排序<select v-model="order"><option value="recent">最近收藏</option><option value="sequence">教材顺序 · 试题按最早收藏</option></select></label>
      </template>
    </div>
  <PageState :loading="loading" :error="error" @retry="load()">
    <div class="panel list-toolbar">
      <div class="categories" role="group" aria-label="按能力分类">
        <button v-for="(label,key) in tabs" :key="key" :aria-pressed="selected===key" @click="selected=key">
          {{label}} <small>{{incomplete?'…':count(key)}}</small>
        </button>
      </div>
      <RouterLink v-if="questions.total && !search.trim()" class="primary button" :to="training()">
        开始{{mistakes?'错题':'收藏'}}训练 · {{questions.total}} 题
      </RouterLink>
    </div>
    <p v-if="actionError || topicError" class="error" role="alert">{{actionError || topicError}}</p>
    <div v-if="!incomplete && !count(selected)" class="panel state">{{mistakes?'当前分类没有待复习错题。':'当前分类还没有收藏。'}}</div>
    <template v-for="(list,skill) in entries" :key="skill">
      <section v-if="(list.total || list.error || list.loading) && (selected==='all'||selected===skill)">
        <h2>{{skill==='grammar'?'语法点':'单词'}} · {{list.total}}</h2>
        <div class="panel"><LearningItemList :rows="list.items" :skill="skill" personal show-unit
          @toggle="(row,field)=>toggle(skill,row,field)"/></div>
        <LoadMore :list="list"/>
      </section>
      <LoadMore v-else-if="list.error || list.loading" :list="list"/>
    </template>
    <section v-if="questions.total">
      <h2>{{mistakes?'待复习试题':'收藏试题'}} · {{questions.total}}</h2>
      <div class="panel">
        <div v-for="row in questions.items" :key="row.question_id" v-show="!row.removing" class="list-row review-row">
          <div>
            <span class="pill">{{row.type_name || row.type_code}}</span>
            <small>{{[row.source_title,row.material_title,row.item_no && '第 '+row.item_no+' 题'].filter(Boolean).join(' · ')}}</small>
            <p><JapaneseText v-if="row.prompt && !isNumberTitle(row.prompt)" :item="row" standalone />
              <span v-else>{{row.material_title||'材料题'}}</span></p>
            <small>{{mistakes?`答错 ${row.wrong_count} 次 · ${dateText(row.last_wrong_at)}`:dateText(row.created_at)}}</small>
          </div>
          <RouterLink class="primary button" :to="training(row.question_id)">单题练习</RouterLink>
          <button class="secondary" :disabled="row.removing" @click="remove(row)">{{mistakes?'标记已掌握':'取消收藏'}}</button>
          <ReviewExplanation v-if="mistakes" :id="row.question_id"/>
        </div>
      </div>
    </section>
    <LoadMore :list="questions" :auto="mistakes"/>
  </PageState>
</template>
<style scoped>
.categories,.list-toolbar{display:flex;flex-wrap:wrap;gap:6px}
.categories button{background:transparent;color:#50655b;border:0;padding:8px 10px}
.categories button[aria-pressed=true]{background:var(--green-light);color:var(--green)}
.categories small{display:inline;margin-left:4px;color:inherit}
.review-row{flex-wrap:wrap}
.review-row>div{flex:1 1 260px;min-width:0;overflow-wrap:anywhere}
.review-row p{font-size:18px;margin:8px 0}
.review-row small{color:var(--muted)}
</style>
