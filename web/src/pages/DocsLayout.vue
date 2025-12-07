<script setup>
import { ref } from 'vue'
import Sidebar from '@/components/layout/Sidebar.vue'

const sidebarCollapsed = ref(false)

const toggleSidebar = () => {
    sidebarCollapsed.value = !sidebarCollapsed.value
}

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
  <div class="h-full bg-gray-50 dark:bg-slate-900 flex">
    <!-- New Sidebar Component -->
    <Sidebar 
        :collapsed="sidebarCollapsed" 
        @toggle="toggleSidebar"
    />

    <!-- Main Content Area -->
    <div 
        class="flex-1 flex flex-col min-w-0 overflow-hidden transition-all duration-300 ease-in-out"
        :style="{ marginLeft: sidebarCollapsed ? '5rem' : '18rem' }" 
    >
      <!-- Mobile Header (if needed) or simple top bar -->
      
      <main class="flex-1 overflow-y-auto focus:outline-none py-6">
        <div class="px-4 sm:px-6 lg:px-8">
            <h1 class="text-2xl font-semibold leading-7 text-gray-900 dark:text-white mb-6">Documentation Preview</h1>
            
            <div class="grid grid-cols-1 gap-12">
                <div v-for="(filename, page) in screenshotMap" :key="page" :id="page" class="space-y-4 scroll-mt-20">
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
