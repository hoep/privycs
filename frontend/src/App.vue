<template>
  <div id="app" class="min-h-screen bg-background">
    <!-- Main Layout -->
    <component :is="layoutComponent">
      <RouterView v-slot="{ Component, route }">
        <component :is="Component" v-if="Component" :key="route.path" />
      </RouterView>
    </component>

    <!-- Global Toast Container -->
    <ToastContainer />

    <!-- Global Dialog Container -->
    <DialogContainer />
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import DefaultLayout from '@/layouts/DefaultLayout.vue'
import AuthLayout from '@/layouts/AuthLayout.vue'
import BlankLayout from '@/layouts/BlankLayout.vue'
import ToastContainer from '@/components/ui/ToastContainer.vue'
import DialogContainer from '@/components/ui/DialogContainer.vue'
import { useInactivityDetector } from '@/composables/useInactivityDetector'
import { useWebSocket } from '@/composables/useWebSocket'
import { useChartTheme } from '@/composables/useChartTheme'
import { useUITheme } from '@/composables/useUITheme'
import { useAuthStore } from '@/stores/auth'
import { useMassDeleteStore } from '@/stores/massDelete'

const route = useRoute()
const massDeleteStore = useMassDeleteStore()

// Expose test function globally for browser console testing
if (typeof window !== 'undefined') {
  window.testMassDelete = () => {
    massDeleteStore.startOperation(10, 'peers')

    let count = 0
    const interval = setInterval(() => {
      count++
      massDeleteStore.incrementProgress()
      if (count >= 10) {
        clearInterval(interval)
      }
    }, 500)
  }
}
const authStore = useAuthStore()
const { connect, disconnect, on } = useWebSocket()
const { startMonitoring, stopMonitoring } = useInactivityDetector()
const { syncFromServer: syncChartThemeFromServer } = useChartTheme()
const { syncFromServer: syncUIThemeFromServer, applyUIColors, updateDocumentClass } = useUITheme()

// Global OpenVPN event handlers (registered here so they work even when LiveActivityCard is not mounted)
// These handlers just log the events - the actual activity tracking happens in LiveActivityCard
const registerGlobalOpenVPNHandlers = () => {
  // These handlers ensure events are always processed, preventing "No handlers registered" warnings
  on('openvpn_client_connected', (data) => {
  })
  on('openvpn_client_disconnected', (data) => {
  })
}

// Initialize UI theme, inactivity detector, and WebSocket on app mount
onMounted(() => {
  // Initialize UI theme (applies CSS variables and document class)
  // Note: useUITheme.js is the single source of truth for dark/light mode
  updateDocumentClass()
  applyUIColors()

  // Initialize inactivity detector if user is authenticated
  if (authStore.isAuthenticated) {
    startMonitoring()
  }

  // Initialize persistent WebSocket connection for entire app
  if (authStore.isAuthenticated) {
    connect()
    registerGlobalOpenVPNHandlers()
    // Sync themes from server
    syncChartThemeFromServer()
    syncUIThemeFromServer()
  }
})

// Cleanup WebSocket on unmount
onUnmounted(() => {
  stopMonitoring()
  disconnect()
})

// Watch for authentication changes to start/stop inactivity monitoring and WebSocket
watch(
  () => authStore.isAuthenticated,
  (isAuthenticated) => {
    if (isAuthenticated) {
      // User logged in, start monitoring and WebSocket
      startMonitoring()
      connect()
      registerGlobalOpenVPNHandlers()
      // Sync themes from server
      syncChartThemeFromServer()
      syncUIThemeFromServer()
    } else {
      // User logged out, disconnect WebSocket
      stopMonitoring()
      disconnect()
    }
  }
)

// Determine which layout to use based on route meta
const layoutComponent = computed(() => {
  const layout = route.meta.layout as string

  switch (layout) {
    case 'auth':
      return AuthLayout
    case 'blank':
      return BlankLayout
    default:
      return DefaultLayout
  }
})

// Watch for route changes to update document title
watch(
  () => route.meta.title,
  (title) => {
    document.title = title ? tr('{0} - Privycs', [title]) : tr('Privycs - Secure.Private.Simple.')
  },
  { immediate: true }
)
</script>

<style>
/* Page transition animations */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease-in-out;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.slide-enter-active,
.slide-leave-active {
  transition: transform 0.3s ease-in-out, opacity 0.3s ease-in-out;
}

.slide-enter-from {
  transform: translateX(30px);
  opacity: 0;
}

.slide-leave-to {
  transform: translateX(-30px);
  opacity: 0;
}
</style>
