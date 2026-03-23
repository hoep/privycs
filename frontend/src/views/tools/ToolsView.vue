<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <WrenchScrewdriverIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Tools
                </h1>
                <p class="text-sm text-text-secondary">
                  Network utilities and diagnostics
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <button
              v-for="tab in toolsTabs"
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
      <!-- Subnet Calculator Tab -->
      <div v-show="activeTab === 'subnet-calculator'">
        <SubnetCalculatorContent />
      </div>

      <!-- MTU Discovery Tab -->
      <div v-show="activeTab === 'mtu-discovery'">
        <MTUDiscoveryView />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, defineAsyncComponent } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { WrenchScrewdriverIcon, CalculatorIcon, SignalIcon } from '@heroicons/vue/24/outline'

const SubnetCalculatorContent = defineAsyncComponent(() => import('./SubnetCalculatorContent.vue'))
const MTUDiscoveryView = defineAsyncComponent(() => import('./MTUDiscoveryView.vue'))

const route = useRoute()
const router = useRouter()

const toolsTabs = [
  { id: 'subnet-calculator', name: 'Subnet Calculator', icon: CalculatorIcon },
  { id: 'mtu-discovery', name: 'MTU Discovery', icon: SignalIcon },
]

const activeTab = ref(route.params.tab || 'subnet-calculator')

watch(activeTab, (newTab) => {
  if (newTab !== route.params.tab) {
    router.replace(`/tools/${newTab}`)
  }
})

watch(() => route.params.tab, (newTab) => {
  if (newTab && newTab !== activeTab.value) {
    activeTab.value = newTab
  }
})
</script>
