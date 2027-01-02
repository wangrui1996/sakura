<script setup>
import { access,refreshAccess } from './stores/access.js'
import { installPageData } from './stores/pageData.js'
import Notice from './components/Notice.vue'
import FeedbackHost from './components/FeedbackHost.vue'
import { computed, ref, provide, watch, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { auth } from './stores/auth.js'
import { compact, setCompact } from './stores/navigation.js'
import Sidebar from './components/Sidebar.vue'
import NavIcon from './components/NavIcon.vue'
import LevelSelect from './components/LevelSelect.vue'
installPageData()
const route=useRoute(), router=useRouter(), error=ref('')
const media=window.matchMedia('(max-width:700px)')
const mobile=ref(media.matches), inExam=ref(false), drawer=ref(false)
const showNotice = computed(() => route.meta.notice && !inExam.value &&
  auth.state.ready && !auth.state.error && auth.state.user?.role !== 'admin')
const floating=computed(()=>mobile.value || inExam.value)
const context=computed(()=>route.meta.attempt ? 'practice' : 'browsing')
const folded=computed(()=>!floating.value && compact[context.value])
const pageKey=computed(()=>route.meta.attempt ? route.path :
  [route.fullPath,auth.level,auth.state.user?.id || 'guest'].join(':'))
function resize(){mobile.value=media.matches;drawer.value=false}
media.addEventListener('change',resize)
onBeforeUnmount(()=>media.removeEventListener('change',resize))
watch(()=>route.fullPath,()=>{drawer.value=false;error.value=''})
provide('examLayout',{
  enter(value){inExam.value=value;drawer.value=false},
  toggle(){drawer.value=!drawer.value},
})
async function logout(){
  try{await auth.logout();await router.replace('/')}catch(e){error.value=e.message}
}
</script>
<template>
  <FeedbackHost/>
  <div v-if="auth.state.ended" class="panel" role="alert">
    {{auth.state.ended}}
    <RouterLink to="/login">重新登录</RouterLink> · <RouterLink to="/">返回首页</RouterLink>
    <button class="text-button" @click="auth.state.ended=false">关闭</button>
  </div>
  <RouterView v-if="route.meta.authPage||route.meta.admin" :key="route.path"/>
  <div v-else-if="route.name" class="shell" :class="{folded,floating,immersive:inExam}">
    <Sidebar v-if="!floating || drawer" :key="String(floating)" :compact="folded" :drawer="floating"
      @close="drawer=false" @toggle="setCompact(context,!folded)"/>
    <div class="workspace">
      <header v-if="!inExam" class="topbar">
        <button v-if="mobile" class="secondary" aria-label="切换菜单" @click="drawer=true"><NavIcon name="menu"/></button>
        <span class="top-label">日语能力考试学习平台</span>
        <div class="account">
          <span v-if="auth.restoring" class="muted" role="status">正在恢复登录状态…</span>
          <template v-else>
            <LevelSelect v-if="route.name!=='settings'" :disabled="route.meta.attempt" @error="error=$event"/>
            <template v-if="auth.state.user">
              <span class="username">{{auth.state.user.login_name}}</span>
              <button class="text-button" @click="logout">退出</button>
            </template>
            <template v-else><RouterLink to="/login">登录</RouterLink><RouterLink to="/register">注册</RouterLink></template>
          </template>
        </div>
      </header>
      <main class="main">
        <Notice v-if="showNotice"/>
        <p v-if="route.meta.access && !inExam && ['stale','unavailable'].includes(access.status)" class="muted" role="status">
          暂时无法确认当前权限。<button class="text-button" @click="refreshAccess()">重新确认</button>
        </p>
        <p v-if="error" class="error" role="alert">{{error}}</p>
        <RouterView v-slot="{ Component }">
          <component v-if="route.meta.public || auth.state.user" :is="Component" :key="pageKey"/>
        </RouterView>
      </main>
    </div>
  </div>
</template>
<style scoped>
.shell{min-height:100vh;display:grid;grid-template-columns:220px minmax(0,1fr)}
.shell.folded{grid-template-columns:64px minmax(0,1fr)}
.shell.floating{display:block}
.immersive .main{display:block;max-width:1080px;padding-top:0}
@media(min-width:701px) and (max-width:940px){.top-label{display:none}.account{margin-left:auto}}
</style>
