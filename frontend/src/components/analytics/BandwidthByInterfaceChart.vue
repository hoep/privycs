<template>
  <div class="h-96 flex items-center justify-center text-gray-500 dark:text-gray-400">
    <div class="text-center">
      <p class="text-sm font-medium mb-2">Bandwidth Distribution</p>
      <p class="text-xs">{{ interfaceCount }} interfaces tracked</p>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  data: Array
})

const interfaceCount = computed(() => props.data?.length || 0)
</script>
