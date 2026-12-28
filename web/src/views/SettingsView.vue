<script setup>
import Membership from '../components/Membership.vue'
import AccountEmail from "../components/AccountEmail.vue"
import { auth } from "../stores/auth.js"
import {ref} from 'vue'
import {compact,setCompact} from '../stores/navigation.js'
import LevelSelect from '../components/LevelSelect.vue'
const error=ref('')
</script>
<template>
  <div class="page-heading"><h1>个人设置</h1></div>
  <section class="panel prefs">
    <template v-if="auth.state.user"><h2>账号邮箱</h2><AccountEmail/></template>
    <Membership v-if="auth.state.user"/>
    <h2>学习目标</h2>
    <LevelSelect @error="error=$event"/>
    <p v-if="error" class="error" role="alert">{{error}}</p>
    <h2>桌面导航</h2>
    <label v-for="(name,key) in {browsing:'浏览与学习',practice:'练习与复盘'}" :key="key">{{name}}
      <select :value="compact[key]?'compact':'full'" @change="setCompact(key,$event.target.value==='compact')">
        <option value="full">展开</option><option value="compact">仅显示图标</option>
      </select>
    </label>
    <p class="muted">侧栏底部的按钮也会更新本浏览器的偏好。手机端和考试中可通过菜单按钮打开导航。</p>
  </section>
</template>
<style scoped>
.prefs{max-width:670px;display:grid;gap:20px}
.prefs h2{font-size:18px;margin:0;border-bottom:1px solid var(--line);padding-bottom:12px}
.prefs label{display:flex;align-items:center;justify-content:space-between;gap:12px}
.prefs :deep(select){width:min(180px,50%)}
</style>
