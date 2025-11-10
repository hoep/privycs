<template>
  <div class="w-full h-full bg-white dark:bg-gray-900" ref="containerRef">
    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center h-full">
      <div class="text-center">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        <p class="mt-4 text-sm text-gray-600 dark:text-gray-400">Loading geo-location data...</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="flex items-center justify-center h-full">
      <div class="text-center">
        <svg class="mx-auto h-12 w-12 text-red-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
        </svg>
        <p class="mt-4 text-sm text-gray-600 dark:text-gray-400">{{ error }}</p>
      </div>
    </div>

    <!-- Chart -->
    <div v-show="!loading && !error" ref="chartRef" class="w-full h-full"></div>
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

    await enrichNodesWithGeolocation(response)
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

  graphData.nodes.forEach(node => {
    // Skip nodes without geolocation
    if (!node.value || node.value.length < 2) return

    const point = {
      name: node.name,
      value: [...node.value, 1], // [longitude, latitude, count]
      node: node // store full node data for tooltip
    }

    // Update bounding box
    minLon = Math.min(minLon, node.value[0])
    maxLon = Math.max(maxLon, node.value[0])
    minLat = Math.min(minLat, node.value[1])
    maxLat = Math.max(maxLat, node.value[1])

    if (node.type === 'agent') {
      agentData.push(point)
    } else if (node.type === 'interface') {
      interfaceData.push(point)
    } else if (node.type === 'peer') {
      peerData.push(point)
    }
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
      backgroundColor: isDarkMode.value ? 'rgba(31, 41, 55, 0.95)' : 'rgba(255, 255, 255, 0.95)',
      borderColor: isDarkMode.value ? '#374151' : '#E5E7EB',
      textStyle: {
        color: isDarkMode.value ? '#F9FAFB' : '#111827'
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
    backgroundColor: isDarkMode.value ? '#111827' : '#FFFFFF',
    geo: {
      map: 'world',
      roam: true,
      zoom: zoom,
      center: [centerLon, centerLat],
      itemStyle: {
        areaColor: isDarkMode.value ? '#1F2937' : '#F9FAFB',
        borderColor: isDarkMode.value ? '#374151' : '#E5E7EB',
        borderWidth: 0.5
      },
      emphasis: {
        itemStyle: {
          areaColor: isDarkMode.value ? '#374151' : '#F3F4F6',
          borderColor: isDarkMode.value ? '#4B5563' : '#D1D5DB'
        },
        label: {
          show: false
        }
      },
      label: {
        show: false
      },
      // Make oceans/seas very light (almost white)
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
          const node = params.data.node
          return node.is_connected ? 14 : 8
        },
        itemStyle: {
          color: (params) => {
            const node = params.data.node
            if (!node.is_connected) {
              return isDarkMode.value ? 'rgba(107, 114, 128, 0.4)' : 'rgba(156, 163, 175, 0.4)'
            }
            // Use interface color
            const role = node.interface_role || node.interface_type || 'unknown'
            const baseColor = interfaceColors[role] || interfaceColors.unknown
            return baseColor + 'DD' // ~87% opacity
          },
          shadowBlur: 6,
          shadowColor: (params) => {
            const node = params.data.node
            if (!node.is_connected) {
              return isDarkMode.value ? 'rgba(107, 114, 128, 0.2)' : 'rgba(156, 163, 175, 0.2)'
            }
            const role = node.interface_role || node.interface_type || 'unknown'
            const baseColor = interfaceColors[role] || interfaceColors.unknown
            return baseColor + '40' // ~25% opacity
          }
        },
        emphasis: {
          itemStyle: {
            color: (params) => {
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
