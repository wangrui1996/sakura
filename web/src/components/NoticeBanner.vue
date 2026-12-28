<script setup>
import { computed, ref, useId, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { noticeKinds, noticePath } from '../stores/notice.js'
import NavIcon from './NavIcon.vue'
const props = defineProps({ notice: { type: Object, required: true }, preview: Boolean })
defineEmits(['close'])
const router = useRouter(),
  expanded = ref(false),
  bodyId = useId()
const kind = computed(() => (Object.hasOwn(noticeKinds, props.notice.kind) ? props.notice.kind : 'info'))
const path = computed(() => noticePath(props.notice.link_url, router))
const content = computed(() => props.notice.content?.trim())
const linkText = computed(() => props.notice.link_text?.trim() || '立即查看')
const title = computed(() => props.notice.title?.trim() || '通知标题')
// Title-only notices need a way to reveal clipped text on narrow screens.
const strip = ref(null),
  clipped = ref(false)
function measure() {
  if (expanded.value || content.value) return
  const label = strip.value?.querySelector('.caption')
  if (label)
    clipped.value = label.scrollWidth > label.clientWidth + 1 || label.scrollHeight > label.clientHeight + 1
}
let observer
onMounted(() => {
  measure()
  observer = new ResizeObserver(measure)
  observer.observe(strip.value)
})
onUnmounted(() => observer?.disconnect())
watch(
  [title, content, path],
  () => {
    expanded.value = false
    clipped.value = false
  },
  { flush: 'pre' },
)
watch([title, content, path, expanded], measure, { flush: 'post' })
</script>
<template>
  <section class="announcement" :class="[kind, { expanded }]" :aria-label="noticeKinds[kind]">
    <div class="strip" ref="strip">
      <NavIcon :name="kind" />
      <span class="category">{{ noticeKinds[kind] }}</span>
      <button
        v-if="content || clipped"
        class="headline"
        type="button"
        :aria-expanded="expanded"
        :aria-controls="content ? bodyId : undefined"
        @click="expanded = !expanded"
      >
        <span class="caption">{{ title }}</span>
        <span class="toggle"
          ><span>{{ expanded ? '收起' : content ? '查看详情' : '展开标题' }}</span
          ><NavIcon name="down"
        /></span>
      </button>
      <component
        v-else
        :is="path && !preview ? 'RouterLink' : 'span'"
        class="headline"
        :to="path && !preview ? path : undefined"
      >
        <span class="caption">{{ title }}</span>
      </component>
      <component
        :is="preview ? 'span' : 'RouterLink'"
        v-if="path"
        :to="preview ? undefined : path"
        class="action"
      >
        <span>{{ linkText }}</span><NavIcon name="arrow" />
      </component>
      <button
        v-if="!preview"
        type="button"
        class="close-notice"
        aria-label="关闭通知"
        @click="$emit('close')"
      >
        <NavIcon name="close" />
      </button>
    </div>
    <div v-if="content" v-show="expanded" :id="bodyId" class="body" tabindex="0">
      <p>{{ content }}</p>
      <time v-if="notice.published_at" :datetime="notice.published_at">{{
        new Date(notice.published_at).toLocaleString('zh-CN', { hour12: false })
      }}</time>
    </div>
  </section>
</template>
<style scoped>
.announcement {
  --bg: #eff5f9;
  color: #426783;
  background: var(--bg);
  border: 1px solid color-mix(in srgb, currentColor 17%, transparent);
  border-radius: 12px;
  min-width: 0;
  font-size: 14px;
  container-type: inline-size;
}
.update {
  --bg: #eaf3ed;
  color: #34674e;
}
.important {
  --bg: #fff6e5;
  color: #946420;
}
.maintenance {
  --bg: #fcedeb;
  color: #a34d45;
}
.strip,
.headline,
.action,
.toggle,
.close-notice {
  display: flex;
  align-items: center;
}
.strip {
  min-height: 46px;
  padding: 0 16px;
  gap: 12px;
}
.strip svg {
  width: 18px;
  height: 18px;
  flex: none;
}
.category {
  font-weight: 650;
  white-space: nowrap;
  border-right: 1px solid color-mix(in srgb, currentColor 25%, transparent);
  padding-right: 12px;
  line-height: 1.15;
}
.strip button,
.strip a {
  background: transparent;
  color: inherit;
  border: 0;
  padding: 0;
  font: inherit;
  line-height: 1.5;
  text-decoration: none;
}
.strip button:focus-visible,
.strip a:focus-visible {
  outline: 2px solid currentColor;
  outline-offset: 1px;
}
.headline {
  flex: 1;
  min-width: 0;
  gap: 12px;
  text-align: left;
  justify-content: space-between;
  min-height: 40px;
}
.caption {
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.expanded .caption {
  white-space: normal;
  overflow-wrap: anywhere;
  padding: 8px 0;
}
.action,
.toggle {
  flex: none;
  gap: 4px;
  font-size: 13px;
  white-space: nowrap;
  min-height: 38px;
}
.strip .action {
  font-size: 13px;
  font-weight: 600;
  max-width: 30%;
}
.action span {
  overflow: hidden;
  text-overflow: ellipsis;
}
.strip .toggle svg,
.strip .action svg {
  width: 15px;
  height: 15px;
}
.expanded .toggle svg {
  transform: rotate(180deg);
}
.strip a:hover,
.headline:hover .toggle {
  text-decoration: underline;
}
.strip .close-notice {
  justify-content: center;
  width: 36px;
  height: 36px;
  margin: 0 -9px 0 -5px;
  flex: none;
}
.close-notice:hover {
  background: color-mix(in srgb, currentColor 9%, transparent);
}
.body {
  max-height: 240px;
  overflow: auto;
  border-top: 1px solid color-mix(in srgb, currentColor 15%, transparent);
  margin: 0 16px;
  padding: 12px 0 16px;
  line-height: 1.8;
}
.body p {
  margin: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  color: var(--ink);
}
time {
  display: block;
  margin-top: 8px;
  font-size: 12px;
}
@container (max-width:690px) {
  .category,
  .toggle span {
    display: none;
  }
  .strip {
    min-height: 40px;
    padding: 0 12px;
    gap: 7px;
    font-size: 13px;
  }
  .strip svg {
    width: 16px;
    height: 16px;
  }
  .headline {
    gap: 4px;
  }
  .caption {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    white-space: normal;
    overflow-wrap: anywhere;
  }
  .expanded .caption {
    -webkit-line-clamp: unset;
  }
  .strip .close-notice {
    width: 40px;
    height: 40px;
    margin: 0 -10px 0 -6px;
  }
  .body {
    margin: 0 12px;
    font-size: 13px;
  }
  .strip .action {
    min-width: 32px;
    justify-content: center;
  }
  .action span {
    position: absolute;
    width: 1px;
    height: 1px;
    clip-path: inset(50%);
  }
  .strip .action svg {
    width: 18px;
    height: 18px;
  }
}
@media (max-width: 700px) {
  .announcement {
    border-radius: 10px;
  }
}
</style>
