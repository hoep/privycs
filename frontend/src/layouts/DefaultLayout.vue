<template>
  <div class="flex h-screen overflow-hidden">
    <!-- Mobile backdrop -->
    <div
      v-if="!sidebarCollapsed && isMobile && !hideSidebar"
      @click="toggleSidebar"
      class="fixed inset-0 bg-black bg-opacity-50 z-20 lg:hidden"
    ></div>

    <!-- Sidebar (hidden for portal/api routes) -->
    <Sidebar
      v-if="!hideSidebar"
      :collapsed="sidebarCollapsed"
      :is-mobile="isMobile"
      @toggle="toggleSidebar"
    />

    <!-- Main Content Area -->
    <div
      class="flex-1 flex flex-col overflow-hidden transition-all duration-300 ease-in-out"
      :class="{
        'ml-0': isMobile || hideSidebar,
        'ml-16': !isMobile && !hideSidebar && sidebarCollapsed,
        'ml-64': !isMobile && !hideSidebar && !sidebarCollapsed
      }"
    >
      <!-- Top Header -->
      <header class="app-header">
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

            <Breadcrumbs v-if="!hideSidebar" />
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

            <!-- Alerts Notifications (admin only) -->
            <router-link
              v-if="!hideSidebar"
              to="/alerts"
              class="p-2 rounded-md hover:bg-surface-secondary transition-colors relative"
              aria-label="Security Alerts"
            >
              <BellIcon class="h-5 w-5 text-text-secondary" />
              <span
                v-if="securityAlertsCount > 0"
                :class="[
                  'absolute -top-1 -right-1',
                  'flex items-center justify-center',
                  'min-w-[18px] h-[18px] px-1',
                  'text-[10px] font-bold text-white',
                  'bg-error-600 rounded-full',
                  'ring-2 ring-surface-primary dark:ring-surface-secondary'
                ]"
              >
                {{ securityAlertsCount > 99 ? '99+' : securityAlertsCount }}
              </span>
            </router-link>

            <!-- User Menu -->
            <UserMenu />
          </div>
        </div>
      </header>

      <!-- Page Content -->
      <main class="flex-1 overflow-auto main-content">
        <div class="container mx-auto px-6 py-8">
          <slot />
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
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
import { useAuthStore } from '@/stores/auth'
import { apiRequest } from '@/config/api'
import { useWebSocket } from '@/composables/useWebSocket'

// Initialize inactivity detector
useInactivityDetector()

const route = useRoute()

// Hide sidebar for portal and API routes
const hideSidebar = computed(() => !!route.meta.hideSidebar)

// Auth store
const authStore = useAuthStore()

// Security alerts count
const securityAlertsCount = ref(0)

// Load security alerts count from API (last 1h across all agents)
const loadSecurityAlertsCount = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const servers = await apiRequest('/api/servers')
    if (!servers || servers.length === 0) {
      securityAlertsCount.value = 0
      return
    }

    let totalAlerts = 0
    const now = new Date()
    const oneHourAgo = now - (60 * 60 * 1000)

    for (const server of servers) {
      // Load CrowdSec alerts
      try {
        const response = await apiRequest(`/api/v1/admin/agent/${server.id}/crowdsec/alerts?limit=100`)
        if (response.success && response.alerts) {
          const recentAlerts = response.alerts.filter(alert => {
            if (!alert.created_at) return false
            const alertDate = new Date(alert.created_at)
            return alertDate >= oneHourAgo
          })
          totalAlerts += recentAlerts.length
        }
      } catch (error) {
        console.error(`Failed to load CrowdSec alerts for agent ${server.id}:`, error)
      }

      // Load Suricata alerts - use API time filter for accuracy
      try {
        const response = await apiRequest(`/api/v1/admin/suricata/alerts?agent_id=${server.id}&time_range=1h&limit=0`)
        if (response.status === 'success' && response.data?.alerts) {
          totalAlerts += response.data.alerts.length
        }
      } catch (error) {
        console.error(`Failed to load Suricata alerts for agent ${server.id}:`, error)
      }
    }

    securityAlertsCount.value = totalAlerts
  } catch (error) {
    console.error('Failed to load security alerts count:', error)
    securityAlertsCount.value = 0
  }
}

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

// WebSocket integration for live alert count updates
const { on } = useWebSocket()

// Setup responsive behavior
onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
  window.addEventListener('keydown', handleEscape)

  // Load sidebar preference on desktop only
  if (!isMobile.value) {
    const savedSidebarState = localStorage.getItem('privycs-sidebar-collapsed')
    if (savedSidebarState === 'true') {
      sidebarCollapsed.value = true
    }
  }

  // Load security alerts count (admin only)
  if (!hideSidebar.value) {
    loadSecurityAlertsCount()
  }

  // Subscribe to WebSocket alert count updates
  const unsubscribeAlertCount = on('security_alert_count_update', (data) => {
    if (data && typeof data.count === 'number') {
      securityAlertsCount.value = data.count
    }
  })

  // Cleanup WebSocket subscription
  onUnmounted(() => {
    window.removeEventListener('resize', checkMobile)
    window.removeEventListener('keydown', handleEscape)
    document.body.classList.remove('overflow-hidden')
    if (unsubscribeAlertCount) {
      unsubscribeAlertCount()
    }
  })
})

// Watch for authentication changes
watch(() => authStore.isAuthenticated, (isAuthenticated) => {
  if (isAuthenticated) {
    loadSecurityAlertsCount()
  } else {
    securityAlertsCount.value = 0
  }
})

// Close the mobile drawer automatically on any route change. Sidebar
// already closes itself on a direct nav click, but this covers cases
// where navigation happens through router-link, back-button, submenu
// children, external handlers, etc. Desktop is unaffected.
watch(() => route.fullPath, () => {
  if (isMobile.value && !sidebarCollapsed.value) {
    sidebarCollapsed.value = true
  }
})

// Escape key closes the mobile drawer. Standard dialog affordance.
const handleEscape = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && isMobile.value && !sidebarCollapsed.value) {
    sidebarCollapsed.value = true
  }
}

// Body-scroll lock while the mobile drawer is open. Without this the
// page scrolls under the drawer when the user swipes on the backdrop,
// which feels broken. Toggles `overflow-hidden` on <body>.
watch([isMobile, sidebarCollapsed], ([mobile, collapsed]) => {
  const drawerOpen = mobile && !collapsed
  document.body.classList.toggle('overflow-hidden', drawerOpen)
})
</script>
