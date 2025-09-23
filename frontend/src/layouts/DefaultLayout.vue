<template>
  <div class="flex h-screen overflow-hidden">
    <!-- Mobile backdrop -->
    <div 
      v-if="!sidebarCollapsed && isMobile"
      @click="toggleSidebar"
      class="fixed inset-0 bg-black bg-opacity-50 z-20 lg:hidden"
    ></div>

    <!-- Sidebar -->
    <Sidebar
      :collapsed="sidebarCollapsed"
      :is-mobile="isMobile"
      @toggle="toggleSidebar"
    />
    
    <!-- Main Content Area -->
    <div 
      class="flex-1 flex flex-col overflow-hidden transition-all duration-300 ease-in-out"
      :class="{
        'ml-0': isMobile,
        'ml-16': !isMobile && sidebarCollapsed,
        'ml-64': !isMobile && !sidebarCollapsed
      }"
    >
      <!-- Top Header -->
      <header class="bg-sidebar border-b border-sidebar-border">
        <div class="flex items-center justify-between h-16 px-4 lg:px-6">
          <!-- Left side - Mobile menu toggle and breadcrumbs -->
          <div class="flex items-center gap-4">
            <!-- Mobile menu button -->
            <button
              v-if="isMobile"
              @click="toggleSidebar"
              class="p-2 rounded-md hover:bg-surface-secondary transition-colors lg:hidden"
              aria-label="Toggle sidebar"
            >
              <Bars3Icon class="h-5 w-5 text-text-secondary" />
            </button>
            
            <Breadcrumbs />
          </div>
          
          <!-- Right side - User menu and theme toggle -->
          <div class="flex items-center gap-4">
            <!-- Theme Toggle -->
            <button
              @click="toggleTheme"
              class="p-2 rounded-md hover:bg-surface-secondary transition-colors"
              aria-label="Toggle theme"
            >
              <SunIcon v-if="isDark" class="h-5 w-5 text-text-secondary" />
              <MoonIcon v-else class="h-5 w-5 text-text-secondary" />
            </button>
            
            <!-- Notifications -->
            <button
              class="p-2 rounded-md hover:bg-surface-secondary transition-colors relative"
              aria-label="Notifications"
            >
              <BellIcon class="h-5 w-5 text-text-secondary" />
              <span class="absolute top-1 right-1 h-2 w-2 bg-danger-500 rounded-full"></span>
            </button>
            
            <!-- User Menu -->
            <UserMenu />
          </div>
        </div>
      </header>
      
      <!-- Page Content -->
      <main class="flex-1 overflow-auto bg-background">
        <div class="container mx-auto px-6 py-8">
          <slot />
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { 
  Bars3Icon, 
  SunIcon, 
  MoonIcon, 
  BellIcon 
} from '@heroicons/vue/24/outline'
import Sidebar from '@/components/layout/Sidebar.vue'
import Breadcrumbs from '@/components/layout/Breadcrumbs.vue'
import UserMenu from '@/components/layout/UserMenu.vue'
import { useTheme } from '@/composables/useTheme'
import { useInactivityDetector } from '@/composables/useInactivityDetector'

// Initialize inactivity detector
useInactivityDetector()

// Mobile detection
const isMobile = ref(false)

// Sidebar state
const sidebarCollapsed = ref(false)

// Theme composable
const { isDark, toggleTheme } = useTheme()

// Check if mobile
const checkMobile = () => {
  isMobile.value = window.innerWidth < 1024 // lg breakpoint
  // On mobile, sidebar should be collapsed by default
  if (isMobile.value) {
    sidebarCollapsed.value = true
  }
}

// Toggle sidebar
const toggleSidebar = () => {
  sidebarCollapsed.value = !sidebarCollapsed.value
  
  // Save preference to localStorage only on desktop
  if (!isMobile.value) {
    localStorage.setItem('privycs-sidebar-collapsed', String(sidebarCollapsed.value))
  }
}

// Setup responsive behavior
onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
  
  // Load sidebar preference on desktop only
  if (!isMobile.value) {
    const savedSidebarState = localStorage.getItem('privycs-sidebar-collapsed')
    if (savedSidebarState === 'true') {
      sidebarCollapsed.value = true
    }
  }
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>