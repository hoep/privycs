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
import { computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import DefaultLayout from '@/layouts/DefaultLayout.vue'
import AuthLayout from '@/layouts/AuthLayout.vue'
import ToastContainer from '@/components/ui/ToastContainer.vue'
import DialogContainer from '@/components/ui/DialogContainer.vue'
import { useTheme } from '@/composables/useTheme'
import { useInactivityDetector } from '@/composables/useInactivityDetector'
import { useWebSocket } from '@/composables/useWebSocket'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const { initializeTheme } = useTheme()
const authStore = useAuthStore()
const { connect, disconnect } = useWebSocket()

// Initialize theme, inactivity detector, and WebSocket on app mount
onMounted(() => {
  initializeTheme()

  // Initialize inactivity detector if user is authenticated
  if (authStore.isAuthenticated) {
    useInactivityDetector()
  }

  // Initialize persistent WebSocket connection for entire app
  if (authStore.isAuthenticated) {
    connect()
  }
})

// Cleanup WebSocket on unmount
onUnmounted(() => {
  disconnect()
})

// Watch for authentication changes to start/stop inactivity monitoring and WebSocket
watch(
  () => authStore.isAuthenticated,
  (isAuthenticated) => {
    if (isAuthenticated) {
      // User logged in, start monitoring and WebSocket
      useInactivityDetector()
      connect()
    } else {
      // User logged out, disconnect WebSocket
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
    default:
      return DefaultLayout
  }
})

// Watch for route changes to update document title
watch(
  () => route.meta.title,
  (title) => {
    document.title = title ? `${title} - Privycs` : 'Privycs - Secure.Private.Simple.'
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
