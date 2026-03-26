<template>
  <div class="card overflow-hidden">
    <div class="p-6 border-b border-border flex items-center justify-between">
      <h3 class="text-xl font-semibold text-text flex items-center space-x-3">
        <div class="p-2 rounded-lg bg-primary-600">
          <ArrowsRightLeftIcon class="h-5 w-5 text-white" />
        </div>
        <span>Bandwidth</span>
      </h3>
      <div class="flex items-center space-x-2">
        <button v-for="r in ranges" :key="r" @click="timeRange = r; loadData()"
          :class="[
            'px-3 py-1 text-sm font-medium rounded-lg transition-colors',
            timeRange === r
              ? 'bg-primary-600 text-white'
              : 'subcard text-text hover:bg-surface-tertiary'
          ]">
          {{ r }}
        </button>
      </div>
    </div>
    <div class="p-6">
      <div v-if="loading" class="flex items-center justify-center h-[200px]">
        <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600"></div>
      </div>
      <div v-else-if="!rxData.length" class="flex items-center justify-center h-[200px] text-text-tertiary text-sm">
        No bandwidth data available
      </div>
      <v-chart v-else :option="chartOption" :autoresize="true" style="width:100%;height:200px" />
      <!-- Legend with live averages -->
      <div v-if="rxData.length" class="flex items-center justify-center gap-6 mt-3">
        <div class="flex items-center gap-1.5">
          <span class="h-2.5 w-2.5 rounded-full" :style="{ background: colors.tx }"></span>
          <span class="text-xs text-text-secondary">Upload</span>
          <span class="text-xs font-medium text-text tabular-nums">{{ avgTx }}</span>
        </div>
        <div class="flex items-center gap-1.5">
          <span class="h-2.5 w-2.5 rounded-full" :style="{ background: colors.rx }"></span>
          <span class="text-xs text-text-secondary">Download</span>
          <span class="text-xs font-medium text-text tabular-nums">{{ avgRx }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { ArrowsRightLeftIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useChartTheme } from '@/composables/useChartTheme'
import { use } from 'echarts/core'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import VChart from 'vue-echarts'

use([LineChart, GridComponent, TooltipComponent, LegendComponent, CanvasRenderer])

const { themeColors, tooltipColors } = useChartTheme()

const ranges = ['1h', '24h', '7d', '30d']
const timeRange = ref('1h')
const loading = ref(true)
const timeLabels = ref([])
const rxData = ref([])
const txData = ref([])

// Use same color scheme as BandwidthEChart on agent page
const colors = computed(() => ({
  tx: themeColors.value[3] || themeColors.value[2] || '#10b981',  // Upload
  rx: themeColors.value[0] || '#3b82f6'                           // Download
}))

function formatBandwidth(bytes) {
  if (bytes == null || isNaN(bytes)) return '0 B/s'
  const abs = Math.abs(bytes)
  if (abs >= 1073741824) return (abs / 1073741824).toFixed(2) + ' GB/s'
  if (abs >= 1048576) return (abs / 1048576).toFixed(1) + ' MB/s'
  if (abs >= 1024) return (abs / 1024).toFixed(1) + ' KB/s'
  return abs.toFixed(0) + ' B/s'
}

function alphaColor(color, alpha) {
  if (color.includes('rgb')) {
    return color.replace(')', `, ${alpha})`).replace('rgb', 'rgba')
  }
  // Hex color
  const alphaHex = Math.round(alpha * 255).toString(16).padStart(2, '0')
  return color + alphaHex
}

const chartOption = computed(() => ({
  grid: { top: 15, right: 15, bottom: 25, left: 55 },
  xAxis: {
    type: 'category',
    data: timeLabels.value,
    axisLabel: { fontSize: 10, color: themeColors.value.textSecondary || '#94a3b8' },
    axisLine: { show: false },
    axisTick: { show: false },
    boundaryGap: false,
  },
  yAxis: {
    type: 'value',
    axisLabel: {
      fontSize: 10,
      color: themeColors.value.textSecondary || '#94a3b8',
      formatter: (v) => formatBandwidth(Math.abs(v))
    },
    splitLine: { lineStyle: { type: 'dashed', opacity: 0.2 } },
    splitNumber: 4,
  },
  tooltip: {
    trigger: 'axis',
    backgroundColor: tooltipColors.value.backgroundColor,
    borderColor: tooltipColors.value.borderColor,
    borderWidth: 1,
    textStyle: { color: tooltipColors.value.textColor, fontSize: 12 },
    padding: [6, 10],
    extraCssText: 'border-radius:8px;box-shadow:0 4px 12px rgba(0,0,0,0.15);',
    formatter: (params) => {
      if (!params?.length) return ''
      let html = `<div style="font-size:11px;opacity:0.7;margin-bottom:4px">${params[0].axisValue}</div>`
      params.forEach(p => {
        const color = p.seriesName === 'Upload' ? colors.value.tx : colors.value.rx
        html += `<div style="font-weight:600;margin-top:2px">
          <span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${color};margin-right:6px"></span>
          ${p.seriesName}: ${formatBandwidth(Math.abs(p.value))}
        </div>`
      })
      return html
    }
  },
  series: [
    {
      name: 'Upload',
      type: 'line',
      data: txData.value,
      smooth: true,
      symbol: 'none',
      lineStyle: { color: colors.value.tx, width: 2 },
      areaStyle: {
        color: {
          type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
          colorStops: [
            { offset: 0, color: alphaColor(colors.value.tx, 0.6) },
            { offset: 1, color: alphaColor(colors.value.tx, 0.1) }
          ]
        }
      },
    },
    {
      name: 'Download',
      type: 'line',
      data: rxData.value,
      smooth: true,
      symbol: 'none',
      lineStyle: { color: colors.value.rx, width: 2 },
      areaStyle: {
        color: {
          type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
          colorStops: [
            { offset: 0, color: alphaColor(colors.value.rx, 0.1) },
            { offset: 1, color: alphaColor(colors.value.rx, 0.6) }
          ]
        }
      },
    }
  ],
  animationDuration: 300,
  animationEasing: 'cubicOut',
}))

const avgTx = computed(() => {
  if (!txData.value.length) return '--'
  const avg = txData.value.reduce((s, v) => s + v, 0) / txData.value.length
  return formatBandwidth(avg)
})

const avgRx = computed(() => {
  if (!rxData.value.length) return '--'
  const avg = rxData.value.reduce((s, v) => s + Math.abs(v), 0) / rxData.value.length
  return formatBandwidth(avg)
})

async function loadData() {
  loading.value = true
  try {
    const response = await apiRequest(`/api/v1/metrics/bandwidth/history?range=${timeRange.value}`)
    const points = response?.data || []

    if (Array.isArray(points) && points.length > 0) {
      timeLabels.value = points.map(p => {
        const d = new Date(p.time)
        if (timeRange.value === '1h' || timeRange.value === '24h') return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
        return d.toLocaleDateString([], { month: 'short', day: 'numeric' })
      })

      // Convert cumulative bytes per bucket to bytes/sec rate
      const bucketSeconds = timeRange.value === '1h' ? 60 : timeRange.value === '30d' ? 86400 : 3600
      // Upload positive, Download negative (mirrored chart)
      txData.value = points.map(p => Math.round((p.tx || 0) / bucketSeconds))
      rxData.value = points.map(p => -Math.round((p.rx || 0) / bucketSeconds))
    } else {
      timeLabels.value = []
      rxData.value = []
      txData.value = []
    }
  } catch {
    timeLabels.value = []
    rxData.value = []
    txData.value = []
  } finally {
    loading.value = false
  }
}

let refreshInterval = null

function setupAutoRefresh() {
  if (refreshInterval) clearInterval(refreshInterval)
  refreshInterval = setInterval(loadData, 60000)
}

watch(timeRange, () => setupAutoRefresh())

onMounted(() => {
  loadData()
  setupAutoRefresh()
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>
