<template>
  <div ref="chartRef" :style="{ height, width: '100%' }"></div>
</template>

<script setup lang="ts">
/*
 * Agent overview — Network Traffic.
 * Spline AREA chart: RX above the zero line, TX mirrored BELOW (TX * -1), with a
 * symmetric y-axis (equal magnitude up and down) so RX/TX read as a balanced
 * mirror around zero. RX = teal, TX = amber (matches the design pack).
 */
import { tr } from '@/i18n'
import { ref, watch, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'

const props = defineProps<{
  rx: number[]
  tx: number[]
  height?: string
}>()
const height = props.height || '120px'

const chartRef = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null

const TEAL = '#16E0BE'
const AMBER = '#f5b942'

function fmt(bytes: number): string {
  const b = Math.abs(bytes)
  if (b === 0) return '0 B/s'
  const k = 1024
  const sizes = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const i = Math.min(sizes.length - 1, Math.floor(Math.log(b) / Math.log(k)))
  return (b / Math.pow(k, i)).toFixed(1) + ' ' + sizes[i]
}

function buildOption() {
  const rx = props.rx || []
  const tx = props.tx || []
  const txNeg = tx.map(v => -Math.abs(v))
  const n = Math.max(rx.length, tx.length, 1)
  const xs = Array.from({ length: n }, (_, i) => i)
  // symmetric y-axis: same magnitude positive and negative
  const peak = Math.max(1, ...rx.map(Math.abs), ...tx.map(Math.abs))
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
        const r = rx[i] ?? 0
        const t = tx[i] ?? 0
        return `<div style="font-family:monospace;font-size:11px">`
          + `<span style="color:${TEAL}">${tr('● RX')}</span> ${fmt(r)}<br>`
          + `<span style="color:${AMBER}">${tr('● TX')}</span> ${fmt(t)}</div>`
      },
    },
    xAxis: { type: 'category', data: xs, show: false, boundaryGap: false },
    yAxis: {
      type: 'value',
      min: -peak,
      max: peak,
      axisLabel: {
        color: '#5C7280',
        fontFamily: 'monospace',
        fontSize: 9.5,
        formatter: (v: number) => fmt(v),
      },
      splitLine: { lineStyle: { color: 'rgba(120,140,150,.12)' } },
      axisLine: { show: false },
      axisTick: { show: false },
    },
    series: [
      {
        name: tr('RX'), type: 'line', smooth: 0.45, showSymbol: false,
        data: rx, lineStyle: { width: 2, color: TEAL },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(22,224,190,.34)' },
            { offset: 1, color: 'rgba(22,224,190,.02)' },
          ]),
        },
      },
      {
        name: tr('TX'), type: 'line', smooth: 0.45, showSymbol: false,
        data: txNeg, lineStyle: { width: 2, color: AMBER },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 1, 0, 0, [
            { offset: 0, color: 'rgba(245,185,66,.34)' },
            { offset: 1, color: 'rgba(245,185,66,.02)' },
          ]),
        },
      },
    ],
  }
}

function render() {
  if (!chart) return
  chart.setOption(buildOption() as any, true)
}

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
watch(() => [props.rx, props.tx], render, { deep: true })
</script>
