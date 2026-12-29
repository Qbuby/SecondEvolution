import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { resolve } from 'node:path'

// SSR build used only to compile the prerender entry; output is a temp file
// that we execute with node, then delete.
export default defineConfig({
  plugins: [react()],
  build: {
    ssr: resolve(__dirname, 'prerender.tsx'),
    outDir: 'dist-ssr',
    emptyOutDir: true,
    target: 'node22',
    rollupOptions: {
      output: {
        entryFileNames: 'prerender.mjs',
      },
    },
  },
})
