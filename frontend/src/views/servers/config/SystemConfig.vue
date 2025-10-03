<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <h2 class="text-2xl font-bold text-gray-900 dark:text-white mb-4">System Configuration</h2>
    <p class="text-gray-600 dark:text-gray-400">System settings, sysctl parameters, packages, and kernel modules will be configured here.</p>
    <p class="mt-4 text-sm text-blue-600 dark:text-blue-400">Coming from Agent Configuration Modal...</p>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  serverId: string
}>()
</script>
