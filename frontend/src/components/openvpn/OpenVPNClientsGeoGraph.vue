<template>
  <div class="mappanel" :class="{ 'is-dark': isDarkMode }" ref="containerRef">
    <!-- Header: mono kicker + title + legend -->
    <div class="mh">
      <div>
        <span class="k">[ GEOGRAPHIC DISTRIBUTION ]</span>
        <h2>{{ title || 'OpenVPN Clients Global Network' }}</h2>
        <p v-if="subtitle" class="sub">{{ subtitle }}</p>
      </div>
      <div v-if="legendItems.length > 0" class="legend">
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
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted, onUnmounted, watch } from 'vue'
import * as echarts from 'echarts'
import { apiRequest } from '@/config/api'

// Props for filtering and display
const props = defineProps({
  title: {
    type: String,
    default: tr('OpenVPN Clients Global Network')
  },
  subtitle: {
    type: String,
    default: tr('Geographic distribution of interfaces and connected clients')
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

// OpenVPN brand color. The ECharts canvas needs a concrete hex (CSS vars don't
// resolve there), so this mirrors --color-proto-openvpn exactly.
const OPENVPN_COLOR = '#EA7E20'

// Interface colors (OpenVPN brand orange).
// NOTE: overlay_providers are excluded from this view (shown in OpenVPN Overlay Geo View instead)
const interfaceColors = {
  server: OPENVPN_COLOR,
  overlay: OPENVPN_COLOR,
  unknown: OPENVPN_COLOR
}

// Status colors
const statusColors = {
  connected: OPENVPN_COLOR,   // OpenVPN brand orange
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
      throw new Error(tr('Invalid response format'))
    }


    await enrichNodesWithGeolocation(response)

    cachedGraphData.value = response
    renderChart(response)
  } catch (err) {
    console.error('[OpenVPNGeoGraph] Failed to fetch geo data:', err)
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
      name: interfaceCount > 1 ? tr('{0} Interfaces', [interfaceCount]) : primaryInterface.name,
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
      name: clientCount > 1 ? tr('{0} Clients', [clientCount]) : primaryClient.name,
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
              ${tr('{0} OpenVPN Interface{1}', [interfaceCount, interfaceCount > 1 ? 's' : ''])}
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
              <div style="font-size: 11px; color: ${secondaryText};">${tr('Role:')} ${role}</div>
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
              ${tr('{0} OpenVPN Client{1} ({2} connected)', [clientCount, clientCount > 1 ? 's' : '', connectedCount])}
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
            const statusText = client.is_connected ? tr('Connected') : tr('Disconnected')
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
        areaColor: isDarkMode.value ? '#2b3a47' : '#c2cfcb',
        borderColor: isDarkMode.value ? 'rgba(255,255,255,.06)' : 'rgba(12,44,42,.18)',
        borderWidth: 1
      },
      emphasis: {
        itemStyle: {
          areaColor: isDarkMode.value ? '#33454f' : '#b3c2bd'
        },
        label: { show: false }
      },
      label: { show: false },
      // Hide Antarctica for a cleaner world frame (matches design pack)
      regions: [{ name: tr('Antarctica'), itemStyle: { opacity: 0 }, emphasis: { itemStyle: { opacity: 0 } } }],
      silent: false
    },
    series: [
      // Interfaces (OpenVPN orange) — ripple effectScatter
      {
        name: tr('Interfaces'),
        type: 'effectScatter',
        rippleEffect: { brushType: 'stroke', scale: 4 },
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
      // Clients (orange/red based on status) — ripple effectScatter
      {
        name: tr('Clients'),
        type: 'effectScatter',
        rippleEffect: { brushType: 'stroke', scale: 2.8 },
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
        name: tr('Disconnected'),
        type: 'lines',
        coordinateSystem: 'geo',
        zlevel: 1,
        effect: { show: false },
        lineStyle: { opacity: 0.4 },
        data: disconnectedLines
      },
      // Connected lines (with animation)
      {
        name: tr('Connected'),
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
    if (params.seriesName === tr('Clients')) {
      if (params.data.clients && params.data.clients.length > 0) {
        if (params.data.clients.length === 1) {
          emit('client-click', params.data.clients[0])
        } else {
          emit('client-click', params.data.clients[0], params.data.clients)
        }
      } else if (params.data.node) {
        emit('client-click', params.data.node)
      }
    } else if (params.seriesName === tr('Interfaces')) {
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
  updateDarkMode()

  // Load world map GeoJSON
  try {
    const response = await fetch('/world.json')
    if (!response.ok) {
      throw new Error(tr('Failed to fetch world map: {0}', [response.status]))
    }
    const worldJson = await response.json()
    echarts.registerMap('world', worldJson)
  } catch (err) {
    console.error('[OpenVPNGeoGraph] Failed to load world map:', err)
    error.value = tr('Failed to load world map data')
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
