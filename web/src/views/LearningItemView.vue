<script setup>
import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api/client.js'
import { auth } from '../stores/auth.js'
import { learningNames, relatedNames, listValue, itemPath, unitPath } from '../utils/learning.js'
import { getItem, myItems, useItemProgress, useLearningPractice } from '../composables/useLearning.js'
import JapaneseText from '../components/JapaneseText.vue'
import PageState from '../components/PageState.vue'
const route=useRoute(),skill=route.params.skill,id=Number(route.params.id)
const item=ref(null),siblings=ref([]),loading=ref(true),error=ref('')
const personal=computed(()=>!!auth.state.user), content=computed(()=>item.value?.content||{}), examples=computed(()=>listValue(content.value.examples)), related=computed(()=>listValue(content.value.related_words)), notes=computed(()=>listValue(content.value.notes)), connections=computed(()=>listValue(content.value.connections)), variants=computed(()=>listValue(content.value.variants)), questions=computed(()=>listValue(item.value?.example_questions))
const index=computed(()=>siblings.value.findIndex(r=>r.id===id)), previous=computed(()=>index.value>0?siblings.value[index.value-1]:null), next=computed(()=>index.value>=0?siblings.value[index.value+1]:null)
const {busy:saveBusy,error:saveError,update}=useItemProgress(), {busy:practiceBusy,error:practiceError,start}=useLearningPractice()
let seq=0
async function load(){const n=++seq;loading.value=true;error.value='';try{const detail=await getItem(skill,id);if(n!==seq)return;const rows=await (personal.value?myItems(skill,{level:detail.level,unit_id:detail.unit_id}):api.learningItems(detail.unit_id));if(n!==seq)return;const progress=rows.find(r=>r.id===id);item.value={...detail,is_learned:!!progress?.is_learned,is_favorite:!!progress?.is_favorite,learned_at:progress?.learned_at??null};siblings.value=rows}catch(e){if(n===seq)error.value=e.message}finally{if(n===seq)loading.value=false}}
async function toggle(field){const changed=await update(skill,item.value,field);if(changed)item.value={...item.value,...changed}}
onMounted(load);onBeforeUnmount(()=>seq++)
</script>
<template>
  <PageState :loading="loading" :error="error" @retry="load">
    <template v-if="item">
      <div class="entry-nav">
        <RouterLink :to="unitPath(item.unit_id)">← {{item.unit_title}}</RouterLink>
        <span>{{item.level}} · {{learningNames[skill]}}　{{index+1}} / {{siblings.length}}</span>
        <progress :value="index+1" :max="siblings.length||1" aria-label="单元内浏览位置"></progress>
        <p v-if="item.level!==auth.level" class="muted">当前内容属于 {{item.level}}，目标等级仍为 {{auth.level}}。</p>
      </div>
      <article class="panel learning-detail" :class="skill">
        <header>
          <small class="entry-meta" lang="ja">{{skill==='grammar'?'文法':'語彙'}}　{{item.source_no}}</small>
          <div class="entry-title">
            <h1 class="learning-headword" lang="ja">{{item.word||item.pattern}}</h1>
            <span v-if="item.reading" class="learning-reading" lang="ja">{{item.reading}}</span>
            <span v-if="item.accent" class="accent" lang="ja">{{item.accent}}</span>
            <span v-if="item.part_of_speech" class="part" lang="ja">{{item.part_of_speech}}</span>
          </div>
        </header>
        <section class="learning-content-section">
          <h3 lang="ja">意味</h3>
          <p class="pre meaning">{{item.meaning}}</p>
          <p v-if="content.explanation && content.explanation!==item.meaning" class="pre">{{content.explanation}}</p>
        </section>
        <section v-if="skill==='vocabulary'&&(content.origin||variants.length)" class="learning-content-section"><p v-if="content.origin"><strong>原語　</strong>{{content.origin}}</p><p v-if="variants.length"><strong>別表記　</strong><span lang="ja">{{variants.join('／')}}</span></p></section>
        <section v-if="skill==='grammar'&&connections.length" class="learning-content-section"><h3 lang="ja">接続</h3><ul class="learning-connections" lang="ja"><li v-for="(line,i) in connections" :key="i">{{line}}</li></ul></section>
        <section v-if="examples.length" class="learning-content-section"><h3 lang="ja">例文</h3><div v-for="(example,i) in examples" :key="i" class="learning-example"><p class="learning-japanese"><JapaneseText :text="example.ja" :highlight="item.word" /></p><small v-if="example.reading" lang="ja">{{example.reading}}</small><p v-if="example.zh" class="pre muted">{{example.zh}}</p><small v-if="example.source">来源　{{example.source}}</small></div></section>
        <section v-if="skill==='vocabulary'&&related.length" class="learning-content-section"><h3 lang="ja">関連語・慣用表現</h3><div v-for="(word,i) in related" :key="i" class="learning-related"><span class="pill">{{relatedNames[word.type]||word.type||'关联词'}}</span><div><strong lang="ja">{{word.word}}</strong><small lang="ja">{{[word.reading,word.accent,word.part_of_speech].filter(Boolean).join(' · ')}}</small><p class="pre">{{word.meaning}}</p></div></div></section>
        <section v-if="notes.length" class="learning-content-section note"><h3 lang="ja">注意</h3><ul class="learning-notes"><li v-for="(note,i) in notes" :key="i" class="pre">{{note}}</li></ul></section>
        <section class="learning-content-section"><p v-if="saveError" class="error" role="alert">{{saveError}}</p><div v-if="personal" class="learning-actions"><button class="secondary" :class="{'learning-selected':item.is_learned}" :aria-pressed="item.is_learned" :disabled="saveBusy!==null" @click="toggle('is_learned')">{{item.is_learned?'✓ 已学习':'标记已学习'}}</button><button class="secondary" :class="{'learning-selected':item.is_favorite}" :aria-pressed="item.is_favorite" :disabled="saveBusy!==null" @click="toggle('is_favorite')">{{item.is_favorite?'★ 已收藏':'☆ 收藏'}}</button></div><RouterLink v-else :to="{name:'login',query:{next:route.fullPath}}">登录后标记已学习及收藏 →</RouterLink><p class="muted learning-hint">学习完成由你主动确认，浏览或答题不会自动改变学习状态。</p></section>
      </article>
      <section class="panel learning-overview"><h2>知识点例题</h2><p v-if="questions.length">{{questions.length}} 道关联例题 · 固定顺序 · 不计时</p><p v-else class="muted">暂无关联的已发布例题。</p><p v-if="practiceError" class="error" role="alert">{{practiceError}}</p><div class="learning-actions"><button class="primary" :disabled="!questions.length||practiceBusy" @click="start(skill,item.id,item.level,questions)">{{practiceBusy?'正在创建…':'开始例题练习'}}</button></div><small v-if="!personal">游客可以查看判分；登录后练习可查看解析并保存记录。</small></section>
      <div class="panel learning-navigation"><RouterLink v-if="previous" class="secondary button" :to="itemPath(skill,previous.id)">← 上一个</RouterLink><button v-else class="secondary" disabled>← 上一个</button><RouterLink :to="unitPath(item.unit_id)">返回列表</RouterLink><RouterLink v-if="next" class="primary button" :to="itemPath(skill,next.id)">下一个 →</RouterLink><RouterLink v-else class="primary button" :to="unitPath(item.unit_id)">返回单元 →</RouterLink></div>
    </template>
  </PageState>
</template>

<style scoped>
.entry-nav,.entry-title{display:flex;align-items:baseline;gap:8px 18px;flex-wrap:wrap}
.entry-nav{justify-content:space-between;color:var(--muted);font-size:14px}
.entry-nav progress{width:100%;height:5px}
.learning-detail{padding:clamp(20px,4vw,48px);border-radius:6px;line-height:1.85;gap:24px;grid-template-columns:minmax(0,1fr)}
.entry-meta,.accent{color:var(--green);font-weight:700}
.learning-headword{font-size:clamp(28px,4vw,40px);margin:0;line-height:1.6}
.entry-title{margin-top:4px}
.part{font-size:14px;color:#38554a;border:1px solid #bdcfc5;padding:0 8px;border-radius:4px}
.learning-content-section h3{font-size:19px;letter-spacing:.06em;margin:0 0 6px}
.learning-content-section p{margin:4px 0}
.meaning{font-size:18px}
.learning-content-section{counter-reset:sample}
.learning-example{counter-increment:sample;position:relative;padding-left:38px}
.learning-example::before{content:counter(sample);position:absolute;left:0;top:18px;color:var(--green);font-size:14px;border:1px solid #bbc9bd;border-radius:50%;width:23px;line-height:23px;text-align:center}
.learning-example small{color:var(--muted);display:block;font-size:14px}
.grammar .learning-connections{list-style:none;padding:12px 18px;background:#f3f7f3;border-left:3px solid #638270;margin:0;font-size:18px}
.note{padding:15px 20px;background:#faf7ee;border:0}
.note h3{color:#855e28}
</style>
