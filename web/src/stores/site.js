import { computed, onMounted, onUnmounted, shallowRef } from 'vue'
import { api } from '../api/client.js'

const providers = { wechat: '微信支付', alipay: '支付宝' }
const config = shallowRef(null)
let pending

function refresh() {
  if (!pending) pending = api.site()
    .then(data => { config.value = data })
    .catch(() => { config.value = null })
    .finally(() => { pending = null })
  return pending
}

const entries = computed(() => {
  const data = config.value
  const result = []
  if (data?.contact_email) result.push({ key: 'contact', title: '联系我们', email: data.contact_email })
  const codes = Object.entries(providers).flatMap(([key, name]) => {
    const path = data?.support?.[key]
    return path === '/api/v1/site/support/' + key ? [{ key, name, url: api.siteImage(path) }] : []
  })
  if (codes.length) result.push({ key: 'support', title: '支持本站', codes })
  return result
})

export function useSite() {
  onMounted(() => {
    refresh()
    window.addEventListener('focus', refresh)
  })
  onUnmounted(() => window.removeEventListener('focus', refresh))
  return { entries, refresh }
}
