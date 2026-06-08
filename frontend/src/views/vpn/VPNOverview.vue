<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <GlobeAltIcon class="w-6 h-6 text-white" />
            </div>
            <div>
              <span class="ekg">// VPN MANAGEMENT</span>
              <h1 class="text-2xl font-semibold text-text">VPN Management</h1>
              <p class="text-sm text-text-secondary">Unified overview of WireGuard, OpenVPN, and IPSec infrastructure</p>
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
            <p class="text-xs text-text-secondary truncate">WireGuard + OpenVPN + IPSec</p>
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
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <!-- WireGuard Card -->
        <div class="card rounded-xl overflow-hidden">
          <div class="p-5 border-b border-border">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-3">
                <div class="p-2.5 bg-proto-wireguard/10 rounded-lg">
                  <svg class="h-8 w-8 fill-proto-wireguard" viewBox="0 0 24 24" ><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/></svg>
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
                <div class="p-2.5 bg-proto-openvpn/10 rounded-lg">
                  <svg class="h-8 w-8 fill-proto-openvpn" viewBox="0 0 24 24" ><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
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

        <!-- IPSec Card -->
        <div class="card rounded-xl overflow-hidden">
          <div class="p-5 border-b border-border">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-3">
                <div class="p-2.5 bg-proto-ipsec/10 rounded-lg">
                  <!-- Official strongSwan Swan Logo -->
                  <svg class="h-8 w-8 fill-proto-ipsec" viewBox="0 0 80 50" ><path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/></svg>
                </div>
                <div>
                  <h3 class="text-lg font-semibold text-text">IPSec/IKEv2</h3>
                  <p class="text-xs text-text-secondary">strongSwan VPN</p>
                </div>
              </div>
              <VPNProtocolBadge protocol="ipsec" variant="default" />
            </div>
          </div>
          <div class="p-5">
            <div class="grid grid-cols-2 gap-4 mb-4">
              <div class="text-center p-3 bg-surface-secondary rounded-lg">
                <p class="text-2xl font-semibold text-text tabular-nums">{{ ipsecStats.interfaces }}</p>
                <p class="text-xs text-text-secondary">Interfaces</p>
              </div>
              <div class="text-center p-3 bg-surface-secondary rounded-lg">
                <p class="text-2xl font-semibold text-text tabular-nums">{{ ipsecStats.connections }}</p>
                <p class="text-xs text-text-secondary">Connections</p>
              </div>
            </div>
            <router-link
              to="/vpn/ipsec/interfaces"
              class="flex items-center justify-center w-full py-2.5 px-4 bg-primary-600 hover:bg-primary-700 text-white rounded-lg font-medium text-sm transition-colors"
            >
              Manage IPSec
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
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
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
            <div class="h-1 bg-primary-500 mt-auto"></div>
          </router-link>

          <router-link
            to="/vpn/unified/connections"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-secondary-600 rounded-xl text-white">
                  <UsersIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">All Connections</h4>
                  <p class="text-sm text-text-secondary">Peers + Clients</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-secondary-500 mt-auto"></div>
          </router-link>

          <router-link
            to="/vpn/active-shields"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-primary-600 rounded-xl text-white">
                  <ShieldCheckIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Active Shields</h4>
                  <p class="text-sm text-text-secondary">Real-time overlay</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500 mt-auto"></div>
          </router-link>

          <router-link
            to="/vpn/unified/exits"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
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
            <div class="h-1 bg-secondary-500 mt-auto"></div>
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
import { getIPSecInterfaces, getIPSecConnections } from '@/services/ipsecApi'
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

// IPSec stats
const ipsecStats = ref({
  interfaces: 0,
  connections: 0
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
const totalConnections = computed(() => wireguardStats.value.peers + openvpnStats.value.clients + ipsecStats.value.connections)
const totalInterfaces = computed(() => wireguardStats.value.interfaces + openvpnStats.value.interfaces + ipsecStats.value.interfaces)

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
  }

  // Load IPSec stats
  try {
    const ipsecInterfacesResponse = await getIPSecInterfaces()
    ipsecStats.value.interfaces = ipsecInterfacesResponse?.interfaces?.length || 0
  } catch (error) {
    console.warn('Failed to load IPSec interfaces:', error)
  }

  try {
    const ipsecConnectionsResponse = await getIPSecConnections()
    ipsecStats.value.connections = ipsecConnectionsResponse?.connections?.length || 0
  } catch (error) {
    console.warn('Failed to load IPSec connections:', error)
  }

  loading.value = false
}

onMounted(() => {
  loadStats()
})
</script>
