<template>
  <div class="bg-surface rounded-xl shadow-sm border border-border" ref="containerRef" style="min-height: 70vh;">
    <!-- Card Header with Title and Legend -->
    <div v-if="title" class="p-6 border-b border-border">
      <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4">
        <div>
          <h3 class="text-lg font-semibold text-text">{{ title }}</h3>
          <p v-if="subtitle" class="mt-1 text-sm text-text-secondary">{{ subtitle }}</p>
        </div>
        <!-- Legend: Healthy=Green, Unhealthy=Yellow, Inactive=Red -->
        <div class="flex flex-wrap gap-3">
          <div class="flex items-center gap-2 px-2.5 py-1 rounded-md bg-surface-tertiary">
            <span class="w-3 h-3 rounded-full flex-shrink-0" :style="{ backgroundColor: statusColors.healthy }"></span>
            <span class="text-xs font-medium text-text">Healthy</span>
          </div>
          <div class="flex items-center gap-2 px-2.5 py-1 rounded-md bg-surface-tertiary">
            <span class="w-3 h-3 rounded-full flex-shrink-0" :style="{ backgroundColor: statusColors.unhealthy }"></span>
            <span class="text-xs font-medium text-text">Unhealthy</span>
          </div>
          <div class="flex items-center gap-2 px-2.5 py-1 rounded-md bg-surface-tertiary">
            <span class="w-3 h-3 rounded-full flex-shrink-0" :style="{ backgroundColor: statusColors.inactive }"></span>
            <span class="text-xs font-medium text-text">Inactive</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center p-6" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        <p class="mt-4 text-sm text-text-secondary">Loading geo-location data...</p>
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

    <!-- Chart -->
    <div v-show="!loading && !error" ref="chartRef" class="w-full p-4" style="height: 70vh; min-height: 500px;"></div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import * as echarts from 'echarts'
import { apiRequest } from '@/config/api'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'
import { useChartTheme } from '@/composables/useChartTheme'

const { themeColors, semanticColors } = useChartTheme()

const props = defineProps({
  mode: {
    type: String,
    default: 'exits',
    validator: (value) => ['exits', 'connections'].includes(value)
  },
  protocol: {
    type: String,
    default: 'all',
    validator: (value) => ['all', 'wireguard', 'openvpn'].includes(value)
  },
  healthStatus: {
    type: String,
    default: null,
    validator: (value) => [null, 'healthy', 'unhealthy'].includes(value)
  },
  title: { type: String, default: '' },
  subtitle: { type: String, default: '' },
  searchTerm: { type: String, default: '' }
})

const emit = defineEmits(['exit-click', 'interface-click'])

// Country code to coordinates mapping
const countryCoordinates = {
  US: [-95.7, 37.1], GB: [-1.5, 53.0], DE: [10.4, 51.2], FR: [2.2, 46.2],
  NL: [5.3, 52.1], CH: [8.2, 46.8], SE: [15.0, 62.0], NO: [8.5, 61.0],
  CA: [-106.3, 56.1], AU: [133.8, -25.3], JP: [138.3, 36.2], SG: [103.8, 1.4],
  HK: [114.2, 22.3], BR: [-51.9, -14.2], MX: [-102.6, 23.6], IN: [78.9, 20.6],
  KR: [127.8, 35.9], ES: [-3.7, 40.5], IT: [12.6, 41.9], PL: [19.1, 51.9],
  AT: [14.6, 47.5], BE: [4.5, 50.5], FI: [25.7, 61.9], DK: [9.5, 56.3],
  IE: [-8.2, 53.4], PT: [-8.2, 39.4], CZ: [15.5, 49.8], RO: [25.0, 46.0],
  UA: [31.2, 48.4], RU: [105.3, 61.5], ZA: [22.9, -30.6], NZ: [174.9, -40.9],
  TW: [121.0, 23.7], AE: [54.4, 23.4], IL: [34.9, 31.0], TR: [35.2, 39.0],
  HU: [19.5, 47.2], GR: [22.0, 39.1], AR: [-63.6, -38.4], CL: [-71.5, -35.7], CO: [-74.3, 4.6]
}

// Interface colors - computed from theme (matching PeersGeoGraph)
const interfaceColors = computed(() => ({
  server: themeColors.value?.[0] || '#3b82f6',
  routing: themeColors.value?.[1] || '#8b5cf6',
  overlay: semanticColors.value?.success || '#10b981',
  overlay_providers: semanticColors.value?.warning || '#f59e0b',
  overlay_clients: semanticColors.value?.success || '#10b981',
  unknown: '#6b7280'
}))

// Status colors - healthy=green, unhealthy/degraded=yellow, inactive=red
const statusColors = computed(() => ({
  healthy: semanticColors.value?.success || '#10b981',     // Green
  degraded: semanticColors.value?.warning || '#eab308',    // Yellow
  unhealthy: semanticColors.value?.warning || '#eab308',   // Yellow
  inactive: semanticColors.value?.error || '#ef4444'       // Red
}))

const containerRef = ref(null)
const chartRef = ref(null)
const loading = ref(true)
const error = ref(null)
const cachedData = ref(null)

let chart = null
let resizeObserver = null

const isDarkMode = ref(false)
const updateDarkMode = () => {
  isDarkMode.value = document.documentElement.classList.contains('dark')
}

// Get exit point color based on status (matching PeersGeoGraph exitpoints mode)
const getExitColor = (exit, opacity = 'DD') => {
  if (!exit.is_connected) {
    return statusColors.value.inactive + opacity
  }
  if (exit.health_status === 'healthy') {
    return statusColors.value.healthy + opacity
  }
  if (exit.health_status === 'degraded' || exit.health_status === 'unhealthy') {
    return statusColors.value.degraded + opacity
  }
  // Default to healthy for connected without explicit status
  return statusColors.value.healthy + opacity
}

// Fetch WireGuard data - same approach as PeersGeoGraph
const fetchWireGuardData = async () => {
  try {
    const response = await apiRequest('/api/v1/peers/geo-graph', { method: 'GET' })
    if (!response?.nodes) return { nodes: [], links: [] }

    console.log('[UnifiedGeoGraph] WireGuard geo-graph:', {
      totalNodes: response.nodes.length,
      interfaces: response.nodes.filter(n => n.type === 'interface').length,
      peers: response.nodes.filter(n => n.type === 'peer').length
    })

    // Step 1: Collect ALL IPs for batch geolocation
    const ipsToLookup = []
    const nodesByIP = new Map()

    response.nodes.forEach(node => {
      if (node.ip && node.ip !== '127.0.0.1' && !node.ip.startsWith('10.') && !node.ip.startsWith('192.168.')) {
        ipsToLookup.push(node.ip)
        if (!nodesByIP.has(node.ip)) nodesByIP.set(node.ip, [])
        nodesByIP.get(node.ip).push(node)
      }
    })

    // Step 2: Batch geolocation lookup
    if (ipsToLookup.length > 0) {
      try {
        const geoResponse = await apiRequest('/api/v1/geolocation/batch-lookup', {
          method: 'POST',
          data: { ips: [...new Set(ipsToLookup)] }
        })
        if (geoResponse.success && geoResponse.results) {
          Object.entries(geoResponse.results).forEach(([ip, geoData]) => {
            const nodes = nodesByIP.get(ip)
            if (nodes && geoData.latitude && geoData.longitude) {
              nodes.forEach(node => {
                node.value = [geoData.longitude, geoData.latitude]
                node.geoData = geoData
              })
            }
          })
        }
      } catch (e) {
        console.warn('[UnifiedGeoGraph] WireGuard geolocation failed:', e)
      }
    }

    // Step 3: Filter for overlay_providers interfaces only
    const overlayInterfaceIds = new Set()
    response.nodes.forEach(node => {
      if (node.type === 'interface' && node.interface_role === 'overlay_providers') {
        overlayInterfaceIds.add(node.id)
      }
    })

    // Step 4: Get peer IDs connected to matching interfaces
    const matchingPeerIds = new Set()
    response.links?.forEach(link => {
      if (overlayInterfaceIds.has(link.source) || overlayInterfaceIds.has(link.target)) {
        matchingPeerIds.add(link.source)
        matchingPeerIds.add(link.target)
      }
    })

    // Step 5: Filter nodes
    const filteredNodes = response.nodes.filter(node => {
      if (node.type === 'interface') return overlayInterfaceIds.has(node.id)
      if (node.type === 'peer') return matchingPeerIds.has(node.id)
      return false
    }).map(node => ({
      ...node,
      protocol: 'wireguard'
    }))

    // Step 6: Filter links
    const filteredLinks = response.links?.filter(link =>
      matchingPeerIds.has(link.source) && matchingPeerIds.has(link.target)
    ) || []

    console.log('[UnifiedGeoGraph] WireGuard filtered:', {
      interfaces: filteredNodes.filter(n => n.type === 'interface').length,
      peers: filteredNodes.filter(n => n.type === 'peer').length,
      links: filteredLinks.length
    })

    return { nodes: filteredNodes, links: filteredLinks }
  } catch (e) {
    console.error('[UnifiedGeoGraph] Failed to fetch WireGuard data:', e)
    return { nodes: [], links: [] }
  }
}

// Fetch OpenVPN data
const fetchOpenVPNData = async () => {
  try {
    const providersResponse = await openvpnOverlayApi.getProviders()
    const providers = providersResponse.providers || []

    if (providers.length === 0) return { nodes: [], links: [] }

    // Load agents for interface geolocation
    let agentMap = new Map()
    try {
      const agentsResponse = await apiRequest('/api/v1/admin/agents')
      const agents = agentsResponse.agents || []
      agents.forEach(agent => {
        const ip = agent.public_ipv4 || agent.public_ip || agent.agent_public_ip
        if (ip) agentMap.set(agent.agent_id, { ip, hostname: agent.agent_hostname || agent.hostname })
      })
    } catch (e) {
      console.warn('[UnifiedGeoGraph] Failed to load agents:', e)
    }

    const nodes = []
    const links = []

    // Collect provider IPs for batch geolocation
    const providerIPs = []
    const providersByIP = new Map()

    for (const provider of providers) {
      const agentInfo = agentMap.get(provider.agent_id)
      if (agentInfo?.ip && agentInfo.ip !== '127.0.0.1') {
        providerIPs.push(agentInfo.ip)
        if (!providersByIP.has(agentInfo.ip)) providersByIP.set(agentInfo.ip, [])
        providersByIP.get(agentInfo.ip).push({ ...provider, agent_ip: agentInfo.ip })
      }
    }

    // Batch geolocation for providers
    const providerGeoData = new Map()
    if (providerIPs.length > 0) {
      try {
        const geoResponse = await apiRequest('/api/v1/geolocation/batch-lookup', {
          method: 'POST',
          data: { ips: [...new Set(providerIPs)] }
        })
        if (geoResponse.success && geoResponse.results) {
          Object.entries(geoResponse.results).forEach(([ip, geoData]) => {
            if (geoData.latitude && geoData.longitude) {
              providerGeoData.set(ip, geoData)
            }
          })
        }
      } catch (e) {
        console.warn('[UnifiedGeoGraph] Provider geolocation failed:', e)
      }
    }

    // Create interface nodes for providers
    for (const provider of providers) {
      const agentInfo = agentMap.get(provider.agent_id)
      const geoData = agentInfo?.ip ? providerGeoData.get(agentInfo.ip) : null

      if (geoData) {
        nodes.push({
          id: `ovpn-interface-${provider.id}`,
          type: 'interface',
          name: provider.name,
          protocol: 'openvpn',
          interface_role: 'overlay_providers',
          value: [geoData.longitude, geoData.latitude],
          geoData: geoData,
          ip: agentInfo.ip,
          provider_id: provider.id
        })
      }
    }

    // Load exits for each provider
    for (const provider of providers) {
      try {
        const exitsResponse = await openvpnOverlayApi.getExits(provider.id)
        const exits = exitsResponse.exits || []

        // Collect exit IPs for batch geolocation
        const exitIPs = []
        const exitsByIP = new Map()

        exits.forEach(exit => {
          const ip = exit.server_ip || (/^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(exit.server_hostname) ? exit.server_hostname : null)
          if (ip && ip !== '127.0.0.1' && !ip.startsWith('10.') && !ip.startsWith('192.168.')) {
            exitIPs.push(ip)
            if (!exitsByIP.has(ip)) exitsByIP.set(ip, [])
            exitsByIP.get(ip).push({ ...exit, provider_id: provider.id, provider_name: provider.name })
          } else {
            // Fallback to country code
            const cc = exit.country_code?.toUpperCase()
            if (cc && countryCoordinates[cc]) {
              const coords = countryCoordinates[cc]
              nodes.push({
                id: `ovpn-peer-${exit.id}`,
                type: 'peer',
                name: exit.exit_name || exit.name || 'Unknown',
                protocol: 'openvpn',
                is_connected: exit.is_active !== false,
                health_status: exit.health_status || (exit.is_active ? 'healthy' : 'inactive'),
                value: [coords[0], coords[1]],
                geoData: { country_code: cc, latitude: coords[1], longitude: coords[0] },
                provider_id: provider.id,
                provider_name: provider.name,
                exit_id: exit.id,
                exit_data: exit
              })
              links.push({
                source: `ovpn-interface-${provider.id}`,
                target: `ovpn-peer-${exit.id}`
              })
            }
          }
        })

        // Batch geolocation for exits
        if (exitIPs.length > 0) {
          try {
            const geoResponse = await apiRequest('/api/v1/geolocation/batch-lookup', {
              method: 'POST',
              data: { ips: [...new Set(exitIPs)] }
            })
            if (geoResponse.success && geoResponse.results) {
              Object.entries(geoResponse.results).forEach(([ip, geoData]) => {
                const exitsAtIP = exitsByIP.get(ip)
                if (exitsAtIP && geoData.latitude && geoData.longitude) {
                  exitsAtIP.forEach(exit => {
                    nodes.push({
                      id: `ovpn-peer-${exit.id}`,
                      type: 'peer',
                      name: exit.exit_name || exit.name || 'Unknown',
                      protocol: 'openvpn',
                      is_connected: exit.is_active !== false,
                      health_status: exit.health_status || (exit.is_active ? 'healthy' : 'inactive'),
                      value: [geoData.longitude, geoData.latitude],
                      geoData: geoData,
                      provider_id: exit.provider_id,
                      provider_name: exit.provider_name,
                      exit_id: exit.id,
                      exit_data: exit
                    })
                    links.push({
                      source: `ovpn-interface-${exit.provider_id}`,
                      target: `ovpn-peer-${exit.id}`
                    })
                  })
                }
              })
            }
          } catch (e) {
            console.warn('[UnifiedGeoGraph] Exit geolocation failed:', e)
          }
        }
      } catch (e) {
        console.warn(`[UnifiedGeoGraph] Failed to fetch exits for provider ${provider.id}:`, e)
      }
    }

    console.log('[UnifiedGeoGraph] OpenVPN data:', {
      interfaces: nodes.filter(n => n.type === 'interface').length,
      peers: nodes.filter(n => n.type === 'peer').length,
      links: links.length
    })

    return { nodes, links }
  } catch (e) {
    console.error('[UnifiedGeoGraph] Failed to fetch OpenVPN data:', e)
    return { nodes: [], links: [] }
  }
}

// Main fetch function
const fetchData = async () => {
  try {
    loading.value = true
    error.value = null

    const results = await Promise.all([
      props.protocol !== 'openvpn' ? fetchWireGuardData() : Promise.resolve({ nodes: [], links: [] }),
      props.protocol !== 'wireguard' ? fetchOpenVPNData() : Promise.resolve({ nodes: [], links: [] })
    ])

    let allNodes = [...results[0].nodes, ...results[1].nodes]
    let allLinks = [...results[0].links, ...results[1].links]

    // Apply health status filter
    if (props.healthStatus) {
      const matchingPeerIds = new Set()

      allNodes.forEach(node => {
        if (node.type === 'peer') {
          if (props.healthStatus === 'healthy') {
            // Healthy = connected AND healthy status
            if (node.is_connected && (node.health_status === 'healthy' || !node.health_status)) {
              matchingPeerIds.add(node.id)
            }
          } else if (props.healthStatus === 'unhealthy') {
            // Unhealthy = not connected OR degraded/unhealthy status
            if (!node.is_connected || node.health_status === 'unhealthy' || node.health_status === 'degraded') {
              matchingPeerIds.add(node.id)
            }
          }
        }
      })

      // Get interfaces connected to matching peers
      const matchingInterfaceIds = new Set()
      allLinks.forEach(link => {
        if (matchingPeerIds.has(link.source)) matchingInterfaceIds.add(link.target)
        if (matchingPeerIds.has(link.target)) matchingInterfaceIds.add(link.source)
      })

      allNodes = allNodes.filter(node => {
        if (node.type === 'interface') return matchingInterfaceIds.has(node.id)
        if (node.type === 'peer') return matchingPeerIds.has(node.id)
        return false
      })

      allLinks = allLinks.filter(link =>
        (matchingPeerIds.has(link.source) || matchingInterfaceIds.has(link.source)) &&
        (matchingPeerIds.has(link.target) || matchingInterfaceIds.has(link.target))
      )
    }

    // Apply search filter
    if (props.searchTerm && props.searchTerm.trim() !== '') {
      const searchLower = props.searchTerm.toLowerCase().trim()

      const matchingPeerIds = new Set()
      const matchingInterfaceIds = new Set()

      allNodes.forEach(node => {
        if (node.type === 'peer') {
          const name = (node.name || '').toLowerCase()
          const countryCode = (node.geoData?.country_code || '').toLowerCase()
          const providerName = (node.provider_name || '').toLowerCase()

          if (name.includes(searchLower) || countryCode.includes(searchLower) || providerName.includes(searchLower)) {
            matchingPeerIds.add(node.id)
          }
        } else if (node.type === 'interface') {
          const name = (node.name || '').toLowerCase()
          if (name.includes(searchLower)) {
            matchingInterfaceIds.add(node.id)
          }
        }
      })

      // Include interfaces connected to matching peers
      allLinks.forEach(link => {
        if (matchingPeerIds.has(link.source)) matchingInterfaceIds.add(link.target)
        if (matchingPeerIds.has(link.target)) matchingInterfaceIds.add(link.source)
      })

      allNodes = allNodes.filter(node => {
        if (node.type === 'interface') return matchingInterfaceIds.has(node.id)
        if (node.type === 'peer') return matchingPeerIds.has(node.id)
        return false
      })

      allLinks = allLinks.filter(link =>
        (matchingPeerIds.has(link.source) || matchingInterfaceIds.has(link.source)) &&
        (matchingPeerIds.has(link.target) || matchingInterfaceIds.has(link.target))
      )
    }

    cachedData.value = { nodes: allNodes, links: allLinks }

    console.log('[UnifiedGeoGraph] Total data:', {
      interfaces: allNodes.filter(n => n.type === 'interface').length,
      peers: allNodes.filter(n => n.type === 'peer').length,
      links: allLinks.length
    })

    renderChart(allNodes, allLinks)
  } catch (e) {
    console.error('[UnifiedGeoGraph] fetchData failed:', e)
    error.value = 'Failed to load exit points'
  } finally {
    loading.value = false
  }
}

// Render chart - matching PeersGeoGraph exitpoints mode
const renderChart = async (nodes, links) => {
  if (!chartRef.value) return
  updateDarkMode()

  // Load world map
  if (!echarts.getMap('world')) {
    try {
      const response = await fetch('/world.json')
      const worldJson = await response.json()
      echarts.registerMap('world', worldJson)
    } catch (e) {
      console.error('[UnifiedGeoGraph] Failed to load world map:', e)
      error.value = 'Failed to load world map'
      return
    }
  }

  if (!chart) {
    chart = echarts.init(chartRef.value)
    // Ensure chart has correct size on init
    chart.resize()
  } else {
    // Resize existing chart before setting new options
    chart.resize()
  }

  // Create node lookup
  const nodeById = new Map()
  nodes.forEach(node => {
    if (node.value && node.value.length >= 2) {
      nodeById.set(node.id, node)
    }
  })

  // Group by location
  const interfacesByLocation = new Map()
  const peersByLocation = new Map()

  let minLon = Infinity, maxLon = -Infinity, minLat = Infinity, maxLat = -Infinity

  nodes.forEach(node => {
    if (!node.value || node.value.length < 2) return

    minLon = Math.min(minLon, node.value[0])
    maxLon = Math.max(maxLon, node.value[0])
    minLat = Math.min(minLat, node.value[1])
    maxLat = Math.max(maxLat, node.value[1])

    const locationKey = `${node.value[0].toFixed(6)},${node.value[1].toFixed(6)}`

    if (node.type === 'interface') {
      if (!interfacesByLocation.has(locationKey)) {
        interfacesByLocation.set(locationKey, { lon: node.value[0], lat: node.value[1], interfaces: [] })
      }
      interfacesByLocation.get(locationKey).interfaces.push(node)
    } else if (node.type === 'peer') {
      if (!peersByLocation.has(locationKey)) {
        peersByLocation.set(locationKey, { lon: node.value[0], lat: node.value[1], peers: [] })
      }
      peersByLocation.get(locationKey).peers.push(node)
    }
  })

  // Default bounds
  if (minLon === Infinity) { minLon = -180; maxLon = 180; minLat = -60; maxLat = 80 }

  const lonPadding = (maxLon - minLon) * 0.3 || 30
  const latPadding = (maxLat - minLat) * 0.3 || 20
  const centerLon = (minLon + maxLon) / 2
  const centerLat = (minLat + maxLat) / 2
  const maxRange = Math.max(maxLon - minLon + lonPadding * 2, (maxLat - minLat + latPadding * 2) * 2)
  const zoom = Math.max(1, Math.min(12, (360 / maxRange) * 1.5))

  // Interface scatter data
  const interfaceData = []
  interfacesByLocation.forEach(location => {
    const interfaces = location.interfaces
    const primary = interfaces[0]
    const role = primary.interface_role || 'unknown'
    const color = interfaceColors.value[role] || interfaceColors.value.unknown

    interfaceData.push({
      name: interfaces.length > 1 ? `${interfaces.length} Interfaces` : primary.name,
      value: [location.lon, location.lat, interfaces.length],
      interfaces: interfaces,
      node: primary,
      itemStyle: {
        color: color + 'DD',
        shadowBlur: 8,
        shadowColor: color + '66'
      }
    })
  })

  // Peer (exit point) scatter data
  const peerData = []
  peersByLocation.forEach(location => {
    const peers = location.peers
    const primary = peers[0]
    const connectedPeers = peers.filter(p => p.is_connected)

    peerData.push({
      name: peers.length > 1 ? `${peers.length} Exit Points` : primary.name,
      value: [location.lon, location.lat, peers.length],
      peers: peers,
      node: primary,
      itemStyle: {
        color: connectedPeers.length > 0 ? getExitColor(connectedPeers[0]) : getExitColor(primary),
        shadowBlur: 6,
        shadowColor: connectedPeers.length > 0 ? getExitColor(connectedPeers[0], '40') : getExitColor(primary, '40')
      }
    })
  })

  // Connection lines - split by status
  const connectedLines = []
  const disconnectedLines = []

  links.forEach(link => {
    const sourceNode = nodeById.get(link.source)
    const targetNode = nodeById.get(link.target)

    if (sourceNode && targetNode && sourceNode.value && targetNode.value) {
      let lineColor, lineWidth, lineOpacity
      const peer = sourceNode.type === 'peer' ? sourceNode : targetNode

      if (!peer.is_connected) {
        lineColor = statusColors.value.inactive
        lineWidth = 0.5
        lineOpacity = 0.5
      } else if (peer.health_status === 'healthy') {
        lineColor = statusColors.value.healthy
        lineWidth = 0.8
        lineOpacity = 0.8
      } else if (peer.health_status === 'degraded' || peer.health_status === 'unhealthy') {
        lineColor = statusColors.value.degraded
        lineWidth = 0.8
        lineOpacity = 0.7
      } else {
        lineColor = statusColors.value.healthy
        lineWidth = 0.8
        lineOpacity = 0.8
      }

      const lineData = {
        coords: [
          [sourceNode.value[0], sourceNode.value[1]],
          [targetNode.value[0], targetNode.value[1]]
        ],
        lineStyle: {
          color: lineColor,
          width: lineWidth,
          curveness: 0.2,
          opacity: lineOpacity
        }
      }

      if (peer.is_connected) {
        connectedLines.push(lineData)
      } else {
        disconnectedLines.push(lineData)
      }
    }
  })

  const option = {
    tooltip: {
      trigger: 'item',
      confine: true,
      backgroundColor: 'transparent',
      borderWidth: 0,
      padding: 0,
      formatter: (params) => {
        const dark = isDarkMode.value
        const bg = dark ? 'rgba(17, 24, 39, 0.98)' : 'rgba(255, 255, 255, 0.98)'
        const text = dark ? '#F9FAFB' : '#111827'
        const sec = dark ? '#9CA3AF' : '#6B7280'
        const cardBg = dark ? 'rgba(31, 41, 55, 0.6)' : 'rgba(249, 250, 251, 0.8)'

        // Interface tooltip
        if (params.data.interfaces && params.data.interfaces.length > 0) {
          const interfaces = params.data.interfaces
          const count = interfaces.length

          let html = `<div style="padding:12px;max-width:340px;background:${bg};border-radius:8px;box-shadow:0 10px 25px -5px rgba(0,0,0,0.3);">
            <div style="font-weight:600;font-size:14px;margin-bottom:10px;color:${text};">
              ${count} Provider Interface${count > 1 ? 's' : ''}
            </div>`

          interfaces.slice(0, 5).forEach(iface => {
            const role = iface.interface_role || 'unknown'
            const roleColor = interfaceColors.value[role] || interfaceColors.value.unknown
            html += `<div style="margin-bottom:8px;padding:8px;background:${cardBg};border-radius:6px;border-left:3px solid ${roleColor};">
              <div style="font-weight:600;font-size:13px;color:${text};">${iface.name}</div>
              <div style="font-size:11px;color:${sec};">${iface.protocol.toUpperCase()} - ${role}</div>
              ${iface.geoData ? `<div style="font-size:10px;color:${sec};">${iface.geoData.city || ''} ${iface.geoData.country_code || ''}</div>` : ''}
            </div>`
          })

          if (count > 5) html += `<div style="color:${sec};font-size:10px;">+${count - 5} more</div>`
          html += `</div>`
          return html
        }

        // Peer (exit point) tooltip
        if (params.data.peers && params.data.peers.length > 0) {
          const peers = params.data.peers
          const count = peers.length

          let html = `<div style="padding:12px;max-width:340px;background:${bg};border-radius:8px;box-shadow:0 10px 25px -5px rgba(0,0,0,0.3);">
            <div style="font-weight:600;font-size:14px;margin-bottom:10px;color:${text};">
              ${count} Exit Point${count > 1 ? 's' : ''}
            </div>`

          peers.slice(0, 5).forEach(peer => {
            const color = getExitColor(peer, '')
            let status = 'Healthy'
            if (!peer.is_connected) {
              status = 'Inactive'
            } else if (peer.health_status === 'unhealthy' || peer.health_status === 'degraded') {
              status = 'Unhealthy'
            }
            html += `<div style="margin-bottom:8px;padding:8px;background:${cardBg};border-radius:6px;border-left:3px solid ${color};">
              <div style="font-weight:600;font-size:13px;color:${text};">${peer.name}</div>
              <div style="font-size:11px;color:${sec};">${peer.protocol.toUpperCase()} - <span style="color:${color};font-weight:500;">${status}</span></div>
              ${peer.provider_name ? `<div style="font-size:10px;color:${sec};">Provider: ${peer.provider_name}</div>` : ''}
            </div>`
          })

          if (count > 5) html += `<div style="color:${sec};font-size:10px;">+${count - 5} more</div>`
          html += `<div style="color:${sec};font-size:10px;margin-top:6px;">Click to edit</div></div>`
          return html
        }

        return ''
      }
    },
    backgroundColor: 'transparent',
    geo: {
      map: 'world',
      roam: true,
      zoom: zoom,
      center: [centerLon, centerLat],
      scaleLimit: { min: 1, max: 15 },
      itemStyle: {
        areaColor: isDarkMode.value ? '#4B5563' : '#F3F4F6',
        borderColor: isDarkMode.value ? '#6B7280' : '#D1D5DB'
      },
      emphasis: {
        itemStyle: { areaColor: isDarkMode.value ? '#6B7280' : '#E5E7EB' },
        label: { show: false }
      },
      label: { show: false },
      silent: false
    },
    series: [
      // Disconnected lines (no animation)
      {
        name: 'Disconnected',
        type: 'lines',
        coordinateSystem: 'geo',
        zlevel: 1,
        effect: { show: false },
        lineStyle: { opacity: 0.4 },
        data: disconnectedLines
      },
      // Connected lines (with animation)
      {
        name: 'Connected',
        type: 'lines',
        coordinateSystem: 'geo',
        zlevel: 2,
        effect: {
          show: true,
          period: 6,
          trailLength: 0.15,
          symbol: 'circle',
          symbolSize: 3,
          color: 'rgba(255, 255, 255, 0.6)'
        },
        lineStyle: { opacity: 0.7 },
        data: connectedLines
      },
      // Interfaces (centers)
      {
        name: 'Interfaces',
        type: 'scatter',
        coordinateSystem: 'geo',
        data: interfaceData,
        symbolSize: (val) => {
          const count = val[2] || 1
          return Math.min(18 + (count - 1) * 8, 50)
        },
        zlevel: 3
      },
      // Peers (exit points)
      {
        name: 'Peers',
        type: 'scatter',
        coordinateSystem: 'geo',
        data: peerData,
        symbolSize: (val, params) => {
          const peers = params.data.peers || []
          const connectedCount = peers.filter(p => p.is_connected).length
          const baseSize = connectedCount > 0 ? 14 : 8
          const additionalSize = Math.min(peers.length * 3, 26)
          return baseSize + additionalSize
        },
        zlevel: 4
      }
    ]
  }

  chart.setOption(option, { notMerge: true })

  // Force resize after setOption to ensure chart fills container
  setTimeout(() => {
    chart?.resize()
  }, 100)

  // Click handler - emit exit data for edit modal
  chart.off('click')
  chart.on('click', (params) => {
    if (params.seriesName === 'Peers') {
      if (params.data.peers && params.data.peers.length > 0) {
        if (params.data.peers.length === 1) {
          emit('exit-click', params.data.peers[0])
        } else {
          // Multiple peers - emit first, but pass all for potential selection
          emit('exit-click', params.data.peers[0], params.data.peers)
        }
      } else if (params.data.node) {
        emit('exit-click', params.data.node)
      }
    } else if (params.seriesName === 'Interfaces') {
      if (params.data.interfaces && params.data.interfaces.length > 0) {
        emit('interface-click', params.data.interfaces[0], params.data.interfaces)
      } else if (params.data.node) {
        emit('interface-click', params.data.node)
      }
    }
  })
}

// Watchers
watch(() => props.protocol, fetchData)
watch(() => props.healthStatus, fetchData)
watch(() => props.searchTerm, () => {
  if (cachedData.value) {
    fetchData()
  }
})
watch(isDarkMode, () => {
  if (cachedData.value) {
    renderChart(cachedData.value.nodes, cachedData.value.links)
  }
})

// Lifecycle
onMounted(async () => {
  updateDarkMode()
  const observer = new MutationObserver(updateDarkMode)
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })

  // Observe chartRef for resize, not containerRef
  if (chartRef.value) {
    resizeObserver = new ResizeObserver(() => chart?.resize())
    resizeObserver.observe(chartRef.value)
  }

  await fetchData()
  window.addEventListener('resize', () => chart?.resize())
})

onUnmounted(() => {
  window.removeEventListener('resize', () => chart?.resize())
  resizeObserver?.disconnect()
  chart?.dispose()
})
</script>
