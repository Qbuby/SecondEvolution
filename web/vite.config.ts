import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 开发模式：前端跑在 5173，/api 请求代理到 Go 后端（8080）。
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': { target: 'http://127.0.0.1:8080', changeOrigin: true },
    },
  },
})
