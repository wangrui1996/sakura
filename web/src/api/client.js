const PREFIX = `${import.meta.env?.BASE_URL || '/'}api/v1`
let sessionVersion = () => 0
let notifyWrite = () => {}
export function onWrite(fn) { notifyWrite = fn }
let unauthorized = () => {}
export function configureAuth(getVersion, onUnauthorized) { sessionVersion = getVersion; unauthorized = onUnauthorized }
export class ApiError extends Error { constructor(message, status = 0) { super(message); this.name = 'ApiError'; this.status = status } }
export function query(params = {}) { const p = new URLSearchParams(); for (const [k, v] of Object.entries(params)) if (v !== '' && v != null) p.set(k, String(v)); return p.size ? '?' + p.toString() : '' }
export async function request(path, { method = 'GET', body, signal, handle401 = true, blob = false } = {}) {
  const headers = { Accept: blob ? '*/*' : 'application/json' }
  const version = sessionVersion()
  if (method !== 'GET' && method !== 'HEAD') headers['X-Sakura-Request'] = '1'
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  let response
  try { response = await fetch(PREFIX + path, { method, headers, credentials: 'same-origin', body: body === undefined ? undefined : JSON.stringify(body), signal, cache: 'no-store' }) }
  catch (e) { if (e.name === 'AbortError') throw e; throw new ApiError('无法连接服务器，请检查网络或后端服务') }
  if (!response.ok) {
    let message = `请求失败（HTTP ${response.status}）`
    try { const data = await response.json(); if (data.error) message = data.error } catch { /* 媒体接口返回纯文本 */ }
    if (response.status === 401 && handle401 && version === sessionVersion()) unauthorized()
    throw new ApiError(message, response.status)
  }
  if (method !== 'GET' && method !== 'HEAD' && version === sessionVersion()) notifyWrite(path)
  if (blob) return response.blob()
  try { return await response.json() } catch { throw new ApiError('服务器返回的不是有效 JSON，请检查代理配置', response.status) }
}
export const api = {
  site: () => request("/site", { handle401: false }),
  siteImage: path => (import.meta.env.BASE_URL || "/") + path.slice(1),
  authConfig: () => request("/auth/config", { handle401: false }),
  captcha: () => request("/auth/captcha", { handle401: false }),
  emailCode: body => request("/auth/email-code", { method: "POST", body, handle401: false }),
  resetPassword: body => request("/auth/reset-password", { method: "POST", body, handle401: false }),
  sendVerification: body => request("/me/email-code", { method: "POST", body }),
  verifyEmail: email_code => request("/me/verify-email", { method: "POST", body: { email_code } }),
  register: body => request('/auth/register', { method: 'POST', body, handle401: false }),
  login: body => request('/auth/login', { method: 'POST', body, handle401: false }),
  logout: () => request('/auth/logout', { method: 'POST' }),
  bootstrap: () => request('/bootstrap', { signal: AbortSignal.timeout(10000) }),
  dashboard: (sections, signal) => request('/me/dashboard' + query({ sections }), { signal }),
  setLevel: level => request('/me/target-level', { method: 'PATCH', body: { target_level: level } }),
  preferences: signal => request('/me/practice', { signal }),
  batch: (body, level, personal, signal) => request(personal?'/me/practice':'/practice'+query({level}), {method:'POST',body,signal}),
  retry: (id,item,option_id) => request(`/attempts/${id}/items/${item}/retry`, {method:'POST',body:{option_id}}),
  endPractice: id => request(`/attempts/${id}/end`, {method:'POST'}),
  types: (level, signal) => request('/question-types' + query({ level }), { signal }),
  questions: filters => request('/questions' + query(filters)),
  question: id => request(`/questions/${id}`),
  questionAnswer: id => request(`/questions/${id}/answer`),
  analysis: (id, signal) => request(`/materials/${id}/analysis`, { signal }),
  material: id => request(`/materials/${id}`),
  paper: (id, page) => request(`/papers/${id}` + query(page)),
  papers: (filters, signal) => request('/papers' + query(filters), { signal }),
  learningUnits: (filters, signal) => request('/learning/units' + query(filters), { signal }),
  learningUnit: (id, signal) => request(`/learning/units/${id}`, { signal }),
  learningItems: (id, filters, signal) => request(`/learning/units/${id}/items` + query(filters), { signal }),
  unitDetails: (id, signal) => request(`/learning/units/${id}/item-details`, { signal }),
  itemDetail: (skill, id, signal) => request(`/${skill}/${id}`, { signal }),
  itemQuestions: (skill, id) => request(`/${skill}/${id}/questions`),
  myLearningItems: (skill, filters) => request(`/me/${skill}` + query(filters)),
  unitQuestions: (id,page) => request(`/learning/units/${id}/questions`+query(page)),
  patchVocabulary: (id, body) => request(`/me/vocabulary/${id}`, { method: 'PATCH', body }),
  patchGrammar: (id, body) => request(`/me/grammar/${id}`, { method: 'PATCH', body }),
  learningProgress: (filters, signal) => request('/me/learning/units' + query(filters), { signal }),
  learningStatistics: (filters, signal) => request('/me/learning/statistics' + query(filters), { signal }),
  start: body => request('/attempts', { method: 'POST', body }),
  attempt: (id, page) => request(`/attempts/${id}` + query(page)),
  answer: (id, item, option) => request(`/attempts/${id}/items/${item}/answer`, { method: 'PUT', body: { option_id: option } }),
  examSection: (id, section, action) => request(`/attempts/${id}/sections/${section}/${action}`, { method: 'POST' }),
  submit: id => request(`/attempts/${id}/submit`, { method: 'POST' }),
  result: id => request(`/attempts/${id}/result`),
  favorites: (filters, signal) => request('/me/favorites' + query(filters), { signal }),
  favorite: (id, value) => request(`/me/favorites/${id}`, { method: value ? 'PUT' : 'DELETE' }),
  mistakeExplanation: id => request('/me/mistakes/'+id+'/explanation'),
  mistakes: (filters, signal) => request('/me/mistakes' + query(filters), { signal }),
  resolve: (id, resolved = true) => request(`/me/mistakes/${id}`, { method: 'PATCH', body: { resolved } }),
  daily: filters => request('/me/statistics/daily'+query(filters)),
  remember: (skill,id) => request('/me/learning/positions',{method:'PUT',body:{skill,id}}),
  history: (filters, signal) => request('/me/attempts' + query(filters), { signal }),
  summary: (level, signal) => request('/me/statistics/summary'+query({level}), { signal }),
  statistics: (filters, signal) => request('/me/statistics' + query(filters), { signal }),
  mediaUrl: id => `${PREFIX}/media/${encodeURIComponent(id)}`,
  media: (id, signal) => request(`/media/${id}`, { signal, blob: true }),
}
