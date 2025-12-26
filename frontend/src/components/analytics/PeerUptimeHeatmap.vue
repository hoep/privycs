<template>
  <div class="chart-container">
    <!-- Truncation warning -->
    <div v-if="isTruncated" class="truncation-warning">
      Showing top {{ maxPeers }} of {{ totalPeers }} peers (sorted by activity)
    </div>
    <v-chart
      v-if="hasData"
      ref="chartRef"
      :class="['chart', dynamicHeightClass]"
      :option="chartOption"
      :theme="currentTheme"
      autoresize
    />
    <div v-else class="empty-state">
      <div class="empty-icon">
        <svg class="w-12 h-12 text-gray-400 dark:text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 17v-2m3 2v-4m3 4v-6m2 10H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
        </svg>
      </div>
      <p class="empty-title">No Connection History</p>
      <p class="empty-subtitle">Peer uptime heatmap will appear here</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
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
import { useChartTheme } from '@/composables/useChartTheme'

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

// Use chart theme composable for dark mode detection
const { isDarkMode, currentTheme } = useChartTheme()

// Configuration
const maxPeers = 15

// Check if we have data
const hasData = computed(() => props.data && props.data.length > 0)

// Total peers count (unique peer_ids)
const totalPeers = computed(() => {
  if (!props.data || props.data.length === 0) return 0
  const peerSet = new Set(props.data.map(p => p.peer_id))
  return peerSet.size
})

// Check if data is truncated
const isTruncated = computed(() => totalPeers.value > maxPeers)

// Dynamic height class based on number of peers
const dynamicHeightClass = computed(() => {
  const count = Math.min(totalPeers.value, maxPeers)
  if (count <= 5) return 'chart-sm'
  if (count <= 10) return 'chart-md'
  return 'chart-lg'
})

// Transform connection history data for heatmap matrix - LOGIC UNCHANGED
const heatmapData = computed(() => {
  if (!props.data || props.data.length === 0) {
    return { data: [], peers: [], times: [], sortedTimestamps: [] }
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

  // Get sorted peer IDs and names, limit to maxPeers
  const allPeerIds = Array.from(peerMap.keys()).sort((a, b) => a - b)
  const peerIds = allPeerIds.slice(0, maxPeers)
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

// Get colors based on theme
const getColors = () => {
  const dark = isDarkMode.value
  return {
    text: dark ? '#e5e7eb' : '#374151',
    textMuted: dark ? '#9ca3af' : '#6b7280',
    grid: dark ? 'rgba(75, 85, 99, 0.2)' : 'rgba(209, 213, 219, 0.5)',
    tooltipBg: dark ? 'rgba(17, 24, 39, 0.95)' : 'rgba(255, 255, 255, 0.98)',
    tooltipBorder: dark ? 'rgba(75, 85, 99, 0.4)' : 'rgba(229, 231, 235, 0.8)',
    connected: dark ? '#34d399' : '#10b981',
    disconnected: dark ? '#f87171' : '#ef4444'
  }
}

// ECharts option with modern styling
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
    animation: true,
    animationDuration: 800,
    animationEasing: 'cubicOut',
    grid: {
      left: 20,
      right: 20,
      bottom: 60,
      top: 20,
      containLabel: true
    },
    tooltip: {
      position: 'top',
      confine: true,
      backgroundColor: colors.tooltipBg,
      borderColor: colors.tooltipBorder,
      borderWidth: 1,
      borderRadius: 12,
      padding: [14, 18],
      extraCssText: 'box-shadow: 0 10px 40px -10px rgba(0,0,0,0.3); backdrop-filter: blur(8px);',
      textStyle: {
        color: colors.text,
        fontSize: 13,
        fontFamily: 'Inter, system-ui, -apple-system, sans-serif'
      },
      formatter: (params) => {
        const peerName = peers[params.value[1]]
        const time = times[params.value[0]]
        const status = params.value[2] === 1 ? 'Connected' : 'Disconnected'
        const statusColor = params.value[2] === 1 ? colors.connected : colors.disconnected
        const timestamp = sortedTimestamps[params.value[0]]
        const fullTime = new Date(timestamp).toLocaleString('de-DE')
        const statusIcon = params.value[2] === 1 ? '●' : '○'

        return `<div style="font-weight: 600; margin-bottom: 10px; color: ${colors.text}; font-size: 14px;">${peerName}</div>
          <div style="color: ${colors.textMuted}; font-size: 12px; margin-bottom: 8px;">
            <span style="color: ${colors.text}; font-weight: 500;">${fullTime}</span>
          </div>
          <div style="display: flex; align-items: center; gap: 8px;">
            <span style="color: ${statusColor}; font-size: 16px;">${statusIcon}</span>
            <span style="font-weight: 600; color: ${statusColor}; font-size: 13px;">${status}</span>
          </div>`
      }
    },
    xAxis: {
      type: 'category',
      data: times,
      splitArea: {
        show: false
      },
      axisLine: {
        show: false
      },
      axisTick: {
        show: false
      },
      axisLabel: {
        color: colors.textMuted,
        fontSize: 10,
        fontWeight: 500,
        rotate: 0,
        interval: interval,
        margin: 8
      }
    },
    yAxis: {
      type: 'category',
      data: peers,
      splitArea: {
        show: false
      },
      axisLine: {
        show: false
      },
      axisTick: {
        show: false
      },
      axisLabel: {
        color: colors.text,
        fontSize: 12,
        fontWeight: 500,
        margin: 12
      }
    },
    visualMap: {
      show: true,
      min: 0,
      max: 1,
      calculable: false,
      orient: 'horizontal',
      left: 'center',
      bottom: 10,
      itemWidth: 20,
      itemHeight: 12,
      inRange: {
        color: [colors.disconnected, colors.connected]
      },
      text: ['Connected', 'Disconnected'],
      textStyle: {
        color: colors.text,
        fontSize: 11,
        fontWeight: 500
      }
    },
    series: [
      {
        name: 'Peer Connection Status',
        type: 'heatmap',
        data: data,
        itemStyle: {
          borderRadius: 3,
          borderColor: isDarkMode.value ? '#1f2937' : '#ffffff',
          borderWidth: 2
        },
        emphasis: {
          itemStyle: {
            shadowBlur: 12,
            shadowColor: 'rgba(0, 0, 0, 0.3)'
          }
        },
        label: {
          show: false
        }
      }
    ]
  }
})

</script>

<style scoped>
.chart-container {
  position: relative;
  width: 100%;
}

.truncation-warning {
  font-size: 11px;
  color: #6b7280;
  padding: 4px 8px;
  margin-bottom: 8px;
  background: #f3f4f6;
  border-radius: 4px;
  text-align: center;
}

.dark .truncation-warning {
  color: #9ca3af;
  background: #374151;
}

.chart {
  width: 100%;
}

.chart-sm {
  height: 180px;
}

.chart-md {
  height: 280px;
}

.chart-lg {
  height: 380px;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 280px;
  gap: 12px;
}

.empty-icon {
  opacity: 0.5;
}

.empty-title {
  font-size: 14px;
  font-weight: 600;
  color: #6b7280;
}

.dark .empty-title {
  color: #9ca3af;
}

.empty-subtitle {
  font-size: 12px;
  color: #9ca3af;
}

.dark .empty-subtitle {
  color: #6b7280;
}
</style>
