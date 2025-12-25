<template>
  <div class="flex space-x-6">
    <!-- Side Navigation -->
    <div class="w-64 flex-shrink-0">
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-4 sticky top-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4 px-2">Settings</h3>
        <nav class="space-y-1">
          <router-link
            v-for="section in sections"
            :key="section.id"
            :to="section.to"
            class="flex items-center space-x-3 px-3 py-2 rounded-lg transition-colors"
            :class="[
              $route.path.includes(section.id)
                ? 'bg-info-50 dark:bg-info-900/30 text-info-700 dark:text-info-300'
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
      <router-view />
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  LockClosedIcon,
  Cog6ToothIcon,
  ShieldCheckIcon,
  ShieldExclamationIcon,
  EnvelopeIcon,
  WrenchScrewdriverIcon,
  CircleStackIcon,
  WrenchIcon,
  ArrowUpCircleIcon
} from '@heroicons/vue/24/outline'

const sections = [
  {
    id: 'ssl',
    name: 'SSL Configuration',
    icon: LockClosedIcon,
    to: '/settings/ssl'
  },
  {
    id: 'system',
    name: 'System Configuration',
    icon: Cog6ToothIcon,
    to: '/settings/system'
  },
  {
    id: 'oauth',
    name: 'OAuth Providers',
    icon: ShieldCheckIcon,
    to: '/settings/oauth'
  },
  {
    id: 'email',
    name: 'Email & SMTP',
    icon: EnvelopeIcon,
    to: '/settings/email'
  },
  {
    id: 'data-retention',
    name: 'Data Retention',
    icon: CircleStackIcon,
    to: '/settings/data-retention'
  },
  {
    id: 'threat-intel',
    name: 'Threat Intelligence',
    icon: ShieldExclamationIcon,
    to: '/settings/threat-intel'
  },
  {
    id: 'tools',
    name: 'Tools',
    icon: WrenchScrewdriverIcon,
    to: '/settings/tools'
  },
  {
    id: 'maintenance',
    name: 'DB Maintenance',
    icon: WrenchIcon,
    to: '/settings/maintenance'
  },
  {
    id: 'updates',
    name: 'System Updates',
    icon: ArrowUpCircleIcon,
    to: '/settings/updates'
  }
]
</script>
