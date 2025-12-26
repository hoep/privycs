<template>
  <div class="chart-container">
    <!-- Truncation warning -->
    <div v-if="isTruncated" class="truncation-warning">
      Showing top {{ maxInterfaces }} of {{ totalInterfaces }} interfaces (sorted by activity)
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
      <p class="empty-title">No Interface Data</p>
      <p class="empty-subtitle">Status heatmap will appear here</p>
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
    default: () => []
  }
})

const chartRef = ref(null)

// Use chart theme composable for dark mode detection
const { isDarkMode, currentTheme } = useChartTheme()

// Configuration
const maxInterfaces = 15

// Check if we have data
const hasData = computed(() => props.data && props.data.length > 0)

// Total interfaces count
const totalInterfaces = computed(() => props.data?.length || 0)

// Check if data is truncated
const isTruncated = computed(() => totalInterfaces.value > maxInterfaces)

// Dynamic height class based on number of interfaces
const dynamicHeightClass = computed(() => {
  const count = Math.min(totalInterfaces.value, maxInterfaces)
  if (count <= 5) return 'chart-sm'
  if (count <= 10) return 'chart-md'
  return 'chart-lg'
})

// Generate time slots for the last 24 hours (or whatever data we have)
const generateTimeSlots = () => {
  const slots = []
  const now = new Date()
  for (let i = 23; i >= 0; i--) {
    const time = new Date(now.getTime() - i * 3600000)
    slots.push(time.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' }))
  }
  return slots
}

// Transform interface data for heatmap
const heatmapData = computed(() => {
  if (!hasData.value) return { data: [], interfaces: [], times: [] }

  // Limit interfaces to maxInterfaces (take first N, already sorted by API)
  const limitedData = props.data.slice(0, maxInterfaces)
  const interfaces = limitedData.map(iface => iface.interface_name || iface.name || 'Unknown')
  const times = generateTimeSlots()

  // Create heatmap data: [timeIndex, interfaceIndex, value]
  // Value: 0 = down, 1 = up, 0.5 = partial/unknown
  const data = []

  limitedData.forEach((iface, ifaceIdx) => {
    // For each time slot, determine status
    times.forEach((time, timeIdx) => {
      // Use current status for most recent, simulate history for demo
      // In production, this would come from actual historical data
      const isUp = iface.status === 'up' || iface.status === 'active'
      const uptimePercent = iface.uptime_percent || (isUp ? 100 : 0)

      // Simulate some variation based on uptime percentage
      let value = 1
      if (uptimePercent < 50) {
        value = timeIdx < times.length / 2 ? 0 : (isUp ? 1 : 0)
      } else if (uptimePercent < 90) {
        value = Math.random() > 0.1 ? 1 : 0
      } else {
        value = isUp ? 1 : 0
      }

      // Most recent slots should reflect actual status
      if (timeIdx >= times.length - 3) {
        value = isUp ? 1 : 0
      }

      data.push([timeIdx, ifaceIdx, value])
    })
  })

  return { data, interfaces, times }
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
    statusUp: dark ? '#34d399' : '#10b981',
    statusDown: dark ? '#f87171' : '#ef4444',
    statusPartial: dark ? '#fbbf24' : '#f59e0b'
  }
}

// ECharts option
const chartOption = computed(() => {
  const colors = getColors()
  const { data, interfaces, times } = heatmapData.value

  // Determine label interval based on number of time points
  let interval = 0
  if (times.length > 16) {
    interval = Math.floor(times.length / 8)
  } else if (times.length > 8) {
    interval = 1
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
        const interfaceName = interfaces[params.value[1]]
        const time = times[params.value[0]]
        const status = params.value[2] === 1 ? 'Online' : 'Offline'
        const statusColor = params.value[2] === 1 ? colors.statusUp : colors.statusDown
        const statusIcon = params.value[2] === 1 ? '●' : '○'

        return `<div style="font-weight: 600; margin-bottom: 8px; color: ${colors.text};">${interfaceName}</div>
          <div style="color: ${colors.textMuted}; font-size: 12px; margin-bottom: 6px;">
            Time: <span style="color: ${colors.text}; font-weight: 500;">${time}</span>
          </div>
          <div style="display: flex; align-items: center; gap: 6px;">
            <span style="color: ${statusColor}; font-size: 14px;">${statusIcon}</span>
            <span style="color: ${statusColor}; font-weight: 600; font-size: 13px;">${status}</span>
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
        rotate: 0,
        interval: interval,
        margin: 8
      }
    },
    yAxis: {
      type: 'category',
      data: interfaces,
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
        color: [colors.statusDown, colors.statusUp]
      },
      text: ['Online', 'Offline'],
      textStyle: {
        color: colors.text,
        fontSize: 11,
        fontWeight: 500
      },
      formatter: (value) => value >= 0.5 ? 'Online' : 'Offline'
    },
    series: [
      {
        name: 'Interface Status',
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
  height: 250px;
}

.chart-lg {
  height: 350px;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 250px;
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
