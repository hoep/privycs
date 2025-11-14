<template>
  <div class="h-96">
    <canvas ref="chartCanvas"></canvas>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { Chart, LineController, LineElement, PointElement, LinearScale, TimeScale, Title, Tooltip, Legend, Filler } from 'chart.js'
import 'chartjs-adapter-date-fns'

Chart.register(LineController, LineElement, PointElement, LinearScale, TimeScale, Title, Tooltip, Legend, Filler)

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

const chartCanvas = ref(null)
let chartInstance = null

// Dark mode detection with reactive updates
const isDarkMode = ref(document.documentElement.classList.contains('dark'))
let darkModeObserver = null

function createChart() {
  if (!chartCanvas.value || !props.data) return

  const ctx = chartCanvas.value.getContext('2d')
  const darkMode = isDarkMode.value

  // Dark mode colors
  const textColor = darkMode ? 'rgb(229, 231, 235)' : 'rgb(17, 24, 39)' // gray-200 : gray-900
  const gridColor = darkMode ? 'rgba(75, 85, 99, 0.3)' : 'rgba(0, 0, 0, 0.1)'

  // Calculate bandwidth (rate per second) from traffic data
  const bandwidthData = props.data.map((d, i) => {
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

  // Create gradient fills for RX (blue) and TX (green)
  const rxGradient = ctx.createLinearGradient(0, 0, 0, 400)
  rxGradient.addColorStop(0, 'rgba(59, 130, 246, 0.4)')
  rxGradient.addColorStop(1, 'rgba(59, 130, 246, 0.0)')

  const txGradient = ctx.createLinearGradient(0, 0, 0, 400)
  txGradient.addColorStop(0, 'rgba(16, 185, 129, 0.4)')
  txGradient.addColorStop(1, 'rgba(16, 185, 129, 0.0)')

  const chartData = {
    labels: bandwidthData.map(d => new Date(d.timestamp)),
    datasets: [
      {
        label: 'RX (Received)',
        data: bandwidthData.map(d => d.rx_bandwidth),
        borderColor: 'rgb(59, 130, 246)',
        backgroundColor: rxGradient,
        fill: true,
        tension: 0.4,
        borderWidth: 2,
        pointRadius: 0,
        pointHoverRadius: 0
      },
      {
        label: 'TX (Transmitted)',
        data: bandwidthData.map(d => d.tx_bandwidth * -1), // Multiply by -1 for mirrored display
        borderColor: 'rgb(16, 185, 129)',
        backgroundColor: txGradient,
        fill: true,
        tension: 0.4,
        borderWidth: 2,
        pointRadius: 0,
        pointHoverRadius: 0
      }
    ]
  }

  chartInstance = new Chart(ctx, {
    type: 'line',
    data: chartData,
    options: {
      responsive: true,
      maintainAspectRatio: false,
      interaction: {
        mode: 'index',
        intersect: false
      },
      plugins: {
        legend: {
          position: 'top',
          labels: {
            usePointStyle: true,
            pointStyle: 'circle',
            boxWidth: 6,
            boxHeight: 6,
            padding: 15,
            color: textColor
          }
        },
        tooltip: {
          callbacks: {
            label: function(context) {
              // Show absolute value in tooltip (TX is negative in chart but positive in tooltip)
              const value = Math.abs(context.parsed.y).toFixed(2)
              return `${context.dataset.label}: ${value} MB/s`
            }
          }
        }
      },
      scales: {
        x: {
          type: 'time',
          time: {
            displayFormats: {
              hour: 'HH:mm',
              minute: 'HH:mm',
              day: 'dd.MM'
            },
            tooltipFormat: 'dd.MM.yyyy HH:mm:ss'
          },
          ticks: {
            color: textColor,
            maxRotation: 0,
            minRotation: 0
          },
          grid: {
            color: gridColor
          }
        },
        y: {
          beginAtZero: true,
          title: {
            display: true,
            text: 'Bandwidth (MB/s)',
            color: textColor
          },
          ticks: {
            color: textColor
          },
          grid: {
            color: gridColor
          }
        }
      }
    }
  })
}

function updateChart() {
  if (chartInstance) {
    chartInstance.destroy()
  }
  createChart()
}

watch(() => props.data, updateChart)
watch(() => props.timeRange, updateChart)
watch(isDarkMode, updateChart)

onMounted(() => {
  // Setup dark mode observer
  darkModeObserver = new MutationObserver(() => {
    isDarkMode.value = document.documentElement.classList.contains('dark')
  })

  darkModeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['class']
  })

  // Create initial chart
  createChart()
})

onUnmounted(() => {
  if (darkModeObserver) {
    darkModeObserver.disconnect()
  }
  if (chartInstance) {
    chartInstance.destroy()
  }
})
</script>
