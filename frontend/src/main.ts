// Privycs 2.0 - Main Application Entry
// ULTRATHINK: Clean initialization with theme support

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import { useTheme } from './composables/useTheme'

// Import styles
import './styles/main.css'

// Create Vue application
const app = createApp(App)

// Initialize Pinia store
const pinia = createPinia()
app.use(pinia)

// Initialize router
app.use(router)

// Initialize theme system
const { initTheme } = useTheme()

// Mount application
app.mount('#app')

// Initialize theme after mount
initTheme()

// Development helpers
if (import.meta.env.DEV) {
  console.log('🚀 Privycs 2.0 - Development Mode')
  console.log('🔒 Secure.Private.Simple.')
}