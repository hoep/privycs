import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import './style.css'
import App from './App.vue'
import LandingPage from './pages/LandingPage.vue'
import DocsView from './pages/DocsView.vue'

const routes = [
    { path: '/', component: LandingPage },
    {
        path: '/docs/:slug?',
        component: DocsView,
        props: true
    },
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
