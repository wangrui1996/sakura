<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { auth } from '../../stores/auth.js'
import { setup } from './shared.js'
import Security from './Security.vue'
import Settings from './Settings.vue'
import Directory from './Directory.vue'
import Notices from './Notices.vue'
const router = useRouter(),
  route = useRoute()
const menus = [
  ['管理中心', { overview: '数据概览', users: '用户管理', notices: '站内通知' }],
  ['会员管理', { membership: '会员设置', codes: '激活码管理', records: '激活记录' }],
  [
    '系统设置',
    { account: '管理员设置', import: '导入设置', mail: '邮件设置', contact: '联系我们', support: '支持本站' },
  ],
]
const labels = Object.assign({}, ...menus.map((x) => x[1]))
const section = Object.hasOwn(labels, route.params.section) ? route.params.section : 'overview'
const { data, busy, error, msg, page, load } = setup(section)
const stats = {
  total: '注册用户',
  today: '今日新增',
  online: '当前在线',
  active: '今日活跃',
  verified: '已验证邮箱',
  members: '有效会员',
}
const total = computed(() => data.value?.total ?? data.value?.[0]?.total ?? 0)
async function logout() {
  try {
    await auth.logout()
    await router.replace('/login')
  } catch(e) {
    error.value=e.message
  }
}
</script>
<template>
  <div class="console">
    <aside>
      <div class="brand"><span class="brand-mark">桜</span>Sakura</div>
      <nav v-for="[group, entries] in menus" :key="group">
        <small>{{ group }}</small>
        <RouterLink
          v-for="(name, key) in entries"
          :key="key"
          :class="{ chosen: key === section }"
          :to="key === 'overview' ? '/admin' : '/admin/' + key"
          >{{ name }}</RouterLink
        >
      </nav>
    </aside>
    <main>
      <header>
        <div>
          <small>SAKURA　/　管理后台</small>
          <h1>{{ labels[section] }}</h1>
        </div>
        <div class="bar">admin <button class="secondary" @click="logout">退出</button></div>
      </header>
      <p v-if="error || msg" role="status" class="status" :class="{ error }">{{ error || msg }}</p>
      <fieldset :disabled="busy" v-if="data">
        <template v-if="section === 'overview'"
          ><div class="metrics">
            <div class="panel" v-for="(label, key) in stats" :key="key">
              <span>{{ label }}</span
              ><strong>{{ data[key] }}</strong>
            </div>
          </div>
          <div class="bar">
            <small>在线统计最近 5 分钟有活动的账号，今日按北京时间计算。</small
            ><button class="secondary" @click="load()">刷新</button>
          </div></template
        >
        <Security v-else-if="['account', 'mail'].includes(section)" />
        <Directory v-else-if="['users', 'codes', 'records'].includes(section)" />
        <Notices v-else-if="section === 'notices'" />
        <Settings v-else />
        <div v-if="Array.isArray(data) || (section==='notices' && total>30)" class="bar">
          <span>{{ total }} 条 · 第 {{ page }} 页</span
          ><button class="secondary" :disabled="page <= 1" @click="load(page - 1)">上一页</button
          ><button class="secondary" :disabled="page * 30 >= total" @click="load(page + 1)">下一页</button>
        </div>
      </fieldset>
      <p v-else-if="busy">正在加载…</p>
      <button v-else @click="load()">重试</button>
    </main>
  </div>
</template>
<style>
.console {
  display: grid;
  grid-template-columns: 215px minmax(0, 1fr);
  min-height: 100dvh;
}
.console aside {
  background: white;
  border-right: 1px solid var(--line);
  padding: 25px 16px;
}
.console .brand {
  margin: 0 10px 24px;
}
.console nav {
  display: grid;
  gap: 3px;
  margin: 18px 0;
}
.console nav small {
  padding: 0 12px 4px;
  letter-spacing: 0.08em;
}
.console nav a {
  padding: 8px 12px;
  border-radius: 9px;
  color: var(--ink);
}
.console nav a:hover,
.console .chosen {
  background: var(--green-light);
  color: var(--green);
  font-weight: 600;
  text-decoration: none;
}
.console main {
  padding: 34px clamp(18px, 4vw, 64px);
  width: 100%;
  max-width: 1420px;
  min-width: 0;
  margin: 0 auto;
}
.console header,
.console .bar {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.console header {
  justify-content: space-between;
  margin-bottom: 24px;
}
.console h1,
.console h2,
.console p {
  margin: 0;
  overflow-wrap: anywhere;
}
.console fieldset,
.console .stack {
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 18px;
}
.console .panel {
  min-width: 0;
  display: grid;
  gap: 16px;
  align-content: start;
  grid-template-columns: minmax(0, 1fr);
}
.console .metrics,
.console .grid {
  display: grid;
  gap: 16px;
  grid-template-columns: repeat(auto-fit, minmax(min(230px, 100%), 1fr));
}
.console .metrics strong {
  font-size: 34px;
  color: var(--green);
  line-height: 1.25;
}
.console form {
  max-width: 840px;
}
.console label {
  display: grid;
  gap: 5px;
  min-width: 0;
}
.console label:has(input[type='checkbox']) {
  display: flex;
  gap: 10px;
  align-items: center;
}
.console input[type='checkbox'] {
  width: 17px;
  height: 17px;
  accent-color: var(--green);
}
.console textarea {
  border: 1px solid var(--line);
  border-radius: 9px;
  padding: 10px;
  font: inherit;
  resize: vertical;
  width: 100%;
  min-height: 88px;
}
.console .bar input:not([type='checkbox']),
.console .bar select {
  width: auto;
  max-width: 100%;
  min-width: 0;
}
.console .bar input:not([type='checkbox']) {
  flex: 1 1 180px;
}
.console .status {
  position: sticky;
  top: 8px;
  z-index: 2;
  padding: 12px 16px;
  border-radius: 10px;
  background: #e0f0e5;
  margin-bottom: 16px;
}
.console .status.error {
  background: #ffe8e6;
}
.console .scroll {
  overflow: auto;
  max-width: 100%;
}
.console table {
  font-size: 14px;
  white-space: nowrap;
  width: 100%;
}
.console td,
.console th {
  padding: 12px 10px;
  text-align: left;
  border-bottom: 1px solid var(--line);
}
.console details summary {
  cursor: pointer;
  color: var(--green);
  font-weight: 600;
}
.console details[open] summary {
  margin-bottom: 16px;
}
.console .pre {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.console .tag {
  color: var(--green);
  background: var(--green-light);
  padding: 3px 10px;
  border-radius: 12px;
}
@media (max-width: 780px) {
  .console {
    display: block;
  }
  .console aside {
    padding: 10px 14px;
    overflow: auto;
    display: flex;
    gap: 12px;
  }
  .console aside .brand,
  .console nav small {
    display: none;
  }
  .console nav {
    display: flex;
    white-space: nowrap;
    margin: 0;
  }
  .console main {
    padding: 18px 14px;
  }
  .console header {
    margin-bottom: 14px;
  }
  .console .metrics {
    grid-template-columns: 1fr 1fr;
    gap: 10px;
  }
  .console .panel {
    padding: 16px;
  }
  .console .metrics strong {
    font-size: 26px;
  }
}
</style>
