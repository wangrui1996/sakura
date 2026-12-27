import { createRouter, createWebHistory } from 'vue-router'
import { auth } from './stores/auth.js'
import AuthView from './views/AuthView.vue'
import HomeView from './views/HomeView.vue'
import PapersView from './views/PapersView.vue'
import TrainingView from './views/TrainingView.vue'
import AttemptView from './views/AttemptView.vue'
import ReviewView from './views/ReviewView.vue'
import HistoryView from './views/HistoryView.vue'
import StatisticsView from './views/StatisticsView.vue'
import LearningView from './views/LearningView.vue'
import LearningUnitView from './views/LearningUnitView.vue'
import LearningItemView from './views/LearningItemView.vue'
import LearningCollectionView from './views/LearningCollectionView.vue'
const routes = [
  { path: '/settings', name: 'settings', component: () => import('./views/SettingsView.vue'), meta: { public:true } },
  { path: '/login', name: 'login', component: AuthView, meta: { authPage: true } },
  { path: '/register', name: 'register', component: AuthView, meta: { authPage: true } },
  { path: '/forgot-password', name: 'reset', component: AuthView, meta: { authPage: true } },
  { path: '/', name: 'home', component: HomeView, meta: { public: true } },
  { path: '/learning/:skill(vocabulary|grammar)', name: 'learning', component: LearningView, meta: { public: true } },
  { path: '/learning/units/:id(\\d+)', name: 'learning-unit', component: LearningUnitView, meta: { public: true } },
  { path: '/learning/:skill(vocabulary|grammar)/items/:id(\\d+)', name: 'learning-item', component: LearningItemView, meta: { public: true } },
  { path: '/learning/:skill(vocabulary|grammar)/my', name: 'learning-collection', component: LearningCollectionView },
  { path: '/papers/:kind(mock|past)', name: 'papers', component: PapersView, meta: { public: true } },
  { path: '/training/:mode(specialized)', name: 'training', component: TrainingView, meta: { public: true } },
  { path: '/training/:mode(mistakes|favorites)', name: 'personal-training', component: TrainingView },
  { path: '/guest/practice', name: 'guest-practice', component: AttemptView, meta: { public: true, attempt:true } },
  { path: '/attempts/:id(\\d+)', name: 'attempt', component: AttemptView, meta: { attempt:true } },
  { path: '/attempts/:id(\\d+)/result', name: 'result', component: AttemptView, meta: { attempt:true } },
  { path: '/review/:kind(mistakes|favorites)', name: 'review', component: ReviewView },
  { path: '/history', name: 'history', component: HistoryView },
  { path: '/statistics', name: 'statistics', component: StatisticsView },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]
export const router = createRouter({ history: createWebHistory(import.meta.env.BASE_URL), routes, scrollBehavior: () => ({ top: 0 }) })
router.beforeEach(async to => {
  await auth.init()
  if (!to.meta.public && !to.meta.authPage && !auth.state.user) return { name: 'login', query: { next: to.fullPath } }
  if (to.meta.authPage && auth.state.user) return { name: 'home' }
})
auth.onInvalidated(() => { if (!router.currentRoute.value.meta.public && !router.currentRoute.value.meta.authPage) router.replace({ name: 'login', query: { next: router.currentRoute.value.fullPath } }) })
