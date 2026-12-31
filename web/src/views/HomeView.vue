<script setup>
import { computed, onMounted, ref } from 'vue'
import { useNextLayer } from '../prefetch/index.js'
import { homeLayer } from '../utils/idlePages.js'
import { useRouter } from 'vue-router'
import { auth } from '../stores/auth.js'
import { homeCards } from '../utils/navigation.js'
import NavIcon from '../components/NavIcon.vue'
import HomeProgress from '../components/HomeProgress.vue'

const router = useRouter()
const session = auth.state
const publicCards = homeCards.filter(c => !c.to.startsWith('/review'))
const cards = computed(() => session.user
  ? publicCards.concat(homeCards.filter(c => c.to === '/review/mistakes'))
  : publicCards)
const dashboardReady = ref(false)
useNextLayer(() => session.ready && !session.error && session.user?.role !== 'admin' &&
  (!session.user || dashboardReady.value), (queue, page) => homeLayer(queue, page, auth.level, !!session.user))
async function restore() {
  await auth.init(true)
  if (session.user?.role === 'admin' && router.currentRoute.value.name === 'home') {
    await router.replace('/admin')
  }
}
onMounted(() => { if (!session.ready) restore() })
</script>

<template>
  <div class="page-heading">
    <p class="eyebrow">JLPT<span v-if="!auth.restoring && !session.error">　{{ auth.level }}</span></p>
    <h1>{{ session.user ? session.user.login_name + '，你好！' : '欢迎学习日语！' }}</h1>
    <p lang="ja">今日も一緒に頑張りましょう。</p>
  </div>
  <div class="shortcuts">
    <RouterLink v-for="c in cards" :key="c.to" :to="c.to" class="panel action-card">
      <NavIcon :name="c.icon"/>{{ c.name }}
    </RouterLink>
  </div>
  <section v-if="session.error" class="panel list-toolbar" role="alert">
    网站初始化失败，请检查网络。
    <button class="secondary" @click="restore">重试</button>
  </section>
  <div v-else-if="auth.restoring" class="metric-grid" aria-hidden="true">
    <div v-for="n in 4" :key="n" class="panel waiting"/>
  </div>
  <HomeProgress @ready="dashboardReady = true" v-else-if="session.user && session.user.role !== 'admin'" :level="auth.level"/>
  <section v-else-if="!session.user" class="panel list-toolbar">
    游客可直接学习和练习，登录后可同步进度。
    <RouterLink class="primary button" to="/login">登录</RouterLink>
  </section>
</template>

<style scoped>
.shortcuts{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:12px}
.shortcuts a{flex-direction:row;align-items:center;font-weight:600;color:var(--green)}
.waiting{min-height:130px;background:linear-gradient(#edf1ec 0 0) 20px 30px/45% 14px no-repeat,linear-gradient(#edf1ec 0 0) 20px 68px/65% 16px no-repeat white}
@media(max-width:680px){.shortcuts{grid-template-columns:1fr 1fr}.shortcuts a{padding:12px;font-size:14px}}
</style>
