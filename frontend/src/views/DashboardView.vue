<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-blue-600 rounded-lg flex items-center justify-center">
                <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.031 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path>
                </svg>
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Enterprise VPN Dashboard
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Real-time monitoring and management
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
              <div class="w-2 h-2 bg-green-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
            <button 
              @click="refreshAllData"
              :disabled="isRefreshing"
              class="p-2 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              :title="isRefreshing ? 'Refreshing...' : 'Refresh all data'"
            >
              <svg 
                :class="['w-5 h-5', isRefreshing ? 'animate-spin' : '']" 
                fill="none" 
                stroke="currentColor" 
                viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path>
              </svg>
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Enhanced Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <div
          v-for="(stat, index) in stats"
          :key="stat.name"
          class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300"
        >
          <!-- Header with icon, title and trend badge -->
          <div class="flex items-start justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div 
                :class="[
                  'p-3 rounded-xl transition-all duration-300 group-hover:scale-110',
                  index === 0 ? 'bg-gradient-to-br from-blue-500 to-blue-600 text-white' : 
                  index === 1 ? 'bg-gradient-to-br from-emerald-500 to-emerald-600 text-white' : 
                  index === 2 ? 'bg-gradient-to-br from-amber-500 to-amber-600 text-white' : 
                  index === 3 ? 'bg-gradient-to-br from-purple-500 to-purple-600 text-white' : 
                  'bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-300'
                ]"
              >
                <component :is="stat.icon" class="h-6 w-6" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                  {{ stat.name }}
                </p>
              </div>
            </div>
            
            <!-- Trend indicator moved to top right -->
            <div v-if="stat.change" class="flex-shrink-0">
              <div
                :class="[
                  'flex items-center space-x-1 px-2 py-1 rounded-full text-xs font-medium',
                  stat.changeType === 'increase' ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-200' : 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
                ]"
              >
                <ArrowUpIcon v-if="stat.changeType === 'increase'" class="h-3 w-3" />
                <ArrowDownIcon v-else class="h-3 w-3" />
                <span>{{ stat.change }}</span>
              </div>
            </div>
          </div>

          <!-- Value display with more space -->
          <div class="mb-4">
            <!-- System Health Detailed View -->
            <div v-if="index === 2 && stat.healthDetails">
              <div class="space-y-1">
                <div 
                  v-for="detail in stat.healthDetails" 
                  :key="detail.name"
                  class="flex items-center justify-between py-0.5"
                >
                  <div class="flex items-center space-x-1.5">
                    <!-- Status Icon -->
                    <div 
                      :class="[
                        'w-3 h-3 rounded-full flex items-center justify-center text-white text-xs font-bold',
                        detail.status === 'good' ? 'bg-emerald-500' : '',
                        detail.status === 'warning' ? 'bg-amber-500' : '',
                        detail.status === 'critical' ? 'bg-orange-500' : '',
                        detail.status === 'error' ? 'bg-red-500' : '',
                        detail.status === 'unknown' ? 'bg-gray-400' : ''
                      ]"
                    >
                      <span v-if="detail.status === 'good'">✓</span>
                      <span v-else-if="detail.status === 'warning'">!</span>
                      <span v-else-if="detail.status === 'critical'">!</span>
                      <span v-else-if="detail.status === 'error'">✗</span>
                      <span v-else>?</span>
                    </div>
                    <!-- Criterion Name -->
                    <span class="text-xs font-medium text-gray-600 dark:text-gray-400">
                      {{ detail.name }}
                    </span>
                  </div>
                  <!-- Status Value -->
                  <span 
                    :class="[
                      'text-xs font-medium',
                      detail.status === 'good' ? 'text-emerald-600 dark:text-emerald-400' : '',
                      detail.status === 'warning' ? 'text-amber-600 dark:text-amber-400' : '',
                      detail.status === 'critical' ? 'text-orange-600 dark:text-orange-400' : '',
                      detail.status === 'error' ? 'text-red-600 dark:text-red-400' : '',
                      detail.status === 'unknown' ? 'text-gray-500 dark:text-gray-400' : ''
                    ]"
                  >
                    {{ detail.value }}
                  </span>
                </div>
              </div>
            </div>
            <!-- Split Data (RX/TX) -->
            <div v-else-if="stat.splitData" class="grid grid-cols-2 gap-3">
              <!-- RX (Down) - Mini Card -->
              <div class="p-3 bg-gray-50/50 dark:bg-gray-700/30 rounded-lg">
                <div class="flex items-center justify-center space-x-1 mb-1">
                  <ArrowDownIcon class="w-3.5 h-3.5 text-blue-500" />
                  <span class="text-xs text-gray-600 dark:text-gray-400 font-medium">RX</span>
                </div>
                <p class="text-lg font-bold text-gray-900 dark:text-white text-center">
                  {{ stat.splitData.rx }}
                </p>
              </div>
              <!-- TX (Up) - Mini Card -->
              <div class="p-3 bg-gray-50/50 dark:bg-gray-700/30 rounded-lg">
                <div class="flex items-center justify-center space-x-1 mb-1">
                  <ArrowUpIcon class="w-3.5 h-3.5 text-emerald-500" />
                  <span class="text-xs text-gray-600 dark:text-gray-400 font-medium">TX</span>
                </div>
                <p class="text-lg font-bold text-gray-900 dark:text-white text-center">
                  {{ stat.splitData.tx }}
                </p>
              </div>
            </div>
            <!-- VPN Status Card - Combined VPN Endpoints and Connected Users -->
            <div v-else-if="stat.name === 'VPN Status'" class="space-y-4">
              <!-- VPN Endpoints Row -->
              <div class="flex items-center space-x-3">
                <SignalIcon class="h-6 w-6 text-purple-600 dark:text-purple-400" />
                <span class="text-sm font-medium text-gray-600 dark:text-gray-300">VPN Endpoints</span>
                <p class="text-2xl font-bold text-gray-900 dark:text-white ml-auto">
                  {{ stat.vpnEndpoints }}
                </p>
              </div>
              
              <!-- WireGuard/OpenVPN Mini Cards directly under VPN Endpoints -->
              <div v-if="stat.vpnBreakdown && stat.vpnBreakdown.total > 0" class="grid grid-cols-2 gap-3">
                <!-- WireGuard -->
                <div class="flex items-center space-x-2 p-2 bg-blue-50 dark:bg-blue-900/20 rounded-lg">
                  <div class="w-2 h-2 bg-blue-500 rounded-full"></div>
                  <div class="flex-1 min-w-0">
                    <p class="text-xs font-medium text-blue-700 dark:text-blue-300">WireGuard</p>
                    <p class="text-sm font-bold text-blue-900 dark:text-blue-100">{{ stat.vpnBreakdown.wireguard }}</p>
                  </div>
                </div>
                
                <!-- OpenVPN -->
                <div class="flex items-center space-x-2 p-2 bg-emerald-50 dark:bg-emerald-900/20 rounded-lg">
                  <div class="w-2 h-2 bg-emerald-500 rounded-full"></div>
                  <div class="flex-1 min-w-0">
                    <p class="text-xs font-medium text-emerald-700 dark:text-emerald-300">OpenVPN</p>
                    <p class="text-sm font-bold text-emerald-900 dark:text-emerald-100">{{ stat.vpnBreakdown.openvpn }}</p>
                  </div>
                </div>
              </div>
              
              <!-- Connected Users Row - now at the bottom -->
              <div class="flex items-center space-x-3">
                <UsersIcon class="h-6 w-6 text-emerald-600 dark:text-emerald-400" />
                <span class="text-sm font-medium text-gray-600 dark:text-gray-300">Connected Users</span>
                <p class="text-2xl font-bold text-gray-900 dark:text-white ml-auto">
                  {{ stat.connectedUsers }}
                </p>
              </div>
            </div>
            <!-- Regular Value Display -->
            <p v-else class="text-3xl font-bold text-gray-900 dark:text-white">
              {{ stat.value }}
            </p>
          </div>
          
          <!-- Latency Providers (only for Network card) -->
          <div v-if="stat.latencyProviders" class="mb-4">
            <div class="grid grid-cols-3 gap-2">
              <div 
                v-for="provider in stat.latencyProviders" 
                :key="provider.name"
                class="flex flex-col items-center p-2 bg-gray-50/80 dark:bg-gray-700/50 rounded-lg"
              >
                <!-- Provider Icon -->
                <div class="w-5 h-5 mb-1">
                  <!-- Microsoft Icon -->
                  <svg v-if="provider.icon === 'microsoft'" class="w-5 h-5" viewBox="0 0 24 24">
                    <path fill="#00BCF2" d="M0 0h11.5v11.5H0z"/>
                    <path fill="#00B4FF" d="M12.5 0H24v11.5H12.5z"/>
                    <path fill="#40E0D0" d="M0 12.5h11.5V24H0z"/>
                    <path fill="#FFB900" d="M12.5 12.5H24V24H12.5z"/>
                  </svg>
                  <!-- Google Icon -->
                  <svg v-else-if="provider.icon === 'google'" class="w-5 h-5" viewBox="0 0 24 24">
                    <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
                    <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
                    <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
                    <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
                  </svg>
                  <!-- Cloudflare Icon -->
                  <svg v-else-if="provider.icon === 'cloudflare'" class="w-5 h-5" viewBox="0 0 24 24">
                    <path fill="#F48120" d="M21.69 14.7c.07-.33.1-.69.02-1.07a3.21 3.21 0 0 0-2.95-2.6h-.5l-.19-.02c-.06-.71-.34-1.39-.84-1.9a3.41 3.41 0 0 0-2.41-1c-1.26 0-2.37.69-2.96 1.73a4.8 4.8 0 0 0-3.8-1.9c-2.31 0-4.29 1.62-4.8 3.84C5.06 11.96 4 13.22 4 14.7c0 .11.01.22.02.33H21.67c.01-.11.02-.22.02-.33z"/>
                  </svg>
                </div>
                <!-- Latency -->
                <div class="text-center">
                  <span v-if="!provider.loading" class="text-xs font-medium text-gray-600 dark:text-gray-400">
                    {{ provider.latency.replace('ms', ' ms') }}
                  </span>
                  <div v-else class="w-3 h-3 border border-gray-300 border-t-blue-500 rounded-full animate-spin"></div>
                </div>
              </div>
            </div>
          </div>
          
          <!-- Progress bar at bottom spanning full width (skip VPN Status card) -->
          <div v-if="stat.progress !== undefined && stat.name !== 'VPN Status'">
            <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
              <div
                :class="[
                  'h-2 rounded-full transition-all duration-700',
                  index === 0 ? 'bg-gradient-to-r from-blue-500 to-blue-600' : '',
                  index === 2 ? 'bg-gradient-to-r from-amber-500 to-amber-600' : '',
                  index === 3 ? 'bg-gradient-to-r from-purple-500 to-purple-600' : ''
                ]"
                :style="{ width: `${stat.progress}%` }"
              ></div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
              {{ stat.progressLabel }}
            </p>
          </div>
        </div>
      </div>

      <!-- Real-time Metrics Panel -->
      <div class="mb-8">
        <RealtimeMetricsPanel />
      </div>

      <!-- Real-time Alerts Panel -->
      <div class="mb-8">
        <RealtimeAlertsPanel :metrics="currentMetrics" />
      </div>

      <!-- Enhanced Main Content Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8 mb-8">
        <!-- Active Servers - 2 columns -->
        <div class="lg:col-span-2 bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 overflow-hidden">
          <div class="p-6 border-b border-gray-100 dark:border-gray-700/50">
            <div class="flex items-center justify-between">
              <h3 class="text-xl font-semibold text-gray-900 dark:text-white flex items-center space-x-2">
                <ServerIcon class="h-6 w-6 text-blue-600" />
                <span>Active Servers</span>
              </h3>
              <div class="text-sm text-gray-500 dark:text-gray-400">
                {{ recentServers.length }} of {{ stats[0].value }} total
              </div>
            </div>
          </div>
          
          <div class="p-6">
            <div v-if="recentServers.length === 0" class="text-center py-12">
              <ServerIcon class="mx-auto h-12 w-12 text-gray-400" />
              <h3 class="mt-4 text-sm font-medium text-gray-900 dark:text-white">No active servers</h3>
              <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                Get started by deploying your first VPN server.
              </p>
              <router-link
                to="/servers/add"
                class="mt-4 inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-lg text-white bg-gradient-to-r from-blue-600 to-blue-700 hover:from-blue-700 hover:to-blue-800 transition-all duration-200"
              >
                <PlusIcon class="h-4 w-4 mr-2" />
                Deploy Server
              </router-link>
            </div>
            
            <div v-else class="space-y-4">
              <div
                v-for="server in recentServers"
                :key="server.id"
                class="group flex items-center justify-between p-4 rounded-xl bg-gray-50/80 dark:bg-gray-700/50 hover:bg-white dark:hover:bg-gray-700 transition-all duration-200 border border-transparent hover:border-gray-200 dark:hover:border-gray-600"
              >
                <div class="flex items-center space-x-4">
                  <div class="relative">
                    <div
                      :class="[
                        'h-3 w-3 rounded-full',
                        server.status === 'online' 
                          ? 'bg-emerald-500 shadow-lg shadow-emerald-500/50' 
                          : 'bg-red-500 shadow-lg shadow-red-500/50'
                      ]"
                    ></div>
                    <div
                      v-if="server.status === 'online'"
                      :class="[
                        'absolute inset-0 h-3 w-3 rounded-full animate-ping',
                        'bg-emerald-400 opacity-75'
                      ]"
                    ></div>
                  </div>
                  <div>
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
                      {{ server.name }}
                    </h4>
                    <p class="text-xs text-gray-500 dark:text-gray-400">
                      {{ server.location }}
                    </p>
                  </div>
                </div>
                
                <div class="flex items-center space-x-6">
                  <div class="text-center">
                    <div class="text-lg font-bold text-gray-900 dark:text-white">
                      {{ server.users }}
                    </div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">connected users</div>
                  </div>
                  <div class="text-center">
                    <div class="flex items-center space-x-2">
                      <div class="text-lg font-bold text-gray-900 dark:text-white">
                        {{ server.load }}%
                      </div>
                      <!-- CPU Load Bar -->
                      <div class="w-16 bg-gray-200 dark:bg-gray-600 rounded-full h-2">
                        <div
                          :class="[
                            'h-2 rounded-full transition-all duration-500',
                            server.load > 80 ? 'bg-gradient-to-r from-red-500 to-red-600' : 
                            server.load > 60 ? 'bg-gradient-to-r from-amber-500 to-amber-600' : 
                            'bg-gradient-to-r from-emerald-500 to-emerald-600'
                          ]"
                          :style="{ width: `${Math.min(server.load, 100)}%` }"
                        ></div>
                      </div>
                    </div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">load</div>
                  </div>
                </div>
              </div>
            </div>
            
            <div v-if="recentServers.length > 0" class="mt-6 pt-4 border-t border-gray-100 dark:border-gray-700/50">
              <router-link
                to="/servers"
                class="inline-flex items-center text-sm font-medium text-blue-600 hover:text-blue-700 dark:text-blue-400 dark:hover:text-blue-300 transition-colors"
              >
                View all servers
                <ArrowUpIcon class="ml-1 h-4 w-4 rotate-45" />
              </router-link>
            </div>
          </div>
        </div>

        <!-- Network Activity -->
        <div class="bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 overflow-hidden">
          <div class="p-6 border-b border-gray-100 dark:border-gray-700/50">
            <h3 class="text-xl font-semibold text-gray-900 dark:text-white flex items-center space-x-2">
              <GlobeAltIcon class="h-6 w-6 text-purple-600" />
              <span>Live Activity</span>
            </h3>
          </div>
          
          <div class="p-6">
            <div v-if="networkActivity.length === 0" class="text-center py-8">
              <GlobeAltIcon class="mx-auto h-8 w-8 text-gray-400" />
              <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                No recent activity
              </p>
            </div>
            
            <div v-else class="space-y-4">
              <div
                v-for="activity in networkActivity"
                :key="activity.id"
                class="flex items-start space-x-3"
              >
                <div
                  :class="[
                    'flex-shrink-0 h-8 w-8 rounded-full flex items-center justify-center text-xs font-medium',
                    activity.type === 'connection' ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-200' : '',
                    activity.type === 'disconnection' ? 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200' : '',
                    activity.type === 'alert' ? 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200' : ''
                  ]"
                >
                  <GlobeAltIcon v-if="activity.type === 'connection'" class="h-4 w-4" />
                  <ExclamationTriangleIcon v-else-if="activity.type === 'alert'" class="h-4 w-4" />
                  <XMarkIcon v-else class="h-4 w-4" />
                </div>
                <div class="flex-1 min-w-0">
                  <p class="text-sm font-medium text-gray-900 dark:text-white">
                    {{ activity.message }}
                  </p>
                  <p class="text-xs text-gray-500 dark:text-gray-400">
                    {{ activity.time }}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Enhanced Quick Actions -->
      <div class="mb-8">
        <h3 class="text-2xl font-bold text-gray-900 dark:text-white mb-6">Quick Actions</h3>
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
          <router-link
            to="/servers/add"
            class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative"
          >
            <div class="absolute inset-0 bg-gradient-to-br from-blue-600/10 to-blue-700/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>
            <div class="relative">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-gradient-to-br from-blue-500 to-blue-600 rounded-xl text-white group-hover:scale-110 transition-transform duration-300">
                  <PlusIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-gray-900 dark:text-white">Deploy Server</h4>
                  <p class="text-sm text-gray-600 dark:text-gray-300">Create new VPN server</p>
                </div>
              </div>
            </div>
          </router-link>

          <router-link
            to="/users"
            class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative"
          >
            <div class="absolute inset-0 bg-gradient-to-br from-emerald-600/10 to-emerald-700/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>
            <div class="relative">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-gradient-to-br from-emerald-500 to-emerald-600 rounded-xl text-white group-hover:scale-110 transition-transform duration-300">
                  <UserPlusIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-gray-900 dark:text-white">Add User</h4>
                  <p class="text-sm text-gray-600 dark:text-gray-300">Create user account</p>
                </div>
              </div>
            </div>
          </router-link>

          <router-link
            to="/security"
            class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative"
          >
            <div class="absolute inset-0 bg-gradient-to-br from-amber-600/10 to-amber-700/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>
            <div class="relative">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-gradient-to-br from-amber-500 to-amber-600 rounded-xl text-white group-hover:scale-110 transition-transform duration-300">
                  <ShieldCheckIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-gray-900 dark:text-white">Security Audit</h4>
                  <p class="text-sm text-gray-600 dark:text-gray-300">Review security status</p>
                </div>
              </div>
            </div>
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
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
  SignalIcon,
  ComputerDesktopIcon,
  UsersIcon,
} from '@heroicons/vue/24/outline'

import RealtimeMetricsPanel from '@/components/dashboard/RealtimeMetricsPanel.vue'
import RealtimeAlertsPanel from '@/components/dashboard/RealtimeAlertsPanel.vue'
import { useHybridMetrics } from '@/composables/useHybridMetrics'
import { API_ENDPOINTS, apiRequest, buildApiUrl, getAPIBaseURL } from '@/config/api'
import sslConfigAPI from '@/services/sslConfigApi'

// Initialize hybrid metrics (Gateway WebSocket + Agent Database)
// This provides the best of both data sources:
// - Gateway WebSocket: Real-time system metrics (CPU, Memory, Network) 
// - Agent Database: Aggregated VPN metrics (endpoints, clients, bandwidth)
// - Seamless fallback and intelligent data prioritization
const { 
  metrics: currentMetrics, 
  performanceMetrics,
  vpnMetrics, // Gateway VPN data (for interface info)
  isConnected,
  connect,
  dataSourceInfo, // Hybrid-specific: track data sources
  systemHealth,   // Combined health from both sources
  agentMetrics    // Direct access to agent metrics
} = useHybridMetrics()

// Refresh functionality
const isRefreshing = ref(false)

// Legacy fallback data - now using hybrid metrics for accurate VPN data
const staticVpnData = ref({ connected_peers: 0, total_peers: 0 })

// SSL Health Status
const sslHealth = ref('valid') // valid, expires_warning, expires_soon, invalid, no_certificate

// Reactive stats - connected to real metrics
const stats = ref([
  {
    name: 'Active Servers',
    value: computed(() => {
      // Active Servers = 1 wenn das System läuft (WebSocket connected)
      const systemRunning = currentMetrics.value?.system ? 1 : 0
      return systemRunning.toString()
    }),
    progress: computed(() => {
      // 100% wenn System läuft, 0% wenn offline
      const systemRunning = currentMetrics.value?.system ? 100 : 0
      return systemRunning
    }),
    progressLabel: 'Servers Online',
    change: null,
    changeType: 'increase',
    icon: ServerIcon
  },
  {
    name: 'VPN Status', 
    // Show both VPN Endpoints and Connected Users (using hybrid metrics)
    vpnEndpoints: computed(() => {
      // Prioritize Agent database data for accurate endpoint count
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary?.total_interfaces !== undefined) {
        return agentSummary.total_interfaces
      }
      
      // Fallback to Gateway WebSocket data
      const gatewayVpnInterfaces = vpnMetrics.value?.vpn_interfaces || vpnMetrics.value?.interfaces || []
      return gatewayVpnInterfaces.length
    }),
    connectedUsers: computed(() => {
      // Prioritize Agent database data for accurate peer count
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary?.connected_peers !== undefined) {
        return agentSummary.connected_peers
      }
      
      // Fallback to Gateway/performance metrics
      return performanceMetrics.value?.vpn?.connections || vpnMetrics.value?.connected_peers || 0
    }),
    // VPN breakdown for mini cards (using database API data)
    vpnBreakdown: computed(() => {
      // Use Agent database data first - it has the proper protocol breakdown
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary) {
        const wireguardCount = agentSummary.wireguard_endpoints || 0
        const openvpnCount = agentSummary.openvpn_endpoints || 0
        const total = wireguardCount + openvpnCount
        
        if (total > 0) {
          return {
            total: total,
            wireguard: wireguardCount,
            openvpn: openvpnCount
          }
        }
      }
      
      // Fallback to Gateway data only
      const gatewayVpnInterfaces = vpnMetrics.value?.vpn_interfaces || vpnMetrics.value?.interfaces || []
      if (gatewayVpnInterfaces && Array.isArray(gatewayVpnInterfaces) && gatewayVpnInterfaces.length > 0) {
        return {
          total: gatewayVpnInterfaces.length,
          wireguard: gatewayVpnInterfaces.filter(i => i.name?.startsWith('wg')).length,
          openvpn: gatewayVpnInterfaces.filter(i => i.name?.startsWith('tun')).length
        }
      }
      
      return { total: 0, wireguard: 0, openvpn: 0 }
    }),
    change: null,
    changeType: 'increase',
    icon: UserGroupIcon
  },
  {
    name: 'System Health',
    value: computed(() => {
      // Use hybrid system health that combines Gateway + Agent data
      if (systemHealth.value?.score !== undefined) {
        return `${systemHealth.value.score}%`
      }
      
      // Fallback to basic Gateway metrics if hybrid unavailable
      if (currentMetrics.value?.system) {
        // Calculate health score based on CPU, Memory, and SSL status
        const cpu = currentMetrics.value.system.cpu_usage || 0
        const memory = currentMetrics.value.system.memory_usage || 0
        let healthScore = 100
        
        // Deduct points for high resource usage
        if (cpu > 90) healthScore -= 30
        else if (cpu > 75) healthScore -= 15
        else if (cpu > 60) healthScore -= 5
        
        if (memory > 95) healthScore -= 25
        else if (memory > 85) healthScore -= 10
        else if (memory > 75) healthScore -= 5
        
        // Deduct points for SSL certificate issues
        const sslStatus = sslHealth.value
        if (sslStatus === 'invalid' || sslStatus === 'no_certificate') {
          healthScore -= 25
        } else if (sslStatus === 'expires_soon') {
          healthScore -= 15
        } else if (sslStatus === 'expires_warning') {
          healthScore -= 5
        }
        
        return `${Math.max(0, healthScore)}%`
      }
      return '0%'
    }),
    progress: computed(() => {
      // Use hybrid system health progress
      if (systemHealth.value?.score !== undefined) {
        return systemHealth.value.score
      }
      
      // Fallback to basic Gateway metrics calculation
      if (currentMetrics.value?.system) {
        const cpu = currentMetrics.value.system.cpu_usage || 0
        const memory = currentMetrics.value.system.memory_usage || 0
        let healthScore = 100
        
        if (cpu > 90) healthScore -= 30
        else if (cpu > 75) healthScore -= 15
        else if (cpu > 60) healthScore -= 5
        
        if (memory > 95) healthScore -= 25
        else if (memory > 85) healthScore -= 10
        else if (memory > 75) healthScore -= 5
        
        return Math.max(0, healthScore)
      }
      return 0
    }),
    progressLabel: 'System Status',
    healthDetails: computed(() => {
      if (!currentMetrics.value?.system) {
        return [
          { name: 'CPU Usage', status: 'unknown', value: 'N/A' },
          { name: 'Memory Usage', status: 'unknown', value: 'N/A' },
          { name: 'SSL Certificate', status: 'unknown', value: 'N/A' },
          { name: 'VPN Service', status: 'unknown', value: 'N/A' },
          { name: 'Metrics Flow', status: 'unknown', value: 'N/A' }
        ]
      }
      
      const cpu = currentMetrics.value.system.cpu_usage || 0
      const memory = currentMetrics.value.system.memory_usage || 0
      const sslStatus = sslHealth.value
      
      const details = []
      
      // CPU Health
      details.push({
        name: 'CPU Usage',
        status: cpu <= 60 ? 'good' : cpu <= 75 ? 'warning' : cpu <= 90 ? 'critical' : 'error',
        value: `${cpu.toFixed(1)}%`
      })
      
      // Memory Health  
      details.push({
        name: 'Memory Usage',
        status: memory <= 75 ? 'good' : memory <= 85 ? 'warning' : memory <= 95 ? 'critical' : 'error',
        value: `${memory.toFixed(1)}%`
      })
      
      // SSL Health
      let sslStatusText = 'Valid'
      let sslHealthStatus = 'good'
      if (sslStatus === 'invalid' || sslStatus === 'no_certificate') {
        sslStatusText = 'Invalid'
        sslHealthStatus = 'error'
      } else if (sslStatus === 'expires_soon') {
        sslStatusText = 'Expires Soon'
        sslHealthStatus = 'critical'
      } else if (sslStatus === 'expires_warning') {
        sslStatusText = 'Expires Warning'
        sslHealthStatus = 'warning'
      }
      
      details.push({
        name: 'SSL Certificate',
        status: sslHealthStatus,
        value: sslStatusText
      })
      
      // VPN Service Health (based on active interfaces)
      const agentSummary = agentMetrics.value?.summary?.value
      const connectedAgents = currentMetrics.value.system.connected_agents || 0
      const totalInterfaces = agentSummary?.total_interfaces || 0
      
      let vpnStatus = 'good'
      let vpnValue = 'Active'
      
      if (connectedAgents === 0) {
        vpnStatus = 'critical'
        vpnValue = 'Inactive'
      } else if (totalInterfaces === 0) {
        vpnStatus = 'warning'
        vpnValue = 'Inactive'
      } else {
        vpnStatus = 'good'
        vpnValue = 'Active'
      }
      
      details.push({
        name: 'VPN Service',
        status: vpnStatus,
        value: vpnValue
      })
      
      // Metrics Flow Health
      const vpnAggregated = agentMetrics.value?.aggregatedVpn?.value
      let metricsFlowStatus = 'unknown'
      let metricsFlowValue = 'N/A'
      
      if (vpnAggregated?.metrics_flow) {
        const secondsSince = vpnAggregated.metrics_flow.seconds_since_update
        const isHealthy = vpnAggregated.metrics_flow.healthy
        
        if (isHealthy && secondsSince <= 30) {
          metricsFlowStatus = 'good'
          metricsFlowValue = `${secondsSince}s ago`
        } else {
          metricsFlowStatus = 'error'
          metricsFlowValue = 'Disconnected'
        }
      }
      
      details.push({
        name: 'Metrics Flow',
        status: metricsFlowStatus,
        value: metricsFlowValue
      })
      
      return details
    }),
    change: null,
    changeType: 'increase',
    icon: GlobeAltIcon
  },
  {
    name: 'Network Stats',
    change: null,
    changeType: 'increase',
    icon: GlobeAltIcon,
    splitData: computed(() => {
      if (currentMetrics.value?.network) {
        const formatBytes = (bytes) => {
          if (!bytes) return '0 B'
          if (bytes < 1024) return `${bytes} B`
          if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
          if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
          return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GB`
        }
        return {
          rx: formatBytes(currentMetrics.value.network.bytes_received),
          tx: formatBytes(currentMetrics.value.network.bytes_sent)
        }
      }
      return { rx: '0 B', tx: '0 B' }
    }),
    latencyProviders: [
      { name: 'Microsoft', icon: 'microsoft', latency: '0ms', loading: true },
      { name: 'Google', icon: 'google', latency: '0ms', loading: true },
      { name: 'Cloudflare', icon: 'cloudflare', latency: '0ms', loading: true }
    ]
  }
])

// Latency monitoring - use same-origin for iOS CORS fix (v5.0)
const getLatencyApiUrl = () => {
  return '/api/v1/latency'
}

const updateLatencyData = async () => {
  try {
    const apiUrl = getLatencyApiUrl()
    const response = await fetch(apiUrl)
    if (response.ok) {
      const data = await response.json()
      
      // New API structure: { results: [...], timestamp: ..., status: "success" }
      if (data.status === 'success' && data.results) {
        // Update latency providers in Network card (index 3)
        if (stats.value[3].latencyProviders) {
          stats.value[3].latencyProviders.forEach(provider => {
            // Map provider icon names to provider names from the API
            const providerMap = {
              'microsoft': 'microsoft',
              'google': 'google', 
              'cloudflare': 'cloudflare'
            }
            const providerName = providerMap[provider.icon]
            const result = data.results.find(r => r.provider === providerName)
            
            if (result && result.success) {
              provider.latency = `${Math.round(result.latency_ms)}ms`
              provider.loading = false
            } else {
              provider.latency = result?.error ? 'Timeout' : 'Error'
              provider.loading = false
            }
          })
        }
      } else {
        // Handle no_data status or other errors
        if (stats.value[3].latencyProviders) {
          stats.value[3].latencyProviders.forEach(provider => {
            provider.latency = data.status === 'no_data' ? 'Pending' : 'Error'
            provider.loading = false
          })
        }
      }
    } else {
      console.error('API response not ok:', response.status, response.statusText)
      // Set error state for all providers
      if (stats.value[3].latencyProviders) {
        stats.value[3].latencyProviders.forEach(provider => {
          provider.latency = 'Error'
          provider.loading = false
        })
      }
    }
  } catch (error) {
    console.error('Failed to fetch latency data:', error)
    // Set error state for all providers
    if (stats.value[3].latencyProviders) {
      stats.value[3].latencyProviders.forEach(provider => {
        provider.latency = 'Error'
        provider.loading = false
      })
    }
  }
}

// Refresh all dashboard data
const refreshAllData = async () => {
  if (isRefreshing.value) return
  
  isRefreshing.value = true
  
  try {
    // Refresh latency data
    await updateLatencyData()
    
    // Reset network measurement for fresh calculation
    if (window.previousNetworkMeasurement) {
      delete window.previousNetworkMeasurement
    }
    
    // Trigger a fresh metrics update
    // The useRealtimeMetrics composable will automatically refresh WebSocket data
    
    // Small delay to show the refresh animation
    await new Promise(resolve => setTimeout(resolve, 500))
    
  } catch (error) {
    console.error('Failed to refresh dashboard data:', error)
  } finally {
    isRefreshing.value = false
  }
}

// Start latency monitoring on component mount
onMounted(() => {
  // Initial fetch
  updateLatencyData()
  
  // Update every 60 seconds
  const latencyInterval = setInterval(updateLatencyData, 300000) // 5 minutes to match backend
  
  // Cleanup on unmount
  onUnmounted(() => {
    clearInterval(latencyInterval)
  })
})

// Update stats and server list based on real metrics
watch(currentMetrics, (newMetrics) => {
  if (newMetrics?.system) {
    // Update system health
    const healthScore = calculateHealthScore(newMetrics.system)
    // No need to manually update stats - computed properties handle this automatically
    
    // Update server list with real-time data
    updateServerListFromMetrics(newMetrics)
    
    // Byte formatting function - define at scope accessible to all network metric calculations
    const formatBytes = (bytes) => {
      if (bytes < 1024) return `${bytes} B`
      if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
      if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
      return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GB`
    }
    
    // Update network throughput from real-time delta calculations
    if (newMetrics.system.network?.total_rx_bytes && newMetrics.system.network?.total_tx_bytes) {
      const currentTotalBytes = newMetrics.system.network.total_rx_bytes + newMetrics.system.network.total_tx_bytes
      const currentTime = new Date()
      
      // Store previous measurement for delta calculation
      if (!window.previousNetworkMeasurement) {
        window.previousNetworkMeasurement = {
          totalBytes: currentTotalBytes,
          timestamp: currentTime
        }
        stats.value[3].splitData.rx = formatBytes(newMetrics.system.network.total_rx_bytes)
        stats.value[3].splitData.tx = formatBytes(newMetrics.system.network.total_tx_bytes)
      } else {
        // Calculate delta
        const byteDelta = currentTotalBytes - window.previousNetworkMeasurement.totalBytes
        const timeDelta = (currentTime - window.previousNetworkMeasurement.timestamp) / 1000 // seconds
        
        if (timeDelta > 0 && byteDelta >= 0) {
          const bytesPerSecond = byteDelta / timeDelta
          
          stats.value[3].splitData.rx = formatBytes(newMetrics.system.network.total_rx_bytes)
          stats.value[3].splitData.tx = formatBytes(newMetrics.system.network.total_tx_bytes)
          
          // Store network throughput data for trend calculation in RealtimeMetricsPanel
          window.networkTrendData = {
            currentThroughput: bytesPerSecond,
            previousThroughput: window.lastThroughput
          }
          
          window.lastThroughput = bytesPerSecond
        }
        
        // Update previous measurement
        window.previousNetworkMeasurement = {
          totalBytes: currentTotalBytes,
          timestamp: currentTime
        }
      }
    }
    
    // Connected users are handled by computed properties in stats array
  }
}, { deep: true })

// Update server list with hybrid metrics (Agent + Gateway data)
const updateServerListFromMetrics = (newMetrics: any) => {
  if (recentServers.value.length === 0 || !newMetrics.system) {
    return
  }
  
  // Update existing server with hybrid data (Agent VPN data + Gateway system data)
  const server = recentServers.value.find(s => s.id.includes('privycs-dev') || s.name.includes('privycs-dev'))
  if (server) {
    server.status = 'online' // If we're getting metrics, server is online
    
    // Use Agent data for VPN connections (more accurate)
    const agentSummary = agentMetrics.value?.summary?.value
    server.users = agentSummary?.connected_peers || performanceMetrics.value?.vpn?.connections || 0
    
    // Use Gateway data for system load (real-time)
    server.load = Math.round(newMetrics.system.cpu_usage || 0)
    server.lastSeen = new Date().toISOString()
  }
}

// Calculate system health score
const calculateHealthScore = (systemData: any) => {
  
  let score = 100
  
  // CPU impact
  if (systemData.cpu?.usage > 90) score -= 30
  else if (systemData.cpu?.usage > 75) score -= 15
  else if (systemData.cpu?.usage > 60) score -= 5
  
  // Memory impact
  if (systemData.memory?.used_percent > 95) score -= 25
  else if (systemData.memory?.used_percent > 85) score -= 10
  else if (systemData.memory?.used_percent > 75) score -= 5
  
  // VPN impact
  if (systemData.vpn?.active_connections === 0) score -= 10
  else if (systemData.vpn?.performance?.packet_loss_percent > 5) score -= 15
  else if (systemData.vpn?.performance?.latency_ms > 100) score -= 10
  
  return Math.max(0, Math.min(100, Math.round(score)))
}

// Real-time network activity from metrics
const networkActivity = ref([])


const updateNetworkActivityFallback = () => {
  if (currentMetrics.value?.system) {
    const newActivity = []
    const timestamp = new Date().toLocaleTimeString()
    
    // Add activity based on real metrics
    
    if (currentMetrics.value.system.vpn?.active_connections > 0) {
      newActivity.push({
        id: Date.now(),
        type: 'connection',
        message: `${currentMetrics.value.system.vpn.active_connections} active VPN connections`,
        time: timestamp
      })
    }
    
    if (currentMetrics.value.system.cpu?.usage > 80) {
      newActivity.push({
        id: Date.now() + 1,
        type: 'alert',
        message: `High CPU usage: ${currentMetrics.value.system.cpu.usage.toFixed(1)}%`,
        time: timestamp
      })
    }
    
    if (currentMetrics.value.system.memory?.used_percent > 90) {
      newActivity.push({
        id: Date.now() + 2,
        type: 'alert',
        message: `High memory usage: ${currentMetrics.value.system.memory.used_percent.toFixed(1)}%`,
        time: timestamp
      })
    }
    
    networkActivity.value = newActivity.slice(0, 3) // Keep only last 3
  }
}

// VPN data is now handled by hybrid metrics (Agent DB + Gateway WebSocket)
// No need for separate fallback loading

// Load real dashboard stats
const loadDashboardStats = async () => {
  try {
    const response = await fetch('/api/dashboard/stats')
    if (!response.ok) {
      console.warn('Dashboard stats API not available, using real-time metrics')
      return
    }
    
    const data = await response.json()
    
    // Update stats with real data from API
    if (data.totalServers !== undefined) {
      // Computed properties handle server count automatically
      // Progress computed automatically
    }
    if (data.activeUsers !== undefined) {
      // Computed properties handle user count automatically
      // Progress computed automatically
    }
    if (data.systemUptime) {
      // Parse uptime and update if needed
    }
    if (data.totalTraffic) {
      // Computed properties handle traffic data automatically
    }
    
  } catch (error) {
    console.warn('Failed to load dashboard stats from API, using metrics:', error)
  }
}

// Load real agent data as servers from Gateway
const recentServers = ref([])

// Load SSL health status
const loadSSLHealth = async () => {
  try {
    const certificateStatus = await sslConfigAPI.getCertificateStatus()
    if (certificateStatus) {
      if (!certificateStatus.isValid) {
        sslHealth.value = 'invalid'
      } else if (certificateStatus.daysUntilExpiry <= 7) {
        sslHealth.value = 'expires_soon'
      } else if (certificateStatus.daysUntilExpiry <= 30) {
        sslHealth.value = 'expires_warning'
      } else {
        sslHealth.value = 'valid'
      }
    } else {
      sslHealth.value = 'no_certificate'
    }
  } catch (error) {
    console.warn('SSL health check failed:', error)
    sslHealth.value = 'no_certificate'
  }
}

const loadServersData = async () => {
  try {
    const response = await fetch('/api/agents')
    if (!response.ok) {
      console.warn('Agents API not available')
      return
    }
    
    const data = await response.json()
    
    // Transform agent data to server format using hybrid metrics
    if (Array.isArray(data) && data.length > 0) {
      recentServers.value = data.map((agent: any) => {
        // Use Agent database data for VPN connections when available
        const agentSummary = agentMetrics.value?.summary?.value
        const vpnConnections = agentSummary?.connected_peers || 
                             currentMetrics.value?.vpn?.active_connections || 0
        
        return {
          id: agent.id,
          name: agent.location || agent.id,
          location: agent.location || 'Unknown Location',
          status: agent.authenticated ? 'online' : 'offline',
          users: vpnConnections,
          load: Math.round(currentMetrics.value?.system?.cpu_usage || 0),
          lastSeen: agent.last_heartbeat,
          connectedAt: agent.connected_at
        }
      })
    } else {
      console.warn('No agents returned from Gateway API')
    }
    
  } catch (error) {
    console.warn('Failed to load agents data from API:', error)
    // Only fallback if no servers were already loaded from API
    if (recentServers.value.length === 0 && currentMetrics.value?.system) {
      // Use hybrid metrics for fallback server data
      const agentSummary = agentMetrics.value?.summary?.value
      const vpnConnections = agentSummary?.connected_peers || 
                           performanceMetrics.value?.vpn?.connections || 0
      
      recentServers.value = [{
        id: 'privycs-dev',
        name: 'privycs-dev',  
        location: 'Development Server',
        status: 'online',
        users: vpnConnections,
        load: Math.round(currentMetrics.value.system.cpu_usage || 0),
        lastSeen: new Date().toISOString()
      }]
    }
  }
}

onMounted(() => {
  // Auto-connect to hybrid metrics (Gateway WebSocket + Agent Database)
  if (!isConnected.value) {
    connect()
  }
  
  // Load real data from API Gateway
  loadDashboardStats()
  loadServersData()
  
  // Load SSL health status
  loadSSLHealth()
  
  // Update server list every 30 seconds with hybrid data
  setInterval(() => {
    if (currentMetrics.value?.system) {
      updateServerListFromMetrics(currentMetrics.value)
    }
  }, 30000)
  
  // Initialize network activity with system data
  updateNetworkActivityFallback()
  setInterval(updateNetworkActivityFallback, 30000)
  
})
</script>

<style scoped>
/* Custom animations and effects */
@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.stat-card {
  animation: fadeIn 0.6s ease-out;
}

/* Glassmorphism effects */
.backdrop-blur-sm {
  backdrop-filter: blur(8px);
}

/* Custom gradient borders */
.border-gradient {
  background: linear-gradient(135deg, rgba(255,255,255,0.2), rgba(255,255,255,0.05));
  border: 1px solid rgba(255,255,255,0.1);
}

/* Progress bar animations */
.progress-bar {
  transition: width 0.7s cubic-bezier(0.4, 0, 0.2, 1);
}
</style>