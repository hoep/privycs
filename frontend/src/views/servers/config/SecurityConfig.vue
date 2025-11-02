<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Security Configuration</h2>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            Manage advanced security features, intrusion detection, and threat prevention
          </p>
        </div>
        <ShieldCheckIcon class="h-12 w-12 text-blue-500" />
      </div>
    </div>

    <!-- Security Tabs -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
      <div class="border-b border-gray-200 dark:border-gray-700">
        <nav class="flex -mb-px space-x-8 px-6" aria-label="Security sections">
          <button
            v-for="tab in securityTabs"
            :key="tab.id"
            @click="activeTab = tab.id"
            :class="[
              activeTab === tab.id
                ? 'border-blue-500 text-blue-600 dark:text-blue-400'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 dark:text-gray-400 dark:hover:text-gray-300',
              'group inline-flex items-center py-4 px-1 border-b-2 font-medium text-sm'
            ]"
          >
            <component
              :is="tab.icon"
              :class="[
                activeTab === tab.id ? 'text-blue-500' : 'text-gray-400 group-hover:text-gray-500',
                '-ml-0.5 mr-2 h-5 w-5'
              ]"
            />
            <span>{{ tab.name }}</span>
            <span
              v-if="tab.badge"
              :class="[
                activeTab === tab.id ? 'bg-blue-100 text-blue-600 dark:bg-blue-900 dark:text-blue-300' : 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-300',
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
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import {
  ShieldCheckIcon,
  EyeIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import CrowdSecConfig from './security/CrowdSecConfig.vue'
import SuricataConfig from './security/SuricataConfig.vue'
import WhitelistConfig from './security/WhitelistConfig.vue'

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
  }
]
</script>
