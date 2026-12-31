<script setup>
import { useLearningSession, rememberPosition } from '../composables/useLearningSession.js'
import { computed, ref, shallowRef, onMounted, onBeforeUnmount } from 'vue'
import { api } from '../api/client.js'
import { useRoute,useRouter } from 'vue-router'
import { auth } from '../stores/auth.js'
import { learningNames, relatedNames, listValue, itemPath, unitPath, recentUnit, matchRelated } from '../utils/learning.js'
import { useItemProgress, useLearningPractice } from '../composables/useLearning.js'
import LearningActions from '../components/LearningActions.vue'
import JapaneseText from '../components/JapaneseText.vue'
import PaperFrame from '../components/PaperFrame.vue'
import PageState from '../components/PageState.vue'
const learning = useLearningSession()
const route=useRoute(),skill=route.params.skill,id=Number(route.params.id)
const session = shallowRef(learning.find(skill, id))
const siblings = computed(() => session.value?.rows || [])
const item = computed(() => session.value?.index.get(id))
const detail = computed(() => session.value?.details.get(id))
const loading = ref(!item.value), error = ref(''), detailError = ref('')
const personal=computed(()=>!!auth.state.user), content=computed(()=>detail.value?.content||{}), examples=computed(()=>listValue(content.value.examples)), related=computed(()=>listValue(content.value.related_words)), notes=computed(()=>listValue(content.value.notes)), connections=computed(()=>listValue(content.value.connections)), variants=computed(()=>listValue(content.value.variants))
const index=computed(()=>siblings.value.findIndex(r=>r.id===id)), previous=computed(()=>index.value>0?siblings.value[index.value-1]:null), next=computed(()=>index.value>=0?siblings.value[index.value+1]:null)
const {busy:saveBusy,error:saveError,update}=useItemProgress(), {busy:practiceBusy,error:practiceError,start}=useLearningPractice()
const router=useRouter()
const origin=typeof route.query.from==='string' && /^\/(learning\/(units\/\d+|(grammar|vocabulary)\/my)|review\/favorites)(\?|$)/.test(route.query.from)?route.query.from:''
const back=computed(()=>origin||unitPath(item.value.unit_id))
const link=id=>({path:itemPath(skill,id),query:origin?{from:origin}:{}})
const meaning=ref(true),translations=ref(true),exceptions=ref(new Set())
function keys(e){
  if(!item.value||e.repeat||e.defaultPrevented||e.isComposing||e.altKey||e.ctrlKey||e.metaKey||e.shiftKey||
     e.target.closest('input,select,textarea,button,a,[contenteditable]')||document.querySelector('dialog[open]'))return
  const actions={
    ArrowLeft:()=>previous.value&&router.push(link(previous.value.id)),
    ArrowRight:()=>next.value&&router.push(link(next.value.id)),
    Escape:()=>router.push(back.value),
    ' ':()=>meaning.value=!meaning.value,
    Enter:()=>personal.value&&toggle('is_learned'),
    f:()=>personal.value&&toggle('is_favorite')
  }
  if(Object.hasOwn(actions,e.key)){e.preventDefault();actions[e.key]()}
}
function showTranslation(i){return translations.value!==exceptions.value.has(i)}
function flip(i){if(exceptions.value.has(i))exceptions.value.delete(i);else exceptions.value.add(i)}

const target = computed(() => item.value?.word || item.value?.pattern?.replace(/^[～〜~…]+/,'').trim())
const hasTranslations = computed(() => examples.value.some(example => example.zh))
const relatedLinks = computed(() => related.value.map(word => ({
  ...word, targetId:matchRelated(siblings.value,id,word)
})))
const controller = new AbortController()
async function supplement() {
  detailError.value = ''
  try { await learning.supplement(session.value, id) }
  catch (e) { detailError.value = e.message }
}
async function load() {
  error.value = ''
  const { signal } = controller
  if (!item.value) {
    loading.value = true
    try {
      const row = await api.itemDetail(skill, id, signal)
      if (signal.aborted) return
      session.value = learning.fromDirect(row)
    } catch (e) {
      if (!signal.aborted) error.value = e.message
      return
    } finally { loading.value = false }
  }
  const row = item.value
  recentUnit(auth.state.user?.id, row.level, skill, row.unit_id)
  rememberPosition(session.value, id)
  if (!detail.value) supplement()
  if (!session.value.direct) learning.prefetch(session.value)
  else {
    try {
      const ready = await learning.open(row.unit_id)
      if (signal.aborted) return
      learning.prefetch(ready)
    } catch (e) {
      if (!signal.aborted) navigationError.value = e.message
    }
  }
}
const navigationError = ref('')
function toggle(field) { return update(skill, item.value, field) }
onMounted(()=>{load();window.addEventListener('keydown',keys)})
onBeforeUnmount(()=>{controller.abort();window.removeEventListener('keydown',keys)})
</script>
<template>
  <PageState :loading="loading" :error="error" @retry="load">
    <template v-if="item">
      <PaperFrame collapsible :title="item.level+' · '+learningNames[skill]+' · '+item.unit_title"
        :subtitle="'单元内位置 '+(index+1)+' / '+siblings.length">
        <template #compact>
          <RouterLink v-if="next" class="primary button" :to="link(next.id)">下一个</RouterLink>
          <RouterLink v-else :to="back">返回列表</RouterLink>
        </template>
        <template #controls>
          <RouterLink :to="back">← 返回列表</RouterLink>
          <div class="learning-actions">
            <RouterLink v-if="previous" class="secondary button" :to="link(previous.id)">上一个</RouterLink>
            <button v-else class="secondary" disabled>上一个</button>
            <RouterLink v-if="next" class="primary button" :to="link(next.id)">下一个 →</RouterLink>
            <RouterLink v-else class="primary button" :to="back">完成浏览</RouterLink>
          </div>
          <progress :value="index+1" :max="siblings.length||1" aria-label="单元内浏览位置"></progress>
        </template>
        <div class="exam-paper">
          <p v-if="item.level!==auth.level" class="muted">当前内容属于 {{item.level}}，目标等级仍为 {{auth.level}}。</p>
          <article class="learning-detail" :class="skill">
        <header>
          <div class="entry-tools">
            <small class="entry-meta" lang="ja">{{skill==='grammar'?'文法':'語彙'}}　{{item.source_no}}</small>
            <LearningActions v-if="personal" :row="item" :busy="saveBusy!==null" @toggle="toggle"/>
            <RouterLink v-else :to="{name:'login',query:{next:route.fullPath}}">登录后标记及收藏</RouterLink>
          </div>
          <p v-if="saveError" class="error" role="alert">{{saveError}}</p>
          <h1 class="learning-headword" lang="ja">{{item.word||item.pattern}}</h1>
          <div v-if="item.reading || (item.accent!=null && item.accent!=='') || item.part_of_speech" class="entry-title" lang="ja">
            <span v-if="item.reading" class="learning-reading">{{item.reading}}</span>
            <span v-if="item.accent!=null && item.accent!==''" class="accent" title="声调">{{item.accent}}</span>
            <span v-if="item.part_of_speech" class="part">{{item.part_of_speech}}</span>
          </div>
          <button class="text-button" :aria-expanded="meaning" @click="meaning=!meaning">{{meaning?'隐藏释义':'查看释义'}}</button>
          <p v-if="meaning" class="pre meaning">{{item.meaning}}</p>
          <p v-if="meaning && content.explanation && content.explanation!==item.meaning" class="pre">{{content.explanation}}</p>
          <small class="keys">← → 翻页 · 空格切换释义 · Esc 返回<span v-if="personal"> · Enter 标记学习 · F 收藏</span></small>
        </header>
        <p v-if="navigationError" class="error" role="alert">单元导航加载失败，{{ navigationError }}</p>
        <PageState v-if="!detail" :loading="!detailError" :error="detailError" @retry="supplement" />
        <section v-if="skill==='vocabulary'&&(content.origin||variants.length)" class="learning-content-section"><p v-if="content.origin"><strong>原語　</strong>{{content.origin}}</p><p v-if="variants.length"><strong>別表記　</strong><span lang="ja">{{variants.join('／')}}</span></p></section>
        <section v-if="skill==='grammar'&&connections.length" class="learning-content-section"><h3 lang="ja">接続</h3><ul class="learning-connections" lang="ja"><li v-for="(line,i) in connections" :key="i">{{line}}</li></ul></section>
        <section v-if="examples.length" class="learning-content-section">
          <div class="entry-tools">
            <h3 lang="ja">例文</h3>
            <button v-if="hasTranslations" class="text-button" :aria-expanded="translations"
              @click="translations=!translations;exceptions.clear()">{{translations?'隐藏译文':'显示译文'}}</button>
          </div>
          <div v-for="(example,i) in examples" :key="i" class="learning-example">
            <p class="learning-japanese"><JapaneseText :text="example.ja" :highlight="target"/></p>
            <small v-if="example.reading" lang="ja">{{example.reading}}</small>
            <button v-if="example.zh" class="translation" :aria-expanded="showTranslation(i)" @click="flip(i)">{{showTranslation(i)?example.zh:'查看本句译文'}}</button>
            <small v-if="example.source">来源　{{example.source}}</small>
          </div>
        </section>
        <section v-if="skill==='vocabulary' && relatedLinks.length" class="learning-content-section">
          <h3 lang="ja">関連語・慣用表現</h3>
          <div v-for="(word,i) in relatedLinks" :key="i" class="learning-related">
            <span class="pill">{{relatedNames[word.type]||word.type||'关联词'}}</span>
            <div>
              <RouterLink v-if="word.targetId" :to="link(word.targetId)" lang="ja">{{word.word}} ↗</RouterLink>
              <strong v-else lang="ja">{{word.word}}</strong>
              <small lang="ja">{{[word.reading,word.accent,word.part_of_speech].filter(Boolean).join(' · ')}}</small>
              <p class="pre">{{word.meaning}}</p>
            </div>
          </div>
        </section>
        <section v-if="notes.length" class="learning-content-section note"><h3 lang="ja">注意</h3><ul class="learning-notes"><li v-for="(note,i) in notes" :key="i" class="pre">{{note}}</li></ul></section>
      </article>
      <section v-if="detail?.question_count" class="learning-content-section learning-overview">
        <div class="entry-tools">
          <strong>知识点例题 · {{detail?.question_count}} 题</strong>
          <button class="primary" :disabled="practiceBusy" @click="start(skill,item.id,item.level)">
            {{practiceBusy?'正在创建…':'开始例题练习'}}
          </button>
        </div>
        <p v-if="practiceError" class="error" role="alert">{{practiceError}}</p>
        <small v-if="!personal">登录后练习可查看解析并保存记录。</small>
      </section>
        </div>
      </PaperFrame>
    </template>
  </PageState>
</template>

<style scoped>
@media(max-width:700px){.keys{display:none}}
.translation{display:block;text-align:left;font-weight:400;white-space:pre-wrap;overflow-wrap:anywhere;max-width:100%;background:none;padding:4px 0;color:var(--muted)}
.translation:hover{color:var(--green)}
.entry-title{display:flex;align-items:baseline;gap:8px 18px;flex-wrap:wrap}
progress{width:100%;height:4px}
.entry-tools{display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap}
.entry-tools button.text-button{font-size:14px}
.learning-japanese :deep(.target){background:var(--green-light);color:var(--green);font-weight:700;text-decoration:none}
.accent{font:600 15px var(--ui-font);font-variant-numeric:tabular-nums}
.learning-detail .meaning{margin:12px 0 0}
.learning-headword{overflow-wrap:anywhere}
.entry-title{overflow-wrap:anywhere}
.learning-related>div{min-width:0}
.learning-related a{font-size:18px;font-weight:600}
.learning-detail{line-height:1.85;gap:16px;grid-template-columns:minmax(0,1fr)}
@media(max-width:680px){
  .learning-actions{gap:5px}
  .learning-actions .button{padding:7px 9px}
}
.entry-meta,.accent{color:var(--green);font-weight:700}
.learning-headword{font-size:clamp(28px,4vw,40px);margin:0;line-height:1.6}
.entry-title{margin-top:4px}
.part{font-size:14px;color:#38554a;background:var(--green-light);padding:0 8px;border-radius:4px}
.learning-content-section h3{font-size:19px;letter-spacing:.06em;margin:0 0 6px}
.learning-content-section p{margin:4px 0}
.meaning{font-size:18px}
.learning-content-section{counter-reset:sample}
.learning-example{counter-increment:sample;position:relative;padding-left:38px}
.learning-example::before{content:counter(sample);position:absolute;left:0;top:16px;color:var(--green);font-size:14px;border:1px solid #bbc9bd;border-radius:50%;width:23px;line-height:23px;text-align:center}
.learning-example small{color:var(--muted);display:block;font-size:14px}
.grammar .learning-connections{list-style:none;padding:12px 18px;background:#f3f7f3;border-left:3px solid #638270;margin:0;font-size:18px}
.note{padding:15px 20px;background:#faf7ee;border:0}
.note h3{color:#855e28}
</style>
