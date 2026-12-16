import path from 'node:path'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')

  return {
    plugins: [react(), tailwindcss()],
    resolve: {
      alias: { '@': path.resolve(import.meta.dirname, 'src') },
    },
    server: {
      // the browser calls /api/catalog/..., Vite forwards it to the Go server as /catalog/...
      proxy: {
        '/api': {
          target: env.API_PROXY_TARGET || 'http://localhost:8080',
          changeOrigin: true,
          rewrite: (p) => p.replace(/^\/api/, ''),
        },
        '/cognito': {
          target: env.COGNITO_PROXY_TARGET || 'http://localhost:9229',
          changeOrigin: true,
          rewrite: (p) => p.replace(/^\/cognito/, ''),
        },
      },
    },
  }
})
