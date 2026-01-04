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
import { ref, computed, watch } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import VChart from 'vue-echarts'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([
  CanvasRenderer,
  LineChart,
  GridComponent,
  TooltipComponent
])

// Props
const props = defineProps({
  data: {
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

// Compute chart data - extract latency values and timestamps
const chartData = computed(() => {
  if (!props.data || props.data.length === 0) {
    return []
  }
  return props.data.map(point => ({
    value: point.latency_ms || point.latency || point,
    timestamp: point.timestamp
  }))
})

// Compute min/max with smart padding (percentage-based for small values)
const dataStats = computed(() => {
  const values = chartData.value.map(d => d.value)
  if (values.length === 0) return { min: 0, max: 1, avg: 0 }

  const min = Math.min(...values)
  const max = Math.max(...values)
  const avg = values.reduce((a, b) => a + b, 0) / values.length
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

// Chart configuration - minimal, clean area spline with tooltip
const chartOption = computed(() => {
  const primaryColor = themeColors.value[0] || '#3B82F6'
  const isDark = isDarkMode.value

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
      type: 'category',
      data: chartData.value.map((_, i) => i),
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
        const point = params[0]
        if (!point || point.value === null || point.value === undefined) return ''

        const dataPoint = chartData.value[point.dataIndex]
        let timeStr = ''
        if (dataPoint?.timestamp) {
          const date = new Date(dataPoint.timestamp)
          timeStr = date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
        }

        // Use theme-aware text color for the value (bold)
        const textColor = tooltipColors.value.textColor

        return `
          <div style="font-size: 10px; opacity: 0.7; margin-bottom: 4px;">${timeStr}</div>
          <div style="display: flex; align-items: center; gap: 6px;">
            <span style="display: inline-block; width: 8px; height: 8px; border-radius: 50%; background-color: ${primaryColor};"></span>
            <span style="font-weight: 600; font-size: 12px; color: ${textColor};">Latency:</span>
            <span style="font-weight: 700; font-size: 12px; color: ${textColor};">${formatLatency(point.value)}</span>
          </div>
        `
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
    series: [
      {
        type: 'line',
        data: chartData.value.map(d => d.value),
        smooth: 0.4,
        symbol: 'circle',
        symbolSize: 0,
        showSymbol: false,
        emphasis: {
          scale: true,
          focus: 'series',
          itemStyle: {
            borderWidth: 2,
            borderColor: '#fff',
            shadowBlur: 8,
            shadowColor: primaryColor
          }
        },
        sampling: 'lttb',
        lineStyle: {
          width: 1.5,
          color: primaryColor
        },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: primaryColor + '40' },
              { offset: 1, color: primaryColor + '08' }
            ]
          }
        },
        animationDuration: 500,
        animationEasing: 'cubicOut'
      }
    ]
  }
})

// Watch for data changes
watch(() => props.data, () => {
  if (chartRef.value?.chart) {
    chartRef.value.chart.setOption({
      yAxis: {
        min: dataStats.value.min,
        max: dataStats.value.max
      },
      series: [{
        data: chartData.value.map(d => d.value)
      }]
    }, { notMerge: false, lazyUpdate: true })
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
