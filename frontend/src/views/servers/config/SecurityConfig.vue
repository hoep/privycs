<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="card p-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-text">Security Configuration</h2>
          <p class="mt-1 text-sm text-text-tertiary">
            Manage advanced security features, intrusion detection, and threat prevention
          </p>
        </div>
        <ShieldCheckIcon class="h-12 w-12 text-info-500" />
      </div>
    </div>

    <!-- Security Tabs -->
    <div class="card">
      <div class="border-b border-border">
        <nav class="flex -mb-px space-x-8 px-6" aria-label="Security sections">
          <button
            v-for="tab in securityTabs"
            :key="tab.id"
            @click="activeTab = tab.id"
            :class="[
              activeTab === tab.id
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-tertiary hover:text-text-secondary hover:border-border',
              'group inline-flex items-center py-4 px-1 border-b-2 font-medium text-sm'
            ]"
          >
            <component
              :is="tab.icon"
              :class="[
                activeTab === tab.id ? 'text-info-500' : 'text-text-tertiary group-hover:text-text-secondary',
                '-ml-0.5 mr-2 h-5 w-5'
              ]"
            />
            <span>{{ tab.name }}</span>
            <span
              v-if="tab.badge"
              :class="[
                activeTab === tab.id ? 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300' : 'bg-surface-secondary text-text-tertiary',
                'ml-2 py-0.5 px-2 rounded text-xs font-medium'
              ]"
            >
              {{ tab.badge }}
            </span>
          </button>
        </nav>
      </div>

      <div class="p-6">
        <!-- CrowdSec Tab -->
        <div v-if="activeTab === 'crowdsec'">
          <CrowdSecConfig :server-id="serverId" />
        </div>

        <!-- Suricata Tab -->
        <div v-else-if="activeTab === 'suricata'">
          <SuricataConfig :server-id="serverId" />
        </div>

        <!-- Whitelist Tab -->
        <div v-else-if="activeTab === 'whitelist'">
          <WhitelistConfig :server-id="serverId" />
        </div>

        <!-- Log Rotation Tab -->
        <div v-else-if="activeTab === 'log-rotation'">
          <LogRotationConfig :server-id="serverId" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import {
  ShieldCheckIcon,
  EyeIcon,
  CheckCircleIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import CrowdSecConfig from './security/CrowdSecConfig.vue'
import SuricataConfig from './security/SuricataConfig.vue'
import WhitelistConfig from './security/WhitelistConfig.vue'
import LogRotationConfig from './security/LogRotationConfig.vue'

const props = defineProps<{
  serverId: string
}>()

const activeTab = ref('crowdsec')

const securityTabs = [
  {
    id: 'crowdsec',
    name: 'CrowdSec',
    icon: ShieldCheckIcon,
    badge: null
  },
  {
    id: 'suricata',
    name: 'Suricata IDS',
    icon: EyeIcon,
    badge: null
  },
  {
    id: 'whitelist',
    name: 'Manage Whitelist',
    icon: CheckCircleIcon,
    badge: null
  },
  {
    id: 'log-rotation',
    name: 'Log Rotation',
    icon: ArrowPathIcon,
    badge: null
  }
]
</script>
