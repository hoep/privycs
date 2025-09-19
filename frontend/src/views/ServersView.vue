<template>
  <div class="page-container">
    <div class="page-header">
      <h1 class="page-title">Server Management</h1>
      <p class="page-subtitle">Manage your VPN servers and their configurations</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Server Stats -->
      <div class="lg:col-span-3 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <div class="stat-card">
          <div class="stat-icon bg-primary-100 text-primary-600">
            <ServerIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ servers.length }}</div>
            <div class="stat-label">Active Servers</div>
          </div>
        </div>
        <!-- VPN Endpoints Card (2nd position) -->
        <div class="stat-card">
          <div class="stat-icon bg-purple-100 text-purple-600">
            <SignalIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ vpnEndpoints }}</div>
            <div class="stat-label">VPN Endpoints</div>
            <!-- WireGuard/OpenVPN breakdown -->
            <div v-if="vpnBreakdown.total > 0" class="flex items-center space-x-3 mt-2">
              <div class="flex items-center space-x-1">
                <div class="w-2 h-2 bg-blue-500 rounded-full"></div>
                <span class="text-xs text-text-secondary">WG: {{ vpnBreakdown.wireguard }}</span>
              </div>
              <div class="flex items-center space-x-1">
                <div class="w-2 h-2 bg-green-500 rounded-full"></div>
                <span class="text-xs text-text-secondary">OpenVPN: {{ vpnBreakdown.openvpn }}</span>
              </div>
            </div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-secondary-100 text-secondary-600">
            <GlobeAltIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ connectedClients }}</div>
            <div class="stat-label">Connected Clients</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-warning-100 text-warning-600">
            <ChartBarIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ totalBandwidth }}</div>
            <div class="stat-label">Total Bandwidth</div>
          </div>
        </div>
      </div>

      <!-- Servers List -->
      <div class="lg:col-span-2">
        <div class="card">
          <div class="card-header">
            <h2 class="card-title">Servers</h2>
            <button class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4 mr-2" />
              Add Server
            </button>
          </div>
          <div class="card-content">
            <div class="space-y-4">
              <div
                v-for="server in servers"
                :key="server.id"
                class="server-item"
              >
                <div class="flex items-center">
                  <div class="server-status" :class="server.status === 'online' ? 'online' : 'offline'"></div>
                  <div class="ml-3">
                    <h3 class="text-sm font-medium text-text">{{ server.name }}</h3>
                    <p class="text-xs text-text-muted">{{ server.location }}</p>
                  </div>
                </div>
                <div class="flex items-center space-x-2">
                  <span class="badge" :class="server.status === 'online' ? 'badge-success' : 'badge-warning'">
                    {{ server.status }}
                  </span>
                  <span class="text-sm text-text-muted">{{ server.clients }} clients</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Quick Actions -->
      <div class="lg:col-span-1">
        <div class="card">
          <div class="card-header">
            <h2 class="card-title">Quick Actions</h2>
          </div>
          <div class="card-content">
            <div class="space-y-3">
              <button class="action-button">
                <PlusIcon class="h-5 w-5" />
                <span>Deploy New Server</span>
              </button>
              <button class="action-button">
                <Cog6ToothIcon class="h-5 w-5" />
                <span>Server Settings</span>
              </button>
              <button class="action-button">
                <ChartBarIcon class="h-5 w-5" />
                <span>View Analytics</span>
              </button>
              <button class="action-button">
                <DocumentIcon class="h-5 w-5" />
                <span>Export Logs</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import {
  ServerIcon,
  GlobeAltIcon,
  ChartBarIcon,
  PlusIcon,
  Cog6ToothIcon,
  DocumentIcon,
  SignalIcon
} from '@heroicons/vue/24/outline'
import { useRealtimeMetrics } from '@/composables/useRealtimeMetrics'

// Initialize real-time metrics via WebSocket (same as Dashboard)
const { 
  performanceMetrics,
  vpnMetrics, // VPN data from WebSocket
  isConnected,
  connect
} = useRealtimeMetrics()

// Real server data from API
const servers = ref([])
const totalBandwidth = ref('0 B')

// Load real server data from API
const loadServersData = async () => {
  try {
    const response = await fetch('/api/servers')
    if (!response.ok) {
      throw new Error('Failed to fetch servers data')
    }
    
    const data = await response.json()
    servers.value = data.map((server: any) => ({
      id: server.id,
      name: server.id, // Use id as name since name field doesn't exist
      location: server.location,
      status: server.authenticated ? 'online' : 'offline',
      clients: 0 // Will be loaded from VPN metrics
    }))
    
    
  } catch (error) {
    console.error('Failed to load servers data:', error)
    // Keep empty arrays if API fails - no fake data fallback
  }
}

// VPN Endpoints computed properties (from Dashboard logic)
const vpnEndpoints = computed(() => {
  const agentVpnInterfaces = vpnMetrics.value?.vpn_interfaces || vpnMetrics.value?.interfaces || []
  return agentVpnInterfaces.length
})

const connectedClients = computed(() => {
  // Use Dashboard logic: try performance metrics first, then VPN metrics
  const connected = performanceMetrics.value?.vpn?.connections || vpnMetrics.value?.connected_peers || 0
  return connected
})

const vpnBreakdown = computed(() => {
  const agentVpnInterfaces = vpnMetrics.value?.vpn_interfaces || vpnMetrics.value?.interfaces || []
  
  if (agentVpnInterfaces && Array.isArray(agentVpnInterfaces) && agentVpnInterfaces.length > 0) {
    return {
      total: agentVpnInterfaces.length,
      wireguard: agentVpnInterfaces.filter(i => i.name?.startsWith('wg')).length,
      openvpn: agentVpnInterfaces.filter(i => i.name?.startsWith('tun')).length
    }
  }
  
  return { total: 0, wireguard: 0, openvpn: 0 }
})

// Auto-refresh when VPN metrics change (reactive updates)
watch(vpnMetrics, (newMetrics) => {
  if (newMetrics) {
    // Auto-update total bandwidth when VPN metrics change
    const interfaces = newMetrics?.vpn_interfaces || newMetrics?.interfaces || []
    if (interfaces.length > 0) {
      // Calculate total bandwidth from active interfaces
      const totalThroughput = interfaces.reduce((total, iface) => {
        const rx = iface.throughput?.rx || 0
        const tx = iface.throughput?.tx || 0
        return total + rx + tx
      }, 0)
      
      // Format bandwidth display
      if (totalThroughput > 0) {
        totalBandwidth.value = formatBandwidth(totalThroughput)
      }
    }
  }
}, { deep: true })

// Format bandwidth helper
const formatBandwidth = (bytesPerSecond) => {
  if (bytesPerSecond >= 1024 * 1024 * 1024) {
    return `${(bytesPerSecond / (1024 * 1024 * 1024)).toFixed(1)} GB/s`
  } else if (bytesPerSecond >= 1024 * 1024) {
    return `${(bytesPerSecond / (1024 * 1024)).toFixed(1)} MB/s`
  } else if (bytesPerSecond >= 1024) {
    return `${(bytesPerSecond / 1024).toFixed(1)} KB/s`
  } else {
    return `${bytesPerSecond.toFixed(0)} B/s`
  }
}

onMounted(() => {
  loadServersData()
  // Connect to WebSocket for real-time VPN metrics (same as Dashboard)
  connect()
})
</script>

<style scoped>
.server-item {
  @apply flex items-center justify-between p-3 rounded-lg border border-border hover:bg-surface-secondary transition-colors;
}

.server-status {
  @apply w-2 h-2 rounded-full;
}

.server-status.online {
  @apply bg-green-500;
}

.server-status.offline {
  @apply bg-red-500;
}

.action-button {
  @apply w-full flex items-center space-x-3 px-3 py-2 text-left text-sm text-text-secondary hover:text-text hover:bg-surface-secondary rounded-md transition-colors;
}
</style>