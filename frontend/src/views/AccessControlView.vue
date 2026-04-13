<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-success-600 rounded-lg flex items-center justify-center">
                <ShieldCheckIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Access Control
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage network access grants, user groups, and firewall rules
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="refreshAll"
              :disabled="isRefreshing"
              class="inline-flex items-center px-3 py-1.5 card border border-border rounded-lg text-xs font-medium text-text hover:bg-surface-tertiary transition-colors"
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
                  ? 'text-primary-600 dark:text-primary-400 font-semibold'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === tab.id && 'bg-primary-50 dark:bg-primary-900/20'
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

        <!-- Access Topology Tab -->
        <div v-show="activeTab === 'access-topology'">
          <AccessTopologyView />
        </div>

        <!-- Device Posture Tab -->
        <div v-show="activeTab === 'device-posture'">
          <DevicePostureTab />
        </div>

        <!-- Traffic Flows Tab -->
        <div v-show="activeTab === 'traffic-flows'">
          <TrafficFlowsTab />
        </div>

        <!-- API Keys Tab -->
        <div v-show="activeTab === 'api-keys'">
          <ApiKeysTab />
        </div>
      </template>
    </div>
  </div>

</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ShieldCheckIcon,
  ArrowPathIcon,
  GlobeAltIcon,
  FireIcon,
  MapIcon,
  DevicePhoneMobileIcon,
  ArrowsRightLeftIcon,
  KeyIcon
} from '@heroicons/vue/24/outline'
import NetworkAccessMatrix from '@/components/access/NetworkAccessMatrix.vue'
import FirewallRulesView from '@/components/access/FirewallRulesView.vue'
import AccessTopologyView from '@/components/access/AccessTopologyView.vue'
import DevicePostureTab from '@/components/access/DevicePostureTab.vue'
import TrafficFlowsTab from '@/components/access/TrafficFlowsTab.vue'
import ApiKeysTab from '@/components/access/ApiKeysTab.vue'

// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const aclTabs = ['network-access', 'firewall-rules', 'access-topology', 'device-posture', 'traffic-flows', 'api-keys']
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return aclTabs.includes(segment) ? segment : 'network-access'
}
const activeTab = ref(getTabFromPath())
watch(activeTab, (newTab) => {
  const targetPath = `/access-control/${newTab}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})
const isLoading = ref(false)
const isRefreshing = ref(false)

// Tab configuration
const accessTabs = computed(() => [
  { id: 'network-access', name: 'Network Access', icon: GlobeAltIcon },
  { id: 'firewall-rules', name: 'Firewall Rules', icon: FireIcon },
  { id: 'access-topology', name: 'Access Topology', icon: MapIcon },
  { id: 'device-posture', name: 'Device Posture', icon: DevicePhoneMobileIcon },
  { id: 'traffic-flows', name: 'Traffic Flows', icon: ArrowsRightLeftIcon },
  { id: 'api-keys', name: 'API Keys', icon: KeyIcon }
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
