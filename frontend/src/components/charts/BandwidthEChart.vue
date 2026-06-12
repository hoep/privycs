<template>
  <div class="bandwidth-echart" :class="heightClass === 'h-full' ? 'h-full' : ''">
    <!-- Chart Container -->
    <div ref="chartRef" :class="[heightClass, 'w-full']"></div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { apiRequest } from '@/config/api'
import { useChartTheme } from '@/composables/useChartTheme'

// Use chart theme composable for dynamic theme support
const { themeColors, tooltipColors, isDarkMode } = useChartTheme()

// Props
const props = defineProps({
  // Tailwind height class for the chart box. Default keeps the legacy fixed
  // height; pass 'h-full' when the parent container has an explicit height.
  heightClass: {
    type: String,
    default: 'h-40'
  },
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
    default: 50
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
    // Generate time labels for history data (5 second intervals)
    const now = new Date()
    const times = props.uploadHistory.map((_, i) => {
      const time = new Date(now.getTime() - (props.uploadHistory.length - 1 - i) * 5000)
      return time.toLocaleTimeString(undefined, { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' })
    })

    return {
      times,
      tx: props.uploadHistory.map(v => Number(v) || 0),
      rx: props.downloadHistory.map(v => -(Number(v) || 0))
    }
  }

  // Otherwise use fetched history data
  if (!historyData.value.length) return { times: [], tx: [], rx: [] }

  // API returns 'time' (agent-specific) or 'timestamp' (aggregate) field
  const sorted = [...historyData.value].sort((a, b) => {
    const timeA = a.time || a.timestamp
    const timeB = b.time || b.timestamp
    return new Date(timeA) - new Date(timeB)
  })

  return {
    times: sorted.map(d => {
      const timeField = d.time || d.timestamp
      const date = new Date(timeField)
      return date.toLocaleTimeString(undefined, { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' })
    }),
    tx: sorted.map(d => Number(d.tx_bytes_per_sec) || 0),
    rx: sorted.map(d => -(Number(d.rx_bytes_per_sec) || 0))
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
        color: tooltipColors.value.splitLineColor,
        opacity: 0.3
      }
    },
    axisLine: { show: false },
    splitNumber: 4
  },
  tooltip: {
    trigger: 'axis',
    backgroundColor: tooltipColors.value.backgroundColor,
    borderColor: tooltipColors.value.borderColor,
    borderWidth: 1,
    textStyle: {
      color: tooltipColors.value.textColor,
      fontSize: 12
    },
    padding: [6, 10],
    appendToBody: true,
    extraCssText: 'z-index: 9999 !important; pointer-events: none;',
    formatter: (params) => {
      if (!params || params.length === 0) return ''

      const timeLabel = params[0]?.name || ''
      let tooltipContent = ''

      if (timeLabel) {
        tooltipContent += `<div style="font-size: 11px; opacity: 0.7; margin-bottom: 4px;">${timeLabel}</div>`
      }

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

    const endpoint = props.agentId
      ? `/api/v1/agents/${props.agentId}/network/history?limit=${props.dataLimit}`
      : `/api/v1/agents/bandwidth/history?limit=${props.dataLimit}`

    const data = await apiRequest(endpoint)

    if (data.data) {
      historyData.value = data.data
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
watch([isDarkMode, processedData], () => {
  updateChart()
})

watch([() => props.autoRefresh, () => props.refreshInterval], () => {
  startAutoRefresh()
})

// Lifecycle - SIMPLE: always fetch and start refresh
let resizeObserver = null

onMounted(async () => {
  await nextTick()
  initChart()
  fetchBandwidthHistory()
  startAutoRefresh()
  window.addEventListener('resize', resizeChart)
  // Resize the chart when its container's size becomes available / changes
  // (needed when the height comes from the parent via heightClass="h-full").
  if (chartRef.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => resizeChart())
    resizeObserver.observe(chartRef.value)
  }
})

onUnmounted(() => {
  stopAutoRefresh()
  if (resizeObserver) { resizeObserver.disconnect(); resizeObserver = null }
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
