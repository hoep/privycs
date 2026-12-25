import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'
import i18nTemplates from './plugins/i18n-templates.mjs'
import settingsSearchIndex from './plugins/settings-search-index.mjs'
import configSearchIndex from './plugins/config-search-index.mjs'

export default defineConfig({
  // The tests read the English texts of the source.
  plugins: [process.env.VITEST ? null : i18nTemplates(), vue({
    template: {
      compilerOptions: {
        isCustomElement: (tag) => false
      }
    }
  }), settingsSearchIndex(), configSearchIndex()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
      '@components': fileURLToPath(new URL('./src/components', import.meta.url)),
      '@views': fileURLToPath(new URL('./src/views', import.meta.url)),
      '@stores': fileURLToPath(new URL('./src/stores', import.meta.url)),
      '@services': fileURLToPath(new URL('./src/services', import.meta.url)),
      '@types': fileURLToPath(new URL('./src/types', import.meta.url)),
      '@utils': fileURLToPath(new URL('./src/utils', import.meta.url))
    }
  },
  server: {
    port: 3000,
    host: true,
    proxy: {
      '/api': {
        target: `http://${process.env.HOST_IP || process.env.GATEWAY_HOST || 'localhost'}:${process.env.GATEWAY_PORT || '8090'}`,
        changeOrigin: true,
        secure: false // Accept self-signed certificates for local development
      },
      '/grpc': {
        target: `http://${process.env.GRPC_HOST || 'localhost'}:${process.env.GRPC_PORT || '50051'}`,
        changeOrigin: true
      }
    }
  },
  build: {
    sourcemap: true,
    rollupOptions: {
      output: {
        manualChunks: {
          'vendor': ['vue', 'vue-router', 'pinia'],
          'ui': ['@headlessui/vue', '@heroicons/vue'],
          // Map libraries optimization
          'leaflet': ['leaflet'],
          // Markdown and sanitization
          'markdown': ['marked', 'dompurify']
        },
        // Force new hashes for cache busting
        entryFileNames: 'assets/[name]-[hash].js',
        chunkFileNames: 'assets/[name]-[hash].js',
        assetFileNames: 'assets/[name]-[hash].[ext]'
      }
    }
  },
  esbuild: {
    sourcemap: false
  },
  optimizeDeps: {
    include: ['vue'],
    esbuildOptions: {
      sourcemap: false
    }
  },
  css: {
    devSourcemap: false
  },
  test: {
    // Run the spec suite in a single forked process. Vitest's default
    // multi-fork pool intermittently crashes in CI with "Worker forks emitted
    // error / Worker exited unexpectedly", which flakes the required Frontend
    // Build job (an unhandled worker crash, not a real test failure). A single
    // fork is deterministic and the logic-layer suite is small, so the
    // wall-clock cost is negligible.
    pool: 'forks',
    poolOptions: {
      forks: { singleFork: true }
    }
  }
})
