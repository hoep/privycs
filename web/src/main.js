import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import './style.css'
import App from './App.vue'
import LandingPage from './pages/LandingPage.vue'

// Import dummy components for now to prevent build errors before they exist
// I will create them in the next step
import DocsLayout from './pages/DocsLayout.vue'

const routes = [
    { path: '/', component: LandingPage },
    {
        path: '/docs',
        component: DocsLayout,
        children: [
            { path: '', component: { template: '<div>Select a page from the sidebar</div>' } }, // Default docs page
            // Dynamic routes can be added here
        ]
    },
]

const router = createRouter({
    history: createWebHistory(),
    routes,
})

const app = createApp(App)
app.use(router)
app.mount('#app')
