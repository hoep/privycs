<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn"
              class="text-gray-400 hover:text-gray-600 dark:hover:text-gray-300"
            >
              <ArrowLeftIcon class="h-6 w-6" />
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-indigo-600 to-purple-600 rounded-lg flex items-center justify-center">
                <ShieldCheckIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Active Shields
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Real-time overlay client connections
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
              <div class="w-2 h-2 bg-green-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
            <!-- View Toggle -->
            <div class="flex items-center space-x-1 bg-gray-100 dark:bg-gray-800 rounded-lg p-1">
              <button
                @click="viewMode = 'both'"
                :class="[
                  'px-3 py-1.5 rounded-md text-sm font-medium transition-colors',
                  viewMode === 'both'
                    ? 'bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm'
                    : 'text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white'
                ]"
              >
                Both
              </button>
              <button
                @click="viewMode = 'map'"
                :class="[
                  'px-3 py-1.5 rounded-md text-sm font-medium transition-colors',
                  viewMode === 'map'
                    ? 'bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm'
                    : 'text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white'
                ]"
              >
                Map
              </button>
              <button
                @click="viewMode = 'list'"
                :class="[
                  'px-3 py-1.5 rounded-md text-sm font-medium transition-colors',
                  viewMode === 'list'
                    ? 'bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm'
                    : 'text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white'
                ]"
              >
                List
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Stats Cards -->
    <div class="max-w-7xl mx-auto px-6 py-6">
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-gray-500 dark:text-gray-400">Active Shields</p>
              <p class="text-2xl font-bold text-gray-900 dark:text-white mt-1">
                {{ connections.length }}
              </p>
            </div>
            <div class="p-3 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
              <ShieldCheckIcon class="h-6 w-6 text-blue-600 dark:text-blue-400" />
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-gray-500 dark:text-gray-400">Avg Latency</p>
              <p class="text-2xl font-bold text-gray-900 dark:text-white mt-1">
                {{ avgLatency.toFixed(1) }}ms
              </p>
            </div>
            <div class="p-3 bg-green-100 dark:bg-green-900/30 rounded-lg">
              <BoltIcon class="h-6 w-6 text-green-600 dark:text-green-400" />
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-gray-500 dark:text-gray-400">Exit Points</p>
              <p class="text-2xl font-bold text-gray-900 dark:text-white mt-1">
                {{ uniqueExitPoints }}
              </p>
            </div>
            <div class="p-3 bg-purple-100 dark:bg-purple-900/30 rounded-lg">
              <GlobeAltIcon class="h-6 w-6 text-purple-600 dark:text-purple-400" />
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-gray-500 dark:text-gray-400">Geo Routing</p>
              <p class="text-2xl font-bold text-gray-900 dark:text-white mt-1">
                {{ geoRoutingPercent }}%
              </p>
            </div>
            <div class="p-3 bg-orange-100 dark:bg-orange-900/30 rounded-lg">
              <MapPinIcon class="h-6 w-6 text-orange-600 dark:text-orange-400" />
            </div>
          </div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="relative">
        <!-- Loading State -->
        <div v-if="loading" class="flex items-center justify-center h-96 bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700">
          <div class="text-center">
            <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 dark:border-blue-400 mx-auto mb-4"></div>
            <p class="text-sm text-gray-500 dark:text-gray-400">Loading shields...</p>
          </div>
        </div>

        <!-- Error State -->
        <div v-else-if="error" class="flex items-center justify-center h-96 bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700">
          <div class="text-center">
            <ExclamationTriangleIcon class="h-12 w-12 text-red-500 mx-auto mb-4" />
            <p class="text-sm text-gray-900 dark:text-white font-medium mb-2">Failed to load shields</p>
            <p class="text-xs text-gray-500 dark:text-gray-400 mb-4">{{ error }}</p>
            <button
              @click="loadShields"
              class="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors"
            >
              Retry
            </button>
          </div>
        </div>

        <!-- Content Views -->
        <div v-else>
          <!-- Both View (Split) -->
          <div v-if="viewMode === 'both'" class="grid grid-cols-1 lg:grid-cols-5 gap-6">
            <div class="lg:col-span-3 h-[600px]">
              <ShieldMap
                :connections="connections"
                :selected-connection="selectedConnection"
                @connection-click="handleConnectionClick"
              />
            </div>
            <div class="lg:col-span-2 h-[600px]">
              <ShieldList
                :connections="connections"
                :selected-connection="selectedConnection"
                @connection-click="handleConnectionClick"
                @change-exit="handleChangeExit"
                @manage-routing="handleManageRouting"
                @view-details="handleViewDetails"
              />
            </div>
          </div>

          <!-- Map Only View -->
          <div v-else-if="viewMode === 'map'" class="h-[700px]">
            <ShieldMap
              :connections="connections"
              :selected-connection="selectedConnection"
              @connection-click="handleConnectionClick"
            />
          </div>

          <!-- List Only View -->
          <div v-else class="h-[700px]">
            <ShieldList
              :connections="connections"
              :selected-connection="selectedConnection"
              @connection-click="handleConnectionClick"
              @change-exit="handleChangeExit"
              @manage-routing="handleManageRouting"
              @view-details="handleViewDetails"
            />
          </div>
        </div>
      </div>
    </div>

    <!-- Change Exit Point Modal -->
    <ChangeExitModal
      :open="showChangeExitModal"
      :connection="selectedConnectionForModal"
      @close="showChangeExitModal = false"
      @confirm="handleConfirmExitChange"
    />

    <!-- Peer Routing Config Modal -->
    <PeerRoutingConfig
      v-if="showRoutingModal && selectedConnectionForModal"
      :peer-id="selectedConnectionForModal.peer_id"
      :peer-name="selectedConnectionForModal.peer_name"
      :current-policy="selectedConnectionForModal.routing_policy"
      @close="showRoutingModal = false"
      @updated="handleRoutingUpdated"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import {
  ArrowLeftIcon,
  ShieldCheckIcon,
  GlobeAltIcon,
  MapPinIcon,
  BoltIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import ShieldMap from '@/components/shields/ShieldMap.vue'
import ShieldList from '@/components/shields/ShieldList.vue'
import ChangeExitModal from '@/components/shields/ChangeExitModal.vue'
import PeerRoutingConfig from '@/components/overlay/PeerRoutingConfig.vue'
import { getActiveShields } from '@/services/shieldApi'
import { useWebSocket } from '@/composables/useWebSocket'

// View mode
const viewMode = ref('both')

// Data
const loading = ref(true)
const error = ref(null)
const connections = ref([])
const selectedConnection = ref(null)

// Modal states
const showChangeExitModal = ref(false)
const showRoutingModal = ref(false)
const selectedConnectionForModal = ref(null)

// WebSocket for real-time updates
const { on: subscribe, connect: connectWS } = useWebSocket()

// Computed stats
const avgLatency = computed(() => {
  if (connections.value.length === 0) return 0
  const sum = connections.value.reduce((acc, conn) => acc + (conn.latency_ms || 0), 0)
  return sum / connections.value.length
})

const uniqueExitPoints = computed(() => {
  const exitPoints = new Set(connections.value.map(conn => conn.exit_peer_name).filter(Boolean))
  return exitPoints.size
})

const geoRoutingPercent = computed(() => {
  if (connections.value.length === 0) return 0
  const geoCount = connections.value.filter(conn => conn.routing_policy === 'geo').length
  return Math.round((geoCount / connections.value.length) * 100)
})

// Load shields from API
async function loadShields() {
  loading.value = true
  error.value = null

  try {
    const response = await getActiveShields()
    connections.value = response.shields || []
  } catch (err) {
    console.error('Failed to load shields:', err)
    error.value = err.message || 'Unknown error occurred'
  } finally {
    loading.value = false
  }
}

// Handle WebSocket shield updates
function handleShieldUpdate(data) {
  console.log('Received shield update:', data)

  if (data.type === 'overlay_shield_update' && data.data) {
    const { connections: newConnections } = data.data

    if (Array.isArray(newConnections)) {
      // Update existing connections or add new ones
      newConnections.forEach(newConn => {
        const existingIndex = connections.value.findIndex(
          conn => conn.peer_public_key === newConn.peer_public_key
        )

        if (existingIndex >= 0) {
          // Update existing
          connections.value[existingIndex] = {
            ...connections.value[existingIndex],
            ...newConn
          }
        } else {
          // Add new
          connections.value.push(newConn)
        }
      })
    }
  }
}

// Connection interaction handlers
function handleConnectionClick(connection) {
  selectedConnection.value = connection
}

function handleChangeExit(connection) {
  selectedConnectionForModal.value = connection
  showChangeExitModal.value = true
}

function handleManageRouting(connection) {
  selectedConnectionForModal.value = connection
  showRoutingModal.value = true
}

function handleViewDetails(connection) {
  // TODO: Implement details modal
  console.log('View details for:', connection)
}

// Handle change exit confirmation
async function handleConfirmExitChange({ connection, newExitPoint }) {
  console.log('Changing exit point for peer:', connection.peer_id, 'to:', newExitPoint)

  // Close modal
  showChangeExitModal.value = false

  // Reload shields to reflect changes
  await loadShields()
}

// Handle routing policy update
function handleRoutingUpdated() {
  showRoutingModal.value = false
  // Reload shields to reflect changes
  loadShields()
}

// Lifecycle
onMounted(async () => {
  await loadShields()

  // Subscribe to WebSocket updates (on() returns unsubscribe function)
  const unsubscribeShields = subscribe('overlay_shield_update', handleShieldUpdate)

  // Connect WebSocket if not already connected
  connectWS()

  // Periodic refresh as fallback
  const refreshInterval = setInterval(() => {
    loadShields()
  }, 60000) // Refresh every 60 seconds

  onBeforeUnmount(() => {
    clearInterval(refreshInterval)
    // Call the unsubscribe function returned by on()
    if (unsubscribeShields) {
      unsubscribeShields()
    }
  })
})
</script>
