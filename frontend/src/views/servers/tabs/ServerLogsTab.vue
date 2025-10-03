<template>
  <div class="space-y-6">
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <div class="flex items-center justify-between mb-6">
        <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Server Logs</h2>
        <div class="flex items-center space-x-3">
          <select class="rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-3 py-2 text-sm">
            <option>All Logs</option>
            <option>System</option>
            <option>VPN</option>
            <option>Firewall</option>
          </select>
          <button class="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm font-medium hover:bg-blue-700 transition-colors">
            Export Logs
          </button>
        </div>
      </div>
      
      <!-- Log Viewer -->
      <div class="bg-gray-900 rounded-lg p-4 font-mono text-sm text-green-400 h-96 overflow-y-auto">
        <div v-for="i in 20" :key="i" class="mb-1">
          <span class="text-gray-500">[{{ new Date().toISOString() }}]</span>
          <span class="text-blue-400"> INFO </span>
          <span>Server log entry {{ i }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  serverId: string
  serverData: any
}>()
</script>
