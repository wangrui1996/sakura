<script setup>
import { onMounted, onBeforeUnmount, ref } from 'vue'
import NavIcon from './NavIcon.vue'
defineProps({ entry: { type: Object, required: true } })
defineEmits(['close'])
const box = ref(null)
onMounted(() => box.value.showModal())
onBeforeUnmount(() => box.value?.close())
</script>
<template>
  <Teleport to="body">
    <dialog ref="box" aria-labelledby="site-title" :class="{ wide: entry.codes?.length > 1 }"
      @click.self="box.close()" @close="$emit('close')">
      <div class="inside">
        <header>
          <span class="symbol" :class="entry.key"><NavIcon :name="entry.key"/></span>
          <h2 id="site-title">{{ entry.title }}</h2>
          <button type="button" aria-label="关闭弹窗" autofocus @click="box.close()"><NavIcon name="close"/></button>
        </header>
        <slot/>
      </div>
    </dialog>
  </Teleport>
</template>
<style scoped>
dialog{width:min(440px,94vw);max-width:none;max-height:90dvh;padding:0;border:none;border-radius:18px;color:var(--ink);box-shadow:0 18px 60px #10291f33;overscroll-behavior:contain}
dialog.wide{width:min(540px,94vw)}
dialog::backdrop{background:#122c2470}
.inside{padding:24px}
header{display:flex;align-items:center;gap:12px;margin-bottom:18px}
h2{margin:0;flex:1}
.symbol,button{display:grid;place-items:center;border-radius:12px;width:40px;height:40px;padding:0;background:var(--green-light);color:var(--green)}
.symbol.support{background:#fcecef;color:#b55269}
button{background:transparent;color:var(--muted)}
button:hover{background:#f2f5f1}
button:focus-visible{outline-offset:-3px}
@media(max-width:520px){.inside{padding:18px}}
</style>
