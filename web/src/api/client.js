import { requestPolicy, transport, transient } from './transport.js'
export { ApiError } from './transport.js'
const PREFIX = `${import.meta.env?.BASE_URL || '/'}api/v1`
let sessionVersion = () => 0
export const currentSession = () => sessionVersion()
let notifyWrite = () => {}
export function onWrite(fn) { notifyWrite = fn }
let unauthorized = () => {}
let scope = () => undefined
let lifetime = () => undefined
let lastActive=Date.now()
export const lastSessionActivity=()=>lastActive
export function configureAuth(getVersion, onUnauthorized, getScope=()=>undefined, getLifetime=()=>undefined) {
  lifetime=getLifetime
  sessionVersion=getVersion
  unauthorized=onUnauthorized
  scope=getScope
}
export function query(params = {}) { const p = new URLSearchParams(); for (const [k, v] of Object.entries(params)) if (v !== '' && v != null) p.set(k, String(v)); return p.size ? '?' + p.toString() : '' }
export async function request(path, { method = 'GET', body, signal, handle401 = true, blob = false, exam, claim, resume, keepalive=false } = {}) {
  const headers = { Accept: blob ? '*/*' : 'application/json' }
  const login=handle401 && scope()
  if (login) headers['X-Session-Scope']=login
  if (claim) headers['X-Claim-Key']=claim
  if (resume) headers['X-Exam-Resume']=resume
  if (exam) {
    headers['X-Exam-Version']=String(exam.session_version)
    headers['X-Exam-Key']=exam.session_key
  }
  const version = sessionVersion()
  if (method !== 'GET' && method !== 'HEAD') headers['X-Sakura-Request'] = '1'
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  const valid = () => version === sessionVersion()
  const policy = requestPolicy(path,method,blob,signal)
  const active=lifetime()
  if (active) signal=signal ? AbortSignal.any([active,signal]) : active
  if (claim) policy.retries=1
  let result
  try {
    result = await transport(PREFIX+path, {
      method, headers, keepalive, credentials:'same-origin', cache:'no-store', signal,
      body:body === undefined ? undefined : JSON.stringify(body)
    },policy,blob,valid)
  } catch (error) {
    if (error.status === 401 && handle401 && valid()) unauthorized(error)
    throw error
  }
  if (!valid()) throw new DOMException('登录会话已变更','AbortError')
  if (login) lastActive=Date.now()
  if (method !== 'GET' && method !== 'HEAD') notifyWrite(path,result,body)
  return result
}
// A retry of the same entry operation must carry the original key.
function examEntry(path,options) {
  const bytes=crypto.getRandomValues(new Uint8Array(32))
  const claim=Array.from(bytes,b=>b.toString(16).padStart(2,'0')).join('')
  return request(path,{...options,method:'POST',claim})
}
export const api = {
  session: () => request('/auth/session'),
  site: () => request("/site", { handle401: false }),
  siteImage: path => (import.meta.env.BASE_URL || "/") + path.slice(1),
  authConfig: signal => request("/auth/config", { signal, handle401: false }),
  captcha: signal => request("/auth/captcha", { signal, handle401: false }),
  emailCode: body => request("/auth/email-code", { method: "POST", body, handle401: false }),
  resetPassword: body => request("/auth/reset-password", { method: "POST", body, handle401: false }),
  sendVerification: body => request("/me/email-code", { method: "POST", body }),
  verifyEmail: email_code => request("/me/verify-email", { method: "POST", body: { email_code } }),
  register: body => request('/auth/register', { method: 'POST', body, handle401: false }),
  login: body => request('/auth/login', { method: 'POST', body, handle401: false }),
  logout: () => request('/auth/logout', { method: 'POST' }),
  bootstrap: () => request('/bootstrap'),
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
  paper: (id, page, signal) => request(`/papers/${id}` + query(page), { signal }),
  papers: (filters, signal) => request('/papers' + query(filters), { signal }),
  learningUnits: (filters, signal) => request('/learning/units' + query(filters), { signal }),
  learningUnit: (id, signal) => request(`/learning/units/${id}`, { signal }),
  learningItems: (id, filters, signal) => request(`/learning/units/${id}/items` + query(filters), { signal }),
  unitDetails: (id, signal) => request(`/learning/units/${id}/item-details`, { signal }),
  itemDetail: (skill, id, signal) => request(`/${skill}/${id}`, { signal }),
  itemQuestions: (skill, id, signal) => request(`/${skill}/${id}/questions`, { signal }),
  myLearningItems: (skill, filters, signal) => request(`/me/${skill}` + query(filters), { signal }),
  unitQuestions: (id,page, signal) => request(`/learning/units/${id}/questions`+query(page), { signal }),
  patchVocabulary: (id, body) => request(`/me/vocabulary/${id}`, { method: 'PATCH', body }),
  patchGrammar: (id, body) => request(`/me/grammar/${id}`, { method: 'PATCH', body }),
  learningProgress: (filters, signal) => request('/me/learning/units' + query(filters), { signal }),
  learningStatistics: (filters, signal) => request('/me/learning/statistics' + query(filters), { signal }),
  start: body => ['mock_exam','past_exam'].includes(body.mode) ? examEntry('/attempts',{body}) : request('/attempts', { method: 'POST', body }),
  claimExam: (id,signal,exam,resume) => examEntry(`/attempts/${id}/session`,{signal,exam,resume}),
  examStatus: (id,exam,signal) => request(`/attempts/${id}/session`,{exam,signal}),
  attempt: (id, page, signal, exam) => request(`/attempts/${id}` + query(page), { signal,exam }),
  answer: (id, item, option, expected, exam, signal) => request(`/attempts/${id}/items/${item}/answer`, { method: 'PUT', exam, signal, body: { option_id: option, expected_option_id: expected } }),
  examSection: (id, section, action, exam, signal) => request(`/attempts/${id}/sections/${section}/${action}`, { exam,signal,method: 'POST' }),
  async submit(id, signal) {
    const version = currentSession()
    try { return await request(`/attempts/${id}/submit`, { method:'POST' }) }
    catch (error) {
      if (!transient(error) || version !== currentSession() || signal?.aborted) throw error
      // The response may have been lost after commit. Never post a second submission.
      const state = await api.attempt(id,{ index_only:1 },signal)
      if (state.status !== 'submitted') throw error
      return state
    }
  },
  result: (id, signal) => request(`/attempts/${id}/result`, { signal }),
  favorites: (filters, signal) => request('/me/favorites' + query(filters), { signal }),
  favoriteState: id => request(`/me/favorites/${id}`),
  favorite: (id, value) => request(`/me/favorites/${id}`, { method: value ? 'PUT' : 'DELETE' }),
  mistakeExplanation: (id, signal) => request('/me/mistakes/'+id+'/explanation', { signal }),
  mistakes: (filters, signal) => request('/me/mistakes' + query(filters), { signal }),
  resolve: (id, resolved = true) => request(`/me/mistakes/${id}`, { method: 'PATCH', body: { resolved } }),
  daily: (filters, signal) => request('/me/statistics/daily'+query(filters), { signal }),
  remember: (skill,id,viewed_seq) => request('/me/learning/positions',{method:'PUT',keepalive:true,body:{skill,id,viewed_seq}}),
  history: (filters, signal) => request('/me/attempts' + query(filters), { signal }),
  summary: (level, signal) => request('/me/statistics/summary'+query({level}), { signal }),
  statistics: (filters, signal) => request('/me/statistics' + query(filters), { signal }),
  mediaUrl: id => `${PREFIX}/media/${encodeURIComponent(id)}`,
  media: (id, signal) => request(`/media/${id}`, { signal, blob: true }),
}
