<script setup>
import {ask,toast} from '../stores/feedback.js'
import {useListMemory} from '../composables/useListMemory.js'
import {filterItems} from '../utils/learning.js'
import { computed, ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { dateText, skills } from '../utils/domain.js'
import { isNumberTitle } from '../utils/examPaper.js'
import { myItems, useItemProgress } from '../composables/useLearning.js'
import JapaneseText from '../components/JapaneseText.vue'
import ReviewExplanation from '../components/ReviewExplanation.vue'
import PageState from '../components/PageState.vue'
import LearningItemList from '../components/LearningItemList.vue'

const route=useRoute(), kind=route.params.kind, mistakes=kind==='mistakes'
const level=auth.level
const tabs={all:'全部',...skills,vocabulary:'词汇'}
const selected=ref('all')
const rows=ref([]), types=ref({}), loading=ref(true), error=ref(''), actionError=ref(''), busy=ref(null)
const topics=ref({vocabulary:[],grammar:[]})
const {busy:topicBusy,error:topicError,update}=useItemProgress()
const search=ref(''),min=ref(0),days=ref(0),order=ref('recent')
const restore=useListMemory({selected,search,min,days,order})
const entries=computed(()=>Object.fromEntries(Object.entries(topics.value).map(([k,list])=>{
  const matches=filterItems(list,'all',search.value)
  if(order.value==='recent')matches.sort((a,b)=>(Date.parse(b.favorite_at)||0)-(Date.parse(a.favorite_at)||0))
  return [k,matches]
})))
function questionsFor(skill){
  return rows.value.filter(r=>(skill==='all'||types.value[r.type_code]?.skill===skill) &&
    (!mistakes||r.wrong_count>=min.value && (!days.value||Date.parse(r.last_wrong_at)>=Date.now()-days.value*86400000)) &&
    [r.prompt,r.material_title,r.source_title,types.value[r.type_code]?.name_zh].join(' ').toLowerCase().includes(search.value.trim().toLowerCase()))
}
function count(skill){
  const found=skill==='all'?Object.values(entries.value).flat():entries.value[skill]
  return questionsFor(skill).length+(found?.length || 0)
}
const questions=computed(()=>{
  const list=questionsFor(selected.value)
  if(!mistakes && order.value==='sequence')list.reverse()
  if(order.value==='errors')list.sort((a,b)=>b.wrong_count-a.wrong_count)
  if(order.value==='random')for(let i=list.length-1;i>0;i--){
    const j=Math.floor(Math.random()*(i+1))
    ;[list[i],list[j]]=[list[j],list[i]]
  }
  return list
})
function training(id){
  const query=selected.value==='all'?{}:{skill:selected.value}
  if(mistakes)Object.assign(query,{min_wrong:min.value,days:days.value,order:order.value})
  if(id)query.question_id=id
  return {path:'/training/'+kind,query}
}
async function load(){
  loading.value=true
  error.value=''
  try{
    const filters={level,state:'favorite'}
    const [list,dict,vocabulary,grammar]=await Promise.all([
      mistakes?api.mistakes():api.favorites(),api.types(level),
      mistakes?[]:myItems('vocabulary',filters),
      mistakes?[]:myItems('grammar',filters),
    ])
    rows.value=list
    types.value=Object.fromEntries(dict.map(t=>[t.code,t]))
    topics.value={vocabulary,grammar}
  }catch(e){error.value=e.message}
  finally{loading.value=false}
}
async function toggle(skill,row,field){
  if(field==='is_favorite' && !await ask('确认取消收藏？'))return
  const changed=await update(skill,row,field)
  if(changed)topics.value[skill]=topics.value[skill].map(r=>r.id===changed.id?{...r,...changed}:r).filter(r=>r.is_favorite)
}
async function remove(row){
  if(busy.value!==null || !await ask(mistakes?'确认将本题标记为已掌握？':'确认取消收藏？'))return
  busy.value=row.question_id
  actionError.value=''
  try{
    if(mistakes)await api.resolve(row.question_id)
    else await api.favorite(row.question_id,false)
    toast(mistakes?'已标记掌握':'已取消收藏')
    rows.value=rows.value.filter(r=>r.question_id!==row.question_id)
  }catch(e){actionError.value=e.message}
  finally{busy.value=null}
}
onMounted(async()=>{await load();restore()})
</script>
<template>
  <div class="page-heading">
    <p class="eyebrow" lang="ja">{{mistakes?'復習ノート':'お気に入り'}}</p>
    <h1>{{mistakes?'错题本':'我的收藏'}}</h1>
    <p>当前等级 {{level}} · {{mistakes?'尚未掌握的错题':'单词和语法可直接查看，收藏的试题可集中训练。'}}</p>
  </div>
  <PageState :loading="loading" :error="error" @retry="load">
    <div class="panel filter-bar">
      <template v-if="mistakes">
        <label>错误次数<select v-model.number="min"><option value="0">全部</option><option value="2">至少 2 次</option><option value="3">至少 3 次</option></select></label>
        <label>答错时间<select v-model.number="days"><option value="0">不限</option><option value="7">近 7 天</option><option value="30">近 30 天</option></select></label>
        <label>排序<select v-model="order"><option value="recent">最近答错</option><option value="errors">错误最多</option><option value="random">随机</option></select></label>
      </template>
      <template v-else>
        <label>搜索收藏<input v-model="search" type="search" placeholder="词汇、语法、材料、题干"></label>
        <label>排序<select v-model="order"><option value="recent">最近收藏</option><option value="sequence">教材顺序 · 试题按最早收藏</option></select></label>
      </template>
    </div>
    <div class="panel list-toolbar">
      <div class="categories" role="group" aria-label="按能力分类">
        <button v-for="(label,key) in tabs" :key="key" :aria-pressed="selected===key" @click="selected=key">
          {{label}} <small>{{count(key)}}</small>
        </button>
      </div>
      <RouterLink v-if="questions.length && !search.trim()" class="primary button" :to="training()">
        开始{{mistakes?'错题':'收藏'}}训练 · {{questions.length}} 题
      </RouterLink>
    </div>
    <p v-if="actionError || topicError" class="error" role="alert">{{actionError || topicError}}</p>
    <div v-if="!count(selected)" class="panel state">{{mistakes?'当前分类没有待复习错题。':'当前分类还没有收藏。'}}</div>
    <template v-for="(list,skill) in entries" :key="skill">
      <section v-if="list.length && (selected==='all'||selected===skill)">
        <h2>{{skill==='grammar'?'语法点':'单词'}} · {{list.length}}</h2>
        <div class="panel"><LearningItemList :rows="list" :skill="skill" personal show-unit :busy="topicBusy"
          @toggle="(row,field)=>toggle(skill,row,field)"/></div>
      </section>
    </template>
    <section v-if="questions.length">
      <h2>{{mistakes?'待复习试题':'收藏试题'}} · {{questions.length}}</h2>
      <div class="panel">
        <div v-for="row in questions" :key="row.question_id" class="list-row review-row">
          <div>
            <span class="pill">{{types[row.type_code]?.name_zh || row.type_code}}</span>
            <small>{{[row.source_title,row.material_title,row.item_no && '第 '+row.item_no+' 题'].filter(Boolean).join(' · ')}}</small>
            <p><JapaneseText v-if="row.prompt && !isNumberTitle(row.prompt)" :item="row" standalone />
              <span v-else>{{row.material_title||'材料题'}}</span></p>
            <small>{{mistakes?`答错 ${row.wrong_count} 次 · ${dateText(row.last_wrong_at)}`:dateText(row.created_at)}}</small>
          </div>
          <RouterLink class="primary button" :to="training(row.question_id)">单题练习</RouterLink>
          <button class="secondary" :disabled="busy!==null" @click="remove(row)">{{mistakes?'标记已掌握':'取消收藏'}}</button>
          <ReviewExplanation v-if="mistakes" :id="row.question_id"/>
        </div>
      </div>
    </section>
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
