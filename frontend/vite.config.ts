import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  return {
    plugins: [react(), tailwindcss()],
    server: {
      proxy: {
        '/api/v1/agents': {
          target: env.VITE_AGENT_CONNECTOR_API_TARGET || 'http://localhost:8086',
          changeOrigin: true,
        },
        '/api': {
          target: env.VITE_IDENTITY_API_TARGET || 'http://localhost:8081',
          changeOrigin: true,
        },
      },
    },
  }
})
