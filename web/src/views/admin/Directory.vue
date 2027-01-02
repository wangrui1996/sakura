<script setup>
import { ref, reactive } from 'vue'
import { request } from '../../api/client.js'
import { usePanel, date, copy } from './shared.js'
const { data, filters, section, write, run, load, fetchPage } = usePanel()
const batch = reactive({ Name: '', Count: 10, Days: 30, Deadline: '', Channel: '', Note: '' })
const issued = ref([]),
  days = ref(0),
  selected = ref(null)
const states = { unused: '未使用', used: '已使用', expired: '已过期', revoked: '已作废' }
function generate() {
  run(async () => {
    issued.value = await request('/admin/codes', {
      method: 'POST',
      body: { ...batch, Deadline: batch.Deadline ? new Date(batch.Deadline).toISOString() : null },
    })
    days.value = batch.Days
    filters.value = {}
    await fetchPage(1)
  }, '生成成功，请立即导出完整激活码')
}
function download() {
  const csv = ['activation_code,duration_days', ...issued.value.map((c) => c + ',' + days.value)].join('\r\n')
  const a = document.createElement('a')
  a.href = URL.createObjectURL(new Blob([csv], { type: 'text/csv' }))
  a.download = 'sakura-' + Date.now() + '.csv'
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 2000)
}
function revoke(id) {
  if (confirm('确认作废该激活码？')) write('codes/' + id + '/revoke', {}, 'POST', '已作废')
}
function reset() {
  filters.value = {}
  selected.value = null
  load()
}
</script>
<template>
  <details v-if="section === 'codes'" class="panel">
    <summary>＋ 批量生成激活码</summary>
    <form class="stack" @submit.prevent="generate">
      <div class="grid">
        <label>批次名称<input v-model.trim="batch.Name" required /></label>
        <label
          >会员天数<input type="number" v-model.number="batch.Days" min="1" max="36500" required
        /></label>
        <label>数量<input type="number" v-model.number="batch.Count" required min="1" max="1000" /></label>
        <label>兑换截止时间（可选）<input type="datetime-local" v-model="batch.Deadline" /></label>
        <label>来源渠道<input v-model.trim="batch.Channel" /></label
        ><label>备注<input v-model.trim="batch.Note" /></label>
      </div>
      <div><button class="primary" :disabled="!!issued.length">生成激活码</button></div>
    </form>
  </details>
  <section v-if="issued.length" class="panel">
    <strong>完整激活码只显示一次，离开本页将无法再次导出</strong>
    <textarea readonly :value="issued.join('\n')" />
    <div class="bar">
      <button class="primary" @click="download">导出 CSV</button
      ><button class="secondary" @click="run(() => copy(issued.join('\n')), '已复制')">复制全部</button
      ><button class="text-button" @click="issued = []">已备份，清空显示</button>
    </div>
  </section>
  <section class="panel">
    <form
      class="bar"
      @submit.prevent="
        selected = null;
        load()
      "
    >
      <input
        type="search"
        v-model="filters.q"
        :placeholder="section === 'users' ? '用户名、邮箱或 ID' : '批次、渠道、用户或尾号'"
      />
      <template v-if="section === 'users'">
        <select v-model="filters.verified">
          <option :value="undefined">全部邮箱</option>
          <option value="true">已验证</option>
          <option value="false">未验证</option>
        </select>
        <select v-model="filters.member">
          <option :value="undefined">全部用户</option>
          <option value="true">有效会员</option>
          <option value="false">普通用户</option>
        </select>
        <select v-model="filters.sort">
          <option :value="undefined">最新注册</option>
          <option value="old">最早注册</option>
          <option value="login">最近登录</option>
        </select>
      </template>
      <select v-if="section === 'codes'" v-model="filters.state">
        <option :value="undefined">全部状态</option>
        <option v-for="(label, key) in states" :key="key" :value="key">{{ label }}</option>
      </select>
      <button class="primary">查询</button
      ><button class="secondary" type="button" @click="reset">重置</button>
    </form>
    <p v-if="!data.length" class="muted">暂无匹配记录</p>
    <div v-else class="scroll">
      <table v-if="section === 'users'">
        <thead>
          <tr>
            <th>ID</th>
            <th>用户名</th>
            <th>邮箱</th>
            <th>目标</th>
            <th>会员</th>
            <th>注册时间</th>
            <th>最近登录</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in data" :key="u.id">
            <td>{{ u.id }}</td>
            <td>
              <button class="text-button" @click="selected = u">{{ u.login_name }}</button>
            </td>
            <td>
              {{ u.email }}<small>{{ u.email_verified ? '已验证' : '未验证' }}</small>
            </td>
            <td>{{ u.target_level }}</td>
            <td>{{ u.member ? '有效' : '普通' }}</td>
            <td>{{ date(u.created_at) }}</td>
            <td>{{ date(u.last_login_at) }}</td>
          </tr>
        </tbody>
      </table>
      <table v-else>
        <thead>
          <tr>
            <th>编号 / 尾号</th>
            <th>批次 / 渠道</th>
            <th>时长</th>
            <th>状态</th>
            <th>兑换用户</th>
            <th>兑换时间</th>
            <th>{{ section === 'codes' ? '兑换截止' : '原到期时间' }}</th>
            <th>会员到期</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in data" :key="r.id">
            <td>#{{ r.id }} · {{ r.suffix }}</td>
            <td>
              {{ r.name }}<small>{{ r.channel }} {{ r.note }}</small>
            </td>
            <td>{{ r.days }} 天</td>
            <td>{{ states[r.state] }}</td>
            <td>{{ r.login_name || '—' }}</td>
            <td>{{ date(r.redeemed_at) }}</td>
            <td>{{ date(section === 'codes' ? r.deadline : r.previous_end) }}</td>
            <td>{{ date(r.new_end) }}</td>
            <td>
              <button v-if="r.state === 'unused'" class="text-button" @click="revoke(r.id)">作废</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="selected">
      <strong>{{ selected.login_name }} · {{ selected.email }}</strong>
      <p>最近操作（不含心跳）　{{ date(selected.last_active_at) }}</p>
      <p>会员到期　{{ date(selected.membership_expires_at) }}</p>
      <button class="text-button" @click="selected = null">收起</button>
    </div>
  </section>
</template>
