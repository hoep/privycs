<template>
  <div class="flex space-x-6">
    <!-- Side Navigation -->
    <div class="w-64 flex-shrink-0">
      <div class="card p-4 sticky top-6">
        <h3 class="text-sm font-semibold text-text mb-4 px-2">Settings</h3>
        <nav class="space-y-1">
          <router-link
            v-for="section in sections"
            :key="section.id"
            :to="section.to"
            class="flex items-center space-x-3 px-3 py-2 rounded-lg transition-colors"
            :class="[
              $route.path.includes(section.id)
                ? 'bg-primary-50 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300'
                : 'text-text-secondary hover:bg-surface-hover'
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
  ArrowUpCircleIcon,
  GlobeAltIcon,
  SignalIcon,
  ComputerDesktopIcon,
  ClipboardDocumentCheckIcon,
  KeyIcon,
  TrashIcon,
  ArrowPathIcon,
  ArrowPathRoundedSquareIcon,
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
    id: 'auto-update',
    name: 'Agent Auto-Update',
    icon: ArrowUpCircleIcon,
    to: '/settings/auto-update'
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
    id: 'dns',
    name: 'DNS Configuration',
    icon: GlobeAltIcon,
    to: '/settings/dns'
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
    id: 'disk-cleanup',
    name: 'Disk Cleanup',
    icon: TrashIcon,
    to: '/settings/disk-cleanup'
  },
  {
    id: 'maintenance',
    name: 'DB Maintenance',
    icon: WrenchIcon,
    to: '/settings/maintenance'
  },
  {
    id: 'log-rotation',
    name: 'Log Rotation',
    icon: ArrowPathIcon,
    to: '/settings/log-rotation'
  },
  {
    id: 'encryption',
    name: 'Encryption',
    icon: KeyIcon,
    to: '/settings/encryption'
  },
  {
    id: 'nat-traversal',
    name: 'NAT Traversal',
    icon: SignalIcon,
    to: '/settings/nat-traversal'
  },
  {
    id: 'updates',
    name: 'System Updates',
    icon: ArrowUpCircleIcon,
    to: '/settings/updates'
  },
  {
    id: 'web-access',
    name: 'Web Access',
    icon: ComputerDesktopIcon,
    to: '/settings/web-access'
  },
  {
    id: 'digital-twin',
    name: 'Digital Twin Autosync',
    icon: ArrowPathRoundedSquareIcon,
    to: '/settings/digital-twin'
  },
  {
    id: 'compliance',
    name: 'Compliance Reporting',
    icon: ClipboardDocumentCheckIcon,
    to: '/settings/compliance'
  }
]
</script>
