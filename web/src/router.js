import { createRouter, createWebHistory } from 'vue-router'
import { auth } from './stores/auth.js'
import { takeInitialNotice } from './stores/bootstrap.js'
import { refreshAccess } from './stores/access.js'
import { ask, toast } from './stores/feedback.js'
import HomeView from './views/HomeView.vue'
import { prepareCatalog } from './stores/learningCatalog.js'
import { learningLevel, learningSkills } from './utils/learning.js'

const learningPath = '/learning/:skill(' + learningSkills.join('|') + ')'

// 在导入边界标记异常，不依赖浏览器的错误文案，也不缓存失败的 Promise。
class PageLoadError extends Error {}
function lazyPage(load) {
  return () => load().catch(cause => {
    throw new PageLoadError('页面资源加载失败', { cause })
  })
}

const AuthView = lazyPage(() => import('./views/AuthView.vue'))
const LearningView = lazyPage(() => import('./views/LearningView.vue'))
const LearningUnitView = lazyPage(() => import('./views/LearningUnitView.vue'))
const LearningItemView = lazyPage(() => import('./views/LearningItemView.vue'))
const LearningCollectionView = lazyPage(() => import('./views/LearningCollectionView.vue'))

const PapersView = lazyPage(() => import('./views/PapersView.vue'))
const TrainingView = lazyPage(() => import('./views/TrainingView.vue'))
const AttemptView = lazyPage(() => import('./views/AttemptView.vue'))
const ReviewView = lazyPage(() => import('./views/ReviewView.vue'))
const HistoryView = lazyPage(() => import('./views/HistoryView.vue'))
const StatisticsView = lazyPage(() => import('./views/StatisticsView.vue'))

const SettingsView = lazyPage(() => import('./views/SettingsView.vue'))
const AdminConsole = lazyPage(() => import('./views/admin/Console.vue'))

const routes = [
  {path:'/admin/:section?',name:'admin',component:AdminConsole,meta:{admin:true}},
  { path: '/settings', name: 'settings', component: SettingsView, meta: { access:true, notice:true, public:true } },
  { path: '/login', name: 'login', component: AuthView, meta: { authPage: true } },
  { path: '/register', name: 'register', component: AuthView, meta: { authPage: true } },
  { path: '/forgot-password', name: 'reset', component: AuthView, meta: { authPage: true } },
  { path: '/', name: 'home', component: HomeView, meta: { notice:true, public: true } },
  { path: learningPath, name: 'learning', component: LearningView, meta: { notice:true, public: true } },
  { path: '/learning/units/:id(\\d+)', name: 'learning-unit', component: LearningUnitView, meta: { notice:true, public: true } },
  { path: learningPath + '/items/:id(\\d+)', name: 'learning-item', component: LearningItemView, meta: { public: true } },
  { path: learningPath + '/my', name: 'learning-collection', component: LearningCollectionView, meta: { notice:true } },
  { path: '/papers/:kind(mock|past)', name: 'papers', component: PapersView, meta: { access:true, notice:true, public: true } },
  { path: '/training/:mode(specialized)', name: 'training', component: TrainingView, meta: { access:true, public: true } },
  { path: '/training/:mode(mistakes|favorites)', name: 'personal-training', component: TrainingView, meta: { access:true } },
  { path: '/guest/practice', name: 'guest-practice', component: AttemptView, meta: { access:true, public: true, attempt:true } },
  { path: '/attempts/:id(\\d+)', name: 'attempt', component: AttemptView, meta: { access:true, attempt:true } },
  { path: '/attempts/:id(\\d+)/result', name: 'result', component: lazyPage(() => import('./views/AttemptResultView.vue')), meta: { access:true, attempt:true } },
  { path: '/review/:kind(mistakes|favorites)', name: 'review', component: ReviewView, meta: { access:true, notice:true } },
  { path: '/history', name: 'history', component: HistoryView, meta: { access:true, notice:true } },
  { path: '/statistics', name: 'statistics', component: StatisticsView, meta: { access:true, notice:true } },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]
export const router = createRouter({ history: createWebHistory(import.meta.env.BASE_URL), routes, scrollBehavior: to => to.name==='settings' && to.hash==='#membership' ? {el:'#membership',top:80} : {top:0} })

// 导航失败时保留当前页。考试、训练及游客作答可能仍有未保存的进度。
router.onError(async (error, to, from) => {
  console.error(error)
  if (!(error instanceof PageLoadError) || router.currentRoute.value !== from) return

  if (from.meta.attempt || from.name === 'training' || from.name === 'personal-training') {
    toast('页面加载失败，请稍后重试。刷新可能丢失作答进度。')
    return
  }
  const retry = await ask('页面资源加载失败，可能是网络异常或网站已更新。是否重新加载目标页面？')
  if (retry && router.currentRoute.value === from) {
    window.location.assign(router.resolve(to.fullPath).href)
  }
})

// A route that hides notices must not replay a stale bootstrap notice after an exam.
router.afterEach((to, from, failure) => {
  if (!failure && !to.meta.notice) takeInitialNotice()
})

router.beforeEach(async to => {
  // 首页可先展示公共入口。其他页面仍需确认身份，避免按游客身份开始作答。
  if (to.name === 'home' && !auth.state.ready) return
  const initialized = auth.state.ready
  // Public code can load during bootstrap. User-specific reads must wait for identity.
  if (!initialized && to.name === 'learning') void LearningView().catch(() => {})
  await auth.init()
  if (auth.state.error && to.name !== 'home' && !to.meta.authPage) return { name: 'home' }
  if(auth.state.user?.role==='admin')return to.meta.admin?true:'/admin'
  if(to.meta.admin && auth.state.user)return '/'
  if (!to.meta.public && !to.meta.authPage && !auth.state.user) return { name: 'login', query: { next: to.fullPath } }
  if (to.name === 'learning' && learningSkills.includes(to.params.skill)) {
    const level = learningLevel(to.query.level, auth.level)
    void prepareCatalog(level, !!auth.state.user, to.params.skill)
  }
  if (to.meta.access && initialized) void refreshAccess(false)
  if (to.meta.authPage && auth.state.user) return { name: 'home' }
})
auth.onInvalidated(() => { if (!router.currentRoute.value.meta.public && !router.currentRoute.value.meta.authPage) router.replace({ name: 'login', query: { next: router.currentRoute.value.fullPath } }) })
