import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const base = env.BASE_PATH || '/'
  const backendURL = env.BACKEND_URL || 'http://127.0.0.1:8080'

  const proxy = Object.fromEntries(['api', 'healthz'].map(path => [
    `${base}${path}`,
    {
      target: backendURL,
      changeOrigin: true,
      cookiePathRewrite: { '/api/v1/': base + 'api/v1/' },
      rewrite: path => '/' + path.slice(base.length)
    }
  ]))

  return {
    base,
    plugins: [vue()],
    build: {
      rollupOptions: {
        output: { onlyExplicitManualChunks: true, manualChunks: groupModules() }
      }
    },
    server: {
      cors: false,
      host: '0.0.0.0',
      port: 5173,
      strictPort: true,
      proxy
    },
    preview: { proxy, cors: false }
  }
})

// Keep the static entry graph together. Never follow dynamic route imports.
function groupModules() {
  const initial = new Set()
  return (id, { getModuleInfo, getModuleIds }) => {
    function visit(key) {
      if (initial.has(key)) return
      initial.add(key)
      for (const child of getModuleInfo(key)?.importedIds || []) visit(child)
    }
    if (!initial.size) {
      for (const key of getModuleIds()) if (getModuleInfo(key)?.isEntry) visit(key)
    }
    if (initial.has(id)) return 'app'
    const file = id.split('?')[0].split('/').pop()
    if (/^(LearningPanel|LearningItemList|LearningActions|LearningToolbar|VirtualList|RevealText)\.vue$/.test(file) ||
        /^(virtualRows|useItemProgress)\.js$/.test(file)) return 'learning-list'
    if (/^(useRequestScope|useFlagMutation|optimisticFlag)\.js$/.test(file)) return 'interactions'
    if (/^(guestAttempt|exam)\.js$/.test(file)) return 'practice'
  }
}
