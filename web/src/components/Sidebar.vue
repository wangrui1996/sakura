<script setup>
import { computed, ref, watch, nextTick, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { sections, trainingLinks, activePath } from '../utils/navigation.js'
import NavIcon from './NavIcon.vue'
import { useSite } from '../stores/site.js'
import SiteDialog from './SiteDialog.vue'
import ContactPanel from './ContactPanel.vue'
import SupportPanel from './SupportPanel.vue'
const { entries, refresh } = useSite()
const selected = ref('')
const current = computed(() => entries.value.find(entry => entry.key === selected.value))
watch(current, entry => { if (!entry) selected.value = '' })
function openSite(key) {
  selected.value = key
  refresh(false)
}
const props = defineProps({ compact:Boolean, drawer:Boolean })
const emit = defineEmits(['toggle','close'])
const route = useRoute()
const active = computed(()=>activePath(route))
const expanded = ref(false), sheet = ref(null)
watch(()=>route.fullPath,()=>{ expanded.value = !props.compact && route.name==='training' },{immediate:true})
const flyTop=ref(0)
watch(()=>props.compact,()=>{expanded.value=false})
function toggleTraining(event){
  flyTop.value=Math.max(8,Math.min(event.currentTarget.getBoundingClientRect().top,window.innerHeight-208))
  expanded.value=!expanded.value
}
onMounted(async()=>{
  if(!props.drawer)return
  await nextTick()
  sheet.value?.showModal()
})
</script>
<template>
  <component :is="drawer?'dialog':'aside'" ref="sheet" class="side" :class="{compact,drawer}"
    aria-label="学习导航" @cancel.prevent="emit('close')" @click.self="drawer && emit('close')">
    <button class="dismiss" v-if="compact && expanded" aria-label="关闭分类" @click="expanded=false"/>
    <div class="rail" @keydown.esc="compact && (expanded=false)">
      <div class="mast">
        <RouterLink class="brand" to="/" aria-label="Sakura 学习首页" @click="emit('close')">
          <span class="brand-mark">桜</span><span v-if="!compact">Sakura<small>日本語学習</small></span>
        </RouterLink>
        <button v-if="drawer" class="icon" aria-label="收起导航" @click="emit('close')"><NavIcon name="close"/></button>
      </div>
      <nav aria-label="主要功能">
        <section v-for="section in sections" :key="section.label" :aria-label="section.label || '首页'">
          <h2 v-if="section.label && !compact">{{section.label}}</h2>
          <template v-for="entry in section.entries"  :key="entry.to">
            <div class="row" :class="{active:active===entry.to}">
              <button v-if="entry.icon==='target'" class="training-toggle" :aria-label="entry.name" :title="compact?entry.name:null"
                :aria-expanded="expanded" aria-controls="skills" @click="toggleTraining">
                <NavIcon name="target"/><template v-if="!compact">{{entry.name}}<NavIcon name="down"/></template>
              </button>
              <RouterLink v-else :to="entry.to" :aria-label="entry.name" :title="compact?entry.name:null" @click="emit('close')">
                <NavIcon :name="entry.icon"/><span v-if="!compact">{{entry.name}}</span>
              </RouterLink>
            </div>
            <div v-if="entry.icon==='target'" v-show="expanded" id="skills" :style="compact?{top:flyTop+'px'}:null">
              <RouterLink v-for="link in trainingLinks"  :key="link.skill" :to="link.to"
                :aria-current-value="route.query.skill===link.skill?'page':'false'"
                :class="{chosen:route.name==='training' && route.query.skill===link.skill}"
                @click="compact && (expanded=false);emit('close')">{{link.name}}</RouterLink>
            </div>
          </template>
        </section>
      </nav>
      <footer>
        <div class="row" :class="{active:route.name==='settings'}">
          <RouterLink to="/settings" aria-label="个人设置" title="个人设置" @click="emit('close')">
            <NavIcon name="settings"/><span v-if="!compact">个人设置</span>
          </RouterLink>
        </div>
        <button v-for="entry in entries" :key="entry.key" class="fold site-link" :class="entry.key"
          type="button" :title="compact ? entry.title : null" :aria-label="entry.title"
          aria-haspopup="dialog" @click="openSite(entry.key)">
          <NavIcon :name="entry.key"/><span v-if="!compact">{{ entry.title }}</span>
        </button>
        <button v-if="!drawer" class="fold" :aria-label="compact?'展开导航':'收起导航'"
          :title="compact?'展开导航':'收起导航'" @click="emit('toggle')">
          <NavIcon :name="compact?'expand':'collapse'"/><span v-if="!compact">收起导航</span>
        </button>
      </footer>
    </div>
  </component>
  <SiteDialog v-if="current" :key="current.key" :entry="current" @close="selected=''">
    <ContactPanel v-if="current.email" :text="current.text" :email="current.email"/>
    <SupportPanel v-else :text="current.text" :codes="current.codes" @missing="refresh"/>
  </SiteDialog>
</template>
<style scoped>
.side{height:100dvh;position:sticky;top:0;min-width:0;color:var(--ink);background:white;border:0;border-right:1px solid var(--line);padding:0}
.drawer{position:fixed;inset:0 auto 0 0;margin:0;width:min(280px,86vw);max-height:100dvh}
.drawer::backdrop{background:#142f2666}
.rail{height:100%;display:flex;flex-direction:column;padding:0 12px}
.mast,.row,.row a,.fold,.icon{display:flex;align-items:center}
.mast{justify-content:space-between;min-height:76px;padding:10px 6px}
.brand-mark{width:39px;height:39px;font-size:21px}
.brand small{display:block;font-size:11px}
nav{overflow:auto;overscroll-behavior:contain;scrollbar-width:thin;flex:1;padding:5px 0 12px}
h2{font-size:12px;font-weight:500;color:#66786f;letter-spacing:.08em;margin:16px 12px 5px}
.row,.fold{border-radius:8px;color:#42594d}
.row a,.training-toggle,.fold{padding:9px 12px;gap:12px;font-size:15px;flex:1;color:inherit;text-decoration:none;white-space:nowrap;min-height:40px}
button{background:none;border:0;color:inherit;font-weight:400}
.icon{justify-content:center;padding:7px;border-radius:7px}
.row:hover,.fold:hover,.icon:hover,#skills a:hover{background:#f0f5f0;color:#214f38}
.row.active{background:#e5f0e7;color:#22563c;font-weight:650}
 .training-toggle{display:flex;align-items:center;justify-content:flex-start}
.training-toggle[aria-expanded=true] svg:last-child:not(:first-child){transform:rotate(180deg)}
.training-toggle svg:last-child:not(:first-child){margin-left:auto;width:16px}
.side{z-index:9}
.compact #skills{position:fixed;left:65px;background:white;border-radius:12px;box-shadow:0 6px 24px #14372824;margin:0;padding:8px;width:156px;z-index:2;max-height:95vh;overflow:auto}
.dismiss{position:fixed;inset:0;z-index:1}
#skills{display:grid;margin:4px 0 5px 22px;padding-left:10px;border-left:1px solid #cbdacf}
#skills a{padding:7px 13px;color:#53675e;font-size:14px;border-radius:6px;text-decoration:none}
#skills .chosen{font-weight:bold;color:#21543d;background:#eff6ef}
footer{max-height:55dvh;overflow-y:auto;flex-shrink:0;border-top:1px solid var(--line);padding:6px 0 10px}
.fold{width:100%;color:var(--muted)}
.fold.site-link{justify-content:flex-start;color:#42594d}
.site-link.support svg{color:#bb5972}
.site-link.support:hover{background:#fceff1;color:#9a4055}
.compact .rail{padding:0 8px}
.compact .mast,.compact .row a,.compact .fold{justify-content:center;padding-inline:0}
.compact section+section{margin-top:8px;border-top:1px solid var(--line);padding-top:8px}
@media(max-height:760px){.mast{min-height:60px}h2{margin-top:10px}.row a,.fold{min-height:35px;padding-block:6px}}
</style>
