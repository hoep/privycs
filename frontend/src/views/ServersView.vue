<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-purple-600 rounded-lg flex items-center justify-center">
                <ServerIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Server Management
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage your VPN servers and their configurations
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
              <div class="w-2 h-2 bg-green-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Enhanced Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 rounded-xl transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-blue-500 to-blue-600 text-white">
                <ServerIcon class="h-6 w-6" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                  Active Servers
                </p>
              </div>
            </div>
          </div>
          <div class="mb-4">
            <p class="text-3xl font-bold text-gray-900 dark:text-white">
              {{ servers.length }}
            </p>
          </div>
        </div>
        <!-- VPN Endpoints Card -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 rounded-xl transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-purple-500 to-purple-600 text-white">
                <SignalIcon class="h-6 w-6" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                  VPN Endpoints
                </p>
              </div>
            </div>
          </div>
          <div class="mb-4">
            <p class="text-3xl font-bold text-gray-900 dark:text-white">
              <span v-if="agentLoading && !hasAgentData" class="text-gray-400">Loading...</span>
              <span v-else-if="agentError" class="text-red-500">Error</span>
              <span v-else>{{ vpnEndpoints }}</span>
            </p>
            <!-- WireGuard/OpenVPN breakdown -->
            <div v-if="vpnBreakdown.total > 0 && !agentLoading" class="grid grid-cols-2 gap-3 mt-4">
              <!-- WireGuard -->
              <div class="flex items-center space-x-2 p-2 bg-blue-50 dark:bg-blue-900/20 rounded-lg">
                <div class="w-2 h-2 bg-blue-500 rounded-full"></div>
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-medium text-blue-700 dark:text-blue-300">WireGuard</p>
                  <p class="text-sm font-bold text-blue-900 dark:text-blue-100">{{ vpnBreakdown.wireguard }}</p>
                </div>
              </div>
              <!-- OpenVPN -->
              <div class="flex items-center space-x-2 p-2 bg-emerald-50 dark:bg-emerald-900/20 rounded-lg">
                <div class="w-2 h-2 bg-emerald-500 rounded-full"></div>
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-medium text-emerald-700 dark:text-emerald-300">OpenVPN</p>
                  <p class="text-sm font-bold text-emerald-900 dark:text-emerald-100">{{ vpnBreakdown.openvpn }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 rounded-xl transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-emerald-500 to-emerald-600 text-white">
                <GlobeAltIcon class="h-6 w-6" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                  Connected Clients
                </p>
              </div>
            </div>
          </div>
          <div class="space-y-4">
            <!-- Current Value -->
            <div>
              <p class="text-3xl font-bold text-gray-900 dark:text-white">
                <span v-if="agentLoading && !hasAgentData" class="text-gray-400">Loading...</span>
                <span v-else-if="agentError" class="text-red-500">Error</span>
                <span v-else>{{ connectedClients }}</span>
              </p>
            </div>
            
            <!-- Mini Chart Subcard -->
            <div class="p-4 bg-gray-50/50 dark:bg-gray-700/30 rounded-lg border border-gray-200/50 dark:border-gray-600/30">
              <ConnectedClientsChart :current-value="connectedClients" />
            </div>
          </div>
        </div>
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 rounded-xl transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-amber-500 to-amber-600 text-white">
                <ChartBarIcon class="h-6 w-6" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                  Total Bandwidth
                </p>
              </div>
            </div>
          </div>
          <div class="mb-4">
            <p class="text-3xl font-bold text-gray-900 dark:text-white">
              <span v-if="agentLoading && !hasAgentData" class="text-gray-400">Loading...</span>
              <span v-else-if="agentError" class="text-red-500">Error</span>
              <span v-else>{{ totalBandwidth }}</span>
            </p>
          </div>
        </div>
      </div>

      <!-- Enhanced Quick Actions -->
      <div class="mb-8">
        <h3 class="text-2xl font-bold text-gray-900 dark:text-white mb-6">Quick Actions</h3>
        <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
          <router-link
            to="/servers/add"
            class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative"
          >
            <!-- Animated background gradient -->
            <div class="absolute inset-0 bg-gradient-to-br from-blue-500/10 to-purple-600/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>
            
            <div class="relative z-10">
              <div class="flex items-center space-x-4 mb-4">
                <div class="p-3 bg-blue-100 dark:bg-blue-900/30 rounded-xl group-hover:bg-blue-200 dark:group-hover:bg-blue-800/40 transition-colors">
                  <PlusIcon class="h-6 w-6 text-blue-600 dark:text-blue-400" />
                </div>
                <div>
                  <h4 class="font-semibold text-gray-900 dark:text-white group-hover:text-blue-600 dark:group-hover:text-blue-400 transition-colors">
                    Deploy New Server
                  </h4>
                  <p class="text-sm text-gray-600 dark:text-gray-400">
                    Add a new VPN server
                  </p>
                </div>
              </div>
            </div>
          </router-link>

          <button class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative">
            <div class="absolute inset-0 bg-gradient-to-br from-purple-500/10 to-indigo-600/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>
            
            <div class="relative z-10">
              <div class="flex items-center space-x-4 mb-4">
                <div class="p-3 bg-purple-100 dark:bg-purple-900/30 rounded-xl group-hover:bg-purple-200 dark:group-hover:bg-purple-800/40 transition-colors">
                  <Cog6ToothIcon class="h-6 w-6 text-purple-600 dark:text-purple-400" />
                </div>
                <div>
                  <h4 class="font-semibold text-gray-900 dark:text-white group-hover:text-purple-600 dark:group-hover:text-purple-400 transition-colors">
                    Server Settings
                  </h4>
                  <p class="text-sm text-gray-600 dark:text-gray-400">
                    Configure servers
                  </p>
                </div>
              </div>
            </div>
          </button>

          <button class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative">
            <div class="absolute inset-0 bg-gradient-to-br from-emerald-500/10 to-teal-600/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>
            
            <div class="relative z-10">
              <div class="flex items-center space-x-4 mb-4">
                <div class="p-3 bg-emerald-100 dark:bg-emerald-900/30 rounded-xl group-hover:bg-emerald-200 dark:group-hover:bg-emerald-800/40 transition-colors">
                  <ChartBarIcon class="h-6 w-6 text-emerald-600 dark:text-emerald-400" />
                </div>
                <div>
                  <h4 class="font-semibold text-gray-900 dark:text-white group-hover:text-emerald-600 dark:group-hover:text-emerald-400 transition-colors">
                    View Analytics
                  </h4>
                  <p class="text-sm text-gray-600 dark:text-gray-400">
                    Performance metrics
                  </p>
                </div>
              </div>
            </div>
          </button>

          <button class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative">
            <div class="absolute inset-0 bg-gradient-to-br from-amber-500/10 to-orange-600/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>
            
            <div class="relative z-10">
              <div class="flex items-center space-x-4 mb-4">
                <div class="p-3 bg-amber-100 dark:bg-amber-900/30 rounded-xl group-hover:bg-amber-200 dark:group-hover:bg-amber-800/40 transition-colors">
                  <DocumentIcon class="h-6 w-6 text-amber-600 dark:text-amber-400" />
                </div>
                <div>
                  <h4 class="font-semibold text-gray-900 dark:text-white group-hover:text-amber-600 dark:group-hover:text-amber-400 transition-colors">
                    Export Logs
                  </h4>
                  <p class="text-sm text-gray-600 dark:text-gray-400">
                    Download server logs
                  </p>
                </div>
              </div>
            </div>
          </button>
        </div>
      </div>

      <!-- Active Agents/Servers List -->
      <div class="mb-8">
        <h3 class="text-2xl font-bold text-gray-900 dark:text-white mb-6">Active Agents</h3>
        <div class="bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6">
          <div v-if="servers.length === 0" class="text-center py-12">
            <ServerIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900 dark:text-white">No active agents</h3>
            <p class="mt-2 text-gray-500 dark:text-gray-400">Start by deploying your first VPN server agent.</p>
            <router-link
              to="/servers/add"
              class="mt-6 inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors"
            >
              <PlusIcon class="-ml-1 mr-2 h-5 w-5" />
              Deploy Server
            </router-link>
          </div>
          
          <div v-else class="space-y-4">
            <div
              v-for="server in servers"
              :key="server.id"
              class="group p-4 bg-gray-50/50 dark:bg-gray-700/30 rounded-xl border border-gray-200/50 dark:border-gray-600/30 hover:shadow-lg hover:bg-white dark:hover:bg-gray-700/50 transition-all duration-200"
            >
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <!-- Agent Status Indicator -->
                  <div class="relative">
                    <div 
                      :class="[
                        'w-4 h-4 rounded-full border-2 border-white dark:border-gray-800',
                        server.status === 'online' ? 'bg-emerald-500' : 'bg-red-500'
                      ]"
                    ></div>
                    <div 
                      v-if="server.status === 'online'"
                      class="absolute inset-0 w-4 h-4 rounded-full bg-emerald-500 animate-ping opacity-75"
                    ></div>
                  </div>
                  
                  <!-- Agent Info -->
                  <div class="flex-1">
                    <div class="flex items-center space-x-3">
                      <h4 class="text-lg font-semibold text-gray-900 dark:text-white">
                        {{ server.name }}
                      </h4>
                      <span 
                        :class="[
                          'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                          server.status === 'online' 
                            ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-200' 
                            : 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
                        ]"
                      >
                        {{ server.status }}
                      </span>
                    </div>
                    <p class="text-sm text-gray-600 dark:text-gray-400 mt-1">
                      Location: {{ server.location }}
                    </p>
                  </div>
                </div>
                
                <!-- Agent Metrics -->
                <div class="flex items-center space-x-6">
                  <!-- Connected Clients -->
                  <div class="text-center">
                    <div class="text-2xl font-bold text-gray-900 dark:text-white">
                      {{ connectedClients }}
                    </div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">
                      Clients
                    </div>
                  </div>
                  
                  <!-- VPN Interfaces -->
                  <div class="text-center">
                    <div class="text-2xl font-bold text-gray-900 dark:text-white">
                      {{ vpnEndpoints }}
                    </div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">
                      Interfaces
                    </div>
                  </div>
                  
                  <!-- Bandwidth -->
                  <div class="text-center">
                    <div class="text-lg font-bold text-gray-900 dark:text-white">
                      {{ totalBandwidth }}
                    </div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">
                      Bandwidth
                    </div>
                  </div>
                  
                  <!-- Action Buttons -->
                  <div class="flex space-x-2">
                    <button class="p-2 text-gray-400 hover:text-blue-600 dark:hover:text-blue-400 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-600 transition-colors">
                      <Cog6ToothIcon class="h-5 w-5" />
                    </button>
                    <button class="p-2 text-gray-400 hover:text-emerald-600 dark:hover:text-emerald-400 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-600 transition-colors">
                      <ChartBarIcon class="h-5 w-5" />
                    </button>
                  </div>
                </div>
              </div>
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
import { useAgentMetrics } from '@/composables/useAgentMetrics'
import { useRealtimeMetrics } from '@/composables/useRealtimeMetrics'
import ConnectedClientsChart from '@/components/charts/ConnectedClientsChart.vue'

// Initialize agent metrics from database for VPN data
const { 
  summary: agentSummary,
  aggregatedVpn,
  isLoading: agentLoading,
  error: agentError,
  hasData: hasAgentData
} = useAgentMetrics({
  autoRefresh: true,
  refreshInterval: 5000,
  enableAgentSummary: true,
  enableVpnAggregated: true,
  enableAgentStatus: false
})

// Keep Gateway system metrics on WebSocket for potential future use
const { 
  performanceMetrics,
  isConnected: gatewayConnected,
  connect: connectGateway
} = useRealtimeMetrics()

// Real server data from API
const servers = ref([])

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

// VPN Endpoints computed properties (using agent database data)
const vpnEndpoints = computed(() => {
  if (agentLoading.value || !hasAgentData.value) return 0
  return agentSummary.value?.total_interfaces || 0
})

const connectedClients = computed(() => {
  if (agentLoading.value || !hasAgentData.value) return 0
  return agentSummary.value?.connected_peers || 0
})

const vpnBreakdown = computed(() => {
  if (agentLoading.value || !hasAgentData.value) {
    return { total: 0, wireguard: 0, openvpn: 0 }
  }
  
  // Use actual interface breakdown from agent summary
  const wireguardCount = agentSummary.value?.wireguard_endpoints || 0
  const openvpnCount = agentSummary.value?.openvpn_endpoints || 0
  
  return {
    total: wireguardCount + openvpnCount,
    wireguard: wireguardCount,
    openvpn: openvpnCount
  }
})

// Total bandwidth computed from agent aggregated data
const totalBandwidth = computed(() => {
  if (agentLoading.value || !hasAgentData.value || !aggregatedVpn.value) {
    return '0 B/s'
  }
  
  return aggregatedVpn.value.formatted?.total_throughput || '0 B/s'
})


onMounted(() => {
  loadServersData()
  // Note: useAgentMetrics automatically starts fetching data on mount
  // Gateway WebSocket connection available but not required for VPN metrics
})
</script>

