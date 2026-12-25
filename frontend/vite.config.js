import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// the backend address of the dev server (docker: http://backend:8800)
const backend = process.env.BACKEND_URL || 'http://localhost:8800'

export default defineConfig({
  plugins: [vue()],
  server: {
    host: '0.0.0.0',
    port: 4200,
    proxy: {
      '/api/v1': backend,
      '/2.0': backend,
      '/1.2': backend,
      '/1/': backend,
    },
  },
})
