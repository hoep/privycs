<template>
  <div ref="chartRef" :style="{ height, width: '100%' }"></div>
</template>

<script setup lang="ts">
/*
 * Agent overview — System Performance.
 * CPU as bars, Memory as a smooth spline line, sharing a 0–100% y-axis.
 * CPU = teal bars, Memory = amber spline (matches the design pack).
 */
import { tr } from '@/i18n'
import { ref, watch, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'

const props = defineProps<{
  cpu: number[]
  memory: number[]
  height?: string
}>()
const height = props.height || '120px'

const chartRef = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null

const TEAL = '#16E0BE'
const AMBER = '#f5b942'

function buildOption() {
  const cpu = props.cpu || []
  const memory = props.memory || []
  const n = Math.max(cpu.length, memory.length, 1)
  const xs = Array.from({ length: n }, (_, i) => i)
  return {
    animation: false,
    grid: { left: 6, right: 8, top: 8, bottom: 6, containLabel: true },
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(15,23,28,.92)',
      borderColor: 'rgba(0,205,171,.3)',
      borderWidth: 1,
      textStyle: { color: '#e6edf0', fontSize: 11 },
      formatter: (params: any) => {
        const i = params[0]?.dataIndex ?? 0
        const c = cpu[i] ?? 0
        const m = memory[i] ?? 0
        return `<div style="font-family:monospace;font-size:11px">`
          + `<span style="color:${TEAL}">${tr('● CPU')}</span> ${c.toFixed(1)}%<br>`
          + `<span style="color:${AMBER}">${tr('● Memory')}</span> ${m.toFixed(1)}%</div>`
      },
    },
    xAxis: { type: 'category', data: xs, show: false, boundaryGap: true },
    yAxis: [
      {
        // CPU — fixed 0–100% on the left
        type: 'value', min: 0, max: 100, position: 'left',
        axisLabel: { color: '#5C7280', fontFamily: 'monospace', fontSize: 9.5, formatter: '{value}%' },
        splitLine: { lineStyle: { color: 'rgba(120,140,150,.12)' } },
        axisLine: { show: false }, axisTick: { show: false },
      },
      {
        // Memory — independent, auto-scaled axis on the right (amber)
        type: 'value', min: 0, position: 'right',
        axisLabel: { color: '#f5b942', fontFamily: 'monospace', fontSize: 9.5, formatter: '{value}%' },
        splitLine: { show: false },
        axisLine: { show: false }, axisTick: { show: false },
      },
    ],
    series: [
      {
        name: tr('CPU'), type: 'bar', data: cpu, barWidth: '55%',
        itemStyle: {
          borderRadius: [2, 2, 0, 0],
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(22,224,190,.85)' },
            { offset: 1, color: 'rgba(11,169,139,.55)' },
          ]),
        },
      },
      {
        name: tr('Memory'), type: 'line', data: memory, smooth: 0.45, showSymbol: false,
        yAxisIndex: 1,
        lineStyle: { width: 2, color: AMBER },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(245,185,66,.18)' },
            { offset: 1, color: 'rgba(245,185,66,.01)' },
          ]),
        },
      },
    ],
  }
}

function render() { if (chart) chart.setOption(buildOption() as any, true) }
const onResize = () => chart?.resize()

onMounted(() => {
  nextTick(() => {
    if (chartRef.value) {
      chart = echarts.init(chartRef.value)
      render()
      window.addEventListener('resize', onResize)
    }
  })
})
onUnmounted(() => {
  window.removeEventListener('resize', onResize)
  chart?.dispose()
  chart = null
})
watch(() => [props.cpu, props.memory], render, { deep: true })
</script>
