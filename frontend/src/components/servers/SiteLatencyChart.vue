<template>
  <div>
    <v-chart
      ref="chartRef"
      class="chart"
      :option="chartOption"
      :theme="isDarkMode ? 'dark' : 'light'"
      autoresize
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DataZoomComponent,
  MarkLineComponent,
  MarkPointComponent
} from 'echarts/components'
import VChart from 'vue-echarts'

// Register ECharts components
use([
  CanvasRenderer,
  LineChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DataZoomComponent,
  MarkLineComponent,
  MarkPointComponent
])

const props = defineProps({
  history: {
    type: Array,
    required: true
  },
  timeRange: {
    type: String,
    default: '1h'
  }
})

const chartRef = ref(null)

// Dark mode detection
const isDarkMode = ref(document.documentElement.classList.contains('dark'))
let darkModeObserver = null

// Prepare chart data
const chartData = computed(() => {
  return props.history.map(point => ({
    timestamp: new Date(point.timestamp),
    latency: point.latency_ms,
    packetLoss: point.packet_loss_percent
  }))
})

const timestamps = computed(() => chartData.value.map(d => d.timestamp))
const latencies = computed(() => chartData.value.map(d => d.latency))
const packetLoss = computed(() => chartData.value.map(d => d.packetLoss))

// Calculate statistics
const avgLatency = computed(() => {
  if (latencies.value.length === 0) return 0
  return latencies.value.reduce((a, b) => a + b, 0) / latencies.value.length
})

const maxLatency = computed(() => {
  if (latencies.value.length === 0) return 0
  return Math.max(...latencies.value)
})

const minLatency = computed(() => {
  if (latencies.value.length === 0) return 0
  return Math.min(...latencies.value)
})

// Chart colors based on theme
const getColors = () => {
  if (isDarkMode.value) {
    return {
      latencyLine: '#60a5fa',  // blue-400
      latencyArea: 'rgba(96, 165, 250, 0.1)',
      packetLossLine: '#f87171',  // red-400
      packetLossArea: 'rgba(248, 113, 113, 0.1)',
      avgLine: '#34d399',  // green-400
      text: '#e5e7eb',  // gray-200
      grid: 'rgba(75, 85, 99, 0.3)'  // gray-600/30
    }
  } else {
    return {
      latencyLine: '#3b82f6',  // blue-600
      latencyArea: 'rgba(59, 130, 246, 0.1)',
      packetLossLine: '#ef4444',  // red-600
      packetLossArea: 'rgba(239, 68, 68, 0.1)',
      avgLine: '#10b981',  // green-600
      text: '#1f2937',  // gray-900
      grid: 'rgba(0, 0, 0, 0.1)'
    }
  }
}

// ECharts option
const chartOption = computed(() => {
  const colors = getColors()

  return {
    backgroundColor: 'transparent',
    grid: {
      left: '3%',
      right: '4%',
      bottom: '15%',
      top: '10%',
      containLabel: true
    },
    tooltip: {
      trigger: 'axis',
      confine: true,
      backgroundColor: isDarkMode.value ? 'rgba(31, 41, 55, 0.95)' : 'rgba(255, 255, 255, 0.95)',
      borderColor: isDarkMode.value ? 'rgba(75, 85, 99, 0.5)' : 'rgba(229, 231, 235, 0.8)',
      borderWidth: 1,
      padding: 12,
      textStyle: {
        color: isDarkMode.value ? '#e5e7eb' : '#1f2937',
        fontSize: 13,
        fontFamily: 'Inter, system-ui, -apple-system, sans-serif'
      },
      axisPointer: {
        type: 'cross',
        crossStyle: {
          color: isDarkMode.value ? '#6b7280' : '#9ca3af'
        },
        label: {
          backgroundColor: isDarkMode.value ? '#374151' : '#6b7280',
          color: '#ffffff',
          fontSize: 12,
          padding: [4, 8],
          borderRadius: 4
        }
      },
      formatter: (params) => {
        const date = new Date(params[0].axisValue)
        const formattedDate = date.toLocaleString('de-DE', {
          day: '2-digit',
          month: '2-digit',
          year: 'numeric',
          hour: '2-digit',
          minute: '2-digit',
          second: '2-digit'
        })

        let tooltip = `<div style="margin-bottom: 8px; font-weight: 600; color: ${isDarkMode.value ? '#f3f4f6' : '#111827'}; font-size: 13px; border-bottom: 1px solid ${isDarkMode.value ? 'rgba(75, 85, 99, 0.5)' : 'rgba(229, 231, 235, 0.8)'}; padding-bottom: 6px;">${formattedDate}</div>`

        params.forEach(param => {
          const value = Array.isArray(param.value) ? param.value[1] : param.value
          const unit = param.seriesName.includes('Packet Loss') ? '%' : 'ms'
          const color = param.color

          tooltip += `<div style="display: flex; align-items: center; margin-top: 6px; gap: 8px;">
            <span style="background-color: ${color}; width: 10px; height: 10px; border-radius: 50%; flex-shrink: 0;"></span>
            <span style="color: ${isDarkMode.value ? '#d1d5db' : '#4b5563'}; font-size: 12px;">
              ${param.seriesName}:
              <span style="font-weight: 600; color: ${isDarkMode.value ? '#f9fafb' : '#111827'};">
                ${value !== null && value !== undefined ? value.toFixed(2) : 'N/A'}${unit}
              </span>
            </span>
          </div>`
        })

        return tooltip
      }
    },
    legend: {
      data: ['Latency', 'Packet Loss', 'Average Latency'],
      top: 0,
      textStyle: {
        color: colors.text
      }
    },
    xAxis: {
      type: 'time',
      boundaryGap: false,
      axisLine: {
        lineStyle: {
          color: colors.grid
        }
      },
      axisLabel: {
        color: colors.text,
        formatter: (value) => {
          const date = new Date(value)
          return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
        }
      },
      splitLine: {
        show: true,
        lineStyle: {
          color: colors.grid
        }
      }
    },
    yAxis: [
      {
        type: 'value',
        name: 'Latency (ms)',
        position: 'left',
        axisLine: {
          lineStyle: {
            color: colors.latencyLine
          }
        },
        axisLabel: {
          color: colors.text,
          formatter: '{value} ms'
        },
        splitLine: {
          lineStyle: {
            color: colors.grid
          }
        }
      },
      {
        type: 'value',
        name: 'Packet Loss (%)',
        position: 'right',
        max: 100,
        axisLine: {
          lineStyle: {
            color: colors.packetLossLine
          }
        },
        axisLabel: {
          color: colors.text,
          formatter: '{value}%'
        },
        splitLine: {
          show: false
        }
      }
    ],
    dataZoom: [
      {
        type: 'inside',
        start: 0,
        end: 100,
        xAxisIndex: [0]
      },
      {
        type: 'slider',
        start: 0,
        end: 100,
        xAxisIndex: [0],
        height: 20,
        bottom: 10,
        handleSize: '80%',
        textStyle: {
          color: colors.text
        },
        borderColor: colors.grid,
        fillerColor: isDarkMode.value ? 'rgba(96, 165, 250, 0.2)' : 'rgba(59, 130, 246, 0.2)',
        handleStyle: {
          color: colors.latencyLine
        }
      }
    ],
    series: [
      {
        name: 'Latency',
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        yAxisIndex: 0,
        data: timestamps.value.map((ts, idx) => [ts, latencies.value[idx]]),
        itemStyle: {
          color: colors.latencyLine
        },
        lineStyle: {
          width: 2,
          color: colors.latencyLine
        },
        areaStyle: {
          color: colors.latencyArea
        },
        markPoint: {
          data: [
            {
              type: 'max',
              name: 'Max',
              label: {
                formatter: '{c} ms'
              }
            },
            {
              type: 'min',
              name: 'Min',
              label: {
                formatter: '{c} ms'
              }
            }
          ]
        },
        markLine: {
          silent: true,
          lineStyle: {
            color: colors.avgLine,
            type: 'dashed',
            width: 2
          },
          data: [
            {
              yAxis: avgLatency.value,
              label: {
                formatter: `Avg: ${avgLatency.value.toFixed(2)} ms`,
                color: colors.text
              }
            }
          ]
        }
      },
      {
        name: 'Packet Loss',
        type: 'line',
        smooth: true,
        symbol: 'diamond',
        symbolSize: 6,
        yAxisIndex: 1,
        data: timestamps.value.map((ts, idx) => [ts, packetLoss.value[idx]]),
        itemStyle: {
          color: colors.packetLossLine
        },
        lineStyle: {
          width: 2,
          color: colors.packetLossLine,
          type: 'dashed'
        },
        areaStyle: {
          color: colors.packetLossArea
        }
      }
    ]
  }
})

// Watch for theme changes
watch(isDarkMode, () => {
  // Chart will automatically re-render with new theme
})

// Setup dark mode observer
onMounted(() => {
  darkModeObserver = new MutationObserver(() => {
    isDarkMode.value = document.documentElement.classList.contains('dark')
  })

  darkModeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['class']
  })
})

onUnmounted(() => {
  if (darkModeObserver) {
    darkModeObserver.disconnect()
  }
})
</script>

<style scoped>
.chart {
  height: 400px;
  width: 100%;
}
</style>
