<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-orange-600 rounded-lg flex items-center justify-center">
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
                ? 'border-orange-500 text-orange-600 dark:text-orange-400'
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
                ? 'border-orange-500 text-orange-600 dark:text-orange-400'
                : 'border-transparent text-text-secondary hover:text-text hover:border-border',
              'whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm'
            ]"
          >
            Exit Points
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
                  <div class="p-2.5 bg-orange-100 dark:bg-orange-900/30 rounded-lg">
                    <BuildingOfficeIcon class="h-7 w-7 text-orange-600 dark:text-orange-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Configured VPN providers</p>
            </div>
            <div class="h-1 bg-orange-500"></div>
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
                  <div class="p-2.5 bg-violet-100 dark:bg-violet-900/30 rounded-lg">
                    <GlobeAltIcon class="h-7 w-7 text-violet-600 dark:text-violet-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Configured exit nodes</p>
            </div>
            <div class="h-1 bg-violet-500"></div>
          </div>
        </div>

        <!-- Add Provider Button -->
        <div class="flex justify-end mb-6">
          <button
            @click="showAddProviderModal = true"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-orange-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-orange-500"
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
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-orange-600 border-r-transparent"></div>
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
                  <div class="w-12 h-12 bg-orange-100 dark:bg-orange-900/30 rounded-lg flex items-center justify-center">
                    <StrongSwanIcon class="w-6 h-6 text-orange-600 dark:text-orange-400" />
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
                  <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
                    <HeartIcon class="h-7 w-7 text-green-600 dark:text-green-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Passing health checks</p>
            </div>
            <div class="h-1 bg-green-500"></div>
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
                    'bg-gray-100 dark:bg-gray-800',
                    'w-12 h-12 rounded-lg flex items-center justify-center'
                  ]">
                    <GlobeAltIcon :class="[
                      exit.health_status === 'healthy' ? 'text-success-600 dark:text-success-400' :
                      exit.health_status === 'offline' ? 'text-danger-600 dark:text-danger-400' :
                      'text-gray-600 dark:text-gray-400',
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
    </div>

    <!-- Add Provider Modal -->
    <TransitionRoot as="template" :show="showAddProviderModal">
      <Dialog as="div" class="relative z-50" @close="showAddProviderModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-orange-100 dark:bg-orange-900/30">
                    <BuildingOfficeIcon class="h-6 w-6 text-orange-600" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">Add IPSec Provider</DialogTitle>
                  </div>
                </div>

                <div class="mt-6 space-y-4">
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Provider Name</label>
                    <input v-model="newProvider.name" type="text" placeholder="e.g., Mullvad IPSec" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-orange-600 bg-background" />
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Provider Type</label>
                    <select v-model="newProvider.provider_type" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-orange-600 bg-background">
                      <option value="mullvad">Mullvad</option>
                      <option value="nordvpn">NordVPN</option>
                      <option value="custom">Custom</option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Auth Method</label>
                    <select v-model="newProvider.auth_method" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-orange-600 bg-background">
                      <option value="psk">Pre-Shared Key</option>
                      <option value="pubkey">Certificate</option>
                      <option value="eap-mschapv2">EAP-MSCHAPv2</option>
                    </select>
                  </div>
                  <div v-if="newProvider.auth_method === 'psk'">
                    <label class="block text-sm font-medium text-text mb-1">Pre-Shared Key</label>
                    <input v-model="newProvider.psk" type="password" placeholder="Enter PSK" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-orange-600 bg-background font-mono" />
                  </div>
                  <div v-if="newProvider.auth_method === 'eap-mschapv2'" class="space-y-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Username</label>
                      <input v-model="newProvider.username" type="text" placeholder="VPN username" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-orange-600 bg-background" />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Password</label>
                      <input v-model="newProvider.password" type="password" placeholder="VPN password" class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-orange-600 bg-background" />
                    </div>
                  </div>
                </div>

                <div class="mt-6 sm:flex sm:flex-row-reverse gap-3">
                  <button type="button" @click="createProvider" :disabled="creatingProvider" class="inline-flex w-full justify-center rounded-md bg-orange-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-orange-500 sm:w-auto disabled:opacity-50">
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
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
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
                      <option v-for="a in agents" :key="a.agent_id" :value="a.agent_id">{{ a.hostname || a.agent_id }}</option>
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
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useToast } from '@/composables/useToast'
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
  ExclamationCircleIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import {
  getIPSecOverlayProviders,
  createIPSecOverlayProvider,
  deleteIPSecOverlayProvider,
  getIPSecOverlayExits,
  createIPSecOverlayExit,
  deleteIPSecOverlayExit,
  connectIPSecOverlayExit,
  disconnectIPSecOverlayExit
} from '@/services/ipsecApi'
import { apiRequest } from '@/config/api'

const toast = useToast()

// State
const activeTab = ref('providers')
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

function confirmDeleteProvider(provider) {
  if (confirm(`Delete provider "${provider.name}"? This will also remove all associated exit points.`)) {
    deleteProviderConfirmed(provider)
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

function confirmDeleteExit(exit) {
  if (confirm(`Delete exit "${exit.exit_name}"?`)) {
    deleteExitConfirmed(exit)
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

function editProvider(provider) {
  toast.info('Edit provider functionality coming soon')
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
    unknown: 'bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-400'
  }
  return classes[status] || classes.unknown
}

function getHealthDotClass(status) {
  const classes = {
    healthy: 'bg-success-500',
    offline: 'bg-danger-500',
    unhealthy: 'bg-warning-500',
    unknown: 'bg-gray-400'
  }
  return classes[status] || classes.unknown
}

// Lifecycle
let refreshInterval
onMounted(() => {
  fetchProviders()
  fetchExits()
  fetchAgents()
  refreshInterval = setInterval(() => {
    fetchProviders()
    fetchExits()
  }, 30000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>
