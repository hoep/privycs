<template>
  <div class="p-4 flex flex-col h-[calc(100vh-8rem)]">
    <div class="flex items-center justify-between mb-3">
      <h2 class="text-sm font-semibold text-gray-300">Logs</h2>
      <div class="flex items-center gap-2">
        <button @click="autoScroll = !autoScroll"
          class="px-2 py-1 rounded text-[10px] font-medium transition-colors"
          :class="autoScroll ? 'bg-primary-500/20 text-primary-300' : 'bg-gray-700 text-gray-400'">
          Auto-scroll
        </button>
        <button @click="fetchLogs"
          class="px-2 py-1 rounded text-[10px] font-medium bg-gray-700 text-gray-400 hover:text-gray-300 transition-colors">
          Refresh
        </button>
        <button @click="clearLogs"
          class="px-2 py-1 rounded text-[10px] font-medium bg-gray-700 text-gray-400 hover:text-gray-300 transition-colors">
          Clear
        </button>
      </div>
    </div>

    <!-- Log entries -->
    <div ref="logContainer" class="flex-1 overflow-y-auto bg-gray-900 rounded-xl border border-gray-800 p-3 font-mono text-[11px] leading-5">
      <div v-if="logs.length === 0" class="text-gray-600 text-center py-8">
        No log entries
      </div>
      <div v-for="(line, i) in logs" :key="i"
        class="hover:bg-gray-800/50 px-1 rounded"
        :class="lineColor(line)">
        {{ line }}
      </div>
    </div>

    <!-- Diagnostics -->
    <div class="mt-3 flex gap-2">
      <button @click="exportDiagnostics"
        class="flex-1 py-2 text-xs font-medium bg-gray-800 hover:bg-gray-700 text-gray-400 rounded-lg transition-colors">
        Export Diagnostics
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { daemon } from '@/services/daemon'

const logs = ref<string[]>([])
const autoScroll = ref(true)
const logContainer = ref<HTMLElement | null>(null)
let pollInterval: number | null = null

function lineColor(line: string): string {
  if (line.includes('[ERROR]') || line.includes('error')) return 'text-red-400'
  if (line.includes('[WARN]') || line.includes('warning')) return 'text-yellow-400'
  if (line.includes('[INFO]')) return 'text-gray-400'
  if (line.includes('[DEBUG]')) return 'text-gray-600'
  return 'text-gray-400'
}

async function fetchLogs() {
  try {
    const result = await daemon.getLogs()
    if (Array.isArray(result)) {
      logs.value = result
    } else if (typeof result === 'string') {
      logs.value = [result]
    }
    if (autoScroll.value) {
      nextTick(() => {
        if (logContainer.value) {
          logContainer.value.scrollTop = logContainer.value.scrollHeight
        }
      })
    }
  } catch {
    // Daemon not running
  }
}

function clearLogs() {
  logs.value = []
}

function exportDiagnostics() {
  const text = logs.value.join('\n')
  const blob = new Blob([text], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `privycs-vpn-diagnostics-${new Date().toISOString().slice(0, 10)}.txt`
  a.click()
  URL.revokeObjectURL(url)
}

onMounted(() => {
  fetchLogs()
  pollInterval = window.setInterval(fetchLogs, 5000)
})

onUnmounted(() => {
  if (pollInterval) clearInterval(pollInterval)
})
</script>
