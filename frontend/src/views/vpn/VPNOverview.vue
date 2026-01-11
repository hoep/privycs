<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  VPN Management
                </h1>
                <p class="text-sm text-text-secondary">
                  Unified overview of WG and OpenVPN infrastructure
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <!-- Mass Delete Indicator -->
            <MassDeleteIndicator />
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Combined Statistics - Moved to top for consistency with PeersView -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 mb-8">
        <!-- Total Connections -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Connections</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalConnections }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <UsersIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Active VPN peer connections</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Total Interfaces -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Interfaces</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalInterfaces }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">WireGuard + OpenVPN interfaces</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Total Traffic -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Traffic</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalTraffic }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <svg class="h-7 w-7 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M3 13.125C3 12.504 3.504 12 4.125 12h2.25c.621 0 1.125.504 1.125 1.125v6.75C7.5 20.496 6.996 21 6.375 21h-2.25A1.125 1.125 0 013 19.875v-6.75zM9.75 8.625c0-.621.504-1.125 1.125-1.125h2.25c.621 0 1.125.504 1.125 1.125v11.25c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V8.625zM16.5 4.125c0-.621.504-1.125 1.125-1.125h2.25C20.496 3 21 3.504 21 4.125v15.75c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V4.125z" />
                  </svg>
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Combined data transfer</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>
      </div>

      <!-- Protocol Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
        <!-- WireGuard Card -->
        <div class="card">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-primary-600 rounded-xl shadow-lg">
                  <svg class="h-8 w-8 text-white" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M8.288 15.038a5.25 5.25 0 017.424 0M5.106 11.856c3.807-3.808 9.98-3.808 13.788 0M1.924 8.674c5.565-5.565 14.587-5.565 20.152 0M12.53 18.22l-.53.53-.53-.53a.75.75 0 011.06 0z" />
                  </svg>
                </div>
                <div>
                  <h3 class="text-xl font-bold text-text">WireGuard</h3>
                  <p class="text-sm text-text-secondary">Modern kernel-based VPN</p>
                </div>
              </div>
              <VPNProtocolBadge protocol="wireguard" variant="default" />
            </div>
          </div>

          <div class="p-6 bg-surface-secondary rounded-b-xl">
            <div class="grid grid-cols-2 gap-4 mb-4">
              <div class="subcard p-5 hover:shadow-md transition-shadow">
                <div class="flex items-center justify-between mb-3">
                  <span class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Interfaces</span>
                  <div class="p-1.5 bg-primary-100 dark:bg-primary-900/30 rounded-md">
                    <GlobeAltIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
                <p class="text-3xl font-bold text-text tabular-nums">{{ wireguardStats.interfaces }}</p>
                <p class="text-xs text-text-secondary mt-1">Active tunnels</p>
              </div>

              <div class="subcard p-5 hover:shadow-md transition-shadow">
                <div class="flex items-center justify-between mb-3">
                  <span class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Peers</span>
                  <div class="p-1.5 bg-primary-100 dark:bg-primary-900/30 rounded-md">
                    <UsersIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
                <p class="text-3xl font-bold text-text tabular-nums">{{ wireguardStats.peers }}</p>
                <p class="text-xs text-text-secondary mt-1">Connected peers</p>
              </div>
            </div>

            <router-link
              to="/vpn/wireguard/interfaces"
              class="flex items-center justify-center w-full py-2.5 px-4 bg-primary-600 hover:bg-primary-700 text-white rounded-lg font-medium text-sm transition-colors group"
            >
              <span>Manage WireGuard</span>
              <svg class="ml-2 h-4 w-4 group-hover:translate-x-1 transition-transform" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12m0 0l-7.5 7.5M21 12H3" />
              </svg>
            </router-link>
          </div>
        </div>

        <!-- OpenVPN Card -->
        <div class="card">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-primary-600 rounded-xl shadow-lg">
                  <svg class="h-8 w-8 text-white" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
                  </svg>
                </div>
                <div>
                  <h3 class="text-xl font-bold text-text">OpenVPN</h3>
                  <p class="text-sm text-text-secondary">Enterprise SSL/TLS VPN</p>
                </div>
              </div>
              <VPNProtocolBadge protocol="openvpn" variant="default" />
            </div>
          </div>

          <div class="p-6 bg-surface-secondary rounded-b-xl">
            <div class="grid grid-cols-2 gap-4 mb-4">
              <div class="subcard p-5 hover:shadow-md transition-shadow">
                <div class="flex items-center justify-between mb-3">
                  <span class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Interfaces</span>
                  <div class="p-1.5 bg-primary-100 dark:bg-primary-900/30 rounded-md">
                    <GlobeAltIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
                <p class="text-3xl font-bold text-text tabular-nums">{{ openvpnStats.interfaces }}</p>
                <p class="text-xs text-text-secondary mt-1">Active tunnels</p>
              </div>

              <div class="subcard p-5 hover:shadow-md transition-shadow">
                <div class="flex items-center justify-between mb-3">
                  <span class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Clients</span>
                  <div class="p-1.5 bg-primary-100 dark:bg-primary-900/30 rounded-md">
                    <UsersIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
                <p class="text-3xl font-bold text-text tabular-nums">{{ openvpnStats.clients }}</p>
                <p class="text-xs text-text-secondary mt-1">Connected clients</p>
              </div>
            </div>

            <router-link
              to="/vpn/openvpn/interfaces"
              class="flex items-center justify-center w-full py-2.5 px-4 bg-primary-600 hover:bg-primary-700 text-white rounded-lg font-medium text-sm transition-colors group"
            >
              <span>Manage OpenVPN</span>
              <svg class="ml-2 h-4 w-4 group-hover:translate-x-1 transition-transform" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12m0 0l-7.5 7.5M21 12H3" />
              </svg>
            </router-link>
          </div>
        </div>
      </div>

      <!-- Quick Actions -->
      <div class="card mb-8">
        <div class="px-6 py-4 border-b border-border">
          <h2 class="text-lg font-semibold text-text">Quick Actions</h2>
        </div>
        <div class="p-6">
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <!-- Unified Views (Primary) -->
            <router-link
              to="/vpn/unified/interfaces"
              class="flex items-center p-4 rounded-lg border-2 border-primary-500 bg-primary-50 dark:bg-primary-900/20 hover:bg-primary-100 dark:hover:bg-primary-900/30 transition-colors"
            >
              <GlobeAltIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-text">All Interfaces</p>
                <p class="text-xs text-text-secondary">WG + OpenVPN unified</p>
              </div>
            </router-link>

            <router-link
              to="/vpn/unified/connections"
              class="flex items-center p-4 rounded-lg border-2 border-primary-500 bg-primary-50 dark:bg-primary-900/20 hover:bg-primary-100 dark:hover:bg-primary-900/30 transition-colors"
            >
              <UsersIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-text">All Connections</p>
                <p class="text-xs text-text-secondary">Peers + Clients unified</p>
              </div>
            </router-link>

            <router-link
              to="/vpn/active-shields"
              class="flex items-center p-4 rounded-lg border border-border hover:bg-surface-tertiary transition-colors"
            >
              <ShieldCheckIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-text">Active Shields</p>
                <p class="text-xs text-text-secondary">Real-time overlay clients</p>
              </div>
            </router-link>

            <!-- Protocol-Specific Views -->
            <router-link
              to="/vpn/wireguard/interfaces"
              class="flex items-center p-4 rounded-lg border border-border hover:bg-surface-tertiary transition-colors"
            >
              <GlobeAltIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-text">WG Interfaces</p>
                <p class="text-xs text-text-secondary">WireGuard only</p>
              </div>
            </router-link>

            <router-link
              to="/vpn/wireguard/peers"
              class="flex items-center p-4 rounded-lg border border-border hover:bg-surface-tertiary transition-colors"
            >
              <UsersIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-text">WG Peers</p>
                <p class="text-xs text-text-secondary">WireGuard only</p>
              </div>
            </router-link>

            <router-link
              to="/vpn/openvpn/interfaces"
              class="flex items-center p-4 rounded-lg border border-border hover:bg-surface-tertiary transition-colors"
            >
              <GlobeAltIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-text">OpenVPN Interfaces</p>
                <p class="text-xs text-text-secondary">OpenVPN only</p>
              </div>
            </router-link>

            <router-link
              to="/vpn/openvpn/clients"
              class="flex items-center p-4 rounded-lg border border-border hover:bg-surface-tertiary transition-colors"
            >
              <UsersIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-text">OpenVPN Clients</p>
                <p class="text-xs text-text-secondary">OpenVPN only</p>
              </div>
            </router-link>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { GlobeAltIcon, UsersIcon, ShieldCheckIcon } from '@heroicons/vue/24/outline'
import { getInterfaceStats, listInterfaces, listConnections, formatTransferBytes } from '@/services/unifiedVpnApi'
import { VPNProtocolBadge } from '@/components/vpn'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'

// Loading state
const loading = ref(true)

// WireGuard stats
const wireguardStats = ref({
  interfaces: 0,
  peers: 0,
  traffic: 0 // in bytes
})

// OpenVPN stats
const openvpnStats = ref({
  interfaces: 0,
  clients: 0,
  traffic: 0 // in bytes
})

// Computed totals
const totalConnections = computed(() => wireguardStats.value.peers + openvpnStats.value.clients)
const totalInterfaces = computed(() => wireguardStats.value.interfaces + openvpnStats.value.interfaces)
const totalTraffic = computed(() => {
  const totalBytes = wireguardStats.value.traffic + openvpnStats.value.traffic
  return formatTransferBytes(totalBytes)
})

// Load all stats using the unified API
const loadStats = async () => {
  loading.value = true
  try {
    // Use the stats endpoint (matches backend field names)
    const stats = await getInterfaceStats()
    if (stats) {
      // Backend returns: wireguard_count, openvpn_count, total_connections, connected_connections
      wireguardStats.value.interfaces = stats.wireguard_count || 0
      openvpnStats.value.interfaces = stats.openvpn_count || 0
      // For now, use total/connected as approximation (split evenly or use interface data)
      // The stats endpoint doesn't provide per-protocol connection counts yet
      wireguardStats.value.peers = 0
      openvpnStats.value.clients = 0
    }
  } catch (error) {
    console.warn('Stats endpoint not available:', error)
  }

  // Always fetch interfaces to get accurate connection counts per interface
  try {
    const interfacesResponse = await listInterfaces({ page_size: 100 })
    const interfaces = interfacesResponse?.interfaces || []

    let wgPeers = 0
    let ovpnClients = 0
    let wgTraffic = 0
    let ovpnTraffic = 0

    interfaces.forEach(iface => {
      if (iface.protocol === 'wireguard') {
        wgPeers += iface.connection_count || 0
      } else if (iface.protocol === 'openvpn') {
        ovpnClients += iface.connection_count || 0
      }
    })

    wireguardStats.value.peers = wgPeers
    openvpnStats.value.clients = ovpnClients
    wireguardStats.value.traffic = wgTraffic
    openvpnStats.value.traffic = ovpnTraffic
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
