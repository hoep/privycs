<template>
  <div class="flex space-x-6">
    <!-- Side Navigation -->
    <div class="w-64 flex-shrink-0">
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-4 sticky top-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4 px-2">Configuration</h3>
        <nav class="space-y-1">
          <router-link
            v-for="section in sections"
            :key="section.id"
            :to="section.to"
            class="flex items-center space-x-3 px-3 py-2 rounded-lg transition-colors"
            :class="[
              $route.path.includes(section.id)
                ? 'bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300'
                : 'text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700/50'
            ]"
          >
            <component :is="section.icon" class="h-5 w-5" />
            <span class="text-sm font-medium">{{ section.name }}</span>
          </router-link>
        </nav>
      </div>
    </div>

    <!-- Content Area -->
    <div class="flex-1 min-w-0">
      <router-view :server-id="serverId" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import {
  GlobeAltIcon,
  ServerIcon,
  ServerStackIcon,
  ShieldCheckIcon,
  ShieldExclamationIcon,
  ExclamationTriangleIcon,
  ClockIcon,
  ChartBarIcon,
  ShareIcon
} from '@heroicons/vue/24/outline'

const route = useRoute()
const serverId = computed(() => route.params.serverId as string)

const sections = computed(() => [
  {
    id: 'endpoints',
    name: 'Endpoints & DNS',
    icon: GlobeAltIcon,
    to: `/sites/${serverId.value}/config/endpoints`
  },
  {
    id: 'system',
    name: 'System Settings',
    icon: ServerIcon,
    to: `/sites/${serverId.value}/config/system`
  },
  {
    id: 'dns',
    name: 'DNS Configuration',
    icon: ServerStackIcon,
    to: `/sites/${serverId.value}/config/dns`
  },
  {
    id: 'monitoring',
    name: 'Monitoring Intervals',
    icon: ChartBarIcon,
    to: `/sites/${serverId.value}/config/monitoring`
  },
  {
    id: 'firewall',
    name: 'Firewall',
    icon: ShieldCheckIcon,
    to: `/sites/${serverId.value}/config/firewall`
  },
  {
    id: 'security',
    name: 'Security',
    icon: ShieldExclamationIcon,
    to: `/sites/${serverId.value}/config/security`
  },
  {
    id: 'drift',
    name: 'Drift Detection',
    icon: ExclamationTriangleIcon,
    to: `/sites/${serverId.value}/config/drift`
  },
  {
    id: 'history',
    name: 'History',
    icon: ClockIcon,
    to: `/sites/${serverId.value}/config/history`
  },
  {
    id: 'overlay',
    name: 'Overlay',
    icon: ShareIcon,
    to: `/sites/${serverId.value}/config/overlay`
  }
])
</script>
