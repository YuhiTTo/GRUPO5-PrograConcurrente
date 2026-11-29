import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const target = env.API_PROXY_TARGET || 'http://127.0.0.1:8080'
  const proxy = {
    '^/health$': { target, changeOrigin: true },
    '/api/v1/': { target, changeOrigin: true, ws: true },
  }

  return { plugins: [react()], server: { proxy }, preview: { proxy } }
})
