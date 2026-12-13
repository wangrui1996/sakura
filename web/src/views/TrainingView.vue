<script setup>
import { computed, reactive, ref, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { levels, modes, skills } from '../utils/domain.js'
import { practiceRequest, practiceSettings, sourceNames, usesMaterials } from '../utils/practice.js'
import { guest } from '../utils/guestAttempt.js'
import PageState from '../components/PageState.vue'

const route = useRoute(), router = useRouter(), mode = route.params.mode
const specialized = mode === 'specialized'
const personal = computed(() => !!auth.state.user)
const form = reactive(practiceSettings(specialized ? route.query : {}, auth.level))
const types = ref([]), loading = ref(true), busy = ref(false), error = ref(''), actionError = ref('')
const available = computed(() => Object.keys(skills).filter(key => types.value.some(t => t.skill === key)))
const filtered = computed(() => types.value.filter(t => !form.skill || t.skill === form.skill))
const effectiveSkill = computed(() => form.skill || types.value.find(t => t.code === form.type_code)?.skill || '')
const canGroup = computed(() => specialized && usesMaterials(form.skill))
const materials = computed(() => form.count === 'materials')
const limit = ref(materials.value ? 3 : 20)
let version = 0, disposed = false

watch(() => form.skill, () => {
  if (!filtered.value.some(t => t.code === form.type_code)) form.type_code = ''
  form.count = canGroup.value ? 'materials' : 'questions'
})
watch(materials, value => { limit.value = value ? 3 : 20 })
watch([form, limit], () => { actionError.value = '' }, { deep: true })
watch(() => form.level, () => { form.type_code = ''; load() })
async function load() {
  const token = ++version
  loading.value = true
  error.value = ''
  try {
    const rows = await api.types(form.level)
    if (disposed || token !== version) return
    types.value = rows
    if (!available.value.includes(form.skill)) form.skill = ''
    if (!filtered.value.some(t => t.code === form.type_code)) form.type_code = ''
  } catch (e) {
    if (token === version) error.value = e.message
  } finally {
    if (token === version) loading.value = false
  }
}
async function start(restart = false) {
  if (busy.value || loading.value) return
  if (restart && !window.confirm('从第一题开启新一轮？之前的答卷仍可在练习记录中查看。')) return
  busy.value = true
  actionError.value = ''
  try {
    const body = practiceRequest(mode, form, limit.value, personal.value, restart)
    if (personal.value) {
      const { id } = await api.start(body)
      if (!disposed) await router.push('/attempts/' + id)
    } else {
      const questions = await api.questions(body)
      if (disposed) return
      guest.start({ level: form.level, mode, questions, filter: {
        skill: form.skill, type_code: form.type_code, sources: [...form.sources],
        random: form.random, by_material: materials.value,
      } })
      await router.push('/guest/practice')
    }
  } catch (e) {
    actionError.value = e.status === 409 && e.message.includes('restart=true')
      ? '本轮已练完。选择「从头开始」可开启新一轮。' : e.message
  } finally { busy.value = false }
}
onMounted(load)
onBeforeUnmount(() => { disposed = true; version++ })
</script>

<template>
  <div class="page-heading">
    <p class="eyebrow">FOCUSED PRACTICE</p>
    <h1>{{ modes[mode] }}</h1>
    <p>确认答案后立即判分，已确认的答案不能修改。</p>
  </div>
  <PageState :loading="loading" :error="error" @retry="load">
    <form class="panel training-form" @submit.prevent="start()">
      <fieldset :disabled="busy" class="settings">
        <div class="pair">
          <label v-if="specialized">本次等级
            <select v-model="form.level"><option v-for="l in levels" :key="l">{{ l }}</option></select>
          </label>
          <label>能力分类
            <select v-model="form.skill">
              <option value="">全部能力</option>
              <option v-for="s in available" :key="s" :value="s">{{ skills[s] }}</option>
            </select>
          </label>
        </div>
        <label>题型
          <select v-model="form.type_code">
            <option value="">全部题型</option>
            <option v-for="t in filtered" :key="t.code" :value="t.code">{{ t.name_zh }} · {{ t.name_ja }}</option>
          </select>
        </label>
        <template v-if="specialized">
          <fieldset class="source-block">
            <legend>题目来源</legend>
            <div class="chips">
              <label v-for="(label, key) in sourceNames" :key="key" class="chip source" :class="{selected:form.sources.includes(key)}">
                <input type="checkbox" v-model="form.sources" :value="key">{{ label }}
              </label>
            </div>
            <small v-if="!form.sources.length" class="error" role="alert">请至少选择一种题目来源。</small>
            <small v-else class="muted">同一道题只出现一次。未勾选的真题或模拟题即使出现在单元中，也会排除。</small>
          </fieldset>
          <fieldset>
            <legend>出题顺序</legend>
            <div class="chips">
              <button v-for="(label,i) in ['顺序练习','随机练习']" :key="label" type="button" class="chip"
                :aria-pressed="form.random===!!i" :class="{selected:form.random===!!i}" @click="form.random=!!i">{{ label }}</button>
            </div>
          </fieldset>
        </template>
        <div class="pair">
          <label v-if="specialized && (personal || canGroup)">抽取方式
            <select v-model="form.count">
              <option value="questions">按题数</option>
              <option v-if="canGroup" value="materials">按完整材料</option>
              <option v-if="personal" value="all">{{ form.random ? '全部题目' : '本轮全部剩余题目' }}</option>
            </select>
          </label>
          <label v-if="form.count!=='all'">{{ materials ? '材料数量（1–20）' : '题目数量（1–100）' }}
            <input v-model.number="limit" type="number" min="1" :max="materials?20:100" required>
          </label>
        </div>
        <small v-if="materials" class="muted">每份材料包含符合筛选条件的全部小题，随机时保留材料内的顺序。</small>
        <small v-else-if="specialized && !form.skill && usesMaterials(effectiveSkill)" class="muted">选择对应的阅读或听力能力后，可以按完整材料练习。</small>
        <p v-if="!personal" class="muted">游客进度仅在当前页面保留。登录后可续练并查看解析。</p>
        <p v-else-if="specialized" class="muted">{{ form.random ? '每次重新抽题，不影响顺序练习进度。' : '优先继续未交卷的练习。交卷后从下一批开始，未答题也会跳过。' }}</p>
        <p v-if="actionError" class="error" role="alert">{{ actionError }}</p>
        <div class="chips">
          <button class="primary" :disabled="specialized && !form.sources.length">
            {{ busy ? '正在加载…' : specialized && personal && !form.random ? '开始或继续练习' : '开始训练' }}
          </button>
          <button v-if="specialized && personal && !form.random" type="button" class="secondary"
            :disabled="!form.sources.length" @click="start(true)">从头开始</button>
        </div>
      </fieldset>
    </form>
  </PageState>
</template>

<style scoped>
fieldset{border:0;padding:0;margin:0;min-width:0}
legend{font-weight:600;padding:0;margin-bottom:7px}
.settings{display:grid;gap:16px}
.pair{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,180px),1fr));gap:12px}
.settings label,.settings select,.training-form{min-width:0;max-width:100%}
.training-form{width:100%;max-width:720px;grid-template-columns:minmax(0,1fr)}
.source-block{border-block:1px solid var(--line);padding:15px 0}
.source-block legend{float:left;width:100%}
.source-block .chips{clear:both}
.source-block small{display:block;margin-top:8px}
.source{display:flex;align-items:center;gap:6px;cursor:pointer;padding:7px 10px;border:1px solid var(--line);border-radius:9px}
.source input{margin:0;accent-color:var(--green);width:15px;height:15px}
.settings p{margin:0;font-size:14px}
</style>
