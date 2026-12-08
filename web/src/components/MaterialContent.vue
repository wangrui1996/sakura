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
    <h3 v-if="material.title" class="material-title" lang="ja">{{ material.title }}</h3>

    <template v-for="(block, i) in blocks" :key="i">
      <SafeReadingHtml v-if="isHtml(block)" :html="plain(block)" />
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
.material.material-rich {
  min-width: 0;
  gap: 18px;
  padding: clamp(18px, 3vw, 30px);
  background: #fffefa;
  border-color: #e1e5dc;
  border-radius: 12px;
}

.material-rich > .material-title {
  margin: 0;
  padding-bottom: 14px;
  border-bottom: 1px solid #dce4d8;
  color: var(--ink, #24332c);
  font-size: clamp(19px, 2.4vw, 23px);
  font-weight: 700;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.material-rich :deep(.material-html) {
  min-width: 0;
  max-width: 100%;
  color: #29362e;
  font-family: "Noto Sans JP", "Hiragino Kaku Gothic ProN", "Yu Gothic", Meiryo,
    "Noto Sans CJK JP", sans-serif;
  font-size: clamp(16px, 1.7vw, 18px);
  font-weight: 400;
  line-height: 2;
  letter-spacing: .025em;
  white-space: normal;
  line-break: strict;
  word-break: normal;
  overflow-wrap: anywhere;
}

.material-rich :deep(.material-html p) {
  margin: 0 0 .9em;
  line-height: inherit;
}
.material-rich :deep(.material-prose > p) { text-indent: 1em; }
.material-rich :deep(.material-html > :last-child) { margin-bottom: 0; }

.material-rich :deep(.material-html u) {
  text-decoration-line: underline;
  text-decoration-color: currentColor;
  text-decoration-thickness: 1.5px;
  text-underline-offset: .22em;
  text-decoration-skip-ink: none;
}
.material-rich :deep(.material-html strong),
.material-rich :deep(.material-html b) { font-weight: 700; }

.material-rich :deep(.material-html h2) {
  margin: 0 0 .8em;
  font-size: 1.25em;
  line-height: 1.5;
  text-align: center;
}
.material-rich :deep(.material-html h3),
.material-rich :deep(.material-html h4) {
  margin: 1.3em 0 .65em;
  padding: .35em .7em;
  border-left: 3px solid #73967c;
  background: #edf2eb;
  color: #31573f;
  font-size: 1.02em;
  line-height: 1.5;
  font-weight: 700;
}
.material-rich :deep(.material-html section) {
  margin: 0 0 1.1em;
  padding: 16px 18px;
  border: 1px solid #dce4d8;
  border-radius: 9px;
  background: #fff;
  min-width: 0;
}
.material-rich :deep(.material-html section > :first-child) { margin-top: 0; }
.material-rich :deep(.material-html section > :last-child) { margin-bottom: 0; }
.material-rich :deep(.material-html ul),
.material-rich :deep(.material-html ol) { margin: .55em 0 1em; padding-inline-start: 1.7em; }
.material-rich :deep(.material-html li) { margin: .25em 0; }
.material-rich :deep(.material-html dd) { margin-inline-start: 1em; }
.material-rich :deep(.material-html blockquote) {
  margin: 1em 0;
  padding: .5em 1em;
  border-left: 3px solid #b6c8b7;
  background: #f5f7f2;
}
.material-rich :deep(.material-html small) {
  display: inline;
  color: #637066;
  font-size: .84em;
  line-height: 1.75;
}
.material-rich :deep(.material-html hr) {
  border: 0;
  border-top: 1px solid #dce4d8;
  margin: 1.2em 0;
}

.material-rich :deep(.reading-table-scroll) {
  max-width: 100%;
  overflow-x: auto;
  margin: .8em 0 1.2em;
  border: 1px solid #cdd9cc;
  border-radius: 8px;
  background: #fff;
}
.material-rich :deep(.material-html table) {
  width: 100%;
  border-collapse: collapse;
  white-space: normal;
  font-size: .86em;
  line-height: 1.65;
  letter-spacing: 0;
  text-align: left;
  font-variant-numeric: tabular-nums;
}
.material-rich :deep(.material-html caption) {
  padding: 10px 12px;
  font-weight: 700;
  text-align: left;
  color: #31573f;
}
.material-rich :deep(.material-html th),
.material-rich :deep(.material-html td) {
  padding: 10px 12px;
  border: 1px solid #dce4d8;
  vertical-align: middle;
  white-space: normal;
  overflow-wrap: normal;
  word-break: normal;
  min-width: 3em;
}
.material-rich :deep(.material-html th) {
  background: #e8efe5;
  color: #31573f;
  font-size: inherit;
  font-weight: 700;
}
.material-rich :deep(.material-html tbody tr:nth-child(even) td) { background: #f7f9f5; }
.material-rich :deep(.material-html tr:last-child td) { border-bottom: 1px solid #dce4d8; }
.material-rich :deep(.material-html td p) { margin: 0; text-indent: 0; }

@media (max-width: 700px) {
  .material.material-rich { padding: 16px; gap: 14px; }
  .material-rich :deep(.material-html) { font-size: 16px; line-height: 1.95; }
  .material-rich :deep(.material-html section) { padding: 12px; }
  .material-rich :deep(.material-html table) { min-width: 360px; }
  .material-rich :deep(.material-html th),
  .material-rich :deep(.material-html td) { padding: 8px; }
}
</style>
