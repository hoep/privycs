import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'
import { allPrerenderRoutes } from './src/seo.js'

// https://vitejs.dev/config/
export default defineConfig({
    plugins: [vue()],
    resolve: {
        alias: {
            '@': path.resolve(__dirname, './src')
        }
    },
    // vite-ssg: statically prerender every marketing/docs/blog route
    // so crawlers and social unfurlers (which do not execute JS) get
    // real per-route HTML with correct title/description/OG/canonical.
    ssgOptions: {
        dirStyle: 'nested',
        formatting: 'minify',
        script: 'async',
        includedRoutes() {
            return allPrerenderRoutes()
        },
    },
})
