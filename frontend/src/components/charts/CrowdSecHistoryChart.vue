<template>
  <div class="crowdsec-history-chart w-full">
    <div ref="chartRef" class="w-full min-w-0" :style="{ height: chartHeight }"></div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'

const props = defineProps({
  historyData: {
    type: Array,
    default: () => []
  },
  timeRange: {
    type: String,
    default: '1h'
  },
  metricField: {
    type: String,
    default: 'active_bans'
  },
  chartHeight: {
    type: String,
    default: '300px'
  },
  isDark: {
    type: Boolean,
    default: false
  },
  title: {
    type: String,
    default: ''
  },
  color: {
    type: String,
    default: '#9333ea' // purple
  }
})

const chartRef = ref(null)
let chartInstance = null
let resizeObserver = null

// Get time format based on selected range
const getTimeFormat = (date) => {
  switch(props.timeRange) {
    case '1h':
      // Show HH:mm for 1 hour (every 10 minutes)
      return date.toLocaleTimeString('de-DE', {
        hour: '2-digit',
        minute: '2-digit'
      })
    case '1d':
      // Show HH:mm for 1 day (every 3 hours)
      return date.toLocaleTimeString('de-DE', {
        hour: '2-digit',
        minute: '2-digit'
      })
    case '1w':
    case '1W':
      // Show DD.MM for 1 week
      return date.toLocaleDateString('de-DE', {
        day: '2-digit',
        month: '2-digit'
      })
    case '1m':
    case '1M':
      // Show DD.MM for 1 month
      return date.toLocaleDateString('de-DE', {
        day: '2-digit',
        month: '2-digit'
      })
    case '1y':
    case '1Y':
      // Show MM.YY for 1 year
      return date.toLocaleDateString('de-DE', {
        month: 'short',
        year: '2-digit'
      })
    default:
      return date.toLocaleTimeString('de-DE', {
        hour: '2-digit',
        minute: '2-digit'
      })
  }
}

// Process history data for chart
const processedData = computed(() => {
  if (!props.historyData || props.historyData.length === 0) {
    return { times: [], values: [] }
  }

  const sorted = [...props.historyData].sort((a, b) => {
    const aTime = a.timestamp || a.time
    const bTime = b.timestamp || b.time
    return (typeof aTime === 'number' ? aTime : new Date(aTime).getTime()) -
           (typeof bTime === 'number' ? bTime : new Date(bTime).getTime())
  })

  return {
    times: sorted.map(d => {
      const rawTime = d.timestamp || d.time
      // Convert Unix seconds to milliseconds if needed
      const timestamp = typeof rawTime === 'number'
        ? (rawTime > 10000000000 ? rawTime : rawTime * 1000)
        : new Date(rawTime).getTime()
      const date = new Date(timestamp)
      return getTimeFormat(date)
    }),
    values: sorted.map(d => d[props.metricField] || 0)
  }
})

// Calculate statistics
const stats = computed(() => {
  const values = processedData.value.values
  if (values.length === 0) return { current: 0, avg: 0, peak: 0, min: 0 }

  const sum = values.reduce((acc, val) => acc + val, 0)
  return {
    current: values[values.length - 1] || 0,
    avg: Math.round(sum / values.length),
    peak: Math.max(...values),
    min: Math.min(...values)
  }
})

// Calculate Y-axis range with rounding for better visualization
const yAxisRange = computed(() => {
  const values = processedData.value.values
  if (values.length === 0) return { min: 0, max: 100 }

  const minValue = Math.min(...values)
  const maxValue = Math.max(...values)

  // Helper function to round down to nearest 100
  const roundDown = (value) => {
    if (value === 0) return 0
    return Math.floor(value / 100) * 100
  }

  // Helper function to round up to nearest 100
  const roundUp = (value) => {
    if (value === 0) return 100
    return Math.ceil(value / 100) * 100
  }

  return {
    min: roundDown(minValue),
    max: roundUp(maxValue)
  }
})

// Calculate optimal label interval based on data points and time range
const labelInterval = computed(() => {
  const dataCount = processedData.value.times.length
  if (dataCount === 0) return 0

  // Target: show 6-8 labels for optimal readability
  const targetLabels = 7
  const calculatedInterval = Math.max(1, Math.floor(dataCount / targetLabels))

  // Adjust based on time range for cleaner intervals
  switch(props.timeRange) {
    case '1h':
      // For 1 hour: show every 10 minutes (every 10th point if 1min intervals)
      return dataCount > 60 ? Math.floor(dataCount / 6) : calculatedInterval
    case '1d':
      // For 1 day: show every 3-4 hours
      return dataCount > 100 ? Math.floor(dataCount / 8) : calculatedInterval
    case '1w':
    case '1W':
      // For 1 week: show every day
      return dataCount > 50 ? Math.floor(dataCount / 7) : calculatedInterval
    case '1m':
    case '1M':
      // For 1 month: show every 4-5 days
      return dataCount > 50 ? Math.floor(dataCount / 7) : calculatedInterval
    case '1y':
    case '1Y':
      // For 1 year: show every 1-2 months
      return dataCount > 50 ? Math.floor(dataCount / 6) : calculatedInterval
    default:
      return calculatedInterval
  }
})

// ECharts option configuration
const chartOption = computed(() => ({
  backgroundColor: 'transparent',
  grid: {
    left: '5%',
    right: '8%',
    top: '5%',
    bottom: '15%',
    containLabel: false
  },
  xAxis: {
    type: 'category',
    data: processedData.value.times,
    boundaryGap: false,
    axisLine: {
      lineStyle: {
        color: props.isDark ? '#4b5563' : '#d1d5db'
      }
    },
    axisLabel: {
      color: props.isDark ? '#9ca3af' : '#6b7280',
      fontSize: 10,
      rotate: 0,
      interval: labelInterval.value,
      showMaxLabel: true,
      showMinLabel: true,
      margin: 10,
      overflow: 'truncate',
      width: 60
    },
    splitLine: {
      show: false
    }
  },
  yAxis: {
    type: 'value',
    min: yAxisRange.value.min,
    max: yAxisRange.value.max,
    axisLine: {
      show: true,
      lineStyle: {
        color: props.isDark ? '#4b5563' : '#d1d5db'
      }
    },
    axisLabel: {
      color: props.isDark ? '#9ca3af' : '#6b7280',
      fontSize: 11
    },
    splitLine: {
      lineStyle: {
        color: props.isDark ? '#374151' : '#e5e7eb',
        type: 'dashed'
      }
    }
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
    formatter: (params) => {
      if (!params || params.length === 0) return ''
      const param = params[0]
      return `
        <div style="font-weight: 600; margin-bottom: 4px;">${param.name}</div>
        <div style="display: flex; align-items: center; gap: 6px;">
          <span style="display: inline-block; width: 10px; height: 10px; border-radius: 50%; background: ${props.color};"></span>
          <span>${props.title}: <strong>${param.value}</strong></span>
        </div>
      `
    }
  },
  series: [
    {
      name: props.title,
      type: 'line',
      smooth: true,
      symbol: 'circle',
      symbolSize: 6,
      data: processedData.value.values,
      lineStyle: {
        width: 3,
        color: props.color
      },
      itemStyle: {
        color: props.color
      },
      areaStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: props.color + '40' },
          { offset: 1, color: props.color + '10' }
        ])
      }
    }
  ]
}))

// Initialize chart
const initChart = async () => {
  await nextTick()
  if (!chartRef.value) return

  // Dispose existing instance
  if (chartInstance) {
    chartInstance.dispose()
  }

  // Get parent width to ensure chart takes full width
  // Go up to grandparent to get the actual card width (skipping wrapper divs)
  const container = chartRef.value.parentElement?.parentElement || chartRef.value.parentElement
  const parentWidth = container?.offsetWidth || chartRef.value.parentElement?.offsetWidth || 800

  // Force full width
  chartRef.value.style.width = '100%'
  chartRef.value.style.minWidth = '100%'

  chartInstance = echarts.init(chartRef.value, props.isDark ? 'dark' : 'light', {
    width: parentWidth,
    renderer: 'canvas'
  })
  chartInstance.setOption(chartOption.value)
}

// Handle resize
const handleResize = () => {
  if (chartInstance && chartRef.value) {
    const parentWidth = chartRef.value.parentElement?.offsetWidth || 800
    chartRef.value.style.width = parentWidth + 'px'
    chartInstance.resize({ width: parentWidth })
  }
}

// Watch for data changes
watch(() => props.historyData, () => {
  initChart()
}, { deep: true })

// Watch for theme changes
watch(() => props.isDark, () => {
  initChart()
})

// Watch for time range changes
watch(() => props.timeRange, () => {
  initChart()
})

// Lifecycle
onMounted(() => {
  // Delay chart init to ensure parent container has rendered with proper width
  setTimeout(() => {
    initChart()
  }, 100)
  window.addEventListener('resize', handleResize)

  // Use ResizeObserver to detect container size changes
  if (chartRef.value && chartRef.value.parentElement) {
    resizeObserver = new ResizeObserver(() => {
      handleResize()
    })
    resizeObserver.observe(chartRef.value.parentElement)
  }
})

onUnmounted(() => {
  if (chartInstance) {
    chartInstance.dispose()
  }
  window.removeEventListener('resize', handleResize)
  if (resizeObserver) {
    resizeObserver.disconnect()
  }
})

// Expose stats for parent component
defineExpose({ stats })
</script>

<style scoped>
.crowdsec-history-chart {
  width: 100%;
  background: transparent;
}

.crowdsec-history-chart > div {
  width: 100% !important;
}
</style>
