import { onBeforeUnmount, ref, watch } from 'vue'

// SpeechSynthesis has a single queue per window. Stop only the owning article.
let release
export function useReadingVoice(sentences) {
  const synth = window.speechSynthesis
  const supported = !!synth && typeof window.SpeechSynthesisUtterance === 'function'
  const active = ref(-1), phase = ref('idle'), error = ref('')
  let current, timer
  function stop() {
    clearTimeout(timer)
    current = null
    if (release === stop) {
      release = undefined
      synth.cancel()
    }
    phase.value = 'idle'
    active.value = -1
  }
  function fail() {
    stop()
    error.value = '无法朗读，请检查设备是否已安装日语语音包。'
  }
  function play(index) {
    if (!supported || !sentences.value[index]) return
    release?.()
    release = stop
    error.value = ''
    phase.value = 'loading'
    try {
      const utterance = new SpeechSynthesisUtterance(sentences.value[index])
      current = utterance
      utterance.lang = 'ja-JP'
      const available = synth.getVoices()
      const voices = available.filter(v => /^ja(?:[-_]|$)/i.test(v.lang))
      if (available.length && !voices.length) return fail()
      const voice = voices.find(v => v.localService) || voices[0]
      if (voice) utterance.voice = voice
      utterance.onstart = () => {
        if (current !== utterance) return
        clearTimeout(timer)
        active.value = index
        phase.value = 'playing'
      }
      utterance.onerror = () => { if (current === utterance) fail() }
      utterance.onend = () => {
        if (current !== utterance) return
        clearTimeout(timer)
        current = null
        active.value = -1
        release = undefined
        if (index + 1 < sentences.value.length) play(index + 1)
        else stop()
      }
      timer = setTimeout(() => { if (current === utterance) fail() }, 12000)
      synth.speak(utterance)
    } catch { fail() }
  }
  function toggle() {
    // Mobile speech engines vary in pause support. Resume from the current sentence.
    if (phase.value === 'playing') {
      current = null
      phase.value = 'paused'
      synth.cancel()
    } else play(Math.max(0, active.value))
  }
  watch(() => JSON.stringify(sentences.value), () => { stop(); error.value = '' })
  onBeforeUnmount(stop)
  return { active, phase, error, supported, toggle, stop, play }
}
