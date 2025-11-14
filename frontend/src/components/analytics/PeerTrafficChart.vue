<template>
  <div class="h-96">
    <canvas ref="chartCanvas"></canvas>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { Chart, BarController, BarElement, LinearScale, TimeScale, Title, Tooltip, Legend } from 'chart.js'
import 'chartjs-adapter-date-fns'

Chart.register(BarController, BarElement, LinearScale, TimeScale, Title, Tooltip, Legend)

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

  // Backend already provides deltas - just convert to MB
  const trafficData = props.data.map(d => ({
    timestamp: d.timestamp,
    rx_mb: d.rx_bytes / 1024 / 1024, // Convert bytes to MB
    tx_mb: d.tx_bytes / 1024 / 1024  // Convert bytes to MB
  }))

  const chartData = {
    labels: trafficData.map(d => new Date(d.timestamp)),
    datasets: [
      {
        label: 'RX (Received)',
        data: trafficData.map(d => d.rx_mb),
        backgroundColor: 'rgba(59, 130, 246, 0.7)',
        borderColor: 'rgb(59, 130, 246)',
        borderWidth: 1
      },
      {
        label: 'TX (Transmitted)',
        data: trafficData.map(d => -d.tx_mb), // Negative for mirrored display
        backgroundColor: 'rgba(16, 185, 129, 0.7)',
        borderColor: 'rgb(16, 185, 129)',
        borderWidth: 1
      }
    ]
  }

  chartInstance = new Chart(ctx, {
    type: 'bar',
    data: chartData,
    options: {
      responsive: true,
      maintainAspectRatio: false,
      interaction: {
        mode: 'index',
        intersect: false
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
          stacked: true,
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
          beginAtZero: false,
          stacked: true,
          title: {
            display: true,
            text: 'Traffic (MB)',
            color: textColor
          },
          ticks: {
            color: textColor,
            callback: function(value) {
              // Display absolute values
              return Math.abs(value).toFixed(0)
            }
          },
          grid: {
            color: gridColor
          }
        }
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
              // Display absolute values in tooltip
              const value = Math.abs(context.parsed.y).toFixed(2)
              return `${context.dataset.label}: ${value} MB`
            }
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
