<script setup>
import { ref } from 'vue'
import {
  Dialog,
  DialogPanel,
  TransitionChild,
  TransitionRoot,
} from '@headlessui/vue'
import {
  Bars3Icon,
  HomeIcon,
  UsersIcon,
  XMarkIcon,
  ServerIcon,
  ShieldCheckIcon,
  Cog6ToothIcon,
  BellIcon,
  ChartBarIcon
} from '@heroicons/vue/24/outline'

const navigation = [
  { name: 'Dashboard', href: '#', icon: HomeIcon, current: true },
  { name: 'Sites', href: '#', icon: ServerIcon, current: false },
  { name: 'Users', href: '#', icon: UsersIcon, current: false },
  { name: 'Access Control', href: '#', icon: ShieldCheckIcon, current: false },
  { name: 'Alerts', href: '#', icon: BellIcon, current: false },
  { name: 'Analytics', href: '#', icon: ChartBarIcon, current: false },
  { name: 'Settings', href: '#', icon: Cog6ToothIcon, current: false },
]

const sidebarOpen = ref(false)

const screenshotMap = {
  dashboard: 'doku_dashboard_1765037673152.png',
  sites: 'doku_sites_1765037686713.png',
  users: 'doku_users_1765037701004.png',
  access_control: 'doku_access_control_1765037715468.png',
  alerts: 'doku_alerts_1765037745966.png',
  analytics: 'doku_analytics_1765037762411.png',
  settings_ssl: 'doku_settings_ssl_1765037730635.png'
}
</script>

<template>
  <div class="h-full bg-gray-50 dark:bg-slate-900">
    <!-- ... (rest of template) ... -->
    
    <!-- Skipped lines for brevity, targeting the main content area modification -->

    <!-- ... -->
      <main class="py-10">
        <div class="px-4 sm:px-6 lg:px-8">
            <h1 class="text-2xl font-semibold leading-7 text-gray-900 dark:text-white mb-6">Documentation</h1>
            
            <div class="grid grid-cols-1 gap-12">
                <div v-for="(filename, page) in screenshotMap" :key="page" :id="page" class="space-y-4">
                    <div class="border border-gray-200 dark:border-slate-700 rounded-xl overflow-hidden shadow-sm bg-white dark:bg-slate-800">
                        <div class="border-b border-gray-200 dark:border-slate-700 px-4 py-3 bg-gray-50 dark:bg-slate-800/50 flex items-center justify-between">
                             <h3 class="text-lg font-medium text-gray-900 dark:text-white capitalize">{{ page.replace('_', ' ') }}</h3>
                             <span class="text-xs font-mono text-gray-500">/{{ page.replace('_', '/') }}</span>
                        </div>
                        <div class="bg-gray-100 dark:bg-black p-2">
                             <img :src="`/doku/${filename}`" 
                                  :alt="page" 
                                  class="w-full h-auto rounded border border-gray-200 dark:border-slate-700 shadow-sm" />
                        </div>
                        <div class="p-4">
                            <p class="text-sm text-gray-600 dark:text-gray-300">
                                Detailed view of the {{ page.replace('_', ' ') }} interface. 
                            </p>
                        </div>
                    </div>
                </div>
            </div>
        </div>
      </main>
    </div>
  </div>
</template>
