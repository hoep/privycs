import { ViteSSG } from 'vite-ssg'
import './style.css'
import App from './App.vue'
import LandingPage from './pages/LandingPage.vue'
import DocsView from './pages/DocsView.vue'
import BlogPage from './pages/BlogPage.vue'
import BlogPostPage from './pages/BlogPostPage.vue'
import IPv6TestPage from './pages/IPv6TestPage.vue'
import AppPage from './pages/AppPage.vue'
import AppVariantPage from './pages/AppVariantPage.vue'

const routes = [
    { path: '/', component: LandingPage },
    { path: '/app', component: AppPage },
    { path: '/app/:os(android|windows|macos|linux)', component: AppVariantPage, props: true },
    { path: '/blog', component: BlogPage },
    { path: '/blog/:slug', component: BlogPostPage, props: true },
    // Legacy German doc slugs → English (kept so old/external links
    // and bookmarks don't 404 after the rename).
    { path: '/docs/datenschutz', redirect: '/docs/privacy' },
    { path: '/docs/impressum', redirect: '/docs/legal-notice' },
    {
        path: '/docs/:slug?',
        component: DocsView,
        props: true
    },
    { path: '/ipv6-test', component: IPv6TestPage },
    { path: '/:pathMatch(.*)*', redirect: '/' }
]

// vite-ssg owns the app + router lifecycle: it statically renders
// every route in `includedRoutes` (vite.config.js) at build time
// and hydrates on the client. The router is created internally from
// `routes` — do NOT createApp/createRouter/mount here.
export const createApp = ViteSSG(
    App,
    {
        routes,
        scrollBehavior(to, from, savedPosition) {
            if (savedPosition) return savedPosition
            if (to.hash) return { el: to.hash, behavior: 'smooth' }
            return { top: 0, behavior: 'smooth' }
        },
    },
)
