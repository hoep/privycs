<template>
  <div class="relative h-full w-full rounded-lg overflow-hidden border border-gray-200 dark:border-gray-700">
    <!-- Map Container -->
    <div id="shield-map" class="h-full w-full"></div>

    <!-- Map Controls Overlay -->
    <div class="absolute top-4 right-4 z-[1000] space-y-2">
      <!-- View Controls -->
      <div class="bg-white dark:bg-gray-800 rounded-lg shadow-lg border border-gray-200 dark:border-gray-700 p-2">
        <button
          @click="resetView"
          class="p-2 text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white hover:bg-gray-100 dark:hover:bg-gray-700 rounded-md transition-colors"
          title="Reset View"
        >
          <GlobeAltIcon class="w-5 h-5" />
        </button>
      </div>

      <!-- Layer Control -->
      <div class="bg-white dark:bg-gray-800 rounded-lg shadow-lg border border-gray-200 dark:border-gray-700 p-2">
        <button
          v-for="layer in mapLayers"
          :key="layer.name"
          @click="changeMapLayer(layer.name)"
          :class="[
            'p-2 rounded-md transition-colors',
            currentLayer === layer.name
              ? 'bg-blue-100 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400'
              : 'text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white hover:bg-gray-100 dark:hover:bg-gray-700'
          ]"
          :title="layer.title"
        >
          {{ layer.icon }}
        </button>
      </div>
    </div>

    <!-- Legend -->
    <div class="absolute bottom-4 left-4 z-[1000] bg-white dark:bg-gray-800 rounded-lg shadow-lg border border-gray-200 dark:border-gray-700 p-4 text-sm">
      <div class="font-semibold text-gray-900 dark:text-white mb-2">Latency</div>
      <div class="space-y-1">
        <div v-for="(item, index) in legendItems" :key="index" class="flex items-center space-x-2">
          <div class="w-3 h-3 rounded-full" :style="{ backgroundColor: item.color }"></div>
          <span class="text-gray-600 dark:text-gray-400">{{ item.label }}</span>
        </div>
      </div>
    </div>

    <!-- Connection Count Badge -->
    <div class="absolute top-4 left-4 z-[1000] bg-white dark:bg-gray-800 rounded-lg shadow-lg border border-gray-200 dark:border-gray-700 px-4 py-2">
      <div class="flex items-center space-x-2">
        <div class="w-2 h-2 bg-green-500 rounded-full animate-pulse"></div>
        <span class="text-sm font-medium text-gray-900 dark:text-white">
          {{ connections.length }} Active Shields
        </span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onBeforeUnmount, computed } from 'vue'
import { GlobeAltIcon } from '@heroicons/vue/24/outline'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'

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

// Map instance
let map = null
let markersLayer = null
let linesLayer = null

// Current layer
const currentLayer = ref('dark')

// Map layers configuration
const mapLayers = [
  {
    name: 'dark',
    title: 'Dark',
    icon: '🌙',
    url: 'https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png',
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors &copy; <a href="https://carto.com/attributions">CARTO</a>'
  },
  {
    name: 'light',
    title: 'Light',
    icon: '☀️',
    url: 'https://{s}.basemaps.cartocdn.com/light_all/{z}/{x}/{y}{r}.png',
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors &copy; <a href="https://carto.com/attributions">CARTO</a>'
  },
  {
    name: 'satellite',
    title: 'Satellite',
    icon: '🛰️',
    url: 'https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}',
    attribution: 'Tiles &copy; Esri'
  }
]

let currentTileLayer = null

// Legend items
const legendItems = [
  { color: '#10b981', label: '< 50ms (Excellent)' },
  { color: '#f59e0b', label: '50-100ms (Good)' },
  { color: '#f97316', label: '100-200ms (Acceptable)' },
  { color: '#ef4444', label: '> 200ms (Poor)' }
]

// Get color based on latency
function getLatencyColor(latencyMs) {
  if (latencyMs < 50) return '#10b981'  // green
  if (latencyMs < 100) return '#f59e0b' // yellow
  if (latencyMs < 200) return '#f97316' // orange
  return '#ef4444' // red
}

// Initialize map
function initMap() {
  // Create map
  map = L.map('shield-map', {
    center: [30, 0],
    zoom: 2,
    zoomControl: false,
    attributionControl: true
  })

  // Add zoom control to bottom right
  L.control.zoom({ position: 'bottomright' }).addTo(map)

  // Add initial tile layer
  const initialLayer = mapLayers.find(l => l.name === currentLayer.value)
  currentTileLayer = L.tileLayer(initialLayer.url, {
    attribution: initialLayer.attribution,
    maxZoom: 18
  }).addTo(map)

  // Create layers for markers and lines
  markersLayer = L.layerGroup().addTo(map)
  linesLayer = L.layerGroup().addTo(map)

  // Fix Leaflet marker icon issue
  delete L.Icon.Default.prototype._getIconUrl
  L.Icon.Default.mergeOptions({
    iconRetinaUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/images/marker-icon-2x.png',
    iconUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/images/marker-icon.png',
    shadowUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/images/marker-shadow.png'
  })
}

// Change map layer
function changeMapLayer(layerName) {
  currentLayer.value = layerName
  const layer = mapLayers.find(l => l.name === layerName)

  if (currentTileLayer) {
    map.removeLayer(currentTileLayer)
  }

  currentTileLayer = L.tileLayer(layer.url, {
    attribution: layer.attribution,
    maxZoom: 18
  }).addTo(map)
}

// Reset view to show all connections
function resetView() {
  if (props.connections.length === 0) {
    map.setView([30, 0], 2)
    return
  }

  const bounds = []
  props.connections.forEach(conn => {
    if (conn.client_latitude && conn.client_longitude) {
      bounds.push([conn.client_latitude, conn.client_longitude])
    }
    if (conn.exit_latitude && conn.exit_longitude) {
      bounds.push([conn.exit_latitude, conn.exit_longitude])
    }
  })

  if (bounds.length > 0) {
    map.fitBounds(bounds, { padding: [50, 50] })
  }
}

// Update map markers and connections
function updateMap() {
  if (!map || !markersLayer || !linesLayer) return

  // Clear existing markers and lines
  markersLayer.clearLayers()
  linesLayer.clearLayers()

  props.connections.forEach(conn => {
    const latencyColor = getLatencyColor(conn.latency_ms || 0)

    // Add client marker
    if (conn.client_latitude && conn.client_longitude) {
      const clientMarker = L.circleMarker([conn.client_latitude, conn.client_longitude], {
        radius: 8,
        fillColor: latencyColor,
        color: '#fff',
        weight: 2,
        opacity: 1,
        fillOpacity: 0.8
      })

      clientMarker.bindPopup(`
        <div class="p-2">
          <div class="font-semibold text-gray-900">${conn.peer_name?.substring(0, 16)}...</div>
          <div class="text-sm text-gray-600 mt-1">
            ${conn.client_city || 'Unknown'}, ${conn.client_country_name || 'Unknown'}
          </div>
          <div class="text-xs text-gray-500 mt-1">
            ${conn.latency_ms ? conn.latency_ms.toFixed(1) + 'ms' : 'N/A'}
          </div>
        </div>
      `)

      clientMarker.on('click', () => {
        emit('connection-click', conn)
      })

      clientMarker.addTo(markersLayer)
    }

    // Add exit marker
    if (conn.exit_latitude && conn.exit_longitude) {
      const exitMarker = L.circleMarker([conn.exit_latitude, conn.exit_longitude], {
        radius: 10,
        fillColor: '#3b82f6',
        color: '#fff',
        weight: 2,
        opacity: 1,
        fillOpacity: 0.9
      })

      exitMarker.bindPopup(`
        <div class="p-2">
          <div class="font-semibold text-blue-600">${conn.exit_peer_name || 'Unknown Exit'}</div>
          <div class="text-sm text-gray-600 mt-1">
            ${conn.exit_city || 'Unknown'}, ${conn.exit_country_name || 'Unknown'}
          </div>
        </div>
      `)

      exitMarker.addTo(markersLayer)
    }

    // Add connection line (arc)
    if (conn.client_latitude && conn.client_longitude && conn.exit_latitude && conn.exit_longitude) {
      const line = L.polyline(
        [
          [conn.client_latitude, conn.client_longitude],
          [conn.exit_latitude, conn.exit_longitude]
        ],
        {
          color: latencyColor,
          weight: 2,
          opacity: 0.6,
          dashArray: '5, 10'
        }
      )

      line.addTo(linesLayer)
    }
  })

  // Auto-fit bounds if connections exist
  if (props.connections.length > 0) {
    resetView()
  }
}

// Watch for connection changes
watch(() => props.connections, () => {
  updateMap()
}, { deep: true })

// Watch for selected connection changes
watch(() => props.selectedConnection, (newConn) => {
  if (newConn && newConn.client_latitude && newConn.client_longitude) {
    map.setView([newConn.client_latitude, newConn.client_longitude], 6)
  }
})

onMounted(() => {
  initMap()
  updateMap()
})

onBeforeUnmount(() => {
  if (map) {
    map.remove()
  }
})
</script>

<style scoped>
#shield-map {
  z-index: 0;
}

:deep(.leaflet-popup-content-wrapper) {
  @apply bg-white dark:bg-gray-800 rounded-lg shadow-lg;
}

:deep(.leaflet-popup-content) {
  @apply m-0;
}

:deep(.leaflet-popup-tip) {
  @apply bg-white dark:bg-gray-800;
}
</style>
