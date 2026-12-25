<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ TOOLS ]</span>
            <h1>Tools</h1>
            <p class="sub">Network utilities and diagnostics</p>
          </div>
          <div class="phact">
            <span class="dx-live"><span class="pdot"></span> Live</span>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="tabs">
            <button class="tab" :class="{ active: activeTab === 'subnet-calculator' }" @click="activeTab = 'subnet-calculator'">
              <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><rect x="4" y="3" width="16" height="18" rx="2"/><path d="M8 7h8M8 11h8M8 15h5"/></svg>
              <span>Subnet Calculator</span>
            </button>
            <button class="tab" :class="{ active: activeTab === 'mtu-discovery' }" @click="activeTab = 'mtu-discovery'">
              <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><path d="M5 12.5a10 10 0 0 1 14 0M8 15.5a6 6 0 0 1 8 0M2 9.5a14 14 0 0 1 20 0"/><circle cx="12" cy="18.5" r="1" fill="currentColor"/></svg>
              <span>MTU Discovery</span>
            </button>
          </nav>
        </div>
      </div>
    </div>

    <div class="pb-8">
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
import { tr } from '@/i18n'
import { ref, watch, defineAsyncComponent } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { WrenchScrewdriverIcon, CalculatorIcon, SignalIcon } from '@heroicons/vue/24/outline'

const SubnetCalculatorContent = defineAsyncComponent(() => import('./SubnetCalculatorContent.vue'))
const MTUDiscoveryView = defineAsyncComponent(() => import('./MTUDiscoveryView.vue'))

const route = useRoute()
const router = useRouter()

const toolsTabs = [
  { id: 'subnet-calculator', name: tr('Subnet Calculator'), icon: CalculatorIcon },
  { id: 'mtu-discovery', name: tr('MTU Discovery'), icon: SignalIcon },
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
