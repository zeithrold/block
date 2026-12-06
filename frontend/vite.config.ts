import { env } from 'node:process'
import { defineConfig } from 'vite'

const configuredPort = Number(env.WAILS_VITE_PORT)

export default defineConfig({
  build: { target: ['chrome107', 'safari15'] },
  server: {
    host: '127.0.0.1',
    port: configuredPort === 0 || Number.isNaN(configuredPort) ? 9245 : configuredPort,
    strictPort: true,
  },
})
