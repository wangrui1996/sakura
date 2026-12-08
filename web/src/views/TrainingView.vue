<script setup>
import { computed, ref, onMounted, watch } from 'vue'
import { useRoute,useRouter } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { modes,skills,trainingInput } from '../utils/domain.js'
import { guest } from '../utils/guestAttempt.js'
import PageState from '../components/PageState.vue'
const route=useRoute(),router=useRouter(),mode=computed(()=>route.params.mode)
const types=ref([]),skill=ref(''),type=ref(''),limit=ref(20),loading=ref(true),error=ref(''),actionError=ref(''),busy=ref(false)
const byMaterial=computed(()=>!auth.state.user&&(skill.value||types.value.find(t=>t.code===type.value)?.skill)==='reading')
const availableSkills=computed(()=>[...new Set(types.value.map(t=>t.skill))]), filtered=computed(()=>types.value.filter(t=>!skill.value||t.skill===skill.value))
watch(skill,()=>{if(!filtered.value.some(t=>t.code===type.value))type.value=''})
watch(byMaterial,value=>{limit.value=value?3:20})
async function load(){loading.value=true;error.value='';try{types.value=await api.types(auth.level);if(mode.value==='specialized')skill.value=auth.level==='N2'&&availableSkills.value.includes('reading')?'reading':availableSkills.value.includes('listening')?'listening':''}catch(e){error.value=e.message}finally{loading.value=false}}
async function start(){if(busy.value)return;busy.value=true;actionError.value='';try{const n=Number(limit.value), max=byMaterial.value?20:100;if(!Number.isInteger(n)||n<1||n>max)throw new Error(`数量必须为 1–${max} 的整数`);if(!auth.state.user){if(mode.value!=='specialized')throw new Error('请先登录');const questions=await api.questions({level:auth.level,skill:skill.value,type_code:type.value,random:true,...(byMaterial.value?{material_limit:n}:{limit:n})});guest.start({level:auth.level,mode:mode.value,questions});await router.push('/guest/practice')}else{const {id}=await api.start(trainingInput(mode.value,skill.value,type.value,n));await router.push(`/attempts/${id}`)}}catch(e){actionError.value=e.message}finally{busy.value=false}}
onMounted(load)
</script>
<template><div class="page-heading"><p class="eyebrow">FOCUSED PRACTICE</p><h1>{{modes[mode]}}</h1><p>当前等级 {{auth.level}} · 每题确认后立即判分，答过的题不能修改。</p></div><PageState :loading="loading" :error="error" @retry="load"><form class="panel training-form" @submit.prevent="start"><h2>训练设置</h2><label>能力分类</label><div class="chips"><button type="button" class="chip" :class="{selected:skill===''}" @click="skill=''">全部</button><button v-for="s in availableSkills" :key="s" type="button" class="chip" :class="{selected:skill===s}" @click="skill=s">{{skills[s]||s}}</button></div><label>题型<select v-model="type"><option value="">全部题型</option><option v-for="t in filtered" :key="t.code" :value="t.code">{{t.name_zh}} · {{t.name_ja}}</option></select></label><label>{{byMaterial?'文章数量':'题量上限'}}<input v-model.number="limit" type="number" min="1" :max="byMaterial?20:100" required></label><p class="muted">{{byMaterial?'按完整文章抽取，实际小题数取决于每篇文章。':'题库不足时，实际题量可能少于设定值。'}}<span v-if="!auth.state.user"> 游客练习不会保存到学习记录。</span></p><p v-if="actionError" class="error">{{actionError}}</p><button class="primary" :disabled="busy">{{busy?'正在创建…':'开始训练'}}</button></form></PageState></template>
