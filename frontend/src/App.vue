<template>
  <div id="app" class="min-h-screen bg-background">
    <!-- Main Layout -->
    <component :is="layoutComponent">
      <RouterView v-slot="{ Component, route }">
        <Transition
          :name="route.meta.transition || 'fade'"
          mode="out-in"
        >
          <component :is="Component" />
        </Transition>
      </RouterView>
    </component>
    
    <!-- Global Toast Container -->
    <ToastContainer />
  </div>
</template>

<script setup lang="ts">
import { computed, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import DefaultLayout from '@/layouts/DefaultLayout.vue'
import AuthLayout from '@/layouts/AuthLayout.vue'
import ToastContainer from '@/components/ui/ToastContainer.vue'
import { useTheme } from '@/composables/useTheme'
import { useInactivityDetector } from '@/composables/useInactivityDetector'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const { initializeTheme } = useTheme()
const authStore = useAuthStore()

// Initialize theme and inactivity detector on app mount
onMounted(() => {
  initializeTheme()
  
  // Initialize inactivity detector if user is authenticated
  if (authStore.isAuthenticated) {
    useInactivityDetector()
  }
})

// Watch for authentication changes to start/stop inactivity monitoring
watch(
  () => authStore.isAuthenticated,
  (isAuthenticated) => {
    if (isAuthenticated) {
      // User logged in, start monitoring
      useInactivityDetector()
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