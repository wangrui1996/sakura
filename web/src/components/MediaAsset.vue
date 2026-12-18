<script setup>
import { ref, computed, onMounted, onBeforeUnmount, watch, inject } from 'vue'
import { api } from '../api/client.js'
import { clipBounds, duration } from '../utils/domain.js'

const props = defineProps({ media: { type: Object, required: true }, exam: Boolean, disabled: Boolean })
const audioCache = inject('attemptAudioCache', null)
const url = ref(''), text = ref(''), error = ref(''), loading = ref(false)
const audio = ref(null), playing = ref(false), current = ref(0), length = ref(0)
const bounds = computed(() => clipBounds(props.media, length.value || Infinity))
const clipLength = computed(() => Number.isFinite(bounds.value.end)
  ? Math.max(0, bounds.value.end - bounds.value.start) : 0)
const locked = computed(() => props.disabled || !length.value || !clipLength.value)
let controller, disposed = false, objectUrl = ''

function releaseUrl() {
  if (objectUrl) URL.revokeObjectURL(objectUrl)
  objectUrl = ''
  url.value = ''
}

async function loadBlob() {
  if (loading.value || disposed) return
  error.value = ''
  loading.value = true
  controller = new AbortController()
  try {
    const { role, asset_id } = props.media
    const blob = await (role === 'audio' && audioCache
      ? audioCache.get(asset_id) : api.media(asset_id, controller.signal))
    if (disposed) return
    if (role === 'subtitle') {
      const value = await blob.text()
      if (!disposed) text.value = value
    } else {
      releaseUrl()
      objectUrl = URL.createObjectURL(blob)
      url.value = objectUrl
    }
  } catch (e) {
    if (!disposed && e.name !== 'AbortError') error.value = e.message
  } finally {
    if (!disposed) loading.value = false
  }
}

function prepareAudio() {
  if (disposed || props.media.role !== 'audio' || props.disabled || loading.value || url.value) return
  error.value = ''
  // Let the browser seek via HTTP Range. Never put the token in the URL.
  url.value = api.mediaUrl(props.media.asset_id)
}

function audioError(event) {
  if (disposed || event.target !== audio.value) return
  const fallback = !objectUrl && !length.value && api.hasToken()
  releaseUrl()
  playing.value = false
  length.value = current.value = 0
  // Native audio cannot attach a Bearer header to protected requests.
  if (fallback && !props.disabled) loadBlob()
  else error.value = '音频加载失败，请检查网络、访问权限或音频格式。'
}

function metadata() {
  const a = audio.value
  if (!a) return
  length.value = a.duration
  if (!clipLength.value) {
    error.value = '音频片段时间无效，请检查起止时间。'
    return
  }
  a.currentTime = bounds.value.start
  current.value = 0
}

function update() {
  const a = audio.value
  if (!a || !length.value || !clipLength.value) return
  const { start, end } = bounds.value
  if (a.currentTime < start - 0.001) a.currentTime = start
  if (a.currentTime >= end) {
    a.pause()
    if (a.currentTime > end + 0.05) a.currentTime = end
  }
  current.value = Math.max(0, Math.min(a.currentTime - start, clipLength.value))
}

async function toggle() {
  const a = audio.value
  if (!a || locked.value) return
  if (!a.paused) return a.pause()
  error.value = ''
  if (a.currentTime >= bounds.value.end - 0.03 || a.currentTime < bounds.value.start) {
    a.currentTime = bounds.value.start
  }
  try {
    await a.play()
  } catch (e) {
    if (!disposed && a === audio.value && e.name !== 'AbortError') error.value = '播放失败：' + e.message
  }
}

function seek(e) {
  if (audio.value && !locked.value) audio.value.currentTime = bounds.value.start + Number(e.target.value)
}

function replay() {
  if (!audio.value || locked.value) return
  audio.value.currentTime = bounds.value.start
  if (audio.value.paused) toggle()
}

watch(() => props.disabled, disabled => {
  if (disabled) audio.value?.pause()
  else prepareAudio()
})
const mediaBlock = ref(null)
let observer
function prepareMedia() {
  observer?.disconnect()
  if (disposed) return
  if (props.media.role === 'image') loadBlob()
  else prepareAudio()
}
onMounted(() => {
  if (!props.exam || typeof IntersectionObserver === 'undefined') return prepareMedia()
  observer = new IntersectionObserver(entries => {
    if (entries.some(entry => entry.isIntersecting)) prepareMedia()
  }, { rootMargin: '450px 0px' })
  observer.observe(mediaBlock.value)
})
onBeforeUnmount(() => {
  observer?.disconnect()
  disposed = true
  controller?.abort()
  const a = audio.value
  if (a) {
    a.pause()
    a.removeAttribute('src')
    a.load()
  }
  releaseUrl()
})
</script>

<template>
  <div ref="mediaBlock" class="media-block">
    <template v-if="media.role === 'audio'">
      <div class="audio-head">
        <span class="tile-icon small">♫</span>
        <div>
          <strong lang="ja">聴解</strong>
          <small v-if="media.start_ms != null">原音频 {{ duration(media.start_ms) }} – {{ duration(media.end_ms) }}</small>
        </div>
      </div>
      <span v-if="loading || (url && !length && !error)" class="muted" role="status">正在加载音频…</span>
      <button v-if="!url && error" class="secondary" :disabled="disabled" @click="prepareAudio">重试</button>
      <template v-if="url">
        <audio ref="audio" :src="url" preload="metadata" @loadedmetadata="metadata"
          @timeupdate="update" @seeking="update" @play="playing = true"
          @pause="playing = false" @ended="playing = false" @error="audioError" />
        <div class="audio-controls">
          <button class="primary" :disabled="locked" @click="toggle">{{ playing ? '暂停' : '播放' }}</button>
          <button class="secondary" :disabled="locked" @click="replay">重听</button>
          <span class="mono">{{ duration(current * 1000) }} / {{ duration(clipLength * 1000) }}</span>
        </div>
        <input type="range" aria-label="音频进度" min="0" :max="clipLength" step="0.1"
          :value="current" :disabled="locked" @input="seek">
      </template>
      <small v-if="exam" class="muted">音频操作不暂停考试计时。</small>
    </template>
    <template v-else-if="media.role === 'image'">
      <span v-if="loading" class="muted">加载图片…</span>
      <img v-if="url" :src="url" alt="题目附图" class="question-image">
      <button v-if="error && !loading" class="secondary" @click="loadBlob">重试图片</button>
    </template>
    <template v-else-if="media.role === 'subtitle'">
      <button v-if="!text" class="secondary" :disabled="loading" @click="loadBlob">{{ loading ? '加载中…' : '查看字幕文件' }}</button>
      <pre v-else class="transcript" lang="ja">{{ text }}</pre>
    </template>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
  </div>
</template>
