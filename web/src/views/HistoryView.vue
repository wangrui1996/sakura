<script setup>
import { computed,ref,onMounted } from 'vue'
import { api } from '../api/client.js'
import { levels,modes,dateText } from '../utils/domain.js'
import PageState from '../components/PageState.vue'
const rows=ref([]),loading=ref(true),error=ref(''),level=ref(''),mode=ref(''),status=ref('')
const filtered=computed(()=>rows.value.filter(r=>(!level.value||r.level===level.value)&&(!mode.value||r.mode===mode.value)&&(!status.value||r.status===status.value)))
async function load(){loading.value=true;error.value='';try{rows.value=await api.history()}catch(e){error.value=e.message}finally{loading.value=false}}
onMounted(load)
</script>
<template><div class="page-heading"><p class="eyebrow">STUDY HISTORY</p><h1>练习记录</h1><p>查看所有等级的作答记录，或继续尚未提交的练习。</p></div><div class="panel filter-bar"><label>等级<select v-model="level"><option value="">全部</option><option v-for="l in levels" :key="l">{{l}}</option></select></label><label>模式<select v-model="mode"><option value="">全部</option><option v-for="(name,code) in modes" :key="code" :value="code">{{name}}</option></select></label><label>状态<select v-model="status"><option value="">全部</option><option value="active">未交卷</option><option value="submitted">已交卷</option></select></label><button class="secondary" @click="load">刷新</button></div><PageState :loading="loading" :error="error" :empty="!filtered.length" empty-text="没有符合筛选条件的练习记录。" @retry="load"><div class="panel table-scroll"><table><thead><tr><th>等级 / 模式</th><th>开始时间</th><th>交卷时间</th><th>状态</th><th>操作</th></tr></thead><tbody><tr v-for="row in filtered" :key="row.id"><td><strong>{{row.level}}</strong> · {{modes[row.mode]}}</td><td>{{dateText(row.started_at)}}</td><td>{{dateText(row.submitted_at)}}</td><td><span class="pill">{{row.status==='submitted'?'已交卷':'未交卷'}}</span></td><td><RouterLink :to="`/attempts/${row.id}${row.status==='submitted'?'/result':''}`">{{row.status==='submitted'?'查看结果':'继续作答'}}</RouterLink></td></tr></tbody></table></div></PageState><p class="muted">已超过截止时间但尚未读取的考试，进入作答详情后由后端自动结算。</p></template>
