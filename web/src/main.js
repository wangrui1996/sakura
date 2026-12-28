import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router.js'
import './style.css'
import './japanese.css'
createApp(App).use(router).mount('#app')

// 直接打开异步路由时，保留静态骨架直到首个页面就绪。
const removeSkeleton = () => document.getElementById('boot')?.remove()
router.isReady().then(removeSkeleton, removeSkeleton)
