<script setup>
import { computed, ref, watch } from 'vue'
import { access, refreshAccess } from '../stores/access.js'
import { api, request, query } from '../api/client.js'
const c = computed(() => access.membership),
  info = ref(null),
  page = ref(1),
  busy = ref(false),
  code = ref(''),
  error = ref(''),
  msg = ref('')
const date = (s) => new Date(s).toLocaleString()
let loadVersion = 0
async function load(n = 1) {
  const version = ++loadVersion
  if (!c.value.Enabled || !c.value.Show) return
  try {
    const result = await request('/me/membership' + query({ page: n }))
    if (version !== loadVersion) return
    info.value = result
    page.value = n
  } catch (e) {
    if (version === loadVersion && e.name !== 'AbortError') error.value = e.message
  }
}
watch(() => c.value.Enabled && c.value.Show, enabled => {
  if (enabled) void load()
  else { loadVersion++; info.value = null }
}, { immediate: true })
async function redeem() {
  if (busy.value) return
  busy.value = true
  msg.value = error.value = ''
  try {
    await api.redeem(code.value)
    code.value = ''
    msg.value = c.value.Success
    await Promise.all([load(), refreshAccess()])
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <template v-if="c.Enabled && c.Show">
    <h2 id="membership">我的{{ c.Name }}</h2>
    <div v-if="info">
      <strong>{{
        info.active
          ? '有效 · 剩余 ' + Math.ceil((Date.parse(info.expires) - Date.now()) / 86400000) + ' 天'
          : info.expires
            ? '已到期'
            : '未开通'
      }}</strong>
      <small v-if="info.expires">到期时间 {{ date(info.expires) }}</small>
      <ul v-if="c.benefits">
        <li v-if="c.benefits.analysis_access==='member'">阅读精读，查看逐句翻译、文法和词源</li>
        <li v-if="c.benefits.audio_access==='member'">播放听力音频，参加包含听力的完整考试</li>
        <li v-if="c.benefits.statistics_access==='member'">查看详细学习统计与每日趋势</li>
        <li v-if="c.benefits.history_days">查看全部学习记录，普通用户可查看最近 {{c.benefits.history_days}} 天</li>
      </ul>
      <p class="pre">{{ c.Description }}</p>
      <p class="pre">{{ c.How }}</p>
      <form v-if="c.Redeem" @submit.prevent="redeem">
        <input required v-model.trim="code" aria-label="激活码" placeholder="请输入激活码" /><button
          class="primary"
          :disabled="busy"
        >
          激活
        </button>
      </form>
      <p v-if="msg" role="status">{{ msg }}</p>
      <details>
        <summary>激活记录</summary>
        <p v-for="r in info.records" :key="r.created_at">
          {{ date(r.created_at) }} · ****{{ r.suffix }} · +{{ r.days }} 天<small
            >有效期至 {{ date(r.new_end) }}</small
          >
        </p>
        <p v-if="!info.records.length">暂无记录</p>
        <button v-if="page > 1" @click="load(page - 1)">上一页</button
        ><button v-if="info.records.length === 30" @click="load(page + 1)">下一页</button>
      </details>
    </div>
    <p v-if="error" class="error">{{ error }}</p>
  </template>
</template>
<style scoped>
form {
  display: flex;
  gap: 8px;
  margin-bottom: 14px;
}
input {
  min-width: 0;
  flex: 1;
}
summary {
  cursor: pointer;
  color: var(--green);
}
.pre {
  white-space: pre-wrap;
}
</style>
