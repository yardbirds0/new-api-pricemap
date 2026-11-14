import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

const rootDir = fs.realpathSync(path.dirname(fileURLToPath(import.meta.url)))

export default defineConfig({
  root: rootDir,
  plugins: [react()],
  resolve: {
    dedupe: ['react', 'react-dom'],
    alias: {
      react: path.resolve(rootDir, 'node_modules/react'),
      'react-dom': path.resolve(rootDir, 'node_modules/react-dom'),
      '@lobehub/icons/es': path.resolve(rootDir, 'node_modules/@lobehub/icons/es'),
    },
  },
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: {
      '/api': {
        target: process.env.PRICEMAP_BACKEND_URL || 'http://127.0.0.1:8787',
        changeOrigin: false,
      },
      '/healthz': {
        target: process.env.PRICEMAP_BACKEND_URL || 'http://127.0.0.1:8787',
        changeOrigin: false,
      },
    },
  },
})
