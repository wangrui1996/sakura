<script setup>
import { computed } from 'vue'
import { access } from '../stores/access.js'
import { auth } from '../stores/auth.js'
const props = defineProps({ kind: { type: String, default: 'audio' } })
const login = computed(() => !auth.state.user && access.membership.benefits?.audio_access === 'login')
const name = computed(() => access.membership.Name || '会员')
const title = computed(
  () =>
    ({
      history: '当前可查看最近 ' + access.history_days + ' 天的已交卷记录',
      statistics: '详细学习分析',
      audio: '音频播放',
      exam: '仅非听力部分计分',
    })[props.kind],
)
const description = computed(
  () =>
    ({
      history: '未完成的作答可继续。' + name.value + '可查看全部记录。',
      statistics: '开通' + name.value + '后可查看学习趋势、能力分布和薄弱题型。',
      audio: login.value ? '登录后可播放音频。' : '开通' + name.value + '后可播放音频，文字内容仍可查看。',
      exam:
        '听力题不计入总题数和未答题。' +
        (login.value ? '登录后可参加完整考试。' : '开通' + name.value + '后可参加完整考试。'),
    })[props.kind],
)
</script>
<template>
  <div class="benefit" lang="zh">
    <template v-if="access.unavailable">权益信息加载失败，请刷新页面重试。</template>
    <template v-else>
      <div>
        <strong>{{ title }}</strong
        ><small>{{ description }}</small>
      </div>
      <RouterLink v-if="!auth.state.user" to="/login">登录</RouterLink>
      <RouterLink v-else-if="access.membership.Enabled && access.membership.Show" to="/settings#membership"
        >查看{{ name }}权益 →</RouterLink
      >
    </template>
  </div>
</template>
<style scoped>
.benefit {
  background: #f6f2e6;
  border: 1px solid #e8dfc5;
  border-radius: 12px;
  color: #725722;
  padding: 12px 16px;
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  font-size: 14px;
}
small {
  margin-top: 3px;
  line-height: 1.6;
  color: #72684e;
}
a {
  font-size: 13px;
  font-weight: 600;
}
</style>
