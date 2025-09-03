<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow">
      <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div class="py-6">
          <div class="flex items-center justify-between">
            <div>
              <h1 class="text-3xl font-bold text-gray-900">Interface Dashboard</h1>
              <p class="mt-1 text-sm text-gray-500">
                Real-time monitoring of all WireGuard interfaces
              </p>
            </div>
            <div class="flex space-x-3">
              <button
                @click="refreshInterfaces"
                class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
              >
                <ArrowPathIcon class="h-5 w-5 mr-2 text-gray-400" />
                Refresh
              </button>
              <router-link
                to="/interfaces/new"
                class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700"
              >
                <PlusIcon class="h-5 w-5 mr-2" />
                New Interface
              </router-link>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Stats Overview -->
    <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 mt-8">
      <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
        <div class="overflow-hidden rounded-lg bg-white px-4 py-5 shadow">
          <dt class="truncate text-sm font-medium text-gray-500">Active Interfaces</dt>
          <dd class="mt-1 text-3xl font-semibold tracking-tight text-gray-900">
            {{ stats.activeInterfaces }}
          </dd>
        </div>
        <div class="overflow-hidden rounded-lg bg-white px-4 py-5 shadow">
          <dt class="truncate text-sm font-medium text-gray-500">Connected Peers</dt>
          <dd class="mt-1 text-3xl font-semibold tracking-tight text-gray-900">
            {{ stats.connectedPeers }}
          </dd>
        </div>
        <div class="overflow-hidden rounded-lg bg-white px-4 py-5 shadow">
          <dt class="truncate text-sm font-medium text-gray-500">Total Traffic</dt>
          <dd class="mt-1 text-3xl font-semibold tracking-tight text-gray-900">
            {{ formatBytes(stats.totalTraffic) }}
          </dd>
        </div>
        <div class="overflow-hidden rounded-lg bg-white px-4 py-5 shadow">
          <dt class="truncate text-sm font-medium text-gray-500">Uptime</dt>
          <dd class="mt-1 text-3xl font-semibold tracking-tight text-gray-900">
            {{ stats.uptime }}
          </dd>
        </div>
      </div>
    </div>

    <!-- Interfaces List -->
    <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 mt-8">
      <div class="bg-white shadow overflow-hidden rounded-lg">
        <div class="px-4 py-5 sm:px-6">
          <h3 class="text-lg leading-6 font-medium text-gray-900">
            Active Interfaces
          </h3>
        </div>
        <div class="border-t border-gray-200">
          <ul role="list" class="divide-y divide-gray-200">
            <li v-for="iface in interfaces" :key="iface.name" class="px-4 py-4 sm:px-6">
              <div class="flex items-center justify-between">
                <div class="flex items-center">
                  <div class="flex-shrink-0">
                    <div 
                      :class="[
                        iface.status === 'up' ? 'bg-green-100' : 'bg-red-100',
                        'rounded-full p-2'
                      ]"
                    >
                      <GlobeAltIcon 
                        :class="[
                          iface.status === 'up' ? 'text-green-600' : 'text-red-600',
                          'h-6 w-6'
                        ]" 
                      />
                    </div>
                  </div>
                  <div class="ml-4">
                    <div class="text-sm font-medium text-gray-900">
                      {{ iface.name }}
                    </div>
                    <div class="text-sm text-gray-500">
                      {{ iface.address }} · Port {{ iface.listenPort }}
                    </div>
                  </div>
                </div>
                <div class="flex items-center space-x-6">
                  <!-- Peer Count -->
                  <div class="text-center">
                    <p class="text-2xl font-semibold text-gray-900">
                      {{ iface.peers.length }}
                    </p>
                    <p class="text-xs text-gray-500">Peers</p>
                  </div>
                  
                  <!-- Traffic -->
                  <div class="text-center">
                    <p class="text-sm font-medium text-gray-900">
                      ↓ {{ formatBytes(iface.rxBytes) }}
                    </p>
                    <p class="text-sm font-medium text-gray-900">
                      ↑ {{ formatBytes(iface.txBytes) }}
                    </p>
                  </div>
                  
                  <!-- Status -->
                  <div>
                    <span 
                      :class="[
                        iface.status === 'up' 
                          ? 'bg-green-100 text-green-800' 
                          : 'bg-red-100 text-red-800',
                        'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium'
                      ]"
                    >
                      {{ iface.status }}
                    </span>
                  </div>
                  
                  <!-- Actions -->
                  <div class="flex items-center space-x-2">
                    <button
                      @click="viewInterfaceDetails(iface)"
                      class="text-indigo-600 hover:text-indigo-900"
                    >
                      <ChartBarIcon class="h-5 w-5" />
                    </button>
                    <button
                      @click="toggleInterface(iface)"
                      class="text-gray-400 hover:text-gray-600"
                    >
                      <PowerIcon class="h-5 w-5" />
                    </button>
                  </div>
                </div>
              </div>
              
              <!-- Peer List (Expandable) -->
              <div v-if="expandedInterface === iface.name" class="mt-4 border-t pt-4">
                <h4 class="text-sm font-medium text-gray-900 mb-2">Connected Peers</h4>
                <div class="space-y-2">
                  <div 
                    v-for="peer in iface.peers" 
                    :key="peer.publicKey"
                    class="flex items-center justify-between text-sm"
                  >
                    <div class="flex items-center">
                      <div 
                        :class="[
                          isPeerConnected(peer) ? 'bg-green-400' : 'bg-gray-400',
                          'h-2 w-2 rounded-full mr-2'
                        ]"
                      />
                      <span class="text-gray-900">{{ peer.name || peer.publicKey.slice(0, 8) + '...' }}</span>
                      <span class="text-gray-500 ml-2">{{ peer.allowedIPs.join(', ') }}</span>
                    </div>
                    <div class="flex items-center space-x-4">
                      <span class="text-gray-500">
                        Last seen: {{ formatLastHandshake(peer.lastHandshakeTime) }}
                      </span>
                      <span class="text-gray-900">
                        ↓ {{ formatBytes(peer.rxBytes) }} ↑ {{ formatBytes(peer.txBytes) }}
                      </span>
                    </div>
                  </div>
                </div>
              </div>
              
              <button
                @click="toggleExpanded(iface.name)"
                class="mt-2 text-sm text-indigo-600 hover:text-indigo-500"
              >
                {{ expandedInterface === iface.name ? 'Hide' : 'Show' }} peers
              </button>
            </li>
          </ul>
        </div>
      </div>
    </div>

    <!-- Alerts Section -->
    <div v-if="alerts.length > 0" class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 mt-8">
      <div class="bg-red-50 border border-red-200 rounded-lg p-4">
        <div class="flex">
          <div class="flex-shrink-0">
            <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
          </div>
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">Alerts</h3>
            <div class="mt-2 text-sm text-red-700">
              <ul role="list" class="list-disc pl-5 space-y-1">
                <li v-for="alert in alerts" :key="alert.id">
                  {{ alert.message }}
                </li>
              </ul>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { 
  ArrowPathIcon, 
  PlusIcon, 
  GlobeAltIcon, 
  ChartBarIcon,
  PowerIcon,
  ExclamationTriangleIcon 
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'

const router = useRouter()
const toast = useToast()

// State
const interfaces = ref([])
const stats = ref({
  activeInterfaces: 0,
  connectedPeers: 0,
  totalTraffic: 0,
  uptime: '0d 0h'
})
const expandedInterface = ref(null)
const alerts = ref([])
const refreshInterval = ref(null)

// Load interfaces
const loadInterfaces = async () => {
  try {
    // In production, this would call the backend API
    // For now, using mock data
    const response = await fetch('/api/v1/interfaces/status')
    if (response.ok) {
      const data = await response.json()
      interfaces.value = data.interfaces
      updateStats()
      checkAlerts()
    }
  } catch (error) {
    // Use fallback mock data for development
    interfaces.value = [
      {
        name: 'wg0',
        address: '10.0.0.1/24',
        listenPort: 51820,
        status: 'up',
        rxBytes: 1234567890,
        txBytes: 987654321,
        peers: [
          {
            publicKey: 'peer1PublicKey12345678',
            name: 'Office Router',
            allowedIPs: ['10.0.0.2/32'],
            endpoint: '203.0.113.1:51820',
            lastHandshakeTime: Date.now() - 30000,
            rxBytes: 234567890,
            txBytes: 123456789
          },
          {
            publicKey: 'peer2PublicKey87654321',
            name: 'John\'s Laptop',
            allowedIPs: ['10.0.0.3/32'],
            endpoint: '203.0.113.2:51820',
            lastHandshakeTime: Date.now() - 120000,
            rxBytes: 34567890,
            txBytes: 23456789
          }
        ]
      },
      {
        name: 'wg1',
        address: '10.1.0.1/24',
        listenPort: 51821,
        status: 'up',
        rxBytes: 2345678901,
        txBytes: 1876543210,
        peers: [
          {
            publicKey: 'peer3PublicKey11111111',
            name: 'Remote Server',
            allowedIPs: ['10.1.0.2/32'],
            endpoint: '198.51.100.1:51821',
            lastHandshakeTime: Date.now() - 5000,
            rxBytes: 345678901,
            txBytes: 234567890
          }
        ]
      }
    ]
    updateStats()
    checkAlerts()
  }
}

// Update statistics
const updateStats = () => {
  const activeCount = interfaces.value.filter(i => i.status === 'up').length
  const peerCount = interfaces.value.reduce((sum, i) => sum + i.peers.length, 0)
  const totalBytes = interfaces.value.reduce((sum, i) => sum + i.rxBytes + i.txBytes, 0)
  
  stats.value = {
    activeInterfaces: activeCount,
    connectedPeers: peerCount,
    totalTraffic: totalBytes,
    uptime: calculateUptime()
  }
}

// Check for alerts
const checkAlerts = () => {
  const newAlerts = []
  
  interfaces.value.forEach(iface => {
    iface.peers.forEach(peer => {
      const lastHandshake = Date.now() - peer.lastHandshakeTime
      if (lastHandshake > 300000) { // 5 minutes
        newAlerts.push({
          id: `${iface.name}-${peer.publicKey}`,
          message: `Peer "${peer.name || peer.publicKey.slice(0, 8)}" on ${iface.name} has been disconnected for ${formatDuration(lastHandshake)}`
        })
      }
    })
  })
  
  alerts.value = newAlerts
}

// Format bytes
const formatBytes = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// Format last handshake time
const formatLastHandshake = (timestamp) => {
  const diff = Date.now() - timestamp
  if (diff < 60000) return 'just now'
  if (diff < 3600000) return Math.floor(diff / 60000) + 'm ago'
  if (diff < 86400000) return Math.floor(diff / 3600000) + 'h ago'
  return Math.floor(diff / 86400000) + 'd ago'
}

// Format duration
const formatDuration = (ms) => {
  const seconds = Math.floor(ms / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)
  
  if (days > 0) return `${days}d ${hours % 24}h`
  if (hours > 0) return `${hours}h ${minutes % 60}m`
  if (minutes > 0) return `${minutes}m ${seconds % 60}s`
  return `${seconds}s`
}

// Calculate uptime
const calculateUptime = () => {
  // In production, this would get actual uptime from the backend
  const uptime = Date.now() - (Date.now() - 86400000 * 2.5) // Mock 2.5 days
  return formatDuration(uptime)
}

// Check if peer is connected
const isPeerConnected = (peer) => {
  const lastHandshake = Date.now() - peer.lastHandshakeTime
  return lastHandshake < 180000 // Consider connected if handshake within 3 minutes
}

// Toggle interface expanded state
const toggleExpanded = (name) => {
  expandedInterface.value = expandedInterface.value === name ? null : name
}

// View interface details
const viewInterfaceDetails = (iface) => {
  router.push(`/interfaces/${iface.name}`)
}

// Toggle interface status
const toggleInterface = async (iface) => {
  try {
    const newStatus = iface.status === 'up' ? 'down' : 'up'
    // In production, call backend API
    // await fetch(`/api/v1/interfaces/${iface.name}/status`, {
    //   method: 'POST',
    //   headers: { 'Content-Type': 'application/json' },
    //   body: JSON.stringify({ status: newStatus })
    // })
    
    iface.status = newStatus
    toast.success(`Interface ${iface.name} is now ${newStatus}`)
    updateStats()
  } catch (error) {
    toast.error('Failed to toggle interface status')
  }
}

// Refresh interfaces
const refreshInterfaces = () => {
  loadInterfaces()
  toast.success('Dashboard refreshed')
}

// Set up auto-refresh
onMounted(() => {
  loadInterfaces()
  // Refresh every 10 seconds
  refreshInterval.value = setInterval(loadInterfaces, 10000)
})

// Clean up
onUnmounted(() => {
  if (refreshInterval.value) {
    clearInterval(refreshInterval.value)
  }
})
</script>