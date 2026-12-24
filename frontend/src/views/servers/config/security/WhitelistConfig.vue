<template>
  <div class="pnl">
    <div class="pnl-h">
      <span class="pi">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M5 12l5 5L20 7" /></svg>
      </span>
      <div class="pt">
        <b>IP Whitelist</b>
        <span>Manage whitelisted IP addresses and CIDR subnets for CrowdSec</span>
      </div>
    </div>
    <div class="pnl-b">
      <!-- Agent-specific Whitelist Management (table + Add Entry preserved as-is) -->
      <WhitelistManagement
        :agents="[{ id: serverId }]"
        :agent-filter="serverId"
        :show-agent-column="false"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import WhitelistManagement from '@/components/WhitelistManagement.vue'

const props = defineProps<{
  serverId: string
}>()
</script>
