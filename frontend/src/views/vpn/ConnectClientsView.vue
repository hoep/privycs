<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header (matches UnifiedConnectionsView pattern) -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <LinkIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Connect Clients
                </h1>
                <p class="text-sm text-text-secondary">
                  Zero-touch VPN clients enrolled via Privycs Connect
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="refreshData"
              :disabled="loading"
              class="inline-flex items-center gap-2 rounded-lg bg-surface border border-border px-4 py-2 text-sm font-medium text-text hover:bg-surface-hover transition-colors"
            >
              <ArrowPathIcon :class="['h-4 w-4', loading && 'animate-spin']" />
              Refresh
            </button>
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Connect Clients Tab (includes its own stats cards) -->
      <ConnectClientsTab
        :peers="connectPeers"
        :interfaces="interfaces"
        :loading="loading"
        :gateway-url="gatewayUrl"
        :geo-data-cache="geoDataCache"
        :geolocation-available="geolocationAvailable"
      />
    </div>

    <!-- Geolocation Tooltip -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ArrowPathIcon, LinkIcon } from '@heroicons/vue/24/outline'
import ConnectClientsTab from '@/components/peers/ConnectClientsTab.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import { useGeolocation } from '@/composables/useGeolocation'
import { apiRequest } from '@/config/api'

const loading = ref(false)
const peers = ref([])
const interfaces = ref([])
const tokenCount = ref(0)
const gatewayUrl = ref('')

const { geolocationAvailable, checkGeolocationStatus, batchLookupIPs } = useGeolocation()
const geoDataCache = ref(new Map())
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

const connectPeers = computed(() =>
  peers.value.filter(p => p.peer_type === 'connect_client')
)

const stats = computed(() => {
  const total = connectPeers.value.length
  const connected = connectPeers.value.filter(p => p.is_connected).length
  return { total, connected, disconnected: total - connected }
})

async function loadData() {
  loading.value = true
  try {
    const [peersRes, ifRes, tokensRes] = await Promise.allSettled([
      apiRequest('/api/v1/peers?peer_type=connect_client'),
      apiRequest('/api/v1/interfaces'),
      apiRequest('/api/v1/connect/enrollment-tokens'),
    ])

    if (peersRes.status === 'fulfilled') {
      const data = peersRes.value
      peers.value = Array.isArray(data) ? data : (data.peers || data.data || [])
    }
    if (ifRes.status === 'fulfilled') {
      const data = ifRes.value
      interfaces.value = Array.isArray(data) ? data : (data.interfaces || data.data || [])
    }
    if (tokensRes.status === 'fulfilled') {
      const data = tokensRes.value
      const tokens = Array.isArray(data) ? data : (data.tokens || [])
      tokenCount.value = tokens.length
    }

    // Load geolocation for all endpoints
    await loadGeoData()
  } catch (e) {
    console.error('Failed to load connect clients:', e)
  } finally {
    loading.value = false
  }
}

async function loadGeoData() {
  if (!geolocationAvailable.value) return
  const endpoints = connectPeers.value
    .filter(p => p.endpoint)
    .map(p => {
      let ip = p.endpoint
      const lastColon = ip.lastIndexOf(':')
      if (lastColon !== -1) ip = ip.substring(0, lastColon)
      return ip
    })
    .filter(ip => ip && !geoDataCache.value.has(ip))

  if (endpoints.length > 0) {
    const results = await batchLookupIPs(endpoints)
    if (results) {
      for (const [ip, data] of results.entries()) {
        geoDataCache.value.set(ip, data)
      }
    }
  }
}

async function refreshData() {
  await loadData()
}

// Load gateway URL from config
async function loadConfig() {
  try {
    const data = await apiRequest('/api/v1/config/privycs')
    if (data?.frontend?.api_base_url) {
      gatewayUrl.value = data.frontend.api_base_url
    }
  } catch (e) { /* ignore */ }
}

onMounted(async () => {
  await checkGeolocationStatus()
  await loadConfig()
  await loadData()
})
</script>
