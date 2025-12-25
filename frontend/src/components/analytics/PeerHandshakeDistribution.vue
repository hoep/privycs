<template>
  <div class="chart-container">
    <v-chart
      v-if="hasData"
      ref="chartRef"
      class="chart"
      :option="chartOption"
      :theme="currentTheme"
      autoresize
    />
    <div v-else class="empty-state">
      <div class="empty-icon">
        <svg class="w-12 h-12 text-gray-400 dark:text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M7 12l3-3 3 3 4-4M8 21l4-4 4 4M3 4h18M4 4h16v12a1 1 0 01-1 1H5a1 1 0 01-1-1V4z" />
        </svg>
      </div>
      <p class="empty-title">No Peer Data</p>
      <p class="empty-subtitle">Handshake distribution will appear here</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { BarChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import * as echarts from 'echarts/core'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([
  CanvasRenderer,
  BarChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
])

const props = defineProps({
  data: {
    type: Array,
    required: true
  }
})

const chartRef = ref(null)

// Use chart theme composable for dark mode detection
const { isDarkMode, currentTheme, themeColors } = useChartTheme()

// Check if we have data
const hasData = computed(() => props.data && props.data.length > 0)

// Calculate handshake age in seconds - LOGIC UNCHANGED
const calculateHandshakeAge = (timestamp) => {
  if (!timestamp) return null
  const now = new Date()
  const handshake = new Date(timestamp)
  return Math.floor((now - handshake) / 1000)
}

// Categorize handshake ages into buckets - LOGIC UNCHANGED
const handshakeBuckets = computed(() => {
  const buckets = {
    '0-30s': { label: '0-30s', count: 0, min: 0, max: 30 },
    '30s-1m': { label: '30s-1m', count: 0, min: 30, max: 60 },
    '1m-5m': { label: '1-5m', count: 0, min: 60, max: 300 },
    '5m-15m': { label: '5-15m', count: 0, min: 300, max: 900 },
    '15m-1h': { label: '15m-1h', count: 0, min: 900, max: 3600 },
    '1h-6h': { label: '1-6h', count: 0, min: 3600, max: 21600 },
    '6h-24h': { label: '6-24h', count: 0, min: 21600, max: 86400 },
    '24h+': { label: '24h+', count: 0, min: 86400, max: Infinity }
  }

  props.data.forEach(peer => {
    const age = calculateHandshakeAge(peer.last_handshake)
    if (age === null) return

    for (const bucket of Object.values(buckets)) {
      if (age >= bucket.min && age < bucket.max) {
        bucket.count++
        break
      }
    }
  })

  return Object.values(buckets)
})

// Extract bucket labels and counts
const bucketLabels = computed(() => handshakeBuckets.value.map(b => b.label))
const bucketCounts = computed(() => handshakeBuckets.value.map(b => b.count))

// Calculate max count for y-axis
const maxCount = computed(() => {
  const max = Math.max(...bucketCounts.value, 1)
  return Math.ceil(max * 1.1) // Add 10% padding
})

// Color gradient based on theme colors - distributes across 8 buckets
const getBarColors = () => {
  const colors = themeColors.value
  // Map 6 theme colors to 8 buckets with gradient effect
  return [
    { start: colors[0], end: colors[0] + 'CC' },  // 0-30s
    { start: colors[1], end: colors[1] + 'CC' },  // 30s-1m
    { start: colors[2], end: colors[2] + 'CC' },  // 1-5m
    { start: colors[3], end: colors[3] + 'CC' },  // 5-15m
    { start: colors[4], end: colors[4] + 'CC' },  // 15m-1h
    { start: colors[5], end: colors[5] + 'CC' },  // 1-6h
    { start: colors[0], end: colors[0] + '99' },  // 6-24h (reuse with different opacity)
    { start: colors[3], end: colors[3] + '99' }   // 24h+ (reuse with different opacity)
  ]
}

// Get colors based on theme
const getColors = () => {
  const dark = isDarkMode.value
  return {
    text: dark ? '#e5e7eb' : '#374151',
    textMuted: dark ? '#9ca3af' : '#6b7280',
    grid: dark ? 'rgba(75, 85, 99, 0.2)' : 'rgba(209, 213, 219, 0.5)',
    tooltipBg: dark ? 'rgba(17, 24, 39, 0.95)' : 'rgba(255, 255, 255, 0.98)',
    tooltipBorder: dark ? 'rgba(75, 85, 99, 0.4)' : 'rgba(229, 231, 235, 0.8)'
  }
}

// ECharts option with modern styling
const chartOption = computed(() => {
  const colors = getColors()
  const barColors = getBarColors()

  return {
    backgroundColor: 'transparent',
    animation: true,
    animationDuration: 800,
    animationEasing: 'elasticOut',
    animationDelay: (idx) => idx * 80,
    grid: {
      left: 50,
      right: 30,
      bottom: 50,
      top: 30,
      containLabel: false
    },
    tooltip: {
      trigger: 'axis',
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
      axisPointer: {
        type: 'shadow',
        shadowStyle: {
          color: isDarkMode.value ? 'rgba(255,255,255,0.05)' : 'rgba(0,0,0,0.03)'
        }
      },
      formatter: (params) => {
        const bucket = params[0]
        const bucketLabel = bucket.axisValue
        const count = bucket.value
        const percentage = props.data.length > 0
          ? ((count / props.data.length) * 100).toFixed(1)
          : 0

        const bucketIdx = bucketLabels.value.indexOf(bucketLabel)
        const barColor = barColors[bucketIdx] || barColors[0]

        return `<div style="font-weight: 600; margin-bottom: 10px; color: ${colors.text}; font-size: 14px;">${bucketLabel}</div>
          <div style="display: flex; align-items: center; gap: 10px; margin-bottom: 6px;">
            <span style="width: 10px; height: 10px; border-radius: 3px; background: linear-gradient(135deg, ${barColor.start}, ${barColor.end});"></span>
            <span style="color: ${colors.textMuted}; font-size: 12px;">
              Peers: <span style="font-weight: 600; color: ${colors.text};">${count}</span>
            </span>
          </div>
          <div style="color: ${colors.textMuted}; font-size: 12px;">
            Percentage: <span style="font-weight: 600; color: ${colors.text};">${percentage}%</span>
          </div>`
      }
    },
    xAxis: {
      type: 'category',
      data: bucketLabels.value,
      axisLine: {
        show: false
      },
      axisTick: {
        show: false
      },
      axisLabel: {
        color: colors.textMuted,
        fontSize: 11,
        fontWeight: 500,
        interval: 0,
        rotate: 0,
        margin: 12
      },
      splitLine: {
        show: false
      }
    },
    yAxis: {
      type: 'value',
      name: 'Peers',
      nameLocation: 'middle',
      nameGap: 35,
      nameTextStyle: {
        color: colors.textMuted,
        fontSize: 11,
        fontWeight: 500
      },
      max: maxCount.value,
      axisLine: {
        show: false
      },
      axisTick: {
        show: false
      },
      axisLabel: {
        color: colors.textMuted,
        fontSize: 11
      },
      splitLine: {
        lineStyle: {
          color: colors.grid,
          type: 'dashed'
        }
      }
    },
    series: [
      {
        name: 'Peers',
        type: 'bar',
        data: bucketCounts.value.map((count, idx) => ({
          value: count,
          itemStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: barColors[idx].start },
              { offset: 1, color: barColors[idx].end }
            ]),
            borderRadius: [6, 6, 0, 0],
            shadowColor: `${barColors[idx].start}40`,
            shadowBlur: 8,
            shadowOffsetY: 4
          }
        })),
        emphasis: {
          itemStyle: {
            shadowBlur: 16,
            shadowOffsetY: 6
          }
        },
        barWidth: '60%',
        label: {
          show: true,
          position: 'top',
          color: colors.text,
          fontSize: 12,
          fontWeight: 600,
          formatter: (params) => params.value > 0 ? params.value : ''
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

.chart {
  height: 320px;
  width: 100%;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 320px;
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
