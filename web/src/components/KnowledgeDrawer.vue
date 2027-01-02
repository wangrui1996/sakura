<script setup>
import { useRequestScope } from '../composables/useRequestScope.js'
const reads = useRequestScope()
import { ref,onMounted,onBeforeUnmount } from 'vue'
import {api} from '../api/client.js'
import {useItemProgress} from '../composables/useItemProgress.js'
import LearningActions from './LearningActions.vue'
import JapaneseText from './JapaneseText.vue'
const props=defineProps({attempt:Object,question:Number,personal:Boolean})
defineEmits(['close'])
const dialog=ref(null),points=ref([]),loading=ref(true),failure=ref('')
const {update,error}=useItemProgress()
const {unit_id,level,unit_skill:skill}=props.attempt
function load() {
  loading.value = true
  failure.value = ''
  const filter = { question_id:props.question }
  return reads.runLatest(signal => props.personal
    ? api.myLearningItems(skill, { level, unit_id, ...filter }, signal)
    : api.learningItems(unit_id, filter, signal), {
    success: rows => { points.value = rows },
    failure: e => { failure.value = e.message },
    finish: () => { loading.value = false }
  })
}
function toggle(point,field){
  point.level = level
  return update(skill,point,field)
}
let previous
onMounted(()=>{
  previous=document.body.style.overflow
  document.body.style.overflow='hidden'
  dialog.value.showModal()
  load()
})
onBeforeUnmount(()=>{document.body.style.overflow=previous})
</script>
<template>
  <dialog ref="dialog" aria-label="关联知识点" @close="$emit('close')" @click.self="dialog.close()">
    <div class="drawer">
      <header><b>关联知识点</b><button class="secondary" @click="dialog.close()">关闭</button></header>
      <p v-if="loading">正在加载…</p>
      <p v-else-if="failure" role="alert">{{failure}} <button @click="load">重试</button></p>
      <p v-else-if="!points.length">本题暂无关联知识点</p>
      <p v-if="error" class="error">{{error}}</p>
      <article v-for="p in points" :key="p.id">
        <div class="entry-tools"><small>{{skill==='grammar'?'文法':'語彙'}} · {{p.source_no}}</small>
          <LearningActions v-if="personal" :row="p" @toggle="toggle(p,$event)"/>
        </div>
        <h2 lang="ja">{{p.word||p.pattern}}</h2>
        <small lang="ja">{{[p.reading,p.accent,p.part_of_speech].filter(Boolean).join('　')}}</small>
        <p class="pre">{{p.meaning}}</p>
        <p v-if="p.content.explanation" class="pre">{{p.content.explanation}}</p>
        <section v-if="p.content.connections?.length"><h3>接续</h3>
          <div v-for="line in p.content.connections" :key="line" lang="ja">{{line}}</div>
        </section>
        <section v-if="p.content.examples?.length"><h3>例句</h3>
          <p v-for="(ex,i) in p.content.examples" :key="i"><JapaneseText :text="ex.ja"/><br><small>{{ex.zh}}</small></p>
        </section>
        <section v-if="p.content.notes?.length"><h3>注意事项</h3>
          <p v-for="line in p.content.notes" :key="line">{{line}}</p>
        </section>
      </article>
    </div>
  </dialog>
</template>
<style scoped>
dialog{padding:0;border:0;margin:0 0 0 auto;width:min(500px,100%);max-width:100%;height:100dvh;max-height:100dvh;color:inherit;overscroll-behavior:contain}
dialog::backdrop{background:#112d2966}
.drawer{padding:0 24px 32px;line-height:1.8;overflow-wrap:anywhere;min-height:100%}
header{display:flex;align-items:center;justify-content:space-between;position:sticky;top:0;background:white;padding:14px 0;z-index:1}
article,section,header{border-bottom:1px solid var(--line)}
section{padding:12px 0}
h2,h3{color:var(--green);margin:6px 0}
small{color:var(--muted)}
@media(max-width:680px){dialog{width:100%;margin:auto 0 0;height:80dvh;border-radius:18px 18px 0 0}.drawer{padding:0 16px 28px}}
</style>
