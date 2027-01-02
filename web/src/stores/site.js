import { createResource,ttl } from '../core/resource/resource.js'
import { lifecycle } from '../stores/pageLifecycle.js'
import { computed, onMounted, onUnmounted, shallowRef } from 'vue'
import { api } from '../api/client.js'

const providers = { wechat: '微信支付', alipay: '支付宝' }
const config = shallowRef(null)
const site=createResource(signal=>api.site(signal),{lifetime:ttl.site})
export function setSite(data) {
  if(data) site.set(data)
  else site.clear()
  config.value=data || null
}
async function refresh(force=true) {
  try {
    const data=await (force ? site.refresh() : site.load())
    if(site.data===data) config.value=data
  } catch { /* Keep the last published configuration on a transient failure. */ }
}

const entries = computed(() => {
  const data = config.value
  const result = []
  if (data?.contact_email) result.push({ key: 'contact', title: '联系我们', text:data.contact_text,email: data.contact_email })
  const codes = Object.entries(providers).flatMap(([key, name]) => {
    const path = data?.support?.[key]
    return path === '/api/v1/site/support/' + key ? [{ key, name, url: api.siteImage(path) }] : []
  })
  if (codes.length) result.push({ key: 'support', title: '支持本站', text:data.support_text,codes })
  return result
})

export function useSite() {
  let unsubscribe
  onMounted(() => {
    unsubscribe=lifecycle().subscribe({priority:3,resume:()=>refresh(false)})
  })
  onUnmounted(() => unsubscribe?.())
  return { entries, refresh }
}
