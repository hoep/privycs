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
  DataZoomComponent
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
  DataZoomComponent
])

const props = defineProps({
  data: {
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

// Calculate bandwidth (rate per second) from traffic data
const bandwidthData = computed(() => {
  return props.data.map((d, i) => {
    if (i === 0) return { timestamp: d.timestamp, rx_bandwidth: 0, tx_bandwidth: 0 }

    const timeDiff = (new Date(d.timestamp) - new Date(props.data[i-1].timestamp)) / 1000 // seconds
    const rx_bandwidth = (d.rx_bytes - props.data[i-1].rx_bytes) / timeDiff / 1024 / 1024 // MB/s
    const tx_bandwidth = (d.tx_bytes - props.data[i-1].tx_bytes) / timeDiff / 1024 / 1024 // MB/s

    return {
      timestamp: d.timestamp,
      rx_bandwidth: Math.max(0, rx_bandwidth), // Prevent negative values from counter resets
      tx_bandwidth: Math.max(0, tx_bandwidth)
    }
  })
})

const timestamps = computed(() => bandwidthData.value.map(d => new Date(d.timestamp)))
const rxBandwidth = computed(() => bandwidthData.value.map(d => d.rx_bandwidth))
const txBandwidth = computed(() => bandwidthData.value.map(d => -d.tx_bandwidth)) // Negative for mirrored display

// Chart colors based on theme
const getColors = () => {
  if (isDarkMode.value) {
    return {
      rxLine: '#3b82f6',  // blue-500
      rxArea: 'rgba(59, 130, 246, 0.4)',
      txLine: '#10b981',  // green-500
      txArea: 'rgba(16, 185, 129, 0.4)',
      text: '#e5e7eb',  // gray-200
      grid: 'rgba(75, 85, 99, 0.3)'  // gray-600/30
    }
  } else {
    return {
      rxLine: '#3b82f6',  // blue-500
      rxArea: 'rgba(59, 130, 246, 0.4)',
      txLine: '#10b981',  // green-500
      txArea: 'rgba(16, 185, 129, 0.4)',
      text: '#111827',  // gray-900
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
      bottom: '3%',
      top: '15%',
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
        }
      },
      formatter: (params) => {
        const date = new Date(params[0].axisValue)
        const formattedDate = date.toLocaleString('de-DE', {
          day: '2-digit',
          month: '2-digit',
          hour: '2-digit',
          minute: '2-digit',
          second: '2-digit'
        })

        let tooltip = `<div style="margin-bottom: 8px; font-weight: 600; color: ${isDarkMode.value ? '#f3f4f6' : '#111827'}; font-size: 13px; border-bottom: 1px solid ${isDarkMode.value ? 'rgba(75, 85, 99, 0.5)' : 'rgba(229, 231, 235, 0.8)'}; padding-bottom: 6px;">${formattedDate}</div>`

        params.forEach(param => {
          const value = Math.abs(param.value[1]) // Show absolute value (TX is negative in chart)
          const color = param.color

          tooltip += `<div style="display: flex; align-items: center; margin-top: 6px; gap: 8px;">
            <span style="background-color: ${color}; width: 10px; height: 10px; border-radius: 50%; flex-shrink: 0;"></span>
            <span style="color: ${isDarkMode.value ? '#d1d5db' : '#4b5563'}; font-size: 12px;">
              ${param.seriesName}:
              <span style="font-weight: 600; color: ${isDarkMode.value ? '#f9fafb' : '#111827'};">
                ${value.toFixed(2)} MB/s
              </span>
            </span>
          </div>`
        })

        return tooltip
      }
    },
    legend: {
      data: ['RX (Received)', 'TX (Transmitted)'],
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
          return date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
        }
      },
      splitLine: {
        show: true,
        lineStyle: {
          color: colors.grid
        }
      }
    },
    yAxis: {
      type: 'value',
      name: 'Bandwidth (MB/s)',
      axisLine: {
        lineStyle: {
          color: colors.grid
        }
      },
      axisLabel: {
        color: colors.text
      },
      splitLine: {
        lineStyle: {
          color: colors.grid
        }
      }
    },
    series: [
      {
        name: 'RX (Received)',
        type: 'line',
        smooth: true,
        symbol: 'none',
        sampling: 'lttb',
        data: timestamps.value.map((ts, idx) => [ts, rxBandwidth.value[idx]]),
        itemStyle: {
          color: colors.rxLine
        },
        lineStyle: {
          width: 2,
          color: colors.rxLine
        },
        areaStyle: {
          color: colors.rxArea
        }
      },
      {
        name: 'TX (Transmitted)',
        type: 'line',
        smooth: true,
        symbol: 'none',
        sampling: 'lttb',
        data: timestamps.value.map((ts, idx) => [ts, txBandwidth.value[idx]]),
        itemStyle: {
          color: colors.txLine
        },
        lineStyle: {
          width: 2,
          color: colors.txLine
        },
        areaStyle: {
          color: colors.txArea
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
