<script setup>
import { useFavorite } from '../composables/useFavorite.js'
import {ask,toast} from '../stores/feedback.js'
import { useReviewLists } from '../composables/useReviewLists.js'
import LoadMore from '../components/LoadMore.vue'
import { ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import ReviewQuestionList from '../components/ReviewQuestionList.vue'
import { skills } from '../utils/domain.js'
import { useItemProgress } from '../composables/useItemProgress.js'
import PageState from '../components/PageState.vue'
import LearningItemList from '../components/LearningItemList.vue'

const route=useRoute(), kind=route.params.kind, mistakes=kind==='mistakes'
const level=auth.level
const { removeFavorite } = useFavorite(null, () => level)
const tabs={all:'全部',...skills,vocabulary:'词汇'}
const actionError=ref('')
const {error:topicError,update}=useItemProgress()
const { selected, search, min, days, order, loading, error, load, questions, entries, count, incomplete } = useReviewLists(mistakes,level)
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
      const result = await removeFavorite(row)
      if (!result || result.detached) return
      if (result.error) throw result.error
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
    <ReviewQuestionList :list="questions" :mistakes="mistakes" :training="training" @remove="remove"/>
  </PageState>
</template>
<style scoped>
.categories,.list-toolbar{display:flex;flex-wrap:wrap;gap:6px}
.categories button{background:transparent;color:#50655b;border:0;padding:8px 10px}
.categories button[aria-pressed=true]{background:var(--green-light);color:var(--green)}
.categories small{display:inline;margin-left:4px;color:inherit}
@media(max-width:540px){
  .categories button{min-height:44px}
  .list-toolbar>.button{width:100%}
}
</style>
