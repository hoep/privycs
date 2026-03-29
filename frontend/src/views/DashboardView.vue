<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.031 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path>
                </svg>
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Enterprise VPN Dashboard
                </h1>
                <p class="text-sm text-text-secondary">
                  Real-time monitoring and management
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <!-- Mass Delete Indicator -->
            <MassDeleteIndicator />
            <!-- Security badge -->
            <div v-if="securityBadgeCount > 0" class="flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-error-50 dark:bg-error-900/20 border border-error-200 dark:border-error-800 cursor-pointer hover:bg-error-100 dark:hover:bg-error-900/30 transition-colors" @click="router.push('/security/audit')" title="Active security events">
              <ShieldCheckIcon class="h-4 w-4 text-error-500" />
              <span class="text-xs font-semibold text-error-700 dark:text-error-300 tabular-nums">{{ formatSecurityCount(securityBadgeCount) }}</span>
            </div>
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
            <button
              @click="refreshAllData"
              :disabled="isRefreshing"
              class="p-2 text-text-secondary hover:text-text rounded-lg hover:bg-surface-hover transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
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
        <!-- Card 1: Sites (index 0) -->
        <div
          @click="handleStatCardClick(stats[0], 0)"
          class="group card p-4 hover:shadow-md transition-all cursor-pointer"
        >
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-primary-600 text-white">
                <component :is="stats[0].icon" class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-text-secondary leading-tight">Site</p>
                <p class="text-sm font-medium text-text-secondary leading-tight">Health</p>
              </div>
            </div>
            <div class="flex-shrink-0 text-right">
              <p class="text-2xl font-bold text-text">{{ healthyServers }}/{{ recentServers.length }}</p>
            </div>
          </div>
          <div v-if="recentServers.length > 0" class="grid grid-cols-3 gap-2">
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
          <div v-if="sitesLatencyHistory.length > 0" class="mt-2">
            <SitesLatencyMiniChart :data="sitesLatencyHistory" :agentSeries="dashboardAgentSeries" height="80px" />
          </div>
          <div v-if="healthRankingData.length > 0" class="flex items-center justify-between mt-2 pt-2 border-t border-border">
            <div class="flex items-center space-x-1" title="Avg Latency">
              <BoltIcon class="h-4 w-4 text-success-500" />
              <span class="text-xs font-semibold text-text tabular-nums">{{ healthMetricsAvg.latency !== null ? healthMetricsAvg.latency.toFixed(1) + 'ms' : '--' }}</span>
            </div>
            <div class="flex items-center space-x-1" title="Avg CPU">
              <CpuChipIcon class="h-4 w-4 text-info-500" />
              <span class="text-xs font-semibold text-text tabular-nums">{{ healthMetricsAvg.cpu !== null ? healthMetricsAvg.cpu.toFixed(0) + '%' : '--' }}</span>
            </div>
            <div class="flex items-center space-x-1" title="Avg Memory">
              <CircleStackIcon class="h-4 w-4 text-secondary-500" />
              <span class="text-xs font-semibold text-text tabular-nums">{{ healthMetricsAvg.memory !== null ? healthMetricsAvg.memory.toFixed(0) + '%' : '--' }}</span>
            </div>
          </div>
        </div>

        <!-- Card 2: VPN Status -->
        <div class="card p-4 hover:shadow-md transition-all">
          <div class="flex items-start justify-between mb-3 cursor-pointer" @click="router.push('/vpn/unified/interfaces')">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-primary-600 text-white">
                <SignalIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-text-secondary leading-tight">VPN</p>
                <p class="text-sm font-medium text-text-secondary leading-tight">Status</p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-text">{{ interfacesRunning }}/{{ vpnEndpoints }}</p>
            </div>
          </div>
          <div v-if="vpnBreakdown && vpnBreakdown.total > 0" class="grid grid-cols-3 gap-2">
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
              <svg class="h-5 w-5 flex-shrink-0" viewBox="0 0 24 24" fill="#88171A"><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/></svg>
              <span class="text-sm font-bold text-text tabular-nums">{{ vpnProviderStats?.users || 0 }}<span class="text-text-tertiary">/{{ vpnProviderStats?.totalUsers || 0 }}</span></span>
            </div>
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/wireguard/peers/exitpoints')">
              <GlobeAltIcon class="h-3.5 w-3.5 text-primary-600 dark:text-primary-400 flex-shrink-0" />
              <span class="text-sm font-bold text-text tabular-nums">{{ vpnProviderStats?.connected || 0 }}/<span class="text-primary-600 dark:text-primary-400">{{ vpnProviderStats?.healthy || 0 }}</span><span class="text-text-tertiary">/{{ vpnProviderStats?.total || 0 }}</span></span>
            </div>
          </div>
          <div class="flex items-center justify-between py-1 border-t border-border">
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/openvpn/clients')">
              <svg class="h-4 w-4 flex-shrink-0" viewBox="0 0 24 24" fill="#EA7E20"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
              <span class="text-sm font-bold text-text tabular-nums">{{ openvpnProviderStats?.clients || 0 }}<span class="text-text-tertiary">/{{ openvpnProviderStats?.totalClients || 0 }}</span></span>
            </div>
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/openvpn/clients/exit-points')">
              <GlobeAltIcon class="h-3.5 w-3.5 text-primary-600 dark:text-primary-400 flex-shrink-0" />
              <span class="text-sm font-bold text-text tabular-nums">{{ openvpnProviderStats?.connected || 0 }}/<span class="text-primary-600 dark:text-primary-400">{{ openvpnProviderStats?.healthy || 0 }}</span><span class="text-text-tertiary">/{{ openvpnProviderStats?.total || 0 }}</span></span>
            </div>
          </div>
          <!-- IPSec/StrongSwan Row -->
          <div class="flex items-center justify-between py-1 border-t border-border">
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/ipsec/clients/overview')">
              <svg class="h-4 w-4 flex-shrink-0" viewBox="0 0 80 50" fill="#2563eb">
                <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
              </svg>
              <span class="text-sm font-bold text-text tabular-nums">{{ ipsecProviderStats?.connections || 0 }}<span class="text-text-tertiary">/{{ ipsecProviderStats?.totalConnections || 0 }}</span></span>
            </div>
            <div class="flex items-center space-x-1.5 cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-lg px-1.5 py-0.5 transition-colors min-w-0" @click.stop="router.push('/vpn/ipsec/clients/exitpoints')">
              <GlobeAltIcon class="h-3.5 w-3.5 text-primary-600 dark:text-primary-400 flex-shrink-0" />
              <span class="text-sm font-bold text-text tabular-nums">{{ ipsecProviderStats?.connected || 0 }}/<span class="text-primary-600 dark:text-primary-400">{{ ipsecProviderStats?.healthy || 0 }}</span><span class="text-text-tertiary">/{{ ipsecProviderStats?.total || 0 }}</span></span>
            </div>
          </div>
          <!-- All Connections link -->
          <div class="mt-2 pt-2 border-t border-border cursor-pointer hover:bg-primary-50 dark:hover:bg-primary-900/10 rounded-lg px-2 py-1.5 transition-colors" @click.stop="router.push('/vpn/unified/connections/overview')">
            <p class="text-xs text-center text-primary-600 dark:text-primary-400 font-medium">All Connections</p>
          </div>
        </div>

        <!-- Cards 3 and 4 via v-for (index 2 and 3) -->
        <div
          v-for="(stat, loopIndex) in stats.slice(2)"
          :key="stat.name"
          @click="handleStatCardClick(stat, loopIndex + 2)"
          class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all"
        >
          <div class="p-6">
          <div class="flex items-start justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 rounded-xl transition-all duration-300 group-hover:scale-110 bg-primary-600 text-white">
                <component :is="stat.icon" class="h-6 w-6" />
              </div>
              <div>
                <p class="text-sm font-medium text-text-secondary">{{ stat.name }}</p>
              </div>
            </div>
            <div v-if="stat.change" class="flex-shrink-0">
              <div :class="['flex items-center space-x-1 px-2 py-1 rounded-full text-xs font-medium', stat.changeType === 'increase' ? 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200' : 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200']">
                <ArrowUpIcon v-if="stat.changeType === 'increase'" class="h-3 w-3" />
                <ArrowDownIcon v-else class="h-3 w-3" />
                <span>{{ stat.change }}</span>
              </div>
            </div>
          </div>
          <!-- Value display -->
          <div class="mb-4">
            <!-- System Health Detailed View (loopIndex 0 = stats[2]) -->
            <div v-if="stat.healthDetails">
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
                        detail.status === 'good' ? 'bg-success-500' : '',
                        detail.status === 'warning' ? 'bg-warning-500' : '',
                        detail.status === 'critical' ? 'bg-warning-600' : '',
                        detail.status === 'error' ? 'bg-error-500' : '',
                        detail.status === 'unknown' ? 'bg-surface-tertiary' : ''
                      ]"
                    >
                      <span v-if="detail.status === 'good'">&#10003;</span>
                      <span v-else-if="detail.status === 'warning'">!</span>
                      <span v-else-if="detail.status === 'critical'">!</span>
                      <span v-else-if="detail.status === 'error'">&#10007;</span>
                      <span v-else>?</span>
                    </div>
                    <!-- Criterion Name -->
                    <span class="text-xs font-medium text-text-secondary">
                      {{ detail.name }}
                    </span>
                  </div>
                  <!-- Status Value -->
                  <span
                    :class="[
                      'text-xs font-medium',
                      detail.status === 'good' ? 'text-primary-600 dark:text-primary-400' : '',
                      detail.status === 'warning' ? 'text-primary-600 dark:text-primary-400' : '',
                      detail.status === 'critical' ? 'text-warning-700 dark:text-warning-300' : '',
                      detail.status === 'error' ? 'text-primary-600 dark:text-primary-400' : '',
                      detail.status === 'unknown' ? 'text-text-secondary' : ''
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
              <div class="p-3 subcard rounded-lg">
                <div class="flex items-center justify-center space-x-1 mb-1">
                  <ArrowDownIcon class="w-3.5 h-3.5 text-info-500" />
                  <span class="text-xs text-text-secondary font-medium">RX</span>
                </div>
                <p class="text-lg font-bold text-text text-center">
                  {{ stat.splitData.rx }}
                </p>
              </div>
              <!-- TX (Up) - Mini Card -->
              <div class="p-3 subcard rounded-lg">
                <div class="flex items-center justify-center space-x-1 mb-1">
                  <ArrowUpIcon class="w-3.5 h-3.5 text-success-500" />
                  <span class="text-xs text-text-secondary font-medium">TX</span>
                </div>
                <p class="text-lg font-bold text-text text-center">
                  {{ stat.splitData.tx }}
                </p>
              </div>
            </div>
            <!-- Regular Value Display -->
            <p v-else class="text-3xl font-bold text-text">
              {{ stat.value }}
            </p>
          </div>

          <!-- Latency Providers (only for Network card) -->
          <div v-if="stat.latencyProviders" class="mb-4">
            <div class="grid grid-cols-3 gap-2">
              <div
                v-for="provider in stat.latencyProviders"
                :key="provider.name"
                class="flex flex-col items-center p-2 subcard rounded-lg"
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
                  <span v-if="!provider.loading" class="text-xs font-medium text-text-secondary">
                    {{ provider.latency.replace('ms', ' ms') }}
                  </span>
                  <div v-else class="w-3 h-3 border border-border border-t-info-500 rounded-full animate-spin"></div>
                </div>
              </div>
            </div>
          </div>

          <!-- Progress bar at bottom spanning full width -->
          <div v-if="stat.progress !== undefined">
            <div class="w-full bg-surface-tertiary rounded-full h-2">
              <div
                :class="[
                  'h-2 rounded-full transition-all duration-700',
                  loopIndex === 0 ? 'bg-warning-500' : 'bg-secondary-500'
                ]"
                :style="{ width: `${stat.progress}%` }"
              ></div>
            </div>
            <p class="text-xs text-text-secondary mt-1">
              {{ stat.progressLabel }}
            </p>
          </div>
          </div>
        </div>
      </div>

      <!-- Real-time Metrics Panel -->
      <div class="mb-8">
        <RealtimeMetricsPanel />
      </div>

      <!-- Bandwidth + Certificates - 2/3 + 1/3 -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-8">
        <div class="lg:col-span-2">
          <BandwidthTrendCard />
        </div>
        <CertExpiryCard />
      </div>

      <!-- Live Activity + Security Events - Side by Side -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
        <LiveActivityCard />
        <SecurityEventsCard />
      </div>

      <!-- Enhanced Quick Actions -->
      <div class="mb-8">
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
            to="/users"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-secondary-600 rounded-xl text-white">
                  <UserPlusIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Add User</h4>
                  <p class="text-sm text-text-secondary">Create user account</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-secondary-500 mt-auto"></div>
          </router-link>

          <router-link
            to="/security/audit"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-primary-600 rounded-xl text-white">
                  <ShieldCheckIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Security Audit</h4>
                  <p class="text-sm text-text-secondary">Review security status</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500 mt-auto"></div>
          </router-link>

          <router-link
            to="/maintenance/backup"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-primary-600 rounded-xl text-white">
                  <ArchiveBoxIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Backups</h4>
                  <p class="text-sm text-text-secondary">Backup & restore</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500 mt-auto"></div>
          </router-link>

          <router-link
            to="/settings/updates"
            class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all cursor-pointer flex flex-col"
          >
            <div class="p-6 flex-grow">
              <div class="flex items-center space-x-4">
                <div class="p-3 bg-secondary-600 rounded-xl text-white">
                  <ArrowPathIcon class="h-6 w-6" />
                </div>
                <div>
                  <h4 class="text-lg font-semibold text-text">Updates</h4>
                  <p class="text-sm text-text-secondary">System & agent updates</p>
                </div>
              </div>
            </div>
            <div class="h-1 bg-secondary-500 mt-auto"></div>
          </router-link>
        </div>
      </div>

    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { apiRequest } from '@/config/api.js'
import { useWebSocket } from '@/composables/useWebSocket'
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
  QuestionMarkCircleIcon,
  BoltIcon,
  CpuChipIcon,
  CircleStackIcon,
  BuildingOffice2Icon,
  ArchiveBoxIcon,
  ArrowPathIcon,
} from '@heroicons/vue/24/outline'

import RealtimeMetricsPanel from '@/components/dashboard/RealtimeMetricsPanel.vue'
import RealtimeAlertsPanel from '@/components/dashboard/RealtimeAlertsPanel.vue'
import LiveActivityCard from '@/components/dashboard/LiveActivityCard.vue'
import BandwidthTrendCard from '@/components/dashboard/BandwidthTrendCard.vue'
import SecurityEventsCard from '@/components/dashboard/SecurityEventsCard.vue'
import CertExpiryCard from '@/components/dashboard/CertExpiryCard.vue'
import SystemHealthGauge from '@/components/charts/SystemHealthGauge.vue'
import SitesLatencyMiniChart from '@/components/charts/SitesLatencyMiniChart.vue'
import { useHybridMetrics } from '@/composables/useHybridMetrics'
import { useTheme } from '@/composables/useTheme'
import { API_ENDPOINTS, buildApiUrl, getAPIBaseURL } from '@/config/api'
import sslConfigAPI from '@/services/sslConfigApi'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'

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
  isConnecting, // Loading state for initial data fetch
  connect,
  dataSourceInfo, // Hybrid-specific: track data sources
  systemHealth,   // Combined health from both sources
  agentMetrics    // Direct access to agent metrics
} = useHybridMetrics()

// Theme
const { isDark } = useTheme()

// Router
const router = useRouter()

// Refresh functionality
const isRefreshing = ref(false)

// Security badge count for header
const securityBadgeCount = ref(0)

function formatSecurityCount(count) {
  if (count >= 1000000) return (count / 1000000).toFixed(1) + 'M'
  if (count >= 1000) return (count / 1000).toFixed(1) + 'k'
  return String(count)
}

async function loadSecurityBadge() {
  try {
    const agents = await apiRequest('/api/servers')
    if (!Array.isArray(agents)) return
    let total = 0
    for (const agent of agents) {
      try {
        const resp = await apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/decision-statistics`)
        total += resp?.total_active || resp?.total_decisions || resp?.count || 0
      } catch { /* skip */ }
    }
    securityBadgeCount.value = total
  } catch { /* ignore */ }
}

// Get agentSummary from agentMetrics for the standalone VPN Status card
const agentSummary = computed(() => agentMetrics.value?.summary?.value)

// VPN Endpoints (total interfaces)
const vpnEndpoints = computed(() => {
  return agentSummary.value?.total_interfaces || 0
})

// Running interfaces
const interfacesRunning = computed(() => {
  return vpnEndpoints.value
})

// VPN breakdown for mini cards
const vpnBreakdown = computed(() => {
  if (!agentSummary.value) {
    return { total: 0, wireguard: 0, openvpn: 0, ipsec: 0 }
  }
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

// IPSec Provider Stats
const ipsecProviderStats = computed(() => {
  return {
    connections: agentSummary.value?.ipsec_connections_connected || 0,
    totalConnections: agentSummary.value?.ipsec_connections_total || 0,
    connected: agentSummary.value?.ipsec_exits_connected || 0,
    healthy: agentSummary.value?.ipsec_exits_healthy || 0,
    total: agentSummary.value?.ipsec_exits_total || 0
  }
})

// VPN Provider Peers Statistics (WireGuard overlay exit points)
const vpnProviderStats = computed(() => {
  return {
    users: agentSummary.value?.connected_users || 0,
    totalUsers: agentSummary.value?.total_users || 0,
    connected: agentSummary.value?.vpn_provider_peers_connected || 0,
    healthy: agentSummary.value?.vpn_provider_peers_healthy || 0,
    total: agentSummary.value?.vpn_provider_peers_total || 0
  }
})

// OpenVPN Provider Stats
const openvpnProviderStats = computed(() => {
  return {
    clients: agentSummary.value?.openvpn_clients_connected || 0,
    totalClients: agentSummary.value?.openvpn_clients_total || 0,
    connected: agentSummary.value?.openvpn_exits_connected || 0,
    healthy: agentSummary.value?.openvpn_exits_healthy || 0,
    total: agentSummary.value?.openvpn_exits_total || 0
  }
})

// Removed broken database API - using agentSummary for accurate counts

// Handle stat card clicks
const handleStatCardClick = (stat: any, index: number) => {
  // Active Sites card (index 0) -> navigate to /sites
  if (index === 0) {
    router.push('/sites')
  }
  // VPN Status card -> navigate to /interfaces
  else if (stat.name === 'VPN Status') {
    router.push('/interfaces')
  }
}

// Legacy fallback data - now using hybrid metrics for accurate VPN data
const staticVpnData = ref({ connected_peers: 0, total_peers: 0 })

// SSL Health Status
const sslHealth = ref('valid') // valid, expires_warning, expires_soon, invalid, no_certificate
const sslDaysRemaining = ref<number | null>(null) // Days until SSL certificate expires

// System Health Gauge values
const gaugeCpuUsage = computed(() => {
  return currentMetrics.value?.system?.cpu_usage || 0
})

const gaugeMemoryUsage = computed(() => {
  return currentMetrics.value?.system?.memory_usage || 0
})

const gaugeVpnHealth = computed(() => {
  // Calculate VPN health based on connected/total ratio and service status
  const agentSummary = agentMetrics.value?.summary?.value
  if (!agentSummary) return 0

  const connectedAgents = currentMetrics.value?.system?.connected_agents || 0
  const totalInterfaces = agentSummary.total_interfaces || 0
  const connectedPeers = agentSummary.connected_peers || 0
  const totalPeers = agentSummary.total_peers || 1

  // VPN health score:
  // - 50% based on agent connectivity
  // - 50% based on peer connectivity ratio
  let health = 0

  // Agent connectivity (50%)
  if (connectedAgents > 0) {
    health += 50
  }

  // Peer connectivity ratio (50%)
  if (totalPeers > 0) {
    const peerRatio = (connectedPeers / totalPeers) * 50
    health += peerRatio
  } else if (totalInterfaces > 0) {
    // If no peers but interfaces exist, give partial credit
    health += 25
  }

  return Math.round(health)
})

const gaugeSslHealth = computed(() => {
  // SSL health based on certificate validity and days until expiry
  // 100% = valid with 30+ days, scales down as expiry approaches
  const status = sslHealth.value
  if (status === 'valid') return 100
  if (status === 'expires_warning') return 70  // 7-30 days
  if (status === 'expires_soon') return 40     // < 7 days
  if (status === 'invalid') return 10
  if (status === 'no_certificate') return 0
  return 0
})

const gaugeMetricsFlow = computed(() => {
  // Metrics flow health based on seconds since last update
  const vpnAggregated = agentMetrics.value?.aggregatedVpn?.value
  if (!vpnAggregated?.metrics_flow) return 0

  let secondsSince = vpnAggregated.metrics_flow.seconds_since_update

  // If we have last_update_time, calculate locally for accuracy
  if (vpnAggregated.metrics_flow.last_update_time) {
    const lastUpdateTime = new Date(vpnAggregated.metrics_flow.last_update_time)
    const now = new Date()
    secondsSince = Math.floor((now - lastUpdateTime) / 1000)
  }

  // Health score: 100% at 0s, decreasing as delay increases
  if (secondsSince <= 5) return 100
  if (secondsSince <= 10) return 90
  if (secondsSince <= 20) return 80
  if (secondsSince <= 30) return 70
  if (secondsSince <= 60) return 50
  if (secondsSince <= 120) return 30
  return 10
})

// Reactive stats - connected to real metrics
const stats = ref([
  {
    name: 'Sites',
    value: computed(() => {
      // Sites shows healthy/total servers
      return `${healthyServers.value}/${recentServers.value.length}`
    }),
    change: null,
    changeType: 'increase',
    icon: ServerIcon
  },
  {
    name: 'VPN Status',
    // Show both VPN Endpoints and Connected Users (using agentSummary)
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
    // Running/active interfaces count (for top-right display)
    interfacesRunning: computed(() => {
      // Use same data source as vpnEndpoints for consistency
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary?.total_interfaces !== undefined) {
        // All configured interfaces are considered running
        return agentSummary.total_interfaces
      }
      // Fallback to Gateway WebSocket data
      const gatewayVpnInterfaces = vpnMetrics.value?.vpn_interfaces || vpnMetrics.value?.interfaces || []
      return gatewayVpnInterfaces.length
    }),
    connectedUsers: computed(() => {
      // Prioritize Agent database data for accurate peer count
      // CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits + IPSec connections
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary) {
        const wgClients = agentSummary.connected_users || 0
        const ovpnClients = agentSummary.openvpn_clients_connected || 0
        const wgExits = agentSummary.vpn_provider_peers_connected || 0
        const ovpnExits = agentSummary.openvpn_exits_connected || 0
        const ipsecConns = agentSummary.ipsec_connections_connected || 0
        return wgClients + ovpnClients + wgExits + ovpnExits + ipsecConns
      }

      // Fallback to Gateway/performance metrics
      return performanceMetrics.value?.vpn?.connections || vpnMetrics.value?.connected_peers || 0
    }),
    // Total users/connections count
    totalUsers: computed(() => {
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary) {
        const wgClients = agentSummary.total_users || 0
        const ovpnClients = agentSummary.openvpn_clients_total || 0
        const wgExits = agentSummary.vpn_provider_peers_total || 0
        const ovpnExits = agentSummary.openvpn_exits_total || 0
        const ipsecConnsTotal = agentSummary.ipsec_connections_total || 0
        return wgClients + ovpnClients + wgExits + ovpnExits + ipsecConnsTotal
      }
      return 0
    }),
    // VPN breakdown for mini cards (using agentSummary)
    vpnBreakdown: computed(() => {
      // Use Agent database data first - it has the proper protocol breakdown
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary) {
        const wireguardCount = agentSummary.wireguard_endpoints || 0
        const openvpnCount = agentSummary.openvpn_endpoints || 0
        const ipsecCount = agentSummary.ipsec_endpoints || 0
        const total = wireguardCount + openvpnCount + ipsecCount

        if (total > 0) {
          return {
            total: total,
            wireguard: wireguardCount,
            openvpn: openvpnCount,
            ipsec: ipsecCount
          }
        }
      }

      return { total: 0, wireguard: 0, openvpn: 0, ipsec: 0 }
    }),
    // VPN Provider Peers Statistics (overlay exit points)
    vpnProviderStats: computed(() => {
      const agentSummary = agentMetrics.value?.summary?.value

      // VPN Provider Peers (from overlay provider interfaces)
      const vpnProviderConnected = agentSummary?.vpn_provider_peers_connected || 0
      const vpnProviderHealthy = agentSummary?.vpn_provider_peers_healthy || 0
      const vpnProviderTotal = agentSummary?.vpn_provider_peers_total || 0

      // User peers (from overlay client interfaces)
      const connectedUsers = agentSummary?.connected_users || 0
      const totalUsers = agentSummary?.total_users || 0

      return {
        users: connectedUsers,
        totalUsers: totalUsers,
        connected: vpnProviderConnected,
        healthy: vpnProviderHealthy,
        total: vpnProviderTotal
      }
    }),
    // OpenVPN Provider Stats (separate from WireGuard)
    openvpnProviderStats: computed(() => {
      const agentSummary = agentMetrics.value?.summary?.value

      // OpenVPN clients
      const openvpnClientsConnected = agentSummary?.openvpn_clients_connected || 0
      const openvpnClientsTotal = agentSummary?.openvpn_clients_total || 0

      // OpenVPN overlay exit points
      const openvpnExitsConnected = agentSummary?.openvpn_exits_connected || 0
      const openvpnExitsHealthy = agentSummary?.openvpn_exits_healthy || 0
      const openvpnExitsTotal = agentSummary?.openvpn_exits_total || 0

      return {
        clients: openvpnClientsConnected,
        totalClients: openvpnClientsTotal,
        connected: openvpnExitsConnected,
        healthy: openvpnExitsHealthy,
        total: openvpnExitsTotal
      }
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

      // DEBUG: Log memory value in DashboardView Systems Health Card
      if (memory > 1000) {
        console.error('[BUG] DashboardView Systems Health Card - memory overflow:', {
          memory_value: memory,
          currentMetrics_system: currentMetrics.value?.system,
          memory_usage: currentMetrics.value?.system?.memory_usage,
          memory_total: currentMetrics.value?.system?.memory_total,
          full_metrics: currentMetrics.value
        })
      }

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

      // SSL Health - show days remaining with color coding
      let sslStatusText = 'N/A'
      let sslHealthStatus = 'unknown'
      const days = sslDaysRemaining.value

      if (sslStatus === 'invalid') {
        sslStatusText = 'Invalid'
        sslHealthStatus = 'error'
      } else if (sslStatus === 'no_certificate') {
        sslStatusText = 'No Cert'
        sslHealthStatus = 'error'
      } else if (days !== null) {
        // Show days remaining with appropriate color
        sslStatusText = `${days}d`
        if (days < 5) {
          sslHealthStatus = 'error'      // Red: < 5 days
        } else if (days < 10) {
          sslHealthStatus = 'warning'    // Yellow: < 10 days
        } else {
          sslHealthStatus = 'good'       // Green: >= 10 days
        }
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
      // FIX: Calculate seconds_since_update locally based on last_update_time
      // This prevents stale values when API requests fail or are delayed
      const vpnAggregated = agentMetrics.value?.aggregatedVpn?.value
      let metricsFlowStatus = 'unknown'
      let metricsFlowValue = 'N/A'

      if (vpnAggregated?.metrics_flow) {
        // Calculate real seconds since update based on last_update_time
        // This is more accurate than using the pre-calculated server value
        // which can become stale if API requests fail
        let secondsSince = vpnAggregated.metrics_flow.seconds_since_update

        // If we have last_update_time, calculate locally for accuracy
        if (vpnAggregated.metrics_flow.last_update_time) {
          const lastUpdateTime = new Date(vpnAggregated.metrics_flow.last_update_time)
          const now = new Date()
          secondsSince = Math.floor((now - lastUpdateTime) / 1000)
        }

        // Consider healthy if seconds_since is reasonable (under 30s)
        const isHealthy = secondsSince <= 30

        if (isHealthy && secondsSince <= 30) {
          metricsFlowStatus = 'good'
          metricsFlowValue = `${secondsSince}s ago`
        } else if (secondsSince > 30 && secondsSince <= 120) {
          // Recently disconnected but may be recovering
          metricsFlowStatus = 'warning'
          metricsFlowValue = `${secondsSince}s ago`
        } else {
          metricsFlowStatus = 'error'
          metricsFlowValue = 'Disconnected'
        }
      } else if (isConnecting.value) {
        // Still loading initial data after restart
        metricsFlowStatus = 'warning'
        metricsFlowValue = 'Initializing...'
      } else if (!vpnAggregated) {
        // No data yet but not loading - waiting for first metrics
        metricsFlowStatus = 'warning'
        metricsFlowValue = 'Waiting for data...'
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
    const data = await apiRequest('/api/v1/latency')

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
  // Initial fetch of latency data
  updateLatencyData()

  // Update every 30 seconds (includes sites latency chart)
  const latencyInterval = setInterval(() => {
    updateLatencyData()
    loadSitesLatencyHistory()
  }, 30000)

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
    // CONSOLIDATED: WG clients + OVPN clients + WG exits + OVPN exits
    const agentSummary = agentMetrics.value?.summary?.value
    const wgClients = agentSummary?.connected_users || 0
    const ovpnClients = agentSummary?.openvpn_clients_connected || 0
    const wgExits = agentSummary?.vpn_provider_peers_connected || 0
    const ovpnExits = agentSummary?.openvpn_exits_connected || 0
    server.users = wgClients + ovpnClients + wgExits + ovpnExits || performanceMetrics.value?.vpn?.connections || 0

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
    const data = await apiRequest('/api/dashboard/stats')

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

// Health ranking data for Site Health card
const healthRankingData = ref([])
const healthRankingLoading = ref(false)

// Latency history for mini chart in Sites card
const sitesLatencyHistory = ref([])

// Per-agent latency history for individual agent lines in Sites card mini chart
const dashboardAgentLatencyData = ref<Record<string, any[]>>({})

// Transform per-agent latency data into series format for the mini chart
const dashboardAgentSeries = computed(() => {
  const entries = Object.entries(dashboardAgentLatencyData.value)
  if (entries.length <= 1) return [] // Only show per-agent lines when there are 2+ agents
  return entries
    .filter(([_, data]) => data && data.length > 0)
    .map(([agentId, data]) => ({
      name: agentId,
      data: data
    }))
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

// Healthy/Degraded server counts
const healthyServers = computed(() => {
  return recentServers.value.filter(server => server.status === 'online').length
})

const degradedServers = computed(() => {
  return recentServers.value.filter(server => server.status !== 'online').length
})

const connectedServers = computed(() => {
  return recentServers.value.filter(server => server.status === 'online').length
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

// Load per-agent latency data for Sites card multi-agent mini chart
const loadDashboardAgentLatencyData = async () => {
  const onlineServers = recentServers.value.filter(s => s.status === 'online')
  await Promise.all(onlineServers.map(async (server) => {
    try {
      const response = await apiRequest(`/api/v1/sites/latency/summary?agent_id=${server.id}`)
      if (response?.data_points && response.data_points.length > 0) {
        dashboardAgentLatencyData.value[server.id] = response.data_points
      }
    } catch {
      // Silently skip agents with no latency data
    }
  }))
}

// Load SSL health status
const loadSSLHealth = async () => {
  try {
    const certificateStatus = await sslConfigAPI.getCertificateStatus()
    if (certificateStatus) {
      sslDaysRemaining.value = certificateStatus.daysUntilExpiry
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
      sslDaysRemaining.value = null
    }
  } catch (error) {
    console.warn('SSL health check failed:', error)
    sslHealth.value = 'no_certificate'
    sslDaysRemaining.value = null
  }
}

const loadServersData = async () => {
  try {
    const data = await apiRequest('/api/agents')

    // Transform agent data to server format using hybrid metrics
    if (Array.isArray(data) && data.length > 0) {
      recentServers.value = data.map((agent: any) => {
        // CONSOLIDATED: WG clients + OVPN clients + WG exits + OVPN exits
        const agentSummary = agentMetrics.value?.summary?.value
        const wgClients = agentSummary?.connected_users || 0
        const ovpnClients = agentSummary?.openvpn_clients_connected || 0
        const wgExits = agentSummary?.vpn_provider_peers_connected || 0
        const ovpnExits = agentSummary?.openvpn_exits_connected || 0
        const vpnConnections = wgClients + ovpnClients + wgExits + ovpnExits

        return {
          id: agent.id,
          name: agent.id,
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
      // CONSOLIDATED: WG clients + OVPN clients + WG exits + OVPN exits
      const agentSummary = agentMetrics.value?.summary?.value
      const wgClients = agentSummary?.connected_users || 0
      const ovpnClients = agentSummary?.openvpn_clients_connected || 0
      const wgExits = agentSummary?.vpn_provider_peers_connected || 0
      const ovpnExits = agentSummary?.openvpn_exits_connected || 0
      const vpnConnections = wgClients + ovpnClients + wgExits + ovpnExits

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

// Live agent connect/disconnect updates via WebSocket
const { on: onWsMessage } = useWebSocket()
let unsubServerCount: (() => void) | null = null

onMounted(() => {
  // Load real data from API Gateway (WebSocket managed globally by App.vue)
  loadDashboardStats()
  loadServersData()
  loadHealthRankingData() // Load health ranking for Site Health card
  loadSitesLatencyHistory() // Load latency summary for mini chart

  // Load SSL health status
  loadSSLHealth()

  // Load security badge count
  loadSecurityBadge()
  setInterval(loadSecurityBadge, 60000)

  // Load per-agent latency data once servers are available
  watch(() => recentServers.value.length, (len) => {
    if (len > 0) loadDashboardAgentLatencyData()
  }, { immediate: true })

  // Refresh latency chart data every 30 seconds
  setInterval(() => {
    loadSitesLatencyHistory()
    loadDashboardAgentLatencyData()
  }, 30000)

  // Update server list every 30 seconds with hybrid data
  setInterval(() => {
    if (currentMetrics.value?.system) {
      updateServerListFromMetrics(currentMetrics.value)
    }
  }, 30000)

  // Initialize network activity with system data
  updateNetworkActivityFallback()
  setInterval(updateNetworkActivityFallback, 30000)

  // Listen for agent connect/disconnect events to update site cards live
  unsubServerCount = onWsMessage('server_count_update', (data: any) => {
    const connectedIds = new Set(data.connected_ids || [])
    const agentVersions = data.agent_versions || {}
    // Update each server's status and version in-place for instant UI reactivity
    for (const server of recentServers.value) {
      server.status = connectedIds.has(server.id) ? 'online' : 'offline'
      if (agentVersions[server.id]) {
        server.version = agentVersions[server.id].version
        server.build_number = agentVersions[server.id].build_number
      }
    }
    // Refresh health ranking since connection state affects health
    loadHealthRankingData()
  })
})

onUnmounted(() => {
  if (unsubServerCount) {
    unsubServerCount()
  }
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
