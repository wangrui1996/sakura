import { isLearningSkill } from '../utils/learning.js'
import { createClaims } from '../utils/examClaims.js'
import { requestPolicy } from './requestPolicy.js'
import { transient } from './retryPolicy.js'
import { transport } from './transport.js'
import { committed,attemptChanged } from './changes.js'
export { ApiError } from './transport.js'
const PREFIX = `${import.meta.env?.BASE_URL || '/'}api/v1`
let sessionVersion = () => 0
export const currentSession = () => sessionVersion()
let unauthorized = () => {}
let scope = () => undefined
let lifetime = () => undefined
let interactionUntil=0, interactionScope
export function markInteraction(event) {
  if (!event.isTrusted) return
  interactionScope=scope()
  interactionUntil=Date.now()+30000
}
let lastActive=Date.now()
export const lastSessionActivity=()=>lastActive
export function configureAuth(getVersion, onUnauthorized, getScope=()=>undefined, getLifetime=()=>undefined) {
  lifetime=getLifetime
  sessionVersion=getVersion
  unauthorized=onUnauthorized
  scope=getScope
}
export function query(params = {}) { const p = new URLSearchParams(); for (const [k, v] of Object.entries(params)) if (v !== '' && v != null) p.set(k, String(v)); return p.size ? '?' + p.toString() : '' }
export async function request(path, { method = 'GET', body, signal, handle401 = true, blob = false, exam, claim, resume, keepalive=false, policy:profile } = {}) {
  const headers = { Accept: blob ? '*/*' : 'application/json' }
  const login=handle401 && scope()
  if (login) headers['X-Session-Scope']=login
  const policy=requestPolicy(profile,method,blob,signal)
  if (login && login===interactionScope && Date.now()<interactionUntil && !policy.passive &&
      resume!=='recover' && resume!=='refresh') headers['X-Sakura-Activity']='1'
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
  const active=lifetime()
  if (active) signal=signal ? AbortSignal.any([active,signal]) : active
  let result
  try {
    result = await transport(PREFIX+path, {
      method, headers, keepalive, credentials:'same-origin', cache:'no-store', signal,
      body:body === undefined ? undefined : JSON.stringify(body)
    },policy,blob,valid)
  } catch (error) {
    if (!valid()) throw new DOMException('登录会话已变更','AbortError')
    if (error.status === 401 && handle401) unauthorized(error)
    throw error
  }
  if (!valid()) throw new DOMException('登录会话已变更','AbortError')
  if (login) lastActive=Date.now()
  return result
}
const claims=createClaims(()=>scope())
function examEntry(target,path,options) {
  return claims.run(target,(claim,resume)=>request(path,{...options,method:'POST',claim,resume,policy:'claim'}),options)
}
export const api = {
  session: () => request('/auth/session',{policy:'probe'}),
  site: signal => request("/site", { signal, handle401: false }),
  siteImage: path => (import.meta.env.BASE_URL || "/") + path.slice(1),
  authConfig: signal => request("/auth/config", { signal, handle401: false }),
  captcha: signal => request("/auth/captcha", { policy:"auth", signal, handle401: false }),
  emailCode: body => request("/auth/email-code", { method: "POST", body, handle401: false }),
  resetPassword: body => request("/auth/reset-password", { method: "POST", body, handle401: false }),
  sendVerification: body => request("/me/email-code", { method: "POST", body }),
  verifyEmail: email_code => request("/me/verify-email", { method: "POST", body: { email_code } }),
  register: body => request('/auth/register', { method: 'POST', body, handle401: false }),
  completeAdmin: (challenge, code) => request('/auth/admin-code', {
    method: 'POST', policy: 'auth', handle401: false, body: { challenge, code },
  }),
  login: body => request('/auth/login', { policy:'auth', method: 'POST', body, handle401: false }),
  logout: () => request('/auth/logout', { policy:'auth', method: 'POST' }),
  bootstrap: () => request('/bootstrap',{policy:'bootstrap'}),
  dashboard: (sections, signal) => request('/me/dashboard' + query({ sections }), { signal }),
  setLevel: level => request('/me/target-level', { method: 'PATCH', body: { target_level: level } }),
  redeem: code=>request('/me/redeem',{method:'POST',body:{code}}).then(data=>committed('membership.changed',data)),
  preferences: signal => request('/me/practice', { signal }),
  batch: (body, level, personal, signal) => request(personal?'/me/practice':'/practice'+query({level}), {method:'POST',body,signal}).then(data=>personal ? committed('practice.started',data) : data),
  retry: (id,item,option_id) => request(`/attempts/${id}/items/${item}/retry`, {method:'POST',body:{option_id}}),
  endPractice: id => request(`/attempts/${id}/end`, { policy:'submit',method:'POST'}).then(attemptChanged),
  types: (level, signal) => request('/question-types' + query({ level }), { signal }),
  questions: filters => request('/questions' + query(filters)),
  question: id => request(`/questions/${id}`),
  questionAnswer: id => request(`/questions/${id}/answer`),
  analysis: (id, signal) => request(`/materials/${id}/analysis`, { signal }),
  material: id => request(`/materials/${id}`),
  paper: (id, page, signal) => request(`/papers/${id}` + query(page), { signal }),
  papers: (filters, signal) => request('/papers' + query(filters), { signal }),
  learningUnits: (filters, signal) => request('/learning/units' + query(filters), { signal }),
  learningUnitPage: (id, signal) => request(`/learning/units/${id}/page`, { signal }),
  learningItems: (id, filters, signal) => request(`/learning/units/${id}/items` + query(filters), { signal }),
  unitDetails: (id, signal) => request(`/learning/units/${id}/item-details`, { signal }),
  itemDetail: (skill, id, signal) => request(`/${skill}/${id}`, { signal }),
  itemQuestions: (skill, id, signal) => request(`/${skill}/${id}/questions`, { signal }),
  myLearningItems: (skill, filters, signal) => request(`/me/${skill}` + query(filters), { signal }),
  unitQuestions: (id,page, signal) => request(`/learning/units/${id}/questions`+query(page), { signal }),
  patchLearning(skill, id, body) {
    if (!isLearningSkill(skill)) throw new Error('无效学习类型')
    return request(`/me/${skill}/${id}`, { policy:'toggle', method: 'PATCH', body })
  },
  learningProgress: (filters, signal) => request('/me/learning/units' + query(filters), { signal }),
  learningStatistics: (filters, signal) => request('/me/learning/statistics' + query(filters), { signal }),
  start: body => (['mock_exam','past_exam'].includes(body.mode) ? examEntry('start.'+body.mode+'.'+body.paper_id,'/attempts',{body}) : request('/attempts', { method: 'POST', body })).then(data=>committed('attempt.started',data,{mode:body.mode})),
  pendingClaim: claims.pending,
  claimExam: (id,signal,exam,resume,fresh) => examEntry(id,`/attempts/${id}/session`,{signal,exam,resume,fresh}),
  examStatus: (id,exam,signal) => request(`/attempts/${id}/session`,{ policy:'probe',exam,signal}),
  attempt: (id, page, signal, exam) => request(`/attempts/${id}` + query(page), { signal,exam,policy:page?.index_only?'probe':'read' }),
  answer: (id, item, option, expected, exam, signal) => request(`/attempts/${id}/items/${item}/answer`, { policy:'answer', method: 'PUT', exam, signal, body: { option_id: option, expected_option_id: expected } }).then(data=>committed('answer.saved',data,{id:Number(id),graded:!!data?.result,delta:data?.answered_delta})),
  examSection: (id, section, action, exam, signal) => request(`/attempts/${id}/sections/${section}/${action}`, { policy:'submit', exam,signal,method: 'POST' }).then(attemptChanged),
  async submit(id, signal) {
    const version = currentSession()
    try { return await request(`/attempts/${id}/submit`, { method:'POST',policy:'submit' }).then(attemptChanged) }
    catch (error) {
      if (!transient(error) || version !== currentSession() || signal?.aborted) throw error
      // The response may have been lost after commit. Never post a second submission.
      const state = await api.attempt(id,{ index_only:1 },signal)
      if (state.status !== 'submitted') throw error
      return attemptChanged(state)
    }
  },
  result: (id, signal) => request(`/attempts/${id}/result`, { signal }),
  favorites: (filters, signal) => request('/me/favorites' + query(filters), { signal }),
  favoriteState: id => request(`/me/favorites/${id}`),
  favorite: (id, value) => request(`/me/favorites/${id}`, { policy:'toggle', method: value ? 'PUT' : 'DELETE' }),
  mistakeExplanation: (id, signal) => request('/me/mistakes/'+id+'/explanation', { signal }),
  mistakes: (filters, signal) => request('/me/mistakes' + query(filters), { signal }),
  resolve: (id, resolved = true) => request(`/me/mistakes/${id}`, { method: 'PATCH', body: { resolved } }).then(data=>committed('mistake.changed',data)),
  daily: (filters, signal) => request('/me/statistics/daily'+query(filters), { signal }),
  remember: items => request('/me/learning/positions',{ policy:'position',method:'PUT',keepalive:true,body:{items}}),
  history: (filters, signal) => request('/me/attempts' + query(filters), { signal }),
  summary: (level, signal) => request('/me/statistics/summary'+query({level}), { signal }),
  statistics: (filters, signal) => request('/me/statistics' + query(filters), { signal }),
  mediaUrl: id => `${PREFIX}/media/${encodeURIComponent(id)}`,
  media: (id, signal) => request(`/media/${id}`, { signal, blob: true }),
}