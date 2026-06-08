<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div class="pt-2">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="phead">
          <div>
            <span class="k">[ TOOLS ]</span>
            <h1>Tools</h1>
            <p class="sub">Network utilities and diagnostics</p>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="tabs">
            <button
              v-for="tab in toolsTabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              class="tab" :class="{ active: activeTab === tab.id }"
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
