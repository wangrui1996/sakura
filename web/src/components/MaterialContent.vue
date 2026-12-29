<script setup>
import { computed, defineComponent, h } from 'vue'
import { access } from '../stores/access.js'
import { useReadingAnalysis } from '../composables/useReadingAnalysis.js'
import ReadingVoice from './ReadingVoice.vue'
import { sentenceIndex } from '../utils/readingSentences.js'
import MediaAsset from './MediaAsset.vue'

const props = defineProps({
  material: Object,
  reading: Boolean,
  exam: Boolean,
  takingExam: Boolean,
  disabled: Boolean
})

const contentSource = computed(() => props.material?.content)
const blocks = computed(() => {
  const content = contentSource.value
  return Array.isArray(content) ? content : content == null ? [] : [content]
})

function plain(block) {
  if (typeof block === 'string') return block
  if (typeof block?.text === 'string') return block.text
  if (typeof block?.content === 'string') return block.content
  return JSON.stringify(block, null, 2) ?? ''
}

function isHtml(block) {
  return block != null && typeof block === 'object' &&
    (block.format === 'html' || block.type === 'html')
}

const rich = computed(() => blocks.value.some(isHtml))

// 只允许题库排版所需的 HTML 元素。不会执行 HTML 字符串，也不复制事件、
// URL、class、style、id 等属性；仅允许表格的数字型合并单元格属性。
const allowedTags = new Set([
  'p', 'div', 'section', 'span', 'h2', 'h3', 'h4', 'br', 'hr',
  'u', 'strong', 'b', 'em', 'i', 'small', 'sup', 'sub', 'mark',
  'ruby', 'rt', 'rp', 'blockquote', 'ul', 'ol', 'li', 'dl', 'dt', 'dd',
  'table', 'caption', 'thead', 'tbody', 'tfoot', 'tr', 'th', 'td'
])
const blockedTags = new Set([
  'script', 'style', 'iframe', 'object', 'embed', 'link', 'meta',
  'base', 'template', 'noscript', 'form', 'input', 'button', 'textarea',
  'select', 'img', 'video', 'audio', 'source', 'svg', 'math'
])
const htmlNamespace = 'http://www.w3.org/1999/xhtml'

const boundaries = new Set('p div section h2 h3 h4 br hr blockquote li dt dd caption th td tr'.split(' '))

// Use the same sanitized tree for layout and narration. Build it once per text change.
function renderNodes(nodes, index) {
  return Array.from(nodes).flatMap(node => {
    if (node.nodeType === Node.TEXT_NODE) return [index ? { parts: index.add(node.textContent) } : node.textContent]
    if (node.nodeType !== Node.ELEMENT_NODE || node.namespaceURI !== htmlNamespace) return []

    const tag = node.localName
    if (blockedTags.has(tag)) return []
    if (boundaries.has(tag)) index?.flush()
    const children = renderNodes(node.childNodes, tag === 'rt' || tag === 'rp' ? null : index)
    if (boundaries.has(tag)) index?.flush()
    if (!allowedTags.has(tag)) return children

    const attrs = {}
    if (tag === 'td' || tag === 'th') {
      for (const name of ['colspan', 'rowspan']) {
        const value = node.getAttribute(name)
        if (value && /^[1-9]\d{0,2}$/.test(value)) attrs[name] = Number(value)
      }
    }

    return [{ tag, attrs, children }]
  })
}

function htmlRow(text, index, analysis = false) {
  const template = document.createElement('template')
  template.innerHTML = text
  const prose = analysis || !template.content.querySelector('table, section, h2, h3, h4, ul, ol, dl')
  const nodes = renderNodes(template.content.childNodes, index)
  index?.flush()
  if (analysis) {
    for (const node of nodes) if (node.tag === 'blockquote') node.attrs.lang = 'zh-CN'
  }
  return { nodes, html: true, prose, analysis }
}

const analysisId = computed(() => props.reading && !props.takingExam && props.material?.has_analysis
  ? props.material.id : null)
const { open, model, busy, error, toggle } = useReadingAnalysis(
  analysisId, computed(() => access.analysis), text => [htmlRow(text, null, true)]
)

const documentModel = computed(() => {
  const index = props.reading ? sentenceIndex() : null
  const rows = blocks.value.map(block => {
    const text = plain(block)
    if (isHtml(block)) return htmlRow(text, index)
    const nodes = text.split(/【([0-9]+(?:-[a-z])?)】/i).map((value,i) => {
      if (i % 2) return { tag:'span', attrs:{ class:'blank' }, children:[value] }
      return index ? { parts:index.add(value) } : value
    })
    index?.flush()
    return { nodes }
  })
  return { rows, sentences:index?.sentences || [] }
})

function draw(nodes, active) {
  return nodes.flatMap(node => {
    if (typeof node === 'string') return [node]
    if (node.parts) return node.parts.map(({id,value}) => id < 0 ? value :
      h('span', { class: { 'spoken-now': id===active } }, value))
    const el = h(node.tag,node.attrs,draw(node.children,active))
    return node.tag === 'table'
      ? [h('div',{class:'reading-table-scroll',tabindex:0,role:'region','aria-label':'資料の表'},[el])]
      : [el]
  })
}
const MaterialBody = defineComponent({
  props: { rows:Array, active:{type:Number,default:-1} },
  setup: props => () => props.rows.map(row => h('div',{
    class:['material-text',{'material-html':row.html,'material-prose':row.prose,'material-analysis':row.analysis}],lang:'ja'
  },draw(row.nodes,props.active)))
})
</script>

<template>
  <section v-if="material" class="material" :class="{ 'material-rich': rich || open }">
    <h3 v-if="material.title && !rich" class="material-title" lang="ja">{{ material.title }}</h3>
    <ReadingVoice v-if="reading" :sentences="open ? [] : documentModel.sentences">
      <template v-if="analysisId && access.analysis" #actions>
        <small v-if="error" role="alert">{{ error }}</small>
        <button type="button" class="analysis-toggle" :disabled="busy" :aria-busy="busy"
          :aria-pressed="open" @click="toggle">{{ open ? '原文' : busy ? '加载中…' : '精读' }}</button>
      </template>
      <template #default="{ active }">
        <div v-if="model" v-show="open" class="analysis-body"><MaterialBody :rows="model"/></div>
        <MaterialBody v-if="!open" :rows="documentModel.rows" :active="active"/>
      </template>
    </ReadingVoice>
    <MaterialBody v-else :rows="documentModel.rows"/>

    <MediaAsset
      v-for="(media, i) in material.media || []"
      :key="`${media.asset_id}:${media.role}:${i}`"
      :media="media"
      :exam="exam"
      :disabled="disabled"
    />
  </section>
</template>

<style scoped>
.material :deep(.spoken-now){background:#ffeb9e;color:#513900;border-radius:3px;box-decoration-break:clone;-webkit-box-decoration-break:clone}
.material.material-rich{min-width:0;gap:0;padding:10px 0 16px;border:0;background:none;border-radius:0}
.material-rich :deep(.material-html){
  min-width:0;max-width:100%;font-family:var(--mincho);line-height:2.05;
  white-space:normal;line-break:strict;overflow-wrap:anywhere;text-align:justify;
}
.material-rich :deep(.material-html p){margin:0 0 .55em;line-height:inherit}
.material-rich :deep(.material-prose > p){text-indent:1em}
.material-rich :deep(.material-html u){text-underline-offset:.2em;text-decoration-skip-ink:none}
.material-rich :deep(.material-html :is(h2,h3,h4)){font:700 1em/1.7 var(--mincho);margin:1em 0 .5em}
.material-rich :deep(.material-html h2){font-size:1.12em;text-align:center}
.material-rich :deep(.material-html section){min-width:0;margin:1em 0;border:1px solid currentColor;padding:.7em 1em}
.material-rich :deep(.material-html :is(ul,ol)){padding-inline-start:1.6em}
.material-rich :deep(.material-html small){display:inline;color:inherit;font-size:.85em}
.material-rich :deep(.material-html blockquote){margin:1em 0;padding-inline:1em;border-left:1px solid}
.material-rich :deep(.reading-table-scroll){max-width:100%;overflow-x:auto;margin:.6em 0 1.1em}
.material-rich :deep(.material-html table){width:100%;border-collapse:collapse;font:inherit;font-size:.92em;line-height:1.65;text-align:left}
.material-rich :deep(.material-html :is(th,td)){padding:.45em .7em;border:1px solid #404542;min-width:3.5em;overflow-wrap:normal}
.material-rich :deep(.material-html th){background:#f3f3f3;text-align:center}
.material-rich :deep(.material-html td p){margin:0;text-indent:0}
.material-rich :deep(.material-html :last-child){margin-bottom:0}
.analysis-body{min-width:0}
.analysis-toggle{margin-inline-start:auto;min-width:4.8em;justify-content:center}
.analysis-toggle[aria-pressed=true]{border-color:var(--green);color:var(--green)}
.material-rich :deep(.material-analysis blockquote){
  margin:.4em 0 1.35em;padding:.7em 1em;border-inline-start:3px solid var(--green);
  border-radius:0 8px 8px 0;background:color-mix(in srgb,var(--green) 6%,transparent);
  font:normal .9em/1.75 system-ui,sans-serif;text-align:start;color:var(--muted);
}
.material-rich :deep(.material-analysis blockquote strong){color:var(--green)}
.material-rich :deep(.material-analysis blockquote :is(ul,ol)){margin:.25em 0 .7em;padding-inline-start:1.3em}
.material-rich :deep(.material-analysis blockquote li + li){margin-top:.25em}
</style>
