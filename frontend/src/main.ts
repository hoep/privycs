// Privycs - Main Application Entry
// Clean initialization with theme support

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'

// Import styles
import './styles/main.css'

// Register ECharts Wonderland themes globally
import { registerWonderlandThemes } from './utils/echarts-theme'
registerWonderlandThemes()

// Create Vue application
const app = createApp(App)

// Initialize Pinia store
const pinia = createPinia()
app.use(pinia)

// Initialize router
app.use(router)

// Global directives
import { scrollHint } from './directives/scrollHint'
app.directive('scroll-hint', scrollHint)

// Mount application
app.mount('#app')

// Development helpers
if (import.meta.env.DEV) {
}
