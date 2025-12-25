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
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
        </svg>
      </div>
      <p class="empty-title">No Interface Data</p>
      <p class="empty-subtitle">Bandwidth distribution will appear here</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { PieChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import * as echarts from 'echarts/core'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([
  CanvasRenderer,
  PieChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent
])

const props = defineProps({
  data: {
    type: Array,
    default: () => []
  }
})

const chartRef = ref(null)

// Use chart theme composable for theme support
const { currentTheme, themeColors, isDarkMode } = useChartTheme()

// Check if we have data
const hasData = computed(() => props.data && props.data.length > 0)

// Dynamic color palette based on theme - creates gradients from theme colors
const getInterfaceColors = () => {
  const colors = themeColors.value
  return colors.map(color => ({
    start: color,
    end: color + 'CC' // Slightly darker with 80% opacity effect
  }))
}

// Transform data for pie chart
const chartData = computed(() => {
  if (!hasData.value) return []

  const interfaceColors = getInterfaceColors()

  return props.data.map((iface, idx) => {
    const totalBandwidth = (iface.rx_bytes || 0) + (iface.tx_bytes || 0)
    const colors = interfaceColors[idx % interfaceColors.length]

    return {
      name: iface.interface_name || iface.name || `Interface ${idx + 1}`,
      value: totalBandwidth / 1024 / 1024, // Convert to MB
      itemStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 1, 1, [
          { offset: 0, color: colors.start },
          { offset: 1, color: colors.end }
        ])
      }
    }
  }).filter(d => d.value > 0)
})

// Calculate total for center display
const totalBandwidth = computed(() => {
  return chartData.value.reduce((sum, d) => sum + d.value, 0)
})

// Format bytes for display
const formatBytes = (mb) => {
  if (mb >= 1024) {
    return `${(mb / 1024).toFixed(1)} GB`
  }
  return `${mb.toFixed(1)} MB`
}

// Get colors based on theme
const getColors = () => {
  const dark = isDarkMode.value
  return {
    text: dark ? '#e5e7eb' : '#374151',
    textMuted: dark ? '#9ca3af' : '#6b7280',
    tooltipBg: dark ? 'rgba(17, 24, 39, 0.95)' : 'rgba(255, 255, 255, 0.98)',
    tooltipBorder: dark ? 'rgba(75, 85, 99, 0.4)' : 'rgba(229, 231, 235, 0.8)',
    centerBg: dark ? 'rgba(17, 24, 39, 0.8)' : 'rgba(255, 255, 255, 0.9)'
  }
}

// ECharts option
const chartOption = computed(() => {
  const colors = getColors()

  return {
    backgroundColor: 'transparent',
    animation: true,
    animationDuration: 1000,
    animationEasing: 'cubicOut',
    tooltip: {
      trigger: 'item',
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
        const percentage = ((params.value / totalBandwidth.value) * 100).toFixed(1)
        return `<div style="font-weight: 600; margin-bottom: 8px; color: ${colors.text};">${params.name}</div>
          <div style="display: flex; align-items: center; gap: 8px; margin-top: 4px;">
            <span style="width: 10px; height: 10px; border-radius: 50%; background: ${params.color};"></span>
            <span style="color: ${colors.textMuted}; font-size: 12px;">
              ${formatBytes(params.value)}
              <span style="color: ${colors.text}; font-weight: 600; margin-left: 4px;">(${percentage}%)</span>
            </span>
          </div>`
      }
    },
    legend: {
      orient: 'vertical',
      right: 20,
      top: 'center',
      itemWidth: 12,
      itemHeight: 12,
      itemGap: 16,
      textStyle: {
        color: colors.text,
        fontSize: 12,
        fontWeight: 500
      },
      icon: 'circle',
      formatter: (name) => {
        const item = chartData.value.find(d => d.name === name)
        if (item) {
          return `${name}  ${formatBytes(item.value)}`
        }
        return name
      }
    },
    series: [
      {
        name: 'Bandwidth',
        type: 'pie',
        radius: ['55%', '80%'],
        center: ['35%', '50%'],
        avoidLabelOverlap: true,
        padAngle: 2,
        itemStyle: {
          borderRadius: 6,
          borderColor: isDarkMode.value ? '#1f2937' : '#ffffff',
          borderWidth: 2,
          shadowColor: 'rgba(0, 0, 0, 0.2)',
          shadowBlur: 10,
          shadowOffsetY: 4
        },
        label: {
          show: false
        },
        emphasis: {
          scale: true,
          scaleSize: 8,
          itemStyle: {
            shadowBlur: 20,
            shadowColor: 'rgba(0, 0, 0, 0.3)'
          }
        },
        data: chartData.value
      },
      // Inner decorative ring
      {
        name: 'Inner',
        type: 'pie',
        radius: ['45%', '50%'],
        center: ['35%', '50%'],
        silent: true,
        itemStyle: {
          color: isDarkMode.value ? 'rgba(55, 65, 81, 0.3)' : 'rgba(229, 231, 235, 0.5)'
        },
        label: {
          show: false
        },
        data: [{ value: 1 }]
      }
    ],
    graphic: [
      {
        type: 'group',
        left: '35%',
        top: 'center',
        children: [
          {
            type: 'text',
            left: 'center',
            top: -15,
            style: {
              text: 'Total',
              fill: colors.textMuted,
              fontSize: 12,
              fontWeight: 500,
              fontFamily: 'Inter, system-ui, -apple-system, sans-serif'
            }
          },
          {
            type: 'text',
            left: 'center',
            top: 5,
            style: {
              text: formatBytes(totalBandwidth.value),
              fill: colors.text,
              fontSize: 18,
              fontWeight: 700,
              fontFamily: 'Inter, system-ui, -apple-system, sans-serif'
            }
          }
        ]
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
  height: 350px;
  width: 100%;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 350px;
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
