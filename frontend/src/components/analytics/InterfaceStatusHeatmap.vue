<template>
  <div class="h-64">
    <div v-if="data && data.length > 0" class="space-y-2">
      <div v-for="iface in data" :key="iface.interface_name" class="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-700 rounded-lg">
        <span class="text-sm font-medium text-gray-900 dark:text-white">{{ iface.interface_name }}</span>
        <div class="flex items-center gap-2">
          <span class="text-xs text-gray-500">{{ iface.uptime_percent?.toFixed(1) }}% uptime</span>
          <div :class="['w-3 h-3 rounded-full', iface.status === 'up' ? 'bg-green-500' : 'bg-gray-400']"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  data: Array
})
</script>
