/// <reference types="vitest/config" />
import {defineConfig} from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  // `wails dev` serves the page from wails.localhost, which does not proxy
  // Vite's HMR websocket: connect HMR straight to the Vite server instead.
  server: {
    allowedHosts: ['wails.localhost'],
    hmr: { protocol: 'ws', host: 'localhost' },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    exclude: ['node_modules', 'wailsjs', 'dist'],
  },
})
