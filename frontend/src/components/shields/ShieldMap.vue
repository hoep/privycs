<template>
  <div class="relative h-full w-full rounded-lg overflow-hidden border border-border bg-surface">
    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center h-full">
      <div class="text-center">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 dark:border-info-400"></div>
        <p class="mt-4 text-sm text-text-secondary">Loading map data...</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="flex items-center justify-center h-full">
      <div class="text-center">
        <svg class="mx-auto h-12 w-12 text-error-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
        </svg>
        <p class="mt-4 text-sm text-text-secondary">{{ error }}</p>
      </div>
    </div>

    <!-- Chart Container -->
    <div v-show="!loading && !error" ref="chartRef" class="w-full h-full"></div>

    <!-- Connection Count Badge -->
    <div class="absolute top-4 left-4 z-[1000] card-lg border border-border px-4 py-2">
      <div class="flex items-center space-x-2">
        <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
        <span class="text-sm font-medium text-text">
          {{ connections.length }} Active Shields
        </span>
      </div>
    </div>

    <!-- Legend (smaller, without box, bottom edge) -->
    <div class="absolute bottom-0 left-0 right-0 z-[1000] bg-gradient-to-t from-surface/90 to-transparent px-4 py-2">
      <div class="flex items-center justify-center space-x-4 text-xs">
        <div v-for="(item, index) in legendItems" :key="index" class="flex items-center space-x-1.5">
          <div class="w-2 h-2 rounded-full" :style="{ backgroundColor: item.color }"></div>
          <span class="text-text-secondary font-medium">{{ item.label }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import * as echarts from 'echarts'
import { useTheme } from '@/composables/useTheme'

const props = defineProps({
  connections: {
    type: Array,
    required: true,
    default: () => []
  },
  selectedConnection: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['connection-click'])

const { isDark } = useTheme()
const chartRef = ref(null)
const loading = ref(true)
const error = ref(null)

let chartInstance = null

// Legend items (same as Leaflet version)
const legendItems = [
  { color: '#10b981', label: tr('< 50ms (Excellent)') },
  { color: '#f59e0b', label: tr('50-100ms (Good)') },
  { color: '#f97316', label: tr('100-200ms (Acceptable)') },
  { color: '#ef4444', label: tr('> 200ms (Poor)') }
]

// Get color based on latency (same as Leaflet version)
function getLatencyColor(latencyMs) {
  if (latencyMs < 50) return '#10b981'  // green
  if (latencyMs < 100) return '#f59e0b' // yellow
  if (latencyMs < 200) return '#f97316' // orange
  return '#ef4444' // red
}

// Initialize map
async function initMap() {
  try {
    loading.value = true
    error.value = null

    // Load world map GeoJSON (same as PeersGeoGraph.vue)
    const response = await fetch('/world.json')
    if (!response.ok) {
      throw new Error(tr('Failed to fetch world map: {0}', [response.status]))
    }

    const worldGeoJSON = await response.json()
    echarts.registerMap('world', worldGeoJSON)

  } catch (err) {
    console.error('[ShieldMap] Failed to load world map:', err)
    error.value = tr('Failed to load world map data')
  } finally {
    loading.value = false
  }
}

// Create/Update chart
function createChart() {
  if (!chartRef.value || loading.value || error.value) return

  // Initialize chart if not exists
  if (!chartInstance) {
    chartInstance = echarts.init(chartRef.value, isDark.value ? 'dark' : undefined)
  }

  // Prepare data for ECharts
  const clientData = []
  const exitData = []
  const connectionLines = []

  // Calculate bounds for intelligent zoom
  let minLon = Infinity, maxLon = -Infinity
  let minLat = Infinity, maxLat = -Infinity

  // Group clients by location to create circle layouts for peers at same location
  const clientsByLocation = new Map()
  const exitsByLocation = new Map()

  // Helper to check if coordinates are valid (not null/undefined AND not both 0,0)
  const hasValidCoords = (lat, lon) => {
    return lat != null && lon != null && !(lat === 0 && lon === 0)
  }

  props.connections.forEach(conn => {
    if (hasValidCoords(conn.client_latitude, conn.client_longitude)) {
      const locationKey = `${conn.client_latitude.toFixed(4)},${conn.client_longitude.toFixed(4)}`
      if (!clientsByLocation.has(locationKey)) {
        clientsByLocation.set(locationKey, [])
      }
      clientsByLocation.get(locationKey).push(conn)
    }

    if (hasValidCoords(conn.exit_latitude, conn.exit_longitude)) {
      const exitKey = `${conn.exit_latitude.toFixed(4)},${conn.exit_longitude.toFixed(4)}`
      if (!exitsByLocation.has(exitKey)) {
        exitsByLocation.set(exitKey, [])
      }
      exitsByLocation.get(exitKey).push(conn)
    }
  })

  // Create individual markers for each peer, arranged in circle if multiple at same location
  clientsByLocation.forEach((conns, locationKey) => {
    const baseLat = conns[0].client_latitude
    const baseLon = conns[0].client_longitude

    minLon = Math.min(minLon, baseLon)
    maxLon = Math.max(maxLon, baseLon)
    minLat = Math.min(minLat, baseLat)
    maxLat = Math.max(maxLat, baseLat)

    if (conns.length === 1) {
      // Single peer - place at exact location
      const conn = conns[0]
      const latencyColor = getLatencyColor(conn.latency_ms || 0)

      clientData.push({
        name: conn.peer_name || tr('Unknown Client'),
        value: [baseLon, baseLat],
        itemStyle: {
          color: latencyColor + 'DD',
          shadowBlur: 8,
          shadowColor: latencyColor + '66'
        },
        connection: conn,
        tooltip: {
          client_city: conn.client_city,
          client_country: conn.client_country_name,
          latency_ms: conn.latency_ms
        }
      })
    } else {
      // Multiple peers - arrange in circle
      const radius = 0.08 // degrees offset for circle layout
      const angleStep = (2 * Math.PI) / conns.length

      conns.forEach((conn, index) => {
        const latencyColor = getLatencyColor(conn.latency_ms || 0)
        const angle = index * angleStep
        const offsetLon = Math.cos(angle) * radius
        const offsetLat = Math.sin(angle) * radius

        clientData.push({
          name: conn.peer_name || tr('Unknown Client'),
          value: [baseLon + offsetLon, baseLat + offsetLat],
          itemStyle: {
            color: latencyColor + 'DD',
            shadowBlur: 8,
            shadowColor: latencyColor + '66'
          },
          connection: conn,
          tooltip: {
            client_city: conn.client_city,
            client_country: conn.client_country_name,
            latency_ms: conn.latency_ms,
            peers_at_location: conns.length
          }
        })

        // Update bounds for offsetted positions
        minLon = Math.min(minLon, baseLon + offsetLon)
        maxLon = Math.max(maxLon, baseLon + offsetLon)
        minLat = Math.min(minLat, baseLat + offsetLat)
        maxLat = Math.max(maxLat, baseLat + offsetLat)
      })
    }
  })

  // Create exit point markers (deduplicated by location)
  exitsByLocation.forEach((conns, locationKey) => {
    const baseLat = conns[0].exit_latitude
    const baseLon = conns[0].exit_longitude

    minLon = Math.min(minLon, baseLon)
    maxLon = Math.max(maxLon, baseLon)
    minLat = Math.min(minLat, baseLat)
    maxLat = Math.max(maxLat, baseLat)

    // Use first connection for exit point info
    const conn = conns[0]
    exitData.push({
      name: conn.exit_peer_name || tr('Unknown Exit'),
      value: [baseLon, baseLat],
      itemStyle: {
        color: '#3b82f6DD',
        shadowBlur: 8,
        shadowColor: '#3b82f666'
      },
      connection: conn,
      tooltip: {
        exit_city: conn.exit_city,
        exit_country: conn.exit_country_name,
        connections_count: conns.length
      }
    })
  })

  // Create connection lines from each client to its exit point
  clientData.forEach((clientPoint) => {
    const conn = clientPoint.connection
    const latencyColor = getLatencyColor(conn.latency_ms || 0)

    if (hasValidCoords(conn.exit_latitude, conn.exit_longitude)) {
      connectionLines.push({
        coords: [
          clientPoint.value, // Use actual client position (offsetted if grouped)
          [conn.exit_longitude, conn.exit_latitude]
        ],
        lineStyle: {
          color: latencyColor,
          width: 0.8,
          opacity: 0.8,
          curveness: 0.2
        }
      })
    }
  })

  // Calculate intelligent zoom and center (same logic as PeersGeoGraph.vue)
  if (minLon === Infinity || maxLon === -Infinity) {
    minLon = -180
    maxLon = 180
    minLat = -60
    maxLat = 80
  }

  // Minimal padding for maximum zoom (only 2% on each side)
  const lonPadding = (maxLon - minLon) * 0.02 || 1
  const latPadding = (maxLat - minLat) * 0.02 || 0.5

  const paddedMinLon = Math.max(-180, minLon - lonPadding)
  const paddedMaxLon = Math.min(180, maxLon + lonPadding)
  const paddedMinLat = Math.max(-85, minLat - latPadding)
  const paddedMaxLat = Math.min(85, maxLat + latPadding)

  const centerLon = (paddedMinLon + paddedMaxLon) / 2
  const centerLat = (paddedMinLat + paddedMaxLat) / 2
  const lonRange = paddedMaxLon - paddedMinLon
  const latRange = paddedMaxLat - paddedMinLat

  // Maximum zoom: use actual range without multipliers, high minimum zoom
  let zoom = 1
  if (lonRange > 0 && latRange > 0) {
    const maxRange = Math.max(lonRange, latRange)
    const calculatedZoom = 360 / maxRange
    // Reduced max zoom from 100 to 30 (5 steps less)
    zoom = Math.max(6, Math.min(30, calculatedZoom * 8.0))
  }

  const option = {
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      confine: true,
      formatter: (params) => {
        // Dynamic dark mode detection (same as PeersGeoGraph)
        const dark = document.documentElement.classList.contains('dark')
        const bgColor = dark ? 'rgba(17, 24, 39, 0.98)' : 'rgba(255, 255, 255, 0.98)'
        const borderColor = dark ? 'rgba(75, 85, 99, 0.8)' : 'rgba(229, 231, 235, 0.8)'
        const textColor = dark ? '#F9FAFB' : '#111827'
        const secondaryText = dark ? '#9CA3AF' : '#6B7280'
        const dividerColor = dark ? 'rgba(75, 85, 99, 0.5)' : 'rgba(229, 231, 235, 0.8)'

        if (!params.data || !params.data.connection) return params.name

        const conn = params.data.connection

        // Client marker tooltip
        if (params.data.tooltip.client_city) {
          const latency = conn.latency_ms || 0
          const latencyColor = getLatencyColor(latency)

          return `<div style="padding: 12px; min-width: 220px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 8px; color: ${textColor}; border-bottom: 1px solid ${dividerColor}; padding-bottom: 6px;">
              ${params.data.name}
            </div>
            <div style="font-size: 11px; color: ${textColor}; margin-bottom: 6px;">
              <svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
              <span style="margin-left: 4px;">${params.data.tooltip.client_city || tr('Unknown')}, ${params.data.tooltip.client_country || tr('Unknown')}</span>
            </div>
            <div style="font-size: 11px; color: ${secondaryText}; margin-top: 6px; display: flex; align-items: center; gap: 6px;">
              <svg style="width: 14px; height: 14px; color: ${latencyColor};" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"/>
              </svg>
              <span>${tr('Latency:')} <span style="font-weight: 600; color: ${latencyColor};">${latency.toFixed(1)} ms</span></span>
            </div>
          </div>`
        }

        // Exit marker tooltip
        if (params.data.tooltip.exit_city) {
          return `<div style="padding: 12px; min-width: 220px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 8px; color: #3b82f6; border-bottom: 1px solid ${dividerColor}; padding-bottom: 6px;">
              ${params.data.name}
            </div>
            <div style="font-size: 11px; color: ${textColor}; margin-bottom: 6px;">
              <svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
              <span style="margin-left: 4px;">${params.data.tooltip.exit_city || tr('Unknown')}, ${params.data.tooltip.exit_country || tr('Unknown')}</span>
            </div>
            <div style="margin-top: 8px; padding: 6px; background: ${dark ? 'rgba(59, 130, 246, 0.2)' : 'rgba(59, 130, 246, 0.1)'}; border-radius: 4px; border-left: 3px solid #3b82f6;">
              <span style="color: #3b82f6; font-size: 12px; font-weight: 600;">${tr('Exit Point')}</span>
            </div>
          </div>`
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
        // Exact same colors as PeersGeoGraph.vue
        areaColor: isDark.value ? '#4B5563' : '#F3F4F6',
        borderColor: isDark.value ? '#6B7280' : '#D1D5DB'
      },
      emphasis: {
        itemStyle: {
          areaColor: isDark.value ? '#6B7280' : '#E5E7EB'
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
      // Client markers (colored by latency)
      {
        name: tr('Clients'),
        type: 'scatter',
        coordinateSystem: 'geo',
        data: clientData,
        symbolSize: 14, // Same as PeersGeoGraph connected peers
        emphasis: {
          itemStyle: {
            shadowBlur: 16
          }
        }
      },
      // Exit markers (blue)
      {
        name: tr('Exit Points'),
        type: 'scatter',
        coordinateSystem: 'geo',
        data: exitData,
        symbolSize: 18, // Slightly larger, same as PeersGeoGraph interfaces
        emphasis: {
          itemStyle: {
            shadowBlur: 16
          }
        }
      },
      // Connection lines (animated like PeersGeoGraph connected lines)
      {
        name: tr('Connections'),
        type: 'lines',
        coordinateSystem: 'geo',
        zlevel: 2,
        effect: {
          show: true,
          period: 6, // Same as PeersGeoGraph (6 seconds)
          trailLength: 0.15, // Same as PeersGeoGraph
          symbol: 'circle',
          symbolSize: 3,
          color: 'rgba(255, 255, 255, 0.6)'
        },
        lineStyle: {
          opacity: 0.7 // Same as PeersGeoGraph
        },
        data: connectionLines
      }
    ]
  }

  chartInstance.setOption(option)

  // Add click event handler
  chartInstance.off('click')
  chartInstance.on('click', (params) => {
    if (params.data && params.data.connection) {
      emit('connection-click', params.data.connection)
    }
  })
}

// Handle window resize
function handleResize() {
  if (chartInstance) {
    chartInstance.resize()
  }
}

// Watch for connection changes
watch(() => props.connections, () => {
  createChart()
}, { deep: true })

// Watch for theme changes (same as PeersGeoGraph)
watch(isDark, () => {
  if (chartInstance) {
    chartInstance.dispose()
    chartInstance = null
  }
  nextTick(() => {
    createChart()
  })
})

// Watch for selected connection changes
watch(() => props.selectedConnection, (newConn) => {
  if (newConn && newConn.client_latitude && newConn.client_longitude && chartInstance) {
    // Center on selected connection
    chartInstance.setOption({
      geo: {
        center: [newConn.client_longitude, newConn.client_latitude],
        zoom: 6
      }
    })
  }
})

onMounted(async () => {
  await initMap()
  await nextTick()
  createChart()
  window.addEventListener('resize', handleResize)
})

onBeforeUnmount(() => {
  if (chartInstance) {
    chartInstance.dispose()
    chartInstance = null
  }
  window.removeEventListener('resize', handleResize)
})
</script>
