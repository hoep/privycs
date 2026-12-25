<template>
  <div class="bg-surface rounded-xl shadow-sm border border-border overflow-hidden" ref="containerRef">
    <!-- Card Header with Title and Legend -->
    <div v-if="title" class="p-6 border-b border-border">
      <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4">
        <div>
          <h3 class="text-lg font-semibold text-text">{{ title }}</h3>
          <p v-if="subtitle" class="mt-1 text-sm text-text-secondary">{{ subtitle }}</p>
        </div>
        <!-- Legend — provider interface entry only; health legend lives bottom-centered on the map -->
        <div v-if="providerNodes.length > 0" class="flex flex-wrap gap-3">
          <div class="flex items-center gap-2 px-2.5 py-1 rounded-md bg-surface-tertiary">
            <span class="w-3 h-3 rounded-full flex-shrink-0 bg-info-500"></span>
            <span class="text-xs font-medium text-text">Provider Interface</span>
          </div>
        </div>
      </div>

    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center p-6" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-warning-600"></div>
        <p class="mt-4 text-sm text-text-secondary">Loading exit points...</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="flex items-center justify-center p-6" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <svg class="mx-auto h-12 w-12 text-error-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
        </svg>
        <p class="mt-4 text-sm text-text-secondary">{{ error }}</p>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else-if="exitPoints.length === 0" class="flex items-center justify-center p-6" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <GlobeAltIcon class="mx-auto h-12 w-12 text-text-tertiary" />
        <p class="mt-4 text-sm font-medium text-text">No exit points with location data</p>
        <p class="mt-1 text-sm text-text-secondary">Add exit points with country codes to see them on the map</p>
      </div>
    </div>

    <!-- Chart -->
    <div v-show="!loading && !error && exitPoints.length > 0" style="position:relative">
      <div ref="chartRef" class="w-full max-w-full p-4 overflow-hidden" style="height: 70vh; min-height: 500px;"></div>
      <!-- Health legend — bottom-centered over the map, same baseline as UnifiedGeoGraph hud -->
      <div class="ovl-health-legend">
        <span class="ovl-hl-item" :style="{ color: statusColors.healthy }"><span class="ovl-hl-sw"></span>Healthy</span>
        <span class="ovl-hl-sep"></span>
        <span class="ovl-hl-item" :style="{ color: statusColors.degraded }"><span class="ovl-hl-sw"></span>Degraded</span>
        <span class="ovl-hl-sep"></span>
        <span class="ovl-hl-item" :style="{ color: statusColors.inactive }"><span class="ovl-hl-sw"></span>Offline</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import * as echarts from 'echarts'
import { GlobeAltIcon } from '@heroicons/vue/24/outline'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'
import { apiRequest } from '@/config/api'
import { useChartTheme } from '@/composables/useChartTheme'

// Use chart theme for dynamic semantic colors
const { semanticColors, themeColors } = useChartTheme()

// Country code to approximate coordinates mapping
const countryCoordinates = {
  US: [-95.7, 37.1],
  GB: [-1.5, 53.0],
  DE: [10.4, 51.2],
  FR: [2.2, 46.2],
  NL: [5.3, 52.1],
  CH: [8.2, 46.8],
  SE: [15.0, 62.0],
  NO: [8.5, 61.0],
  CA: [-106.3, 56.1],
  AU: [133.8, -25.3],
  JP: [138.3, 36.2],
  SG: [103.8, 1.4],
  HK: [114.2, 22.3],
  BR: [-51.9, -14.2],
  MX: [-102.6, 23.6],
  IN: [78.9, 20.6],
  KR: [127.8, 35.9],
  ES: [-3.7, 40.5],
  IT: [12.6, 41.9],
  PL: [19.1, 51.9],
  AT: [14.6, 47.5],
  BE: [4.5, 50.5],
  FI: [25.7, 61.9],
  DK: [9.5, 56.3],
  IE: [-8.2, 53.4],
  PT: [-8.2, 39.4],
  CZ: [15.5, 49.8],
  RO: [25.0, 46.0],
  UA: [31.2, 48.4],
  RU: [105.3, 61.5],
  ZA: [22.9, -30.6],
  NZ: [174.9, -40.9],
  TW: [121.0, 23.7],
  AE: [54.4, 23.4],
  IL: [34.9, 31.0],
  TR: [35.2, 39.0]
}

// Status colors
const statusColors = computed(() => ({
  healthy: semanticColors.value?.success || '#10b981',
  degraded: semanticColors.value?.warning || '#f59e0b',
  unhealthy: semanticColors.value?.error || '#ef4444',
  inactive: '#6b7280'
}))

const props = defineProps({
  title: {
    type: String,
    default: tr('Overlay Exit Points')
  },
  subtitle: {
    type: String,
    default: tr('Geographic distribution of OpenVPN overlay exits')
  },
  // When non-null the component renders from this list instead of self-fetching.
  // Each item is an OpenVPN exit object from the parent's filtered/sorted list
  // with at least: id, exit_name, is_active, health_status, server_hostname,
  // server_ip, country_code, latitude?, longitude?, provider_name, provider_id,
  // port, latency_ms
  exits: {
    type: Array,
    default: null
  }
})

const emit = defineEmits(['exit-click'])

const containerRef = ref(null)
const chartRef = ref(null)
const loading = ref(true)
const error = ref(null)
const exitPoints = ref([])
const providers = ref([])
const providerNodes = ref([]) // Provider interfaces with geolocation for map nodes

// Provider interface color - using info/blue accent
const providerInterfaceColor = computed(() => semanticColors.value?.info || '#3b82f6') // Blue

let chart = null
let resizeObserver = null
let intersectionObserver = null

const isDarkMode = ref(false)

const updateDarkMode = () => {
  isDarkMode.value = document.documentElement.classList.contains('dark')
}

// Get exit point color based on status
const getExitColor = (exit, opacity = 'DD') => {
  if (!exit.is_active) {
    return statusColors.value.inactive + opacity
  }
  if (exit.health_status === 'healthy') {
    return statusColors.value.healthy + opacity
  }
  if (exit.health_status === 'degraded') {
    return statusColors.value.degraded + opacity
  }
  if (exit.health_status === 'unhealthy' || exit.health_status === 'unreachable') {
    return statusColors.value.unhealthy + opacity
  }
  return statusColors.value.inactive + opacity
}

// Get latency color based on value
const getLatencyColor = (latencyMs) => {
  if (!latencyMs || latencyMs <= 0) return statusColors.value.inactive
  if (latencyMs < 50) return statusColors.value.healthy
  if (latencyMs < 100) return '#eab308' // yellow
  if (latencyMs < 200) return statusColors.value.degraded
  return statusColors.value.unhealthy
}

// ---------------------------------------------------------------------------
// Prop-driven path: render directly from the parent's filtered exits list
// ---------------------------------------------------------------------------
const fetchFromPropExits = async (exitList) => {
  try {
    loading.value = true
    error.value = null

    if (!exitList || exitList.length === 0) {
      exitPoints.value = []
      providerNodes.value = []
      loading.value = false
      return
    }

    // ------------------------------------------------------------------
    // Step A: Resolve provider hub locations by loading providers and
    // agents so hubs appear at the AGENT public IP, not an exit IP.
    // The exits carry provider_id; providers carry agent_id.
    // This mirrors what the self-fetch path already does.
    // ------------------------------------------------------------------
    const isIPAddress = (str) => str && /^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(str)

    // Collect unique provider IDs from the exit list
    const uniqueProviderIds = new Set(exitList.map(e => e.provider_id).filter(Boolean))

    // Load providers to get agent_id for each provider_id
    let providerAgentMap = new Map() // provider_id -> agent_id
    let providerNameMap = new Map()  // provider_id -> provider name
    let providerExitCount = new Map() // provider_id -> exit count
    try {
      const providersResponse = await openvpnOverlayApi.getProviders()
      const allProviders = providersResponse.providers || []
      allProviders.forEach(p => {
        if (uniqueProviderIds.has(p.id)) {
          providerAgentMap.set(p.id, p.agent_id)
          providerNameMap.set(p.id, p.name)
        }
      })
    } catch (e) {
      console.warn('[OverlayExitPointsGeoGraph] fetchFromPropExits: failed to load providers:', e)
    }

    // Count exits per provider
    exitList.forEach(exit => {
      if (exit.provider_id) {
        providerExitCount.set(exit.provider_id, (providerExitCount.get(exit.provider_id) || 0) + 1)
      }
    })

    // Load agents to get public IP for each agent_id referenced above
    const agentMap = new Map() // agent_id -> { ip, hostname }
    try {
      const agentsResponse = await apiRequest('/api/v1/admin/agents')
      const agentsList = agentsResponse.agents || []
      agentsList.forEach(agent => {
        const ip = agent.public_ipv4 || agent.public_ip || agent.agent_public_ip
        if (ip) agentMap.set(agent.agent_id, { ip, hostname: agent.agent_hostname || agent.hostname })
      })
    } catch (e) {
      console.warn('[OverlayExitPointsGeoGraph] fetchFromPropExits: failed to load agents:', e)
    }

    // ------------------------------------------------------------------
    // Step B: Collect all IPs (exit server IPs + agent public IPs) for
    // a single batch geolocation call.
    // ------------------------------------------------------------------
    const allIPsToLookup = []
    const exitsByIP = new Map()

    exitList.forEach(exit => {
      let ip = exit.server_ip
      if (!ip && isIPAddress(exit.server_hostname)) ip = exit.server_hostname
      if (!ip) ip = exit.endpoint_ip

      if (ip && ip !== '127.0.0.1' && !ip.startsWith('10.') && !ip.startsWith('192.168.')) {
        allIPsToLookup.push(ip)
        if (!exitsByIP.has(ip)) exitsByIP.set(ip, [])
        exitsByIP.get(ip).push(exit)
      }
    })

    // Collect agent IPs for provider hubs
    const providerAgentIPs = new Map() // provider_id -> agent public IP
    providerAgentMap.forEach((agentId, providerId) => {
      const agentInfo = agentMap.get(agentId)
      if (agentInfo?.ip) {
        providerAgentIPs.set(providerId, agentInfo.ip)
        allIPsToLookup.push(agentInfo.ip)
      }
    })

    // ------------------------------------------------------------------
    // Step C: Single batch geolocation call
    // ------------------------------------------------------------------
    const geoByIP = new Map()
    if (allIPsToLookup.length > 0) {
      try {
        const geoResponse = await apiRequest('/api/v1/geolocation/batch-lookup', {
          method: 'POST',
          data: { ips: [...new Set(allIPsToLookup)] }
        })
        if (geoResponse.success && geoResponse.results) {
          Object.entries(geoResponse.results).forEach(([ip, geoData]) => {
            if (geoData.latitude && geoData.longitude) {
              geoByIP.set(ip, geoData)
            }
          })
        }
      } catch (e) {
        console.warn('[OverlayExitPointsGeoGraph] Geolocation failed for prop exits:', e)
      }
    }

    // Apply coordinates to exit objects
    exitsByIP.forEach((exitsAtIP, ip) => {
      const geoData = geoByIP.get(ip)
      if (geoData) {
        exitsAtIP.forEach(exit => {
          exit.latitude = geoData.latitude
          exit.longitude = geoData.longitude
          exit.city = geoData.city || exit.city
          exit.geo_country = geoData.country
          exit.geo_country_code = geoData.country_code
          exit.geo_organization = geoData.organization
          exit._geolocated = true
        })
      }
    })

    // Apply coordinates (IP-geolocated first, country fallback second)
    exitPoints.value = exitList.filter(exit => {
      if (exit._geolocated && exit.latitude && exit.longitude) return true
      const cc = exit.country_code?.toUpperCase()
      if (cc && countryCoordinates[cc]) {
        const coords = countryCoordinates[cc]
        exit.latitude = coords[1]
        exit.longitude = coords[0]
        exit._fallbackGeo = true
        return true
      }
      return false
    })

    // ------------------------------------------------------------------
    // Step D: Build provider hub nodes at the agent public IP location.
    // ------------------------------------------------------------------
    const hubNodes = []
    providerAgentIPs.forEach((agentIP, providerId) => {
      const geoData = geoByIP.get(agentIP)
      if (geoData) {
        hubNodes.push({
          id: providerId,
          name: providerNameMap.get(providerId) || tr('Provider {0}', [providerId]),
          type: 'provider_interface',
          agent_id: providerAgentMap.get(providerId),
          agent_ip: agentIP,
          exitCount: providerExitCount.get(providerId) || 0,
          latitude: geoData.latitude,
          longitude: geoData.longitude,
          city: geoData.city,
          country: geoData.country,
          country_code: geoData.country_code
        })
      }
    })
    providerNodes.value = hubNodes

    if (exitPoints.value.length > 0 || providerNodes.value.length > 0) renderChart()
  } catch (e) {
    console.error('[OverlayExitPointsGeoGraph] fetchFromPropExits failed:', e)
    error.value = tr('Failed to load exit points')
  } finally {
    loading.value = false
  }
}

const fetchExitPoints = async () => {
  // If the parent passed a filtered list, use that instead of self-fetching
  if (props.exits !== null) {
    return fetchFromPropExits(props.exits)
  }

  try {
    loading.value = true
    error.value = null


    // Load all providers
    const providersResponse = await openvpnOverlayApi.getProviders()
    const providersList = providersResponse.providers || []

    // Load agents to get public IPs for provider interface geolocation
    let agentMap = new Map() // agent_id -> { ip, hostname, ... }
    try {
      const agentsResponse = await apiRequest('/api/v1/admin/agents')
      const agentsList = agentsResponse.agents || []
      agentsList.forEach(agent => {
        const ip = agent.public_ipv4 || agent.public_ip || agent.agent_public_ip
        agentMap.set(agent.agent_id, {
          ip: ip,
          hostname: agent.agent_hostname || agent.hostname
        })
      })
    } catch (err) {
      console.error('[OverlayExitPointsGeoGraph] Failed to load agents for geolocation:', err)
    }

    // Load all exits and track provider exit counts
    const allExits = []
    const providerExitCounts = new Map()

    for (const provider of providersList) {
      try {
        const exitsResponse = await openvpnOverlayApi.getExits(provider.id)
        const exits = (exitsResponse.exits || []).map(exit => ({
          ...exit,
          provider_name: provider.name,
          provider_id: provider.id
        }))
        allExits.push(...exits)
        providerExitCounts.set(provider.id, exits.length)
      } catch (err) {
        console.error(`Failed to load exits for provider ${provider.id}:`, err)
        providerExitCounts.set(provider.id, 0)
      }
    }

    // Store providers with exit counts for display
    providers.value = providersList.map(p => ({
      id: p.id,
      name: p.name,
      agent_id: p.agent_id,
      exitCount: providerExitCounts.get(p.id) || 0
    })).filter(p => p.exitCount > 0)

    // Get provider interface IPs for geolocation
    const providerIPs = []
    const providersByIP = new Map()

    providers.value.forEach(provider => {
      const agentInfo = agentMap.get(provider.agent_id)
      if (agentInfo && agentInfo.ip && agentInfo.ip !== '127.0.0.1') {
        providerIPs.push(agentInfo.ip)
        if (!providersByIP.has(agentInfo.ip)) {
          providersByIP.set(agentInfo.ip, [])
        }
        providersByIP.get(agentInfo.ip).push({
          ...provider,
          agent_hostname: agentInfo.hostname,
          agent_ip: agentInfo.ip
        })
      } else {
        console.warn('[OverlayExitPointsGeoGraph] No valid IP for provider:', provider.name, 'agent_id:', provider.agent_id, 'agentInfo:', agentInfo)
      }
    })


    // Batch geolocation lookup for provider interfaces
    if (providerIPs.length > 0) {
      try {
        const geoResponse = await apiRequest('/api/v1/geolocation/batch-lookup', {
          method: 'POST',
          data: { ips: providerIPs }
        })
        if (geoResponse.success && geoResponse.results) {
          const nodes = []
          Object.entries(geoResponse.results).forEach(([ip, geoData]) => {
            const providersAtIP = providersByIP.get(ip)
            if (providersAtIP && geoData.latitude && geoData.longitude) {
              providersAtIP.forEach(provider => {
                nodes.push({
                  id: provider.id,
                  name: provider.name,
                  type: 'provider_interface',
                  agent_id: provider.agent_id,
                  agent_hostname: provider.agent_hostname,
                  agent_ip: provider.agent_ip,
                  exitCount: provider.exitCount,
                  latitude: geoData.latitude,
                  longitude: geoData.longitude,
                  city: geoData.city,
                  country: geoData.country,
                  country_code: geoData.country_code
                })
              })
            } else {
              console.warn('[OverlayExitPointsGeoGraph] No geo coords for IP:', ip, 'geoData:', geoData)
            }
          })
          providerNodes.value = nodes
        } else {
          console.warn('[OverlayExitPointsGeoGraph] Geolocation response not successful or no results:', geoResponse)
        }
      } catch (err) {
        console.error('[OverlayExitPointsGeoGraph] Failed to geolocate provider interfaces:', err)
      }
    } else {
      console.warn('[OverlayExitPointsGeoGraph] No provider IPs to geolocate')
    }

    // Collect exit point IPs for geolocation
    // Note: server_hostname often contains the IP address (not a hostname), so we check that too
    const exitIPs = []
    const exitsByIP = new Map()

    // Helper to check if a string looks like an IP address
    const isIPAddress = (str) => {
      if (!str) return false
      return /^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(str)
    }

    allExits.forEach(exit => {
      // Try server_ip first, then check if server_hostname is actually an IP
      let ip = exit.server_ip
      if (!ip && isIPAddress(exit.server_hostname)) {
        ip = exit.server_hostname
      }
      if (!ip) {
        ip = exit.endpoint_ip
      }

      if (ip && ip !== '127.0.0.1' && !ip.startsWith('10.') && !ip.startsWith('192.168.')) {
        exitIPs.push(ip)
        if (!exitsByIP.has(ip)) {
          exitsByIP.set(ip, [])
        }
        exitsByIP.get(ip).push(exit)
      }
    })


    // Batch geolocation lookup for exit points (like WireGuard implementation)
    if (exitIPs.length > 0) {
      try {
        const geoResponse = await apiRequest('/api/v1/geolocation/batch-lookup', {
          method: 'POST',
          data: { ips: [...new Set(exitIPs)] } // Deduplicate IPs
        })

        if (geoResponse.success && geoResponse.results) {
          // Assign geo coordinates to exits based on their server IP
          Object.entries(geoResponse.results).forEach(([ip, geoData]) => {
            const exitsAtIP = exitsByIP.get(ip)
            if (exitsAtIP && geoData.latitude && geoData.longitude) {
              exitsAtIP.forEach(exit => {
                exit.latitude = geoData.latitude
                exit.longitude = geoData.longitude
                exit.city = geoData.city || exit.city
                exit.geo_country = geoData.country
                exit.geo_country_code = geoData.country_code
                exit.geo_organization = geoData.organization
                exit._geolocated = true // Mark as geolocated via IP
              })
            }
          })
        }
      } catch (err) {
        console.error('[OverlayExitPointsGeoGraph] Failed to geolocate exit points:', err)
      }
    }

    // Filter exits: prefer IP-geolocated, fall back to country center only if no IP geo available
    exitPoints.value = allExits.filter(exit => {
      // If geolocated via IP, include it
      if (exit._geolocated && exit.latitude && exit.longitude) {
        return true
      }
      // Fall back to country code center only if IP geolocation failed
      const cc = exit.country_code?.toUpperCase()
      if (cc && countryCoordinates[cc]) {
        const coords = countryCoordinates[cc]
        exit.latitude = coords[1]
        exit.longitude = coords[0]
        exit._fallbackGeo = true // Mark as fallback
        return true
      }
      return false
    })


    if (exitPoints.value.length > 0 || providerNodes.value.length > 0) {
      renderChart()
    }
  } catch (err) {
    console.error('Failed to fetch exit points:', err)
    error.value = tr('Failed to load exit points')
  } finally {
    loading.value = false
  }
}

const renderChart = async () => {
  if (!chartRef.value || (exitPoints.value.length === 0 && providerNodes.value.length === 0)) return

  updateDarkMode()

  // Load world map from public folder (same as PeersGeoGraph.vue)
  if (!echarts.getMap('world')) {
    try {
      const response = await fetch('/world.json')
      if (!response.ok) {
        throw new Error(tr('Failed to fetch world map: {0}', [response.status]))
      }
      const worldJson = await response.json()
      echarts.registerMap('world', worldJson)
    } catch (err) {
      console.error('[OverlayExitPointsGeoGraph] Failed to load world map:', err)
      error.value = tr('Failed to load world map data')
      return
    }
  }

  if (chart) {
    chart.dispose()
  }

  chart = echarts.init(chartRef.value, isDarkMode.value ? 'dark' : null)

  // Calculate bounding box for intelligent zoom (include both exits and provider interfaces)
  let minLon = Infinity, maxLon = -Infinity
  let minLat = Infinity, maxLat = -Infinity

  exitPoints.value.forEach(exit => {
    minLon = Math.min(minLon, exit.longitude)
    maxLon = Math.max(maxLon, exit.longitude)
    minLat = Math.min(minLat, exit.latitude)
    maxLat = Math.max(maxLat, exit.latitude)
  })

  // Include provider interface nodes in bounding box
  providerNodes.value.forEach(node => {
    minLon = Math.min(minLon, node.longitude)
    maxLon = Math.max(maxLon, node.longitude)
    minLat = Math.min(minLat, node.latitude)
    maxLat = Math.max(maxLat, node.latitude)
  })

  // Handle edge case where no valid coordinates found
  if (minLon === Infinity || maxLon === -Infinity) {
    minLon = -180
    maxLon = 180
    minLat = -60
    maxLat = 80
  }

  // Add padding to bounding box (30% on each side)
  const lonPadding = (maxLon - minLon) * 0.3 || 30
  const latPadding = (maxLat - minLat) * 0.3 || 20

  const paddedMinLon = Math.max(-180, minLon - lonPadding)
  const paddedMaxLon = Math.min(180, maxLon + lonPadding)
  const paddedMinLat = Math.max(-85, minLat - latPadding)
  const paddedMaxLat = Math.min(85, maxLat + latPadding)

  const centerLon = (paddedMinLon + paddedMaxLon) / 2
  const centerLat = (paddedMinLat + paddedMaxLat) / 2
  const lonRange = paddedMaxLon - paddedMinLon
  const latRange = paddedMaxLat - paddedMinLat

  // Calculate zoom level based on the range
  let zoom = 1
  if (lonRange > 0 && latRange > 0) {
    const maxRange = Math.max(lonRange, latRange * 2)
    const calculatedZoom = 360 / maxRange
    zoom = Math.max(1, Math.min(12, calculatedZoom * 1.5))
  }

  // Group exit points by location
  const exitsByLocation = new Map()
  exitPoints.value.forEach(exit => {
    const locationKey = `${exit.longitude.toFixed(6)},${exit.latitude.toFixed(6)}`
    if (!exitsByLocation.has(locationKey)) {
      exitsByLocation.set(locationKey, {
        longitude: exit.longitude,
        latitude: exit.latitude,
        exits: []
      })
    }
    exitsByLocation.get(locationKey).exits.push(exit)
  })

  // Create scatter data from grouped locations
  const scatterData = []
  exitsByLocation.forEach((location) => {
    const exits = location.exits
    const exitCount = exits.length
    const primaryExit = exits[0]

    scatterData.push({
      name: exitCount > 1 ? tr('{0} Exit Points', [exitCount]) : primaryExit.exit_name,
      value: [location.longitude, location.latitude, exitCount],
      exits: exits,
      exit: primaryExit
    })
  })

  // Create scatter data for provider interface nodes (from agent IP geolocation)
  const providerScatterData = providerNodes.value.map(node => ({
    name: node.name,
    value: [node.longitude, node.latitude],
    type: 'provider_interface',
    provider: node
  }))

  // Build connection lines from provider interfaces to their active exit points.
  // Use 1px provider-hue lines at low opacity (consistent with UnifiedGeoGraph).
  const connectionLines = []
  const providerHue = providerInterfaceColor.value || '#3b82f6'
  providerNodes.value.forEach(providerNode => {
    // Include all exits (active and inactive) so every marker has a line
    const providerExits = exitPoints.value.filter(exit =>
      exit.provider_id === providerNode.id
    )

    providerExits.forEach(exit => {
      if (exit.latitude && exit.longitude) {
        connectionLines.push({
          coords: [
            [providerNode.longitude, providerNode.latitude],
            [exit.longitude, exit.latitude]
          ],
          lineStyle: {
            color: providerHue,
            width: 1,
            curveness: 0.2,
            opacity: 0.2
          }
        })
      }
    })
  })

  const option = {
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      confine: true,
      formatter: (params) => {
        // Check dark mode dynamically at render time
        const dark = document.documentElement.classList.contains('dark')
        const bgColor = dark ? 'rgba(17, 24, 39, 0.98)' : 'rgba(255, 255, 255, 0.98)'
        const borderColor = dark ? 'rgba(75, 85, 99, 0.8)' : 'rgba(229, 231, 235, 0.8)'
        const textColor = dark ? '#F9FAFB' : '#111827'
        const secondaryText = dark ? '#9CA3AF' : '#6B7280'
        const dividerColor = dark ? 'rgba(75, 85, 99, 0.5)' : 'rgba(229, 231, 235, 0.8)'
        const cardBg = dark ? 'rgba(31, 41, 55, 0.6)' : 'rgba(249, 250, 251, 0.8)'

        // SVG Icons
        const mapPinIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z"/></svg>`
        const globeIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>`
        const serverIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2m-2-4h.01M17 16h.01"/></svg>`
        const clockIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>`

        // Check if this is a provider interface node
        if (params.data.type === 'provider_interface' && params.data.provider) {
          const p = params.data.provider
          const interfaceColor = providerInterfaceColor.value || '#3b82f6'
          return `<div style="padding: 12px; min-width: 240px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 8px; color: ${textColor}; border-bottom: 1px solid ${dividerColor}; padding-bottom: 8px; display: flex; align-items: center; gap: 6px;">
              ${serverIcon}
              <span>${p.name}</span>
            </div>
            <div style="margin-bottom: 6px;">
              <span style="display: inline-block; padding: 3px 8px; background: ${dark ? 'rgba(59, 130, 246, 0.2)' : 'rgba(59, 130, 246, 0.1)'}; color: ${interfaceColor}; border-radius: 4px; font-size: 11px; font-weight: 500;">
                ${tr('PROVIDER INTERFACE')}
              </span>
            </div>
            <div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 4px; display: flex; align-items: center; gap: 4px;">
              ${globeIcon}
              <span>${p.city || ''} ${p.country || ''} ${p.country_code ? '(' + p.country_code + ')' : ''}</span>
            </div>
            <div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 4px;">
              <span style="font-weight: 500;">${tr('Agent:')}</span> ${p.agent_id || tr('Unknown')}
            </div>
            <div style="font-size: 10px; color: ${secondaryText}; font-family: monospace; margin-bottom: 4px;">
              ${tr('IP:')} ${p.agent_ip || 'N/A'}
            </div>
            <div style="margin-top: 8px; padding: 6px; background: ${cardBg}; border-radius: 4px; border-left: 3px solid ${interfaceColor};">
              <span style="color: ${interfaceColor}; font-size: 12px; font-weight: 600;">
                ${tr('{0} Exit Point{1} configured', [p.exitCount, p.exitCount !== 1 ? 's' : ''])}
              </span>
            </div>
          </div>`
        }

        // Check if this is a grouped location
        if (params.data.exits && params.data.exits.length > 0) {
          const exits = params.data.exits
          const exitCount = exits.length
          const firstExit = exits[0]

          let html = `<div style="padding: 12px; max-width: 340px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 10px; padding-bottom: 8px; border-bottom: 1px solid ${dividerColor}; color: ${textColor}; display: flex; align-items: center; gap: 6px;">
              ${mapPinIcon}
              <span>${tr('{0} Exit Point{1} at this Location', [exitCount, exitCount > 1 ? 's' : ''])}</span>
            </div>`

          // Show location info from first exit (prefer IP-geolocated data)
          if (firstExit._geolocated || firstExit.city || firstExit.country_code) {
            const city = firstExit.city || ''
            const country = firstExit.geo_country || firstExit.country_code || ''
            const org = firstExit.geo_organization || ''
            html += `<div style="margin-bottom: 10px; padding: 8px; background: ${cardBg}; border-radius: 6px;">
              <div style="font-size: 12px; color: ${textColor}; font-weight: 500; margin-bottom: 4px; display: flex; align-items: center; gap: 6px;">
                ${globeIcon}
                <span>${city}${city && country ? ', ' : ''}${country}</span>
              </div>
              ${org ? `<div style="font-size: 10px; color: ${secondaryText}; margin-top: 2px;">${org}</div>` : ''}
              ${firstExit._geolocated ? `<div style="font-size: 9px; color: ${secondaryText}; margin-top: 2px; opacity: 0.7;">${tr('IP-based location')}</div>` : ''}
            </div>`
          }

          // List all exits (max 5, then show "+X more")
          html += `<div style="margin-top: 10px; max-height: 300px; overflow-y: auto;">`
          const displayExits = exits.slice(0, 5)
          displayExits.forEach((exit) => {
            // Get status color
            let statusColor, statusText
            if (!exit.is_active) {
              statusColor = statusColors.value.inactive
              statusText = tr('Inactive')
            } else if (exit.health_status === 'healthy') {
              statusColor = statusColors.value.healthy
              statusText = tr('Healthy')
            } else if (exit.health_status === 'degraded') {
              statusColor = statusColors.value.degraded
              statusText = tr('Degraded')
            } else {
              statusColor = statusColors.value.unhealthy
              statusText = tr('Unhealthy')
            }

            html += `<div style="margin-bottom: 8px; padding: 10px; background: ${cardBg}; border-radius: 6px; border-left: 3px solid ${statusColor};">
              <div style="font-weight: 600; font-size: 13px; color: ${textColor}; margin-bottom: 4px; display: flex; align-items: center; gap: 6px;">
                <span style="color: ${statusColor}; font-size: 10px;">●</span>
                <span>${exit.exit_name}</span>
              </div>
              <div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 2px;">
                <span style="display: inline-block; padding: 2px 6px; background: ${dark ? 'rgba(75, 85, 99, 0.4)' : 'rgba(229, 231, 235, 0.6)'}; border-radius: 3px; margin-right: 4px; font-weight: 500;">
                  ${exit.provider_name || tr('Unknown')}
                </span>
                <span style="color: ${statusColor}; font-weight: 500;">${statusText}</span>
              </div>
              <div style="font-size: 10px; color: ${secondaryText}; font-family: monospace; display: flex; align-items: center; gap: 4px;">
                ${serverIcon}
                <span>${exit.server_hostname || exit.server_ip || 'N/A'}:${exit.port || '1194'}</span>
              </div>`

            // Add latency if available
            if (exit.is_active && exit.latency_ms != null && exit.latency_ms > 0) {
              const latencyColor = getLatencyColor(exit.latency_ms)
              html += `<div style="font-size: 10px; color: ${secondaryText}; margin-top: 4px; display: flex; align-items: center; gap: 4px;">
                ${clockIcon}
                <span>${tr('Latency:')} <span style="font-weight: 600; color: ${latencyColor};">${exit.latency_ms} ms</span></span>
              </div>`
            }

            html += `</div>`
          })

          if (exits.length > 5) {
            html += `<div style="text-align: center; font-size: 11px; color: ${secondaryText}; padding: 8px;">
              ${tr('+{0} more exit point{1}', [exits.length - 5, exits.length - 5 > 1 ? 's' : ''])}
            </div>`
          }

          html += `</div></div>`
          return html
        }

        // Single exit (fallback)
        if (params.data && params.data.exit) {
          const exit = params.data.exit

          // Get status
          let statusColor, statusText
          if (!exit.is_active) {
            statusColor = statusColors.value.inactive
            statusText = tr('Inactive')
          } else if (exit.health_status === 'healthy') {
            statusColor = statusColors.value.healthy
            statusText = tr('Healthy')
          } else if (exit.health_status === 'degraded') {
            statusColor = statusColors.value.degraded
            statusText = tr('Degraded')
          } else {
            statusColor = statusColors.value.unhealthy
            statusText = tr('Unhealthy')
          }

          let html = `<div style="padding: 12px; min-width: 220px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 8px; color: ${textColor}; border-bottom: 1px solid ${dividerColor}; padding-bottom: 6px;">
              ${exit.exit_name}
            </div>
            <div style="margin-bottom: 6px;">
              <span style="display: inline-block; padding: 3px 8px; background: ${dark ? 'rgba(249, 115, 22, 0.2)' : 'rgba(249, 115, 22, 0.1)'}; color: ${dark ? '#fdba74' : '#ea580c'}; border-radius: 4px; font-size: 11px; font-weight: 500;">
                ${tr('OpenVPN EXIT')}
              </span>
            </div>
            <div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 4px; display: flex; align-items: center; gap: 4px;">
              ${globeIcon}
              <span>${exit.city || ''}${exit.city && (exit.geo_country || exit.country_code) ? ', ' : ''}${exit.geo_country || exit.country_code || ''}</span>
            </div>
            ${exit.geo_organization ? `<div style="font-size: 10px; color: ${secondaryText}; margin-bottom: 4px;">${exit.geo_organization}</div>` : ''}
            <div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 4px; font-family: monospace; display: flex; align-items: center; gap: 4px;">
              ${serverIcon}
              <span>${exit.server_hostname || exit.server_ip || 'N/A'}:${exit.port || '1194'}</span>
            </div>`

          // Provider
          if (exit.provider_name) {
            html += `<div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 4px;">
              ${tr('Provider:')} <span style="font-weight: 500; color: ${textColor};">${exit.provider_name}</span>
            </div>`
          }

          // Status
          html += `<div style="margin-top: 8px; padding: 6px; background: ${cardBg}; border-radius: 4px; border-left: 3px solid ${statusColor};">
            <span style="color: ${statusColor}; font-size: 12px; font-weight: 600;">
              ● ${statusText}
            </span>
          </div>`

          // Latency
          if (exit.is_active && exit.latency_ms != null && exit.latency_ms > 0) {
            const latencyColor = getLatencyColor(exit.latency_ms)
            html += `<div style="font-size: 11px; color: ${secondaryText}; margin-top: 6px; display: flex; align-items: center; gap: 6px;">
              ${clockIcon}
              <span>${tr('Latency:')} <span style="font-weight: 600; color: ${latencyColor};">${exit.latency_ms} ms</span></span>
            </div>`
          }

          html += `</div>`
          return html
        }

        return params.name
      },
      backgroundColor: 'transparent',
      borderWidth: 0,
      padding: 0
    },
    geo: {
      map: 'world',
      roam: true,
      zoom: zoom,
      center: [centerLon, centerLat],
      itemStyle: {
        areaColor: isDarkMode.value ? '#4B5563' : '#F3F4F6',
        borderColor: isDarkMode.value ? '#6B7280' : '#D1D5DB'
      },
      emphasis: {
        itemStyle: {
          areaColor: isDarkMode.value ? '#6B7280' : '#E5E7EB'
        },
        label: {
          show: false
        }
      },
      label: {
        show: false
      },
      silent: false
    },
    series: [
      {
        type: 'scatter',
        coordinateSystem: 'geo',
        data: scatterData,
        symbolSize: (val, params) => {
          // Size based on number of exits at location
          if (params.data.exits && params.data.exits.length > 0) {
            const exitCount = params.data.exits.length
            const activeCount = params.data.exits.filter(e => e.is_active).length
            const baseSize = activeCount > 0 ? 14 : 8
            const additionalSize = Math.min(exitCount * 3, 26)
            return baseSize + additionalSize
          }
          const exit = params.data.exit
          return exit && exit.is_active ? 14 : 8
        },
        itemStyle: {
          color: (params) => {
            // Grouped exits
            if (params.data.exits && params.data.exits.length > 0) {
              const exits = params.data.exits
              const activeExits = exits.filter(e => e.is_active)

              // All inactive
              if (activeExits.length === 0) {
                return statusColors.value.inactive + 'DD'
              }

              // Use first active exit's color
              return getExitColor(activeExits[0], 'DD')
            }

            // Single exit
            return getExitColor(params.data.exit, 'DD')
          },
          // Health-color ring — same color source as fill but full-opacity
          // border so the ring reads clearly at a glance.
          borderColor: (params) => {
            if (params.data.exits && params.data.exits.length > 0) {
              const exits = params.data.exits
              const activeExits = exits.filter(e => e.is_active)
              if (activeExits.length === 0) return statusColors.value.inactive
              return getExitColor(activeExits[0], 'FF').slice(0, 7)
            }
            const exit = params.data.exit
            if (!exit) return statusColors.value.inactive
            return getExitColor(exit, 'FF').slice(0, 7)
          },
          borderWidth: 4,
          shadowBlur: 8,
          shadowColor: (params) => {
            if (params.data.exits && params.data.exits.length > 0) {
              const exits = params.data.exits
              const activeExits = exits.filter(e => e.is_active)
              if (activeExits.length === 0) {
                return statusColors.value.inactive + '40'
              }
              return getExitColor(activeExits[0], '40')
            }
            return getExitColor(params.data.exit, '40')
          }
        },
        emphasis: {
          itemStyle: {
            borderWidth: 5,
            shadowBlur: 16
          },
          scale: 1.3
        }
      },
      // Provider Interface nodes (from agent IP geolocation)
      {
        name: tr('Provider Interfaces'),
        type: 'scatter',
        coordinateSystem: 'geo',
        data: providerScatterData,
        symbol: 'circle', // Filled circle for provider interfaces
        symbolSize: 18,
        itemStyle: {
          color: providerInterfaceColor.value + 'DD',
          borderColor: providerInterfaceColor.value,
          borderWidth: 2,
          shadowBlur: 10,
          shadowColor: providerInterfaceColor.value + '60'
        },
        emphasis: {
          itemStyle: {
            shadowBlur: 20,
            borderWidth: 3
          },
          scale: 1.4
        },
        zlevel: 10 // Render above exit points
      },
      // Connection lines from provider interfaces to exit points
      // 1px provider-hue, 0.2 opacity at rest (consistent with UnifiedGeoGraph)
      {
        name: tr('Connections'),
        type: 'lines',
        coordinateSystem: 'geo',
        data: connectionLines,
        effect: { show: false },
        lineStyle: { opacity: 0.2 },
        zlevel: 5 // Render below nodes but above map
      }
    ]
  }

  chart.setOption(option)

  // Handle clicks
  chart.on('click', (params) => {
    if (params.data) {
      if (params.data.exits && params.data.exits.length === 1) {
        emit('exit-click', params.data.exits[0])
      } else if (params.data.exit) {
        emit('exit-click', params.data.exit)
      }
    }
  })
}

const handleResize = () => {
  if (chart) {
    chart.resize()
  }
}

// Force chart resize with multiple attempts (fixes tab switch visibility bug)
const forceChartResize = () => {
  if (!chart || !chartRef.value) return

  // Get the actual container dimensions
  const container = chartRef.value
  const rect = container.getBoundingClientRect()


  // Only resize if container has valid dimensions
  if (rect.width > 0 && rect.height > 0) {
    chart.resize({
      width: rect.width,
      height: rect.height
    })
  }
}

// Re-render whenever the parent's filtered list changes
watch(() => props.exits, (newExits) => {
  if (newExits !== null) fetchFromPropExits(newExits)
}, { deep: true })

onMounted(() => {
  fetchExitPoints()

  resizeObserver = new ResizeObserver(() => {
    // Debounce resize calls
    if (chart && chartRef.value) {
      const rect = chartRef.value.getBoundingClientRect()
      if (rect.width > 0 && rect.height > 0) {
        chart.resize()
      }
    }
  })
  if (containerRef.value) {
    resizeObserver.observe(containerRef.value)
  }
  // Also observe the chart container directly
  if (chartRef.value) {
    resizeObserver.observe(chartRef.value)
  }

  // IntersectionObserver to detect when component becomes visible (e.g., tab switch)
  // This fixes the chart size bug when switching away from and back to this tab
  intersectionObserver = new IntersectionObserver((entries) => {
    entries.forEach((entry) => {
      if (entry.isIntersecting && chart) {
        // Multiple resize attempts with progressive delays to handle various rendering timings
        // This is necessary because the tab container may not have final dimensions immediately
        setTimeout(forceChartResize, 50)
        setTimeout(forceChartResize, 150)
        setTimeout(forceChartResize, 300)
        setTimeout(forceChartResize, 500)
      }
    })
  }, { threshold: 0.01 }) // Lower threshold to detect sooner

  if (containerRef.value) {
    intersectionObserver.observe(containerRef.value)
  }
  // Also observe the chart ref for better detection
  if (chartRef.value) {
    intersectionObserver.observe(chartRef.value)
  }

  // Watch for dark mode changes
  const observer = new MutationObserver(updateDarkMode)
  observer.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['class']
  })
})

onUnmounted(() => {
  if (chart) {
    chart.dispose()
  }
  if (resizeObserver && containerRef.value) {
    resizeObserver.unobserve(containerRef.value)
  }
  if (intersectionObserver && containerRef.value) {
    intersectionObserver.unobserve(containerRef.value)
  }
})
</script>

<style scoped>
/* Bottom-centered health legend overlay — sits at the same vertical level as
   the UnifiedGeoGraph "PROJ · GEO · ECHARTS" hud label. */
.ovl-health-legend {
  position: absolute;
  left: 50%;
  bottom: 14px;
  transform: translateX(-50%);
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-family: var(--mono, ui-monospace, monospace);
  font-size: 11px;
  letter-spacing: .06em;
  color: var(--fg-4, #9ca3af);
  z-index: 2;
  pointer-events: none;
  white-space: nowrap;
}
.ovl-hl-item { display: inline-flex; align-items: center; gap: 5px; }
.ovl-hl-sw {
  display: inline-block;
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: currentColor;
  box-shadow: 0 0 6px currentColor;
  flex-shrink: 0;
}
.ovl-hl-sep {
  display: inline-block;
  width: 1px;
  height: 12px;
  background: var(--line, rgba(150,150,150,.3));
  flex-shrink: 0;
}
</style>
