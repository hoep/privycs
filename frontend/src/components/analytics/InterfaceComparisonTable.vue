<template>
  <div class="h-64 overflow-auto">
    <table v-if="data && data.length > 0" class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
      <thead class="bg-gray-50 dark:bg-gray-700 sticky top-0">
        <tr>
          <th class="px-3 py-2 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase">Interface</th>
          <th class="px-3 py-2 text-right text-xs font-medium text-gray-500 dark:text-gray-300 uppercase">RX</th>
          <th class="px-3 py-2 text-right text-xs font-medium text-gray-500 dark:text-gray-300 uppercase">TX</th>
          <th class="px-3 py-2 text-right text-xs font-medium text-gray-500 dark:text-gray-300 uppercase">Speed</th>
        </tr>
      </thead>
      <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
        <tr v-for="iface in data" :key="iface.interface_name">
          <td class="px-3 py-2 text-sm font-medium text-gray-900 dark:text-white">{{ iface.interface_name }}</td>
          <td class="px-3 py-2 text-sm text-right text-gray-500 dark:text-gray-400">{{ formatBytes(iface.total_rx_bytes) }}</td>
          <td class="px-3 py-2 text-sm text-right text-gray-500 dark:text-gray-400">{{ formatBytes(iface.total_tx_bytes) }}</td>
          <td class="px-3 py-2 text-sm text-right text-gray-500 dark:text-gray-400">{{ iface.avg_speed_mbps?.toFixed(0) }} Mbps</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
defineProps({
  data: Array
})

function formatBytes(bytes) {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return (bytes / Math.pow(k, i)).toFixed(2) + ' ' + sizes[i]
}
</script>
