<template>
  <div class="card" ref="containerRef">
    <!-- Card Header with Title and Legend -->
    <div v-if="title" class="p-6 border-b border-border">
      <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4">
        <div>
          <h3 class="text-lg font-semibold text-text">{{ title }}</h3>
          <p v-if="subtitle" class="mt-1 text-sm text-text-secondary">{{ subtitle }}</p>
        </div>
        <!-- Legend -->
        <div v-if="legendItems.length > 0" class="flex flex-wrap gap-3">
          <div
            v-for="item in legendItems"
            :key="item.name"
            class="flex items-center gap-2 px-2.5 py-1 rounded-md bg-surface-secondary/50"
          >
            <span
              class="w-3 h-3 rounded-full flex-shrink-0"
              :style="{ backgroundColor: item.color }"
            ></span>
            <span class="text-xs font-medium text-text">{{ item.name }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center p-6" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-warning-600"></div>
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
import { ref, onMounted, onUnmounted, watch } from 'vue'
import * as echarts from 'echarts'
import { apiRequest } from '@/config/api'

// Props for filtering and display
const props = defineProps({
  title: {
    type: String,
    default: 'OpenVPN Clients Global Network'
  },
  subtitle: {
    type: String,
    default: 'Geographic distribution of interfaces and connected clients'
  },
  searchTerm: {
    type: String,
    default: ''
  }
})

// Emit events for click interactions
const emit = defineEmits(['client-click', 'interface-click'])

const containerRef = ref(null)
const chartRef = ref(null)
const loading = ref(true)
const error = ref(null)
const legendItems = ref([])
const cachedGraphData = ref(null)

let chart = null
let resizeObserver = null
let intersectionObserver = null

// Dark mode detection
const isDarkMode = ref(false)

const updateDarkMode = () => {
  isDarkMode.value = document.documentElement.classList.contains('dark')
}

// OpenVPN color scheme (orange theme)
// NOTE: overlay_providers are excluded from this view (shown in OpenVPN Overlay Geo View instead)
const interfaceColors = {
  server: '#f97316',           // orange-500
  overlay: '#ea580c',          // orange-600
  unknown: '#f97316'           // orange-500
}

// Status colors
const statusColors = {
  connected: '#f59e0b',       // amber-500
  disconnected: '#ef4444'     // red-500
}

// Helper function to get client color based on connection status
const getClientColor = (client, opacity = 'DD') => {
  if (!client.is_connected) {
    return statusColors.disconnected + opacity
  }
  return statusColors.connected + opacity
}

const fetchGeoData = async () => {
  try {
    loading.value = true
    error.value = null

    // Fetch graph data from backend API (exactly like WireGuard)
    const response = await apiRequest('/api/v1/openvpn/clients/geo-graph', {
      method: 'GET'
    })

    if (!response || !response.nodes) {
      throw new Error('Invalid response format')
    }

    console.log('[OpenVPNGeoGraph] API Response:', {
      totalNodes: response.nodes.length,
      interfaces: response.nodes.filter(n => n.type === 'interface').length,
      clients: response.nodes.filter(n => n.type === 'peer').length,
      links: response.links?.length || 0
    })

    await enrichNodesWithGeolocation(response)
    console.log('[OpenVPNGeoGraph] After geolocation:', {
      nodesWithGeo: response.nodes.filter(n => n.value && n.value.length >= 2).length,
      interfacesWithGeo: response.nodes.filter(n => n.type === 'interface' && n.value && n.value.length >= 2).length
    })

    cachedGraphData.value = response
    renderChart(response)
  } catch (err) {
    console.error('[OpenVPNGeoGraph] Failed to fetch geo data:', err)
    error.value = 'Failed to load geo-location data'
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
    console.warn('[OpenVPNGeoGraph] Geolocation lookup failed:', err)
  }
}

const renderChart = (graphData) => {
  if (!chartRef.value) return

  // Initialize chart if not exists
  if (!chart) {
    chart = echarts.init(chartRef.value)
  }

  let filteredNodes = graphData.nodes
  let filteredLinks = graphData.links || []

  // Apply search filter if provided
  if (props.searchTerm && props.searchTerm.trim() !== '') {
    const searchLower = props.searchTerm.toLowerCase().trim()

    const matchingClientIds = new Set()
    const matchingInterfaceIds = new Set()

    filteredNodes.forEach(node => {
      if (node.type === 'peer') {
        const name = (node.name || '').toLowerCase()
        const ip = (node.ip || '').toLowerCase()
        const endpoint = (node.endpoint || '').toLowerCase()

        if (name.includes(searchLower) || ip.includes(searchLower) || endpoint.includes(searchLower)) {
          matchingClientIds.add(node.id)
        }
      } else if (node.type === 'interface') {
        const name = (node.name || '').toLowerCase()
        if (name.includes(searchLower)) {
          matchingInterfaceIds.add(node.id)
        }
      }
    })

    // Include interfaces connected to matching clients
    graphData.links.forEach(link => {
      if (matchingClientIds.has(link.source) || matchingClientIds.has(link.target)) {
        matchingInterfaceIds.add(link.source)
        matchingInterfaceIds.add(link.target)
      }
    })

    filteredNodes = filteredNodes.filter(node => {
      if (node.type === 'interface') return matchingInterfaceIds.has(node.id)
      if (node.type === 'peer') return matchingClientIds.has(node.id)
      return false
    })

    filteredLinks = filteredLinks.filter(link =>
      (matchingClientIds.has(link.source) || matchingInterfaceIds.has(link.source)) &&
      (matchingClientIds.has(link.target) || matchingInterfaceIds.has(link.target))
    )
  }

  // Prepare data structures
  const interfaceData = []
  const clientData = []
  const connectedLines = []
  const disconnectedLines = []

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

  // Group by location
  const interfacesByLocation = new Map()
  const clientsByLocation = new Map()

  filteredNodes.forEach(node => {
    if (!node.value || node.value.length < 2) return

    // Skip overlay_providers interfaces - they are shown in OpenVPN Overlay Geo View
    if (node.type === 'interface' && node.interface_role === 'overlay_providers') {
      return
    }

    minLon = Math.min(minLon, node.value[0])
    maxLon = Math.max(maxLon, node.value[0])
    minLat = Math.min(minLat, node.value[1])
    maxLat = Math.max(maxLat, node.value[1])

    const locationKey = `${node.value[0].toFixed(6)},${node.value[1].toFixed(6)}`

    if (node.type === 'interface') {
      if (!interfacesByLocation.has(locationKey)) {
        interfacesByLocation.set(locationKey, {
          longitude: node.value[0],
          latitude: node.value[1],
          interfaces: []
        })
      }
      interfacesByLocation.get(locationKey).interfaces.push(node)
    } else if (node.type === 'peer') {
      if (!clientsByLocation.has(locationKey)) {
        clientsByLocation.set(locationKey, {
          longitude: node.value[0],
          latitude: node.value[1],
          clients: []
        })
      }
      clientsByLocation.get(locationKey).clients.push(node)
    }
  })

  // Build interface data points and legend
  const uniqueInterfaces = new Map()

  interfacesByLocation.forEach((location) => {
    const interfaces = location.interfaces
    const interfaceCount = interfaces.length
    const primaryInterface = interfaces[0]

    interfaceData.push({
      name: interfaceCount > 1 ? `${interfaceCount} Interfaces` : primaryInterface.name,
      value: [location.longitude, location.latitude, interfaceCount],
      interfaces: interfaces,
      node: primaryInterface
    })

    interfaces.forEach(iface => {
      if (!uniqueInterfaces.has(iface.name)) {
        const role = iface.interface_role || 'server'
        const color = interfaceColors[role] || interfaceColors.unknown
        uniqueInterfaces.set(iface.name, {
          name: iface.name,
          color: color,
          role: role
        })
      }
    })
  })

  legendItems.value = Array.from(uniqueInterfaces.values()).sort((a, b) => a.name.localeCompare(b.name))

  // Build client data points
  clientsByLocation.forEach((location) => {
    const clients = location.clients
    const clientCount = clients.length
    const primaryClient = clients[0]

    clientData.push({
      name: clientCount > 1 ? `${clientCount} Clients` : primaryClient.name,
      value: [location.longitude, location.latitude, clientCount],
      clients: clients,
      node: primaryClient
    })
  })

  // Build connection lines
  filteredLinks.forEach(link => {
    const sourceNode = nodeById.get(link.source)
    const targetNode = nodeById.get(link.target)

    if (sourceNode && targetNode && sourceNode.value && targetNode.value) {
      // Skip connections to/from overlay_providers interfaces
      if (sourceNode.interface_role === 'overlay_providers' || targetNode.interface_role === 'overlay_providers') {
        return
      }

      if (sourceNode.type === 'interface' && targetNode.type === 'peer') {
        const client = targetNode
        const lineColor = client.is_connected ? statusColors.connected : statusColors.disconnected
        const lineWidth = client.is_connected ? 0.8 : 0.5
        const lineOpacity = client.is_connected ? 0.8 : 0.5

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

        if (client.is_connected) {
          connectedLines.push(lineData)
        } else {
          disconnectedLines.push(lineData)
        }
      }
    }
  })

  // Calculate zoom and center
  if (minLon === Infinity || maxLon === -Infinity) {
    minLon = -180; maxLon = 180; minLat = -60; maxLat = 80
  }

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

  let zoom = 1
  if (lonRange > 0 && latRange > 0) {
    const maxRange = Math.max(lonRange, latRange * 2)
    const calculatedZoom = 360 / maxRange
    zoom = Math.max(1, Math.min(12, calculatedZoom * 1.5))
  }

  const option = {
    tooltip: {
      trigger: 'item',
      confine: true,
      formatter: (params) => {
        const dark = document.documentElement.classList.contains('dark')
        const bgColor = dark ? 'rgba(17, 24, 39, 0.98)' : 'rgba(255, 255, 255, 0.98)'
        const borderColor = dark ? 'rgba(75, 85, 99, 0.8)' : 'rgba(229, 231, 235, 0.8)'
        const textColor = dark ? '#F9FAFB' : '#111827'
        const secondaryText = dark ? '#9CA3AF' : '#6B7280'
        const dividerColor = dark ? 'rgba(75, 85, 99, 0.5)' : 'rgba(229, 231, 235, 0.8)'
        const cardBg = dark ? 'rgba(31, 41, 55, 0.6)' : 'rgba(249, 250, 251, 0.8)'

        // Interface tooltip (grouped)
        if (params.data.interfaces && params.data.interfaces.length > 0) {
          const interfaces = params.data.interfaces
          const firstInterface = interfaces[0]
          const interfaceCount = interfaces.length

          let html = `<div style="padding: 12px; max-width: 340px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 10px; padding-bottom: 8px; border-bottom: 1px solid ${dividerColor}; color: ${textColor};">
              ${interfaceCount} OpenVPN Interface${interfaceCount > 1 ? 's' : ''}
            </div>`

          if (firstInterface.geoData) {
            html += `<div style="margin-bottom: 10px; padding: 8px; background: ${cardBg}; border-radius: 6px;">
              <div style="font-size: 12px; color: ${textColor}; font-weight: 500;">
                ${firstInterface.geoData.city}, ${firstInterface.geoData.country}
              </div>
              ${firstInterface.geoData.organization ? `<div style="font-size: 11px; color: ${secondaryText}; margin-top: 4px;">
                ${firstInterface.geoData.organization}
              </div>` : ''}
            </div>`
          }

          html += `<div style="max-height: 200px; overflow-y: auto;">`
          interfaces.forEach(iface => {
            const role = iface.interface_role || 'server'
            const roleColor = interfaceColors[role] || interfaceColors.unknown
            html += `<div style="margin-bottom: 6px; padding: 8px; background: ${cardBg}; border-radius: 6px; border-left: 3px solid ${roleColor};">
              <div style="font-weight: 600; font-size: 13px; color: ${textColor};">${iface.name}</div>
              <div style="font-size: 11px; color: ${secondaryText};">Role: ${role}</div>
            </div>`
          })
          html += `</div></div>`
          return html
        }

        // Client tooltip (grouped)
        if (params.data.clients && params.data.clients.length > 0) {
          const clients = params.data.clients
          const firstClient = clients[0]
          const clientCount = clients.length
          const connectedCount = clients.filter(c => c.is_connected).length

          let html = `<div style="padding: 12px; max-width: 340px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 10px; padding-bottom: 8px; border-bottom: 1px solid ${dividerColor}; color: ${textColor};">
              ${clientCount} OpenVPN Client${clientCount > 1 ? 's' : ''} (${connectedCount} connected)
            </div>`

          if (firstClient.geoData) {
            html += `<div style="margin-bottom: 10px; padding: 8px; background: ${cardBg}; border-radius: 6px;">
              <div style="font-size: 12px; color: ${textColor}; font-weight: 500;">
                ${firstClient.geoData.city}, ${firstClient.geoData.country}
              </div>
              ${firstClient.geoData.organization ? `<div style="font-size: 11px; color: ${secondaryText}; margin-top: 4px;">
                ${firstClient.geoData.organization}
              </div>` : ''}
            </div>`
          }

          html += `<div style="max-height: 200px; overflow-y: auto;">`
          clients.forEach(client => {
            const statusColor = client.is_connected ? statusColors.connected : statusColors.disconnected
            const statusText = client.is_connected ? 'Connected' : 'Disconnected'
            html += `<div style="margin-bottom: 6px; padding: 8px; background: ${cardBg}; border-radius: 6px; border-left: 3px solid ${statusColor};">
              <div style="font-weight: 600; font-size: 13px; color: ${textColor};">${client.name}</div>
              <div style="font-size: 11px; color: ${statusColor};">● ${statusText}</div>
              ${client.endpoint ? `<div style="font-size: 10px; color: ${secondaryText}; font-family: monospace;">${client.endpoint}</div>` : ''}
            </div>`
          })
          html += `</div></div>`
          return html
        }

        return params.name
      },
      backgroundColor: 'transparent',
      borderWidth: 0,
      padding: 0
    },
    legend: { show: false },
    backgroundColor: 'transparent',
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
        label: { show: false }
      },
      label: { show: false },
      silent: false
    },
    series: [
      // Interfaces (orange)
      {
        name: 'Interfaces',
        type: 'scatter',
        coordinateSystem: 'geo',
        data: interfaceData,
        symbolSize: (params) => {
          if (!params || !params.data || !params.data.value) return 18
          const count = params.data.value[2] || 1
          return Math.min(18 + (count - 1) * 8, 50)
        },
        itemStyle: {
          color: (params) => {
            if (!params || !params.data || !params.data.node) return interfaceColors.unknown + 'DD'
            const node = params.data.node
            const role = node.interface_role || 'server'
            return (interfaceColors[role] || interfaceColors.unknown) + 'DD'
          },
          shadowBlur: 8,
          shadowColor: (params) => {
            const node = params.data?.node
            const role = node?.interface_role || 'server'
            return (interfaceColors[role] || interfaceColors.unknown) + '66'
          }
        },
        emphasis: {
          itemStyle: {
            color: (params) => {
              const node = params.data?.node
              const role = node?.interface_role || 'server'
              return interfaceColors[role] || interfaceColors.unknown
            },
            shadowBlur: 16
          }
        }
      },
      // Clients (amber/red based on status)
      {
        name: 'Clients',
        type: 'scatter',
        coordinateSystem: 'geo',
        data: clientData,
        symbolSize: (val, params) => {
          if (params.data.clients && params.data.clients.length > 0) {
            const clientCount = params.data.clients.length
            const connectedCount = params.data.clients.filter(c => c.is_connected).length
            const baseSize = connectedCount > 0 ? 14 : 8
            return baseSize + Math.min(clientCount * 3, 26)
          }
          const node = params.data.node
          return node && node.is_connected ? 14 : 8
        },
        itemStyle: {
          color: (params) => {
            if (params.data.clients && params.data.clients.length > 0) {
              const clients = params.data.clients
              const connectedClients = clients.filter(c => c.is_connected)
              if (connectedClients.length === 0) {
                return statusColors.disconnected + 'DD'
              }
              return statusColors.connected + 'DD'
            }
            const node = params.data.node
            return getClientColor(node, 'DD')
          },
          shadowBlur: 6,
          shadowColor: (params) => {
            if (params.data.clients && params.data.clients.length > 0) {
              const clients = params.data.clients
              const connectedClients = clients.filter(c => c.is_connected)
              if (connectedClients.length === 0) {
                return statusColors.disconnected + '40'
              }
              return statusColors.connected + '40'
            }
            const node = params.data.node
            return getClientColor(node, '40')
          }
        },
        emphasis: {
          itemStyle: {
            color: (params) => {
              if (params.data.clients && params.data.clients.length > 0) {
                const clients = params.data.clients
                const connectedClients = clients.filter(c => c.is_connected)
                if (connectedClients.length === 0) {
                  return statusColors.disconnected
                }
                return statusColors.connected
              }
              const node = params.data.node
              return getClientColor(node, '')
            },
            shadowBlur: 12
          }
        }
      },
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
      }
    ]
  }

  chart.setOption(option, { notMerge: true })

  // Click handlers
  chart.off('click')
  chart.on('click', (params) => {
    if (params.seriesName === 'Clients') {
      if (params.data.clients && params.data.clients.length > 0) {
        if (params.data.clients.length === 1) {
          emit('client-click', params.data.clients[0])
        } else {
          emit('client-click', params.data.clients[0], params.data.clients)
        }
      } else if (params.data.node) {
        emit('client-click', params.data.node)
      }
    } else if (params.seriesName === 'Interfaces') {
      if (params.data.interfaces && params.data.interfaces.length > 0) {
        if (params.data.interfaces.length === 1) {
          emit('interface-click', params.data.interfaces[0])
        } else {
          emit('interface-click', params.data.interfaces[0], params.data.interfaces)
        }
      } else if (params.data.node) {
        emit('interface-click', params.data.node)
      }
    }
  })
}

const handleResize = () => {
  if (chart) chart.resize()
}

onMounted(async () => {
  console.log('[OpenVPNGeoGraph] Mounted with props:', { title: props.title, searchTerm: props.searchTerm })
  updateDarkMode()

  // Load world map GeoJSON
  try {
    const response = await fetch('/world.json')
    if (!response.ok) {
      throw new Error(`Failed to fetch world map: ${response.status}`)
    }
    const worldJson = await response.json()
    echarts.registerMap('world', worldJson)
    console.log('[OpenVPNGeoGraph] World map registered')
  } catch (err) {
    console.error('[OpenVPNGeoGraph] Failed to load world map:', err)
    error.value = 'Failed to load world map data'
    loading.value = false
    return
  }

  await fetchGeoData()

  // Resize observer
  if (containerRef.value) {
    resizeObserver = new ResizeObserver(() => {
      if (chart) chart.resize()
    })
    resizeObserver.observe(containerRef.value)
  }

  // IntersectionObserver to detect when component becomes visible (e.g., tab switch)
  // This fixes the chart size bug when switching away from and back to this tab
  intersectionObserver = new IntersectionObserver((entries) => {
    entries.forEach((entry) => {
      if (entry.isIntersecting && chart) {
        // Small delay to ensure DOM has fully rendered
        setTimeout(() => {
          chart.resize()
        }, 100)
      }
    })
  }, { threshold: 0.1 })

  if (containerRef.value) {
    intersectionObserver.observe(containerRef.value)
  }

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
  if (intersectionObserver) {
    intersectionObserver.disconnect()
  }
  window.removeEventListener('resize', handleResize)
})

// Watch for search term changes
watch(() => props.searchTerm, (newValue, oldValue) => {
  console.log('[OpenVPNGeoGraph] searchTerm changed:', { newValue, oldValue })
  if (chart && cachedGraphData.value) {
    renderChart(cachedGraphData.value)
  }
}, { immediate: true })

// Watch for theme changes
watch(() => document.documentElement.classList.contains('dark'), () => {
  updateDarkMode()
  if (chart && cachedGraphData.value) {
    renderChart(cachedGraphData.value)
  }
})
</script>
