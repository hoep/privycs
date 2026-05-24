<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-proto-openvpn-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  IPSec Overlay
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage IPSec VPN providers and exit points
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Tab Navigation -->
      <div class="border-b border-border mb-8">
        <nav class="-mb-px flex space-x-8">
          <button
            @click="activeTab = 'providers'"
            :class="[
              activeTab === 'providers'
                ? 'border-proto-openvpn-500 text-proto-openvpn-600 dark:text-proto-openvpn-400'
                : 'border-transparent text-text-secondary hover:text-text hover:border-border',
              'whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm'
            ]"
          >
            Providers
          </button>
          <button
            @click="activeTab = 'exits'"
            :class="[
              activeTab === 'exits'
                ? 'border-proto-openvpn-500 text-proto-openvpn-600 dark:text-proto-openvpn-400'
                : 'border-transparent text-text-secondary hover:text-text hover:border-border',
              'whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm'
            ]"
          >
            Exit Points
          </button>
          <button
            @click="activeTab = 'clients'"
            :class="[
              activeTab === 'clients'
                ? 'border-proto-openvpn-500 text-proto-openvpn-600 dark:text-proto-openvpn-400'
                : 'border-transparent text-text-secondary hover:text-text hover:border-border',
              'whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm'
            ]"
          >
            Clients
          </button>
        </nav>
      </div>

      <!-- Providers Tab -->
      <div v-show="activeTab === 'providers'">
        <!-- Provider Stats -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Providers</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ providers.length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-proto-openvpn-100 dark:bg-proto-openvpn-900/30 rounded-lg">
                    <BuildingOfficeIcon class="h-7 w-7 text-proto-openvpn-600 dark:text-proto-openvpn-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Configured VPN providers</p>
            </div>
            <div class="h-1 bg-proto-openvpn-500"></div>
          </div>

          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ providers.filter(p => p.is_active).length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Enabled providers</p>
            </div>
            <div class="h-1 bg-success-500"></div>
          </div>

          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Exit Points</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ exits.length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30 rounded-lg">
                    <GlobeAltIcon class="h-7 w-7 text-proto-ipsec-600 dark:text-proto-ipsec-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Configured exit nodes</p>
            </div>
            <div class="h-1 bg-proto-ipsec-500"></div>
          </div>
        </div>

        <!-- Add Provider Button -->
        <div class="flex justify-end mb-6">
          <button
            @click="showAddProviderModal = true"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
          >
            <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
            Add Provider
          </button>
        </div>

        <!-- Providers List -->
        <div class="card">
          <div class="p-6 border-b border-border">
            <h3 class="text-lg font-semibold text-text">VPN Providers</h3>
            <p class="mt-1 text-sm text-text-secondary">Configure IPSec/IKEv2 VPN providers for overlay routing</p>
          </div>

          <div v-if="loadingProviders" class="p-12 text-center">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-proto-openvpn-600 border-r-transparent"></div>
          </div>

          <div v-else-if="providers.length === 0" class="p-12 text-center">
            <BuildingOfficeIcon class="mx-auto h-12 w-12 text-text-secondary" />
            <h3 class="mt-2 text-sm font-medium text-text">No providers</h3>
            <p class="mt-1 text-sm text-text-secondary">Add an IPSec VPN provider to get started.</p>
          </div>

          <div v-else class="divide-y divide-border">
            <div v-for="provider in providers" :key="provider.id" class="p-6 hover:bg-surface-secondary transition-colors">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <div class="w-12 h-12 bg-proto-openvpn-100 dark:bg-proto-openvpn-900/30 rounded-lg flex items-center justify-center">
                    <StrongSwanIcon class="w-6 h-6 text-proto-openvpn-600 dark:text-proto-openvpn-400" />
                  </div>
                  <div>
                    <h4 class="text-lg font-semibold text-text">{{ provider.name }}</h4>
                    <p class="text-sm text-text-secondary">{{ provider.provider_type }} - {{ provider.auth_method }}</p>
                    <div class="flex items-center mt-1 space-x-3">
                      <span v-if="provider.is_active" class="inline-flex items-center text-xs text-success-600 dark:text-success-400">
                        <CheckCircleIcon class="h-4 w-4 mr-1" />
                        Active
                      </span>
                      <span v-else class="inline-flex items-center text-xs text-text-secondary">
                        <XCircleIcon class="h-4 w-4 mr-1" />
                        Inactive
                      </span>
                      <span class="text-xs text-text-secondary">
                        {{ getProviderExitCount(provider.id) }} exit{{ getProviderExitCount(provider.id) !== 1 ? 's' : '' }}
                      </span>
                    </div>
                  </div>
                </div>
                <div class="flex items-center space-x-2">
                  <button
                    @click="editProvider(provider)"
                    class="inline-flex items-center rounded-md bg-surface px-2.5 py-1.5 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary"
                  >
                    <PencilIcon class="h-4 w-4 mr-1" />
                    Edit
                  </button>
                  <button
                    @click="confirmDeleteProvider(provider)"
                    class="inline-flex items-center rounded-md bg-danger-100 dark:bg-danger-900/30 px-2.5 py-1.5 text-xs font-medium text-danger-700 dark:text-danger-400 hover:bg-danger-200"
                  >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Exits Tab -->
      <div v-show="activeTab === 'exits'">
        <!-- Exit Stats -->
        <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Exits</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ exits.length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                    <GlobeAltIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Configured exits</p>
            </div>
            <div class="h-1 bg-info-500"></div>
          </div>

          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ exits.filter(e => e.is_active).length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                    <SignalIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Active tunnels</p>
            </div>
            <div class="h-1 bg-success-500"></div>
          </div>

          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Healthy</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ exits.filter(e => e.health_status === 'healthy').length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                    <HeartIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Passing health checks</p>
            </div>
            <div class="h-1 bg-success-500"></div>
          </div>

          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Offline</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ exits.filter(e => e.health_status === 'offline' || e.health_status === 'unhealthy').length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-danger-100 dark:bg-danger-900/30 rounded-lg">
                    <ExclamationCircleIcon class="h-7 w-7 text-danger-600 dark:text-danger-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Failing health checks</p>
            </div>
            <div class="h-1 bg-danger-500"></div>
          </div>
        </div>

        <!-- Add Exit Button -->
        <div class="flex justify-end mb-6">
          <button
            @click="showAddExitModal = true"
            :disabled="providers.length === 0"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
            Add Exit
          </button>
        </div>

        <!-- Exits List -->
        <div class="card">
          <div class="p-6 border-b border-border">
            <h3 class="text-lg font-semibold text-text">Exit Points</h3>
            <p class="mt-1 text-sm text-text-secondary">IPSec tunnel exit nodes with network namespace isolation</p>
          </div>

          <div v-if="loadingExits" class="p-12 text-center">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-info-600 border-r-transparent"></div>
          </div>

          <div v-else-if="exits.length === 0" class="p-12 text-center">
            <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
            <h3 class="mt-2 text-sm font-medium text-text">No exit points</h3>
            <p class="mt-1 text-sm text-text-secondary">Add a provider first, then create exit points.</p>
          </div>

          <div v-else class="divide-y divide-border">
            <div v-for="exit in exits" :key="exit.id" class="p-6 hover:bg-surface-secondary transition-colors">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <div :class="[
                    exit.health_status === 'healthy' ? 'bg-success-100 dark:bg-success-900/30' :
                    exit.health_status === 'offline' ? 'bg-danger-100 dark:bg-danger-900/30' :
                    'bg-surface-tertiary dark:bg-surface-tertiary',
                    'w-12 h-12 rounded-lg flex items-center justify-center'
                  ]">
                    <GlobeAltIcon :class="[
                      exit.health_status === 'healthy' ? 'text-success-600 dark:text-success-400' :
                      exit.health_status === 'offline' ? 'text-danger-600 dark:text-danger-400' :
                      'text-text-secondary dark:text-text-tertiary',
                      'w-6 h-6'
                    ]" />
                  </div>
                  <div>
                    <h4 class="text-lg font-semibold text-text">{{ exit.exit_name }}</h4>
                    <p class="text-sm text-text-secondary">
                      {{ getProviderName(exit.provider_id) }} - {{ exit.server_address }}
                    </p>
                    <div class="flex items-center mt-1 space-x-3">
                      <span :class="getHealthBadgeClass(exit.health_status)" class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium">
                        <span class="mr-1.5 h-1.5 w-1.5 rounded-full" :class="getHealthDotClass(exit.health_status)"></span>
                        {{ exit.health_status || 'unknown' }}
                      </span>
                      <span v-if="exit.network_namespace" class="text-xs text-text-secondary font-mono">
                        {{ exit.network_namespace }}
                      </span>
                      <span v-if="exit.country_code" class="text-xs text-text-secondary">
                        {{ exit.country_code }}
                      </span>
                    </div>
                  </div>
                </div>
                <div class="flex items-center space-x-2">
                  <button
                    v-if="!exit.is_active"
                    @click="connectExit(exit)"
                    class="inline-flex items-center rounded-md bg-success-100 dark:bg-success-900/30 px-2.5 py-1.5 text-xs font-medium text-success-700 dark:text-success-400 hover:bg-success-200"
                  >
                    <PlayIcon class="h-4 w-4 mr-1" />
                    Connect
                  </button>
                  <button
                    v-else
                    @click="disconnectExit(exit)"
                    class="inline-flex items-center rounded-md bg-warning-100 dark:bg-warning-900/30 px-2.5 py-1.5 text-xs font-medium text-warning-700 dark:text-warning-400 hover:bg-warning-200"
                  >
                    <StopIcon class="h-4 w-4 mr-1" />
                    Disconnect
                  </button>
                  <button
                    @click="confirmDeleteExit(exit)"
                    class="inline-flex items-center rounded-md bg-danger-100 dark:bg-danger-900/30 px-2.5 py-1.5 text-xs font-medium text-danger-700 dark:text-danger-400 hover:bg-danger-200"
                  >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Clients Tab -->
      <div v-show="activeTab === 'clients'">
        <!-- Client Stats -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Clients</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ clientConnections.length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30 rounded-lg">
                    <DevicePhoneMobileIcon class="h-7 w-7 text-proto-ipsec-600 dark:text-proto-ipsec-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">IPSec client connections</p>
            </div>
            <div class="h-1 bg-proto-ipsec-500"></div>
          </div>

          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Routed</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ clientConnections.filter(c => c.routing_assigned).length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                    <ArrowsRightLeftIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Assigned to overlay exits</p>
            </div>
            <div class="h-1 bg-success-500"></div>
          </div>

          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ clientConnections.filter(c => c.is_connected).length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                    <SignalIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Active connections</p>
            </div>
            <div class="h-1 bg-info-500"></div>
          </div>
        </div>

        <!-- Client Connections List -->
        <div class="card">
          <div class="p-6 border-b border-border flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Client Connections</h3>
              <p class="mt-1 text-sm text-text-secondary">IPSec/IKEv2 client connections with overlay routing and mobile profiles</p>
            </div>
            <button
              @click="openAddClientModal"
              class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
            >
              <PlusIcon class="h-4 w-4 mr-1.5" />
              Add Client
            </button>
          </div>

          <div v-if="loadingClients" class="p-12 text-center">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-proto-ipsec-600 border-r-transparent"></div>
          </div>

          <div v-else-if="clientConnections.length === 0" class="p-12 text-center">
            <DevicePhoneMobileIcon class="mx-auto h-12 w-12 text-text-secondary" />
            <h3 class="mt-2 text-sm font-medium text-text">No client connections</h3>
            <p class="mt-1 text-sm text-text-secondary">Add a client connection to get started with mobile device provisioning.</p>
            <button
              @click="openAddClientModal"
              class="mt-4 inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
            >
              <PlusIcon class="h-4 w-4 mr-1.5" />
              Add Client
            </button>
          </div>

          <div v-else class="divide-y divide-border">
            <div v-for="conn in clientConnections" :key="conn.id" class="p-6 hover:bg-surface-secondary transition-colors">
              <div class="flex items-start justify-between">
                <div class="flex items-center space-x-4">
                  <PeerAvatar :peer-type="conn.device_type || 'mobile'" :size="'lg'" />
                  <div>
                    <div class="flex items-center gap-2">
                      <h4 class="text-lg font-semibold text-text">{{ conn.connection_name }}</h4>
                      <button @click="openEditClientModal(conn)" class="text-text-tertiary hover:text-primary-600 transition-colors" title="Edit client">
                        <PencilIcon class="h-4 w-4" />
                      </button>
                    </div>
                    <p class="text-sm text-text-secondary">
                      {{ conn.remote_address || 'No remote address' }}
                      <span v-if="conn.virtual_ip" class="ml-2 font-mono text-xs bg-surface-tertiary px-1.5 py-0.5 rounded">{{ conn.virtual_ip }}</span>
                    </p>
                    <div class="flex items-center mt-1 space-x-3">
                      <span v-if="conn.is_connected" class="inline-flex items-center text-xs text-success-600 dark:text-success-400">
                        <CheckCircleIcon class="h-4 w-4 mr-1" />
                        Connected
                      </span>
                      <span v-else class="inline-flex items-center text-xs text-text-secondary">
                        <XCircleIcon class="h-4 w-4 mr-1" />
                        Disconnected
                      </span>
                      <span v-if="conn.routing_assigned" class="inline-flex items-center text-xs text-info-600 dark:text-info-400">
                        <ArrowsRightLeftIcon class="h-3.5 w-3.5 mr-1" />
                        {{ conn.routing_exit_name || 'Routed' }}
                      </span>
                    </div>
                  </div>
                </div>
                <div class="flex flex-col items-end space-y-2">
                  <!-- Routing Controls -->
                  <div class="flex items-center space-x-2">
                    <select
                      v-model="conn.selectedExitId"
                      class="block rounded-lg border-0 py-1.5 px-2 text-xs text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background"
                    >
                      <option value="">Select exit...</option>
                      <option v-for="exit in healthyExits" :key="exit.id" :value="exit.id">
                        {{ exit.exit_name }} {{ exit.country_code ? `(${exit.country_code})` : '' }}
                      </option>
                    </select>
                    <button
                      v-if="!conn.routing_assigned"
                      @click="assignRouting(conn)"
                      :disabled="!conn.selectedExitId"
                      class="inline-flex items-center rounded-md bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30 px-2.5 py-1.5 text-xs font-medium text-proto-ipsec-700 dark:text-proto-ipsec-400 hover:bg-proto-ipsec-200 disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ArrowsRightLeftIcon class="h-4 w-4 mr-1" />
                      Route
                    </button>
                    <button
                      v-else
                      @click="removeRouting(conn)"
                      class="inline-flex items-center rounded-md bg-warning-100 dark:bg-warning-900/30 px-2.5 py-1.5 text-xs font-medium text-warning-700 dark:text-warning-400 hover:bg-warning-200"
                    >
                      <XCircleIcon class="h-4 w-4 mr-1" />
                      Unroute
                    </button>
                  </div>
                  <!-- Mobile Profile Downloads -->
                  <div class="flex items-center space-x-1">
                    <button
                      @click="downloadProfile(conn.id, 'ios')"
                      class="inline-flex items-center rounded-md bg-surface px-2 py-1 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary"
                      title="Download iOS profile"
                    >
                      iOS
                    </button>
                    <button
                      @click="downloadProfile(conn.id, 'android')"
                      class="inline-flex items-center rounded-md bg-surface px-2 py-1 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary"
                      title="Download Android profile"
                    >
                      Android
                    </button>
                    <button
                      @click="downloadProfile(conn.id, 'windows')"
                      class="inline-flex items-center rounded-md bg-surface px-2 py-1 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary"
                      title="Download Windows auto-setup (.cmd)"
                    >
                      Win
                    </button>
                    <button
                      @click="downloadProfile(conn.id, 'linux')"
                      class="inline-flex items-center rounded-md bg-surface px-2 py-1 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary"
                      title="Download Linux setup script (.sh)"
                    >
                      Linux
                    </button>
                    <button
                      @click="downloadProfile(conn.id, 'pkcs12')"
                      class="inline-flex items-center rounded-md bg-surface px-2 py-1 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary"
                      title="Download PKCS12 bundle"
                    >
                      P12
                    </button>
                  </div>
                </div>
              </div>

              <!-- Bypass Networks (expandable) -->
              <div v-if="conn.routing_assigned" class="mt-4 ml-16">
                <div class="flex items-center justify-between mb-2">
                  <p class="text-xs font-medium text-text-secondary uppercase">Bypass Networks (Split Tunneling)</p>
                  <button
                    @click="showBypassInput(conn)"
                    class="text-xs text-proto-ipsec-600 dark:text-proto-ipsec-400 hover:underline"
                  >
                    + Add Network
                  </button>
                </div>
                <div v-if="conn.showBypassForm" class="flex items-center space-x-2 mb-2">
                  <input
                    v-model="conn.newBypassNetwork"
                    type="text"
                    placeholder="e.g. 192.168.1.0/24"
                    class="block w-48 rounded-lg border-0 py-1 px-2 text-xs text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background font-mono"
                    @keyup.enter="addBypassNetwork(conn)"
                  />
                  <button
                    @click="addBypassNetwork(conn)"
                    class="text-xs text-success-600 hover:text-success-500"
                  >Save</button>
                  <button
                    @click="conn.showBypassForm = false"
                    class="text-xs text-text-secondary hover:text-text"
                  >Cancel</button>
                </div>
                <div v-if="conn.bypassNetworks && conn.bypassNetworks.length > 0" class="flex flex-wrap gap-1">
                  <span
                    v-for="bn in conn.bypassNetworks"
                    :key="bn.id"
                    class="inline-flex items-center rounded-full bg-surface-tertiary px-2.5 py-0.5 text-xs font-mono text-text"
                  >
                    {{ bn.network }}
                    <button
                      @click="removeBypassNetwork(conn, bn)"
                      class="ml-1 text-text-secondary hover:text-danger-500"
                    >&times;</button>
                  </span>
                </div>
                <p v-else class="text-xs text-text-secondary italic">No bypass networks configured</p>
              </div>

              <!-- Excluded Networks (client-side local routing via net_gateway) -->
              <div class="mt-3">
                <div class="flex items-center justify-between mb-1">
                  <label class="text-xs font-medium text-text">Excluded Networks</label>
                  <button
                    @click="conn.showExcludedForm = !conn.showExcludedForm"
                    class="text-xs text-warning-600 hover:text-warning-500 font-medium"
                  >
                    + Add Excluded
                  </button>
                </div>
                <div v-if="conn.showExcludedForm" class="flex items-center space-x-2 mb-2">
                  <input
                    v-model="conn.newExcludedNetwork"
                    type="text"
                    placeholder="e.g. 10.0.0.0/8"
                    class="block w-48 rounded-lg border-0 py-1 px-2 text-xs text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-warning-600 bg-background font-mono"
                    @keyup.enter="addExcludedNetwork(conn)"
                  />
                  <button
                    @click="addExcludedNetwork(conn)"
                    class="text-xs text-success-600 hover:text-success-500"
                  >Save</button>
                  <button
                    @click="conn.showExcludedForm = false"
                    class="text-xs text-text-secondary hover:text-text"
                  >Cancel</button>
                </div>
                <div v-if="conn.excludedNetworks && conn.excludedNetworks.length > 0" class="flex flex-wrap gap-1">
                  <span
                    v-for="en in conn.excludedNetworks"
                    :key="en.id"
                    class="inline-flex items-center rounded-full bg-warning-100 dark:bg-warning-900/20 px-2.5 py-0.5 text-xs font-mono text-warning-800 dark:text-warning-300"
                  >
                    {{ en.network }}
                    <button
                      @click="removeExcludedNetwork(conn, en)"
                      class="ml-1 text-warning-500 hover:text-danger-500"
                    >&times;</button>
                  </span>
                </div>
                <p v-else class="text-xs text-text-secondary italic">No excluded networks (all traffic through VPN)</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Add Provider Modal -->
    <TransitionRoot as="template" :show="showAddProviderModal">
      <Dialog as="div" class="relative z-50" @close="showAddProviderModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-border bg-opacity-75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-proto-openvpn-100 dark:bg-proto-openvpn-900/30">
                    <BuildingOfficeIcon class="h-6 w-6 text-proto-openvpn-600" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">Add IPSec Provider</DialogTitle>
                  </div>
                </div>

                <div class="mt-6 space-y-4">
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Provider Name</label>
                    <input v-model="newProvider.name" type="text" placeholder="e.g., Mullvad IPSec" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-openvpn-600 bg-background" />
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Provider Type</label>
                    <select v-model="newProvider.provider_type" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-openvpn-600 bg-background">
                      <option value="mullvad">Mullvad</option>
                      <option value="nordvpn">NordVPN</option>
                      <option value="custom">Custom</option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Auth Method</label>
                    <select v-model="newProvider.auth_method" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-openvpn-600 bg-background">
                      <option value="psk">Pre-Shared Key</option>
                      <option value="pubkey">Certificate</option>
                      <option value="eap-mschapv2">EAP-MSCHAPv2</option>
                    </select>
                  </div>
                  <div v-if="newProvider.auth_method === 'psk'">
                    <label class="block text-sm font-medium text-text mb-1">Pre-Shared Key</label>
                    <input v-model="newProvider.psk" type="password" placeholder="Enter PSK" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-openvpn-600 bg-background font-mono" />
                  </div>
                  <div v-if="newProvider.auth_method === 'eap-mschapv2'" class="space-y-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Username</label>
                      <input v-model="newProvider.username" type="text" placeholder="VPN username" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-openvpn-600 bg-background" />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Password</label>
                      <input v-model="newProvider.password" type="password" placeholder="VPN password" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-openvpn-600 bg-background" />
                    </div>
                  </div>
                </div>

                <div class="mt-6 sm:flex sm:flex-row-reverse gap-3">
                  <button type="button" @click="createProvider" :disabled="creatingProvider" class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 sm:w-auto disabled:opacity-50">
                    {{ creatingProvider ? 'Creating...' : 'Create Provider' }}
                  </button>
                  <button type="button" @click="showAddProviderModal = false" class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto">
                    Cancel
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Add Exit Modal -->
    <TransitionRoot as="template" :show="showAddExitModal">
      <Dialog as="div" class="relative z-50" @close="showAddExitModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-border bg-opacity-75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-info-100 dark:bg-info-900/30">
                    <GlobeAltIcon class="h-6 w-6 text-info-600" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">Add IPSec Exit Point</DialogTitle>
                  </div>
                </div>

                <div class="mt-6 space-y-4">
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Provider</label>
                    <select v-model="newExit.provider_id" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background">
                      <option value="">Select provider...</option>
                      <option v-for="p in providers" :key="p.id" :value="p.id">{{ p.name }}</option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Exit Name</label>
                    <input v-model="newExit.exit_name" type="text" placeholder="e.g., mullvad-de-fra" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background" />
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Server Address</label>
                    <input v-model="newExit.server_address" type="text" placeholder="e.g., de-fra-ipsec.relays.mullvad.net" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background" />
                  </div>
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Country Code</label>
                      <input v-model="newExit.country_code" type="text" placeholder="DE" maxlength="2" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background uppercase" />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">City</label>
                      <input v-model="newExit.city" type="text" placeholder="Frankfurt" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background" />
                    </div>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Agent</label>
                    <select v-model="newExit.agent_id" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background">
                      <option value="">Select agent...</option>
                      <option v-for="a in agents" :key="a.agent_id" :value="a.agent_id">{{ a.agent_id }}</option>
                    </select>
                  </div>
                </div>

                <div class="mt-6 sm:flex sm:flex-row-reverse gap-3">
                  <button type="button" @click="createExit" :disabled="creatingExit" class="inline-flex w-full justify-center rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500 sm:w-auto disabled:opacity-50">
                    {{ creatingExit ? 'Creating...' : 'Create Exit' }}
                  </button>
                  <button type="button" @click="showAddExitModal = false" class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto">
                    Cancel
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Add Client Connection Modal -->
    <TransitionRoot as="template" :show="showAddClientModal">
      <Dialog as="div" class="relative z-50" @close="showAddClientModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-border bg-opacity-75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30">
                    <DevicePhoneMobileIcon class="h-6 w-6 text-proto-ipsec-600" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">Add Client Connection</DialogTitle>
                    <p class="mt-1 text-sm text-text-secondary">Create a new IPSec/IKEv2 client connection for mobile device provisioning.</p>
                  </div>
                </div>

                <div class="mt-6 space-y-4">
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Interface</label>
                    <select v-model="newClient.interface_id" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background">
                      <option value="">Select interface...</option>
                      <option v-for="iface in clientInterfaces" :key="iface.id" :value="iface.id">
                        {{ iface.interface_name }} ({{ iface.agent_id }})
                      </option>
                    </select>
                    <p v-if="clientInterfaces.length === 0" class="mt-1 text-xs text-warning-600">No overlay_clients interfaces found. Create one first via IPSec Interfaces.</p>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Connection Name</label>
                    <input v-model="newClient.connection_name" type="text" placeholder="e.g., iphone-max, android-work" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background" />
                  </div>
                  <PeerTypeSelector
                    v-model="newClient.device_type"
                    label="Device Type"
                    :show-preview="false"
                  />
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Remote Address</label>
                    <input v-model="newClient.remote_address" type="text" placeholder="%any (dynamic IP)" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background font-mono" />
                    <p class="mt-1 text-xs text-text-secondary">Use %any for mobile clients with dynamic IPs.</p>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Remote ID (Client Identity)</label>
                    <input v-model="newClient.remote_id" type="text" placeholder="e.g., client@vpn.example.com or CN from certificate" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background" />
                    <p class="mt-1 text-xs text-text-secondary">The identity the client uses to authenticate (often the certificate CN).</p>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Client Certificate (optional)</label>
                    <select v-model="newClient.remote_cert_id" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background">
                      <option :value="null">Auto-detect (latest client cert)</option>
                      <option v-for="cert in availableCerts" :key="cert.id" :value="cert.id">
                        {{ cert.common_name }} ({{ cert.certificate_type }})
                      </option>
                    </select>
                    <p class="mt-1 text-xs text-text-secondary">Assign a specific client certificate for mobile profile generation.</p>
                  </div>
                </div>

                <div class="mt-6 sm:flex sm:flex-row-reverse gap-3">
                  <button type="button" @click="createClientConnection" :disabled="creatingClient || !newClient.interface_id || !newClient.connection_name" class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed">
                    {{ creatingClient ? 'Creating...' : 'Create Client' }}
                  </button>
                  <button type="button" @click="showAddClientModal = false" class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto">
                    Cancel
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Edit Client Modal -->
    <TransitionRoot appear :show="showEditClientModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showEditClientModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
        </TransitionChild>
        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100" leave="ease-in duration-200" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95">
              <DialogPanel class="w-full max-w-lg transform overflow-hidden rounded-xl bg-surface shadow-2xl transition-all">
                <div class="px-6 py-4 border-b border-border">
                  <DialogTitle class="text-lg font-medium text-text">Edit Client: {{ editingClient?.connection_name }}</DialogTitle>
                </div>
                <div class="p-6 space-y-4">
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Connection Name</label>
                    <input v-model="editClientData.connection_name" type="text" placeholder="e.g., Alices-iPhone" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background" />
                  </div>
                  <PeerTypeSelector
                    v-model="editClientData.device_type"
                    label="Device Type"
                    :show-preview="false"
                  />
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Remote Address</label>
                    <input v-model="editClientData.remote_address" type="text" placeholder="%any (dynamic IP)" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background font-mono" />
                    <p class="mt-1 text-xs text-text-secondary">Use %any for mobile clients with dynamic IPs.</p>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Remote ID (Client Identity)</label>
                    <input v-model="editClientData.remote_id" type="text" placeholder="e.g., client@vpn.example.com or CN from certificate" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background" />
                    <p class="mt-1 text-xs text-text-secondary">The identity the client uses to authenticate (often the certificate CN).</p>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Client Certificate</label>
                    <select v-model="editClientData.remote_cert_id" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background">
                      <option :value="null">Auto-detect (latest client cert)</option>
                      <option v-for="cert in availableCerts" :key="cert.id" :value="cert.id">
                        {{ cert.common_name }} ({{ cert.certificate_type }})
                      </option>
                    </select>
                    <p class="mt-1 text-xs text-text-secondary">Assign a specific client certificate for mobile profile generation.</p>
                  </div>
                </div>
                <div class="px-6 py-4 border-t border-border flex justify-end gap-3">
                  <button type="button" @click="showEditClientModal = false" class="rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                    Cancel
                  </button>
                  <button type="button" @click="saveClientEdit" :disabled="savingClient" class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 disabled:opacity-50">
                    {{ savingClient ? 'Saving...' : 'Save' }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <ConfirmationModal
      :is-open="deleteProviderConfirmOpen"
      title="Delete provider"
      :message="`Delete provider &quot;${deleteProviderTarget?.name || ''}&quot;? This will also remove all associated exit points.`"
      confirm-text="Delete"
      variant="danger"
      @confirm="executeDeleteProvider"
      @cancel="deleteProviderConfirmOpen = false"
    />
    <ConfirmationModal
      :is-open="deleteExitConfirmOpen"
      title="Delete exit"
      :message="`Delete exit &quot;${deleteExitTarget?.exit_name || ''}&quot;?`"
      confirm-text="Delete"
      variant="danger"
      @confirm="executeDeleteExit"
      @cancel="deleteExitConfirmOpen = false"
    />
  </div>

</template>

<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from '@/composables/useToast'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import {
  GlobeAltIcon,
  BuildingOfficeIcon,
  CheckCircleIcon,
  XCircleIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  PlayIcon,
  StopIcon,
  SignalIcon,
  HeartIcon,
  ExclamationCircleIcon,
  DevicePhoneMobileIcon,
  ArrowsRightLeftIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import PeerTypeSelector from '@/components/peers/PeerTypeSelector.vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import {
  getIPSecOverlayProviders,
  createIPSecOverlayProvider,
  deleteIPSecOverlayProvider,
  getIPSecOverlayExits,
  createIPSecOverlayExit,
  deleteIPSecOverlayExit,
  connectIPSecOverlayExit,
  disconnectIPSecOverlayExit,
  getIPSecInterfaces,
  getIPSecConnections,
  addIPSecConnection,
  getIPSecCAs,
  getIPSecCertificates,
  assignIPSecConnectionRouting,
  removeIPSecConnectionRouting,
  getIPSecConnectionRouting,
  listIPSecBypassNetworks,
  addIPSecBypassNetwork,
  deleteIPSecBypassNetwork,
  downloadIPSecIOSProfile,
  downloadIPSecAndroidProfile,
  downloadIPSecWindowsProfile,
  downloadIPSecLinuxProfile,
  downloadIPSecPKCS12,
  updateIPSecConnection
} from '@/services/ipsecApi'
import { apiRequest } from '@/config/api'

const toast = useToast()

// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const overlayTabs2 = ['providers', 'exits', 'clients']
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return overlayTabs2.includes(segment) ? segment : 'providers'
}
const activeTab = ref(getTabFromPath())
watch(activeTab, (newTab) => {
  const targetPath = `/vpn/ipsec/overlay/${newTab}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

// State
const providers = ref([])
const exits = ref([])
const agents = ref([])
const loadingProviders = ref(false)
const loadingExits = ref(false)

// Modals
const showAddProviderModal = ref(false)
const showAddExitModal = ref(false)
const creatingProvider = ref(false)
const creatingExit = ref(false)

// New provider form
const newProvider = ref({
  name: '',
  provider_type: 'custom',
  auth_method: 'psk',
  psk: '',
  username: '',
  password: ''
})

// New exit form
const newExit = ref({
  provider_id: '',
  exit_name: '',
  server_address: '',
  country_code: '',
  city: '',
  agent_id: ''
})

// Clients state
const clientConnections = ref([])
const loadingClients = ref(false)

// Add Client modal state
const showAddClientModal = ref(false)
const creatingClient = ref(false)
const clientInterfaces = ref([])
const availableCerts = ref([])
const newClient = ref({
  interface_id: '',
  connection_name: '',
  device_type: 'mobile',
  remote_address: '%any',
  remote_id: '',
  remote_cert_id: null
})

// Edit client modal state
const showEditClientModal = ref(false)
const editingClient = ref(null)
const editClientData = ref({ connection_name: '', device_type: 'mobile', remote_address: '', remote_id: '', remote_cert_id: null })
const savingClient = ref(false)

// Computed: healthy exits for routing selection
const healthyExits = ref([])

// Methods
async function fetchProviders() {
  loadingProviders.value = true
  try {
    const response = await getIPSecOverlayProviders()
    providers.value = response.providers || []
  } catch (error) {
    console.error('Failed to fetch providers:', error)
    toast.error('Failed to load providers')
  } finally {
    loadingProviders.value = false
  }
}

async function fetchExits() {
  loadingExits.value = true
  try {
    const response = await getIPSecOverlayExits()
    exits.value = response.exits || []
  } catch (error) {
    console.error('Failed to fetch exits:', error)
    toast.error('Failed to load exits')
  } finally {
    loadingExits.value = false
  }
}

async function fetchAgents() {
  try {
    const response = await apiRequest('/api/v1/agents', { method: 'GET' })
    // API returns array directly, not wrapped in object
    agents.value = Array.isArray(response) ? response : (response.agents || [])
  } catch (error) {
    console.error('Failed to fetch agents:', error)
  }
}

async function fetchClientInterfaces() {
  try {
    const response = await getIPSecInterfaces({ interface_role: 'overlay_clients' })
    const ifaces = response.interfaces || response || []
    clientInterfaces.value = Array.isArray(ifaces) ? ifaces : []
  } catch (error) {
    console.error('Failed to fetch client interfaces:', error)
  }
}

async function fetchAvailableCerts() {
  try {
    const casResponse = await getIPSecCAs()
    const cas = casResponse.certificate_authorities || casResponse || []
    const allCerts = []
    for (const ca of cas) {
      try {
        const certsResponse = await getIPSecCertificates(ca.id)
        const certs = certsResponse.certificates || certsResponse || []
        for (const cert of certs) {
          if (cert.certificate_type === 'client' && !cert.revoked) {
            allCerts.push(cert)
          }
        }
      } catch (e) {
        // Skip CA if certs can't be loaded
      }
    }
    availableCerts.value = allCerts
  } catch (error) {
    console.error('Failed to fetch certificates:', error)
  }
}

async function openAddClientModal() {
  showAddClientModal.value = true
  newClient.value = {
    interface_id: '',
    connection_name: '',
    device_type: 'mobile',
    remote_address: '%any',
    remote_id: '',
    remote_cert_id: null
  }
  // Load interfaces and certs in parallel
  await Promise.all([fetchClientInterfaces(), fetchAvailableCerts()])
  // Auto-select if only one interface
  if (clientInterfaces.value.length === 1) {
    newClient.value.interface_id = clientInterfaces.value[0].id
  }
}

async function createClientConnection() {
  if (!newClient.value.interface_id || !newClient.value.connection_name) return
  creatingClient.value = true
  try {
    const data = {
      connection_name: newClient.value.connection_name,
      device_type: newClient.value.device_type || 'mobile',
      remote_address: newClient.value.remote_address || '%any',
    }
    if (newClient.value.remote_id) {
      data.remote_id = newClient.value.remote_id
    }
    if (newClient.value.remote_cert_id) {
      data.remote_cert_id = newClient.value.remote_cert_id
    }
    await addIPSecConnection(newClient.value.interface_id, data)
    toast.success(`Client connection "${newClient.value.connection_name}" created`)
    showAddClientModal.value = false
    fetchClientConnections()
  } catch (error) {
    console.error('Failed to create client connection:', error)
    toast.error(`Failed to create client: ${error.message}`)
  } finally {
    creatingClient.value = false
  }
}

async function createProvider() {
  creatingProvider.value = true
  try {
    const data = {
      name: newProvider.value.name,
      provider_type: newProvider.value.provider_type,
      auth_method: newProvider.value.auth_method
    }

    if (newProvider.value.auth_method === 'psk') {
      data.psk = newProvider.value.psk
    } else if (newProvider.value.auth_method === 'eap-mschapv2') {
      data.username = newProvider.value.username
      data.password = newProvider.value.password
    }

    await createIPSecOverlayProvider(data)
    toast.success('Provider created successfully')
    showAddProviderModal.value = false
    resetProviderForm()
    fetchProviders()
  } catch (error) {
    console.error('Failed to create provider:', error)
    toast.error(`Failed to create provider: ${error.message}`)
  } finally {
    creatingProvider.value = false
  }
}

async function createExit() {
  creatingExit.value = true
  try {
    await createIPSecOverlayExit(newExit.value)
    toast.success('Exit point created successfully')
    showAddExitModal.value = false
    resetExitForm()
    fetchExits()
  } catch (error) {
    console.error('Failed to create exit:', error)
    toast.error(`Failed to create exit: ${error.message}`)
  } finally {
    creatingExit.value = false
  }
}

async function connectExit(exit) {
  try {
    await connectIPSecOverlayExit(exit.id)
    toast.success(`Exit ${exit.exit_name} connected`)
    fetchExits()
  } catch (error) {
    console.error('Failed to connect exit:', error)
    toast.error(`Failed to connect: ${error.message}`)
  }
}

async function disconnectExit(exit) {
  try {
    await disconnectIPSecOverlayExit(exit.id)
    toast.success(`Exit ${exit.exit_name} disconnected`)
    fetchExits()
  } catch (error) {
    console.error('Failed to disconnect exit:', error)
    toast.error(`Failed to disconnect: ${error.message}`)
  }
}

// v0.9.0.15 Headless-UI sweep: confirm via ConfirmationModal.
const deleteProviderConfirmOpen = ref(false)
const deleteProviderTarget = ref(null)
function confirmDeleteProvider(provider) {
  deleteProviderTarget.value = provider
  deleteProviderConfirmOpen.value = true
}
async function executeDeleteProvider() {
  deleteProviderConfirmOpen.value = false
  const p = deleteProviderTarget.value
  if (!p) return
  try {
    await deleteProviderConfirmed(p)
  } finally {
    deleteProviderTarget.value = null
  }
}

async function deleteProviderConfirmed(provider) {
  try {
    await deleteIPSecOverlayProvider(provider.id)
    toast.success('Provider deleted')
    fetchProviders()
    fetchExits()
  } catch (error) {
    console.error('Failed to delete provider:', error)
    toast.error(`Failed to delete: ${error.message}`)
  }
}

const deleteExitConfirmOpen = ref(false)
const deleteExitTarget = ref(null)
function confirmDeleteExit(exit) {
  deleteExitTarget.value = exit
  deleteExitConfirmOpen.value = true
}
async function executeDeleteExit() {
  deleteExitConfirmOpen.value = false
  const e = deleteExitTarget.value
  if (!e) return
  try {
    await deleteExitConfirmed(e)
  } finally {
    deleteExitTarget.value = null
  }
}

async function deleteExitConfirmed(exit) {
  try {
    await deleteIPSecOverlayExit(exit.id)
    toast.success('Exit deleted')
    fetchExits()
  } catch (error) {
    console.error('Failed to delete exit:', error)
    toast.error(`Failed to delete: ${error.message}`)
  }
}

// Client connection methods
async function fetchClientConnections() {
  loadingClients.value = true
  try {
    const response = await getIPSecConnections({ interface_role: 'overlay_clients' })
    const connections = response.connections || response || []
    const connList = Array.isArray(connections) ? connections : []

    // Enrich each connection with routing and bypass data
    for (const conn of connList) {
      conn.selectedExitId = ''
      conn.routing_assigned = false
      conn.routing_exit_name = ''
      conn.bypassNetworks = []
      conn.showBypassForm = false
      conn.newBypassNetwork = ''

      try {
        const routing = await getIPSecConnectionRouting(conn.id)
        if (routing && routing.assigned) {
          conn.routing_assigned = true
          conn.routing_exit_name = routing.exit_name || ''
          conn.selectedExitId = routing.exit_id || ''
        }
      } catch (e) {
        // No routing assigned
      }

      try {
        const bypass = await listIPSecBypassNetworks(conn.id)
        conn.bypassNetworks = bypass.networks || []
      } catch (e) {
        // No bypass networks
      }

      try {
        const excluded = await listIPSecBypassNetworks(conn.id, 'excluded')
        conn.excludedNetworks = excluded.networks || []
      } catch (e) {
        // No excluded networks
      }
    }

    clientConnections.value = connList
  } catch (error) {
    console.error('Failed to fetch client connections:', error)
    toast.error('Failed to load client connections')
  } finally {
    loadingClients.value = false
  }
}

async function assignRouting(conn) {
  if (!conn.selectedExitId) return
  try {
    await assignIPSecConnectionRouting(conn.id, { exit_id: parseInt(conn.selectedExitId) })
    toast.success(`Routing assigned for ${conn.connection_name}`)
    fetchClientConnections()
  } catch (error) {
    console.error('Failed to assign routing:', error)
    toast.error(`Failed to assign routing: ${error.message}`)
  }
}

async function removeRouting(conn) {
  try {
    await removeIPSecConnectionRouting(conn.id)
    toast.success(`Routing removed for ${conn.connection_name}`)
    fetchClientConnections()
  } catch (error) {
    console.error('Failed to remove routing:', error)
    toast.error(`Failed to remove routing: ${error.message}`)
  }
}

function showBypassInput(conn) {
  conn.showBypassForm = true
  conn.newBypassNetwork = ''
}

async function addBypassNetwork(conn) {
  if (!conn.newBypassNetwork) return
  try {
    await addIPSecBypassNetwork(conn.id, { network: conn.newBypassNetwork })
    toast.success(`Bypass network added: ${conn.newBypassNetwork}`)
    conn.showBypassForm = false
    conn.newBypassNetwork = ''
    // Refresh bypass networks
    const bypass = await listIPSecBypassNetworks(conn.id)
    conn.bypassNetworks = bypass.networks || []
  } catch (error) {
    console.error('Failed to add bypass network:', error)
    toast.error(`Failed to add bypass network: ${error.message}`)
  }
}

async function removeBypassNetwork(conn, bn) {
  try {
    await deleteIPSecBypassNetwork(conn.id, bn.id)
    toast.success(`Bypass network removed: ${bn.network}`)
    conn.bypassNetworks = conn.bypassNetworks.filter(n => n.id !== bn.id)
  } catch (error) {
    console.error('Failed to remove bypass network:', error)
    toast.error(`Failed to remove bypass network: ${error.message}`)
  }
}

async function addExcludedNetwork(conn) {
  if (!conn.newExcludedNetwork) return
  try {
    await addIPSecBypassNetwork(conn.id, { network: conn.newExcludedNetwork }, 'excluded')
    toast.success(`Excluded network added: ${conn.newExcludedNetwork}`)
    conn.showExcludedForm = false
    conn.newExcludedNetwork = ''
    const excluded = await listIPSecBypassNetworks(conn.id, 'excluded')
    conn.excludedNetworks = excluded.networks || []
  } catch (error) {
    console.error('Failed to add excluded network:', error)
    toast.error(`Failed to add excluded network: ${error.message}`)
  }
}

async function removeExcludedNetwork(conn, en) {
  try {
    await deleteIPSecBypassNetwork(conn.id, en.id)
    toast.success(`Excluded network removed: ${en.network}`)
    conn.excludedNetworks = conn.excludedNetworks.filter(n => n.id !== en.id)
  } catch (error) {
    console.error('Failed to remove excluded network:', error)
    toast.error(`Failed to remove excluded network: ${error.message}`)
  }
}

async function downloadProfile(connectionId, format) {
  try {
    let downloadFn, filename, mimeType
    switch (format) {
      case 'ios':
        downloadFn = downloadIPSecIOSProfile
        filename = `connection-${connectionId}.mobileconfig`
        mimeType = 'application/x-apple-aspen-config'
        break
      case 'android':
        downloadFn = downloadIPSecAndroidProfile
        filename = `connection-${connectionId}.sswan`
        mimeType = 'application/vnd.strongswan.profile'
        break
      case 'windows':
        downloadFn = downloadIPSecWindowsProfile
        filename = `connection-${connectionId}-vpn-setup.cmd`
        mimeType = 'application/octet-stream'
        break
      case 'linux':
        downloadFn = downloadIPSecLinuxProfile
        filename = `connection-${connectionId}-vpn-setup.sh`
        mimeType = 'application/x-shellscript'
        break
      case 'pkcs12':
        downloadFn = downloadIPSecPKCS12
        filename = `connection-${connectionId}.p12`
        mimeType = 'application/x-pkcs12'
        break
      default:
        return
    }

    const blob = await downloadFn(connectionId)
    // Create download link
    const url = window.URL.createObjectURL(blob instanceof Blob ? blob : new Blob([blob], { type: mimeType }))
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    document.body.appendChild(a)
    a.click()
    window.URL.revokeObjectURL(url)
    document.body.removeChild(a)
    toast.success(`${format.toUpperCase()} profile downloaded`)
  } catch (error) {
    console.error(`Failed to download ${format} profile:`, error)
    toast.error(`Failed to download profile: ${error.message}`)
  }
}

function editProvider(provider) {
  toast.info('Edit provider functionality coming soon')
}

function openEditClientModal(conn) {
  editingClient.value = conn
  editClientData.value = {
    connection_name: conn.connection_name || '',
    device_type: conn.device_type || 'mobile',
    remote_address: conn.remote_address || '%any',
    remote_id: conn.remote_id || '',
    remote_cert_id: conn.remote_cert_id || null
  }
  showEditClientModal.value = true
  // Load certs if not already loaded
  if (availableCerts.value.length === 0) {
    fetchAvailableCerts()
  }
}

async function saveClientEdit() {
  if (!editingClient.value) return
  savingClient.value = true
  try {
    const payload = {}
    if (editClientData.value.connection_name !== editingClient.value.connection_name) {
      payload.connection_name = editClientData.value.connection_name
    }
    if (editClientData.value.device_type !== (editingClient.value.device_type || 'mobile')) {
      payload.device_type = editClientData.value.device_type
    }
    if (editClientData.value.remote_address !== (editingClient.value.remote_address || '%any')) {
      payload.remote_address = editClientData.value.remote_address
    }
    if (editClientData.value.remote_id !== (editingClient.value.remote_id || '')) {
      payload.remote_id = editClientData.value.remote_id
    }
    if (editClientData.value.remote_cert_id !== (editingClient.value.remote_cert_id || null)) {
      payload.remote_cert_id = editClientData.value.remote_cert_id
    }
    if (Object.keys(payload).length === 0) {
      showEditClientModal.value = false
      return
    }
    await updateIPSecConnection(editingClient.value.id, payload)
    toast.success(`Client "${editClientData.value.connection_name}" updated`)
    showEditClientModal.value = false
    fetchClientConnections()
  } catch (error) {
    console.error('Failed to update client:', error)
    toast.error(`Failed to update client: ${error.message}`)
  } finally {
    savingClient.value = false
  }
}

function resetProviderForm() {
  newProvider.value = {
    name: '',
    provider_type: 'custom',
    auth_method: 'psk',
    psk: '',
    username: '',
    password: ''
  }
}

function resetExitForm() {
  newExit.value = {
    provider_id: '',
    exit_name: '',
    server_address: '',
    country_code: '',
    city: '',
    agent_id: ''
  }
}

function getProviderName(providerId) {
  const provider = providers.value.find(p => p.id === providerId)
  return provider?.name || 'Unknown'
}

function getProviderExitCount(providerId) {
  return exits.value.filter(e => e.provider_id === providerId).length
}

function getHealthBadgeClass(status) {
  const classes = {
    healthy: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400',
    offline: 'bg-danger-100 text-danger-800 dark:bg-danger-900/30 dark:text-danger-400',
    unhealthy: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400',
    unknown: 'bg-surface-tertiary text-text dark:bg-surface-tertiary dark:text-text-tertiary'
  }
  return classes[status] || classes.unknown
}

function getHealthDotClass(status) {
  const classes = {
    healthy: 'bg-success-500',
    offline: 'bg-danger-500',
    unhealthy: 'bg-warning-500',
    unknown: 'bg-border-secondary'
  }
  return classes[status] || classes.unknown
}

// Lifecycle
let refreshInterval
onMounted(() => {
  fetchProviders()
  fetchExits().then(() => {
    // Update healthy exits list for routing selection
    healthyExits.value = exits.value.filter(e => e.is_active || e.health_status === 'healthy')
  })
  fetchAgents()
  fetchClientConnections()
  refreshInterval = setInterval(() => {
    fetchProviders()
    fetchExits().then(() => {
      healthyExits.value = exits.value.filter(e => e.is_active || e.health_status === 'healthy')
    })
  }, 30000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>
