<template>
  <div class="dual-metric-chart" :style="{ height: height }">
    <v-chart
      ref="chartRef"
      :option="chartOption"
      :autoresize="true"
      :theme="currentTheme"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, BarChart } from 'echarts/charts'
import {
  GridComponent,
  TooltipComponent,
  LegendComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([
  CanvasRenderer,
  LineChart,
  BarChart,
  GridComponent,
  TooltipComponent,
  LegendComponent
])

// Use chart theme for colors and dark mode
const { isDarkMode, themeColors, tooltipColors } = useChartTheme()
const isDark = isDarkMode

// Props
interface Props {
  throughputData: number[]
  latencyData: number[]
  throughputOriginal?: string[]  // Original throughput values with units
  height?: string
  throughputColor?: string
  latencyColor?: string
  backgroundColor?: string
  backgroundColorDark?: string
  maxPoints?: number
  throughputUnit?: string
  latencyUnit?: string
  throughputLabel?: string
  latencyLabel?: string
  throughputType?: 'line' | 'bar'  // render the throughput series as a line (default) or as bars
}

const props = withDefaults(defineProps<Props>(), {
  height: '60px',
  throughputColor: '#8B5CF6', // Violet-500 (VPN theme color)
  latencyColor: '#F59E0B', // Amber-500
  backgroundColor: 'transparent',
  backgroundColorDark: 'transparent',
  maxPoints: 60,
  throughputUnit: 'MB/s',
  latencyUnit: 'ms',
  throughputLabel: 'Throughput',
  latencyLabel: 'Latency',
  throughputType: 'line'
})

const chartRef = ref()
const { currentTheme } = useChartTheme()

// Format bytes helper function
const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 B/s'
  const k = 1024
  const sizes = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const i = Math.floor(Math.log(Math.abs(bytes)) / Math.log(k))
  const value = bytes / Math.pow(k, i)
  return value.toFixed(1) + ' ' + sizes[i]
}

// Processed data with history management
const processedThroughputData = computed(() => {
  // Return raw data - let parent component manage trimming
  return [...props.throughputData]
})

const processedLatencyData = computed(() => {
  // Return raw data - let parent component manage trimming
  return [...props.latencyData]
})

// Generate time labels for X-axis (like Memory Usage chart)
const generateTimeLabels = (count: number) => {
  const labels = []
  const now = new Date()
  for (let i = count - 1; i >= 0; i--) {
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

// Chart configuration
const chartOption = computed(() => {
  return {
    backgroundColor: 'transparent',
    grid: {
      left: 8,
      right: 8,
      top: 8,
      bottom: 8,
      containLabel: false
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
        if (!params || params.length === 0) return ''

        // Get time from first parameter
        const timeLabel = params[0]?.name || ''
        const dataIndex = params[0]?.dataIndex

        let tooltipContent = ''

        // Time display at top (like Memory Usage chart)
        if (timeLabel) {
          tooltipContent += `<div style="font-size: 11px; opacity: 0.7; margin-bottom: 4px;">${timeLabel}</div>`
        }

        // Metrics with color indicators and same styling as Memory Usage
        params.forEach((param: any, index: number) => {
          if (param && param.value !== null && param.value !== undefined) {
            // Color circle indicator based on series
            let colorCircle = ''
            let formattedValue = ''

            if (param.seriesName === props.throughputLabel) {
              colorCircle = `<span style="display: inline-block; width: 8px; height: 8px; border-radius: 50%; background-color: ${themeColors.value[0]}; margin-right: 6px;"></span>`

              // Check if throughputUnit is for bytes/bandwidth (MB/s, KB/s, etc.) or percentage
              if (props.throughputUnit.includes('/s') || props.throughputUnit.includes('B')) {
                // Bandwidth data - format as bytes
                formattedValue = formatBytes(param.value)
              } else {
                // Other units (%, ms, etc.) - use value directly with unit
                formattedValue = `${param.value.toFixed(1)} ${props.throughputUnit}`
              }
            } else if (param.seriesName === props.latencyLabel) {
              // Use same color as series (themeColors[3] for max contrast)
              const secondColor = themeColors.value[3] || themeColors.value[2]
              colorCircle = `<span style="display: inline-block; width: 8px; height: 8px; border-radius: 50%; background-color: ${secondColor}; margin-right: 6px;"></span>`

              // Check if latencyUnit is for bytes/bandwidth or other units
              if (props.latencyUnit.includes('/s') || props.latencyUnit.includes('B')) {
                // Bandwidth data - format as bytes
                formattedValue = formatBytes(param.value)
              } else {
                // Other units (%, ms, etc.) - use value directly with unit
                formattedValue = `${param.value.toFixed(1)} ${props.latencyUnit}`
              }
            }

            // Add metric line with same styling as Memory Usage chart
            tooltipContent += `
              <div style="font-weight: 600; margin-top: 2px;">
                ${colorCircle}${param.seriesName}: ${formattedValue}
              </div>
            `
          }
        })

        return tooltipContent
      }
    },
    xAxis: {
      type: 'category',
      data: generateTimeLabels(Math.max(processedThroughputData.value.length, processedLatencyData.value.length)),
      show: false,
      boundaryGap: props.throughputType === 'bar'
    },
    yAxis: [
      {
        type: 'value',
        show: false,
        splitLine: { show: false },
        name: 'Throughput',
        position: 'left',
        min: function (value: any) {
          return value.min > 0 ? Math.max(0, value.min * 0.9) : 0
        },
        max: function (value: any) {
          return value.max * 1.1
        }
      },
      {
        type: 'value',
        show: false,
        splitLine: { show: false },
        name: 'Latency',
        position: 'right',
        min: function (value: any) {
          return value.min > 0 ? Math.max(0, value.min * 0.9) : 0
        },
        max: function (value: any) {
          return value.max * 1.1
        }
      }
    ],
    series: [
      {
        name: props.throughputLabel,
        type: props.throughputType,
        yAxisIndex: 0,
        data: processedThroughputData.value,
        smooth: true,
        symbol: 'none',
        barWidth: '55%',
        itemStyle: {
          color: themeColors.value[0],
          borderRadius: [3, 3, 0, 0]
        },
        lineStyle: {
          color: themeColors.value[0], // First color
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
                color: themeColors.value[0] + '4D' // 30% opacity
              },
              {
                offset: 1,
                color: themeColors.value[0] + '0D' // 5% opacity
              }
            ]
          }
        },
        animationDuration: 300,
        animationEasing: 'cubicOut'
      },
      {
        name: props.latencyLabel,
        type: 'line',
        yAxisIndex: 1,
        data: processedLatencyData.value,
        smooth: true,
        symbol: 'none',
        lineStyle: {
          color: themeColors.value[3] || themeColors.value[2], // Fourth color for max contrast
          width: 2
        },
        animationDuration: 300,
        animationEasing: 'cubicOut'
      }
    ],
    // Animation fully OFF. The x-axis time labels change every refresh, so ECharts treats
    // each update as a fresh render and replays the bar grow-from-zero ("jump"). That is the
    // INITIAL animation, so animationDurationUpdate:0 alone did not stop it. With animation
    // off, bars snap to their values and the chart simply scrolls right-to-left as the data
    // array shifts.
    animation: false
  }
})

// Handle theme changes
watch(isDark, async () => {
  if (chartRef.value) {
    await nextTick()
    chartRef.value.setOption(chartOption.value, true)
  }
})

onMounted(() => {
  // Initial render
})

onUnmounted(() => {
  if (chartRef.value) {
    chartRef.value.dispose()
  }
})
</script>

<style>
.dual-metric-chart {
  width: 100%;
  border-radius: 0.5rem;
  /* position:relative anchors the absolutely-positioned trend badges; it must NOT
     carry a z-index. z-index:50 here lifted the whole chart above the static page
     header, so on mobile the CPU/memory charts painted over the hamburger button.
     Tooltips are portaled by ECharts (their own z-9999), so the container needs no
     stacking boost of its own. */
  position: relative;
}

/* Global ECharts tooltip z-index fix */
:global(.echarts-tooltip) {
  z-index: 9999 !important;
}
</style>
