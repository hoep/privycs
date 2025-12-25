<template>
  <div class="bandwidth-echart">
    <!-- Chart Container -->
    <div ref="chartRef" class="h-40 w-full"></div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { apiRequest } from '@/config/api'
import { useChartTheme } from '@/composables/useChartTheme'

// Use chart theme composable for dynamic theme support
const { themeColors } = useChartTheme()

// Props
const props = defineProps({
  uploadBytes: {
    type: Number,
    default: 0
  },
  downloadBytes: {
    type: Number,
    default: 0
  },
  maxBandwidth: {
    type: Number,
    default: 1000000000
  },
  isDark: {
    type: Boolean,
    default: false
  },
  autoRefresh: {
    type: Boolean,
    default: true
  },
  refreshInterval: {
    type: Number,
    default: 5000
  },
  dataLimit: {
    type: Number,
    default: 60
  },
  agentId: {
    type: String,
    default: null
  },
  uploadHistory: {
    type: Array,
    default: () => []
  },
  downloadHistory: {
    type: Array,
    default: () => []
  }
})

// State
const chartRef = ref(null)
let chartInstance = null
const historyData = ref([])
const isLoading = ref(true)
const error = ref(null)
const refreshTimer = ref(null)

// Color scheme - use theme colors with maximum distinction for 2-series chart
const colors = computed(() => ({
  tx: themeColors.value[3] || themeColors.value[2],  // Fourth theme color for TX (upload)
  rx: themeColors.value[0]                            // First theme color for RX (download)
}))

// Data processing
const processedData = computed(() => {
  // If history arrays are provided via props, use those directly
  if (props.uploadHistory && props.uploadHistory.length > 0) {
    // Generate time labels for history data
    const now = new Date()
    const times = props.uploadHistory.map((_, i) => {
      const time = new Date(now.getTime() - (props.uploadHistory.length - 1 - i) * 2000) // 2s intervals
      return time.toLocaleTimeString()
    })

    return {
      times,
      tx: props.uploadHistory.map(v => Number(v) || 0),    // Positive for TX (above zero line)
      rx: props.downloadHistory.map(v => -(Number(v) || 0))  // Negative for RX (below zero line)
    }
  }

  // Otherwise use fetched history data
  if (!historyData.value.length) return { times: [], tx: [], rx: [] }

  const sorted = [...historyData.value].sort((a, b) =>
    new Date(a.timestamp) - new Date(b.timestamp)
  )

  return {
    times: sorted.map(d => new Date(d.timestamp).toLocaleTimeString()),
    tx: sorted.map(d => Number(d.tx_bytes_per_sec) || 0),    // Positive for TX (above zero line)
    rx: sorted.map(d => -(Number(d.rx_bytes_per_sec) || 0))  // Negative for RX (below zero line)
  }
})

// ECharts option configuration - matching Dashboard style
const chartOption = computed(() => ({
  grid: {
    left: 10,
    right: 10,
    top: 10,
    bottom: 20,
    containLabel: false
  },
  xAxis: {
    type: 'category',
    data: processedData.value.times,
    show: false,
    boundaryGap: false
  },
  yAxis: {
    type: 'value',
    show: false,
    splitLine: {
      show: true,
      lineStyle: {
        color: props.isDark ? '#374151' : '#E5E7EB',
        opacity: 0.3
      }
    },
    axisLine: { show: false },
    splitNumber: 4
    // Let ECharts auto-scale based on data (no forced min/max)
  },
  tooltip: {
    trigger: 'axis',
    backgroundColor: props.isDark ? 'rgba(30, 41, 59, 0.95)' : 'rgba(255, 255, 255, 0.95)',
    borderColor: props.isDark ? '#475569' : '#e5e7eb',
    borderWidth: 1,
    textStyle: {
      color: props.isDark ? '#f1f5f9' : '#1f2937',
      fontSize: 12
    },
    padding: [6, 10],
    appendToBody: true,
    extraCssText: 'z-index: 9999 !important; pointer-events: none;',
    formatter: (params) => {
      if (!params || params.length === 0) return ''

      // Time display at top (same as DualMetricChart)
      const timeLabel = params[0]?.name || ''
      let tooltipContent = ''

      if (timeLabel) {
        tooltipContent += `<div style="font-size: 11px; opacity: 0.7; margin-bottom: 4px;">${timeLabel}</div>`
      }

      // Metrics with color indicators (same styling as DualMetricChart)
      params.forEach(param => {
        const color = param.seriesName === 'Upload' ? colors.value.tx : colors.value.rx
        const absoluteValue = Math.abs(param.value)
        const formattedValue = formatBandwidth(absoluteValue)

        tooltipContent += `
          <div style="font-weight: 600; margin-top: 2px;">
            <span style="display: inline-block; width: 8px; height: 8px; border-radius: 50%; background-color: ${color}; margin-right: 6px;"></span>${param.seriesName}: ${formattedValue}
          </div>
        `
      })

      return tooltipContent
    }
  },
  series: [
    {
      name: 'Upload',
      type: 'line',
      data: processedData.value.tx,
      smooth: true,
      symbol: 'none',
      lineStyle: {
        color: colors.value.tx,
        width: 2
      },
      areaStyle: {
        color: {
          type: 'linear',
          x: 0,
          y: 0,
          x2: 0,
          y2: 1,
          colorStops: [
            {
              offset: 0,
              color: colors.value.tx.includes('rgb')
                ? colors.value.tx.replace(')', ', 0.6)').replace('rgb', 'rgba')
                : `${colors.value.tx}99`
            },
            {
              offset: 1,
              color: colors.value.tx.includes('rgb')
                ? colors.value.tx.replace(')', ', 0.1)').replace('rgb', 'rgba')
                : `${colors.value.tx}1A`
            }
          ]
        }
      },
      animationDuration: 300,
      animationEasing: 'cubicOut'
    },
    {
      name: 'Download',
      type: 'line',
      data: processedData.value.rx,
      smooth: true,
      symbol: 'none',
      lineStyle: {
        color: colors.value.rx,
        width: 2
      },
      areaStyle: {
        color: {
          type: 'linear',
          x: 0,
          y: 0,
          x2: 0,
          y2: 1,
          colorStops: [
            {
              offset: 0,
              color: colors.value.rx.includes('rgb')
                ? colors.value.rx.replace(')', ', 0.1)').replace('rgb', 'rgba')
                : `${colors.value.rx}1A`
            },
            {
              offset: 1,
              color: colors.value.rx.includes('rgb')
                ? colors.value.rx.replace(')', ', 0.6)').replace('rgb', 'rgba')
                : `${colors.value.rx}99`
            }
          ]
        }
      },
      animationDuration: 300,
      animationEasing: 'cubicOut'
    }
  ],
  animationDuration: 300,
  animationEasing: 'cubicOut'
}))

// Utility functions
const formatBandwidth = (bytes) => {
  if (bytes === 0) return '0 B/s'

  const units = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const factor = 1024
  let size = Math.abs(bytes)
  let unitIndex = 0

  while (size >= factor && unitIndex < units.length - 1) {
    size /= factor
    unitIndex++
  }

  const formatted = size.toFixed(size < 10 ? 1 : 0)
  return `${bytes < 0 ? '-' : ''}${formatted} ${units[unitIndex]}`
}

// API functions
const fetchBandwidthHistory = async () => {
  try {
    if (historyData.value.length === 0) {
      isLoading.value = true
    }
    error.value = null

    // Use agent-specific endpoint if agentId is provided, otherwise use global endpoint
    const endpoint = props.agentId
      ? `/api/v1/agents/${props.agentId}/network/history?limit=${props.dataLimit}`
      : `/api/v1/agents/bandwidth/history?limit=${props.dataLimit}`

    const data = await apiRequest(endpoint)
    const result = data

    if (result.data) {
      historyData.value = result.data
      updateChart()
    } else {
      throw new Error('Invalid response format')
    }
  } catch (err) {
    console.error('Failed to fetch bandwidth history:', err)
    error.value = `Failed to load bandwidth data: ${err.message}`
    historyData.value = []
  } finally {
    isLoading.value = false
  }
}

// Chart management
const initChart = () => {
  if (!chartRef.value) return

  chartInstance = echarts.init(chartRef.value)
  updateChart()
}

const updateChart = () => {
  if (!chartInstance) return
  chartInstance.setOption(chartOption.value)
}

const resizeChart = () => {
  if (chartInstance) {
    chartInstance.resize()
  }
}

// Auto-refresh management
const startAutoRefresh = () => {
  if (refreshTimer.value) {
    clearInterval(refreshTimer.value)
  }

  if (props.autoRefresh && props.refreshInterval > 0) {
    refreshTimer.value = setInterval(fetchBandwidthHistory, props.refreshInterval)
  }
}

const stopAutoRefresh = () => {
  if (refreshTimer.value) {
    clearInterval(refreshTimer.value)
    refreshTimer.value = null
  }
}

// Watchers
watch([() => props.isDark, processedData], () => {
  updateChart()
})

watch([() => props.autoRefresh, () => props.refreshInterval], () => {
  startAutoRefresh()
})

// Lifecycle
onMounted(async () => {
  await nextTick()
  initChart()
  fetchBandwidthHistory()
  startAutoRefresh()
  window.addEventListener('resize', resizeChart)
})

onUnmounted(() => {
  stopAutoRefresh()
  window.removeEventListener('resize', resizeChart)
  if (chartInstance) {
    chartInstance.dispose()
    chartInstance = null
  }
})

// Expose refresh function
defineExpose({
  refresh: fetchBandwidthHistory
})
</script>

<style scoped>
.bandwidth-echart {
  width: 100%;
}
</style>
