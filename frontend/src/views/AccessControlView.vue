<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-success-600 to-success-700 rounded-lg flex items-center justify-center">
                <ShieldCheckIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Access Control
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage network access grants, user groups, and firewall rules
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="refreshAll"
              :disabled="isRefreshing"
              class="inline-flex items-center px-3 py-1.5 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg text-xs font-medium text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
            >
              <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', isRefreshing && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <button
              v-for="tab in accessTabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              :class="[
                activeTab === tab.id
                  ? 'text-success-600 dark:text-success-400 font-semibold'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === tab.id && 'bg-success-50 dark:bg-success-900/20'
              ]"
            >
              <component :is="tab.icon" class="h-4 w-4" />
              <span>{{ tab.name }}</span>
            </button>
          </nav>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-success-600"></div>
      </div>

      <template v-else>
        <!-- Network Access Tab -->
        <div v-show="activeTab === 'network-access'">
          <NetworkAccessMatrix />
        </div>

        <!-- Firewall Rules Tab -->
        <div v-show="activeTab === 'firewall-rules'">
          <FirewallRulesView />
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  ShieldCheckIcon,
  ArrowPathIcon,
  GlobeAltIcon,
  FireIcon
} from '@heroicons/vue/24/outline'
import NetworkAccessMatrix from '@/components/access/NetworkAccessMatrix.vue'
import FirewallRulesView from '@/components/access/FirewallRulesView.vue'

// Active tab state
const activeTab = ref('network-access')
const isLoading = ref(false)
const isRefreshing = ref(false)

// Tab configuration
const accessTabs = computed(() => [
  { id: 'network-access', name: 'Network Access', icon: GlobeAltIcon },
  { id: 'firewall-rules', name: 'Firewall Rules', icon: FireIcon }
])

// Refresh all data
const refreshAll = async () => {
  isRefreshing.value = true
  try {
    // Trigger refresh in child components via events or composables
    // For now, just simulate refresh
    await new Promise(resolve => setTimeout(resolve, 500))
  } finally {
    isRefreshing.value = false
  }
}

onMounted(async () => {
  isLoading.value = true
  try {
    // Initial data load will happen in child components
    await new Promise(resolve => setTimeout(resolve, 100))
  } finally {
    isLoading.value = false
  }
})
</script>
