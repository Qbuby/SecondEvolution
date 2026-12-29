import {defineConfig} from 'vite';

// The membership API lives in the Go server (../server). Development and
// preview builds only proxy it; nothing is mocked on the frontend.
// Protected media is served by Go only after sign-in; public assets stay here.
const target = process.env.SE_API || 'http://127.0.0.1:8099';
const proxy = {'/api': {target, changeOrigin: false}};

export default defineConfig({
  mode: 'server',
  build: {cssCodeSplit: false},
  server: {proxy},
  preview: {proxy},
});
