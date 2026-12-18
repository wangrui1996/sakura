<script setup>
import { computed, ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { dateText, skills } from '../utils/domain.js'
import { isNumberTitle } from '../utils/examPaper.js'
import { myItems, useItemProgress } from '../composables/useLearning.js'
import JapaneseText from '../components/JapaneseText.vue'
import PageState from '../components/PageState.vue'
import LearningItemList from '../components/LearningItemList.vue'

const route=useRoute(), kind=route.params.kind, mistakes=kind==='mistakes'
const level=auth.level
const tabs={all:'全部',...skills,vocabulary:'词汇'}
const selected=ref('all')
const rows=ref([]), types=ref({}), loading=ref(true), error=ref(''), actionError=ref(''), busy=ref(null)
const topics=ref({vocabulary:[],grammar:[]})
const {busy:topicBusy,error:topicError,update}=useItemProgress()
function questionsFor(skill){
  return skill==='all' ? rows.value : rows.value.filter(row=>types.value[row.type_code]?.skill===skill)
}
function count(skill){
  const entries=skill==='all' ? Object.values(topics.value).flat() : topics.value[skill]
  return questionsFor(skill).length+(entries?.length || 0)
}
const questions=computed(()=>questionsFor(selected.value))
const training=computed(()=>({path:'/training/'+kind,query:selected.value==='all'?{}:{skill:selected.value}}))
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
  if(field==='is_favorite' && !window.confirm('确认取消收藏？'))return
  const changed=await update(skill,row,field)
  if(changed)topics.value[skill]=topics.value[skill].map(r=>r.id===changed.id?{...r,...changed}:r).filter(r=>r.is_favorite)
}
async function remove(row){
  if(busy.value!==null || !window.confirm(mistakes?'确认将本题标记为已掌握？':'确认取消收藏？'))return
  busy.value=row.question_id
  actionError.value=''
  try{
    if(mistakes)await api.resolve(row.question_id)
    else await api.favorite(row.question_id,false)
    rows.value=rows.value.filter(r=>r.question_id!==row.question_id)
  }catch(e){actionError.value=e.message}
  finally{busy.value=null}
}
onMounted(load)
</script>
<template>
  <div class="page-heading">
    <p class="eyebrow" lang="ja">{{mistakes?'復習ノート':'お気に入り'}}</p>
    <h1>{{mistakes?'错题本':'我的收藏'}}</h1>
    <p>当前等级 {{level}} · {{mistakes?'尚未掌握的错题':'单词和语法可直接查看，收藏的试题可集中训练。'}}</p>
  </div>
  <PageState :loading="loading" :error="error" @retry="load">
    <div class="panel list-toolbar">
      <div class="categories" role="group" aria-label="按能力分类">
        <button v-for="(label,key) in tabs" :key="key" :aria-pressed="selected===key" @click="selected=key">
          {{label}} <small>{{count(key)}}</small>
        </button>
      </div>
      <RouterLink v-if="questions.length" class="primary button" :to="training">
        开始{{mistakes?'错题':'收藏'}}训练 · {{questions.length}} 题
      </RouterLink>
    </div>
    <p v-if="actionError || topicError" class="error" role="alert">{{actionError || topicError}}</p>
    <div v-if="!count(selected)" class="panel state">{{mistakes?'当前分类没有待复习错题。':'当前分类还没有收藏。'}}</div>
    <template v-for="(list,skill) in topics" :key="skill">
      <section v-if="list.length && (selected==='all'||selected===skill)">
        <h2>{{skill==='grammar'?'语法点':'单词'}} · {{list.length}}</h2>
        <LearningItemList :rows="list" :skill="skill" personal show-unit :busy="topicBusy"
          @toggle="(row,field)=>toggle(skill,row,field)"/>
      </section>
    </template>
    <section v-if="questions.length">
      <h2>{{mistakes?'待复习试题':'收藏试题'}} · {{questions.length}}</h2>
      <div class="panel">
        <div v-for="row in questions" :key="row.question_id" class="list-row review-row">
          <div>
            <span class="pill">{{types[row.type_code]?.name_zh || row.type_code}}</span>
            <p><JapaneseText v-if="row.prompt && !isNumberTitle(row.prompt)" :item="row" standalone />
              <span v-else>听力或材料题 #{{row.question_id}}</span></p>
            <small>{{mistakes?`答错 ${row.wrong_count} 次 · ${dateText(row.last_wrong_at)}`:dateText(row.created_at)}}</small>
          </div>
          <button class="secondary" :disabled="busy!==null" @click="remove(row)">{{mistakes?'标记已掌握':'取消收藏'}}</button>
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
.review-row>div{flex:1 1 260px;min-width:0;overflow-wrap:anywhere}
.review-row p{font-size:18px;margin:8px 0}
.review-row small{color:var(--muted)}
</style>
