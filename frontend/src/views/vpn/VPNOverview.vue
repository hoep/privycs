<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-info-600 to-primary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  VPN Management
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Unified overview of WG and OpenVPN infrastructure
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
            <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
            <span>Live</span>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Protocol Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
        <!-- WireGuard Card -->
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
          <div class="p-6 border-b border-gray-200 dark:border-gray-700">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-gradient-to-br from-info-500 to-info-600 rounded-xl shadow-lg">
                  <svg class="h-8 w-8 text-white" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M8.288 15.038a5.25 5.25 0 017.424 0M5.106 11.856c3.807-3.808 9.98-3.808 13.788 0M1.924 8.674c5.565-5.565 14.587-5.565 20.152 0M12.53 18.22l-.53.53-.53-.53a.75.75 0 011.06 0z" />
                  </svg>
                </div>
                <div>
                  <h3 class="text-xl font-bold text-gray-900 dark:text-white">WireGuard</h3>
                  <p class="text-sm text-gray-500 dark:text-gray-400">Modern kernel-based VPN</p>
                </div>
              </div>
              <VPNProtocolBadge protocol="wireguard" variant="default" />
            </div>
          </div>

          <div class="p-6 bg-gradient-to-br from-info-50 to-primary-50 dark:from-info-900/10 dark:to-primary-900/10">
            <div class="grid grid-cols-2 gap-4 mb-4">
              <div class="bg-white dark:bg-gray-800 rounded-lg p-5 shadow-sm border border-info-200 dark:border-info-800/30 hover:shadow-md transition-shadow">
                <div class="flex items-center justify-between mb-3">
                  <span class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Interfaces</span>
                  <div class="p-1.5 bg-info-100 dark:bg-info-900/30 rounded-md">
                    <GlobeAltIcon class="h-4 w-4 text-info-600 dark:text-info-400" />
                  </div>
                </div>
                <p class="text-3xl font-bold text-gray-900 dark:text-white tabular-nums">{{ wireguardStats.interfaces }}</p>
                <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">Active tunnels</p>
              </div>

              <div class="bg-white dark:bg-gray-800 rounded-lg p-5 shadow-sm border border-success-200 dark:border-success-800/30 hover:shadow-md transition-shadow">
                <div class="flex items-center justify-between mb-3">
                  <span class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Peers</span>
                  <div class="p-1.5 bg-success-100 dark:bg-success-900/30 rounded-md">
                    <UsersIcon class="h-4 w-4 text-success-600 dark:text-success-400" />
                  </div>
                </div>
                <p class="text-3xl font-bold text-gray-900 dark:text-white tabular-nums">{{ wireguardStats.peers }}</p>
                <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">Connected peers</p>
              </div>
            </div>

            <router-link
              to="/vpn/wireguard/interfaces"
              class="flex items-center justify-center w-full py-2.5 px-4 bg-info-600 hover:bg-info-700 text-white rounded-lg font-medium text-sm transition-colors group"
            >
              <span>Manage WireGuard</span>
              <svg class="ml-2 h-4 w-4 group-hover:translate-x-1 transition-transform" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12m0 0l-7.5 7.5M21 12H3" />
              </svg>
            </router-link>
          </div>
        </div>

        <!-- OpenVPN Card -->
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
          <div class="p-6 border-b border-gray-200 dark:border-gray-700">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-gradient-to-br from-primary-500 to-primary-600 rounded-xl shadow-lg">
                  <svg class="h-8 w-8 text-white" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
                  </svg>
                </div>
                <div>
                  <h3 class="text-xl font-bold text-gray-900 dark:text-white">OpenVPN</h3>
                  <p class="text-sm text-gray-500 dark:text-gray-400">Enterprise SSL/TLS VPN</p>
                </div>
              </div>
              <VPNProtocolBadge protocol="openvpn" variant="default" />
            </div>
          </div>

          <div class="p-6 bg-gradient-to-br from-primary-50 to-secondary-50 dark:from-primary-900/10 dark:to-secondary-900/10">
            <div class="grid grid-cols-2 gap-4 mb-4">
              <div class="bg-white dark:bg-gray-800 rounded-lg p-5 shadow-sm border border-primary-200 dark:border-primary-800/30 hover:shadow-md transition-shadow">
                <div class="flex items-center justify-between mb-3">
                  <span class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Interfaces</span>
                  <div class="p-1.5 bg-primary-100 dark:bg-primary-900/30 rounded-md">
                    <GlobeAltIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
                <p class="text-3xl font-bold text-gray-900 dark:text-white tabular-nums">{{ openvpnStats.interfaces }}</p>
                <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">Active tunnels</p>
              </div>

              <div class="bg-white dark:bg-gray-800 rounded-lg p-5 shadow-sm border border-success-200 dark:border-success-800/30 hover:shadow-md transition-shadow">
                <div class="flex items-center justify-between mb-3">
                  <span class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Clients</span>
                  <div class="p-1.5 bg-success-100 dark:bg-success-900/30 rounded-md">
                    <UsersIcon class="h-4 w-4 text-success-600 dark:text-success-400" />
                  </div>
                </div>
                <p class="text-3xl font-bold text-gray-900 dark:text-white tabular-nums">{{ openvpnStats.clients }}</p>
                <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">Connected clients</p>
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
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 mb-8">
        <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Quick Actions</h2>
        </div>
        <div class="p-6">
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <router-link
              to="/vpn/wireguard/interfaces"
              class="flex items-center p-4 rounded-lg border border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
            >
              <GlobeAltIcon class="h-8 w-8 text-info-600 dark:text-info-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-gray-900 dark:text-white">WG Interfaces</p>
                <p class="text-xs text-gray-500 dark:text-gray-400">Manage interfaces</p>
              </div>
            </router-link>

            <router-link
              to="/vpn/wireguard/peers"
              class="flex items-center p-4 rounded-lg border border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
            >
              <UsersIcon class="h-8 w-8 text-info-600 dark:text-info-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-gray-900 dark:text-white">WG Peers</p>
                <p class="text-xs text-gray-500 dark:text-gray-400">Manage peers</p>
              </div>
            </router-link>

            <router-link
              to="/vpn/active-shields"
              class="flex items-center p-4 rounded-lg border border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
            >
              <ShieldCheckIcon class="h-8 w-8 text-secondary-600 dark:text-secondary-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-gray-900 dark:text-white">Active Shields</p>
                <p class="text-xs text-gray-500 dark:text-gray-400">Real-time overlay clients</p>
              </div>
            </router-link>

            <router-link
              to="/vpn/openvpn/interfaces"
              class="flex items-center p-4 rounded-lg border border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
            >
              <GlobeAltIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-gray-900 dark:text-white">OpenVPN Interfaces</p>
                <p class="text-xs text-gray-500 dark:text-gray-400">Manage interfaces</p>
              </div>
            </router-link>

            <router-link
              to="/vpn/openvpn/clients"
              class="flex items-center p-4 rounded-lg border border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
            >
              <UsersIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              <div class="ml-3">
                <p class="text-sm font-medium text-gray-900 dark:text-white">OpenVPN Clients</p>
                <p class="text-xs text-gray-500 dark:text-gray-400">Manage clients</p>
              </div>
            </router-link>
          </div>
        </div>
      </div>

      <!-- Combined Statistics -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <!-- Total Connections -->
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Connections</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ totalConnections }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <UsersIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Active VPN peer connections</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
        </div>

        <!-- Total Interfaces -->
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Interfaces</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ totalInterfaces }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">WireGuard + OpenVPN interfaces</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
        </div>

        <!-- Total Traffic -->
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Traffic</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ totalTraffic }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                  <svg class="h-7 w-7 text-secondary-600 dark:text-secondary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M3 13.125C3 12.504 3.504 12 4.125 12h2.25c.621 0 1.125.504 1.125 1.125v6.75C7.5 20.496 6.996 21 6.375 21h-2.25A1.125 1.125 0 013 19.875v-6.75zM9.75 8.625c0-.621.504-1.125 1.125-1.125h2.25c.621 0 1.125.504 1.125 1.125v11.25c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V8.625zM16.5 4.125c0-.621.504-1.125 1.125-1.125h2.25C20.496 3 21 3.504 21 4.125v15.75c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V4.125z" />
                  </svg>
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Combined data transfer</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { GlobeAltIcon, UsersIcon, ShieldCheckIcon } from '@heroicons/vue/24/outline'
import { getInterfaces } from '@/services/interfacesApi'
import { getOpenVPNInterfaces, getOpenVPNClients } from '@/services/openvpnApi'
import { VPNProtocolBadge } from '@/components/vpn'
import { apiRequest } from '@/config/api'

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
  const gb = totalBytes / (1024 * 1024 * 1024)
  return gb < 0.01 ? '0 GB' : `${gb.toFixed(2)} GB`
})

// Load stats
const loadWireGuardStats = async () => {
  try {
    // Use interfaces API for interface count
    const interfacesResponse = await getInterfaces()
    if (interfacesResponse && Array.isArray(interfacesResponse)) {
      // Filter for WireGuard interfaces (exclude OpenVPN)
      const wgInterfaces = interfacesResponse.filter(iface =>
        !iface.interface_name?.startsWith('tun') &&
        !iface.interface_name?.startsWith('tap')
      )
      wireguardStats.value.interfaces = wgInterfaces.length
    }

    // Use peers API for peer count and traffic
    const peers = await apiRequest('/api/v1/peers')
    if (Array.isArray(peers)) {
      // Filter only WireGuard peers (exclude OpenVPN clients)
      const wgPeers = peers.filter(peer => peer.peer_type !== 'openvpn_client')
      wireguardStats.value.peers = wgPeers.length

      // Calculate total traffic (RX + TX) for WireGuard peers
      wireguardStats.value.traffic = wgPeers.reduce((total, peer) => {
        const rx = peer.transfer_rx || 0
        const tx = peer.transfer_tx || 0
        return total + rx + tx
      }, 0)
    }
  } catch (error) {
    console.error('Failed to load WireGuard stats:', error)
  }
}

const loadOpenVPNStats = async () => {
  try {
    const [interfacesResponse, clientsResponse] = await Promise.all([
      getOpenVPNInterfaces(),
      getOpenVPNClients()
    ])

    // OpenVPN API returns data directly (not wrapped in {status, data})
    if (interfacesResponse && interfacesResponse.total !== undefined) {
      openvpnStats.value.interfaces = interfacesResponse.total || 0
    }

    if (clientsResponse && clientsResponse.total !== undefined) {
      openvpnStats.value.clients = clientsResponse.total || 0
    }
  } catch (error) {
    console.error('Failed to load OpenVPN stats:', error)
    // Graceful fallback - stats stay at 0
  }
}

onMounted(async () => {
  await Promise.all([
    loadWireGuardStats(),
    loadOpenVPNStats()
  ])
})
</script>
