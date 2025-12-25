<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-secondary-600 rounded-lg flex items-center justify-center">
                <ServerIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Site Management
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage your VPN sites and their configurations
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <button
              v-for="tab in siteTabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              :class="[
                activeTab === tab.id
                  ? 'text-secondary-600 dark:text-secondary-400 font-semibold'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === tab.id && 'bg-secondary-50 dark:bg-secondary-900/20'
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
      <!-- Overview Tab -->
      <div v-if="activeTab === 'overview'">
      <!-- Enhanced Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-1">
        <div
          @click="activeTab = 'health'"
          class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer"
        >
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-info-500 to-info-600 text-white">
                <ServerIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Site
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Health
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ healthyServers }}/{{ servers.length }}
              </p>
            </div>
          </div>
          <!-- Health Status Breakdown -->
          <div v-if="servers.length > 0" class="grid grid-cols-2 gap-1 mt-1">
            <!-- Healthy -->
            <div class="flex items-center space-x-2 p-2 bg-success-50 dark:bg-success-900/20 rounded-lg">
              <div class="w-2 h-2 bg-success-500 rounded-full"></div>
              <div class="flex-1 min-w-0">
                <p class="text-xs font-medium text-success-700 dark:text-success-300">Healthy</p>
                <p class="text-sm font-bold text-success-900 dark:text-success-100">{{ healthyServers }}</p>
              </div>
            </div>
            <!-- Degraded/Unhealthy -->
            <div class="flex items-center space-x-2 p-2 bg-warning-50 dark:bg-warning-900/20 rounded-lg">
              <div class="w-2 h-2 bg-warning-500 rounded-full"></div>
              <div class="flex-1 min-w-0">
                <p class="text-xs font-medium text-warning-700 dark:text-warning-300">Degraded</p>
                <p class="text-sm font-bold text-warning-900 dark:text-warning-100">{{ degradedServers }}</p>
              </div>
            </div>
          </div>
          <!-- Key Metrics Row: Latency, CPU, Memory -->
          <div v-if="healthRankingData.length > 0" class="flex items-center justify-between mt-2 pt-2 border-t border-gray-200 dark:border-gray-700">
            <!-- Latency -->
            <div class="flex items-center space-x-1.5" :title="'Average gateway latency across all agents'">
              <BoltIcon class="h-4 w-4 text-success-500" />
              <span class="text-sm font-semibold text-gray-900 dark:text-white tabular-nums">
                {{ healthMetricsAvg.latency !== null ? healthMetricsAvg.latency.toFixed(1) + 'ms' : '--' }}
              </span>
            </div>
            <!-- CPU -->
            <div class="flex items-center space-x-1.5" :title="'Average CPU usage across all agents'">
              <CpuChipIcon class="h-4 w-4 text-info-500" />
              <span class="text-sm font-semibold text-gray-900 dark:text-white tabular-nums">
                {{ healthMetricsAvg.cpu !== null ? healthMetricsAvg.cpu.toFixed(0) + '%' : '--' }}
              </span>
            </div>
            <!-- Memory -->
            <div class="flex items-center space-x-1.5" :title="'Average memory usage across all agents'">
              <CircleStackIcon class="h-4 w-4 text-secondary-500" />
              <span class="text-sm font-semibold text-gray-900 dark:text-white tabular-nums">
                {{ healthMetricsAvg.memory !== null ? healthMetricsAvg.memory.toFixed(0) + '%' : '--' }}
              </span>
            </div>
          </div>
        </div>
        <!-- VPN Endpoints Card -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-secondary-500 to-secondary-600 text-white">
                <SignalIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  VPN
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Endpoints
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                <span v-if="agentLoading && !hasAgentData" class="text-gray-400">...</span>
                <span v-else-if="agentError" class="text-error-500">!</span>
                <span v-else>{{ vpnEndpoints }}</span>
              </p>
            </div>
          </div>
          <!-- WireGuard/OpenVPN breakdown -->
          <div v-if="vpnBreakdown.total > 0 && !agentLoading" class="grid grid-cols-2 gap-1 mt-1">
            <!-- WireGuard -->
            <div class="flex items-center space-x-2 p-2 bg-info-50 dark:bg-info-900/20 rounded-lg">
              <div class="w-2 h-2 bg-info-500 rounded-full"></div>
              <div class="flex-1 min-w-0">
                <p class="text-xs font-medium text-info-700 dark:text-info-300">WireGuard</p>
                <p class="text-sm font-bold text-info-900 dark:text-info-100">{{ vpnBreakdown.wireguard }}</p>
              </div>
            </div>
            <!-- OpenVPN -->
            <div class="flex items-center space-x-2 p-2 bg-success-50 dark:bg-success-900/20 rounded-lg">
              <div class="w-2 h-2 bg-success-500 rounded-full"></div>
              <div class="flex-1 min-w-0">
                <p class="text-xs font-medium text-success-700 dark:text-success-300">OpenVPN</p>
                <p class="text-sm font-bold text-success-900 dark:text-success-100">{{ vpnBreakdown.openvpn }}</p>
              </div>
            </div>
          </div>
          <!-- Users | Exit Points Stats Row -->
          <div class="flex items-center justify-between group/tooltip relative mt-2 pt-2 border-t border-gray-200 dark:border-gray-700">
            <!-- Users Section: connected/total -->
            <div class="flex items-center space-x-2">
              <UsersIcon class="h-5 w-5 text-success-600 dark:text-success-400" />
              <span class="text-lg font-bold text-gray-900 dark:text-white">
                {{ vpnProviderStats.users }}<span class="text-gray-400 dark:text-gray-500">/{{ vpnProviderStats.totalUsers }}</span>
              </span>
            </div>

            <!-- Exit Points Section: connected/healthy/total -->
            <div class="flex items-center space-x-2">
              <GlobeAltIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
              <span class="text-lg font-bold text-gray-900 dark:text-white">
                {{ vpnProviderStats.connected }}/<span class="text-success-600 dark:text-success-400">{{ vpnProviderStats.healthy }}</span><span class="text-gray-400 dark:text-gray-500">/{{ vpnProviderStats.total }}</span>
              </span>
              <QuestionMarkCircleIcon class="h-4 w-4 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 cursor-help" />
            </div>

            <!-- Hover Tooltip with Absolute Positioning -->
            <div class="absolute right-0 top-full mt-2 w-64 p-3 bg-gray-900 text-white text-xs rounded-lg shadow-2xl opacity-0 invisible group-hover/tooltip:opacity-100 group-hover/tooltip:visible transition-all duration-200 pointer-events-none" style="z-index: 99999;">
              <div class="space-y-1">
                <div class="flex justify-between">
                  <span class="text-gray-300">Users connected:</span>
                  <span class="font-semibold">{{ vpnProviderStats.users }}</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-gray-300">Users total:</span>
                  <span class="font-semibold text-gray-400">{{ vpnProviderStats.totalUsers }}</span>
                </div>
                <div class="border-t border-gray-700 my-1"></div>
                <div class="flex justify-between">
                  <span class="text-gray-300">Exit Points connected:</span>
                  <span class="font-semibold">{{ vpnProviderStats.connected }}</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-gray-300">Exit Points healthy:</span>
                  <span class="font-semibold text-success-400">{{ vpnProviderStats.healthy }}</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-gray-300">Exit Points total:</span>
                  <span class="font-semibold text-gray-400">{{ vpnProviderStats.total }}</span>
                </div>
              </div>
              <!-- Tooltip Arrow -->
              <div class="absolute -top-1 right-4 w-2 h-2 bg-gray-900 transform rotate-45"></div>
            </div>
          </div>
        </div>
        <!-- Connected Clients Card with Chart -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-success-500 to-success-600 text-white">
                <UsersIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Connected
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Clients
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ connectedClients }}
              </p>
            </div>
          </div>
          <!-- Connected Clients Chart -->
          <div class="mt-1">
            <ConnectedClientsChart
              :connected-clients="connectedClients"
              :is-dark="isDarkMode"
              :auto-refresh="true"
              :refresh-interval="5000"
            />
          </div>
        </div>
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-warning-500 to-warning-600 text-white">
                <ChartBarIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Bandwidth
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Usage
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ combinedBandwidth }}
              </p>
            </div>
          </div>
          <!-- Chart -->
          <div class="mt-1">
            <BandwidthEChart
            :upload-bytes="bandwidthData.uploadBytes"
            :download-bytes="bandwidthData.downloadBytes"
            :max-bandwidth="bandwidthData.maxBandwidth"
            :is-dark="isDarkMode"
            :auto-refresh="true"
            :refresh-interval="5000"
            :data-limit="60"
          />
          </div>
        </div>
      </div>

      <!-- Enhanced Quick Actions -->
      <div class="mb-1">
        <h3 class="text-2xl font-bold text-gray-900 dark:text-white mb-6">Quick Actions</h3>
        <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
          <router-link
            to="/sites/add"
            class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative"
          >
            <!-- Animated background gradient -->
            <div class="absolute inset-0 bg-gradient-to-br from-info-500/10 to-secondary-600/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>

            <div class="relative z-10">
              <div class="flex items-center space-x-4 mb-4">
                <div class="p-3 bg-info-100 dark:bg-info-900/30 rounded-xl group-hover:bg-info-200 dark:group-hover:bg-info-800/40 transition-colors">
                  <PlusIcon class="h-6 w-6 text-info-600 dark:text-info-400" />
                </div>
                <div>
                  <h4 class="font-semibold text-gray-900 dark:text-white group-hover:text-info-600 dark:group-hover:text-info-400 transition-colors">
                    Deploy New Site
                  </h4>
                  <p class="text-sm text-gray-600 dark:text-gray-400">
                    Add a new VPN site
                  </p>
                </div>
              </div>
            </div>
          </router-link>

          <button class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative">
            <div class="absolute inset-0 bg-gradient-to-br from-secondary-500/10 to-secondary-600/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>

            <div class="relative z-10">
              <div class="flex items-center space-x-4 mb-4">
                <div class="p-3 bg-secondary-100 dark:bg-secondary-900/30 rounded-xl group-hover:bg-secondary-200 dark:group-hover:bg-secondary-800/40 transition-colors">
                  <Cog6ToothIcon class="h-6 w-6 text-secondary-600 dark:text-secondary-400" />
                </div>
                <div>
                  <h4 class="font-semibold text-gray-900 dark:text-white group-hover:text-secondary-600 dark:group-hover:text-secondary-400 transition-colors">
                    Site Settings
                  </h4>
                  <p class="text-sm text-gray-600 dark:text-gray-400">
                    Configure sites
                  </p>
                </div>
              </div>
            </div>
          </button>

          <button class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative">
            <div class="absolute inset-0 bg-gradient-to-br from-success-500/10 to-success-600/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>

            <div class="relative z-10">
              <div class="flex items-center space-x-4 mb-4">
                <div class="p-3 bg-success-100 dark:bg-success-900/30 rounded-xl group-hover:bg-success-200 dark:group-hover:bg-success-800/40 transition-colors">
                  <ChartBarIcon class="h-6 w-6 text-success-600 dark:text-success-400" />
                </div>
                <div>
                  <h4 class="font-semibold text-gray-900 dark:text-white group-hover:text-success-600 dark:group-hover:text-success-400 transition-colors">
                    View Analytics
                  </h4>
                  <p class="text-sm text-gray-600 dark:text-gray-400">
                    Performance metrics
                  </p>
                </div>
              </div>
            </div>
          </button>

          <button class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer overflow-hidden relative">
            <div class="absolute inset-0 bg-gradient-to-br from-warning-500/10 to-warning-600/10 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>

            <div class="relative z-10">
              <div class="flex items-center space-x-4 mb-4">
                <div class="p-3 bg-warning-100 dark:bg-warning-900/30 rounded-xl group-hover:bg-warning-200 dark:group-hover:bg-warning-800/40 transition-colors">
                  <DocumentIcon class="h-6 w-6 text-warning-600 dark:text-warning-400" />
                </div>
                <div>
                  <h4 class="font-semibold text-gray-900 dark:text-white group-hover:text-warning-600 dark:group-hover:text-warning-400 transition-colors">
                    Export Logs
                  </h4>
                  <p class="text-sm text-gray-600 dark:text-gray-400">
                    Download server logs
                  </p>
                </div>
              </div>
            </div>
          </button>
        </div>
      </div>

      <!-- Active Agents/Servers List -->
      <div class="mb-1">
        <h3 class="text-2xl font-bold text-gray-900 dark:text-white mb-6">Active Sites</h3>
        <div class="bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6">
          <div v-if="servers.length === 0" class="text-center py-12">
            <ServerIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900 dark:text-white">No active agents</h3>
            <p class="mt-2 text-gray-500 dark:text-gray-400">Start by deploying your first VPN site agent.</p>
            <router-link
              to="/sites/add"
              class="mt-6 inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-info-600 hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500 transition-colors"
            >
              <PlusIcon class="-ml-1 mr-2 h-5 w-5" />
              Deploy Site
            </router-link>
          </div>

          <div v-else class="space-y-4">
            <div
              v-for="server in servers"
              :key="server.id"
              @click="navigateToServer(server.id)"
              class="group p-4 bg-gray-50/50 dark:bg-gray-700/30 rounded-xl border border-gray-200/50 dark:border-gray-600/30 hover:shadow-lg hover:bg-white dark:hover:bg-gray-700/50 transition-all duration-200 cursor-pointer"
            >
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <!-- Agent Status Indicator -->
                  <div class="relative">
                    <div
                      :class="[
                        'w-4 h-4 rounded-full border-2 border-white dark:border-gray-800',
                        server.status === 'online' ? 'bg-success-500' : 'bg-error-500'
                      ]"
                    ></div>
                    <div
                      v-if="server.status === 'online'"
                      class="absolute inset-0 w-4 h-4 rounded-full bg-success-500 animate-ping opacity-75"
                    ></div>
                  </div>

                  <!-- Agent Info -->
                  <div class="flex-1">
                    <div class="flex items-center space-x-3">
                      <!-- System Agent Icon (ServerIcon) or Remote Agent Icon (GlobeAltIcon) -->
                      <component
                        :is="server.is_system_agent ? ServerIcon : GlobeAltIcon"
                        :class="[
                          'h-5 w-5',
                          server.is_system_agent
                            ? 'text-secondary-600 dark:text-secondary-400'
                            : 'text-info-600 dark:text-info-400'
                        ]"
                      />
                      <h4 class="text-lg font-semibold text-gray-900 dark:text-white">
                        {{ server.name }}
                      </h4>
                      <!-- System Agent "Local" Badge -->
                      <span
                        v-if="server.is_system_agent"
                        class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-secondary-100 text-secondary-800 dark:bg-secondary-900 dark:text-secondary-200"
                      >
                        Local
                      </span>
                      <!-- Online/Offline Status Badge -->
                      <span
                        :class="[
                          'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                          server.status === 'online'
                            ? 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200'
                            : 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
                        ]"
                      >
                        {{ server.status }}
                      </span>
                    </div>
                    <p class="text-sm text-gray-600 dark:text-gray-400 mt-1">
                      Location: {{ server.location }}
                    </p>
                    <!-- Health Status -->
                    <div v-if="server.health" class="flex items-center space-x-2 mt-2">
                      <div class="flex items-center space-x-1">
                        <div
                          :class="[
                            'w-2 h-2 rounded-full',
                            server.health.health_percentage === 100 ? 'bg-success-500' :
                            server.health.health_percentage >= 80 ? 'bg-warning-500' : 'bg-error-500'
                          ]"
                        ></div>
                        <span class="text-xs font-medium text-gray-700 dark:text-gray-300">
                          {{ server.health.healthy_services }}/{{ server.health.total_services }} services
                        </span>
                      </div>
                      <span class="text-xs text-gray-500 dark:text-gray-400">
                        ({{ Math.round(server.health.health_percentage) }}%)
                      </span>
                      <span v-if="server.version || server.build_number" class="text-xs text-gray-500 dark:text-gray-400">
                        <template v-if="server.version && server.build_number">
                          v{{ server.version }} (Build #{{ server.build_number }})
                        </template>
                        <template v-else-if="server.version">
                          v{{ server.version }}
                        </template>
                        <template v-else>
                          Build: {{ server.build_number }}
                        </template>
                      </span>
                    </div>
                  </div>
                </div>

                <!-- Agent Metrics -->
                <div class="flex items-center space-x-6">
                  <!-- Connected Clients -->
                  <div class="text-center">
                    <div class="text-2xl font-bold text-gray-900 dark:text-white">
                      {{ connectedClients }}
                    </div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">
                      Clients
                    </div>
                  </div>

                  <!-- VPN Interfaces -->
                  <div class="text-center">
                    <div class="text-2xl font-bold text-gray-900 dark:text-white">
                      {{ vpnEndpoints }}
                    </div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">
                      Interfaces
                    </div>
                  </div>

                  <!-- Bandwidth -->
                  <div class="text-center">
                    <div class="text-lg font-bold text-gray-900 dark:text-white">
                      {{ totalBandwidth }}
                    </div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">
                      Bandwidth
                    </div>
                  </div>

                  <!-- Action Buttons -->
                  <div class="flex space-x-2">
                    <button
                      @click="openConfigModal(server.id)"
                      class="p-2 text-gray-400 hover:text-info-600 dark:hover:text-info-400 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-600 transition-colors"
                      title="Configure Agent"
                    >
                      <Cog6ToothIcon class="h-5 w-5" />
                    </button>
                    <button class="p-2 text-gray-400 hover:text-success-600 dark:hover:text-success-400 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-600 transition-colors">
                      <ChartBarIcon class="h-5 w-5" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      </div>

      <!-- Health Tab -->
      <div v-if="activeTab === 'health'">
        <SiteHealth />
      </div>
    </div>

    <!-- Agent Configuration Modal -->
    <AgentConfigModal
      :is-open="isConfigModalOpen"
      :agent-id="selectedAgentId"
      @close="closeConfigModal"
      @config-updated="handleConfigUpdated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  ServerIcon,
  GlobeAltIcon,
  ChartBarIcon,
  PlusIcon,
  Cog6ToothIcon,
  DocumentIcon,
  SignalIcon,
  HeartIcon,
  UsersIcon,
  QuestionMarkCircleIcon,
  BoltIcon,
  CpuChipIcon,
  CircleStackIcon
} from '@heroicons/vue/24/outline'
import { useAgentMetrics } from '@/composables/useAgentMetrics'
import { useRealtimeMetrics } from '@/composables/useRealtimeMetrics'
import { apiRequest } from '@/config/api.js'
import ConnectedClientsChart from '@/components/charts/ConnectedClientsChart.vue'

const router = useRouter()
import BandwidthEChart from '@/components/charts/BandwidthEChart.vue'
import AgentConfigModal from '@/components/agent/AgentConfigModal.vue'
import SiteHealth from './servers/SiteHealth.vue'

// Tab management
const activeTab = ref('overview')

const siteTabs = computed(() => [
  { id: 'overview', name: 'Overview', icon: ServerIcon },
  { id: 'health', name: 'Health', icon: HeartIcon }
])

// Agent configuration modal state
const isConfigModalOpen = ref(false)
const selectedAgentId = ref('')

const openConfigModal = (agentId: string) => {
  selectedAgentId.value = agentId
  isConfigModalOpen.value = true
}

const closeConfigModal = () => {
  isConfigModalOpen.value = false
  selectedAgentId.value = ''
}

const handleConfigUpdated = () => {
  // Reload servers data after configuration update
  loadServersData()
}

const navigateToServer = (serverId: string) => {
  router.push(`/sites/${serverId}`)
}

// Initialize agent metrics from database for VPN data
const {
  summary: agentSummary,
  aggregatedVpn,
  isLoading: agentLoading,
  error: agentError,
  hasData: hasAgentData
} = useAgentMetrics({
  autoRefresh: true,
  refreshInterval: 5000,
  enableAgentSummary: true,
  enableVpnAggregated: true,
  enableAgentStatus: false
})

// Keep Gateway system metrics on WebSocket for potential future use
const {
  performanceMetrics,
  isConnected: gatewayConnected,
  connect: connectGateway
} = useRealtimeMetrics()

// Real server data from API
const servers = ref([])

// Health ranking data from API
const healthRankingData = ref([])
const healthRankingLoading = ref(false)

// Load real server data from API
const loadServersData = async () => {
  try {
    const data = await apiRequest('/api/servers')
    servers.value = data.map((server: any) => ({
      id: server.id,
      name: server.id, // Use id as name since name field doesn't exist
      location: server.location,
      status: server.authenticated ? 'online' : 'offline',
      clients: 0, // Will be loaded from VPN metrics
      health: server.health || null, // Add health status from API
      is_system_agent: server.is_system_agent || false, // System Agent indicator
      deployment_mode: server.deployment_mode || '', // Deployment mode (local, hybrid, remote)
      hostname: server.hostname || '', // Server hostname
      version: server.version || '', // Agent version
      build_number: server.build_number || '' // Agent build number
    }))


  } catch (error) {
    console.error('Failed to load servers data:', error)
    // Keep empty arrays if API fails - no fake data fallback
  }
}

// VPN Endpoints computed properties (using agentSummary - accurate counts from agent metrics)
const vpnEndpoints = computed(() => {
  // Keep previous value during loading to prevent flickering
  if (!hasAgentData.value && !agentSummary.value) return 0
  return agentSummary.value?.total_interfaces || 0
})

const connectedClients = computed(() => {
  // Keep previous value during loading to prevent flickering
  if (!hasAgentData.value && !agentSummary.value) return 0
  return agentSummary.value?.connected_peers || 0
})

const vpnBreakdown = computed(() => {
  // Keep previous value during loading to prevent flickering
  if (!hasAgentData.value && !agentSummary.value) {
    return { total: 0, wireguard: 0, openvpn: 0 }
  }

  // Use actual interface breakdown from agent summary
  const wireguardCount = agentSummary.value?.wireguard_endpoints || 0
  const openvpnCount = agentSummary.value?.openvpn_endpoints || 0

  return {
    total: wireguardCount + openvpnCount,
    wireguard: wireguardCount,
    openvpn: openvpnCount
  }
})

// VPN Provider Peers Statistics (overlay exit points) - same as Dashboard
const vpnProviderStats = computed(() => {
  // VPN Provider Peers (from overlay provider interfaces)
  const vpnProviderConnected = agentSummary.value?.vpn_provider_peers_connected || 0
  const vpnProviderHealthy = agentSummary.value?.vpn_provider_peers_healthy || 0
  const vpnProviderTotal = agentSummary.value?.vpn_provider_peers_total || 0

  // User peers (from overlay client interfaces)
  const connectedUsers = agentSummary.value?.connected_users || 0
  const totalUsers = agentSummary.value?.total_users || 0

  return {
    users: connectedUsers,
    totalUsers: totalUsers,
    connected: vpnProviderConnected,
    healthy: vpnProviderHealthy,
    total: vpnProviderTotal
  }
})

// Health breakdown computed properties
const healthyServers = computed(() => {
  return servers.value.filter(server =>
    server.health && server.health.health_percentage === 100
  ).length
})

const degradedServers = computed(() => {
  return servers.value.filter(server =>
    server.health && server.health.health_percentage < 100
  ).length
})

// Health metrics averages from health ranking data
const healthMetricsAvg = computed(() => {
  if (!healthRankingData.value || healthRankingData.value.length === 0) {
    return { latency: null, cpu: null, memory: null }
  }

  const data = healthRankingData.value
  const validLatency = data.filter(a => a.latency_ms !== null && a.latency_ms !== undefined)
  const validCpu = data.filter(a => a.cpu_usage_percent !== null && a.cpu_usage_percent !== undefined)
  const validMemory = data.filter(a => a.memory_usage_percent !== null && a.memory_usage_percent !== undefined)

  return {
    latency: validLatency.length > 0
      ? validLatency.reduce((sum, a) => sum + a.latency_ms, 0) / validLatency.length
      : null,
    cpu: validCpu.length > 0
      ? validCpu.reduce((sum, a) => sum + a.cpu_usage_percent, 0) / validCpu.length
      : null,
    memory: validMemory.length > 0
      ? validMemory.reduce((sum, a) => sum + a.memory_usage_percent, 0) / validMemory.length
      : null
  }
})

// Load health ranking data
const loadHealthRankingData = async () => {
  try {
    healthRankingLoading.value = true
    const response = await apiRequest('/api/v1/sites/health/ranking/all')
    healthRankingData.value = response?.agents || []
  } catch (error) {
    console.error('Failed to load health ranking data:', error)
    healthRankingData.value = []
  } finally {
    healthRankingLoading.value = false
  }
}

// Format bandwidth using same function as chart
const formatBandwidth = (bytes) => {
  if (bytes === 0) return '0 B/s'

  const units = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const factor = 1024
  let size = Math.abs(bytes)
  let unitIndex = 0

  while (size >= factor && unitIndex < units.length - 1) {
    size /= factor
    unitIndex++
  }

  const formatted = size.toFixed(size < 10 ? 1 : 0)
  return `${bytes < 0 ? '-' : ''}${formatted} ${units[unitIndex]}`
}

// Total bandwidth computed from same real-time data as chart and main bandwidth card
const totalBandwidth = computed(() => {
  const uploadBytes = bandwidthState.value.uploadBytes
  const downloadBytes = bandwidthState.value.downloadBytes
  const totalBandwidth = uploadBytes + downloadBytes

  return formatBandwidth(totalBandwidth)
})

// Combined RX+TX bandwidth for bandwidth card (using same real-time data and formatting as chart)
const combinedBandwidth = computed(() => {
  const uploadBytes = bandwidthState.value.uploadBytes
  const downloadBytes = bandwidthState.value.downloadBytes
  const totalBandwidth = uploadBytes + downloadBytes


  return formatBandwidth(totalBandwidth)
})

// Dark mode detection
const isDarkMode = computed(() => {
  return document.documentElement.classList.contains('dark')
})

// Bandwidth data state
const bandwidthState = ref({
  uploadBytes: 0,
  downloadBytes: 0,
  lastUpdate: null,
  isLoading: false,
  error: null
})

// Fetch latest bandwidth data from same API as chart
const fetchLatestBandwidthData = async () => {
  try {
    bandwidthState.value.isLoading = true
    bandwidthState.value.error = null

    const result = await apiRequest('/api/v1/agents/bandwidth/history?limit=1')
    if (result.data && result.data.length > 0) {
      const latestData = result.data[0]
      bandwidthState.value.uploadBytes = latestData.tx_bytes_per_sec || 0
      bandwidthState.value.downloadBytes = latestData.rx_bytes_per_sec || 0
      bandwidthState.value.lastUpdate = new Date(latestData.timestamp)
    }
  } catch (error) {
    console.error('Failed to fetch bandwidth data:', error)
    bandwidthState.value.error = error.message
  } finally {
    bandwidthState.value.isLoading = false
  }
}

// Bandwidth data for dual-ring chart
const bandwidthData = computed(() => {
  const uploadBytes = bandwidthState.value.uploadBytes
  const downloadBytes = bandwidthState.value.downloadBytes

  // Dynamic max bandwidth based on actual usage (minimum 10 KB/s)
  const totalUsage = uploadBytes + downloadBytes
  const dynamicMax = Math.max(totalUsage * 3, 10 * 1024) // 10 KB/s minimum

  return {
    uploadBytes,
    downloadBytes,
    maxBandwidth: dynamicMax
  }
})

// Auto-refresh bandwidth data every 5 seconds
let bandwidthInterval = null
const startBandwidthRefresh = () => {
  fetchLatestBandwidthData() // Initial fetch
  bandwidthInterval = setInterval(fetchLatestBandwidthData, 5000)
}

const stopBandwidthRefresh = () => {
  if (bandwidthInterval) {
    clearInterval(bandwidthInterval)
    bandwidthInterval = null
  }
}

onMounted(() => {
  loadServersData()
  loadHealthRankingData() // Load health ranking for metrics summary
  startBandwidthRefresh() // Start fetching same API as chart
  // Note: useAgentMetrics automatically starts fetching data on mount
})

onUnmounted(() => {
  stopBandwidthRefresh()
})
</script>
