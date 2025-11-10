<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6" ref="containerRef">
    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
        <p class="mt-4 text-sm text-gray-600 dark:text-gray-400">Loading geo-location data...</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="flex items-center justify-center" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <svg class="mx-auto h-12 w-12 text-red-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
        </svg>
        <p class="mt-4 text-sm text-gray-600 dark:text-gray-400">{{ error }}</p>
      </div>
    </div>

    <!-- Chart -->
    <div v-show="!loading && !error" ref="chartRef" class="w-full" style="height: 70vh; min-height: 500px;"></div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import * as echarts from 'echarts'
import { apiRequest } from '@/config/api'

const containerRef = ref(null)
const chartRef = ref(null)
const loading = ref(true)
const error = ref(null)

let chart = null
let resizeObserver = null

// Dark mode detection
const isDarkMode = ref(false)

// Check dark mode
const updateDarkMode = () => {
  isDarkMode.value = document.documentElement.classList.contains('dark')
}

// Interface type colors
const interfaceColors = {
  server: '#3b82f6',    // blue-500
  routing: '#8b5cf6',   // purple-500
  overlay: '#10b981',   // green-500
  unknown: '#6b7280'    // gray-500
}

const fetchGeoData = async () => {
  try {
    loading.value = true
    error.value = null

    const response = await apiRequest('/api/v1/peers/geo-graph', {
      method: 'GET'
    })

    if (!response || !response.nodes) {
      throw new Error('Invalid response format')
    }

    console.log('[PeersGeoGraph] API Response:', {
      totalNodes: response.nodes.length,
      agents: response.nodes.filter(n => n.type === 'agent').length,
      interfaces: response.nodes.filter(n => n.type === 'interface').length,
      peers: response.nodes.filter(n => n.type === 'peer').length,
      interfaceDetails: response.nodes.filter(n => n.type === 'interface').map(n => ({
        id: n.id,
        name: n.name,
        ip: n.ip,
        type: n.interface_type,
        role: n.interface_role
      }))
    })

    await enrichNodesWithGeolocation(response)
    console.log('[PeersGeoGraph] After geolocation:', {
      nodesWithGeo: response.nodes.filter(n => n.value && n.value.length >= 2).length,
      interfacesWithGeo: response.nodes.filter(n => n.type === 'interface' && n.value && n.value.length >= 2).length
    })
    renderChart(response)
  } catch (err) {
    console.error('[PeersGeoGraph] Failed to fetch geo data:', err)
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

  // Prepare scatter data grouped by type
  const agentData = []
  const interfaceData = []
  const peerData = []
  const connectionLines = []

  // Track bounding box for intelligent zoom
  let minLon = Infinity, maxLon = -Infinity
  let minLat = Infinity, maxLat = -Infinity

  // Create node lookup by ID
  const nodeById = new Map()
  graphData.nodes.forEach(node => {
    if (node.value && node.value.length >= 2) {
      nodeById.set(node.id, node)
    }
  })

  // Group peers by location (rounded to avoid floating point differences)
  const peersByLocation = new Map()

  graphData.nodes.forEach(node => {
    // Skip nodes without geolocation
    if (!node.value || node.value.length < 2) return

    // Update bounding box
    minLon = Math.min(minLon, node.value[0])
    maxLon = Math.max(maxLon, node.value[0])
    minLat = Math.min(minLat, node.value[1])
    maxLat = Math.max(maxLat, node.value[1])

    if (node.type === 'agent') {
      const point = {
        name: node.name,
        value: [...node.value, 1],
        node: node
      }
      agentData.push(point)
    } else if (node.type === 'interface') {
      const point = {
        name: node.name,
        value: [...node.value, 1],
        node: node
      }
      interfaceData.push(point)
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

  // Create peer data points with grouped peers
  peersByLocation.forEach((location) => {
    const peers = location.peers
    const peerCount = peers.length

    // Primary peer (for display name)
    const primaryPeer = peers[0]

    const point = {
      name: peerCount > 1 ? `${peerCount} Peers` : primaryPeer.name,
      value: [location.longitude, location.latitude, peerCount],
      peers: peers, // Store all peers for this location
      node: primaryPeer // For backward compatibility
    }
    peerData.push(point)
  })

  // Build connection lines from interfaces to peers
  graphData.links.forEach(link => {
    const sourceNode = nodeById.get(link.source)
    const targetNode = nodeById.get(link.target)

    if (sourceNode && targetNode && sourceNode.value && targetNode.value) {
      // Draw lines from interface to peer
      if (sourceNode.type === 'interface' && targetNode.type === 'peer') {
        // Get interface color for the line
        const role = sourceNode.interface_role || sourceNode.interface_type || 'unknown'
        const baseColor = interfaceColors[role] || interfaceColors.unknown

        connectionLines.push({
          coords: [
            [sourceNode.value[0], sourceNode.value[1]],
            [targetNode.value[0], targetNode.value[1]]
          ],
          lineStyle: {
            color: targetNode.is_connected ? baseColor + '40' : 'rgba(156, 163, 175, 0.15)',
            width: targetNode.is_connected ? 1.5 : 0.8,
            curveness: 0.2
          }
        })
      }
    }
  })

  // Calculate intelligent zoom and center
  const centerLon = (minLon + maxLon) / 2
  const centerLat = (minLat + maxLat) / 2
  const lonRange = maxLon - minLon
  const latRange = maxLat - minLat

  // Calculate zoom level (higher zoom for smaller area)
  // Add 20% padding around data points
  const padding = 1.2
  const effectiveRange = Math.max(lonRange, latRange) * padding
  const baseZoom = effectiveRange > 0 ? 180 / effectiveRange : 5
  const zoom = Math.min(Math.max(baseZoom, 2), 20) // Clamp between 2 and 20

  const option = {
    title: {
      text: 'VPN Peers Global Network',
      subtext: 'Geographic distribution of agents, interfaces, and peers',
      left: 'center',
      top: 20,
      textStyle: {
        color: isDarkMode.value ? '#F9FAFB' : '#111827',
        fontSize: 20,
        fontWeight: 'bold'
      },
      subtextStyle: {
        color: isDarkMode.value ? '#9CA3AF' : '#6B7280',
        fontSize: 12
      }
    },
    tooltip: {
      trigger: 'item',
      formatter: (params) => {
        // Check if this is a grouped peer location
        if (params.data.peers && params.data.peers.length > 0) {
          const peers = params.data.peers
          const firstPeer = peers[0]
          const peerCount = peers.length

          let html = `<div style="padding: 8px; max-width: 300px;">
            <div style="font-weight: bold; margin-bottom: 8px; border-bottom: 1px solid #e5e7eb; padding-bottom: 4px;">
              ${peerCount} Peer${peerCount > 1 ? 's' : ''} at this location
            </div>`

          // Show location info from first peer
          if (firstPeer.geoData) {
            html += `<div style="color: #6b7280; font-size: 11px; margin-bottom: 8px;">
              <div>Location: ${firstPeer.geoData.city}, ${firstPeer.geoData.country}</div>`
            if (firstPeer.geoData.organization) {
              html += `<div>ISP: ${firstPeer.geoData.organization}</div>`
            }
            html += `</div>`
          }

          // List all peers
          html += `<div style="margin-top: 8px; border-top: 1px solid #e5e7eb; padding-top: 8px;">`
          peers.forEach((peer, idx) => {
            const status = peer.is_connected ? 'Connected' : 'Disconnected'
            const statusColor = peer.is_connected ? '#10b981' : '#ef4444'
            const statusIcon = peer.is_connected ? '●' : '○'

            html += `<div style="margin-bottom: 6px; padding: 4px; background: ${isDarkMode.value ? '#1f2937' : '#f9fafb'}; border-radius: 4px;">
              <div style="font-weight: 500; font-size: 12px;">
                <span style="color: ${statusColor};">${statusIcon}</span> ${peer.name}
              </div>
              <div style="color: #6b7280; font-size: 10px; margin-top: 2px;">
                ${peer.peer_type || 'client'} • ${peer.endpoint || 'No endpoint'}
              </div>
            </div>`
          })
          html += `</div></div>`
          return html
        }

        // Single node tooltip (agent/interface/single peer)
        const node = params.data.node
        if (!node) return params.name

        let html = `<div style="padding: 8px;">
          <div style="font-weight: bold; margin-bottom: 4px;">${node.name}</div>
          <div style="color: #6b7280; font-size: 11px;">Type: ${node.type}</div>`

        if (node.ip) {
          html += `<div style="color: #6b7280; font-size: 11px;">IP: ${node.ip}</div>`
        }

        if (node.geoData) {
          html += `<div style="color: #6b7280; font-size: 11px;">Location: ${node.geoData.city}, ${node.geoData.country}</div>`
          if (node.geoData.organization) {
            html += `<div style="color: #6b7280; font-size: 11px;">ISP: ${node.geoData.organization}</div>`
          }
        }

        if (node.type === 'peer' && node.is_connected !== undefined) {
          const status = node.is_connected ? 'Connected' : 'Disconnected'
          const color = node.is_connected ? '#10b981' : '#ef4444'
          html += `<div style="color: ${color}; font-size: 11px; font-weight: 500;">Status: ${status}</div>`
        }

        if (node.type === 'interface') {
          const role = node.interface_role || node.interface_type || 'unknown'
          html += `<div style="color: #6b7280; font-size: 11px;">Role: ${role}</div>`
        }

        if (node.type === 'peer' && node.peer_type) {
          html += `<div style="color: #6b7280; font-size: 11px;">Peer Type: ${node.peer_type}</div>`
        }

        html += `</div>`
        return html
      },
      backgroundColor: isDarkMode.value ? 'rgba(0, 0, 0, 0.9)' : 'rgba(255, 255, 255, 0.9)',
      borderColor: isDarkMode.value ? '#444' : '#ddd',
      textStyle: {
        color: isDarkMode.value ? '#fff' : '#333'
      }
    },
    legend: {
      orient: 'vertical',
      left: 'left',
      top: 100,
      data: ['Agents', 'Interfaces', 'Peers'],
      textStyle: {
        color: isDarkMode.value ? '#D1D5DB' : '#374151',
        fontSize: 11
      }
    },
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
      // Agents (like Security Map - red with transparency)
      {
        name: 'Agents',
        type: 'scatter',
        coordinateSystem: 'geo',
        data: agentData,
        symbolSize: 25,
        itemStyle: {
          color: 'rgba(220, 38, 38, 0.85)', // Red like Security Map
          shadowBlur: 10,
          shadowColor: 'rgba(220, 38, 38, 0.5)'
        },
        emphasis: {
          itemStyle: {
            color: 'rgba(220, 38, 38, 1)',
            shadowBlur: 20,
            shadowColor: 'rgba(220, 38, 38, 0.8)'
          }
        }
      },
      // Interfaces (blue/purple/green based on role, like Security Map style)
      {
        name: 'Interfaces',
        type: 'scatter',
        coordinateSystem: 'geo',
        data: interfaceData,
        symbolSize: 18,
        itemStyle: {
          color: (params) => {
            const node = params.data.node
            const role = node.interface_role || node.interface_type || 'unknown'
            const baseColor = interfaceColors[role] || interfaceColors.unknown
            // Add transparency like Security Map
            return baseColor + 'DD' // ~87% opacity
          },
          shadowBlur: 8,
          shadowColor: (params) => {
            const node = params.data.node
            const role = node.interface_role || node.interface_type || 'unknown'
            const baseColor = interfaceColors[role] || interfaceColors.unknown
            return baseColor + '66' // ~40% opacity for shadow
          }
        },
        emphasis: {
          itemStyle: {
            color: (params) => {
              const node = params.data.node
              const role = node.interface_role || node.interface_type || 'unknown'
              return interfaceColors[role] || interfaceColors.unknown
            },
            shadowBlur: 16
          }
        }
      },
      // Peers (colored by their interface)
      {
        name: 'Peers',
        type: 'scatter',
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
          color: (params) => {
            // Grouped peers
            if (params.data.peers && params.data.peers.length > 0) {
              const peers = params.data.peers
              const connectedPeers = peers.filter(p => p.is_connected)

              if (connectedPeers.length === 0) {
                return isDarkMode.value ? 'rgba(107, 114, 128, 0.4)' : 'rgba(156, 163, 175, 0.4)'
              }

              // Use color from first connected peer's interface
              const firstConnected = connectedPeers[0]
              const role = firstConnected.interface_role || firstConnected.interface_type || 'unknown'
              const baseColor = interfaceColors[role] || interfaceColors.unknown
              return baseColor + 'DD' // ~87% opacity
            }

            // Single peer
            const node = params.data.node
            if (!node.is_connected) {
              return isDarkMode.value ? 'rgba(107, 114, 128, 0.4)' : 'rgba(156, 163, 175, 0.4)'
            }
            const role = node.interface_role || node.interface_type || 'unknown'
            const baseColor = interfaceColors[role] || interfaceColors.unknown
            return baseColor + 'DD'
          },
          shadowBlur: 6,
          shadowColor: (params) => {
            // Grouped peers
            if (params.data.peers && params.data.peers.length > 0) {
              const peers = params.data.peers
              const connectedPeers = peers.filter(p => p.is_connected)

              if (connectedPeers.length === 0) {
                return isDarkMode.value ? 'rgba(107, 114, 128, 0.2)' : 'rgba(156, 163, 175, 0.2)'
              }

              const firstConnected = connectedPeers[0]
              const role = firstConnected.interface_role || firstConnected.interface_type || 'unknown'
              const baseColor = interfaceColors[role] || interfaceColors.unknown
              return baseColor + '40' // ~25% opacity
            }

            // Single peer
            const node = params.data.node
            if (!node.is_connected) {
              return isDarkMode.value ? 'rgba(107, 114, 128, 0.2)' : 'rgba(156, 163, 175, 0.2)'
            }
            const role = node.interface_role || node.interface_type || 'unknown'
            const baseColor = interfaceColors[role] || interfaceColors.unknown
            return baseColor + '40'
          }
        },
        emphasis: {
          itemStyle: {
            color: (params) => {
              // Grouped peers
              if (params.data.peers && params.data.peers.length > 0) {
                const peers = params.data.peers
                const connectedPeers = peers.filter(p => p.is_connected)

                if (connectedPeers.length === 0) {
                  return isDarkMode.value ? 'rgba(107, 114, 128, 0.6)' : 'rgba(156, 163, 175, 0.6)'
                }

                const firstConnected = connectedPeers[0]
                const role = firstConnected.interface_role || firstConnected.interface_type || 'unknown'
                return interfaceColors[role] || interfaceColors.unknown
              }

              // Single peer
              const node = params.data.node
              if (!node.is_connected) {
                return isDarkMode.value ? 'rgba(107, 114, 128, 0.6)' : 'rgba(156, 163, 175, 0.6)'
              }
              const role = node.interface_role || node.interface_type || 'unknown'
              return interfaceColors[role] || interfaceColors.unknown
            },
            shadowBlur: 12
          }
        }
      },
      // Connection lines from peers to interfaces (curved, no animation)
      {
        name: 'Connections',
        type: 'lines',
        coordinateSystem: 'geo',
        zlevel: 1,
        effect: {
          show: false // No animation
        },
        lineStyle: {
          opacity: 0.6
        },
        data: connectionLines
      }
    ]
  }

  chart.setOption(option)
}

onMounted(async () => {
  // Update dark mode status
  updateDarkMode()

  // Load world map GeoJSON data (same as GeoMap.vue in SecurityView)
  try {
    const response = await fetch('/world.json')
    if (!response.ok) {
      throw new Error(`Failed to fetch world map: ${response.status}`)
    }
    const worldJson = await response.json()
    echarts.registerMap('world', worldJson)
    console.log('[PeersGeoGraph] World map successfully registered')
  } catch (err) {
    console.error('[PeersGeoGraph] Failed to load world map:', err)
    error.value = 'Failed to load world map data'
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
</script>
