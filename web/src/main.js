import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import './style.css'
import App from './App.vue'
import LandingPage from './pages/LandingPage.vue'
import DocsView from './pages/DocsView.vue'
import BlogPage from './pages/BlogPage.vue'
import BlogPostPage from './pages/BlogPostPage.vue'
import IPv6TestPage from './pages/IPv6TestPage.vue'

const routes = [
    { path: '/', component: LandingPage },
    { path: '/blog', component: BlogPage },
    { path: '/blog/:slug', component: BlogPostPage, props: true },
    {
        path: '/docs/:slug?',
        component: DocsView,
        props: true
    },
    { path: '/ipv6-test', component: IPv6TestPage },
    { path: '/:pathMatch(.*)*', redirect: '/' }
]

const router = createRouter({
    history: createWebHistory(),
    routes,
    scrollBehavior(to, from, savedPosition) {
        if (to.hash) {
            return { el: to.hash, behavior: 'smooth' }
        }
        return { top: 0, behavior: 'smooth' }
    }
})

const app = createApp(App)
app.use(router)
app.mount('#app')
