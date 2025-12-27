<template>
  <div class="space-y-6">
    <div class="card p-6">
      <h2 class="text-2xl font-bold text-text mb-4">Server Monitoring</h2>
      <p class="text-text-tertiary">Advanced monitoring charts and performance metrics will be displayed here.</p>
      <div class="mt-6 grid grid-cols-1 md:grid-cols-2 gap-6">
        <div class="bg-surface-secondary rounded-lg p-4 h-64 flex items-center justify-center">
          <p class="text-text-tertiary">CPU Usage Chart</p>
        </div>
        <div class="bg-surface-secondary rounded-lg p-4 h-64 flex items-center justify-center">
          <p class="text-text-tertiary">Memory Usage Chart</p>
        </div>
        <div class="bg-surface-secondary rounded-lg p-4 h-64 flex items-center justify-center">
          <p class="text-text-tertiary">Network Traffic Chart</p>
        </div>
        <div class="bg-surface-secondary rounded-lg p-4 h-64 flex items-center justify-center">
          <p class="text-text-tertiary">Disk I/O Chart</p>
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
