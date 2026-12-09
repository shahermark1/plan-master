import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 开发时后端地址；生产由同源 /api 提供，无需代理。
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: 'dist',
    chunkSizeWarningLimit: 1600,
  },
})
