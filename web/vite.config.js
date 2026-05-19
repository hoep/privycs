import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'
import { writeFileSync } from 'fs'
import { allPrerenderRoutes, SITE } from './src/seo.js'
import { blogPosts } from './src/docs-blog.js'

// Build sitemap.xml from the same route source the prerender uses, so
// it is always complete (every new blog post / doc is included) and
// fresh (lastmod reflects the build, or the post date for articles).
function buildSitemap() {
  const today = new Date().toISOString().slice(0, 10)
  const blogDate = Object.fromEntries(blogPosts.map((p) => [p.slug, p.date]))
  const meta = (r) => {
    if (r === '/') return { p: '1.0', c: 'weekly', m: today }
    if (r === '/app') return { p: '0.9', c: 'weekly', m: today }
    if (r.startsWith('/app/')) return { p: '0.8', c: 'weekly', m: today }
    if (r === '/blog') return { p: '0.7', c: 'weekly', m: today }
    if (r.startsWith('/blog/'))
      return { p: '0.6', c: 'monthly', m: blogDate[r.slice(6)] || today }
    if (r.startsWith('/docs/')) return { p: '0.5', c: 'monthly', m: today }
    return { p: '0.4', c: 'yearly', m: today }
  }
  const urls = allPrerenderRoutes()
    .sort()
    .map((r) => {
      const { p, c, m } = meta(r)
      const loc = SITE.url + (r === '/' ? '/' : r)
      return `  <url><loc>${loc}</loc><lastmod>${m}</lastmod><changefreq>${c}</changefreq><priority>${p}</priority></url>`
    })
    .join('\n')
  return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`
}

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
        onFinished() {
            // Overwrite the (otherwise static, stale) sitemap with a
            // freshly generated, complete one in the build output.
            writeFileSync(
                path.resolve(__dirname, 'dist/sitemap.xml'),
                buildSitemap(),
            )
        },
    },
})
