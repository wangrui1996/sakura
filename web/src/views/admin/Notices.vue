<script setup>
import { computed, ref, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { usePanel, date } from './shared.js'
import NoticeBanner from '../../components/NoticeBanner.vue'
import { noticeKinds, noticePath } from '../../stores/notice.js'
const { data, write, error, page, load } = usePanel()
const router = useRouter()
const blank = () => ({ title: '', content: '', kind: 'info', link_url: '', link_text: '', publish: true })
const form = ref(blank()),
  editing = ref(null),
  viewing = ref(null),
  titleField = ref()
const invalid = computed(() => form.value.link_url.trim() && !noticePath(form.value.link_url, router))
function reset() {
  form.value = blank()
  editing.value = null
}
async function edit(row, copy = false) {
  editing.value = copy ? null : row.id
  const { title, kind, content, link_url, link_text } = row
  form.value = { title, kind, content, link_url, link_text, publish: false }
  await nextTick()
  titleField.value?.focus()
}
async function save() {
  if (invalid.value || !form.value.title.trim()) return
  const id = editing.value
  const publish = form.value.publish
  await write(
    id ? 'notices/' + id : 'notices',
    { ...form.value },
    id ? 'PUT' : 'POST',
    publish ? '通知已发布' : '草稿已保存',
  )
  if (!error.value) {
    reset()
    viewing.value = null
  }
}
async function change(row, action) {
  if (action === 'delete' && !confirm('确认删除这条通知及其已读记录？')) return
  const message = { withdraw: '已撤下通知', publish: '通知已发布', delete: '已删除通知' }
  await write('notices/' + row.id + '/' + action, {}, 'POST', message[action])
  if (!error.value) {
    if (row.id === editing.value) reset()
    viewing.value = null
  }
}
</script>
<template>
  <section class="panel">
    <div class="heading">
      <h2>当前通知</h2>
      <button type="button" class="text-button" @click="load(page)">刷新</button>
    </div>
    <template v-if="data.active">
      <NoticeBanner :notice="data.active" preview :key="data.active.id" />
      <div class="heading">
        <small>{{ date(data.active.published_at) }} 发布　·　{{ data.active.reads }} 个账号已读</small>
        <div class="bar">
          <button class="text-button" @click="edit(data.active, true)">复制</button>
          <button class="text-button" @click="change(data.active, 'withdraw')">撤下</button>
          <button class="text-button danger" @click="change(data.active, 'delete')">删除</button>
        </div>
      </div>
    </template>
    <p v-else class="muted">暂无生效通知。发布后，学习页面顶部将显示一条公告。</p>
  </section>
  <form class="panel editor" @submit.prevent="save">
    <div class="heading">
      <h2>{{ editing ? '编辑草稿' : '新建通知' }}</h2>
      <small>仅标题必填</small>
    </div>
    <div class="fields">
      <label
        >通知类型<select v-model="form.kind">
          <option v-for="(label, key) in noticeKinds" :key="key" :value="key">{{ label }}</option>
        </select></label
      >
      <label
        >通知标题<input
          ref="titleField"
          v-model="form.title"
          required
          maxlength="120"
          placeholder="例如，新增 N2 阅读逐句朗读功能"
      /></label>
    </div>
    <label
      >正文<textarea
        v-model="form.content"
        rows="3"
        maxlength="8000"
        placeholder="可选。填写后，用户可在公告栏内展开阅读。"
      />
    </label>
    <div class="fields links">
      <label
        >站内路径<input
          v-model.trim="form.link_url"
          maxlength="1024"
          placeholder="/papers/past"
          :aria-invalid="!!invalid"
      /></label>
      <label
        >链接文字<input
          v-model="form.link_text"
          :disabled="!form.link_url"
          maxlength="16"
          placeholder="立即查看"
      /></label>
    </div>
    <small v-if="invalid" class="error" role="alert"
      >请填写已有的站内页面路径，例如 /learning/grammar。无需添加域名或代理前缀。</small
    >
    <div class="preview">
      <small>实时预览 · 可展开正文，链接仅作展示</small>
      <NoticeBanner :notice="form" :key="editing || 'new'" preview />
    </div>
    <div class="heading">
      <label
        ><input type="checkbox" v-model="form.publish" />立即发布{{
          data.active ? '，替换当前通知' : ''
        }}</label
      >
      <div class="bar">
        <button type="button" class="text-button" @click="reset">{{ editing ? '取消编辑' : '清空' }}</button>
        <button class="primary" :disabled="!!invalid || !form.title.trim()">
          {{ form.publish ? '发布通知' : editing ? '保存修改' : '保存草稿' }}
        </button>
      </div>
    </div>
  </form>
  <section class="panel">
    <div class="heading">
      <h2>通知历史</h2>
      <small>{{ data.total }} 条，含草稿</small>
    </div>
    <p v-if="!data.rows.length" class="muted">暂无历史通知</p>
    <div class="scroll" v-else>
      <table>
        <thead>
          <tr>
            <th>标题</th>
            <th>类型</th>
            <th>状态</th>
            <th>已读</th>
            <th>发布时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <template v-for="row in data.rows" :key="row.id">
            <tr>
              <td class="subject">{{ row.title }}</td>
              <td>{{ noticeKinds[row.kind] }}</td>
              <td>
                <span :class="row.published_at ? 'muted' : 'tag'">{{
                  row.published_at ? '已撤下' : '草稿'
                }}</span>
              </td>
              <td>{{ row.reads }}</td>
              <td>{{ date(row.published_at) }}</td>
              <td>
                <button
                  class="text-button"
                  :aria-expanded="viewing === row.id"
                  @click="viewing = viewing === row.id ? null : row.id"
                >
                  {{ viewing === row.id ? '收起' : '查看' }}
                </button>
                <button class="text-button" @click="edit(row, !!row.published_at)">
                  {{ row.published_at ? '复制' : '编辑' }}
                </button>
                <button
                  v-if="!row.published_at && editing !== row.id"
                  class="text-button"
                  @click="change(row, 'publish')"
                >
                  发布
                </button>
                <button class="text-button danger" @click="change(row, 'delete')">删除</button>
              </td>
            </tr>
            <tr v-if="viewing === row.id">
              <td colspan="6" class="detail">
                <p v-if="row.content">{{ row.content }}</p>
                <p v-if="row.link_url">{{ row.link_text }} → {{ row.link_url }}</p>
                <small>创建于 {{ date(row.created_at) }}</small>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
  </section>
</template>
<style scoped>
.heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
}
.heading h2 {
  font-size: 18px;
}
.console form.editor {
  max-width: none;
}
.fields {
  display: grid;
  grid-template-columns: minmax(140px, 1fr) minmax(0, 3fr);
  gap: 16px;
}
.fields.links {
  grid-template-columns: minmax(0, 2fr) minmax(160px, 1fr);
}
.preview {
  display: grid;
  gap: 8px;
  grid-template-columns: minmax(0, 1fr);
}
.danger {
  color: var(--danger);
}
.console .subject,
.console .detail {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  min-width: 150px;
  max-width: 340px;
}
.detail {
  background: #f8faf7;
}
.detail small {
  margin-top: 6px;
}
@media (max-width: 700px) {
  .fields,
  .fields.links {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
