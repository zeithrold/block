import { env } from 'node:process'
import tailwindcss from '@tailwindcss/vite'
import { tanstackRouter } from '@tanstack/router-plugin/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

const configuredPort = Number(env.WAILS_VITE_PORT)

export default defineConfig({
  plugins: [
    tanstackRouter({ target: 'react' }),
    react(),
    tailwindcss(),
  ],
  resolve: { tsconfigPaths: true },
  build: { target: ['chrome111', 'safari16.4'] },
  server: {
    host: '127.0.0.1',
    port: configuredPort === 0 || Number.isNaN(configuredPort) ? 9245 : configuredPort,
    strictPort: true,
  },
})
