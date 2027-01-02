<script setup>
import { ref, watch } from 'vue'
import { usePanel } from './shared.js'
const { data, section, write } = usePanel()
const pass = ref(''),
  secret = ref(''),
  recipient = ref(''),
  code = ref(''),
  wasOn = ref(false)
watch(
  data,
  (d) => {
    wasOn.value = d.MFA
    recipient.value = d.Email
    pass.value = secret.value = code.value = ''
    d.Mail.Port ||= '587'
    d.Mail.Name ||= 'Sakura'
  },
  { immediate: true },
)
const fields = {
  Host: 'SMTP 服务器',
  Port: '端口',
  ServerName: 'TLS 证书主机名（可选）',
  Username: 'SMTP 用户名',
  From: '发件邮箱',
  Name: '发件人名称',
}
function submit(action) {
  const d = data.value,
    save = action === section
  write(
    'security/' + action,
    {
      Email: d.Email,
      MFA: d.MFA,
      Revision: d.Revision,
      Mail: d.Mail,
      Password: pass.value,
      SMTPPassword: secret.value,
      Recipient: recipient.value,
      Code: code.value,
    },
    'POST',
    save ? '配置已保存' : '验证码已发送，5 分钟内有效',
    save,
  )
}
</script>
<template>
  <form class="panel" @submit.prevent="submit(section)">
    <template v-if="section === 'account'">
      <h2>admin</h2>
      <p>密码由部署环境的 ADMIN_TOKEN 设置。邮件服务{{ data.Mail.Enabled ? '已启用' : '未启用' }}。</p>
      <label>管理员邮箱<input :required="data.Mail.Verify || data.MFA" type="email" v-model.trim="data.Email" :disabled="wasOn" /></label>
      <label
        ><input
          type="checkbox"
          v-model="data.MFA"
          :disabled="!data.Mail.Enabled || !data.Email"
        />登录时验证邮箱</label
      >
      <small v-if="data.Mail.Verify">注册验证已开启，清空管理员邮箱前请先关闭注册验证。</small>
      <small>默认关闭。开启前请先配置邮件服务并验证收件地址。更换邮箱前请关闭验证并保存。</small>
    </template>
    <template v-else>
      <label
        ><input type="checkbox" v-model="data.Mail.Enabled" :disabled="wasOn" />启用 SMTP
        邮件服务（STARTTLS）</label
      >
      <div class="grid">
        <label v-for="(name, key) in fields" :key="key"
          >{{ name }}<input v-model.trim="data.Mail[key]" :type="key === 'From' ? 'email' : 'text'"
        /></label>
      </div>
      <label
        >SMTP 密码<input
          type="password"
          autocomplete="new-password"
          v-model="secret"
          :placeholder="data.HasPassword ? '留空保留已保存密码' : '首次配置请填写'"
      /></label>
      <label
        ><input
          type="checkbox"
          v-model="data.Mail.Verify"
          :disabled="!data.Mail.Enabled || (!data.Email && !data.Mail.Verify)"
        />注册时验证邮箱并开启密码找回</label
      >
      <small v-if="!data.Email">请先在管理员账号中保存邮箱，再启用注册验证和密码找回。</small>
      <label>测试收件邮箱<input type="email" :disabled="wasOn" v-model.trim="recipient" /></label>
      <small v-if="wasOn">登录验证已开启。先用本次配置发送测试邮件，输入管理员邮箱收到的验证码后保存。</small>
    </template>
    <label
      >当前管理员密码<input type="password" autocomplete="current-password" required v-model="pass"
    /></label>
    <div class="bar" v-if="section === 'mail' || (data.MFA && !wasOn)">
      <button type="button" class="secondary" @click="submit(section === 'mail' ? 'test' : 'verify')">
        {{ section === 'mail' ? '发送测试邮件' : '发送验证码' }}
      </button>
      <input
        v-if="section === 'account' || wasOn"
        v-model.trim="code"
        maxlength="6"
        inputmode="numeric"
        placeholder="邮箱验证码"
        required
      />
    </div>
    <div><button class="primary">保存配置</button></div>
  </form>
</template>
