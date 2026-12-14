<template>
  <div class="flex h-screen overflow-hidden">
    <!-- Mobile backdrop -->
    <div
      v-if="!sidebarCollapsed && isMobile && !hideSidebar"
      @click="toggleSidebar"
      class="fixed inset-0 bg-overlay z-20 lg:hidden"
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
        <!-- Console: mono status strip -->
        <div v-if="!hideSidebar" class="console-strip">
          <span class="cs-seg">
            <span class="cs-dot" :class="securityAlertsCount > 0 ? 'warn' : 'ok'"></span>
            server <span class="cs-sep">·</span> {{ systemStatus }}
          </span>
          <span class="cs-seg">
            <span>{{ agentsOnline }}/{{ agentsTotal }} agents online</span>
            <template v-if="gatewayLatency !== null">
              <span class="cs-sep">·</span><span>gateway {{ gatewayLatency }}ms</span>
            </template>
            <span class="cs-sep">·</span>
            <span class="cs-dot live"></span> live
          </span>
        </div>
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
            <!-- Theme Toggle (design template icons) -->
            <button @click="toggleTheme" class="ibtn" aria-label="Toggle theme">
              <svg v-if="isDark" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4" /><path d="M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.3 11.3l1.4 1.4M2 12h2m16 0h2M6.3 17.7l-1.4 1.4M19.1 4.9l-1.4 1.4" /></svg>
              <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.8A9 9 0 1 1 11.2 3 7 7 0 0 0 21 12.8z" /></svg>
            </button>

            <!-- Alerts Notifications (admin only) -->
            <router-link
              v-if="!hideSidebar"
              to="/alerts"
              class="ibtn"
              aria-label="Security Alerts"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9M10.5 21a1.5 1.5 0 0 0 3 0" /></svg>
              <span v-if="securityAlertsCount > 0" class="n">{{ securityAlertsCount > 99 ? '99+' : securityAlertsCount }}</span>
            </router-link>

            <!-- User Menu -->
            <UserMenu />
          </div>
        </div>
      </header>

      <!-- New-release banner (admin only; surfaces downloads/release.json) -->
      <UpdateBanner v-if="!hideSidebar" />

      <!-- Page Content -->
      <main class="flex-1 overflow-auto main-content">
        <div style="padding:clamp(14px,3vw,20px) clamp(12px,4vw,24px);max-width:1398px">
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
import UpdateBanner from '@/components/layout/UpdateBanner.vue'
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

// Console status strip: live agent counts + gateway round-trip latency
const agentsOnline = ref(0)
const agentsTotal = ref(0)
const gatewayLatency = ref<number | null>(null)
let statusTimer: ReturnType<typeof setInterval> | null = null
const systemStatus = computed(() =>
  securityAlertsCount.value > 0
    ? `${securityAlertsCount.value} active alert${securityAlertsCount.value === 1 ? '' : 's'}`
    : 'all systems nominal'
)
const loadGatewayStatus = async () => {
  if (!authStore.isAuthenticated) return
  try {
    const t0 = performance.now()
    const servers = await apiRequest('/api/servers')
    gatewayLatency.value = Math.max(1, Math.round(performance.now() - t0))
    const list = Array.isArray(servers) ? servers : (servers?.servers || [])
    agentsTotal.value = list.length
    agentsOnline.value = list.filter((s: any) => s && (s.connected === true || s.status === 'online')).length
  } catch (e) {
    gatewayLatency.value = null
  }
}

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

  // Load security alerts count + console status strip (admin only)
  if (!hideSidebar.value) {
    loadSecurityAlertsCount()
    loadGatewayStatus()
    statusTimer = setInterval(loadGatewayStatus, 30000)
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
    if (unsubscribeAlertCount) {
      unsubscribeAlertCount()
    }
    if (statusTimer) {
      clearInterval(statusTimer)
      statusTimer = null
    }
  })
})

// Watch for authentication changes
watch(() => authStore.isAuthenticated, (isAuthenticated) => {
  if (isAuthenticated) {
    loadSecurityAlertsCount()
    // onMounted skipped this while auth was still loading; without it the
    // strip shows "0/0 agents online" until the 30 s timer fires.
    if (!hideSidebar.value) loadGatewayStatus()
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
</script>
