<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <ServerIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Site Management
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage your VPN sites and their configurations
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <!-- Bulk Binary Update -->
            <button
              v-if="hasOutdatedAgents"
              @click="triggerBulkUpdate"
              class="inline-flex items-center space-x-1.5 px-3 py-1.5 text-xs font-medium rounded-lg bg-primary-600 text-white hover:bg-primary-700 transition-colors"
            >
              <ArrowPathIcon class="w-3.5 h-3.5" />
              <span>Update All Agents</span>
            </button>
            <!-- Mass Delete Indicator -->
            <MassDeleteIndicator />
            <div class="flex items-center space-x-2 text-sm text-text-tertiary">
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
                  ? 'text-primary-600 dark:text-primary-400 font-semibold'
                  : 'text-text-tertiary hover:text-text-secondary',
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
      <!-- Overview Tab -->
      <div v-if="activeTab === 'overview'">
      <!-- Enhanced Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-1">
        <div
          @click="activeTab = 'health'"
          class="card p-4 hover:shadow-md transition-all cursor-pointer"
        >
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-primary-600 text-white">
                <ServerIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-text-secondary leading-tight">
                  Site
                </p>
                <p class="text-sm font-medium text-text-secondary leading-tight">
                  Health
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-text">
                {{ healthyServers }}/{{ servers.length }}
              </p>
            </div>
          </div>
          <!-- Health Status Breakdown -->
          <div v-if="servers.length > 0" class="grid grid-cols-3 gap-2 mt-2">
            <div class="flex items-center space-x-1.5 p-1.5 subcard rounded-lg bg-primary-50 dark:bg-primary-900/20">
              <div class="w-2 h-2 bg-success-500 rounded-full flex-shrink-0"></div>
              <div class="min-w-0">
                <p class="text-[10px] font-medium text-success-700 dark:text-success-300 truncate">Healthy</p>
                <p class="text-sm font-bold text-success-900 dark:text-success-100">{{ healthyServers }}</p>
              </div>
            </div>
            <div class="flex items-center space-x-1.5 p-1.5 subcard rounded-lg bg-primary-50 dark:bg-primary-900/20">
              <div class="w-2 h-2 bg-warning-500 rounded-full flex-shrink-0"></div>
              <div class="min-w-0">
                <p class="text-[10px] font-medium text-warning-700 dark:text-warning-300 truncate">Degraded</p>
                <p class="text-sm font-bold text-warning-900 dark:text-warning-100">{{ degradedServers }}</p>
              </div>
            </div>
            <div class="flex items-center space-x-1.5 p-1.5 subcard rounded-lg bg-primary-50 dark:bg-primary-900/20">
              <div class="w-2 h-2 bg-info-500 rounded-full flex-shrink-0"></div>
              <div class="min-w-0">
                <p class="text-[10px] font-medium text-info-700 dark:text-info-300 truncate">Connected</p>
                <p class="text-sm font-bold text-info-900 dark:text-info-100">{{ connectedServers }}</p>
              </div>
            </div>
          </div>
          <!-- Latency Mini Chart (average + per-agent lines) -->
          <div v-if="sitesLatencyHistory.length > 0" class="mt-2">
            <SitesLatencyMiniChart :data="sitesLatencyHistory" :agentSeries="sitesAgentSeries" height="40px" />
          </div>
          <!-- Key Metrics Row: Latency, CPU, Memory -->
          <div v-if="healthRankingData.length > 0" class="flex items-center justify-between mt-2 pt-2 border-t border-border">
            <!-- Latency -->
            <div class="flex items-center space-x-1.5" :title="'Average gateway latency across all agents'">
              <BoltIcon class="h-4 w-4 text-success-500" />
              <span class="text-sm font-semibold text-text tabular-nums">
                {{ healthMetricsAvg.latency !== null ? healthMetricsAvg.latency.toFixed(1) + 'ms' : '--' }}
              </span>
            </div>
            <!-- CPU -->
            <div class="flex items-center space-x-1.5" :title="'Average CPU usage across all agents'">
              <CpuChipIcon class="h-4 w-4 text-info-500" />
              <span class="text-sm font-semibold text-text tabular-nums">
                {{ healthMetricsAvg.cpu !== null ? healthMetricsAvg.cpu.toFixed(0) + '%' : '--' }}
              </span>
            </div>
            <!-- Memory -->
            <div class="flex items-center space-x-1.5" :title="'Average memory usage across all agents'">
              <CircleStackIcon class="h-4 w-4 text-secondary-500" />
              <span class="text-sm font-semibold text-text tabular-nums">
                {{ healthMetricsAvg.memory !== null ? healthMetricsAvg.memory.toFixed(0) + '%' : '--' }}
              </span>
            </div>
          </div>
        </div>
        <!-- VPN Status Card -->
        <div class="card p-4 hover:shadow-md transition-all">
          <div class="flex items-start justify-between cursor-pointer" @click="router.push('/vpn/unified/interfaces')">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-primary-600 text-white">
                <SignalIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-text-secondary leading-tight">
                  VPN
                </p>
                <p class="text-sm font-medium text-text-secondary leading-tight">
                  Status
                </p>
              </div>
            </div>
            <!-- Interfaces count top-right (like Sites card) -->
            <div class="text-right">
              <p class="text-2xl font-bold text-text">
                <span v-if="agentLoading && !hasAgentData" class="text-text-tertiary">...</span>
                <span v-else-if="agentError" class="text-error-500">!</span>
                <span v-else>{{ interfacesRunning }}/{{ vpnEndpoints }}</span>
              </p>
            </div>
          </div>
          <!-- WireGuard/OpenVPN/IPSec Mini Cards -->
          <div v-if="vpnBreakdown.total > 0 && !agentLoading" class="grid grid-cols-3 gap-2 mt-2">
            <div class="flex items-center space-x-1.5 p-1.5 subcard rounded-lg bg-primary-50 dark:bg-primary-900/20 cursor-pointer hover:brightness-95 dark:hover:brightness-110 transition-all" @click="router.push('/vpn/wireguard/interfaces')">
              <div class="w-2 h-2 bg-error-500 rounded-full flex-shrink-0"></div>
              <div class="min-w-0">
                <p class="text-[10px] font-medium text-primary-700 dark:text-primary-300 truncate">WireGuard</p>
                <p class="text-sm font-bold text-error-900 dark:text-error-100">{{ vpnBreakdown.wireguard }}</p>
              </div>
            </div>
            <div class="flex items-center space-x-1.5 p-1.5 subcard rounded-lg bg-primary-50 dark:bg-primary-900/20 cursor-pointer hover:brightness-95 dark:hover:brightness-110 transition-all" @click="router.push('/vpn/openvpn/interfaces')">
              <div class="w-2 h-2 bg-warning-500 rounded-full flex-shrink-0"></div>
              <div class="min-w-0">
                <p class="text-[10px] font-medium text-primary-700 dark:text-primary-300 truncate">OpenVPN</p>
                <p class="text-sm font-bold text-warning-900 dark:text-warning-100">{{ vpnBreakdown.openvpn }}</p>
              </div>
            </div>
            <div class="flex items-center space-x-1.5 p-1.5 subcard rounded-lg bg-primary-50 dark:bg-primary-900/20 cursor-pointer hover:brightness-95 dark:hover:brightness-110 transition-all" @click="router.push('/vpn/ipsec/interfaces')">
              <div class="w-2 h-2 bg-info-500 rounded-full flex-shrink-0"></div>
              <div class="min-w-0">
                <p class="text-[10px] font-medium text-primary-700 dark:text-primary-300 truncate">IPSec</p>
                <p class="text-sm font-bold text-info-900 dark:text-info-100">{{ vpnBreakdown.ipsec }}</p>
              </div>
            </div>
          </div>
          <div class="flex items-center justify-between mt-2 py-1">
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/wireguard/peers/clients')">
              <svg class="h-5 w-5 flex-shrink-0 fill-proto-wireguard" viewBox="0 0 24 24" ><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/></svg>
              <span class="text-sm font-bold text-text tabular-nums">{{ vpnProviderStats.users }}<span class="text-text-tertiary">/{{ vpnProviderStats.totalUsers }}</span></span>
            </div>
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/wireguard/peers/exitpoints')">
              <GlobeAltIcon class="h-3.5 w-3.5 text-primary-600 dark:text-primary-400 flex-shrink-0" />
              <span class="text-sm font-bold text-text tabular-nums">{{ vpnProviderStats.connected }}/<span class="text-primary-600 dark:text-primary-400">{{ vpnProviderStats.healthy }}</span><span class="text-text-tertiary">/{{ vpnProviderStats.total }}</span></span>
            </div>
          </div>
          <div class="flex items-center justify-between py-1 border-t border-border">
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/openvpn/clients')">
              <svg class="h-4 w-4 flex-shrink-0 fill-proto-openvpn" viewBox="0 0 24 24" ><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
              <span class="text-sm font-bold text-text tabular-nums">{{ openvpnProviderStats.clients }}<span class="text-text-tertiary">/{{ openvpnProviderStats.totalClients }}</span></span>
            </div>
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/openvpn/clients/exit-points')">
              <GlobeAltIcon class="h-3.5 w-3.5 text-primary-600 dark:text-primary-400 flex-shrink-0" />
              <span class="text-sm font-bold text-text tabular-nums">{{ openvpnProviderStats.connected }}/<span class="text-primary-600 dark:text-primary-400">{{ openvpnProviderStats.healthy }}</span><span class="text-text-tertiary">/{{ openvpnProviderStats.total }}</span></span>
            </div>
          </div>
          <div class="flex items-center justify-between py-1 border-t border-border">
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/ipsec/clients/overview')">
              <svg class="h-4 w-4 flex-shrink-0 fill-proto-ipsec" viewBox="0 0 80 50" ><path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/></svg>
              <span class="text-sm font-bold text-text tabular-nums">{{ ipsecProviderStats.connections }}<span class="text-text-tertiary">/{{ ipsecProviderStats.totalConnections }}</span></span>
            </div>
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/ipsec/clients/exitpoints')">
              <GlobeAltIcon class="h-3.5 w-3.5 text-primary-600 dark:text-primary-400 flex-shrink-0" />
              <span class="text-sm font-bold text-text tabular-nums">{{ ipsecProviderStats.connected }}/<span class="text-primary-600 dark:text-primary-400">{{ ipsecProviderStats.healthy }}</span><span class="text-text-tertiary">/{{ ipsecProviderStats.total }}</span></span>
            </div>
          </div>
        </div>
        <!-- Connected Clients Card with Chart -->
        <div class="card p-4 hover:shadow-md transition-all">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-primary-600 text-white">
                <UsersIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-text-secondary leading-tight">
                  Connected
                </p>
                <p class="text-sm font-medium text-text-secondary leading-tight">
                  Clients
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-text">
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
        <div class="card p-4 hover:shadow-md transition-all">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-primary-600 text-white">
                <ChartBarIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-text-secondary leading-tight">
                  Bandwidth
                </p>
                <p class="text-sm font-medium text-text-secondary leading-tight">
                  Usage
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-text">
                {{ totalBandwidth }}
              </p>
            </div>
          </div>
          <!-- Chart - WebSocket-based, no polling -->
          <div class="mt-1">
            <BandwidthEChart
              :upload-bytes="bandwidthData.uploadBytes"
              :download-bytes="bandwidthData.downloadBytes"
              :max-bandwidth="bandwidthData.maxBandwidth"
              :is-dark="isDarkMode"
              :auto-refresh="false"
              :upload-history="bandwidthHistory.upload"
              :download-history="bandwidthHistory.download"
            />
          </div>
        </div>
      </div>

      <!-- Enhanced Quick Actions (matching Dashboard style) -->
      <div class="mb-1">
        <h3 class="text-2xl font-bold text-text mb-6">Quick Actions</h3>
        <div class="grid grid-cols-1 md:grid-cols-3 lg:grid-cols-5 gap-6">
          <router-link
            to="/sites/enrollment"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-primary-600 rounded-xl text-white">
                  <PlusIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Deploy Site</h4>
                  <p class="text-sm text-text-secondary">Enroll new VPN site</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500 mt-auto"></div>
          </router-link>

          <router-link
            :to="servers.length > 0 ? `/sites/${servers[0].id}/config` : '/sites/overview'"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-secondary-600 rounded-xl text-white">
                  <Cog6ToothIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Site Settings</h4>
                  <p class="text-sm text-text-secondary">Configure sites</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-secondary-500 mt-auto"></div>
          </router-link>

          <router-link
            to="/analytics/network"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-primary-600 rounded-xl text-white">
                  <ChartBarIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">View Analytics</h4>
                  <p class="text-sm text-text-secondary">Performance metrics</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500 mt-auto"></div>
          </router-link>

          <router-link
            :to="servers.length > 0 ? `/sites/${servers[0].id}/logs` : '/sites/overview'"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-secondary-600 rounded-xl text-white">
                  <DocumentIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Server Logs</h4>
                  <p class="text-sm text-text-secondary">View agent logs</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-secondary-500 mt-auto"></div>
          </router-link>

          <router-link
            to="/sites/site-health"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-primary-600 rounded-xl text-white">
                  <ShieldCheckIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Site Health</h4>
                  <p class="text-sm text-text-secondary">Health overview</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500 mt-auto"></div>
          </router-link>
        </div>
      </div>

      <!-- Active Agents/Servers List -->
      <div class="mb-1">
        <h3 class="text-2xl font-bold text-text mb-6">Active Sites</h3>
        <div class="card p-6">
          <div v-if="servers.length === 0" class="text-center py-12">
            <ServerIcon class="mx-auto h-12 w-12 text-text-tertiary" />
            <h3 class="mt-4 text-lg font-medium text-text">No active agents</h3>
            <p class="mt-2 text-text-tertiary">Start by deploying your first VPN site agent.</p>
            <button
              @click="activeTab = 'enrollment'"
              class="mt-6 inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
            >
              <PlusIcon class="-ml-1 mr-2 h-5 w-5" />
              Deploy Site
            </button>
          </div>

          <div v-else class="space-y-4">
            <div
              v-for="server in servers"
              :key="server.id"
              @click="navigateToServer(server.id)"
              class="group p-4 bg-surface-secondary rounded-xl border border-border hover:shadow-lg hover:bg-surface-hover transition-all duration-200 cursor-pointer"
            >
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <!-- Agent Status Indicator -->
                  <div class="relative">
                    <div
                      :class="[
                        'w-4 h-4 rounded-full border-2 border-surface',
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
                            ? 'text-primary-600 dark:text-primary-400'
                            : 'text-primary-600 dark:text-primary-400'
                        ]"
                      />
                      <h4 class="text-lg font-semibold text-text">
                        {{ server.name }}
                      </h4>
                      <!-- Disk Warning Icon (>90%) -->
                      <span
                        v-if="typeof getDiskUsagePercent(server) === 'number' && getDiskUsagePercent(server) > 90"
                        class="inline-flex items-center"
                        :title="`Disk usage critical: ${getDiskUsagePercent(server)}%`"
                      >
                        <ExclamationTriangleIcon class="h-5 w-5 text-error-500 animate-pulse" />
                      </span>
                      <!-- Local/Remote Badge -->
                      <span
                        :class="[
                          'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                          server.is_system_agent
                            ? 'bg-secondary-100 text-secondary-600 dark:bg-secondary-900/40 dark:text-secondary-400'
                            : 'bg-warning-100 text-warning-600 dark:bg-warning-900/40 dark:text-warning-400'
                        ]"
                      >
                        {{ server.is_system_agent ? 'Local' : 'Remote' }}
                      </span>
                      <!-- Online/Offline Status Badge -->
                      <span
                        :class="[
                          'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                          server.status === 'online'
                            ? 'bg-success-100 text-success-600 dark:bg-success-900/40 dark:text-success-400'
                            : 'bg-error-100 text-error-600 dark:bg-error-900/40 dark:text-error-400'
                        ]"
                      >
                        {{ server.status }}
                      </span>
                    </div>
                    <p class="text-sm text-text-secondary mt-1">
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
                        <span class="text-xs font-medium text-text-secondary">
                          {{ server.health.healthy_services }}/{{ server.health.total_services }} services
                        </span>
                      </div>
                      <span class="text-xs text-text-tertiary">
                        ({{ Math.round(server.health.health_percentage) }}%)
                      </span>
                      <span v-if="server.version || server.build_number" class="text-xs text-text-tertiary">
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
                    <!-- Agent Binary Update Controls (outside health block so always visible) -->
                    <div v-if="isAgentOutdated(server) || updatingAgents[server.id]" class="flex items-center space-x-2 mt-2">
                      <!-- Update Available Badge -->
                      <span
                        v-if="isAgentOutdated(server)"
                        class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-medium bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300"
                      >
                        Update Available
                      </span>
                      <!-- Update In Progress -->
                      <span
                        v-if="updatingAgents[server.id]"
                        class="inline-flex items-center space-x-1 px-1.5 py-0.5 rounded text-[10px] font-medium bg-primary-100 text-primary-800 dark:bg-primary-900/30 dark:text-primary-300"
                      >
                        <ArrowPathIcon class="w-3 h-3 animate-spin" />
                        <span>{{ updatingAgents[server.id] }}</span>
                      </span>
                      <!-- Update Button -->
                      <button
                        v-if="isAgentOutdated(server) && !updatingAgents[server.id]"
                        @click.stop="triggerAgentUpdate(server.id)"
                        class="inline-flex items-center space-x-1 px-1.5 py-0.5 rounded text-[10px] font-medium bg-primary-600 text-white hover:bg-primary-700 transition-colors"
                      >
                        <ArrowPathIcon class="w-3 h-3" />
                        <span>Update</span>
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Agent Metrics -->
                <div class="flex items-center space-x-6">
                  <!-- Connected Clients (per-agent) -->
                  <div class="text-center">
                    <div class="text-2xl font-bold text-text">
                      {{ server.clients }}
                    </div>
                    <div class="text-xs text-text-tertiary">
                      Clients
                    </div>
                  </div>

                  <!-- VPN Interfaces (per-agent) -->
                  <div class="text-center">
                    <div class="text-2xl font-bold text-text">
                      {{ server.interfaces }}
                    </div>
                    <div class="text-xs text-text-tertiary">
                      Interfaces
                    </div>
                  </div>

                  <!-- Traffic (per-agent) -->
                  <div class="text-center">
                    <div class="text-lg font-bold text-text">
                      {{ server.traffic_formatted }}
                    </div>
                    <div class="text-xs text-text-tertiary">
                      Traffic
                    </div>
                  </div>

                  <!-- Action Buttons -->
                  <div class="flex items-center space-x-2">
                    <router-link
                      :to="`/sites/${server.id}/config`"
                      @click.stop
                      class="p-2 text-text-tertiary hover:text-primary-600 rounded-lg hover:bg-surface-hover transition-colors"
                      title="Configure Agent"
                    >
                      <Cog6ToothIcon class="h-5 w-5" />
                    </router-link>
                    <div
                      class="px-2 py-1 rounded-lg text-xs font-semibold"
                      :class="getDiskUsageClass(server)"
                      :title="`Disk usage: ${getDiskUsagePercent(server)}%`"
                    >
                      HD {{ getDiskUsagePercent(server) }}%
                    </div>
                  </div>
                </div>
              </div>

              <!-- Per-Agent Mini Charts: CPU/Memory | Bandwidth | Latency | Connected Clients -->
              <div v-if="server.status === 'online'" class="mt-3 pt-3 border-t border-border">
                <div class="grid grid-cols-4 gap-3">
                  <!-- CPU/Memory Sub-Card -->
                  <div class="bg-surface rounded-lg border border-border p-3">
                    <div class="flex items-center justify-between mb-2">
                      <div class="text-[10px] text-text-tertiary font-medium uppercase tracking-wide">CPU / Memory</div>
                      <div class="flex items-center space-x-2">
                        <div class="flex items-center space-x-1">
                          <span class="inline-block w-2 h-2 rounded-sm" :style="{ backgroundColor: chartAccentColors[0] }"></span>
                          <span class="text-[9px] text-text-tertiary">CPU</span>
                        </div>
                        <div class="flex items-center space-x-1">
                          <span class="inline-block w-2 h-2 rounded-sm" :style="{ backgroundColor: chartAccentColors[3] || chartAccentColors[2] }"></span>
                          <span class="text-[9px] text-text-tertiary">MEM</span>
                        </div>
                      </div>
                    </div>
                    <div class="h-[140px]">
                      <AgentSystemMiniChart
                        :agent-id="server.id"
                        :auto-refresh="true"
                        :refresh-interval="10000"
                      />
                    </div>
                  </div>
                  <!-- Bandwidth Sub-Card -->
                  <div class="bg-surface rounded-lg border border-border p-3">
                    <div class="flex items-center justify-between mb-2">
                      <div class="text-[10px] text-text-tertiary font-medium uppercase tracking-wide">Bandwidth</div>
                      <div class="flex items-center space-x-2">
                        <div class="flex items-center space-x-1">
                          <span class="inline-block w-2 h-2 rounded-sm" :style="{ backgroundColor: chartAccentColors[3] || chartAccentColors[2] }"></span>
                          <span class="text-[9px] text-text-tertiary">TX</span>
                        </div>
                        <div class="flex items-center space-x-1">
                          <span class="inline-block w-2 h-2 rounded-sm" :style="{ backgroundColor: chartAccentColors[0] }"></span>
                          <span class="text-[9px] text-text-tertiary">RX</span>
                        </div>
                      </div>
                    </div>
                    <div class="h-[140px]">
                      <BandwidthEChart
                        :agent-id="server.id"
                        :auto-refresh="true"
                        :refresh-interval="10000"
                        :data-limit="20"
                      />
                    </div>
                  </div>
                  <!-- Latency Sub-Card -->
                  <div class="bg-surface rounded-lg border border-border p-3">
                    <div class="flex items-center justify-between mb-2">
                      <div class="text-[10px] text-text-tertiary font-medium uppercase tracking-wide">Latency</div>
                      <div class="flex items-center space-x-1">
                        <span class="inline-block w-2 h-2 rounded-sm" :style="{ backgroundColor: chartAccentColors[0] }"></span>
                        <span class="text-[9px] text-text-tertiary">ms</span>
                      </div>
                    </div>
                    <div class="h-[140px]">
                      <SitesLatencyMiniChart
                        :data="agentLatencyData[server.id] || []"
                        height="140px"
                      />
                    </div>
                  </div>
                  <!-- Connected Clients Sub-Card -->
                  <div class="bg-surface rounded-lg border border-border p-3">
                    <div class="flex items-center justify-between mb-2">
                      <div class="text-[10px] text-text-tertiary font-medium uppercase tracking-wide">Connected Clients</div>
                      <div class="flex items-center space-x-2">
                        <div class="flex items-center space-x-1">
                          <span class="inline-block w-2 h-2 rounded-sm" style="background-color: rgb(var(--color-proto-wireguard));"></span>
                          <span class="text-[9px] text-text-tertiary">WG</span>
                        </div>
                        <div class="flex items-center space-x-1">
                          <span class="inline-block w-2 h-2 rounded-sm" style="background-color: rgb(var(--color-proto-openvpn));"></span>
                          <span class="text-[9px] text-text-tertiary">OVPN</span>
                        </div>
                        <div class="flex items-center space-x-1">
                          <span class="inline-block w-2 h-2 rounded-sm" style="background-color: #3B82F6;"></span>
                          <span class="text-[9px] text-text-tertiary">IPSec</span>
                        </div>
                      </div>
                    </div>
                    <div class="h-[140px] flex flex-col justify-end">
                      <div class="h-[105px]">
                        <AgentClientsStackedMiniChart
                          :agent-id="server.id"
                          :auto-refresh="true"
                          :refresh-interval="15000"
                        />
                      </div>
                    </div>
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

      <!-- Enrollment Tab -->
      <div v-if="activeTab === 'enrollment'">
        <AgentEnrollment />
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
import { useRouter, useRoute } from 'vue-router'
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
  CircleStackIcon,
  KeyIcon,
  ArrowPathIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { useAgentMetrics } from '@/composables/useAgentMetrics'
import { useRealtimeMetrics } from '@/composables/useRealtimeMetrics'
import { useWebSocket } from '@/composables/useWebSocket'
import { apiRequest } from '@/config/api.js'
import ConnectedClientsChart from '@/components/charts/ConnectedClientsChart.vue'

const router = useRouter()
import BandwidthEChart from '@/components/charts/BandwidthEChart.vue'
import AgentConfigModal from '@/components/agent/AgentConfigModal.vue'
import SiteHealth from './servers/SiteHealth.vue'
import AgentEnrollment from './servers/AgentEnrollment.vue'
import SitesLatencyMiniChart from '@/components/charts/SitesLatencyMiniChart.vue'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import AgentClientsStackedMiniChart from '@/components/charts/AgentClientsStackedMiniChart.vue'
import AgentSystemMiniChart from '@/components/charts/AgentSystemMiniChart.vue'
import { useChartTheme } from '@/composables/useChartTheme'

const { themeColors: chartAccentColors } = useChartTheme()

// Tab management
const route = useRoute()
// Path-to-tab mapping for /sites child routes
const sitePathToTab: Record<string, string> = { 'overview': 'overview', 'site-health': 'health', 'enrollment': 'enrollment' }
const siteTabToPath: Record<string, string> = { 'overview': 'overview', 'health': 'site-health', 'enrollment': 'enrollment' }
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return sitePathToTab[segment] || 'overview'
}
const activeTab = ref(getTabFromPath())

watch(activeTab, (newTab) => {
  const pathSegment = siteTabToPath[newTab] || newTab
  const targetPath = `/sites/${pathSegment}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

const siteTabs = computed(() => [
  { id: 'overview', name: 'Overview', icon: ServerIcon },
  { id: 'health', name: 'Health', icon: HeartIcon },
  { id: 'enrollment', name: 'Enrollment', icon: KeyIcon }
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

// Disk usage from health ranking API (includes disk_usage_percent per agent)
function getDiskUsagePercent(server) {
  const ranking = healthRankingData.value.find(a => a.agent_id === server.id)
  if (ranking && ranking.disk_usage_percent != null && ranking.disk_usage_percent > 0) {
    return Math.round(ranking.disk_usage_percent)
  }
  return '--'
}

function getDiskUsageClass(server) {
  const pct = getDiskUsagePercent(server)
  if (pct === '--') return 'bg-surface-tertiary text-text-tertiary'
  if (pct >= 90) return 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-300'
  if (pct >= 75) return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300'
  return 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-300'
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

// Gateway system metrics via WebSocket - used for real-time bandwidth updates
const {
  performanceMetrics,
  rawMetrics,
  isConnected: gatewayConnected,
  connect: connectGateway
} = useRealtimeMetrics()

// Real server data from API
const servers = ref([])

// Health ranking data from API
const healthRankingData = ref([])
const healthRankingLoading = ref(false)

// Latency history for mini chart in Sites card
const sitesLatencyHistory = ref([])

// Per-agent latency history for individual agent charts
const agentLatencyData = ref<Record<string, any[]>>({})

// Transform per-agent latency data into series format for the Sites Health card mini chart
const sitesAgentSeries = computed(() => {
  const entries = Object.entries(agentLatencyData.value)
  if (entries.length <= 1) return [] // Only show per-agent lines when there are 2+ agents
  return entries
    .filter(([_, data]) => data && data.length > 0)
    .map(([agentId, data]) => ({
      name: agentId,
      data: data
    }))
})

// Binary update state
const gatewayVersion = ref('')
const gatewayBuild = ref('')
const updatingAgents = ref<Record<string, string>>({}) // agentId -> state

const outdatedAgentIds = ref<Set<string>>(new Set())

const hasOutdatedAgents = computed(() => {
  return servers.value.some(s => s.status === 'online' && outdatedAgentIds.value.has(s.id))
})

const isAgentOutdated = (server: any) => {
  if (server.status !== 'online') return false
  return outdatedAgentIds.value.has(server.id)
}

const loadBinaryUpdateStatus = async () => {
  try {
    const data = await apiRequest('/api/v1/admin/agents/binary-update/status')
    gatewayVersion.value = data.gateway_version || ''
    gatewayBuild.value = data.gateway_build || ''
    // Sync outdated and in-progress states from server
    const serverStates: Record<string, string> = {}
    const outdated = new Set<string>()
    if (data.agents) {
      for (const agent of data.agents) {
        if (agent.update_available) {
          outdated.add(agent.agent_id)
        }
        if (agent.update_state && agent.update_state !== 'complete' && agent.update_state !== 'completed_no_health_check' && agent.update_state !== 'failed') {
          serverStates[agent.agent_id] = agent.update_state
        }
        // Sync version/build into server cards so display updates after agent binary update
        const server = servers.value.find((s: any) => s.id === agent.agent_id)
        if (server && agent.agent_version) {
          server.version = agent.agent_version
          server.build_number = agent.agent_build || server.build_number
        }
      }
    }
    outdatedAgentIds.value = outdated
    updatingAgents.value = serverStates
  } catch (error) {
    console.warn('Failed to load binary update status:', error)
  }
}

const triggerAgentUpdate = async (agentId: string) => {
  try {
    updatingAgents.value[agentId] = 'pending'
    await apiRequest(`/api/v1/admin/agents/${agentId}/binary-update`, { method: 'POST' })
    // Poll status until complete/failed (every 3s, max 60 attempts = 3min)
    startUpdatePolling()
  } catch (error: any) {
    console.error('Failed to trigger agent update:', error)
    delete updatingAgents.value[agentId]
  }
}

let updatePollInterval: ReturnType<typeof setInterval> | null = null
const startUpdatePolling = () => {
  if (updatePollInterval) return
  let attempts = 0
  updatePollInterval = setInterval(async () => {
    attempts++
    await loadBinaryUpdateStatus()
    // Stop polling when no agents are updating or after 60 attempts
    const hasActive = Object.keys(updatingAgents.value).length > 0
    if (!hasActive || attempts >= 60) {
      clearInterval(updatePollInterval!)
      updatePollInterval = null
    }
  }, 3000)
}

const triggerBulkUpdate = async () => {
  try {
    const data = await apiRequest('/api/v1/admin/agents/binary-update', { method: 'POST' })
    if (data?.results) {
      for (const result of data.results) {
        if (result.status === 'triggered') {
          updatingAgents.value[result.agent_id] = 'pending'
        }
      }
    }
  } catch (error) {
    console.error('Failed to trigger bulk update:', error)
  }
}

// Load real server data from API
const loadServersData = async () => {
  try {
    const [serverData, statusData] = await Promise.all([
      apiRequest('/api/servers'),
      apiRequest('/api/v1/agents/status').catch(() => ({ agents: [] }))
    ])

    // Build per-agent status lookup
    const agentStatusMap = {}
    if (statusData?.agents) {
      for (const agent of statusData.agents) {
        agentStatusMap[agent.agent_id] = agent
      }
    }

    servers.value = serverData.map((server: any) => {
      const agentStatus = agentStatusMap[server.id] || {}
      return {
        id: server.id,
        name: server.id,
        location: server.location,
        status: server.authenticated ? 'online' : 'offline',
        clients: agentStatus.connected_clients || 0,
        interfaces: agentStatus.vpn_endpoints || 0,
        bandwidth_mbps: agentStatus.bandwidth_mbps || 0,
        traffic_formatted: agentStatus.traffic_formatted || '0 B',
        health: server.health || null,
        is_system_agent: server.is_system_agent || false,
        deployment_mode: server.deployment_mode || '',
        hostname: server.hostname || '',
        version: server.version || '',
        build_number: server.build_number || ''
      }
    })
  } catch (error) {
    console.error('Failed to load servers data:', error)
  }
}

// VPN Endpoints computed properties (using agentSummary - accurate counts from agent metrics)
const vpnEndpoints = computed(() => {
  // Keep previous value during loading to prevent flickering
  if (!hasAgentData.value && !agentSummary.value) return 0
  return agentSummary.value?.total_interfaces || 0
})

// Running/active interfaces count (for top-right display like Dashboard)
const interfacesRunning = computed(() => {
  // All configured interfaces are considered running
  // In future, filter by status if interface status tracking is added
  return vpnEndpoints.value
})

const connectedClients = computed(() => {
  // Keep previous value during loading to prevent flickering
  if (!hasAgentData.value && !agentSummary.value) return 0
  // CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits + IPSec connections
  const wgClients = agentSummary.value?.connected_users || 0
  const ovpnClients = agentSummary.value?.openvpn_clients_connected || 0
  const wgExits = agentSummary.value?.vpn_provider_peers_connected || 0
  const ovpnExits = agentSummary.value?.openvpn_exits_connected || 0
  const ipsecConns = agentSummary.value?.ipsec_connections_connected || 0
  return wgClients + ovpnClients + wgExits + ovpnExits + ipsecConns
})

const vpnBreakdown = computed(() => {
  // Keep previous value during loading to prevent flickering
  if (!hasAgentData.value && !agentSummary.value) {
    return { total: 0, wireguard: 0, openvpn: 0, ipsec: 0 }
  }

  // Use actual interface breakdown from agent summary
  const wireguardCount = agentSummary.value?.wireguard_endpoints || 0
  const openvpnCount = agentSummary.value?.openvpn_endpoints || 0
  const ipsecCount = agentSummary.value?.ipsec_endpoints || 0

  return {
    total: wireguardCount + openvpnCount + ipsecCount,
    wireguard: wireguardCount,
    openvpn: openvpnCount,
    ipsec: ipsecCount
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

// OpenVPN Provider Stats (separate from WireGuard) - same as Dashboard
const openvpnProviderStats = computed(() => {
  // OpenVPN clients
  const openvpnClientsConnected = agentSummary.value?.openvpn_clients_connected || 0
  const openvpnClientsTotal = agentSummary.value?.openvpn_clients_total || 0

  // OpenVPN overlay exit points
  const openvpnExitsConnected = agentSummary.value?.openvpn_exits_connected || 0
  const openvpnExitsHealthy = agentSummary.value?.openvpn_exits_healthy || 0
  const openvpnExitsTotal = agentSummary.value?.openvpn_exits_total || 0

  return {
    clients: openvpnClientsConnected,
    totalClients: openvpnClientsTotal,
    connected: openvpnExitsConnected,
    healthy: openvpnExitsHealthy,
    total: openvpnExitsTotal
  }
})

// IPSec Provider Stats
const ipsecProviderStats = computed(() => ({
  connections: agentSummary.value?.ipsec_connections_connected || 0,
  totalConnections: agentSummary.value?.ipsec_connections_total || 0,
  connected: agentSummary.value?.ipsec_exits_connected || 0,
  healthy: agentSummary.value?.ipsec_exits_healthy || 0,
  total: agentSummary.value?.ipsec_exits_total || 0
}))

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

const connectedServers = computed(() => {
  return servers.value.filter(server => server.status === 'online').length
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

// Load latency data for Sites card mini chart
const loadSitesLatencyHistory = async () => {
  try {
    const response = await apiRequest('/api/v1/sites/latency/summary')
    if (response?.data_points && response.data_points.length > 0) {
      sitesLatencyHistory.value = response.data_points
    }
  } catch (error) {
    console.warn('Failed to load latency summary:', error)
  }
}

// Load per-agent latency data for individual agent charts
const loadAgentLatencyData = async () => {
  const onlineServers = servers.value.filter(s => s.status === 'online')
  await Promise.all(onlineServers.map(async (server) => {
    try {
      const response = await apiRequest(`/api/v1/sites/latency/summary?agent_id=${server.id}`)
      if (response?.data_points && response.data_points.length > 0) {
        agentLatencyData.value[server.id] = response.data_points
      }
    } catch {
      // Silently skip agents with no latency data
    }
  }))
}

// Format bandwidth using same function as chart
// Bandwidth can never be negative, so we always use absolute value
const formatBandwidth = (bytes) => {
  if (!bytes || bytes <= 0) return '0 B/s'

  const units = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const factor = 1024
  let size = Math.abs(bytes)
  let unitIndex = 0

  while (size >= factor && unitIndex < units.length - 1) {
    size /= factor
    unitIndex++
  }

  const formatted = size.toFixed(size < 10 ? 1 : 0)
  return `${formatted} ${units[unitIndex]}`
}

// Dark mode detection
const isDarkMode = computed(() => {
  return document.documentElement.classList.contains('dark')
})

// Validate bandwidth rate - must be positive and reasonable (max 1 Gbps = 125 MB/s)
const MAX_REASONABLE_BANDWIDTH = 1 * 1024 * 1024 * 1024 / 8 // 1 Gbps in bytes/s (~125 MB/s)
const validateBandwidthRate = (rate: number, label = '') => {
  if (!rate || rate < 0 || !Number.isFinite(rate)) return 0
  if (rate > MAX_REASONABLE_BANDWIDTH) {
    console.warn(`[Bandwidth] Unrealistic rate detected${label ? ' for ' + label : ''}: ${(rate / 1024 / 1024).toFixed(1)} MB/s - clamping to max`)
    return MAX_REASONABLE_BANDWIDTH
  }
  return rate
}

// Bandwidth history for chart (WebSocket-based, no polling)
const BANDWIDTH_HISTORY_SIZE = 50
const bandwidthHistory = ref({
  upload: [] as number[],
  download: [] as number[],
  initialized: false
})

// Current bandwidth values from WebSocket
const bandwidthState = ref({
  uploadBytes: 0,
  downloadBytes: 0,
  lastUpdate: null as Date | null
})

// Previous byte counters for rate calculation (WebSocket sends absolute values)
const prevByteCounts = ref({
  tx: 0,
  rx: 0
})

// Load initial bandwidth history from DB (once on mount)
const loadInitialBandwidthHistory = async () => {
  try {
    const result = await apiRequest(`/api/v1/agents/bandwidth/history?limit=${BANDWIDTH_HISTORY_SIZE}`)
    if (result.data && result.data.length > 0) {
      const sorted = [...result.data].sort((a: any, b: any) =>
        new Date(a.time || a.timestamp).getTime() - new Date(b.time || b.timestamp).getTime()
      )
      bandwidthHistory.value.upload = sorted.map((d: any) => validateBandwidthRate(d.tx_bytes_per_sec))
      bandwidthHistory.value.download = sorted.map((d: any) => validateBandwidthRate(d.rx_bytes_per_sec))

      const latest = sorted[sorted.length - 1]
      bandwidthState.value.uploadBytes = validateBandwidthRate(latest.tx_bytes_per_sec)
      bandwidthState.value.downloadBytes = validateBandwidthRate(latest.rx_bytes_per_sec)
      bandwidthState.value.lastUpdate = new Date(latest.time || latest.timestamp)
    }
    bandwidthHistory.value.initialized = true
  } catch (error) {
    console.error('Failed to load initial bandwidth history:', error)
    bandwidthHistory.value.initialized = true
  }
}

// Watch WebSocket metrics and update bandwidth history
watch(rawMetrics, (newMetrics: any) => {
  if (!newMetrics?.data || !bandwidthHistory.value.initialized) return

  const data = newMetrics.data
  const txBytes = data.network_bytes_sent || 0
  const rxBytes = data.network_bytes_received || 0

  if (txBytes === 0 && rxBytes === 0) return

  const now = Date.now()
  const hasPreviousData = bandwidthState.value.lastUpdate && prevByteCounts.value.tx > 0

  if (hasPreviousData) {
    const timeDiff = (now - bandwidthState.value.lastUpdate!.getTime()) / 1000

    if (timeDiff >= 1 && timeDiff < 15) {
      const txDelta = txBytes - prevByteCounts.value.tx
      const rxDelta = rxBytes - prevByteCounts.value.rx

      const txCounterReset = txBytes < prevByteCounts.value.tx * 0.5
      const rxCounterReset = rxBytes < prevByteCounts.value.rx * 0.5

      if (!txCounterReset && !rxCounterReset && txDelta >= 0 && rxDelta >= 0) {
        const txRate = validateBandwidthRate(txDelta / timeDiff, 'TX')
        const rxRate = validateBandwidthRate(rxDelta / timeDiff, 'RX')

        bandwidthHistory.value.upload = [...bandwidthHistory.value.upload.slice(-(BANDWIDTH_HISTORY_SIZE - 1)), txRate]
        bandwidthHistory.value.download = [...bandwidthHistory.value.download.slice(-(BANDWIDTH_HISTORY_SIZE - 1)), rxRate]
        bandwidthState.value.uploadBytes = txRate
        bandwidthState.value.downloadBytes = rxRate
      }
    }
  }

  prevByteCounts.value.tx = txBytes
  prevByteCounts.value.rx = rxBytes
  bandwidthState.value.lastUpdate = new Date(now)
}, { deep: true })

// Bandwidth data for dual-ring chart display
const bandwidthData = computed(() => {
  const uploadBytes = bandwidthState.value.uploadBytes
  const downloadBytes = bandwidthState.value.downloadBytes
  const totalUsage = uploadBytes + downloadBytes
  const dynamicMax = Math.max(totalUsage * 3, 10 * 1024)

  return {
    uploadBytes,
    downloadBytes,
    maxBandwidth: dynamicMax
  }
})

// Total bandwidth computed from same real-time data as chart
const totalBandwidth = computed(() => {
  const uploadBytes = bandwidthState.value.uploadBytes
  const downloadBytes = bandwidthState.value.downloadBytes
  return formatBandwidth(uploadBytes + downloadBytes)
})

// Auto-refresh latency data every 5 minutes
let latencyInterval = null

// Live agent connect/disconnect updates via WebSocket
const { on } = useWebSocket()
let unsubServerCount: (() => void) | null = null

onMounted(() => {
  loadServersData()
  loadHealthRankingData() // Load health ranking for metrics summary
  loadSitesLatencyHistory() // Load latency summary for mini chart
  loadBinaryUpdateStatus() // Load gateway version for agent update checks
  loadInitialBandwidthHistory() // Load initial 50 values, then WebSocket takes over
  // Load per-agent latency data once servers are available
  watch(() => servers.value.length, (len) => {
    if (len > 0) loadAgentLatencyData()
  }, { immediate: true })
  // Note: useAgentMetrics automatically starts fetching data on mount
  // Note: useRealtimeMetrics automatically connects WebSocket on mount

  // Refresh latency chart data every 30 seconds
  latencyInterval = setInterval(() => {
    loadSitesLatencyHistory()
    loadAgentLatencyData()
  }, 30000)

  // Listen for agent connect/disconnect events to update site badges live
  unsubServerCount = on('server_count_update', (data: any) => {
    const connectedIds = new Set(data.connected_ids || [])
    const agentVersions = data.agent_versions || {}
    // Update each server's status and version in-place for instant reactivity
    for (const server of servers.value) {
      server.status = connectedIds.has(server.id) ? 'online' : 'offline'
      // Update version/build from broadcast if available
      if (agentVersions[server.id]) {
        server.version = agentVersions[server.id].version
        server.build_number = agentVersions[server.id].build_number
      }
    }
    // Refresh health and update status (version may have changed after update)
    loadHealthRankingData()
    loadBinaryUpdateStatus()
  })
})

onUnmounted(() => {
  if (latencyInterval) {
    clearInterval(latencyInterval)
  }
  if (updatePollInterval) {
    clearInterval(updatePollInterval)
    updatePollInterval = null
  }
  if (unsubServerCount) {
    unsubServerCount()
  }
})
</script>
