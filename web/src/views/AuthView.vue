<script setup>
import { useRequestScope } from '../composables/useRequestScope.js'
const reads = useRequestScope()
import { computed, ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { levels } from '../utils/domain.js'
import LocalCaptcha from '../components/LocalCaptcha.vue'
import EmailCode from '../components/EmailCode.vue'
const route = useRoute(), router = useRouter()
const register = route.name === 'register', reset = route.name === 'reset'
const login = !register && !reset
const name = ref(''), password = ref(''), level = ref(auth.level), email = ref(''), code = ref('')
const busy = ref(false), error = ref(auth.state.error), info = ref(''), config = ref(null)
const challenge=ref('')
const picture = ref(null)
const needsCode = computed(() => reset || (register && config.value?.register_email_verify))
onMounted(async () => {
  try { config.value = await api.authConfig(reads.signal) }
  catch (e) { error.value = e.message }
})
async function submit() {
  if (busy.value) return
  busy.value = true
  error.value = info.value = ''
  try {
    if (!login) {
      const n = new TextEncoder().encode(password.value).length
      if (n < 8 || n > 72) throw new Error('密码长度需为 8–72 字节')
    }
    if (reset) {
      await api.resetPassword({ email: email.value, email_code: code.value, password: password.value })
      password.value = code.value = ''
      info.value = '密码已重置，请使用新密码登录。'
      return
    }
    if (register) {
      if (name.value.includes('@')) throw new Error('用户名不能包含 @')
      await auth.register({ login_name: name.value.trim(), password: password.value, email: email.value,
        target_level: level.value, ...(needsCode.value ? { email_code: code.value } : picture.value.proof()) })
    } else {
      if(challenge.value)await auth.complete(challenge.value,code.value)
      else challenge.value=await auth.login({ identifier: name.value.trim(), password: password.value, ...picture.value.proof() })
    }
    if(!auth.state.user)return
    if(auth.state.user.role==='admin')return await router.replace('/admin')
    const next = route.query.next
    await router.replace(typeof next === 'string' && next.startsWith('/') && !next.startsWith('//') ? next : '/')
  } catch (e) {
    error.value = e.message
    picture.value?.refresh()
  } finally { busy.value = false }
}
</script>
<template><div class="auth-page"><section class="auth-intro brief"><div class="brand"><span class="brand-mark">桜</span>Sakura</div><div><p class="eyebrow">日本語能力試験</p><h1>每天一点，<br>日语更进一步。</h1><p>专项训练、历年真题与听力练习，<br>让每一次作答都成为进步。</p></div><small>JLPT · N1–N5</small></section><section class="auth-main">
  <form class="auth-form panel" @submit.prevent="submit">
    <p class="eyebrow">SAKURA STUDY</p>
    <h1>{{ register ? '创建账号' : reset ? '找回密码' : '欢迎回来' }}</h1>
    <p v-if="info" role="status">{{ info }}</p>
    <p v-else-if="reset && config && !config.register_email_verify" class="muted">暂未开启邮件找回密码。</p>
    <template v-else-if="challenge">
    <p>验证码已发送到管理员邮箱，5 分钟内有效。</p>
    <label>邮箱验证码<input v-model.trim="code" required inputmode="numeric" maxlength="6" autocomplete="one-time-code"/></label>
    <button class="primary" :disabled="busy">验证并登录</button>
    <button type="button" class="text-button" @click="challenge=code=error=''">返回密码登录并重新发送</button></template>
    <template v-else-if="config || login">
      <label v-if="!reset">{{ login ? '用户名或邮箱' : '用户名' }}<input v-model="name" required :maxlength="login ? 254 : 80" autocomplete="username" :placeholder="login ? '请输入用户名或邮箱' : '用户名不能包含 @'"></label>
      <label v-if="!login">{{ reset ? '已验证的邮箱' : '邮箱' }}<input v-model.trim="email" type="email" required maxlength="254" autocomplete="email" placeholder="如 123456@qq.com"></label>
      <label>{{ reset ? '新密码' : '密码' }}<input v-model="password" required type="password" :autocomplete="login ? 'current-password' : 'new-password'" :placeholder="login ? '请输入密码' : '8–72 字节'"></label>
      <label v-if="register">目标等级<select v-model="level"><option v-for="item in levels" :key="item">{{item}}</option></select></label>
      <EmailCode v-if="needsCode" v-model="code" :purpose="route.name" :email="email"/>
      <LocalCaptcha v-else ref="picture"/>
      <button class="primary" :disabled="busy">{{ busy ? '处理中…' : register ? '注册并登录' : reset ? '重置密码' : '登录' }}</button>
    </template>
    <p v-if="error" class="error" role="alert">{{error}}</p>
    <div class="links">
      <RouterLink :to="{name:login ? 'register' : 'login',query:route.query}">{{login ? '立即注册' : '返回登录'}}</RouterLink>
      <RouterLink v-if="login && config?.register_email_verify" :to="{name:'reset',query:route.query}">忘记密码？</RouterLink>
    </div>
    <RouterLink to="/">先不登录，直接学习 →</RouterLink>
  </form>
</section></div></template>
<style scoped>
.auth-main,.auth-form,.auth-form label,.auth-form input{min-width:0}
.auth-main{grid-template-columns:minmax(0,1fr)}
.auth-form{gap:14px;grid-template-columns:minmax(0,1fr)}
.links{display:flex;justify-content:space-between}
@media(max-width:700px){.auth-page{grid-template-rows:auto 1fr}.brief{padding:12px 20px}.brief>div:not(.brand),.brief>small{display:none}.auth-main{padding:12px}.auth-form{padding:18px;gap:11px}}
</style>
