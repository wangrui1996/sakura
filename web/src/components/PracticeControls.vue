<script setup>
import {computed,onBeforeUnmount,ref,watch} from 'vue'
import {orders,scopes} from '../utils/practice.js'
import {clock} from '../utils/exam.js'
const props=defineProps({filter:Object,types:Array,personal:Boolean,specialized:Boolean,disabled:Boolean,ready:Boolean,round:Number})
const emit=defineEmits(['change','defaults','restart','end'])
const elapsed=ref(0)
let start=performance.now()
watch(()=>props.round,()=>{start=performance.now();elapsed.value=0})
const tick=setInterval(()=>{elapsed.value=performance.now()-start},1000)
onBeforeUnmount(()=>clearInterval(tick))

const shortNames={
  reading_short:'短文',reading_medium:'中文',reading_long:'長文',
  grammar_form:'文の文法１',grammar_order:'文の文法２',
}
const typeOptions=computed(()=>[
  {code:'',name:'全部题型',short:'全部'},
  ...props.types.map(t=>{
    const name=t.name_ja || t.name_zh
    return {code:t.code,name,short:shortNames[t.code] || name}
  }),
])
const icons={
  type_code:'M3 4h6l3 2 3-2h6v15h-6l-3 2-3-2H3zM12 6v15',
  scope:'M3 5h18l-7 8v6l-4 2v-8z',
  order:'M3 6h3c5 0 7 12 12 12h3m-3-3 3 3-3 3M3 18h3q2 0 4-3m4-6q2-3 4-3h3m-3-3 3 3-3 3',
}
const fields=computed(()=>{
  const list=[{key:'type_code',label:'题型',options:typeOptions.value}]
  const options=map=>Object.entries(map).map(([code,name])=>({code,name}))
  if(props.personal && props.specialized)list.push({key:'scope',label:'练习范围',options:options(scopes)})
  list.push({key:'order',label:'出题顺序',options:options(props.filter.scope==="pending"?{recent:"最近答错",...orders}:orders).filter(o=>props.personal || o.code!=='errors')})
  return list.map(field=>{
    const current=field.options.find(o=>o.code===props.filter[field.key])
    return {...field,text:current?.code ? current.short || current.name : current?.name}
  })
})
function select(key,value){
  if(!props.disabled && props.filter[key]!==value)emit('change',key,value)
}
</script>
<template>
  <div class="time" role="timer"><small>本次用时</small>{{clock(elapsed)}}</div>
  <button class="primary finish" :disabled="disabled" @click="emit('end')">结束练习</button>
  <div v-if="ready" class="choices">
    <div class="types" role="group" aria-label="题型">
      <button v-for="t in typeOptions" :key="t.code" type="button" :title="t.name"
        :aria-pressed="filter.type_code===t.code" :disabled="disabled" @click="select('type_code',t.code)">
        {{t.short}}
      </button>
    </div>
    <div class="fields">
      <label v-for="field in fields" :key="field.key" :class="field.key">
        <svg aria-hidden="true" viewBox="0 0 24 24"><path :d="icons[field.key]"/></svg>
        <span>{{field.text}}</span>
        <svg aria-hidden="true" class="arrow" viewBox="0 0 24 24"><path d="m5 9 7 7 7-7"/></svg>
        <select :aria-label="field.label" :value="filter[field.key]" :disabled="disabled"
          @change="select(field.key,$event.target.value)">
          <option v-for="o in field.options" :value="o.code" :key="o.code">{{o.name}}</option>
        </select>
      </label>
    </div>
    <div class="actions">
      <button type="button" :disabled="disabled" @click="emit('defaults')">恢复默认</button>
      <button type="button" :disabled="disabled" @click="emit('restart')">
        <svg aria-hidden="true" viewBox="0 0 24 24"><path d="M4 8h16l-4-4M20 16H4l4 4"/></svg>换一组
      </button>
    </div>
  </div>
</template>
<style scoped>
.choices,.types,.fields,.actions,.fields label{display:flex;align-items:center;min-width:0}
.choices{width:100%;flex-wrap:wrap;gap:0 18px;border-top:1px solid var(--line);margin-bottom:-10px;color:#45594e;font-size:14px}
.choices button{background:none;color:inherit;font-size:inherit;border:0;border-radius:0;font-weight:400;padding:8px 5px;gap:5px}
.choices button:not(:disabled):hover,.fields label:hover{color:var(--green)}
.types{flex-wrap:wrap;gap:0 10px}
.types button{position:relative;min-height:46px}
.types button[aria-pressed=true]{color:var(--green);font-weight:700}
.types button[aria-pressed=true]::after{content:"";position:absolute;inset:auto 2px 0;height:3px;border-radius:2px;background:currentColor}
.actions{margin-left:auto;gap:12px;color:var(--muted);font-size:13px}
.actions button:last-child{color:var(--green)}
.fields{gap:0}
.fields label{position:relative;gap:6px;min-height:42px;white-space:nowrap}
.fields label.type_code{display:none}
.fields .order:not(:first-child)::before{content:"";height:14px;width:1px;background:var(--line);margin:0 10px 0 16px}
.fields .type_code+.order::before{display:none}
.fields label:focus-within{outline:2px solid #9ac5a5;outline-offset:2px;border-radius:4px}
.fields label:has(select:disabled){opacity:.6}
.fields select{position:absolute;inset:0;opacity:0;width:100%;height:100%;cursor:pointer;padding:0;font-size:16px}
.fields select:disabled{cursor:wait}
.choices svg{width:16px;height:16px;flex:none;fill:none;stroke:currentColor;stroke-width:1.7;stroke-linejoin:round;stroke-linecap:round}
.choices .arrow{width:12px}
@media(min-width:701px) and (max-width:1020px){
  .types{width:100%}
  .types button{min-height:38px}
}
@media(max-width:700px){
  .types{display:none}
  .fields label.type_code{display:flex}
  .choices{margin-bottom:-6px;gap:6px 14px}
  .fields label+label::before,.fields .order:not(:first-child)::before{display:block;content:"";height:14px;width:1px;background:var(--line);margin:0 5px 0 10px}
  .fields label{gap:5px}
}
@media(max-width:580px){
  .choices{display:contents}
  .actions{order:1;gap:2px}
  .actions button{padding:8px 4px}
  .finish{order:2}
  .fields{order:3;width:100%;border-top:1px solid var(--line);font-size:13px;margin-bottom:-6px}
  .fields label{gap:4px;flex:0 1 auto}
  .fields label+label::before,.fields .order:not(:first-child)::before{margin:0 4px 0 8px}
  .fields span{overflow:hidden;text-overflow:ellipsis}
}
@media(max-width:370px){
  .choices svg:not(.arrow){display:none}
  .actions{font-size:12px}
}
</style>
