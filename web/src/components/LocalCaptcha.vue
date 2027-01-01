<script setup>
import { useRequestScope } from '../composables/useRequestScope.js'
const reads = useRequestScope()
import { ref, onMounted } from 'vue'
import { api } from '../api/client.js'
const image = ref(''), answer = ref(''), error = ref(''), loading = ref(false)
let id = ''
async function refresh() {
  if (loading.value) return
  loading.value = true
  error.value = answer.value = image.value = id = ''
  try {
    const data = await api.captcha(reads.signal)
    id = data.captcha_id
    image.value = data.image
  } catch (e) { error.value = e.message }
  finally { loading.value = false }
}
function proof() {
  if (!id || !/^\d{4}$/.test(answer.value)) throw new Error('请输入图片中的四位数字')
  return { captcha_id: id, captcha_answer: answer.value }
}
onMounted(refresh)
defineExpose({ proof, refresh })
</script>
<template>
  <div>
    <div class="pair">
      <label>图形验证码<input v-model.trim="answer" maxlength="4" inputmode="numeric" autocomplete="off" placeholder="4 位数字"></label>
      <button type="button" class="picture" :disabled="loading" aria-label="更换图形验证码" title="点击换一张" @click="refresh">
        <img v-if="image" :src="image" alt="四位数字验证码"><span v-else>{{ loading ? '加载中…' : '重新加载' }}</span>
      </button>
    </div>
    <small v-if="error" role="alert" class="error">{{ error }}</small>
  </div>
</template>
<style scoped>
.pair{display:grid;grid-template-columns:minmax(0,1fr) min(46%,144px);gap:10px;align-items:end}
input{width:100%;min-width:0}
.picture{height:44px;border:1px solid var(--line);border-radius:10px;background:#e7f4f2;padding:0;overflow:hidden;cursor:pointer}
.picture img{width:100%;height:100%;object-fit:contain;display:block}
</style>
