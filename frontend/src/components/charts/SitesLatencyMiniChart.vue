<template>
  <div class="sites-latency-mini-chart" :style="{ height: height }">
    <v-chart
      ref="chartRef"
      :option="chartOption"
      :autoresize="true"
      :theme="currentTheme"
    />
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { showTime } from '@/utils/dateTime'
import { ref, computed, watch } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent } from 'echarts/components'
import VChart from 'vue-echarts'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([
  CanvasRenderer,
  LineChart,
  GridComponent,
  TooltipComponent,
  LegendComponent
])

// Props
const props = defineProps({
  data: {
    type: Array,
    default: () => []
  },
  // Per-agent latency series: [{ name: 'agent-name', data: [{latency_ms, timestamp}], color?: '#hex' }]
  agentSeries: {
    type: Array,
    default: () => []
  },
  height: {
    type: String,
    default: '48px'
  }
})

// Use chart theme for colors and dark mode
const { isDarkMode, currentTheme, themeColors, tooltipColors } = useChartTheme()

// Chart instance ref
const chartRef = ref()

// Compute chart data - extract latency values and timestamps (average/aggregate line)
const chartData = computed(() => {
  if (!props.data || props.data.length === 0) {
    return []
  }
  return props.data.map(point => ({
    value: point.latency_ms || point.latency || point,
    timestamp: point.timestamp
  }))
})

// Compute min/max across ALL series (average + per-agent) for unified Y axis
const dataStats = computed(() => {
  const allValues = []

  // Collect average line values
  chartData.value.forEach(d => allValues.push(d.value))

  // Collect per-agent values
  if (props.agentSeries && props.agentSeries.length > 0) {
    props.agentSeries.forEach(series => {
      if (series.data) {
        series.data.forEach(point => {
          const val = point.latency_ms || point.latency || point
          if (typeof val === 'number' && !isNaN(val)) allValues.push(val)
        })
      }
    })
  }

  if (allValues.length === 0) return { min: 0, max: 1, avg: 0 }

  const min = Math.min(...allValues)
  const max = Math.max(...allValues)
  const avg = allValues.reduce((a, b) => a + b, 0) / allValues.length
  const range = max - min

  // Use 20% padding of the range, minimum 0.01 for very small values
  const padding = Math.max(range * 0.2, 0.01)

  return {
    min: Math.max(0, min - padding),
    max: max + padding,
    avg
  }
})

// Format latency value for display
const formatLatency = (value) => {
  if (value < 1) {
    return (value * 1000).toFixed(0) + 'us' // microseconds
  } else if (value < 10) {
    return value.toFixed(2) + 'ms'
  } else {
    return value.toFixed(1) + 'ms'
  }
}

// Derive a short display name from agent ID (e.g., "agent-wireguard-branch" -> "branch")
const shortAgentName = (name) => {
  if (!name) return name
  // Remove common prefixes
  let short = name.replace(/^agent-/i, '')
  // Take last segment if hyphenated
  const parts = short.split('-')
  if (parts.length > 2) {
    short = parts.slice(-1)[0]
  }
  // Capitalize first letter
  return short.charAt(0).toUpperCase() + short.slice(1)
}

// Chart configuration - multi-series area spline with tooltip
const chartOption = computed(() => {
  const primaryColor = themeColors.value[0] || '#3B82F6'
  const isDark = isDarkMode.value
  const hasAgentSeries = props.agentSeries && props.agentSeries.length > 0

  // Build series array — Average FIRST so legend order matches tooltip order
  const series = []

  // Average/aggregate line first (legend position matches tooltip sort)
  if (chartData.value.length > 0) {
    series.push({
      name: hasAgentSeries ? tr('Average') : tr('Latency'),
      type: 'line',
      // [timestamp, value] pairs so the time x-axis aligns each point to its
      // real wall-clock time, not its array index. Without this, series with
      // gaps in measurement (e.g. failed pings during a network outage) end
      // visually short of the right edge of the chart.
      data: chartData.value.map(d => [d.timestamp, d.value]),
      smooth: 0.4,
      symbol: 'circle',
      symbolSize: 0,
      showSymbol: false,
      emphasis: {
        scale: true,
        focus: 'series',
        itemStyle: {
          borderWidth: 2,
          borderColor: isDark ? '#1e293b' : '#fff',
          shadowBlur: 8,
          shadowColor: primaryColor
        }
      },
      sampling: 'lttb',
      itemStyle: {
        color: primaryColor
      },
      lineStyle: {
        width: hasAgentSeries ? 2 : 1.5,
        color: primaryColor
      },
      areaStyle: hasAgentSeries ? null : {
        color: {
          type: 'linear',
          x: 0, y: 0, x2: 0, y2: 1,
          colorStops: [
            { offset: 0, color: primaryColor + '40' },
            { offset: 1, color: primaryColor + '08' }
          ]
        }
      },
      animationDuration: 500,
      animationEasing: 'cubicOut',
      z: 2
    })
  }

  // Per-agent series (drawn behind the average line)
  if (hasAgentSeries) {
    props.agentSeries.forEach((agentData, index) => {
      // Pick agent colors with maximum contrast to average (index 0).
      // Order: blue(1), yellow(3), red(4), then remaining — skip index 2 (too similar to average green)
      const contrastOrder = [1, 3, 4, 5, 2]
      const colorIndex = contrastOrder[index % contrastOrder.length]
      const agentColor = agentData.color || themeColors.value[colorIndex] || '#888'

      const agentValues = (agentData.data || []).map(point => ({
        value: point.latency_ms || point.latency || point,
        timestamp: point.timestamp
      }))

      series.push({
        name: shortAgentName(agentData.name),
        type: 'line',
        data: agentValues.map(d => [d.timestamp, d.value]),
        smooth: 0.4,
        symbol: 'circle',
        symbolSize: 0,
        showSymbol: false,
        emphasis: {
          scale: true,
          focus: 'series',
          itemStyle: {
            borderWidth: 2,
            borderColor: isDark ? '#1e293b' : '#fff',
            shadowBlur: 6,
            shadowColor: agentColor
          }
        },
        sampling: 'lttb',
        itemStyle: {
          color: agentColor
        },
        lineStyle: {
          width: 1.5,
          color: agentColor,
          opacity: 0.85
        },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0, y: 0, x2: 0, y2: 1,
            colorStops: [
              { offset: 0, color: agentColor + '20' },
              { offset: 1, color: agentColor + '05' }
            ]
          }
        },
        animationDuration: 500,
        animationEasing: 'cubicOut',
        z: 1
      })
    })
  }

  return {
    backgroundColor: 'transparent',
    grid: {
      left: 0,
      right: 0,
      top: 2,
      bottom: 2,
      containLabel: false
    },
    xAxis: {
      type: 'time',
      show: false,
      boundaryGap: false
    },
    yAxis: {
      type: 'value',
      show: false,
      min: dataStats.value.min,
      max: dataStats.value.max
    },
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      borderWidth: 1,
      padding: [6, 10],
      textStyle: {
        color: tooltipColors.value.textColor,
        fontSize: 11
      },
      appendToBody: true,
      extraCssText: 'z-index: 9999 !important; box-shadow: 0 4px 12px rgba(0,0,0,0.15); border-radius: 6px;',
      formatter: (params) => {
        if (!params || params.length === 0) return ''

        // Find timestamp from the average series data
        const avgParam = params.find(p => p.seriesName === tr('Average') || p.seriesName === tr('Latency'))
        const firstParam = avgParam || params[0]
        const dataPoint = chartData.value[firstParam.dataIndex]
        let timeStr = ''
        if (dataPoint?.timestamp) {
          const date = new Date(dataPoint.timestamp)
          timeStr = showTime(date, { seconds: false })
        }

        const textColor = tooltipColors.value.textColor

        let rows = `<div style="font-size: 10px; opacity: 0.7; margin-bottom: 4px;">${timeStr}</div>`

        // Sort: average first, then agents
        const sorted = [...params].sort((a, b) => {
          if (a.seriesName === tr('Average') || a.seriesName === tr('Latency')) return -1
          if (b.seriesName === tr('Average') || b.seriesName === tr('Latency')) return 1
          return 0
        })

        for (const p of sorted) {
          // With time-axis + [timestamp, value] series data, p.value is the
          // tuple — pick element 1. Falls back to scalar for any legacy callers.
          const val = Array.isArray(p.value) ? p.value[1] : p.value
          if (val === null || val === undefined) continue
          const label = p.seriesName
          const isBold = label === tr('Average') || label === tr('Latency')
          rows += `
            <div style="display: flex; align-items: center; gap: 6px; margin-top: 2px;">
              <span style="display: inline-block; width: 8px; height: 8px; border-radius: 50%; background-color: ${p.color};"></span>
              <span style="font-weight: ${isBold ? 600 : 400}; font-size: ${isBold ? 12 : 11}px; color: ${textColor};">${label}:</span>
              <span style="font-weight: ${isBold ? 700 : 500}; font-size: ${isBold ? 12 : 11}px; color: ${textColor};">${formatLatency(val)}</span>
            </div>
          `
        }

        return rows
      },
      axisPointer: {
        type: 'line',
        lineStyle: {
          color: primaryColor,
          width: 1,
          type: 'dashed'
        }
      }
    },
    series
  }
})

// Watch for data changes
watch([() => props.data, () => props.agentSeries], () => {
  if (chartRef.value?.chart) {
    chartRef.value.chart.setOption(chartOption.value, { notMerge: true, lazyUpdate: true })
  }
}, { deep: true })
</script>

<style scoped>
.sites-latency-mini-chart {
  width: 100%;
  min-height: 40px;
  overflow: hidden;
}
</style>
