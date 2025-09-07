<template>
  <div>
    <!-- Page Header -->
    <div class="page-heading">
      <h1 class="page-title">Dashboard</h1>
      <p class="page-description">
        Welcome back! Here's what's happening with your VPN infrastructure.
      </p>
    </div>

    <!-- Stats Overview -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mt-8">
      <div
        v-for="stat in stats"
        :key="stat.name"
        class="stat-card"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <div
              :class="[
                'stat-icon',
                stat.iconColor === 'primary' ? 'bg-primary-50 text-primary-600 dark:bg-primary-900 dark:text-primary-400' : '',
                stat.iconColor === 'secondary' ? 'bg-secondary-50 text-secondary-600 dark:bg-secondary-900 dark:text-secondary-400' : '',
                stat.iconColor === 'warning' ? 'bg-warning-50 text-warning-600 dark:bg-warning-900 dark:text-warning-400' : '',
                stat.iconColor === 'danger' ? 'bg-danger-50 text-danger-600 dark:bg-danger-900 dark:text-danger-400' : ''
              ]"
            >
              <component :is="stat.icon" class="h-6 w-6" />
            </div>
          </div>
          <div class="ml-5 w-0 flex-1">
            <dl>
              <dt class="text-sm font-medium text-text-secondary truncate">
                {{ stat.name }}
              </dt>
              <dd class="flex items-baseline">
                <div class="stat-value">
                  {{ stat.value }}
                </div>
                <p
                  v-if="stat.change"
                  :class="[
                    'stat-trend ml-2',
                    stat.changeType === 'increase' ? 'up' : 'down'
                  ]"
                >
                  <ArrowUpIcon
                    v-if="stat.changeType === 'increase'"
                    class="flex-shrink-0 self-center h-4 w-4"
                  />
                  <ArrowDownIcon
                    v-else
                    class="flex-shrink-0 self-center h-4 w-4"
                  />
                  <span class="sr-only">
                    {{ stat.changeType === 'increase' ? 'Increased' : 'Decreased' }} by
                  </span>
                  {{ stat.change }}
                </p>
              </dd>
            </dl>
          </div>
        </div>
      </div>
    </div>

    <!-- Real-time Metrics Panel -->
    <div class="mt-8">
      <RealtimeMetricsPanel />
    </div>

    <!-- Real-time Alerts Panel -->
    <div class="mt-6">
      <RealtimeAlertsPanel :metrics="currentMetrics" />
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mt-8">
      <!-- Recent Servers -->
      <div class="card">
        <div class="p-6">
          <h3 class="text-lg font-medium text-text mb-4">Recent Servers</h3>
          <div class="space-y-3">
            <div
              v-for="server in recentServers"
              :key="server.id"
              class="flex items-center justify-between py-2"
            >
              <div class="flex items-center">
                <div
                  :class="[
                    'h-2 w-2 rounded-full mr-3',
                    server.status === 'online' ? 'bg-green-400' : 'bg-danger-400'
                  ]"
                ></div>
                <div>
                  <p class="text-sm font-medium text-text">{{ server.name }}</p>
                  <p class="text-xs text-text-secondary">{{ server.location }}</p>
                </div>
              </div>
              <div class="text-right">
                <p class="text-sm text-text">{{ server.users }} users</p>
                <p class="text-xs text-text-secondary">{{ server.load }}% load</p>
              </div>
            </div>
          </div>
          <div class="mt-4">
            <router-link
              to="/servers"
              class="text-sm text-primary-600 hover:text-primary-500 font-medium"
            >
              View all servers →
            </router-link>
          </div>
        </div>
      </div>

      <!-- Network Activity -->
      <div class="card">
        <div class="p-6">
          <h3 class="text-lg font-medium text-text mb-4">Network Activity</h3>
          <div class="space-y-4">
            <div
              v-for="activity in networkActivity"
              :key="activity.id"
              class="flex items-center"
            >
              <div
                :class="[
                  'flex-shrink-0 h-8 w-8 rounded-full flex items-center justify-center text-xs font-medium',
                  activity.type === 'connection' ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200' : '',
                  activity.type === 'disconnection' ? 'bg-danger-100 text-danger-800 dark:bg-danger-900 dark:text-danger-200' : '',
                  activity.type === 'alert' ? 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200' : ''
                ]"
              >
                <GlobeAltIcon v-if="activity.type === 'connection'" class="h-4 w-4" />
                <ExclamationTriangleIcon v-else-if="activity.type === 'alert'" class="h-4 w-4" />
                <XMarkIcon v-else class="h-4 w-4" />
              </div>
              <div class="ml-4 flex-1">
                <p class="text-sm text-text">{{ activity.message }}</p>
                <p class="text-xs text-text-secondary">{{ activity.time }}</p>
              </div>
            </div>
          </div>
          <div class="mt-4">
            <router-link
              to="/analytics"
              class="text-sm text-primary-600 hover:text-primary-500 font-medium"
            >
              View detailed analytics →
            </router-link>
          </div>
        </div>
      </div>
    </div>

    <!-- Quick Actions -->
    <div class="mt-8">
      <h3 class="text-lg font-medium text-text mb-4">Quick Actions</h3>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <router-link
          to="/servers/add"
          class="card p-6 hover:shadow-md transition-shadow cursor-pointer"
        >
          <div class="flex items-center">
            <PlusIcon class="h-8 w-8 text-primary-600" />
            <div class="ml-4">
              <p class="text-sm font-medium text-text">Add New Server</p>
              <p class="text-xs text-text-secondary">Deploy a new VPN server</p>
            </div>
          </div>
        </router-link>

        <router-link
          to="/users"
          class="card p-6 hover:shadow-md transition-shadow cursor-pointer"
        >
          <div class="flex items-center">
            <UserPlusIcon class="h-8 w-8 text-secondary-600" />
            <div class="ml-4">
              <p class="text-sm font-medium text-text">Add New User</p>
              <p class="text-xs text-text-secondary">Create user account</p>
            </div>
          </div>
        </router-link>

        <router-link
          to="/security"
          class="card p-6 hover:shadow-md transition-shadow cursor-pointer"
        >
          <div class="flex items-center">
            <ShieldCheckIcon class="h-8 w-8 text-warning-600" />
            <div class="ml-4">
              <p class="text-sm font-medium text-text">Security Audit</p>
              <p class="text-xs text-text-secondary">Review security status</p>
            </div>
          </div>
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  ServerIcon,
  UserGroupIcon,
  GlobeAltIcon,
  ChartBarIcon,
  ArrowUpIcon,
  ArrowDownIcon,
  ExclamationTriangleIcon,
  XMarkIcon,
  PlusIcon,
  UserPlusIcon,
  ShieldCheckIcon,
} from '@heroicons/vue/24/outline'

import RealtimeMetricsPanel from '@/components/dashboard/RealtimeMetricsPanel.vue'
import RealtimeAlertsPanel from '@/components/dashboard/RealtimeAlertsPanel.vue'
import { useRealtimeMetrics } from '@/composables/useRealtimeMetrics'

// Initialize real-time metrics for alerts
const { metrics: currentMetrics } = useRealtimeMetrics()

// Real data from API Gateway
const stats = ref([
  {
    name: 'Active Servers',
    value: '...',
    change: null,
    changeType: 'increase',
    icon: ServerIcon,
    iconColor: 'primary'
  },
  {
    name: 'Connected Users',
    value: '...',
    change: null,
    changeType: 'increase',
    icon: UserGroupIcon,
    iconColor: 'secondary'
  },
  {
    name: 'System Uptime',
    value: '...',
    change: null,
    changeType: 'increase',
    icon: GlobeAltIcon,
    iconColor: 'warning'
  },
  {
    name: 'Total Traffic',
    value: '...',
    change: null,
    changeType: 'increase',
    icon: ChartBarIcon,
    iconColor: 'danger'
  }
])

// Load real dashboard stats
const loadDashboardStats = async () => {
  try {
    const response = await fetch('/api/dashboard/stats')
    if (!response.ok) {
      throw new Error('Failed to fetch dashboard stats')
    }
    
    const data = await response.json()
    
    // Update stats with real data
    stats.value[0].value = data.totalServers.toString()
    stats.value[1].value = data.activeUsers.toLocaleString()
    stats.value[2].value = data.systemUptime
    stats.value[3].value = data.totalTraffic
    
    console.log('Dashboard stats loaded from Real API Gateway:', data)
  } catch (error) {
    console.error('Failed to load dashboard stats:', error)
    // Keep loading indicators if API fails
  }
}

const networkActivity = [
  {
    id: 1,
    type: 'connection',
    message: 'New user connected from Germany',
    time: '2 minutes ago'
  },
  {
    id: 2,
    type: 'alert',
    message: 'High CPU usage on Frankfurt-01',
    time: '5 minutes ago'
  },
  {
    id: 3,
    type: 'disconnection',
    message: 'User disconnected from New York-02',
    time: '8 minutes ago'
  }
]

// Load real servers data
const recentServers = ref([])

const loadServersData = async () => {
  try {
    const response = await fetch('/api/servers')
    if (!response.ok) {
      throw new Error('Failed to fetch servers data')
    }
    
    const data = await response.json()
    
    // Take first 3 servers for recent servers display
    recentServers.value = data.slice(0, 3).map((server: any) => ({
      id: server.id,
      name: server.name,
      location: server.location,
      status: server.status === 'running' ? 'online' : 'offline',
      users: server.connectedUsers,
      load: Math.round(server.cpuUsage)
    }))
    
    console.log('Servers data loaded from Real API Gateway:', data)
  } catch (error) {
    console.error('Failed to load servers data:', error)
    // Keep empty array if API fails
  }
}

onMounted(() => {
  // Load real data from API Gateway
  loadDashboardStats()
  loadServersData()
  console.log('Dashboard mounted')
})
</script>