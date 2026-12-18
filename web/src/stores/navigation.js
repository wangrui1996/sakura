import { reactive } from 'vue'

// 普通浏览与答题分别记忆，手机抽屉和考试浮层不写入桌面偏好。
export const defaults = { browsing:false, practice:true }
function read() {
  try { return JSON.parse(localStorage.getItem('sakura.navigation')) || {} }
  catch { return {} }
}
const saved = read()
export const compact = reactive({...defaults})
for (const key of Object.keys(defaults)) {
  if (typeof saved[key] === 'boolean') compact[key] = saved[key]
}
export function setCompact(key, value) {
  compact[key] = value
  try { localStorage.setItem('sakura.navigation',JSON.stringify(compact)) }
  catch { /* 禁用本地存储时仅在当前页面生效。 */ }
}
