<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import EmailCode from './EmailCode.vue'
const config = ref(null), code = ref(''), error = ref(''), busy = ref(false)
onMounted(async () => {
  try { config.value = await api.authConfig() } catch (e) { error.value = e.message }
})
async function verify() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  const user = auth.state.user
  try { await api.verifyEmail(code.value); user.email_verified = true }
  catch (e) { error.value = e.message }
  finally { busy.value = false }
}
</script>
<template>
  <form v-if="auth.state.user" class="account-email" @submit.prevent="verify">
    <div>{{ auth.state.user.email }} · {{ auth.state.user.email_verified ? '已验证' : '未验证' }}</div>
    <template v-if="!auth.state.user.email_verified && config?.register_email_verify">
      <small class="muted">验证后可通过此邮箱找回密码。</small>
      <EmailCode v-model="code" purpose="verify" :email="auth.state.user.email"/>
      <button class="primary" :disabled="busy">验证邮箱</button>
    </template>
    <small v-if="error" class="error" role="alert">{{ error }}</small>
  </form>
</template>
<style scoped>
.account-email{display:grid;gap:14px;max-width:390px;min-width:0;overflow-wrap:anywhere}
</style>
