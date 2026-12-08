<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { levels } from '../utils/domain.js'
const route = useRoute(), router = useRouter(), register = computed(() => route.name === 'register')
const login_name = ref(''), password = ref(''), target_level = ref(auth.level), busy = ref(false), error = ref(auth.state.error), info = ref('')
async function submit() {
  busy.value = true; error.value = ''; info.value = ''
  const credentials = { login_name: login_name.value.trim(), password: password.value }
  try {
    if (register.value) { const n = new TextEncoder().encode(credentials.password).length; if (n < 8 || n > 72) throw new Error('密码长度需为 8–72 字节'); await api.register({ ...credentials, target_level: target_level.value }); info.value = '注册成功，请继续登录；如登录失败可返回登录页。' }
    await auth.login(credentials)
    const next = route.query.next
    await router.replace(typeof next === 'string' && next.startsWith('/') && !next.startsWith('//') ? next : '/')
  } catch (e) { error.value = e.message } finally { busy.value = false }
}
</script>
<template><div class="auth-page"><section class="auth-intro"><div class="brand"><span class="brand-mark">桜</span>Sakura</div><div><p class="eyebrow">日本語能力試験</p><h1>每天一点，<br>日语更进一步。</h1><p>专项训练、历年真题与听力练习，<br>让每一次作答都成为进步。</p></div><small>JLPT · N1–N5</small></section><section class="auth-main"><form class="auth-form panel" @submit.prevent="submit"><p class="eyebrow">SAKURA STUDY</p><h1>{{register ? '创建账号' : '欢迎回来'}}</h1><p class="muted">{{register ? '选择你的目标等级，开始学习。' : '登录后继续你的日语学习。'}}</p><label>用户名<input v-model="login_name" required maxlength="80" autocomplete="username" placeholder="请输入用户名"></label><label>密码<input v-model="password" required type="password" :autocomplete="register ? 'new-password' : 'current-password'" placeholder="请输入密码"></label><label v-if="register">目标等级<select v-model="target_level"><option v-for="level in levels" :key="level">{{level}}</option></select></label><p v-if="info" class="muted">{{info}}</p><p v-if="error" class="error" role="alert">{{error}}</p><button class="primary" :disabled="busy">{{busy ? '处理中…' : register ? '注册并登录' : '登录'}}</button><p class="muted">{{register ? '已有账号？' : '还没有账号？'}} <RouterLink :to="{path:register ? '/login' : '/register',query:route.query}">{{register ? '返回登录' : '立即注册'}}</RouterLink></p><RouterLink to="/">先不登录，直接学习 →</RouterLink></form></section></div></template>
