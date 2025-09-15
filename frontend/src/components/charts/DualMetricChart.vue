<template>
  <div class="dual-metric-chart" :style="{ height: height }">
    <v-chart 
      ref="chartRef"
      :option="chartOption" 
      :autoresize="true"
      :theme="isDark ? 'dark' : ''"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import {
  GridComponent,
  TooltipComponent,
  LegendComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import { useTheme } from '@/composables/useTheme'

// Register ECharts components
use([
  CanvasRenderer,
  LineChart,
  GridComponent,
  TooltipComponent,
  LegendComponent
])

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
}

const props = withDefaults(defineProps<Props>(), {
  height: '60px',
  throughputColor: '#8B5CF6', // Violet-500 (VPN theme color)
  latencyColor: '#F59E0B', // Amber-500
  backgroundColor: 'rgba(255, 255, 255, 0.6)',
  backgroundColorDark: 'rgba(51, 65, 85, 0.8)',
  maxPoints: 60,
  throughputUnit: 'MB/s',
  latencyUnit: 'ms'
})

const chartRef = ref()
const { isDark } = useTheme()

// Processed data with history management
const processedThroughputData = computed(() => {
  let dataPoints = [...props.throughputData]
  
  // Trim if more than maxPoints
  if (dataPoints.length > props.maxPoints) {
    dataPoints = dataPoints.slice(-props.maxPoints)
  }
  
  return dataPoints
})

const processedLatencyData = computed(() => {
  let dataPoints = [...props.latencyData]
  
  // Trim if more than maxPoints
  if (dataPoints.length > props.maxPoints) {
    dataPoints = dataPoints.slice(-props.maxPoints)
  }
  
  return dataPoints
})

// Generate time labels for X-axis
const generateTimeLabels = (count: number) => {
  const labels = []
  for (let i = count - 1; i >= 0; i--) {
    labels.push(`-${i * 5}s`)
  }
  return labels
}

// Chart configuration
const chartOption = computed(() => {
  const currentBackground = isDark.value ? props.backgroundColorDark : props.backgroundColor
  
  return {
    backgroundColor: currentBackground,
    grid: {
      left: 8,
      right: 8,
      top: 8,
      bottom: 8,
      containLabel: false
    },
    tooltip: {
      trigger: 'axis',
      backgroundColor: isDark.value ? 'rgba(15, 23, 42, 0.9)' : 'rgba(255, 255, 255, 0.9)',
      borderColor: isDark.value ? 'rgba(51, 65, 85, 0.8)' : 'rgba(229, 231, 235, 0.8)',
      appendToBody: true,
      extraCssText: 'z-index: 9999 !important; pointer-events: none;',
      textStyle: {
        color: isDark.value ? '#f1f5f9' : '#1f2937'
      },
      formatter: function (params: any) {
        if (!params || params.length === 0) return ''
        let result = ''
        const dataIndex = params[0]?.dataIndex
        
        params.forEach((param: any, index: number) => {
          if (param && param.value !== null && param.value !== undefined) {
            if (param.seriesName === 'Throughput') {
              // Use original value if available, otherwise format from bytes
              if (props.throughputOriginal && props.throughputOriginal[dataIndex]) {
                result += `${param.seriesName}: ${props.throughputOriginal[dataIndex]}`
              } else {
                // Fallback: format from bytes/second
                const bytes = param.value
                let formattedValue = ''
                if (bytes >= 1024 * 1024 * 1024) {
                  formattedValue = `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GB/s`
                } else if (bytes >= 1024 * 1024) {
                  formattedValue = `${(bytes / (1024 * 1024)).toFixed(1)} MB/s`
                } else if (bytes >= 1024) {
                  formattedValue = `${(bytes / 1024).toFixed(1)} KB/s`
                } else {
                  formattedValue = `${bytes.toFixed(0)} B/s`
                }
                result += `${param.seriesName}: ${formattedValue}`
              }
            } else if (param.seriesName === 'Latency') {
              // Round latency to 1 decimal place
              result += `${param.seriesName}: ${param.value.toFixed(1)} ${props.latencyUnit}`
            } else {
              result += `${param.seriesName}: ${param.value}`
            }
            if (index < params.length - 1) result += '<br/>'
          }
        })
        return result
      }
    },
    xAxis: {
      type: 'category',
      data: generateTimeLabels(Math.max(processedThroughputData.value.length, processedLatencyData.value.length)),
      show: false,
      boundaryGap: false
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
        name: 'Throughput',
        type: 'line',
        yAxisIndex: 0,
        data: processedThroughputData.value,
        smooth: true,
        symbol: 'none',
        lineStyle: {
          color: props.throughputColor,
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
                color: props.throughputColor.replace(')', ', 0.3)').replace('rgb', 'rgba')
              },
              {
                offset: 1,
                color: props.throughputColor.replace(')', ', 0.05)').replace('rgb', 'rgba')
              }
            ]
          }
        },
        animationDuration: 300,
        animationEasing: 'cubicOut'
      },
      {
        name: 'Latency',
        type: 'line',
        yAxisIndex: 1,
        data: processedLatencyData.value,
        smooth: true,
        symbol: 'none',
        lineStyle: {
          color: props.latencyColor,
          width: 2
        },
        animationDuration: 300,
        animationEasing: 'cubicOut'
      }
    ],
    animationDuration: 300,
    animationEasing: 'cubicOut'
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
  position: relative;
  z-index: 50;
}

.dual-metric-chart .dark {
  background-color: rgba(51, 65, 85, 0.8);
}

/* Global ECharts tooltip z-index fix */
:global(.echarts-tooltip) {
  z-index: 9999 !important;
}
</style>