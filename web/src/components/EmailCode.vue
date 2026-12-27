<script setup>
import { ref, watch, onUnmounted } from 'vue'
import { api } from '../api/client.js'
import LocalCaptcha from './LocalCaptcha.vue'
const props = defineProps({ purpose: String, email: String })
const code = defineModel({ type: String, required: true })
const picture = ref(null), pending = ref(false), seconds = ref(0), message = ref(''), error = ref('')
let timer
onUnmounted(() => clearInterval(timer))
watch(() => props.email, () => { code.value = message.value = error.value = '' })
async function send() {
  if (pending.value || seconds.value) return
  error.value = message.value = ''
  const email = props.email.trim()
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) { error.value = '请先填写有效邮箱'; return }
  let sent = false
  try {
    const proof = picture.value.proof()
    pending.value = true
    if (props.purpose === 'verify') await api.sendVerification(proof)
    else await api.emailCode({ email, purpose: props.purpose, ...proof })
    sent = true
    if (props.email.trim() === email) {
      message.value = props.purpose === 'reset' ? '若邮箱已验证，将收到重置码，5 分钟内有效。'
        : props.purpose === 'register' ? '若邮箱可注册，将收到验证码，5 分钟内有效。' : '请查收验证码，5 分钟内有效。'
    }
    seconds.value = 60
    timer = setInterval(() => { if (--seconds.value <= 0) clearInterval(timer) }, 1000)
  } catch (e) { error.value = e.message }
  finally {
    if (pending.value && !sent) picture.value?.refresh()
    pending.value = false
  }
}
</script>
<template>
  <div class="codes">
    <LocalCaptcha v-if="!seconds" ref="picture"/>
    <div class="row">
      <label>邮箱验证码<input v-model.trim="code" required inputmode="numeric" autocomplete="one-time-code" maxlength="6" pattern="[0-9]{6}" placeholder="6 位数字"></label>
      <button type="button" class="secondary" :disabled="pending || seconds>0" @click="send">{{ seconds ? seconds+' 秒后重发' : pending ? '发送中…' : '发送验证码' }}</button>
    </div>
    <small v-if="message" role="status" class="muted">{{ message }}</small>
    <small v-if="error" role="alert" class="error">{{ error }}</small>
  </div>
</template>
<style scoped>
.codes{display:grid;gap:12px;min-width:0}
.row{display:grid;grid-template-columns:minmax(0,1fr) auto;align-items:end;gap:10px}
input{min-width:0;width:100%}
button{height:44px;white-space:nowrap;padding:0 12px}
</style>
