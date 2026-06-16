<template>
  <div class="chart-container">
    <v-chart
      ref="chartRef"
      class="chart"
      :option="chartOption"
      :theme="currentTheme"
      autoresize
    />
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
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
import * as echarts from 'echarts/core'
import { useChartTheme } from '@/composables/useChartTheme'
import { niceAxisMax, compactNum } from '@/utils/divergingChart'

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

// Use chart theme composable for dynamic theme support
const { currentTheme, themeColors, tooltipColors, isDarkMode } = useChartTheme()

// Calculate bandwidth (rate per second) from traffic data - LOGIC UNCHANGED
const bandwidthData = computed(() => {
  return props.data.map((d, i) => {
    if (i === 0) return { timestamp: d.timestamp, rx_bandwidth: 0, tx_bandwidth: 0 }

    const timeDiff = (new Date(d.timestamp) - new Date(props.data[i-1].timestamp)) / 1000
    const rx_bandwidth = (d.rx_bytes - props.data[i-1].rx_bytes) / timeDiff / 1024 / 1024
    const tx_bandwidth = (d.tx_bytes - props.data[i-1].tx_bytes) / timeDiff / 1024 / 1024

    return {
      timestamp: d.timestamp,
      rx_bandwidth: Math.max(0, rx_bandwidth),
      tx_bandwidth: Math.max(0, tx_bandwidth)
    }
  })
})

const timestamps = computed(() => bandwidthData.value.map(d => new Date(d.timestamp)))
const rxBandwidth = computed(() => bandwidthData.value.map(d => d.rx_bandwidth))
const txBandwidth = computed(() => bandwidthData.value.map(d => -d.tx_bandwidth))
const axMax = computed(() => niceAxisMax(rxBandwidth.value, txBandwidth.value))

// ECharts option using wonderland theme
const chartOption = computed(() => {
  return {
    backgroundColor: 'transparent',
    animation: true,
    animationDuration: 1000,
    animationEasing: 'cubicOut',
    grid: {
      left: 8,
      right: 14,
      bottom: 24,
      top: 32,
      containLabel: true
    },
    tooltip: {
      trigger: 'axis',
      confine: true,
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      borderWidth: 1,
      borderRadius: 12,
      padding: [14, 18],
      extraCssText: 'box-shadow: 0 10px 40px -10px rgba(0,0,0,0.3); backdrop-filter: blur(8px);',
      textStyle: {
        color: tooltipColors.value.textColor,
        fontSize: 13,
        fontFamily: 'Inter, system-ui, -apple-system, sans-serif'
      },
      axisPointer: {
        type: 'line',
        lineStyle: {
          color: isDarkMode.value ? 'rgba(255,255,255,0.2)' : 'rgba(0,0,0,0.1)'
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

        let tooltip = `<div style="margin-bottom: 8px; font-weight: 600; color: ${tooltipColors.value.textColor};">${formattedDate}</div>`

        params.forEach(param => {
          const value = Math.abs(param.value[1])
          const icon = param.seriesName.includes('RX') ? '↓' : '↑'
          tooltip += `<div style="display: flex; align-items: center; gap: 8px; margin-top: 4px; color: ${tooltipColors.value.textSecondary};">
            ${param.marker}
            <span>${icon} ${param.seriesName}: <strong style="color: ${tooltipColors.value.textColor};">${value.toFixed(2)} MB/s</strong></span>
          </div>`
        })

        return tooltip
      }
    },
    legend: {
      data: ['RX (Download)', 'TX (Upload)'],
      top: 6,
      right: 10,
      icon: 'roundRect',
      itemWidth: 14,
      itemHeight: 3
    },
    xAxis: {
      type: 'time',
      boundaryGap: false,
      axisLabel: {
        rotate: 0,
        formatter: (value) => {
          const date = new Date(value)
          return date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
        }
      }
    },
    yAxis: {
      type: 'value',
      max: axMax.value,
      min: -axMax.value,
      axisLabel: {
        formatter: (value) => compactNum(value)
      }
    },
    dataZoom: [
      {
        type: 'inside',
        start: 0,
        end: 100
      }
    ],
    series: [
      {
        name: 'RX (Download)',
        type: 'line',
        smooth: 0.4,
        symbol: 'none',
        sampling: 'lttb',
        data: timestamps.value.map((ts, idx) => [ts, rxBandwidth.value[idx]]),
        lineStyle: {
          width: 2.5,
          color: themeColors.value[1]
        },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: hexToRgba(themeColors.value[1], 0.4) },
            { offset: 1, color: hexToRgba(themeColors.value[1], 0.02) }
          ])
        }
      },
      {
        name: 'TX (Upload)',
        type: 'line',
        smooth: 0.4,
        symbol: 'none',
        sampling: 'lttb',
        data: timestamps.value.map((ts, idx) => [ts, txBandwidth.value[idx]]),
        lineStyle: {
          width: 2.5,
          color: themeColors.value[3]
        },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: hexToRgba(themeColors.value[3], 0.4) },
            { offset: 1, color: hexToRgba(themeColors.value[3], 0.02) }
          ])
        }
      }
    ]
  }
})

// Helper to convert hex to rgba
function hexToRgba(hex, alpha) {
  if (!hex) return `rgba(128, 128, 128, ${alpha})`
  const result = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(hex)
  if (!result) return `rgba(128, 128, 128, ${alpha})`
  return `rgba(${parseInt(result[1], 16)}, ${parseInt(result[2], 16)}, ${parseInt(result[3], 16)}, ${alpha})`
}
</script>

<style scoped>
.chart-container {
  position: relative;
  width: 100%;
  height: 100%;
}

.chart {
  height: 100%;
  width: 100%;
}
</style>
