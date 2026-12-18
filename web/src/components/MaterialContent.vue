<script setup>
import { computed, defineComponent, h } from 'vue'
import MediaAsset from './MediaAsset.vue'

const props = defineProps({
  material: Object,
  exam: Boolean,
  disabled: Boolean
})

const blocks = computed(() => {
  const content = props.material?.content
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

function renderNodes(nodes) {
  return Array.from(nodes).flatMap(node => {
    if (node.nodeType === Node.TEXT_NODE) return [node.textContent]
    if (node.nodeType !== Node.ELEMENT_NODE || node.namespaceURI !== htmlNamespace) return []

    const tag = node.localName
    if (blockedTags.has(tag)) return []
    const children = renderNodes(node.childNodes)
    if (!allowedTags.has(tag)) return children

    const attrs = {}
    if (tag === 'td' || tag === 'th') {
      for (const name of ['colspan', 'rowspan']) {
        const value = node.getAttribute(name)
        if (value && /^[1-9]\d{0,2}$/.test(value)) attrs[name] = Number(value)
      }
    }

    const element = h(tag, attrs, children)
    // 小屏幕仅让表格区域横向滚动，而不是撑宽整个答题页面。
    return tag === 'table'
      ? [h('div', { class: 'reading-table-scroll', tabindex: 0, role: 'region', 'aria-label': '資料の表' }, [element])]
      : [element]
  })
}

const SafeReadingHtml = defineComponent({
  name: 'SafeReadingHtml',
  props: { html: { type: String, default: '' } },
  setup(props) {
    const parsed = computed(() => {
      // template 内容处于惰性状态；不将原始 HTML 插入页面。
      const template = document.createElement('template')
      template.innerHTML = props.html
      const prose = !template.content.querySelector('table, section, h2, h3, h4, ul, ol, dl')
      return { children: renderNodes(template.content.childNodes), prose }
    })
    return () => h('div', {
      class: ['material-text', 'material-html', { 'material-prose': parsed.value.prose }],
      lang: 'ja'
    }, parsed.value.children)
  }
})
</script>

<template>
  <section v-if="material" class="material" :class="{ 'material-rich': rich }">
    <h3 v-if="material.title && !rich" class="material-title" lang="ja">{{ material.title }}</h3>

    <template v-for="(block, i) in blocks" :key="i">
      <SafeReadingHtml v-if="isHtml(block)" :html="plain(block)" />
      <div v-else-if="/【[0-9]+(?:-[a-z])?】/i.test(plain(block))" class="material-text" lang="ja"><span
        v-for="(part,k) in plain(block).split(/【([0-9]+(?:-[a-z])?)】/i)" :key="k"
        :class="{blank:k%2===1}">{{part}}</span></div>
      <div v-else class="material-text" lang="ja">{{ plain(block) }}</div>
    </template>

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
</style>
