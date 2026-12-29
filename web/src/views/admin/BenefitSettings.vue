<script setup>
const benefits = defineModel({ type: Object, required: true })
const days = [7, 30, 90, 0]
function reset() {
  benefits.value = { audio_access: 'member', analysis_access: 'public', statistics_access: 'member', history_days: 30 }
}
</script>
<template>
  <section class="benefits">
    <div class="heading">
      <h2>会员权益</h2>
      <button class="text-button" type="button" @click="reset">恢复默认权益</button>
    </div>
    <p class="muted">以下设置适用于非会员。有效会员可使用精读、播放音频、查看完整统计和全部历史记录。</p>
    <label>
      <span>阅读精读<small>仅在材料已配有精读时显示，考试交卷后可查看。</small></span>
      <select v-model="benefits.analysis_access" aria-label="阅读精读">
        <option value="public">所有人</option>
        <option value="login">登录用户</option>
        <option value="member">仅会员</option>
      </select>
    </label>
    <label>
      <span
        >服务器音频<small
          >含听力练习和考试音频。无权限时，考试只计非听力题。浏览器本地朗读始终开放。</small
        ></span
      >
      <select v-model="benefits.audio_access" aria-label="服务器音频">
        <option value="public">所有人</option>
        <option value="login">登录用户</option>
        <option value="member">仅会员</option>
      </select>
    </label>
    <label>
      <span
        >详细学习统计<small>包含每日趋势、能力分类和薄弱题型分析。基础正确率与学习进度始终可见。</small></span
      >
      <select v-model="benefits.statistics_access" aria-label="详细学习统计">
        <option value="login">登录用户</option>
        <option value="member">仅会员</option>
      </select>
    </label>
    <label>
      <span
        >普通用户历史记录<small
          >按交卷时间计算，只限制查看范围。未完成的练习和考试可继续，旧数据不会被删除。</small
        ></span
      >
      <select v-model="benefits.history_days" aria-label="普通用户历史记录">
        <option v-for="n in days" :value="n" :key="n">{{ n ? '最近 ' + n + ' 天' : '全部记录' }}</option>
      </select>
    </label>
  </section>
</template>
<style scoped>
.benefits {
  border-block: 1px solid var(--line);
  padding: 20px 0 6px;
}
.heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.benefits .muted {
  margin: 8px 0 12px;
  font-size: 13px;
}
.benefits label {
  display: grid;
  grid-template-columns: 1fr 160px;
  gap: 22px;
  align-items: center;
  padding: 15px 0;
}
.benefits label + label {
  border-top: 1px solid var(--line);
}
small {
  font-weight: 400;
  margin-top: 4px;
  line-height: 1.65;
}
@media (max-width: 680px) {
  .benefits label {
    grid-template-columns: 1fr;
    gap: 8px;
  }
}
</style>
