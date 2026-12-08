<script setup>
import { computed, ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { dateText } from '../utils/domain.js'
import PageState from '../components/PageState.vue'
const route=useRoute(),kind=computed(()=>route.params.kind),mistakes=computed(()=>kind.value==='mistakes'),title=computed(()=>mistakes.value?'错题本':'收藏夹')
const rows=ref([]),types=ref({}),loading=ref(true),error=ref(''),actionError=ref(''),busy=ref(null)
async function load(){loading.value=true;error.value='';try{const [list,dict]=await Promise.all([mistakes.value?api.mistakes():api.favorites(),api.types()]);rows.value=list;types.value=Object.fromEntries(dict.map(t=>[t.code,t.name_zh]))}catch(e){error.value=e.message}finally{loading.value=false}}
async function remove(row){if(busy.value!==null)return;if(!window.confirm(mistakes.value?'确认将本题标记为已掌握？':'确认取消收藏？'))return;busy.value=row.question_id;actionError.value='';try{if(mistakes.value)await api.resolve(row.question_id);else await api.favorite(row.question_id,false);rows.value=rows.value.filter(r=>r.question_id!==row.question_id)}catch(e){actionError.value=e.message}finally{busy.value=null}}
onMounted(load)
</script>
<template><div class="page-heading"><p class="eyebrow">PERSONAL QUESTION BANK</p><h1>{{title}}</h1><p>当前等级 {{auth.state.user.target_level}} · {{mistakes?'已判错且尚未标记掌握的题目。':'在作答页面收藏的题目。'}}</p></div><div class="panel list-toolbar"><div><strong>{{rows.length}} 道题</strong><p class="muted">{{mistakes?'重新训练巩固知识，掌握后可手动移除。':'按题型筛选，集中复习。'}}</p></div><RouterLink v-if="rows.length" class="primary button" :to="`/training/${kind}`">开始{{mistakes?'错题':'收藏'}}训练 →</RouterLink></div><p v-if="actionError" class="error" role="alert">{{actionError}}</p><PageState :loading="loading" :error="error" :empty="!rows.length" :empty-text="mistakes?'当前没有待复习错题。':'还没有收藏题目。'" @retry="load"><div class="panel"><div v-for="row in rows" :key="row.question_id" class="list-row review-row"><div><span class="pill">{{types[row.type_code]||row.type_code}}</span><p lang="ja">{{row.prompt||`听力或材料题 #${row.question_id}`}}</p><small>{{mistakes?`答错 ${row.wrong_count} 次 · ${dateText(row.last_wrong_at)}`:dateText(row.created_at)}}</small></div><button class="secondary" :disabled="busy!==null" @click="remove(row)">{{mistakes?'标记已掌握':'取消收藏'}}</button></div></div></PageState></template>
