<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700" ref="containerRef">
    <!-- Card Header with Title and Legend -->
    <div v-if="title" class="p-6 border-b border-gray-200 dark:border-gray-700">
      <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4">
        <div>
          <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ title }}</h3>
          <p v-if="subtitle" class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ subtitle }}</p>
        </div>
        <!-- Legend -->
        <div class="flex flex-wrap gap-3">
          <div class="flex items-center gap-2 px-2.5 py-1 rounded-md bg-gray-50 dark:bg-gray-700/50">
            <span class="w-3 h-3 rounded-full flex-shrink-0 bg-success-500"></span>
            <span class="text-xs font-medium text-gray-700 dark:text-gray-300">Active</span>
          </div>
          <div class="flex items-center gap-2 px-2.5 py-1 rounded-md bg-gray-50 dark:bg-gray-700/50">
            <span class="w-3 h-3 rounded-full flex-shrink-0 bg-gray-500"></span>
            <span class="text-xs font-medium text-gray-700 dark:text-gray-300">Inactive</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center p-6" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-warning-600"></div>
        <p class="mt-4 text-sm text-gray-600 dark:text-gray-400">Loading exit points...</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="flex items-center justify-center p-6" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <svg class="mx-auto h-12 w-12 text-error-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
        </svg>
        <p class="mt-4 text-sm text-gray-600 dark:text-gray-400">{{ error }}</p>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else-if="exitPoints.length === 0" class="flex items-center justify-center p-6" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
        <p class="mt-4 text-sm font-medium text-gray-900 dark:text-white">No exit points with location data</p>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Add exit points with country codes to see them on the map</p>
      </div>
    </div>

    <!-- Chart -->
    <div v-show="!loading && !error && exitPoints.length > 0" ref="chartRef" class="w-full p-4" style="height: 70vh; min-height: 500px;"></div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import * as echarts from 'echarts'
import { GlobeAltIcon } from '@heroicons/vue/24/outline'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'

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

const props = defineProps({
  title: {
    type: String,
    default: 'Overlay Exit Points'
  },
  subtitle: {
    type: String,
    default: 'Geographic distribution of OpenVPN overlay exits'
  }
})

const emit = defineEmits(['exit-click'])

const containerRef = ref(null)
const chartRef = ref(null)
const loading = ref(true)
const error = ref(null)
const exitPoints = ref([])

let chart = null
let resizeObserver = null

const isDarkMode = ref(false)

const updateDarkMode = () => {
  isDarkMode.value = document.documentElement.classList.contains('dark')
}

const fetchExitPoints = async () => {
  try {
    loading.value = true
    error.value = null

    // Load all providers
    const providersResponse = await openvpnOverlayApi.getProviders()
    const providers = providersResponse.providers || []

    // Load all exits
    const allExits = []
    for (const provider of providers) {
      try {
        const exitsResponse = await openvpnOverlayApi.getExits(provider.id)
        const exits = (exitsResponse.exits || []).map(exit => ({
          ...exit,
          provider_name: provider.name
        }))
        allExits.push(...exits)
      } catch (err) {
        console.error(`Failed to load exits for provider ${provider.id}:`, err)
      }
    }

    // Filter to only exits with country codes and coordinates
    exitPoints.value = allExits.filter(exit => {
      const cc = exit.country_code?.toUpperCase()
      return cc && countryCoordinates[cc]
    }).map(exit => {
      const cc = exit.country_code.toUpperCase()
      const coords = countryCoordinates[cc]
      return {
        ...exit,
        latitude: coords[1],
        longitude: coords[0]
      }
    })

    if (exitPoints.value.length > 0) {
      renderChart()
    }
  } catch (err) {
    console.error('Failed to fetch exit points:', err)
    error.value = 'Failed to load exit points'
  } finally {
    loading.value = false
  }
}

const renderChart = async () => {
  if (!chartRef.value || exitPoints.value.length === 0) return

  updateDarkMode()

  // Load world map from public folder (same as PeersGeoGraph.vue)
  if (!echarts.getMap('world')) {
    try {
      const response = await fetch('/world.json')
      if (!response.ok) {
        throw new Error(`Failed to fetch world map: ${response.status}`)
      }
      const worldJson = await response.json()
      echarts.registerMap('world', worldJson)
    } catch (err) {
      console.error('[OverlayExitPointsGeoGraph] Failed to load world map:', err)
      error.value = 'Failed to load world map data'
      return
    }
  }

  if (chart) {
    chart.dispose()
  }

  chart = echarts.init(chartRef.value, isDarkMode.value ? 'dark' : null)

  const scatterData = exitPoints.value.map(exit => ({
    name: exit.exit_name,
    value: [exit.longitude, exit.latitude, 10],
    itemStyle: {
      color: exit.is_active ? '#f97316' : '#6b7280'  // orange for active, gray for inactive
    },
    exit: exit
  }))

  const option = {
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      formatter: (params) => {
        if (params.data && params.data.exit) {
          const e = params.data.exit
          return `
            <div class="font-medium">${e.exit_name}</div>
            <div class="text-xs text-gray-400">${e.provider_name}</div>
            <div class="text-xs mt-1">${e.city || ''} ${e.country_code || ''}</div>
            <div class="text-xs">${e.remote_host}:${e.remote_port}</div>
            <div class="text-xs mt-1">${e.is_active ? 'Active' : 'Inactive'}</div>
          `
        }
        return params.name
      }
    },
    geo: {
      map: 'world',
      roam: true,
      zoom: 1.2,
      center: [0, 20],
      itemStyle: {
        areaColor: isDarkMode.value ? '#374151' : '#e5e7eb',
        borderColor: isDarkMode.value ? '#4b5563' : '#d1d5db',
        borderWidth: 0.5
      },
      emphasis: {
        itemStyle: {
          areaColor: isDarkMode.value ? '#4b5563' : '#d1d5db'
        }
      }
    },
    series: [
      {
        type: 'scatter',
        coordinateSystem: 'geo',
        data: scatterData,
        symbolSize: 14,
        symbol: 'diamond',
        emphasis: {
          scale: 1.5
        }
      }
    ]
  }

  chart.setOption(option)

  // Handle clicks
  chart.on('click', (params) => {
    if (params.data && params.data.exit) {
      emit('exit-click', params.data.exit)
    }
  })
}

const handleResize = () => {
  if (chart) {
    chart.resize()
  }
}

onMounted(() => {
  fetchExitPoints()

  resizeObserver = new ResizeObserver(handleResize)
  if (containerRef.value) {
    resizeObserver.observe(containerRef.value)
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
})
</script>
