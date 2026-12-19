<script setup>
import FeedbackHost from './components/FeedbackHost.vue'
import { computed, ref, provide, watch, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { auth } from './stores/auth.js'
import { compact, setCompact } from './stores/navigation.js'
import Sidebar from './components/Sidebar.vue'
import NavIcon from './components/NavIcon.vue'
import LevelSelect from './components/LevelSelect.vue'
const route=useRoute(), router=useRouter(), error=ref('')
const media=window.matchMedia('(max-width:700px)')
const mobile=ref(media.matches), inExam=ref(false), drawer=ref(false)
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
  try{await auth.logout()}catch(e){error.value=e.message}
  finally{await router.replace('/')}
}
</script>
<template>
  <FeedbackHost/>
  <RouterView v-if="route.meta.authPage" :key="route.name"/>
  <div v-else class="shell" :class="{folded,floating,immersive:inExam}">
    <Sidebar v-if="!floating || drawer" :key="String(floating)" :compact="folded" :drawer="floating"
      @close="drawer=false" @toggle="setCompact(context,!folded)"/>
    <div class="workspace">
      <header v-if="!inExam" class="topbar">
        <button v-if="mobile" class="secondary" aria-label="切换菜单" @click="drawer=true"><NavIcon name="menu"/></button>
        <span class="top-label">日语能力考试学习平台</span>
        <div class="account">
          <LevelSelect v-if="route.name!=='settings'" :disabled="route.meta.attempt" @error="error=$event"/>
          <template v-if="auth.state.user">
            <span class="username">{{auth.state.user.login_name}}</span>
            <button class="text-button" @click="logout">退出</button>
          </template>
          <template v-else><RouterLink to="/login">登录</RouterLink><RouterLink to="/register">注册</RouterLink></template>
        </div>
      </header>
      <main class="main">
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
