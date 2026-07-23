<template>
  <div class="metric-trend-chart" :style="{ height: height }">
    <v-chart
      ref="chartRef"
      :option="chartOption"
      :autoresize="true"
      :theme="currentTheme"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import {
  GridComponent,
  TooltipComponent,
  MarkLineComponent,
  MarkAreaComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([
  CanvasRenderer,
  LineChart,
  GridComponent,
  TooltipComponent,
  MarkLineComponent,
  MarkAreaComponent
])

// Use chart theme for colors and dark mode
const { isDarkMode, currentTheme, themeColors, tooltipColors } = useChartTheme()
const isDark = isDarkMode

// Props
interface Props {
  data: number[]
  title?: string
  unit?: string
  height?: string
  color?: string
  gradientColor?: string
  backgroundColor?: string
  backgroundColorDark?: string
  warningThreshold?: number
  criticalThreshold?: number
  maxPoints?: number
  smooth?: boolean
  showArea?: boolean
  animationDuration?: number
}

const props = withDefaults(defineProps<Props>(), {
  height: '120px',
  unit: '%',
  color: '#3B82F6', // Tailwind blue-500
  gradientColor: 'rgba(59, 130, 246, 0.15)',
  backgroundColor: 'transparent',
  backgroundColorDark: 'transparent',
  maxPoints: 60,
  smooth: true,
  showArea: true,
  animationDuration: 300
})

// Chart instance ref
const chartRef = ref()

// Generate time labels for last N points
const generateTimeLabels = (points: number) => {
  const labels = []
  const now = new Date()
  for (let i = points - 1; i >= 0; i--) {
    const time = new Date(now.getTime() - i * 5000) // 5 second intervals
    labels.push(time.toLocaleTimeString(undefined, {
      hour12: false,
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit'
    }))
  }
  return labels
}

// Compute chart data
const chartData = computed(() => {
  // Return raw data - let parent component manage trimming
  return [...props.data]
})

// Dynamic color based on value - uses theme colors with threshold fallbacks
const getColorForValue = (value: number) => {
  if (props.criticalThreshold && value >= props.criticalThreshold) {
    return '#EF4444' // red-500 for critical (semantic color)
  }
  if (props.warningThreshold && value >= props.warningThreshold) {
    return '#F59E0B' // amber-500 for warning (semantic color)
  }
  return themeColors.value[0] // Primary theme color
}

// Chart configuration
const chartOption = computed(() => {
  const latestValue = chartData.value[chartData.value.length - 1] || 0
  const lineColor = getColorForValue(latestValue)

  const currentBackground = isDark.value ? props.backgroundColorDark : props.backgroundColor

  return {
    backgroundColor: currentBackground,
    grid: {
      left: 8,
      right: 8,
      top: 8,
      bottom: 8,
      containLabel: false,
      backgroundColor: currentBackground
    },
    xAxis: {
      type: 'category',
      data: generateTimeLabels(chartData.value.length),
      show: false,
      boundaryGap: false
    },
    yAxis: {
      type: 'value',
      show: false,
      min: 0,
      max: 100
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
      formatter: (params: any) => {
        const point = params[0]
        if (!point || point.value === null || point.value === undefined || typeof point.value !== 'number') return ''
        return `
          <div style="font-size: 11px; opacity: 0.7;">${point.name}</div>
          <div style="font-weight: 600; margin-top: 2px;">
            ${props.title || 'Value'}: ${point.value.toFixed(1)}${props.unit}
          </div>
        `
      }
    },
    series: [
      {
        type: 'line',
        data: chartData.value,
        smooth: props.smooth,
        symbol: 'none',
        sampling: 'lttb',
        lineStyle: {
          width: 2,
          color: lineColor,
          shadowColor: lineColor,
          shadowBlur: 4
        },
        areaStyle: props.showArea ? {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: lineColor + '4D' }, // 30% opacity
              { offset: 1, color: lineColor + '0D' }  // 5% opacity
            ]
          }
        } : null,
        markLine: {
          silent: true,
          symbol: 'none',
          animation: false,
          label: {
            show: false
          },
          lineStyle: {
            type: 'solid',
            width: 1,
            opacity: 0.3
          },
          data: [
            ...(props.warningThreshold ? [{
              yAxis: props.warningThreshold,
              lineStyle: { color: '#F59E0B', opacity: 0.2 }
            }] : []),
            ...(props.criticalThreshold ? [{
              yAxis: props.criticalThreshold,
              lineStyle: { color: '#EF4444', opacity: 0.2 }
            }] : [])
          ]
        },
        animationDuration: props.animationDuration,
        animationEasing: 'cubicOut',
        animationDelay: 0
      }
    ]
  }
})

// Update chart with new data point
const addDataPoint = (value: number) => {
  const chart = chartRef.value?.chart
  if (!chart) return

  // Shift and add new data
  const newData = [...chartData.value.slice(1), value]

  // Update chart efficiently
  chart.setOption({
    xAxis: {
      data: generateTimeLabels(props.maxPoints)
    },
    series: [{
      data: newData
    }]
  }, {
    notMerge: false,
    lazyUpdate: true,
    silent: true
  })
}

// Watch for data changes
watch(() => props.data, (newData) => {
  if (newData.length > 0 && chartRef.value?.chart) {
    // For smooth real-time updates
    const latestValue = newData[newData.length - 1]
    addDataPoint(latestValue)
  }
}, { deep: true })

// Expose methods
defineExpose({
  addDataPoint,
  chart: chartRef
})
</script>

<style>
.metric-trend-chart {
  width: 100%;
  min-height: 60px;
  background: var(--ui-card, rgba(255, 255, 255, 0.7));
  border-radius: 12px;
  border: 1px solid var(--ui-border, rgba(0, 0, 0, 0.1));
  overflow: hidden;
  transition: background-color 0.2s ease, border-color 0.2s ease;
  /* No z-index: it would lift the chart above the static page header (the mobile
     hamburger got covered). position:relative alone is enough here; tooltips are
     portaled by ECharts. */
  position: relative;
}

/* Global ECharts tooltip z-index fix */
:global(.echarts-tooltip) {
  z-index: 9999 !important;
}
</style>
