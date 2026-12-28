<script setup>
import { ref, watch } from 'vue'
import { request } from '../../api/client.js'
import { usePanel, copy, date } from './shared.js'
const { data, section, write, run, error } = usePanel()
import BenefitSettings from './BenefitSettings.vue'
const token = ref(''),
  images = ref({}),
  revision = ref(0)
watch(
  data,
  (d) => {
    token.value = ''
    revision.value++
    if(section==='support'){
      for(const k of d.Images||[]){
        if(k!=='wechat'&&k!=='alipay')continue
        request('/admin/site/'+k).then(r=>{if(images.value[k]==null)images.value[k]='data:'+r.mime+';base64,'+r.data}).catch(e=>error.value=e.message)
      }
    }
  },
  { immediate: true },
)
function save() {
  let body = data.value
  if (section === 'import') body = { enabled: data.value.enabled, token: token.value }
  write(section, body, 'PUT')
}
function upload(provider, event) {
  const file = event.target.files[0]
  if (!file) return
  event.target.value = ''
  run(async () => {
    if (file.size > 4194304) throw Error('图片不能超过 4 MB')
    const url = await new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(reader.result)
      reader.onerror = () => reject(Error('图片读取失败'))
      reader.readAsDataURL(file)
    })
    await request('/admin/site/' + provider, { method: 'PUT', body: { data: url.split(',')[1] } })
    images.value[provider] = url
  }, '收款码已更新')
}
async function remove(k) {
  if (!confirm('确定删除此收款码？')) return
  await write('site/' + k, { delete: true }, 'PUT', '已删除', false)
  if(!error.value)images.value[k] = ''
}
const source = (k) =>
  images.value[k] ??
  (data.value.Images?.includes(k)
    ? import.meta.env.BASE_URL + 'api/v1/site/support/' + k + '?v=' + revision.value
    : '')
</script>
<template>
  <form class="panel" @submit.prevent="save">
    <template v-if="section === 'import'">
      <label><input type="checkbox" v-model="data.enabled" />启用导入</label>
      <p>当前令牌　{{ data.suffix ? '•••• ' + data.suffix : '未设置' }}</p>
      <small>修改于 {{ date(data.modified) }}　最近使用 {{ date(data.used) }}</small>
      <label
        >新令牌<input autocomplete="off" v-model.trim="token" placeholder="至少 32 位，留空保持原令牌"
      /></label>
      <div class="bar">
        <button
          type="button"
          class="secondary"
          @click="
            run(async () => {
              token = await request('/admin/generate', { method: 'POST' })
            })
          "
        >
          随机生成
        </button>
        <button type="button" class="secondary" :disabled="!token" @click="run(() => copy(token), '已复制')">
          复制新令牌
        </button>
      </div>
      <small>保存前请复制完整令牌。更换后旧令牌立即失效。</small>
    </template>
    <template v-if="section === 'contact'">
      <label><input type="checkbox" v-model="data.Contact" />显示联系我们</label>
      <label>联系邮箱<input v-model.trim="data.Email" type="email" :required="data.Contact" /></label>
      <label>联系说明<textarea v-model="data.ContactText" /></label>
    </template>
    <template v-if="section === 'support'">
      <label><input type="checkbox" v-model="data.Support" />显示支持本站</label>
      <label>支持说明<textarea v-model="data.SupportText" /></label>
      <small>收款码上传、替换与删除立即生效，支持 PNG、JPEG、WebP，最大 4 MB。</small>
      <div class="grid">
        <section v-for="(name, k) in { wechat: '微信支付', alipay: '支付宝' }" :key="k">
          <label
            >{{ name
            }}<input type="file" accept="image/png,image/webp,image/jpeg" @change="upload(k, $event)"
          /></label>
          <template v-if="source(k)"
            ><img v-if="images[k]" :src="source(k)" :alt="name" width="148" /><small v-else
              >已上传</small
            ><button type="button" class="text-button" @click="remove(k)">删除</button></template
          >
        </section>
      </div>
    </template>
    <template v-if="section === 'membership'">
      <h2>基础设置</h2>
      <label
        v-for="(name, key) in {
          Enabled: '启用会员功能',
          Redeem: '允许激活码兑换',
          Stack: '允许会员时长累加',
          Show: '显示个人中心会员入口',
        }"
        :key="key"
        ><input type="checkbox" v-model="data[key]" />{{ name }}</label
      >
      <small>关闭会员功能后，音频公开、登录用户可查看详细统计和全部历史，兑换暂停，会员时长继续计算。</small>
      <BenefitSettings v-model="data.benefits"/>
      <h2>会员展示</h2>
      <label>会员名称<input v-model.trim="data.Name" maxlength="20" required /></label>
      <label
        v-for="(name, key) in {
          Description: '会员权益说明',
          How: '获取方式',
          Success: '激活成功提示',
        }"
        :key="key"
        >{{ name }}<textarea v-model="data[key]" />
      </label>
    </template>
    <div><button class="primary">保存配置</button></div>
  </form>
</template>
