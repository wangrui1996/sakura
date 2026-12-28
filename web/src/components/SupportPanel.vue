<script setup>
import { computed, ref, watch } from 'vue'
import NavIcon from './NavIcon.vue'
const props = defineProps({text:String, codes: { type: Array, required: true } })
const emit = defineEmits(['missing'])
const selected = ref(props.codes[0].key)
const keys = computed(() => props.codes.map(code => code.key))
watch(keys, value => { if (!value.includes(selected.value)) selected.value = value[0] })
</script>
<template>
  <p v-if="text" class="pre">{{text}}</p><p v-else>如果 Sakura 对你的日语学习有帮助，欢迎自愿赞助，支持网站维护和内容整理。</p>
  <div v-if="codes.length > 1" class="switcher" role="group" aria-label="支付方式">
    <button v-for="code in codes" :key="code.key" type="button"
      :aria-pressed="selected === code.key" @click="selected = code.key">{{ code.name }}</button>
  </div>
  <div class="cards">
    <figure v-for="code in codes" :key="code.key" :class="[code.key,{ chosen: selected === code.key }]">
      <figcaption>{{ code.name }}</figcaption>
      <img :src="code.url" :alt="code.name+'收款二维码'" @error="emit('missing')">
      <a :href="code.url" download :aria-label="'保存'+code.name+'二维码'">
        <NavIcon name="download"/>保存二维码
      </a>
    </figure>
  </div>
  <small>金额随心，是否赞助均不影响学习功能。</small>
</template>
<style scoped>
.cards{display:flex;gap:14px;justify-content:center;margin:18px 0 14px}
figure{flex:1;max-width:252px;min-width:0;text-align:center;margin:0;padding:14px;background:#fff;border:1px solid var(--line);border-radius:14px}
figcaption{font-size:15px;font-weight:650}
figcaption:before{content:'';display:inline-block;width:9px;height:9px;border-radius:50%;margin-right:8px;background:#139a59}
.alipay figcaption:before{background:#247ade}
img{display:block;width:100%;height:auto;aspect-ratio:1;object-fit:contain;margin:10px auto}
a{display:inline-flex;align-items:center;gap:6px;font-size:14px;padding:5px}
a svg{width:16px;height:16px}
small{text-align:center;font-size:13px}
.switcher{display:none}
@media(max-width:520px){
  .switcher{display:flex;gap:4px;padding:4px;background:#eef3ed;border-radius:12px}
  .switcher button{flex:1;padding:8px;background:transparent;color:var(--muted)}
  .switcher button[aria-pressed=true]{color:var(--green);background:white;box-shadow:0 1px 4px #24332c19}
  .switcher+.cards{margin-top:10px}
  .switcher+.cards figcaption,figure:not(.chosen){display:none}
  img{max-height:40dvh;margin-top:4px}
}
</style>
