import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig({
  // 统一入口使用 /forum/ 子路径（同端口不同路径部署）
  base: '/forum/',
  plugins: [react(), tailwindcss()],
  server: {
    host: '0.0.0.0',
    port: 1171,
    allowedHosts: ['mybestmc.top', 'forum.mcawa.top'],
    proxy: {
      '/api': { target: 'http://localhost:10086', changeOrigin: true },
      '/health': { target: 'http://localhost:10086', changeOrigin: true },
      '/uploads': { target: 'http://localhost:10086', changeOrigin: true },
      '/forum/api': {
        target: 'http://localhost:10086',
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/forum/, ''),
      },
      '/forum/health': {
        target: 'http://localhost:10086',
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/forum/, ''),
      },
      '/forum/uploads': {
        target: 'http://localhost:10086',
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/forum/, ''),
      },
    },
  },
})
