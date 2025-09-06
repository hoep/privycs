<template>
  <div class="flex h-screen overflow-hidden">
    <!-- Sidebar -->
    <Sidebar
      :collapsed="sidebarCollapsed"
      @toggle="toggleSidebar"
    />
    
    <!-- Main Content Area -->
    <div 
      class="flex-1 flex flex-col overflow-hidden transition-all duration-300 ease-in-out"
      :class="sidebarCollapsed ? 'ml-16' : 'ml-64'"
    >
      <!-- Top Header -->
      <header class="bg-surface border-b border-border">
        <div class="flex items-center justify-between h-16 px-6">
          <!-- Left side - Menu toggle and breadcrumbs -->
          <div class="flex items-center gap-4">
            <button
              @click="toggleSidebar"
              class="p-2 rounded-md hover:bg-surface-secondary transition-colors"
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
import { ref } from 'vue'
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

// Sidebar state
const sidebarCollapsed = ref(false)

// Theme composable
const { isDark, toggleTheme } = useTheme()

// Toggle sidebar
const toggleSidebar = () => {
  sidebarCollapsed.value = !sidebarCollapsed.value
  // Save preference to localStorage
  localStorage.setItem('privycs-sidebar-collapsed', String(sidebarCollapsed.value))
}

// Load sidebar preference on mount
const savedSidebarState = localStorage.getItem('privycs-sidebar-collapsed')
if (savedSidebarState === 'true') {
  sidebarCollapsed.value = true
}
</script>