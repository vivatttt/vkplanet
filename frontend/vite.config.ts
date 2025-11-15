import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  base: process.env.VITE_BASE_PATH || '/vkplanet/',
  plugins: [react()],
  server: {
    port: 5178,
    host: true,
  },
  optimizeDeps: {
    force: true,
  },
})
