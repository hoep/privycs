<template>
  <div class="panel">
    <div class="ph">
      <span class="hl"><span class="gi"><ArrowsRightLeftIcon /></span> Bandwidth</span>
      <div class="seg">
        <button v-for="r in ranges" :key="r" @click="timeRange = r; loadData()"
          :class="timeRange === r ? 'on' : ''">
          {{ r }}
        </button>
      </div>
    </div>
    <div class="pb">
      <div v-if="loading" class="flex items-center justify-center h-[200px]">
        <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600"></div>
      </div>
      <div v-else-if="loadError" class="flex items-center justify-center h-[200px] text-text-tertiary text-sm text-center px-4">
        Bandwidth data could not be loaded. A browser content blocker may be blocking the request.
      </div>
      <div v-else-if="!rxData.length" class="flex items-center justify-center h-[200px] text-text-tertiary text-sm">
        No bandwidth data available
      </div>
      <div v-else class="dx-chart">
        <v-chart :option="chartOption" :autoresize="true" style="width:100%;height:100%" />
      </div>
      <!-- Legend with live averages -->
      <div v-if="rxData.length" class="dx-bwleg">
        <span class="it"><span class="sw" style="background:#f5b942"></span> Upload <b>{{ avgTx }}</b></span>
        <span class="it"><span class="sw" style="background:#00CDAB"></span> Download <b>{{ avgRx }}</b></span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { showDayMonth, showTime } from '@/utils/dateTime'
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

// Length of one period and of the whole range, in seconds.
const PERIODS = {
  '1h': { bucket: 60, range: 3600 },
  '24h': { bucket: 3600, range: 86400 },
  '7d': { bucket: 3600, range: 7 * 86400 },
  '30d': { bucket: 86400, range: 30 * 86400 }
}
const ranges = Object.keys(PERIODS)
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
        const color = p.seriesName === tr('Upload') ? colors.value.tx : colors.value.rx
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
      name: tr('Upload'),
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
      name: tr('Download'),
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

// A failed request must not read as "no data": a blocked or failed fetch and an
// empty history looked identical, which hid a browser filter dropping the call.
const loadError = ref(false)

async function loadData() {
  loading.value = true
  loadError.value = false
  try {
    const response = await apiRequest(`/api/v1/dashboard/bandwidth/history?range=${timeRange.value}`)
    // Only periods that are complete: the current one, and the one the range
    // starts in, hold less traffic and would look like a drop.
    const now = Date.now()
    const { bucket: bucketSeconds, range } = PERIODS[timeRange.value]
    const points = (response?.data || []).filter(p => {
      const start = new Date(p.time).getTime()
      return start >= now - range * 1000 && start + bucketSeconds * 1000 <= now
    })

    if (points.length > 0) {
      timeLabels.value = points.map(p => {
        const d = new Date(p.time)
        if (timeRange.value === '1h' || timeRange.value === '24h') return showTime(d, { seconds: false })
        return showDayMonth(d)
      })

      // Upload positive, Download negative (mirrored chart)
      txData.value = points.map(p => Math.round((p.tx || 0) / bucketSeconds))
      rxData.value = points.map(p => -Math.round((p.rx || 0) / bucketSeconds))
    } else {
      timeLabels.value = []
      rxData.value = []
      txData.value = []
    }
  } catch {
    loadError.value = true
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
