<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { auth } from './stores/auth.js'
import { levels } from './utils/domain.js'
const router = useRouter(), changing = ref(false), error = ref(''), mobile = ref(false)
const links = [['/', '⌂', '学习首页'], ['/learning/vocabulary', '字', '词汇学习'], ['/learning/grammar', '文', '语法学习'], ['/training/specialized', '◎', '专项训练'], ['/papers/mock', '▤', '模拟考试'], ['/papers/past', '▧', '历年真题'], ['/review/mistakes', '↻', '错题本'], ['/review/favorites', '☆', '收藏夹'], ['/history', '◷', '练习记录'], ['/statistics', '▥', '学习统计']]
async function changeLevel(e) { const previous = auth.level; changing.value = true; error.value = ''; try { await auth.changeLevel(e.target.value) } catch (err) { error.value = err.message; e.target.value = previous } finally { changing.value = false } }
async function logout() { try { await auth.logout() } catch (e) { error.value = e.message } finally { await router.replace('/') } }
</script>
<template>
  <RouterView v-if="$route.meta.authPage" :key="$route.name" />
  <div v-else class="shell">
    <aside class="sidebar" :class="{ expanded: mobile }">
      <RouterLink class="brand" to="/" @click="mobile=false"><span class="brand-mark">桜</span><span>Sakura<small>日本語学習</small></span></RouterLink>
      <div class="nav-heading">学习空间</div>
      <nav><RouterLink v-for="[path,icon,label] in links" :key="path" :to="path" @click="mobile=false"><span class="nav-icon" aria-hidden="true">{{icon}}</span>{{label}}</RouterLink></nav>
      <div class="sidebar-foot">JLPT · N1–N5<br><small>毎日、少しずつ。</small></div>
    </aside>
    <div class="workspace">
      <header class="topbar"><button class="menu-button secondary" @click="mobile=!mobile" aria-label="切换菜单">☰</button><span class="top-label">日语能力考试学习平台</span><div class="account"><label>目标等级 <select :value="auth.level" :disabled="changing || ['attempt','result','guest-practice'].includes($route.name)" @change="changeLevel"><option v-for="level in levels" :key="level">{{level}}</option></select></label><template v-if="auth.state.user"><span class="username">{{auth.state.user.login_name}}</span><button class="text-button" @click="logout">退出</button></template><template v-else><RouterLink to="/login">登录</RouterLink><RouterLink to="/register">注册</RouterLink></template></div></header>
      <main class="main"><p v-if="error" class="error" role="alert">{{error}}</p><RouterView v-slot="{ Component, route }"><component v-if="route.meta.public || auth.state.user" :is="Component" :key="['attempt','result','guest-practice'].includes(route.name) ? route.path : route.fullPath + ':' + auth.level + ':' + (auth.state.user?.id || 'guest')" /></RouterView></main>
    </div>
  </div>
</template>
