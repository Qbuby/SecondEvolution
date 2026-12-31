import { defineConfig } from 'vite'
const proxy = {'/api': {target: 'http://127.0.0.1:8104', changeOrigin: true}}
export default defineConfig({
  mode: 'server',
  build: {cssCodeSplit: false},
  server: {proxy},
  preview: {proxy},
})
