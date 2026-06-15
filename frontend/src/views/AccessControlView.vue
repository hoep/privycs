<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div class="pt-2">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="phead">
          <div>
            <span class="k">[ ACCESS CONTROL ]</span>
            <h1>Access Control</h1>
            <p class="sub">Manage network access grants, user groups, and firewall rules.</p>
          </div>
          <div class="phact" style="align-items:center">
            <button
              class="btn btn-ghost btn-sm"
              @click="refreshAll"
              :disabled="isRefreshing"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" :class="{ 'animate-spin': isRefreshing }"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg>
              Refresh
            </button>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="tabs">
            <button
              v-for="tab in accessTabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              class="tab" :class="{ active: activeTab === tab.id }"
            >
              <!-- Network Access -->
              <svg v-if="tab.id === 'network-access'" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>
              <!-- Firewall Rules -->
              <svg v-else-if="tab.id === 'firewall-rules'" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/></svg>
              <!-- Access Topology -->
              <svg v-else-if="tab.id === 'access-topology'" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></svg>
              <!-- Device Posture -->
              <svg v-else-if="tab.id === 'device-posture'" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><rect x="7" y="2.5" width="10" height="19" rx="2.4"/><path d="M11 18h2"/></svg>
              <!-- Traffic Flows -->
              <svg v-else-if="tab.id === 'traffic-flows'" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><path d="M7 7h11l-3-3M17 17H6l3 3"/></svg>
              <!-- API Keys -->
              <svg v-else-if="tab.id === 'api-keys'" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><circle cx="8" cy="14" r="4"/><path d="M11 11l8-8 2 2M16 6l2 2"/></svg>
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

        <!-- Access Topology Tab (v-if so it remounts + refetches each visit -> picks up new groups/grants) -->
        <div v-if="activeTab === 'access-topology'">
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
