const PREFIX = `${import.meta.env?.BASE_URL || '/'}api/v1`
let tokenProvider = () => ''
let unauthorized = () => {}
export function configureAuth(getToken, onUnauthorized) { tokenProvider = getToken; unauthorized = onUnauthorized }
export class ApiError extends Error { constructor(message, status = 0) { super(message); this.name = 'ApiError'; this.status = status } }
export function query(params = {}) { const p = new URLSearchParams(); for (const [k, v] of Object.entries(params)) if (v !== '' && v != null) p.set(k, String(v)); return p.size ? '?' + p.toString() : '' }
async function request(path, { method = 'GET', body, signal, auth = true, blob = false } = {}) {
  const headers = { Accept: blob ? '*/*' : 'application/json' }
  const token = auth ? tokenProvider() : ''
  if (token) headers.Authorization = `Bearer ${token}`
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  let response
  try { response = await fetch(PREFIX + path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body), signal, cache: 'no-store' }) }
  catch (e) { if (e.name === 'AbortError') throw e; throw new ApiError('无法连接服务器，请检查网络或后端服务') }
  if (!response.ok) {
    let message = `请求失败（HTTP ${response.status}）`
    try { const data = await response.json(); if (data.error) message = data.error } catch { /* 媒体接口返回纯文本 */ }
    if (response.status === 401 && auth && token && token === tokenProvider()) unauthorized()
    throw new ApiError(message, response.status)
  }
  if (blob) return response.blob()
  try { return await response.json() } catch { throw new ApiError('服务器返回的不是有效 JSON，请检查代理配置', response.status) }
}
export const api = {
  site: () => request("/site", { auth: false }),
  siteImage: path => (import.meta.env.BASE_URL || "/") + path.slice(1),
  authConfig: () => request("/auth/config", { auth: false }),
  captcha: () => request("/auth/captcha", { auth: false }),
  emailCode: body => request("/auth/email-code", { method: "POST", body, auth: false }),
  resetPassword: body => request("/auth/reset-password", { method: "POST", body, auth: false }),
  sendVerification: body => request("/me/email-code", { method: "POST", body }),
  verifyEmail: email_code => request("/me/verify-email", { method: "POST", body: { email_code } }),
  register: body => request('/auth/register', { method: 'POST', body, auth: false }),
  login: body => request('/auth/login', { method: 'POST', body, auth: false }),
  logout: () => request('/auth/logout', { method: 'POST' }),
  me: () => request('/me'),
  setLevel: level => request('/me/target-level', { method: 'PATCH', body: { target_level: level } }),
  preferences: () => request('/me/practice'),
  batch: (body, level, personal, signal) => request(personal?'/me/practice':'/practice'+query({level}), {method:'POST',body,auth:personal,signal}),
  retry: (id,item,option_id) => request(`/attempts/${id}/items/${item}/retry`, {method:'POST',body:{option_id}}),
  endPractice: id => request(`/attempts/${id}/end`, {method:'POST'}),
  types: level => request('/question-types' + query({ level })),
  questions: filters => request('/questions' + query(filters), { auth: false }),
  question: id => request(`/questions/${id}`, { auth: false }),
  questionAnswer: id => request(`/questions/${id}/answer`, { auth: false }),
  material: id => request(`/materials/${id}`, { auth: false }),
  paper: (id, page) => request(`/papers/${id}` + query(page), { auth: false }),
  papers: filters => request('/papers' + query(filters)),
  learningUnits: filters => request('/learning/units' + query(filters), { auth: false }),
  learningUnit: id => request(`/learning/units/${id}`, { auth: false }),
  learningItems: (id, filters) => request(`/learning/units/${id}/items` + query(filters), { auth: false }),
  unitQuestions: (id,page) => request(`/learning/units/${id}/questions`+query(page), { auth: false }),
  vocabulary: id => request(`/vocabulary/${id}`, { auth: false }),
  grammar: id => request(`/grammar/${id}`, { auth: false }),
  myVocabulary: filters => request('/me/vocabulary' + query(filters)),
  myGrammar: filters => request('/me/grammar' + query(filters)),
  patchVocabulary: (id, body) => request(`/me/vocabulary/${id}`, { method: 'PATCH', body }),
  patchGrammar: (id, body) => request(`/me/grammar/${id}`, { method: 'PATCH', body }),
  learningProgress: filters => request('/me/learning/units' + query(filters)),
  learningStatistics: filters => request('/me/learning/statistics' + query(filters)),
  start: body => request('/attempts', { method: 'POST', body }),
  attempt: (id, page) => request(`/attempts/${id}` + query(page)),
  answer: (id, item, option) => request(`/attempts/${id}/items/${item}/answer`, { method: 'PUT', body: { option_id: option } }),
  examSection: (id, section, action) => request(`/attempts/${id}/sections/${section}/${action}`, { method: 'POST' }),
  submit: id => request(`/attempts/${id}/submit`, { method: 'POST' }),
  result: id => request(`/attempts/${id}/result`),
  favorites: () => request('/me/favorites'),
  favorite: (id, value) => request(`/me/favorites/${id}`, { method: value ? 'PUT' : 'DELETE' }),
  mistakeExplanation: id => request('/me/mistakes/'+id+'/explanation'),
  mistakes: () => request('/me/mistakes'),
  resolve: (id, resolved = true) => request(`/me/mistakes/${id}`, { method: 'PATCH', body: { resolved } }),
  daily: filters => request('/me/statistics/daily'+query(filters)),
  positions: level => request('/me/learning/positions'+query({level})),
  remember: (skill,id) => request('/me/learning/positions',{method:'PUT',body:{skill,id}}),
  history: () => request('/me/attempts'),
  statistics: filters => request('/me/statistics' + query(filters)),
  mediaUrl: id => `${PREFIX}/media/${encodeURIComponent(id)}`,
  hasToken: () => Boolean(tokenProvider()),
  media: (id, signal) => request(`/media/${id}`, { signal, blob: true }),
}
