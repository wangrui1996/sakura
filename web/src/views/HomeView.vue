<script setup>
import { ref,computed,onMounted } from 'vue'
import { auth } from '../stores/auth.js'
import { api } from '../api/client.js'
import { homeCards,attemptPath } from '../utils/navigation.js'
import { percent,dateText } from '../utils/domain.js'
import { itemPath,learningNames } from '../utils/learning.js'
import { recordTitle } from '../utils/records.js'
import PageState from '../components/PageState.vue'
import AbilityBars from '../components/AbilityBars.vue'
import NavIcon from '../components/NavIcon.vue'
const user=auth.state.user,level=auth.level
const loading=ref(!!user),error=ref(''),history=ref([]),stats=ref([]),positions=ref([]),learning=ref([]),wrong=ref(0)
const total=computed(()=>stats.value.find(r=>!r.mode)||{})
const active=computed(()=>history.value.filter(r=>r.level===level && r.status==='active').slice(0,3))
const cards=homeCards.filter(c=>/^\/(training|papers)|mistakes/.test(c.to))
async function load(){
  if(!user)return
  loading.value=true;error.value=''
  try{
    const [list,s,items,summary,m]=await Promise.all([api.history(),api.statistics({level}),api.positions(level),api.learningStatistics({level}),api.mistakes()])
    history.value=list;stats.value=s;learning.value=summary;wrong.value=m.length
    positions.value=items.filter((r,i)=>items.findIndex(x=>x.skill===r.skill)===i)
  }catch(e){error.value=e.message}finally{loading.value=false}
}
onMounted(load)
</script>
<template>
  <div class="page-heading"><p class="eyebrow">JLPT　{{level}}</p>
    <h1>{{user?user.login_name+'，你好！':'欢迎学习日语！'}}</h1><p lang="ja">今日も一緒に頑張りましょう。</p>
  </div>
  <PageState :loading="loading" :error="error" @retry="load">
    <template v-if="user">
      <div class="metric-grid">
        <RouterLink class="panel metric" v-for="r in learning" :key="r.skill" :to="'/learning/'+r.skill">
          <span>{{learningNames[r.skill]}}</span><strong>{{r.learned}} / {{r.total}}</strong><progress :aria-label="learningNames[r.skill]" :value="r.learned" :max="r.total||1"/>
        </RouterLink>
        <RouterLink class="panel metric" to="/statistics"><span>累计正确率</span><strong>{{percent(total.correct,total.total)}}</strong><small>已结算 {{total.total||0}} 题</small></RouterLink>
        <RouterLink class="panel metric" to="/review/mistakes"><span>待复习错题</span><strong>{{wrong}}</strong><small>进入错题本 →</small></RouterLink>
      </div>
      <section v-if="positions.length || active.length" class="panel"><h2>继续学习</h2>
        <RouterLink class="list-row" v-for="r in positions" :key="r.skill" :to="itemPath(r.skill,r.item_id)">
          <span>{{r.title}} · <b lang="ja">{{r.label}}</b></span>继续浏览 →
        </RouterLink>
        <RouterLink v-for="r in active" :key="r.id" class="list-row" :to="attemptPath(r)">
          <span>{{recordTitle(r)}} · 已答 {{r.answered}} / {{r.total}}</span>继续作答 →
        </RouterLink>
      </section>
    </template>
    <section v-else class="panel list-toolbar">游客可直接学习和练习，登录后可同步进度。<RouterLink class="primary button" to="/login">登录</RouterLink></section>
    <div class="shortcuts">
      <RouterLink v-for="c in user?cards:homeCards.filter(c=>!c.to.startsWith('/review'))" :key="c.to" class="panel action-card" :to="c.to">
        <NavIcon :name="c.icon"/>{{c.name}}
      </RouterLink>
    </div>
    <template v-if="user">
      <AbilityBars :rows="stats"/>
      <section class="panel"><div class="section-heading"><h2>最近记录</h2><RouterLink to="/history">全部记录 →</RouterLink></div>
        <p v-if="!history.length" class="muted">完成第一次练习后，这里会显示作答记录。</p>
        <RouterLink v-for="r in history.slice(0,5)" :key="r.id" class="list-row" :to="attemptPath(r)"><span>{{recordTitle(r)}}<small>{{dateText(r.started_at)}}</small></span>{{r.status==='active'?'继续作答':percent(r.correct,r.total)}} →</RouterLink>
      </section>
    </template>
  </PageState>
</template>
<style scoped>
.shortcuts{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:12px}
.shortcuts a{flex-direction:row;align-items:center;font-weight:600;color:var(--green)}
.list-row span{flex:1;overflow-wrap:anywhere;color:var(--ink)}
@media(max-width:680px){.shortcuts{grid-template-columns:1fr 1fr}.shortcuts a{padding:12px;font-size:14px}}
</style>
