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
