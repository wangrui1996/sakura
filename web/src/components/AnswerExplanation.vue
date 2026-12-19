<script setup>
import { chooseNumber, results } from '../utils/domain.js'
const props = defineProps({item:Object,collapseCorrect:Boolean,guest:Boolean,personal:Boolean})
function choice(id) {
  const options = props.item.options || []
  const index = options.findIndex(o => o.id === id)
  return index < 0 ? '—' : chooseNumber(props.item, options[index], index)
}
</script>
<template>
  <section class="review-box" aria-label="判分与解析">
    <div role="status" class="verdict">
      <strong :class="item.result">{{results[item.result]}}</strong>
      <span>你的答案 <b :class="item.result">{{item.selected_option_id==null?'未答':choice(item.selected_option_id)}}</b></span>
      <span>正确答案 <b class="correct">{{choice(item.correct_option_id)}}</b></span>
    </div>
    <p v-if="guest" class="muted"><RouterLink to="/login">登录</RouterLink> 后重新开始练习，可查看解析及听力原文。游客记录不会保存。</p>
    <template v-else-if="personal">
      <details v-if="item.explanation" :open="!collapseCorrect || item.result!=='correct'">
        <summary><span lang="ja">解説</span> 答案解析</summary>
        <p class="pre">{{item.explanation}}</p>
      </details>
      <details v-if="item.transcript">
        <summary><span lang="ja">スクリプト</span> 听力原文</summary>
        <p class="pre" lang="ja">{{item.transcript}}</p>
      </details>
    </template>
  </section>
</template>
<style scoped>
.review-box{border-radius:0;background:none;border-top:1px solid #aab9af;padding:16px 0 0;gap:14px}
.verdict{display:flex;gap:12px 22px;align-items:center;flex-wrap:wrap;font-size:15px}
.verdict b{display:inline-block;text-align:center;padding:2px 8px;border-radius:4px}
.correct{color:#205b42}.wrong{color:#a4313d}
b.correct{background:#e5f3e9}b.wrong{background:#fde9eb}
summary{cursor:pointer;font-size:14px;color:var(--green);padding:6px 0}
summary span{font-weight:700;font-size:18px;margin-right:6px}
details p{line-height:1.9;overflow-wrap:anywhere}
details p[lang=ja]{font-size:18px}
</style>
