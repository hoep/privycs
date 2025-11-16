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
import { HeatmapChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  GridComponent,
  VisualMapComponent
} from 'echarts/components'
import VChart from 'vue-echarts'

// Register ECharts components
use([
  CanvasRenderer,
  HeatmapChart,
  TitleComponent,
  TooltipComponent,
  GridComponent,
  VisualMapComponent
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

// Transform connection history data for heatmap matrix
const heatmapData = computed(() => {
  if (!props.data || props.data.length === 0) {
    return { data: [], peers: [], times: [] }
  }

  // Extract unique timestamps and peer names
  const timestampSet = new Set()
  const peerMap = new Map() // peer_id -> peer_name

  props.data.forEach(point => {
    timestampSet.add(new Date(point.timestamp).getTime())
    if (!peerMap.has(point.peer_id)) {
      peerMap.set(point.peer_id, point.peer_name)
    }
  })

  // Sort timestamps and create time labels
  const sortedTimestamps = Array.from(timestampSet).sort((a, b) => a - b)
  const times = sortedTimestamps.map(ts => {
    const date = new Date(ts)
    return date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
  })

  // Get sorted peer IDs and names
  const peerIds = Array.from(peerMap.keys()).sort((a, b) => a - b)
  const peers = peerIds.map(id => peerMap.get(id))

  // Create a lookup map for quick access: timestamp_peerId -> is_connected
  const dataLookup = new Map()
  props.data.forEach(point => {
    const timestamp = new Date(point.timestamp).getTime()
    const key = `${timestamp}_${point.peer_id}`
    dataLookup.set(key, point.is_connected ? 1 : 0)
  })

  // Build matrix data [timeIndex, peerIndex, value]
  const data = []
  sortedTimestamps.forEach((timestamp, timeIndex) => {
    peerIds.forEach((peerId, peerIndex) => {
      const key = `${timestamp}_${peerId}`
      const value = dataLookup.get(key) ?? 0 // Default to disconnected if no data
      data.push([timeIndex, peerIndex, value])
    })
  })

  return { data, peers, times, sortedTimestamps }
})

// Chart colors based on theme
const getColors = () => {
  if (isDarkMode.value) {
    return {
      connected: '#10b981',  // green-500
      disconnected: '#ef4444',  // red-500
      text: '#e5e7eb',  // gray-200
      grid: 'rgba(75, 85, 99, 0.3)'  // gray-600/30
    }
  } else {
    return {
      connected: '#22c55e',  // green-600
      disconnected: '#dc2626',  // red-600
      text: '#1f2937',  // gray-900
      grid: 'rgba(0, 0, 0, 0.1)'
    }
  }
}

// ECharts option
const chartOption = computed(() => {
  const colors = getColors()
  const { data, peers, times, sortedTimestamps } = heatmapData.value

  // Determine label interval based on number of time points to avoid overlapping
  let interval = 0
  if (times.length > 72) {
    interval = Math.floor(times.length / 8) // Show ~8 labels for very long ranges
  } else if (times.length > 48) {
    interval = Math.floor(times.length / 10) // Show ~10 labels
  } else if (times.length > 24) {
    interval = 2 // Show every 3rd label
  } else if (times.length > 12) {
    interval = 1 // Show every other label
  }

  return {
    backgroundColor: 'transparent',
    grid: {
      left: '10',
      right: '10',
      bottom: '60',
      top: '10',
      containLabel: true
    },
    tooltip: {
      position: 'top',
      confine: true,
      backgroundColor: isDarkMode.value ? 'rgba(31, 41, 55, 0.95)' : 'rgba(255, 255, 255, 0.95)',
      borderColor: isDarkMode.value ? 'rgba(75, 85, 99, 0.5)' : 'rgba(229, 231, 235, 0.8)',
      borderWidth: 1,
      padding: 12,
      textStyle: {
        color: isDarkMode.value ? '#e5e7eb' : '#1f2937',
        fontSize: 13
      },
      formatter: (params) => {
        const peerName = peers[params.value[1]]
        const time = times[params.value[0]]
        const status = params.value[2] === 1 ? 'Connected' : 'Disconnected'
        const statusColor = params.value[2] === 1 ? colors.connected : colors.disconnected
        const timestamp = sortedTimestamps[params.value[0]]
        const fullTime = new Date(timestamp).toLocaleString('de-DE')

        return `<div style="font-weight: 600; margin-bottom: 8px; color: ${isDarkMode.value ? '#f3f4f6' : '#111827'};\">${peerName}</div>
        <div style="margin-bottom: 4px; color: ${isDarkMode.value ? '#d1d5db' : '#4b5563'}; font-size: 12px;">
          Time: <span style="font-weight: 600; color: ${isDarkMode.value ? '#f9fafb' : '#111827'};\">${fullTime}</span>
        </div>
        <div style="color: ${isDarkMode.value ? '#d1d5db' : '#4b5563'}; font-size: 12px;">
          Status: <span style="font-weight: 600; color: ${statusColor};\">${status}</span>
        </div>`
      }
    },
    xAxis: {
      type: 'category',
      data: times,
      splitArea: {
        show: true
      },
      axisLabel: {
        color: colors.text,
        fontSize: 11,
        rotate: 0,
        interval: interval
      },
      axisLine: {
        lineStyle: {
          color: colors.grid
        }
      }
    },
    yAxis: {
      type: 'category',
      data: peers,
      splitArea: {
        show: true
      },
      axisLabel: {
        color: colors.text,
        fontSize: 11
      },
      axisLine: {
        lineStyle: {
          color: colors.grid
        }
      }
    },
    visualMap: {
      min: 0,
      max: 1,
      calculable: false,
      orient: 'horizontal',
      left: 'center',
      bottom: '0%',
      inRange: {
        color: [colors.disconnected, colors.connected]
      },
      text: ['Connected', 'Disconnected'],
      textStyle: {
        color: colors.text,
        fontSize: 11
      }
    },
    series: [
      {
        name: 'Peer Connection Status',
        type: 'heatmap',
        data: data,
        label: {
          show: false
        },
        emphasis: {
          itemStyle: {
            shadowBlur: 10,
            shadowColor: 'rgba(0, 0, 0, 0.5)'
          }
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
