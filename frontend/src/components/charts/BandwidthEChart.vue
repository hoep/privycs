<template>
  <div class="bandwidth-echart">
    <!-- Header -->
    <div class="flex items-center justify-end mb-1">
      <div v-if="isLoading" class="w-3 h-3 border border-gray-300 border-t-blue-500 rounded-full animate-spin"></div>
    </div>

    <!-- Subtitle showing current rates -->
    <div class="flex items-center justify-between text-xs text-gray-500 dark:text-gray-400 mb-1">
      <span>Real-time throughput</span>
      <span>
        ↑{{ formatBandwidth(props.uploadBytes || 0) }}
        ↓{{ formatBandwidth(props.downloadBytes || 0) }}
      </span>
    </div>

    <!-- Chart Container -->
    <div ref="chartRef" class="h-32 w-full"></div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { apiRequest } from '@/config/api'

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
  }
})

// State
const chartRef = ref(null)
let chartInstance = null
const historyData = ref([])
const isLoading = ref(true)
const error = ref(null)
const refreshTimer = ref(null)

// Color scheme - keep existing colors from AreaLineChart
const colors = computed(() => ({
  tx: props.isDark ? '#F59E0B' : '#EF4444',  // Orange/Red for TX (upload)
  rx: props.isDark ? '#3B82F6' : '#2563EB'   // Blue for RX (download)
}))

// Data processing
const processedData = computed(() => {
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
  },
  tooltip: {
    trigger: 'axis',
    backgroundColor: 'rgba(0, 0, 0, 0.8)',
    borderColor: 'transparent',
    textStyle: {
      color: '#fff',
      fontSize: 11
    },
    formatter: (params) => {
      let result = `<div style="font-size: 11px;">`
      params.forEach(param => {
        const color = param.seriesName === 'Upload' ? colors.value.tx : colors.value.rx
        const absoluteValue = Math.abs(param.value) // Show absolute value without sign
        result += `<div style="display: flex; align-items: center; gap: 6px;">
          <span style="display: inline-block; width: 8px; height: 8px; border-radius: 50%; background: ${color};"></span>
          <span>${param.seriesName}: ${formatBandwidth(absoluteValue)}</span>
        </div>`
      })
      result += `<div style="text-align: center; margin-top: 4px; opacity: 0.7;">${params[0].axisValue}</div>`
      result += `</div>`
      return result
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

    const data = await apiRequest(`/api/v1/agents/bandwidth/history?limit=${props.dataLimit}`)
    const result = data

    if (result.success && result.data) {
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
