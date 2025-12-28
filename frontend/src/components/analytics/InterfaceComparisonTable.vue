<template>
  <div class="h-64 overflow-auto">
    <table v-if="data && data.length > 0" class="min-w-full divide-y divide-border">
      <thead class="bg-surface-secondary sticky top-0">
        <tr>
          <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary uppercase">Interface</th>
          <th class="px-3 py-2 text-right text-xs font-medium text-text-secondary uppercase">RX</th>
          <th class="px-3 py-2 text-right text-xs font-medium text-text-secondary uppercase">TX</th>
          <th class="px-3 py-2 text-right text-xs font-medium text-text-secondary uppercase">Speed</th>
        </tr>
      </thead>
      <tbody class="card divide-y divide-border">
        <tr v-for="iface in data" :key="iface.interface_name">
          <td class="px-3 py-2 text-sm font-medium text-text">{{ iface.interface_name }}</td>
          <td class="px-3 py-2 text-sm text-right text-text-secondary">{{ formatBytes(iface.total_rx_bytes) }}</td>
          <td class="px-3 py-2 text-sm text-right text-text-secondary">{{ formatBytes(iface.total_tx_bytes) }}</td>
          <td class="px-3 py-2 text-sm text-right text-text-secondary">{{ iface.avg_speed_mbps?.toFixed(0) }} Mbps</td>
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
