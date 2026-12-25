<template>
  <div class="mappanel" :class="{ 'is-dark': isDarkMode }" ref="containerRef">
    <!-- Header: mono kicker + title + legend -->
    <div class="mh">
      <div>
        <span class="k">[ GEOGRAPHIC DISTRIBUTION ]</span>
        <h2>{{ title || 'World Overview' }}</h2>
        <p v-if="subtitle" class="sub">{{ subtitle }}</p>
      </div>
      <!-- Protocol legend in header (not shown in exitpoints mode — health legend is on the map bottom) -->
      <div v-if="legendItems.length > 0 && filter !== 'exitpoints'" class="legend">
        <i v-for="item in legendItems" :key="item.name" :style="{ color: item.color }"><span class="sw"></span> {{ item.name }}</i>
      </div>
    </div>

    <div style="position:relative">
      <!-- Loading State -->
      <div v-if="loading" class="geo-state">
        <div class="geo-spin"></div>
        <p>Loading geo-location data...</p>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="geo-state">
        <svg class="geo-err" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
        </svg>
        <p>{{ error }}</p>
      </div>

      <!-- Chart -->
      <div v-show="!loading && !error" ref="chartRef" class="geo-chart"></div>
      <span class="maphud bl">PROJ · GEO · ECHARTS</span>
      <!-- Health legend — bottom-centered, shown only in exitpoints mode -->
      <div v-if="filter === 'exitpoints'" class="maphud health-legend-bc">
        <span class="hl-item" :style="{ color: statusColors.healthy }"><span class="hl-sw"></span>Healthy</span>
        <span class="hl-sep"></span>
        <span class="hl-item" :style="{ color: statusColors.degraded }"><span class="hl-sw"></span>Degraded</span>
        <span class="hl-sep"></span>
        <span class="hl-item" :style="{ color: statusColors.inactive }"><span class="hl-sw"></span>Offline</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import * as echarts from 'echarts'
import { apiRequest } from '@/config/api'
import { useChartTheme } from '@/composables/useChartTheme'

// Use chart theme for dynamic semantic colors
const { themeColors, semanticColors } = useChartTheme()

// Props for filtering peers
const props = defineProps({
  filter: {
    type: String,
    default: 'all', // 'all', 'clients', 'exitpoints'
    validator: (value) => ['all', 'clients', 'exitpoints'].includes(value)
  },
  title: {
    type: String,
    default: tr('VPN Peers Global Network')
  },
  subtitle: {
    type: String,
    default: tr('Geographic distribution of agents, interfaces, and peers')
  },
  searchTerm: {
    type: String,
    default: ''
  }
})

// Emit events for click interactions
const emit = defineEmits(['peer-click', 'interface-click'])

const containerRef = ref(null)
const chartRef = ref(null)
const loading = ref(true)
const error = ref(null)
const legendItems = ref([]) // Store interface legend data
const cachedGraphData = ref(null) // Cache graph data for re-rendering with search filter

let chart = null
let resizeObserver = null

// Dark mode detection
const isDarkMode = ref(false)

// Check dark mode
const updateDarkMode = () => {
  isDarkMode.value = document.documentElement.classList.contains('dark')
}

// Interface type colors - computed from theme colors
const interfaceColors = computed(() => ({
  server: themeColors.value?.[0] || '#3b82f6',           // Theme color 0 (primary)
  routing: themeColors.value?.[1] || '#8b5cf6',          // Theme color 1 (secondary)
  overlay: semanticColors.value?.success || '#10b981',   // Theme success color
  overlay_providers: semanticColors.value?.warning || '#f59e0b', // Theme warning color
  overlay_clients: semanticColors.value?.success || '#10b981',   // Theme success color
  unknown: '#6b7280'                                     // gray-500 (neutral)
}))

// Status colors - computed from theme semantic colors
const statusColors = computed(() => ({
  disconnected: semanticColors.value?.error || '#ef4444',   // Theme error color
  unhealthy: semanticColors.value?.warning || '#f97316',    // Theme warning color
  // Exit point status colors (matching OpenVPN overlay geo view)
  healthy: semanticColors.value?.success || '#10b981',      // Green for healthy
  degraded: semanticColors.value?.warning || '#f59e0b',     // Yellow/orange for degraded
  inactive: '#6b7280'                                        // Gray for inactive
}))

// Protocol brand colors. The ECharts canvas needs concrete hex (CSS vars
// don't resolve there), so these mirror --color-proto-* exactly. Obfuscated
// WireGuard renders in the AmneziaWG violet.
const protocolColors = {
  wireguard: '#88171A',
  amneziawg: '#6366F1',
  openvpn: '#EA7E20',
  ipsec: '#2563EB',
  unknown: '#6b7280'
}
const protoLabels = { wireguard: tr('WireGuard'), amneziawg: 'AmneziaWG', openvpn: tr('OpenVPN'), ipsec: tr('IPSec') }
// The /api/v1/peers/geo-graph data source is WireGuard (interfaces + peers
// have NO `protocol` field), so resolve to a concrete protocol rather than
// ever surfacing an "Other" bucket. Obfuscated WireGuard renders as AmneziaWG.
const protoKey = (node) => {
  let p = (node?.protocol || node?.vpn_type || '').toLowerCase()
  if (!protocolColors[p]) p = 'wireguard'
  if (p === 'wireguard' && (node?.obfuscation_enabled || node?.interface_type === 'amneziawg')) p = 'amneziawg'
  return p
}
const protoColor = (node, opacity = 'DD') => protocolColors[protoKey(node)] + opacity

// Helper function to mix two hex colors (50/50 blend)
const mixColors = (color1, color2) => {
  const r1 = parseInt(color1.substring(1, 3), 16)
  const g1 = parseInt(color1.substring(3, 5), 16)
  const b1 = parseInt(color1.substring(5, 7), 16)
  const r2 = parseInt(color2.substring(1, 3), 16)
  const g2 = parseInt(color2.substring(3, 5), 16)
  const b2 = parseInt(color2.substring(5, 7), 16)

  const r = Math.round((r1 + r2) / 2).toString(16).padStart(2, '0')
  const g = Math.round((g1 + g2) / 2).toString(16).padStart(2, '0')
  const b = Math.round((b1 + b2) / 2).toString(16).padStart(2, '0')

  return `#${r}${g}${b}`
}

// Helper function to get peer color based on connection and health status
const getPeerColor = (peer, opacity = 'DD') => {
  // For exit points filter, use status-based coloring (matching OpenVPN overlay geo view)
  if (props.filter === 'exitpoints') {
    if (!peer.is_connected) {
      // Inactive (not connected)
      return statusColors.value.inactive + opacity
    }
    if (peer.health_status === 'healthy') {
      // Active and healthy - green
      return statusColors.value.healthy + opacity
    }
    if (peer.health_status === 'degraded' || peer.health_status === 'unhealthy') {
      // Active but degraded/unhealthy - yellow/orange
      return statusColors.value.degraded + opacity
    }
    // Default to healthy for connected without explicit status
    return statusColors.value.healthy + opacity
  }

  // For clients or all filter, use interface type colors (original behavior)
  if (!peer.is_connected) {
    // Disconnected: RED (from theme)
    return statusColors.value.disconnected + opacity
  }

  const role = peer.interface_role || peer.interface_type || 'unknown'
  const baseColor = interfaceColors.value[role] || interfaceColors.value.unknown

  if (peer.health_status === 'unhealthy') {
    // Unhealthy but connected: 50% Interface color + 50% Red
    const mixedColor = mixColors(baseColor, statusColors.value.disconnected)
    return mixedColor + opacity
  }

  // Healthy and connected: Full Interface color
  return baseColor + opacity
}

const fetchGeoData = async () => {
  try {
    loading.value = true
    error.value = null

    // The connections geo aggregates ALL THREE protocols — each has its own
    // geo endpoint (the WireGuard one carries no `protocol` field, OpenVPN and
    // IPSec live on separate routes). We tag every node with its protocol and
    // namespace node IDs (+ link source/target) per protocol so nothing
    // collides. A single endpoint failing still renders the others.
    const sources = [
      { key: 'wireguard', prefix: 'wg:', url: '/api/v1/peers/geo-graph' },
      { key: 'openvpn', prefix: 'ov:', url: '/api/v1/openvpn/clients/geo-graph' },
      { key: 'ipsec', prefix: 'ip:', url: '/api/v1/ipsec/clients/geo-graph' }
    ]

    const results = await Promise.allSettled(
      sources.map(s => apiRequest(s.url, { method: 'GET' }))
    )

    const merged = { nodes: [], links: [], categories: [] }
    results.forEach((res, i) => {
      const s = sources[i]
      if (res.status !== 'fulfilled' || !res.value || !Array.isArray(res.value.nodes)) {
        if (res.status === 'rejected') console.warn(`[PeersGeoGraph] ${s.key} geo failed:`, res.reason)
        return
      }
      res.value.nodes.forEach(node => {
        node.protocol = s.key
        node.id = s.prefix + node.id
        merged.nodes.push(node)
      })
      ;(res.value.links || []).forEach(link => {
        merged.links.push({ ...link, source: s.prefix + link.source, target: s.prefix + link.target })
      })
    })

    if (merged.nodes.length === 0 && results.every(r => r.status === 'rejected')) {
      throw new Error(tr('Invalid response format'))
    }

    await enrichNodesWithGeolocation(merged)
    // Cache the graph data for re-rendering with search filter
    cachedGraphData.value = merged
    renderChart(merged)
  } catch (err) {
    console.error('[PeersGeoGraph] Failed to fetch geo data:', err)
    error.value = tr('Failed to load geo-location data')
  } finally {
    loading.value = false
  }
}

const enrichNodesWithGeolocation = async (graphData) => {
  // Collect all IPs that need geolocation
  const ipsToLookup = []
  const nodesByIP = new Map()

  graphData.nodes.forEach(node => {
    if (node.ip && node.ip !== '127.0.0.1') {
      ipsToLookup.push(node.ip)
      if (!nodesByIP.has(node.ip)) {
        nodesByIP.set(node.ip, [])
      }
      nodesByIP.get(node.ip).push(node)
    }
  })

  if (ipsToLookup.length === 0) return

  // Batch lookup geolocation data
  try {
    const response = await apiRequest('/api/v1/geolocation/batch-lookup', {
      method: 'POST',
      body: JSON.stringify({ ips: ipsToLookup })
    })

    if (response.success && response.results) {
      // Assign geo coordinates to nodes
      Object.entries(response.results).forEach(([ip, geoData]) => {
        const nodes = nodesByIP.get(ip)
        if (nodes) {
          nodes.forEach(node => {
            node.value = [geoData.longitude, geoData.latitude]
            node.geoData = geoData
          })
        }
      })
    }
  } catch (err) {
    console.warn('[PeersGeoGraph] Geolocation lookup failed:', err)
  }

  // Note: Nodes without geolocation (no IP/not connected) will be filtered out during rendering
}

const renderChart = (graphData) => {
  if (!chartRef.value) return

  // Initialize chart if not exists
  if (!chart) {
    chart = echarts.init(chartRef.value)
  }

  // Filter nodes based on props.filter
  let filteredNodes = graphData.nodes
  let filteredLinks = graphData.links

  if (props.filter !== 'all') {
    // Get interface IDs that match the filter
    const matchingInterfaceIds = new Set()
    graphData.nodes.forEach(node => {
      if (node.type === 'interface') {
        const role = node.interface_role || ''
        if (props.filter === 'exitpoints' && role === 'overlay_providers') {
          matchingInterfaceIds.add(node.id)
        } else if ((props.filter === 'clients' || props.filter === 'connect_clients') && role !== 'overlay_providers') {
          matchingInterfaceIds.add(node.id)
        }
      }
    })

    // Get peer IDs connected to matching interfaces
    const matchingPeerIds = new Set()
    graphData.links.forEach(link => {
      if (matchingInterfaceIds.has(link.source) || matchingInterfaceIds.has(link.target)) {
        // Add both source and target - one is interface, one is peer
        matchingPeerIds.add(link.source)
        matchingPeerIds.add(link.target)
      }
    })

    // Filter nodes to only include matching interfaces and their peers
    filteredNodes = graphData.nodes.filter(node => {
      if (node.type === 'interface') return matchingInterfaceIds.has(node.id)
      if (node.type === 'peer') {
        if (!matchingPeerIds.has(node.id)) return false
        // Connected-clients views show ONLY currently-connected peers
        if ((props.filter === 'clients' || props.filter === 'connect_clients') && !node.is_connected) return false
        // For connect_clients filter, additionally filter by peer_type
        if (props.filter === 'connect_clients') return node.peer_type === 'connect_client'
        return true
      }
      return false // Exclude agents
    })

    // Filter links to only include connections between filtered nodes
    filteredLinks = graphData.links.filter(link =>
      matchingPeerIds.has(link.source) && matchingPeerIds.has(link.target)
    )
  }

  // Apply search term filter if provided
  if (props.searchTerm && props.searchTerm.trim() !== '') {
    const searchLower = props.searchTerm.toLowerCase().trim()

    // Filter peers by name, country code, or other relevant fields
    const matchingPeerIdsFromSearch = new Set()
    const matchingInterfaceIdsFromSearch = new Set()

    filteredNodes.forEach(node => {
      if (node.type === 'peer') {
        const peerName = (node.name || '').toLowerCase()
        const countryCode = (node.country_code || node.provider_country_code || '').toLowerCase()
        const endpoint = (node.endpoint || '').toLowerCase()
        const ip = (node.ip || '').toLowerCase()

        if (peerName.includes(searchLower) ||
            countryCode.includes(searchLower) ||
            endpoint.includes(searchLower) ||
            ip.includes(searchLower)) {
          matchingPeerIdsFromSearch.add(node.id)
        }
      } else if (node.type === 'interface') {
        // Also check interface names for search
        const interfaceName = (node.name || '').toLowerCase()
        if (interfaceName.includes(searchLower)) {
          matchingInterfaceIdsFromSearch.add(node.id)
        }
      }
    })


    // Include interfaces connected to matching peers (so we can show the peer-interface connection)
    graphData.links.forEach(link => {
      if (matchingPeerIdsFromSearch.has(link.source)) {
        matchingInterfaceIdsFromSearch.add(link.target)
      }
      if (matchingPeerIdsFromSearch.has(link.target)) {
        matchingInterfaceIdsFromSearch.add(link.source)
      }
    })

    // NOTE: We intentionally do NOT re-add peers connected to matching interfaces
    // because that would defeat the purpose of the search filter

    // Apply search filter
    filteredNodes = filteredNodes.filter(node => {
      if (node.type === 'interface') return matchingInterfaceIdsFromSearch.has(node.id)
      if (node.type === 'peer') return matchingPeerIdsFromSearch.has(node.id)
      return false
    })

    filteredLinks = filteredLinks.filter(link =>
      (matchingPeerIdsFromSearch.has(link.source) || matchingInterfaceIdsFromSearch.has(link.source)) &&
      (matchingPeerIdsFromSearch.has(link.target) || matchingInterfaceIdsFromSearch.has(link.target))
    )

  }

  // Prepare scatter data grouped by type
  const interfaceData = []
  const peerData = []
  const connectedLines = []    // Animated lines for connected peers
  const disconnectedLines = [] // Non-animated lines for disconnected peers

  // Track bounding box for intelligent zoom
  let minLon = Infinity, maxLon = -Infinity
  let minLat = Infinity, maxLat = -Infinity

  // Create node lookup by ID
  const nodeById = new Map()
  filteredNodes.forEach(node => {
    if (node.value && node.value.length >= 2) {
      nodeById.set(node.id, node)
    }
  })

  // Group peers and interfaces by location (rounded to avoid floating point differences)
  const peersByLocation = new Map()
  const interfacesByLocation = new Map()

  filteredNodes.forEach(node => {
    // Skip nodes without geolocation
    if (!node.value || node.value.length < 2) return

    // Update bounding box
    minLon = Math.min(minLon, node.value[0])
    maxLon = Math.max(maxLon, node.value[0])
    minLat = Math.min(minLat, node.value[1])
    maxLat = Math.max(maxLat, node.value[1])

    // Skip agents - only show interfaces and peers
    if (node.type === 'interface') {
      // Group interfaces by location (round to 6 decimals to handle small differences)
      const locationKey = `${node.value[0].toFixed(6)},${node.value[1].toFixed(6)}`

      if (!interfacesByLocation.has(locationKey)) {
        interfacesByLocation.set(locationKey, {
          longitude: node.value[0],
          latitude: node.value[1],
          interfaces: []
        })
      }
      interfacesByLocation.get(locationKey).interfaces.push(node)
    } else if (node.type === 'peer') {
      // Group peers by location (round to 6 decimals to handle small differences)
      const locationKey = `${node.value[0].toFixed(6)},${node.value[1].toFixed(6)}`

      if (!peersByLocation.has(locationKey)) {
        peersByLocation.set(locationKey, {
          longitude: node.value[0],
          latitude: node.value[1],
          peers: []
        })
      }
      peersByLocation.get(locationKey).peers.push(node)
    }
  })

  // Create interface data points with grouped interfaces
  // Also collect unique interfaces for legend
  const uniqueInterfaces = new Map() // Map by interface name to avoid duplicates

  interfacesByLocation.forEach((location) => {
    const interfaces = location.interfaces
    const interfaceCount = interfaces.length

    // Primary interface (for display name)
    const primaryInterface = interfaces[0]

    const point = {
      name: interfaceCount > 1 ? tr('{0} Interfaces', [interfaceCount]) : primaryInterface.name,
      value: [location.longitude, location.latitude, interfaceCount],
      interfaces: interfaces, // Store all interfaces for this location
      node: primaryInterface // For backward compatibility
    }
    interfaceData.push(point)

    // Collect all interfaces for legend
    interfaces.forEach(iface => {
      if (!uniqueInterfaces.has(iface.name)) {
        const role = iface.interface_role || iface.interface_type || 'unknown'
        const color = interfaceColors.value[role] || interfaceColors.value.unknown
        uniqueInterfaces.set(iface.name, {
          name: iface.name,
          color: color,
          role: role
        })
      }
    })
  })

  // Update legend items
  if (props.filter === 'exitpoints') {
    // For exit points, show status-based legend (matching OpenVPN overlay geo view)
    legendItems.value = [
      { name: tr('Active (Healthy)'), color: statusColors.value.healthy },
      { name: tr('Active (Degraded)'), color: statusColors.value.degraded },
      { name: tr('Inactive'), color: statusColors.value.inactive }
    ]
  } else {
    // For clients or all, show a PROTOCOL legend whose colors match the markers
    const present = new Map()
    filteredNodes.forEach(node => {
      if (node.type !== 'interface' && node.type !== 'peer') return
      const k = protoKey(node)
      if (!present.has(k)) present.set(k, { name: protoLabels[k] || k, color: protocolColors[k] })
    })
    legendItems.value = Array.from(present.values()).sort((a, b) => a.name.localeCompare(b.name))
  }

  // Create peer data points with grouped peers
  peersByLocation.forEach((location) => {
    const peers = location.peers
    const peerCount = peers.length

    // Primary peer (for display name)
    const primaryPeer = peers[0]

    // Debug: check endpoint values

    const point = {
      name: peerCount > 1 ? tr('{0} Peers', [peerCount]) : primaryPeer.name,
      value: [location.longitude, location.latitude, peerCount],
      peers: peers, // Store all peers for this location
      node: primaryPeer // For backward compatibility
    }
    peerData.push(point)
  })

  // Build connection lines from interfaces to peers
  // Split into connected (animated) and disconnected (non-animated)
  filteredLinks.forEach(link => {
    const sourceNode = nodeById.get(link.source)
    const targetNode = nodeById.get(link.target)

    if (sourceNode && targetNode && sourceNode.value && targetNode.value) {
      // Draw lines from interface to peer
      if (sourceNode.type === 'interface' && targetNode.type === 'peer') {
        // Get line color based on peer status
        let lineColor
        let lineWidth
        let lineOpacity

        // For exit points filter, use health status-based coloring (like OpenVPN overlay)
        if (props.filter === 'exitpoints') {
          if (!targetNode.is_connected) {
            // Inactive: GRAY
            lineColor = statusColors.value.inactive
            lineWidth = 0.5
            lineOpacity = 0.5
          } else if (targetNode.health_status === 'healthy') {
            // Active + Healthy: GREEN
            lineColor = statusColors.value.healthy
            lineWidth = 0.8
            lineOpacity = 0.8
          } else if (targetNode.health_status === 'degraded' || targetNode.health_status === 'unhealthy') {
            // Active + Degraded/Unhealthy: ORANGE
            lineColor = statusColors.value.degraded
            lineWidth = 0.8
            lineOpacity = 0.7
          } else {
            // Connected without explicit status - default to healthy
            lineColor = statusColors.value.healthy
            lineWidth = 0.8
            lineOpacity = 0.8
          }
        } else if (!targetNode.is_connected) {
          // Disconnected: RED (from theme)
          lineColor = statusColors.value.disconnected
          lineWidth = 0.5
          lineOpacity = 0.6
        } else if (targetNode.health_status === 'unhealthy') {
          // Unhealthy: WARNING (from theme)
          lineColor = statusColors.value.unhealthy
          lineWidth = 0.8
          lineOpacity = 0.7
        } else {
          // Healthy: protocol color (matches the markers + legend)
          lineColor = protoColor(targetNode, '')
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

        if (targetNode.is_connected) {
          connectedLines.push(lineData)
        } else {
          disconnectedLines.push(lineData)
        }
      }
    }
  })

  // Calculate intelligent zoom and center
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
  // ECharts geo zoom: 1 = world view, higher = more zoomed in
  // We need to calculate zoom so that the bounding box fits in the view
  let zoom = 1
  if (lonRange > 0 && latRange > 0) {
    // Use the larger range to determine zoom
    const maxRange = Math.max(lonRange, latRange * 2) // latitude needs adjustment due to projection
    // Map range to zoom - zoom in more (approximately 3 scroll steps more)
    const calculatedZoom = 360 / maxRange
    // Increase zoom by factor 1.5 (approximately 3 scroll steps more zoomed in)
    zoom = Math.max(1, Math.min(12, calculatedZoom * 1.5))
  }


  const option = {
    // Title is now shown in the card header, not inside the chart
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

        // Check if this is a grouped interface location
        if (params.data.interfaces && params.data.interfaces.length > 0) {
          const interfaces = params.data.interfaces
          const firstInterface = interfaces[0]
          const interfaceCount = interfaces.length

          // SVG Icons
          const mapPinIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z"/></svg>`
          const globeIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>`
          const buildingIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"/></svg>`
          const cogIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"/></svg>`

          let html = `<div style="padding: 12px; max-width: 340px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 10px; padding-bottom: 8px; border-bottom: 1px solid ${dividerColor}; color: ${textColor}; display: flex; align-items: center; gap: 6px;">
              ${mapPinIcon}
              <span>${tr('{0} Interface{1} at this Location', [interfaceCount, interfaceCount > 1 ? 's' : ''])}</span>
            </div>`

          // Show location info from first interface
          if (firstInterface.geoData) {
            html += `<div style="margin-bottom: 10px; padding: 8px; background: ${cardBg}; border-radius: 6px;">
              <div style="font-size: 12px; color: ${textColor}; font-weight: 500; margin-bottom: 4px; display: flex; align-items: center; gap: 6px;">
                ${globeIcon}
                <span>${firstInterface.geoData.city}, ${firstInterface.geoData.country}</span>
              </div>`
            if (firstInterface.geoData.organization) {
              html += `<div style="font-size: 11px; color: ${secondaryText}; display: flex; align-items: flex-start; gap: 6px;">
                ${buildingIcon}
                <span style="word-break: break-word; word-wrap: break-word; overflow-wrap: break-word; flex: 1; max-width: 100%;">${firstInterface.geoData.organization}</span>
              </div>`
            }
            html += `</div>`
          }

          // List all interfaces
          html += `<div style="margin-top: 10px; max-height: 300px; overflow-y: auto;">`
          interfaces.forEach((iface, idx) => {
            const role = iface.interface_role || iface.interface_type || 'unknown'
            const roleColor = interfaceColors.value[role] || interfaceColors.value.unknown

            html += `<div style="margin-bottom: 8px; padding: 10px; background: ${cardBg}; border-radius: 6px; border-left: 3px solid ${roleColor};">
              <div style="font-weight: 600; font-size: 13px; color: ${textColor}; margin-bottom: 4px; display: flex; align-items: center; gap: 6px;">
                <span>${iface.name}</span>
              </div>
              <div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 2px; display: flex; align-items: center; gap: 4px;">
                ${cogIcon}
                <span>${tr('Role:')} <span style="font-weight: 500; color: ${textColor};">${role}</span></span>
              </div>
            </div>`
          })
          html += `</div></div>`
          return html
        }

        // Check if this is a grouped peer location
        if (params.data.peers && params.data.peers.length > 0) {
          const peers = params.data.peers
          const firstPeer = peers[0]
          const peerCount = peers.length

          // SVG Icons
          const mapPinIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z"/></svg>`
          const globeIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>`
          const buildingIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"/></svg>`
          const signalIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.111 16.404a5.5 5.5 0 017.778 0M12 20h.01m-7.08-7.071c3.904-3.905 10.236-3.905 14.14 0M1.394 9.393c5.857-5.857 15.355-5.857 21.213 0"/></svg>`

          let html = `<div style="padding: 12px; max-width: 340px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 10px; padding-bottom: 8px; border-bottom: 1px solid ${dividerColor}; color: ${textColor}; display: flex; align-items: center; gap: 6px;">
              ${mapPinIcon}
              <span>${tr('{0} Peer{1} at this Location', [peerCount, peerCount > 1 ? 's' : ''])}</span>
            </div>`

          // Show location info from first peer
          if (firstPeer.geoData) {
            html += `<div style="margin-bottom: 10px; padding: 8px; background: ${cardBg}; border-radius: 6px;">
              <div style="font-size: 12px; color: ${textColor}; font-weight: 500; margin-bottom: 4px; display: flex; align-items: center; gap: 6px;">
                ${globeIcon}
                <span>${firstPeer.geoData.city}, ${firstPeer.geoData.country}</span>
              </div>`
            if (firstPeer.geoData.organization) {
              html += `<div style="font-size: 11px; color: ${secondaryText}; display: flex; align-items: flex-start; gap: 6px;">
                ${buildingIcon}
                <span style="word-break: break-word; word-wrap: break-word; overflow-wrap: break-word; flex: 1; max-width: 100%;">${firstPeer.geoData.organization}</span>
              </div>`
            }
            html += `</div>`
          }

          // List all peers
          html += `<div style="margin-top: 10px; max-height: 300px; overflow-y: auto;">`
          peers.forEach((peer, idx) => {
            // Get status color based on connection and health (using theme colors)
            let statusColor, statusIcon, statusText
            if (!peer.is_connected) {
              statusColor = statusColors.value.disconnected
              statusIcon = '●'
              statusText = tr('Disconnected')
            } else if (peer.health_status === 'unhealthy') {
              statusColor = statusColors.value.unhealthy
              statusIcon = '●'
              statusText = tr('Connected (Unhealthy)')
            } else {
              statusColor = semanticColors.value?.success || '#10b981' // Theme success color
              statusIcon = '●'
              statusText = tr('Connected (Healthy)')
            }

            html += `<div style="margin-bottom: 8px; padding: 10px; background: ${cardBg}; border-radius: 6px; border-left: 3px solid ${statusColor};">
              <div style="font-weight: 600; font-size: 13px; color: ${textColor}; margin-bottom: 4px; display: flex; align-items: center; gap: 6px;">
                <span style="color: ${statusColor}; font-size: 10px;">${statusIcon}</span>
                <span>${peer.name}</span>
              </div>
              <div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 2px;">
                <span style="display: inline-block; padding: 2px 6px; background: ${dark ? 'rgba(75, 85, 99, 0.4)' : 'rgba(229, 231, 235, 0.6)'}; border-radius: 3px; margin-right: 4px; font-weight: 500;">
                  ${peer.peer_type || 'client'}
                </span>
                <span style="color: ${statusColor}; font-weight: 500;">${statusText}</span>
              </div>
              <div style="font-size: 10px; color: ${secondaryText}; font-family: monospace; display: flex; align-items: flex-start; gap: 4px;">
                ${signalIcon}
                <span style="word-break: break-all; word-wrap: break-word; overflow-wrap: anywhere; flex: 1; max-width: 100%;">${peer.endpoint || tr('No endpoint')}</span>
              </div>
            </div>`
          })
          html += `</div></div>`
          return html
        }

        // Single node tooltip (agent/interface/single peer)
        const node = params.data.node
        if (!node) return params.name

        // SVG Icons
        const signalIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.111 16.404a5.5 5.5 0 017.778 0M12 20h.01m-7.08-7.071c3.904-3.905 10.236-3.905 14.14 0M1.394 9.393c5.857-5.857 15.355-15.857 21.213 0"/></svg>`
        const globeIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>`
        const buildingIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"/></svg>`
        const cogIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"/></svg>`
        const plugIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"/></svg>`

        let html = `<div style="padding: 12px; min-width: 220px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
          <div style="font-weight: 600; font-size: 14px; margin-bottom: 8px; color: ${textColor}; border-bottom: 1px solid ${dividerColor}; padding-bottom: 6px;">
            ${node.name}
          </div>
          <div style="margin-bottom: 6px;">
            <span style="display: inline-block; padding: 3px 8px; background: ${dark ? 'rgba(59, 130, 246, 0.2)' : 'rgba(59, 130, 246, 0.1)'}; color: ${dark ? '#93c5fd' : '#2563eb'}; border-radius: 4px; font-size: 11px; font-weight: 500;">
              ${node.type.toUpperCase()}
            </span>
          </div>`

        if (node.ip) {
          html += `<div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 4px; font-family: monospace; display: flex; align-items: center; gap: 4px;">
            ${signalIcon}
            <span>${node.ip}</span>
          </div>`
        }

        if (node.geoData) {
          html += `<div style="font-size: 11px; color: ${textColor}; margin-bottom: 4px; display: flex; align-items: center; gap: 4px;">
            ${globeIcon}
            <span>${node.geoData.city}, ${node.geoData.country}</span>
          </div>`
          if (node.geoData.organization) {
            html += `<div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 4px; display: flex; align-items: flex-start; gap: 4px;">
              ${buildingIcon}
              <span style="word-break: break-word; word-wrap: break-word; overflow-wrap: break-word; flex: 1; max-width: 100%;">${node.geoData.organization}</span>
            </div>`
          }
        }

        if (node.type === 'peer' && node.is_connected !== undefined) {
          // Get status color based on connection and health (using theme colors)
          let status, color, icon
          if (!node.is_connected) {
            status = tr('Disconnected')
            color = statusColors.value.disconnected
            icon = '●'
          } else if (node.health_status === 'unhealthy') {
            status = tr('Connected (Unhealthy)')
            color = statusColors.value.unhealthy
            icon = '●'
          } else {
            status = tr('Connected (Healthy)')
            color = semanticColors.value?.success || '#10b981' // Theme success color
            icon = '●'
          }
          html += `<div style="margin-top: 8px; padding: 6px; background: ${cardBg}; border-radius: 4px; border-left: 3px solid ${color};">
            <span style="color: ${color}; font-size: 12px; font-weight: 600;">
              ${icon} ${status}
            </span>
          </div>`
        }

        // Show latency for peers with latency data (using theme colors)
        if (node.type === 'peer' && node.latency_ms && node.latency_ms > 0) {
          const latency = node.latency_ms
          let latencyColor = semanticColors.value?.success || '#10b981' // green
          if (latency >= 200) latencyColor = semanticColors.value?.error || '#ef4444' // red
          else if (latency >= 100) latencyColor = semanticColors.value?.warning || '#f97316' // orange
          else if (latency >= 50) latencyColor = semanticColors.value?.warning || '#eab308' // yellow

          html += `<div style="font-size: 11px; color: ${secondaryText}; margin-top: 6px; display: flex; align-items: center; gap: 6px;">
            <svg style="width: 14px; height: 14px; color: ${latencyColor};" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"/>
            </svg>
            <span>${tr('Latency:')} <span style="font-weight: 600; color: ${latencyColor};">${latency.toFixed(1)} ms</span></span>
          </div>`
        }

        if (node.type === 'interface') {
          const role = node.interface_role || node.interface_type || 'unknown'
          html += `<div style="font-size: 11px; color: ${secondaryText}; margin-top: 4px; display: flex; align-items: center; gap: 4px;">
            ${cogIcon}
            <span>${tr('Role:')} <span style="font-weight: 500; color: ${textColor};">${role}</span></span>
          </div>`
        }

        if (node.type === 'peer' && node.peer_type) {
          html += `<div style="font-size: 11px; color: ${secondaryText}; margin-top: 4px; display: flex; align-items: center; gap: 4px;">
            ${plugIcon}
            <span>${tr('Type:')} <span style="font-weight: 500; color: ${textColor};">${node.peer_type}</span></span>
          </div>`
        }

        html += `</div>`
        return html
      },
      backgroundColor: 'transparent',
      borderWidth: 0,
      padding: 0
    },
    legend: {
      show: false
    },
    backgroundColor: 'transparent',
    geo: {
      map: 'world',
      roam: true,
      zoom: zoom,
      center: [centerLon, centerLat],
      itemStyle: {
        areaColor: isDarkMode.value ? '#2b3a47' : '#c2cfcb',
        borderColor: isDarkMode.value ? 'rgba(255,255,255,.06)' : 'rgba(12,44,42,.18)',
        borderWidth: 1
      },
      emphasis: {
        itemStyle: {
          areaColor: isDarkMode.value ? '#33454f' : '#b3c2bd'
        },
        label: {
          show: false
        }
      },
      label: {
        show: false
      },
      // Hide Antarctica for a cleaner world frame (matches design pack)
      regions: [{ name: tr('Antarctica'), itemStyle: { opacity: 0 }, emphasis: { itemStyle: { opacity: 0 } } }],
      silent: false
    },
    series: [
      // Interfaces (blue/purple/green based on role) — ripple effectScatter
      {
        name: tr('Interfaces'),
        type: 'effectScatter',
        rippleEffect: { brushType: 'stroke', scale: 4 },
        coordinateSystem: 'geo',
        data: interfaceData,
        symbolSize: (params) => {
          // Size based on number of interfaces at location
          if (!params || !params.data || !params.data.value) return 18
          const count = params.data.value[2] || 1
          return Math.min(18 + (count - 1) * 8, 50) // Base 18, +8 per additional interface, max 50
        },
        itemStyle: {
          color: (params) => protoColor(params?.data?.node, 'DD'),
          shadowBlur: 8,
          shadowColor: (params) => protoColor(params?.data?.node, '66')
        },
        emphasis: {
          itemStyle: {
            color: (params) => protoColor(params?.data?.node, ''),
            shadowBlur: 16
          }
        }
      },
      // Peers (colored by their interface) — ripple effectScatter
      {
        name: tr('Peers'),
        type: 'effectScatter',
        rippleEffect: { brushType: 'stroke', scale: 2.8 },
        coordinateSystem: 'geo',
        data: peerData,
        symbolSize: (val, params) => {
          // If this is a grouped location with multiple peers
          if (params.data.peers && params.data.peers.length > 0) {
            const peerCount = params.data.peers.length
            const connectedCount = params.data.peers.filter(p => p.is_connected).length

            // Base size + additional size per peer (max 40)
            const baseSize = connectedCount > 0 ? 14 : 8
            const additionalSize = Math.min(peerCount * 3, 26)
            return baseSize + additionalSize
          }

          // Single peer (backward compatibility)
          const node = params.data.node
          return node && node.is_connected ? 14 : 8
        },
        itemStyle: {
          // Color clients by their PROTOCOL (matches the legend + interfaces)
          color: (params) => {
            const ref = (params.data.peers && params.data.peers.length > 0)
              ? (params.data.peers.find(p => p.is_connected) || params.data.peers[0])
              : params.data.node
            return protoColor(ref, 'DD')
          },
          shadowBlur: 6,
          shadowColor: (params) => {
            const ref = (params.data.peers && params.data.peers.length > 0)
              ? (params.data.peers.find(p => p.is_connected) || params.data.peers[0])
              : params.data.node
            return protoColor(ref, '40')
          }
        },
        emphasis: {
          itemStyle: {
            color: (params) => {
              const ref = (params.data.peers && params.data.peers.length > 0)
                ? (params.data.peers.find(p => p.is_connected) || params.data.peers[0])
                : params.data.node
              return protoColor(ref, '')
            },
            shadowBlur: 12
          }
        }
      },
      // Connection lines for DISCONNECTED peers (gray, no animation)
      {
        name: tr('Disconnected'),
        type: 'lines',
        coordinateSystem: 'geo',
        zlevel: 1,
        effect: {
          show: false
        },
        lineStyle: {
          opacity: 0.4
        },
        data: disconnectedLines
      },
      // Connection lines for CONNECTED peers (colored, subtle animation)
      {
        name: tr('Connected'),
        type: 'lines',
        coordinateSystem: 'geo',
        zlevel: 2,
        effect: {
          show: true,
          period: 6,           // Slow animation (6 seconds per cycle)
          trailLength: 0.15,   // Short trail for subtle effect
          symbol: 'circle',
          symbolSize: 3,
          color: 'rgba(255, 255, 255, 0.6)'
        },
        lineStyle: {
          opacity: 0.7
        },
        data: connectedLines
      }
    ]
  }

  // Use notMerge: true to completely replace data (required for search filtering to work)
  chart.setOption(option, { notMerge: true })

  // Add click event handler for peers and interfaces
  chart.off('click') // Remove any existing handlers
  chart.on('click', (params) => {
    if (params.seriesName === tr('Peers')) {
      // Clicked on a peer point
      if (params.data.peers && params.data.peers.length > 0) {
        // Grouped peers - emit first peer or all peers
        if (params.data.peers.length === 1) {
          emit('peer-click', params.data.peers[0])
        } else {
          // Multiple peers at same location - emit all for selection
          emit('peer-click', params.data.peers[0], params.data.peers)
        }
      } else if (params.data.node) {
        // Single peer (backward compatibility)
        emit('peer-click', params.data.node)
      }
    } else if (params.seriesName === tr('Interfaces')) {
      // Clicked on an interface point
      if (params.data.interfaces && params.data.interfaces.length > 0) {
        // Grouped interfaces
        if (params.data.interfaces.length === 1) {
          emit('interface-click', params.data.interfaces[0])
        } else {
          // Multiple interfaces at same location
          emit('interface-click', params.data.interfaces[0], params.data.interfaces)
        }
      } else if (params.data.node) {
        // Single interface (backward compatibility)
        emit('interface-click', params.data.node)
      }
    }
  })
}

onMounted(async () => {

  // Update dark mode status
  updateDarkMode()

  // Load world map GeoJSON data (same as GeoMap.vue in SecurityView)
  try {
    const response = await fetch('/world.json')
    if (!response.ok) {
      throw new Error(tr('Failed to fetch world map: {0}', [response.status]))
    }
    const worldJson = await response.json()
    echarts.registerMap('world', worldJson)
  } catch (err) {
    console.error('[PeersGeoGraph] Failed to load world map:', err)
    error.value = tr('Failed to load world map data')
    loading.value = false
    return
  }

  await fetchGeoData()

  // Setup resize observer
  if (containerRef.value) {
    resizeObserver = new ResizeObserver(() => {
      if (chart) {
        chart.resize()
      }
    })
    resizeObserver.observe(containerRef.value)
  }

  // Window resize handler
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  if (chart) {
    chart.dispose()
    chart = null
  }
  if (resizeObserver) {
    resizeObserver.disconnect()
  }
  window.removeEventListener('resize', handleResize)
})

const handleResize = () => {
  if (chart) {
    chart.resize()
  }
}

// Watch for theme changes
watch(() => document.documentElement.classList.contains('dark'), (newValue) => {
  updateDarkMode()
  if (chart) {
    fetchGeoData() // Reload with new theme colors
  }
}, { immediate: false })

// Watch for searchTerm changes to re-render chart with filter
watch(() => props.searchTerm, (newValue, oldValue) => {
  if (chart && cachedGraphData.value) {
    renderChart(cachedGraphData.value)
  }
}, { immediate: true, deep: true })
</script>

<style scoped>
/* Geo distribution "map panel" — console design pack. Light surface by
   default, flips to the dark ink panel under .dark (the app theme class). */
.mappanel {
  position: relative;
  border: 1px solid var(--line);
  border-radius: 18px;
  background: #eef3f2;
  overflow: hidden;
}
.mappanel.is-dark { background: #0c1418; }

.mh {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
  padding: 22px 26px;
  position: relative;
  z-index: 3;
}
.mh::after { content: ""; position: absolute; left: 0; right: 0; bottom: 0; height: 1px; background: var(--line); }
.mh .k { font-family: var(--mono); font-size: 11px; letter-spacing: .16em; text-transform: uppercase; color: var(--teal); display: block; margin-bottom: 7px; }
.mh h2 { font-size: 19px; font-weight: 700; letter-spacing: -.01em; margin: 0; color: var(--fg); }
.mh .sub { font-size: 13px; color: var(--fg-2); margin: 6px 0 0; }

.legend { display: flex; gap: 18px; align-items: center; flex-wrap: wrap; }
.legend i { display: inline-flex; align-items: center; gap: 8px; font-size: 13px; color: var(--fg-2); font-style: normal; }
.legend i .sw { width: 11px; height: 11px; border-radius: 50%; background: currentColor; box-shadow: 0 0 8px currentColor; }

.geo-chart { width: 100%; height: 70vh; min-height: 500px; }

.maphud {
  position: absolute;
  font-family: var(--mono);
  font-size: 10px;
  letter-spacing: .1em;
  color: var(--fg-4);
  z-index: 2;
  pointer-events: none;
}
.maphud.bl { left: 18px; bottom: 14px; }
.maphud.health-legend-bc {
  left: 50%;
  bottom: 14px;
  transform: translateX(-50%);
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: .06em;
  white-space: nowrap;
}
.hl-item { display: inline-flex; align-items: center; gap: 5px; }
.hl-sw { display: inline-block; width: 9px; height: 9px; border-radius: 50%; background: currentColor; box-shadow: 0 0 6px currentColor; flex-shrink: 0; }
.hl-sep { display: inline-block; width: 1px; height: 12px; background: var(--line); flex-shrink: 0; }

.geo-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  height: 70vh;
  min-height: 500px;
  text-align: center;
}
.geo-state p { font-size: 13px; color: var(--fg-3); margin: 0; }
.geo-spin { width: 44px; height: 44px; border-radius: 50%; border: 3px solid var(--line-2); border-top-color: var(--teal); animation: geospin 0.8s linear infinite; }
@keyframes geospin { to { transform: rotate(360deg); } }
.geo-err { width: 44px; height: 44px; color: var(--danger-fg); }
</style>
