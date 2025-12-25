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
import { BarChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DataZoomComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([
  CanvasRenderer,
  BarChart,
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
const { currentTheme, themeColors } = useChartTheme()

// Backend already provides deltas - just convert to MB - LOGIC UNCHANGED
const trafficData = computed(() => {
  return props.data.map(d => ({
    timestamp: d.timestamp,
    rx_mb: d.rx_bytes / 1024 / 1024,
    tx_mb: d.tx_bytes / 1024 / 1024
  }))
})

const timestamps = computed(() => trafficData.value.map(d => new Date(d.timestamp)))
const rxTraffic = computed(() => trafficData.value.map(d => d.rx_mb))
const txTraffic = computed(() => trafficData.value.map(d => -d.tx_mb))

// ECharts option using wonderland theme
const chartOption = computed(() => {
  return {
    backgroundColor: 'transparent',
    animation: true,
    animationDuration: 800,
    animationEasing: 'cubicOut',
    grid: {
      left: 60,
      right: 30,
      bottom: 70,
      top: 50,
      containLabel: false
    },
    tooltip: {
      trigger: 'axis',
      confine: true,
      axisPointer: {
        type: 'shadow'
      },
      formatter: (params) => {
        const date = new Date(params[0].axisValue)
        const formattedDate = date.toLocaleString('de-DE', {
          day: '2-digit',
          month: '2-digit',
          hour: '2-digit',
          minute: '2-digit'
        })

        let tooltip = `<div style="margin-bottom: 8px; font-weight: 600;">${formattedDate}</div>`

        params.forEach(param => {
          const value = Math.abs(param.value[1])
          const icon = param.seriesName.includes('RX') ? '↓' : '↑'
          tooltip += `<div style="display: flex; align-items: center; gap: 8px; margin-top: 4px;">
            ${param.marker}
            <span>${icon} ${param.seriesName}: <strong>${value.toFixed(2)} MB</strong></span>
          </div>`
        })

        return tooltip
      }
    },
    legend: {
      data: ['RX (Received)', 'TX (Transmitted)'],
      top: 10,
      right: 20
    },
    xAxis: {
      type: 'time',
      boundaryGap: true,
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
      name: 'MB',
      nameLocation: 'middle',
      nameGap: 45,
      axisLabel: {
        formatter: (value) => Math.abs(value).toFixed(0)
      }
    },
    dataZoom: [
      {
        type: 'inside',
        start: 0,
        end: 100
      },
      {
        type: 'slider',
        show: true,
        height: 24,
        bottom: 10
      }
    ],
    series: [
      {
        name: 'RX (Received)',
        type: 'bar',
        stack: 'traffic',
        data: timestamps.value.map((ts, idx) => [ts, rxTraffic.value[idx]]),
        itemStyle: {
          color: themeColors.value[1],
          borderRadius: [4, 4, 0, 0]
        },
        barMaxWidth: 20
      },
      {
        name: 'TX (Transmitted)',
        type: 'bar',
        stack: 'traffic',
        data: timestamps.value.map((ts, idx) => [ts, txTraffic.value[idx]]),
        itemStyle: {
          color: themeColors.value[3],
          borderRadius: [0, 0, 4, 4]
        },
        barMaxWidth: 20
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
  height: 400px;
  width: 100%;
}
</style>
