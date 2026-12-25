<template>
  <div>
    <!-- Header -->
    <div class="sec-head">
      <h2>Security Configuration</h2>
      <p>Manage advanced security features, intrusion detection, and threat prevention.</p>
    </div>

    <!-- Security Sub-Tabs -->
    <div class="subtabs" aria-label="Security sections">
      <button
        v-for="tab in securityTabs"
        :key="tab.id"
        type="button"
        @click="activeTab = tab.id"
        :class="['subtab', { on: activeTab === tab.id }]"
      >
        <component :is="tab.icon" style="width:15px;height:15px" />
        <span>{{ tab.name }}</span>
      </button>
    </div>

    <!-- Sub-Panes -->
    <div v-show="activeTab === 'crowdsec'" class="subpane" :class="{ on: activeTab === 'crowdsec' }">
      <CrowdSecConfig :server-id="serverId" />
    </div>

    <div v-show="activeTab === 'suricata'" class="subpane" :class="{ on: activeTab === 'suricata' }">
      <SuricataConfig :server-id="serverId" />
    </div>

    <div v-show="activeTab === 'whitelist'" class="subpane" :class="{ on: activeTab === 'whitelist' }">
      <WhitelistConfig :server-id="serverId" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref } from 'vue'
import {
  ShieldCheckIcon,
  EyeIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import CrowdSecConfig from './security/CrowdSecConfig.vue'
import SuricataConfig from './security/SuricataConfig.vue'
import WhitelistConfig from './security/WhitelistConfig.vue'

const props = defineProps<{
  serverId: string
}>()

const activeTab = ref('crowdsec')

const securityTabs = [
  {
    id: 'crowdsec',
    name: tr('CrowdSec'),
    icon: ShieldCheckIcon,
    badge: null
  },
  {
    id: 'suricata',
    name: tr('Suricata IDS'),
    icon: EyeIcon,
    badge: null
  },
  {
    id: 'whitelist',
    name: tr('Manage Whitelist'),
    icon: CheckCircleIcon,
    badge: null
  }
]
</script>
