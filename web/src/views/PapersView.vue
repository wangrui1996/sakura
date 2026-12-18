<script setup>
import { computed, ref, onMounted } from 'vue'
import { useRoute,useRouter } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { guest } from '../utils/guestAttempt.js'
import PageState from '../components/PageState.vue'
const route=useRoute(), router=useRouter(), kind=computed(()=>route.params.kind), title=computed(()=>kind.value==='mock'?'模拟考试':'历年真题')
const year=ref(''), month=ref(''), rows=ref([]), loading=ref(true), error=ref(''), actionError=ref(''), busy=ref(false)
let seq=0
async function load(){const n=++seq;loading.value=true;error.value='';try{const result=await api.papers({level:auth.level,kind:kind.value,year:year.value,month:month.value});if(n===seq)rows.value=result}catch(e){if(n===seq)error.value=e.message}finally{if(n===seq)loading.value=false}}
async function start(paper){if(busy.value||!window.confirm((auth.state.user?"离开页面仍会计时。":"游客刷新或离开页面将丢失进度。")+"按阶段计时，超时可继续作答。提交后不能返回，阶段间休息不计时。确认开始？"))return;busy.value=true;actionError.value='';try{const mode=kind.value==='mock'?'mock_exam':'past_exam';if(auth.state.user){const {id}=await api.start({mode,paper_id:paper.id});await router.push(`/attempts/${id}`)}else{const data=await api.paper(paper.id,{index_only:1});guest.start({level:auth.level,mode,paper:data});await router.push('/guest/practice')}}catch(e){actionError.value=e.message}finally{busy.value=false}}
onMounted(load)
</script>
<template><div class="page-heading"><p class="eyebrow">EXAM PRACTICE</p><h1>{{title}}</h1><p>当前等级 {{auth.level}} · {{auth.state.user?'考试由服务端计时，交卷后显示答案。':'游客考试由浏览器计时，交卷后显示答案，不保存历史。'}}</p></div><form v-if="kind==='past'" class="panel filter-bar" @submit.prevent="load"><label>年份<input v-model="year" type="number" min="1" placeholder="全部年份"></label><label>月份<select v-model="month"><option value="">全部月份</option><option v-for="m in 12" :key="m" :value="m">{{m}} 月</option></select></label><button class="primary" :disabled="loading">筛选</button><button type="button" class="secondary" @click="year='';month='';load()">重置</button></form><p v-if="actionError" class="error">{{actionError}}</p><PageState :loading="loading" :error="error" :empty="!rows.length" empty-text="当前等级没有符合条件的已发布试卷。" @retry="load"><div class="card-grid"><article v-for="paper in rows" :key="paper.id" class="panel paper-card"><span class="pill">{{paper.level}} · {{title}}</span><h2>{{paper.title}}</h2><p class="muted">{{paper.exam_year ? `${paper.exam_year} 年 ${paper.exam_month ?? '—'} 月` : '练习试卷'}}</p><button class="primary" :disabled="busy" @click="start(paper)">开始考试</button></article></div></PageState></template>
