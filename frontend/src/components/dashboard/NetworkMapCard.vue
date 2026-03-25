<template>
  <div class="card mb-6 overflow-hidden">
    <div class="relative">
      <v-chart v-if="hasData" :option="chartOption" :autoresize="true"
        style="width:100%;height:300px" @click="handleNodeClick" />
      <div v-else-if="loading" class="flex items-center justify-center h-[300px]">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
      </div>
      <div v-else class="flex items-center justify-center h-[300px] text-text-secondary">
        <div class="text-center">
          <GlobeAltIcon class="h-12 w-12 mx-auto mb-2 opacity-30" />
          <p class="text-sm">No site location data available</p>
        </div>
      </div>
      <!-- Overlay badges -->
      <div v-if="hasData" class="absolute top-3 left-3 flex gap-2">
        <span class="px-2 py-1 rounded-md text-xs font-medium bg-black/40 text-white backdrop-blur-sm">
          {{ sites.length }} Sites
        </span>
        <span class="px-2 py-1 rounded-md text-xs font-medium bg-black/40 text-white backdrop-blur-sm">
          {{ totalClients }} Clients
        </span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { apiRequest } from '@/config/api'
import { useChartTheme } from '@/composables/useChartTheme'
import { GlobeAltIcon } from '@heroicons/vue/24/outline'

import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { ScatterChart, EffectScatterChart, LinesChart } from 'echarts/charts'
import { GeoComponent, TooltipComponent } from 'echarts/components'
import VChart from 'vue-echarts'

use([CanvasRenderer, ScatterChart, EffectScatterChart, LinesChart, GeoComponent, TooltipComponent])

const { tooltipColors, isDarkMode } = useChartTheme()
const router = useRouter()

const sites = ref([])
const loading = ref(true)
const totalClients = ref(0)
let refreshInterval = null

const hasData = computed(() => sites.value.length > 0)

async function loadData() {
  try {
    const resp = await apiRequest('/api/v1/dashboard/geo')
    const data = resp?.sites || []

    // Get client count
    try {
      const summary = await apiRequest('/api/v1/agents/summary')
      totalClients.value = (summary?.connected_clients || 0) + (summary?.connected_peers || 0)
    } catch { totalClients.value = 0 }

    sites.value = data.map(s => ({
      id: s.id,
      name: s.hostname || s.id,
      ip: s.ip,
      lat: s.lat || 0,
      lon: s.lon || 0,
      city: s.city || '',
      country: s.country || '',
      connected: s.connected,
      location: s.location || '',
    }))
  } catch {
    sites.value = []
  } finally {
    loading.value = false
  }
}

// ECharts world map is not bundled by default. Use a simple scatter on a dark background
// with coordinates scaled to a rectangular projection.
const chartOption = computed(() => {
  if (!hasData.value) return {}

  const scatterData = sites.value.map(s => ({
    name: s.name,
    value: [s.lon, s.lat, s.connected ? 1 : 0],
    _raw: s,
    symbolSize: 16,
    itemStyle: {
      color: s.connected ? '#10b981' : '#ef4444',
      borderColor: isDarkMode.value ? '#1e293b' : '#ffffff',
      borderWidth: 2,
      shadowBlur: s.connected ? 10 : 0,
      shadowColor: s.connected ? 'rgba(16,185,129,0.5)' : 'transparent',
    }
  }))

  // Connection lines between sites (all-to-all for now)
  const lineData = []
  for (let i = 0; i < sites.value.length; i++) {
    for (let j = i + 1; j < sites.value.length; j++) {
      if (sites.value[i].connected && sites.value[j].connected) {
        lineData.push({
          coords: [
            [sites.value[i].lon, sites.value[i].lat],
            [sites.value[j].lon, sites.value[j].lat]
          ]
        })
      }
    }
  }

  return {
    backgroundColor: isDarkMode.value ? '#0f172a' : '#f1f5f9',
    tooltip: {
      trigger: 'item',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: { color: tooltipColors.value.textColor, fontSize: 12 },
      extraCssText: 'border-radius:8px;box-shadow:0 4px 12px rgba(0,0,0,0.15);',
      formatter: (params) => {
        if (!params.data?._raw) return ''
        const s = params.data._raw
        const status = s.connected ? '<span style="color:#10b981">Connected</span>' : '<span style="color:#ef4444">Offline</span>'
        return `
          <div style="font-size:12px;line-height:1.6">
            <div style="font-weight:600;margin-bottom:2px">${s.name}</div>
            <div style="opacity:0.7">${s.ip} ${s.city ? '- ' + s.city : ''} ${s.country ? '(' + s.country + ')' : ''}</div>
            <div>${status}</div>
            ${s.location ? '<div style="opacity:0.7">' + s.location + '</div>' : ''}
          </div>
        `
      }
    },
    xAxis: {
      type: 'value', min: -180, max: 180,
      show: false, splitLine: { show: false }
    },
    yAxis: {
      type: 'value', min: -90, max: 90,
      show: false, splitLine: { show: false }
    },
    grid: { top: 10, right: 10, bottom: 10, left: 10, containLabel: false },
    series: [
      // Connection lines
      {
        type: 'lines',
        coordinateSystem: 'cartesian2d',
        data: lineData,
        lineStyle: {
          color: isDarkMode.value ? 'rgba(99,102,241,0.4)' : 'rgba(99,102,241,0.3)',
          width: 1.5,
          curveness: 0.2,
          type: 'dashed',
        },
        effect: {
          show: true,
          period: 6,
          trailLength: 0.2,
          symbolSize: 3,
          color: '#6366f1',
        },
        zlevel: 1,
      },
      // Site scatter points
      {
        type: 'effectScatter',
        coordinateSystem: 'cartesian2d',
        data: scatterData,
        rippleEffect: {
          brushType: 'stroke',
          scale: 3,
          period: 4,
        },
        zlevel: 2,
      }
    ]
  }
})

function handleNodeClick(params) {
  if (params.data?._raw?.id) {
    router.push('/sites/' + params.data._raw.id)
  }
}

onMounted(() => {
  loadData()
  refreshInterval = setInterval(loadData, 60000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>
