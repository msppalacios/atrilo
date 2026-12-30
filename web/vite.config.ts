import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [svelte()],
  // Relative, so that the server can put the site under any path.
  base: './',
  build: {
    outDir: '../server/internal/web/dist',
    emptyOutDir: true,
    // The page's security policy allows no data: fonts or scripts.
    assetsInlineLimit: 0,
    // The bars' glass has two names: Safari's older one, and everyone else's.
    cssTarget: ['chrome111', 'safari16.4', 'firefox114'],
    chunkSizeWarningLimit: 800,
  },
  server: {
    proxy: { '/api': { target: 'http://127.0.0.1:8484', changeOrigin: false } },
  },
})
