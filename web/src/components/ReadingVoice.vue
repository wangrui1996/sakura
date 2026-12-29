<script setup>
import { computed } from 'vue'
import { useReadingVoice } from '../composables/useReadingVoice.js'
const props = defineProps({ sentences: { type: Array, required: true } })
const sentences = computed(() => props.sentences)
const { active, phase, error, supported, toggle, stop, play } = useReadingVoice(sentences)
const labels = { idle: '朗读文章', loading: '准备中…', playing: '暂停', paused: '继续朗读' }
</script>

<template>
  <div v-if="sentences.length || $slots.actions" class="voice" lang="zh" role="group" aria-label="阅读工具">
    <template v-if="sentences.length && supported">
      <button class="start" type="button" :disabled="phase==='loading'" @click="toggle">
        <svg viewBox="0 0 20 20" aria-hidden="true">
          <path v-if="phase==='playing'" d="M4 3h4v14H4zm8 0h4v14h-4z"/>
          <path v-else d="M5 2l13 8-13 8z"/>
        </svg>{{ labels[phase] }}
      </button>
      <span>{{ active < 0 ? '共 '+sentences.length+' 句' : (active+1)+' / '+sentences.length+' 句' }}</span>
      <template v-if="phase!=='idle'">
        <button type="button" :disabled="active<=0" @click="play(active-1)">上句</button>
        <button type="button" :disabled="active<0 || active>=sentences.length-1" @click="play(active+1)">下句</button>
        <button type="button" @click="stop">停止</button>
      </template>
      <span v-if="error" role="alert">{{ error }}</span>
    </template>
    <span v-else-if="sentences.length">当前浏览器不支持语音朗读</span>
    <slot name="actions"/>
  </div>
  <slot :active="active"/>
</template>
<style scoped>
.voice{display:flex;align-items:center;flex-wrap:wrap;gap:6px;margin:0 0 14px;font:14px/1.4 system-ui;color:#53685d}
.voice button{display:inline-flex;align-items:center;gap:5px;min-height:34px;padding:5px 10px;border:1px solid #cbded3;border-radius:8px;background:white;color:#23553c;cursor:pointer}
.voice .start{background:var(--green);color:white;border-color:transparent}
.voice svg{width:15px;height:15px;fill:currentColor}
.voice span{margin-inline:4px auto}
.voice button:disabled{opacity:.58;cursor:default}
.voice [role=alert]{color:#973e32}
</style>
