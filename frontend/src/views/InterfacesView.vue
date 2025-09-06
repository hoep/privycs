<template>
  <div class="page-container">
    <div class="page-header">
      <h1 class="page-title">Network Interfaces</h1>
      <p class="page-subtitle">Configure and manage VPN network netInterfaces</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-4 gap-6">
      <!-- Interface Stats -->
      <div class="lg:col-span-4 grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div class="stat-card">
          <div class="stat-icon bg-primary-100 text-primary-600">
            <GlobeAltIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ activeInterfaces }}</div>
            <div class="stat-label">Active Interfaces</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-secondary-100 text-secondary-600">
            <WifiIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ totalTraffic }}</div>
            <div class="stat-label">Total Traffic</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-warning-100 text-warning-600">
            <ArrowUpIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ uploadSpeed }}</div>
            <div class="stat-label">Upload Speed</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-danger-100 text-danger-600">
            <ArrowDownIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ downloadSpeed }}</div>
            <div class="stat-label">Download Speed</div>
          </div>
        </div>
      </div>

      <!-- Interfaces List -->
      <div class="lg:col-span-3">
        <div class="card">
          <div class="card-header">
            <h2 class="card-title">Network Interfaces</h2>
            <button class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4 mr-2" />
              Create Interface
            </button>
          </div>
          <div class="card-content">
            <div class="space-y-4">
              <div
                v-for="netInterface in netInterfaces"
                :key="netInterface.id"
                class="netInterface-item"
              >
                <div class="flex items-center">
                  <div class="netInterface-status" :class="netInterface.status === 'up' ? 'online' : 'offline'"></div>
                  <div class="ml-3">
                    <h3 class="text-sm font-medium text-text">{{ netInterface.name }}</h3>
                    <p class="text-xs text-text-muted">{{ netInterface.network }} - {{ netInterface.protocol }}</p>
                  </div>
                </div>
                <div class="flex items-center space-x-4">
                  <div class="text-xs">
                    <span class="text-text-muted">Peers:</span>
                    <span class="text-text ml-1">{{ netInterface.peers }}</span>
                  </div>
                  <div class="text-xs">
                    <span class="text-text-muted">Port:</span>
                    <span class="text-text ml-1">{{ netInterface.port }}</span>
                  </div>
                  <span class="badge" :class="netInterface.status === 'up' ? 'badge-success' : 'badge-warning'">
                    {{ netInterface.status }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Interface Tools -->
      <div class="lg:col-span-1">
        <div class="card">
          <div class="card-header">
            <h2 class="card-title">Tools</h2>
          </div>
          <div class="card-content">
            <div class="space-y-3">
              <button class="action-button">
                <CogIcon class="h-5 w-5" />
                <span>Configuration</span>
              </button>
              <button class="action-button">
                <ChartBarIcon class="h-5 w-5" />
                <span>Traffic Monitor</span>
              </button>
              <button class="action-button">
                <ShieldCheckIcon class="h-5 w-5" />
                <span>Firewall Rules</span>
              </button>
              <button class="action-button">
                <DocumentIcon class="h-5 w-5" />
                <span>Export Config</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import {
  GlobeAltIcon,
  WifiIcon,
  ArrowUpIcon,
  ArrowDownIcon,
  PlusIcon,
  CogIcon,
  ChartBarIcon,
  ShieldCheckIcon,
  DocumentIcon
} from '@heroicons/vue/24/outline'

// Mock netInterface data
const netInterfaces = ref([
  {
    id: 1,
    name: 'wg0',
    network: '10.0.0.0/24',
    protocol: 'WireGuard',
    status: 'up',
    peers: 12,
    port: 51820
  },
  {
    id: 2,
    name: 'wg1', 
    network: '10.0.1.0/24',
    protocol: 'WireGuard',
    status: 'up',
    peers: 8,
    port: 51821
  },
  {
    id: 3,
    name: 'tun0',
    network: '10.8.0.0/24', 
    protocol: 'OpenVPN',
    status: 'down',
    peers: 0,
    port: 1194
  }
])

const activeInterfaces = ref(2)
const totalTraffic = ref('42.3 GB')
const uploadSpeed = ref('1.2 MB/s')
const downloadSpeed = ref('5.8 MB/s')
</script>

<style scoped>
.netInterface-item {
  @apply flex items-center justify-between p-3 rounded-lg border border-border hover:bg-surface-secondary transition-colors;
}

.netInterface-status {
  @apply w-2 h-2 rounded-full;
}

.netInterface-status.online {
  @apply bg-green-500;
}

.netInterface-status.offline {
  @apply bg-red-500;
}

.action-button {
  @apply w-full flex items-center space-x-3 px-3 py-2 text-left text-sm text-text-secondary hover:text-text hover:bg-surface-secondary rounded-md transition-colors;
}
</style>