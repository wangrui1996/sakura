import { ref, onMounted, provide, inject } from 'vue'
import { request, query } from '../../api/client.js'
const context = Symbol()
export function setup(section) {
  const data = ref(null),
    busy = ref(false),
    error = ref(''),
    msg = ref(''),
    page = ref(1),
    filters = ref({})
  const base = '/admin/'
  const endpoint =
    { account: 'security', mail: 'security', contact: 'site', support: 'site' }[section] || section
  async function run(fn, success = '') {
    if (busy.value) return
    busy.value = true
    error.value = msg.value = ''
    try {
      await fn()
      msg.value = success
    } catch (e) {
      error.value = e.message
    } finally {
      busy.value = false
    }
  }
  async function fetchPage(n) {
    data.value = await request(base + endpoint + query({ ...filters.value, page: n }))
    page.value = n
  }
  function load(n = 1) {
    return run(() => fetchPage(n))
  }
  async function write(path, body, method = 'POST', message = '已保存', reload = true) {
    return run(async () => {
      await request(base + path, { method, body })
      if (reload) await fetchPage(1)
    }, message)
  }
  const state = { section, data, busy, error, msg, page, filters, load, write, run, fetchPage, endpoint }
  provide(context, state)
  onMounted(() => load())
  return state
}
export const usePanel = () => inject(context)
export const date = (value) => (value ? new Date(value).toLocaleString('zh-CN', { hour12: false }) : '—')
export async function copy(text) {
  if (navigator.clipboard?.writeText) return navigator.clipboard.writeText(text)
  const temp = document.createElement('textarea')
  document.body.append(temp)
  temp.value = text
  temp.select()
  try {
    if (!document.execCommand('copy')) throw Error('请手动复制')
  } finally {
    temp.remove()
  }
}
