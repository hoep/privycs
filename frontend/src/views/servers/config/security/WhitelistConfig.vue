<template>
  <div>
    <!-- Agent-specific Whitelist Management -->
    <WhitelistManagement
      :agents="[serverId]"
      :agent-filter="serverId"
      :show-agent-column="false"
    />
  </div>
</template>

<script setup lang="ts">
import WhitelistManagement from '@/components/WhitelistManagement.vue'

const props = defineProps<{
  serverId: string
}>()
</script>
