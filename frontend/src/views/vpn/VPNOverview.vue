<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <GlobeAltIcon class="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 class="text-2xl font-semibold text-text">VPN Management</h1>
              <p class="text-sm text-text-secondary">Unified overview of WireGuard and OpenVPN infrastructure</p>
            </div>
          </div>
          <div class="flex items-center space-x-4">
            <MassDeleteIndicator />
            <div class="flex items-center space-x-2 px-3 py-1.5 bg-success-100 dark:bg-success-900/30 rounded-full">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span class="text-xs font-medium text-success-700 dark:text-success-400">Live</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards - Format wie /users -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Total Connections -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connections</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalConnections }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <UsersIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Active peers + clients</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Healthy Exit Points -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Healthy Exit Points</p>
                <p class="mt-3 text-4xl font-bold tabular-nums leading-tight" :class="healthyExitPoints > 0 ? 'text-success-600 dark:text-success-400' : 'text-text'">{{ healthyExitPoints }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <div class="space-y-1">
              <div class="flex items-center space-x-2">
                <div class="flex-1 h-1.5 bg-surface-tertiary rounded-full overflow-hidden">
                  <div class="h-full bg-success-500 rounded-full transition-all duration-300" :style="{ width: healthyExitPercentage + '%' }"></div>
                </div>
                <span class="text-xs font-medium text-text-secondary">{{ healthyExitPoints }}/{{ totalExitPoints }}</span>
              </div>
              <p class="text-xs text-text-secondary text-right">{{ healthyExitPercentage }}% healthy</p>
            </div>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <!-- Total Interfaces -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Interfaces</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalInterfaces }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">WireGuard + OpenVPN</p>
          </div>
          <div class="h-1 bg-info-500"></div>
        </div>

        <!-- Total Traffic (24h) -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Traffic (24h)</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalTraffic }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                  <ArrowsRightLeftIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Combined data transfer</p>
          </div>
          <div class="h-1 bg-secondary-500"></div>
        </div>
      </div>

      <!-- Protocol Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
        <!-- WireGuard Card -->
        <div class="card rounded-xl overflow-hidden">
          <div class="p-5 border-b border-border">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-3">
                <div class="p-2.5 bg-[#88171A]/10 rounded-lg">
                  <svg class="h-8 w-8" viewBox="0 0 24 24" fill="#88171A"><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956z"/></svg>
                </div>
                <div>
                  <h3 class="text-lg font-semibold text-text">WireGuard</h3>
                  <p class="text-xs text-text-secondary">Modern kernel-based VPN</p>
                </div>
              </div>
              <VPNProtocolBadge protocol="wireguard" variant="default" />
            </div>
          </div>
          <div class="p-5">
            <div class="grid grid-cols-2 gap-4 mb-4">
              <div class="text-center p-3 bg-surface-secondary rounded-lg">
                <p class="text-2xl font-semibold text-text tabular-nums">{{ wireguardStats.interfaces }}</p>
                <p class="text-xs text-text-secondary">Interfaces</p>
              </div>
              <div class="text-center p-3 bg-surface-secondary rounded-lg">
                <p class="text-2xl font-semibold text-text tabular-nums">{{ wireguardStats.peers }}</p>
                <p class="text-xs text-text-secondary">Peers</p>
              </div>
            </div>
            <router-link
              to="/vpn/wireguard/interfaces"
              class="flex items-center justify-center w-full py-2.5 px-4 bg-primary-600 hover:bg-primary-700 text-white rounded-lg font-medium text-sm transition-colors"
            >
              Manage WireGuard
            </router-link>
          </div>
        </div>

        <!-- OpenVPN Card -->
        <div class="card rounded-xl overflow-hidden">
          <div class="p-5 border-b border-border">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-3">
                <div class="p-2.5 bg-[#EA7E20]/10 rounded-lg">
                  <svg class="h-8 w-8" viewBox="0 0 24 24" fill="#EA7E20"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                </div>
                <div>
                  <h3 class="text-lg font-semibold text-text">OpenVPN</h3>
                  <p class="text-xs text-text-secondary">Enterprise SSL/TLS VPN</p>
                </div>
              </div>
              <VPNProtocolBadge protocol="openvpn" variant="default" />
            </div>
          </div>
          <div class="p-5">
            <div class="grid grid-cols-2 gap-4 mb-4">
              <div class="text-center p-3 bg-surface-secondary rounded-lg">
                <p class="text-2xl font-semibold text-text tabular-nums">{{ openvpnStats.interfaces }}</p>
                <p class="text-xs text-text-secondary">Interfaces</p>
              </div>
              <div class="text-center p-3 bg-surface-secondary rounded-lg">
                <p class="text-2xl font-semibold text-text tabular-nums">{{ openvpnStats.clients }}</p>
                <p class="text-xs text-text-secondary">Clients</p>
              </div>
            </div>
            <router-link
              to="/vpn/openvpn/interfaces"
              class="flex items-center justify-center w-full py-2.5 px-4 bg-primary-600 hover:bg-primary-700 text-white rounded-lg font-medium text-sm transition-colors"
            >
              Manage OpenVPN
            </router-link>
          </div>
        </div>
      </div>

      <!-- Quick Actions - Format wie /dashboard -->
      <div class="mb-8">
        <h3 class="text-2xl font-bold text-text mb-6">Quick Actions</h3>
        <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
          <router-link
            to="/vpn/unified/interfaces"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer"
          >
            <div class="p-6">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-primary-600 rounded-xl text-white">
                  <GlobeAltIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">All Interfaces</h4>
                  <p class="text-sm text-text-secondary">Unified view</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </router-link>

          <router-link
            to="/vpn/unified/connections"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer"
          >
            <div class="p-6">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-info-600 rounded-xl text-white">
                  <UsersIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">All Connections</h4>
                  <p class="text-sm text-text-secondary">Peers + Clients</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-info-500"></div>
          </router-link>

          <router-link
            to="/vpn/active-shields"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer"
          >
            <div class="p-6">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-success-600 rounded-xl text-white">
                  <ShieldCheckIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Active Shields</h4>
                  <p class="text-sm text-text-secondary">Real-time overlay</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-success-500"></div>
          </router-link>

          <router-link
            to="/vpn/unified/exits"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer"
          >
            <div class="p-6">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-secondary-600 rounded-xl text-white">
                  <ArrowsRightLeftIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Exit Points</h4>
                  <p class="text-sm text-text-secondary">VPN exits</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-secondary-500"></div>
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { GlobeAltIcon, UsersIcon, ShieldCheckIcon, CheckCircleIcon, ArrowsRightLeftIcon } from '@heroicons/vue/24/outline'
import { getInterfaceStats, listInterfaces } from '@/services/unifiedVpnApi'
import { useHybridMetrics } from '@/composables/useHybridMetrics'
import { VPNProtocolBadge } from '@/components/vpn'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'

// Use the same data source as Dashboard - includes network metrics for traffic
const { agentMetrics, metrics: currentMetrics } = useHybridMetrics()

// Loading state
const loading = ref(true)

// WireGuard stats
const wireguardStats = ref({
  interfaces: 0,
  peers: 0
})

// OpenVPN stats
const openvpnStats = ref({
  interfaces: 0,
  clients: 0
})

// Get agentSummary from agentMetrics (same as Dashboard)
const agentSummary = computed(() => agentMetrics.value?.summary?.value)

// Healthy Exit Points - uses same data as Dashboard VPN Status card
const healthyExitPoints = computed(() => {
  const wgHealthy = agentSummary.value?.vpn_provider_peers_healthy || 0
  const ovpnHealthy = agentSummary.value?.openvpn_exits_healthy || 0
  return wgHealthy + ovpnHealthy
})

const totalExitPoints = computed(() => {
  const wgTotal = agentSummary.value?.vpn_provider_peers_total || 0
  const ovpnTotal = agentSummary.value?.openvpn_exits_total || 0
  return wgTotal + ovpnTotal
})

const healthyExitPercentage = computed(() => {
  if (totalExitPoints.value === 0) return 0
  return Math.round((healthyExitPoints.value / totalExitPoints.value) * 100)
})

// Total connections
const totalConnections = computed(() => wireguardStats.value.peers + openvpnStats.value.clients)
const totalInterfaces = computed(() => wireguardStats.value.interfaces + openvpnStats.value.interfaces)

// Format bytes helper (same as Dashboard)
const formatBytes = (bytes) => {
  if (!bytes || bytes === 0) return '0 B'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
  return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GB`
}

// Total traffic - uses same data source as Dashboard Network Stats card
const totalTraffic = computed(() => {
  // Use currentMetrics.network (same as Dashboard)
  if (currentMetrics.value?.network) {
    const rx = currentMetrics.value.network.bytes_received || 0
    const tx = currentMetrics.value.network.bytes_sent || 0
    return formatBytes(rx + tx)
  }
  // Fallback to system.network (also same as Dashboard)
  if (currentMetrics.value?.system?.network) {
    const rx = currentMetrics.value.system.network.total_rx_bytes || 0
    const tx = currentMetrics.value.system.network.total_tx_bytes || 0
    return formatBytes(rx + tx)
  }
  return '0 B'
})

// Load stats
const loadStats = async () => {
  loading.value = true
  try {
    const stats = await getInterfaceStats()
    if (stats) {
      wireguardStats.value.interfaces = stats.wireguard_count || 0
      openvpnStats.value.interfaces = stats.openvpn_count || 0
    }
  } catch (error) {
    console.warn('Stats endpoint not available:', error)
  }

  try {
    const interfacesResponse = await listInterfaces({ page_size: 100 })
    const interfaces = interfacesResponse?.interfaces || []

    let wgPeers = 0
    let ovpnClients = 0

    interfaces.forEach(iface => {
      if (iface.protocol === 'wireguard') {
        wgPeers += iface.connection_count || 0
      } else if (iface.protocol === 'openvpn') {
        ovpnClients += iface.connection_count || 0
      }
    })

    wireguardStats.value.peers = wgPeers
    openvpnStats.value.clients = ovpnClients
  } catch (error) {
    console.error('Failed to load VPN interfaces:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadStats()
})
</script>
