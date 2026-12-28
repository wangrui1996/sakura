<script setup>
import { ref } from 'vue'
import NavIcon from './NavIcon.vue'
const props = defineProps({text:String, email: { type: String, required: true } })
const link = ref(null), status = ref('')
async function copy() {
  try {
    await navigator.clipboard.writeText(props.email)
    status.value = '邮箱已复制'
  } catch {
    const range = document.createRange()
    range.selectNodeContents(link.value)
    const selection = window.getSelection()
    selection.removeAllRanges()
    selection.addRange(range)
    status.value = '已选中邮箱，请手动复制'
  }
}
</script>
<template>
  <p v-if="text" class="pre">{{text}}</p><p v-else>遇到题目错误、网站故障，或有改进建议，欢迎给我们发邮件。</p>
  <div class="mailbox">
    <a ref="link" :href="'mailto:' + encodeURIComponent(email).replace('%40','@')">{{ email }}</a>
    <button type="button" class="text-button" @click="copy"><NavIcon name="copy"/>复制</button>
  </div>
  <small role="status">{{ status || '点击邮箱可打开邮件应用。反馈题目时，请附上等级和题号。' }}</small>
</template>
<style scoped>
.mailbox{display:flex;align-items:center;gap:12px;padding:12px 14px;margin:16px 0 12px;background:#eef5ee;border:1px solid #dce8dd;border-radius:12px}
.mailbox a{flex:1;min-width:0;overflow-wrap:anywhere;font-weight:600;user-select:all}
.mailbox button{font-size:14px}
</style>
