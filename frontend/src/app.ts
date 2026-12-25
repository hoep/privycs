// Privycs - Main Application Entry
// Clean initialization with theme support

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import { i18n } from './i18n'

// Import styles
import './styles/main.css'
// Shared console "expert dialog" design system (.dlg modal kit) — global so it
// reaches Headless-UI panels rendered at the app root.
import './assets/dlg-kit.css'

// Register ECharts Wonderland themes globally
import { registerWonderlandThemes } from './utils/echarts-theme'
registerWonderlandThemes()

// Create Vue application
const app = createApp(App)

// Initialize Pinia store
const pinia = createPinia()
app.use(pinia)
app.use(i18n)

// Initialize router
app.use(router)

// Global directives
import { scrollHint } from './directives/scrollHint'
app.directive('scroll-hint', scrollHint)
import floatMenu from './directives/floatMenu'
app.directive('float-menu', floatMenu)

// Mount application
app.mount('#app')

// Development helpers
if (import.meta.env.DEV) {
}
