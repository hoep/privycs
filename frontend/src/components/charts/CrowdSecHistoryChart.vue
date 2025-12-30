<template>
  <div class="crowdsec-history-chart w-full">
    <div ref="chartRef" class="w-full min-w-0" :style="{ height: chartHeight }"></div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { useChartTheme } from '@/composables/useChartTheme'

// Use chart theme for dynamic theming
const { tooltipColors, isDarkMode } = useChartTheme()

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
    return { times: [], values: [], newBans: [], expiredBans: [] }
  }

  const sorted = [...props.historyData].sort((a, b) => {
    const aTime = a.timestamp || a.time
    const bTime = b.timestamp || b.time
    return (typeof aTime === 'number' ? aTime : new Date(aTime).getTime()) -
           (typeof bTime === 'number' ? bTime : new Date(bTime).getTime())
  })

  const times = sorted.map(d => {
    const rawTime = d.timestamp || d.time
    // Convert Unix seconds to milliseconds if needed
    const timestamp = typeof rawTime === 'number'
      ? (rawTime > 10000000000 ? rawTime : rawTime * 1000)
      : new Date(rawTime).getTime()
    const date = new Date(timestamp)
    return getTimeFormat(date)
  })

  const values = sorted.map(d => d[props.metricField] || 0)

  // Calculate newBans field name based on metricField
  // For domain-specific charts, use new_<domain> field instead of generic new_bans
  const newBansField = props.metricField === 'active_bans'
    ? 'new_bans'
    : `new_${props.metricField}`

  const expiredBansField = props.metricField === 'active_bans'
    ? 'expired_bans'
    : `expired_${props.metricField}`

  const newBans = sorted.map(d => d[newBansField] || 0)
  // Expired bans as negative values for stacked bar chart
  const expiredBans = sorted.map(d => -(d[expiredBansField] || 0))

  return {
    times,
    values,
    newBans,
    expiredBans
  }
})

// No aggregation - show all individual data points as bars
// This gives fine-grained view (e.g., 61 bars for 1h with 1-minute intervals)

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
  grid: [
    {
      left: '5%',
      right: '8%',
      top: '5%',
      bottom: '30%',
      containLabel: false
    },
    {
      left: '5%',
      right: '8%',
      top: '75%',
      bottom: '15%',
      containLabel: false
    }
  ],
  xAxis: [
    {
      gridIndex: 0,
      type: 'category',
      data: processedData.value.times,
      boundaryGap: false,
      axisLine: {
        lineStyle: {
          color: tooltipColors.value.axisLineColor
        }
      },
      axisLabel: {
        show: false
      },
      splitLine: {
        show: false
      }
    },
    {
      gridIndex: 1,
      type: 'category',
      data: processedData.value.times,
      boundaryGap: true,
      axisLine: {
        lineStyle: {
          color: tooltipColors.value.axisLineColor
        }
      },
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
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
    }
  ],
  yAxis: [
    {
      gridIndex: 0,
      type: 'value',
      min: yAxisRange.value.min,
      max: yAxisRange.value.max,
      axisLine: {
        show: true,
        lineStyle: {
          color: tooltipColors.value.axisLineColor
        }
      },
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
        fontSize: 11
      },
      splitLine: {
        lineStyle: {
          color: tooltipColors.value.splitLineColor,
          type: 'dashed'
        }
      }
    },
    {
      gridIndex: 1,
      type: 'value',
      minInterval: 1,
      axisLine: {
        show: true,
        lineStyle: {
          color: tooltipColors.value.axisLineColor
        }
      },
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
        fontSize: 10,
        formatter: (value) => {
          const absValue = Math.abs(Math.floor(value))
          return value >= 0 ? absValue : `-${absValue}`
        }
      },
      splitLine: {
        show: false
      }
    }
  ],
  tooltip: {
    trigger: 'axis',
    backgroundColor: tooltipColors.value.backgroundColor,
    borderColor: tooltipColors.value.borderColor,
    borderWidth: 1,
    textStyle: {
      color: tooltipColors.value.textColor,
      fontSize: 12
    },
    formatter: (params) => {
      if (!params || params.length === 0) return ''
      const lineParam = params.find(p => p.seriesName === props.title)
      const newBansParam = params.find(p => p.seriesName === 'New Bans')
      const expiredBansParam = params.find(p => p.seriesName === 'Expired Bans')

      // Get the actual timestamp from the data
      const dataIndex = params[0].dataIndex
      const rawTime = props.historyData[dataIndex]?.timestamp || props.historyData[dataIndex]?.time
      const timestamp = typeof rawTime === 'number'
        ? (rawTime > 10000000000 ? rawTime : rawTime * 1000)
        : new Date(rawTime).getTime()
      const date = new Date(timestamp)

      // Format with date and time for tooltip (always show time)
      const dateTimeStr = date.toLocaleString('de-DE', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
      })

      let html = `<div style="font-weight: 600; margin-bottom: 4px;">${dateTimeStr}</div>`

      if (lineParam) {
        html += `
          <div style="display: flex; align-items: center; gap: 6px; margin-bottom: 2px;">
            <span style="display: inline-block; width: 10px; height: 10px; border-radius: 50%; background: ${props.color};"></span>
            <span>${lineParam.seriesName}: <strong>${lineParam.value}</strong></span>
          </div>
        `
      }

      if (newBansParam) {
        html += `
          <div style="display: flex; align-items: center; gap: 6px;">
            <span style="display: inline-block; width: 10px; height: 10px; border-radius: 2px; background: ${props.color};"></span>
            <span>New Bans: <strong>+${newBansParam.value}</strong></span>
          </div>
        `
      }

      if (expiredBansParam && expiredBansParam.value !== 0) {
        const absValue = Math.abs(expiredBansParam.value)
        html += `
          <div style="display: flex; align-items: center; gap: 6px;">
            <span style="display: inline-block; width: 10px; height: 10px; border-radius: 2px; background: #10b981;"></span>
            <span>Expired Bans: <strong>-${absValue}</strong></span>
          </div>
        `
      }

      // Show net change
      if (newBansParam || expiredBansParam) {
        const net = (newBansParam?.value || 0) + (expiredBansParam?.value || 0)
        html += `
          <div style="margin-top: 4px; padding-top: 4px; border-top: 1px solid ${tooltipColors.value.borderColor};">
            <span>Net Change: <strong>${net >= 0 ? '+' : ''}${net}</strong></span>
          </div>
        `
      }

      return html
    }
  },
  series: [
    {
      name: props.title,
      type: 'line',
      xAxisIndex: 0,
      yAxisIndex: 0,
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
    },
    {
      name: 'New Bans',
      type: 'bar',
      xAxisIndex: 1,
      yAxisIndex: 1,
      stack: 'bans',
      data: processedData.value.newBans,
      itemStyle: {
        color: props.color,
        opacity: 0.8
      },
      barWidth: '60%'
    },
    {
      name: 'Expired Bans',
      type: 'bar',
      xAxisIndex: 1,
      yAxisIndex: 1,
      stack: 'bans',
      data: processedData.value.expiredBans,
      itemStyle: {
        color: '#10b981', // Green for expired bans
        opacity: 0.7
      },
      barWidth: '60%'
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
watch(isDarkMode, () => {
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
