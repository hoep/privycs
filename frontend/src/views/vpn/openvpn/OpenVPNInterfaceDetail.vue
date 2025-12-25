<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn/openvpn/interfaces"
              class="p-2 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg transition-colors"
            >
              <svg class="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  {{ interface_data?.interface_name || 'Loading...' }}
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  OpenVPN Interface Details
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span v-if="interface_data" :class="getStatusClass(interface_data.status)" class="inline-flex items-center rounded-md px-2.5 py-1 text-xs font-medium ring-1 ring-inset">
              {{ interface_data.status }}
            </span>

            <!-- Control Buttons -->
            <div v-if="interface_data" class="flex items-center space-x-2">
              <button
                v-if="interface_data.status !== 'active'"
                @click="startInterface"
                :disabled="loading"
                class="inline-flex items-center gap-x-1.5 rounded-md bg-success-600 px-3 py-2 text-sm font-semibold text-white hover:bg-success-500 disabled:opacity-50"
              >
                <PlayIcon class="h-4 w-4" />
                Start
              </button>
              <button
                v-if="interface_data.status === 'active'"
                @click="stopInterface"
                :disabled="loading"
                class="inline-flex items-center gap-x-1.5 rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white hover:bg-error-500 disabled:opacity-50"
              >
                <StopIcon class="h-4 w-4" />
                Stop
              </button>
              <button
                @click="restartInterface"
                :disabled="loading"
                class="inline-flex items-center gap-x-1.5 rounded-md bg-warning-600 px-3 py-2 text-sm font-semibold text-white hover:bg-warning-500 disabled:opacity-50"
              >
                <ArrowPathIcon class="h-4 w-4" />
                Restart
              </button>
              <button
                @click="reloadInterface"
                :disabled="loading"
                class="inline-flex items-center gap-x-1.5 rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white hover:bg-info-500 disabled:opacity-50"
              >
                <ArrowPathIcon class="h-4 w-4" />
                Reload
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="loadingInterface" class="max-w-7xl mx-auto px-6 py-12 text-center">
      <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
      <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">Loading interface details...</p>
    </div>

    <div v-else-if="!interface_data" class="max-w-7xl mx-auto px-6 py-12 text-center">
      <p class="text-error-600 dark:text-error-400">Interface not found</p>
      <router-link to="/vpn/openvpn/interfaces" class="mt-4 inline-block text-primary-600">
        Back to Interfaces
      </router-link>
    </div>

    <div v-else class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Total Clients</p>
              <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">{{ interface_data.client_count || 0 }}</p>
            </div>
            <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
              <UsersIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Connected</p>
              <p class="mt-2 text-3xl font-bold text-success-600 dark:text-success-400">{{ interface_data.connected_clients || 0 }}</p>
            </div>
            <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
              <svg class="h-7 w-7 text-success-600 dark:text-success-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Listen Port</p>
              <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">{{ interface_data.listen_port }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <svg class="h-7 w-7 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M5.25 14.25h13.5m-13.5 0a3 3 0 01-3-3m3 3a3 3 0 100 6h13.5a3 3 0 100-6m-16.5-3a3 3 0 013-3h13.5a3 3 0 013 3m-19.5 0a4.5 4.5 0 01.9-2.7L5.737 5.1a3.375 3.375 0 012.7-1.35h7.126c1.062 0 2.062.5 2.7 1.35l2.587 3.45a4.5 4.5 0 01.9 2.7m0 0a3 3 0 01-3 3m0 3h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008zm-3 6h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Protocol</p>
              <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">{{ interface_data.protocol?.toUpperCase() }}</p>
            </div>
            <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
              <svg class="h-7 w-7 text-secondary-600 dark:text-secondary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
              </svg>
            </div>
          </div>
        </div>
      </div>

      <!-- Tabs -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="border-b border-gray-200 dark:border-gray-700">
          <nav class="-mb-px flex space-x-8 px-6" aria-label="Tabs">
            <button
              @click="activeTab = 'overview'"
              :class="[
                activeTab === 'overview'
                  ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                  : 'border-transparent text-gray-500 dark:text-gray-400 hover:border-gray-300 hover:text-gray-700 dark:hover:text-gray-300',
                'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium'
              ]"
            >
              Overview
            </button>
            <button
              @click="activeTab = 'clients'"
              :class="[
                activeTab === 'clients'
                  ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                  : 'border-transparent text-gray-500 dark:text-gray-400 hover:border-gray-300 hover:text-gray-700 dark:hover:text-gray-300',
                'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium'
              ]"
            >
              Clients
              <span class="ml-2 rounded-full bg-gray-100 dark:bg-gray-700 px-2 py-0.5 text-xs font-medium">
                {{ interface_data.client_count || 0 }}
              </span>
            </button>
            <button
              @click="activeTab = 'configuration'"
              :class="[
                activeTab === 'configuration'
                  ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                  : 'border-transparent text-gray-500 dark:text-gray-400 hover:border-gray-300 hover:text-gray-700 dark:hover:text-gray-300',
                'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium'
              ]"
            >
              Configuration
            </button>
          </nav>
        </div>

        <!-- Tab Content -->
        <div class="p-6">
          <!-- Overview Tab -->
          <div v-if="activeTab === 'overview'">
            <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2">
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Interface Name</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ interface_data.interface_name }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Interface Type</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ interface_data.interface_type }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Listen Address</dt>
                <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-gray-300">{{ interface_data.listen_address }}:{{ interface_data.listen_port }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Protocol</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ interface_data.protocol?.toUpperCase() }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Device Type</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ interface_data.device_type }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Topology</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ interface_data.topology }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Server Network</dt>
                <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-gray-300">{{ interface_data.server_network || '-' }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Cipher</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ interface_data.cipher }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Auth Digest</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ interface_data.auth_digest }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Max Clients</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ interface_data.max_clients }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Autostart</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ interface_data.autostart ? 'Enabled' : 'Disabled' }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Process ID</dt>
                <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-gray-300">{{ interface_data.process_id || '-' }}</dd>
              </div>
            </dl>
          </div>

          <!-- Clients Tab -->
          <div v-if="activeTab === 'clients'">
            <!-- Header with Add Client Button -->
            <div class="mb-4 flex items-center justify-between">
              <h3 class="text-lg font-medium text-gray-900 dark:text-white">Interface Clients</h3>
              <button
                @click="showCreateClientModal = true"
                class="inline-flex items-center gap-x-1.5 rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500"
              >
                <PlusIcon class="-ml-0.5 h-5 w-5" />
                Add Client
              </button>
            </div>

            <div v-if="interface_data.clients && interface_data.clients.length > 0" class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
                <thead>
                  <tr>
                    <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Client Name</th>
                    <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">IP Address</th>
                    <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Status</th>
                    <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Connection</th>
                    <th scope="col" class="px-3 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Actions</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
                  <tr v-for="client in interface_data.clients" :key="client.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                    <td class="px-3 py-4 whitespace-nowrap text-sm font-medium text-gray-900 dark:text-gray-300">
                      {{ client.client_name }}
                    </td>
                    <td class="px-3 py-4 whitespace-nowrap text-sm font-mono text-gray-500 dark:text-gray-400">
                      {{ client.assigned_ip || client.virtual_address || '-' }}
                    </td>
                    <td class="px-3 py-4 whitespace-nowrap">
                      <span v-if="client.certificate_revoked" class="inline-flex items-center rounded-md bg-error-50 dark:bg-error-900/30 px-2 py-1 text-xs font-medium text-error-700 dark:text-error-300">
                        Revoked
                      </span>
                      <span v-else class="inline-flex items-center rounded-md bg-success-50 dark:bg-success-900/30 px-2 py-1 text-xs font-medium text-success-700 dark:text-success-300">
                        Valid
                      </span>
                    </td>
                    <td class="px-3 py-4 whitespace-nowrap">
                      <span v-if="client.is_connected" class="inline-flex items-center gap-x-1.5">
                        <div class="flex-none rounded-full bg-success-500/20 p-1">
                          <div class="h-1.5 w-1.5 rounded-full bg-success-500"></div>
                        </div>
                        <p class="text-xs text-success-700 dark:text-success-400">Connected</p>
                      </span>
                      <span v-else class="inline-flex items-center gap-x-1.5">
                        <div class="flex-none rounded-full bg-gray-500/20 p-1">
                          <div class="h-1.5 w-1.5 rounded-full bg-gray-500"></div>
                        </div>
                        <p class="text-xs text-gray-700 dark:text-gray-400">Offline</p>
                      </span>
                    </td>
                    <td class="px-3 py-4 whitespace-nowrap text-right text-sm">
                      <router-link :to="`/vpn/openvpn/clients/${client.id}`" class="text-primary-600 hover:text-primary-900 dark:text-primary-400">
                        View
                      </router-link>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div v-else class="text-center py-12">
              <UsersIcon class="mx-auto h-12 w-12 text-gray-400" />
              <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No clients</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Add clients to this interface to get started.</p>
            </div>
          </div>

          <!-- Configuration Tab -->
          <div v-if="activeTab === 'configuration'">
            <div class="space-y-4">
              <div>
                <h3 class="text-sm font-medium text-gray-900 dark:text-white mb-2">Push Routes</h3>
                <div v-if="interface.push_routes && interface.push_routes.length > 0" class="flex flex-wrap gap-2">
                  <span v-for="(route, idx) in interface.push_routes" :key="idx" class="inline-flex items-center rounded-md bg-gray-100 dark:bg-gray-700 px-2 py-1 text-xs font-medium text-gray-600 dark:text-gray-300">
                    {{ route }}
                  </span>
                </div>
                <p v-else class="text-sm text-gray-500 dark:text-gray-400">No routes configured</p>
              </div>

              <div>
                <h3 class="text-sm font-medium text-gray-900 dark:text-white mb-2">Push DNS</h3>
                <div v-if="interface.push_dns && interface.push_dns.length > 0" class="flex flex-wrap gap-2">
                  <span v-for="(dns, idx) in interface.push_dns" :key="idx" class="inline-flex items-center rounded-md bg-info-100 dark:bg-info-900/30 px-2 py-1 text-xs font-medium text-info-600 dark:text-info-300">
                    {{ dns }}
                  </span>
                </div>
                <p v-else class="text-sm text-gray-500 dark:text-gray-400">No DNS servers configured</p>
              </div>

              <div>
                <h3 class="text-sm font-medium text-gray-900 dark:text-white mb-2">Configuration File</h3>
                <p class="text-sm font-mono text-gray-600 dark:text-gray-400">{{ interface_data.config_file_path }}</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Create Client Modal -->
    <div v-if="showCreateClientModal" class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center z-50 p-4">
      <div class="bg-white dark:bg-gray-800 rounded-lg max-w-2xl w-full mx-4 max-h-[90vh] overflow-hidden flex flex-col">
        <!-- Sticky Header -->
        <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700 flex items-center justify-between">
          <h3 class="text-lg font-medium text-gray-900 dark:text-white">Add Client to Interface</h3>
          <button @click="closeCreateClientModal" class="text-gray-400 hover:text-gray-500">
            <XMarkIcon class="h-6 w-6" />
          </button>
        </div>

        <!-- Scrollable Content -->
        <div class="flex-1 overflow-y-auto p-6">
          <form @submit.prevent="submitCreateClient" class="space-y-6">
            <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
              <!-- Client Name -->
              <div class="sm:col-span-2">
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Client Name *
                </label>
                <input
                  v-model="clientFormData.client_name"
                  type="text"
                  required
                  placeholder="client-01"
                  class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-700 dark:text-white sm:text-sm"
                />
              </div>

              <!-- Client Type -->
              <div class="sm:col-span-2">
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Client Type
                </label>
                <select
                  v-model="clientFormData.client_type"
                  class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-700 dark:text-white sm:text-sm"
                >
                  <option value="client">Standard Client</option>
                  <option value="server">Server-to-Server</option>
                  <option value="mobile">Mobile Device</option>
                </select>
              </div>

              <!-- Network Configuration -->
              <div class="sm:col-span-2">
                <NetworkSelector
                  v-model:serverNetworks="clientFormData.server_networks"
                  v-model:peerNetworks="clientFormData.peer_networks"
                  serverLabel="Networks Behind Server"
                  peerLabel="Networks Behind Client"
                  serverHelpText="Networks this client can reach through the VPN server"
                  peerHelpText="Networks behind this client that the server can route to"
                />
              </div>

              <!-- User ID (Optional) -->
              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  User ID (Optional)
                </label>
                <input
                  v-model="clientFormData.user_id"
                  type="text"
                  placeholder="user123"
                  class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-700 dark:text-white sm:text-sm"
                />
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Link client to user account</p>
              </div>

              <!-- Static IP (Optional) -->
              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Static IP (Optional)
                </label>
                <input
                  v-model="clientFormData.assigned_ip"
                  type="text"
                  placeholder="10.8.0.100"
                  pattern="^(?:[0-9]{1,3}\.){3}[0-9]{1,3}$"
                  class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-700 dark:text-white sm:text-sm"
                />
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Leave empty for dynamic IP</p>
              </div>

              <!-- Certificate Validity -->
              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Certificate Validity (Days)
                </label>
                <input
                  v-model.number="clientFormData.cert_validity_days"
                  type="number"
                  min="1"
                  max="3650"
                  required
                  class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-700 dark:text-white sm:text-sm"
                />
              </div>

              <!-- Key Size -->
              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Key Size (bits)
                </label>
                <select
                  v-model.number="clientFormData.key_size"
                  class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-700 dark:text-white sm:text-sm"
                >
                  <option :value="2048">2048 bit</option>
                  <option :value="3072">3072 bit</option>
                  <option :value="4096">4096 bit (Recommended)</option>
                </select>
              </div>
            </div>
          </form>
        </div>

        <!-- Sticky Footer -->
        <div class="px-6 py-4 border-t border-gray-200 dark:border-gray-700 flex justify-end space-x-3">
          <button
            @click="closeCreateClientModal"
            type="button"
            class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
          >
            Cancel
          </button>
          <button
            @click="submitCreateClient"
            :disabled="creatingClient"
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-500 disabled:opacity-50"
          >
            {{ creatingClient ? 'Creating...' : 'Create Client' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { GlobeAltIcon, UsersIcon, PlayIcon, StopIcon, ArrowPathIcon, PlusIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import {
  getOpenVPNInterface,
  startOpenVPNInterface,
  stopOpenVPNInterface,
  restartOpenVPNInterface,
  reloadOpenVPNInterface,
  createOpenVPNClient
} from '@/services/openvpnApi'
import { formatStatus } from '@/types/openvpn'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import { useOpenVPNWebSocket } from '@/composables/useOpenVPNWebSocket'

const route = useRoute()
const interfaceId = route.params.id

// WebSocket real-time updates for this interface
useOpenVPNWebSocket({
  showToasts: true, // Show connection/disconnection notifications
  onInterfaceStatusChange: (data) => {
    // Update this interface if the event is for us
    if (data.interface_id === parseInt(interfaceId) && interface_data.value) {
      interface_data.value = {
        ...interface_data.value,
        status: data.status,
        process_id: data.process_id,
        connected_clients: data.connected_client_count || 0
      }
    }
  },
  onClientConnected: (data) => {
    if (data.interface_id === parseInt(interfaceId) && interface_data.value) {
      interface_data.value.connected_clients = (interface_data.value.connected_clients || 0) + 1
    }
  },
  onClientDisconnected: (data) => {
    if (data.interface_id === parseInt(interfaceId) && interface_data.value && interface_data.value.connected_clients > 0) {
      interface_data.value.connected_clients = interface_data.value.connected_clients - 1
    }
  }
})

const loadingInterface = ref(true)
const loading = ref(false)
const interface_data = ref(null)
const activeTab = ref('overview')
const showCreateClientModal = ref(false)
const creatingClient = ref(false)
const clientFormData = ref({
  interface_id: interfaceId,
  client_name: '',
  client_type: 'client',
  user_id: '',
  assigned_ip: '',
  server_networks: '',
  peer_networks: '',
  cert_validity_days: 365,
  key_size: 4096
})

const loadInterface = async () => {
  try {
    loadingInterface.value = true
    const response = await getOpenVPNInterface(interfaceId)

    // Response IS the interface object directly (not wrapped)
    if (response && response.id) {
      interface_data.value = response
    }
  } catch (error) {
    console.error('Failed to load OpenVPN interface:', error)
  } finally {
    loadingInterface.value = false
  }
}

const startInterface = async () => {
  try {
    loading.value = true
    await startOpenVPNInterface(interfaceId)
    await loadInterface()
  } catch (error) {
    console.error('Failed to start interface:', error)
  } finally {
    loading.value = false
  }
}

const stopInterface = async () => {
  try {
    loading.value = true
    await stopOpenVPNInterface(interfaceId)
    await loadInterface()
  } catch (error) {
    console.error('Failed to stop interface:', error)
  } finally {
    loading.value = false
  }
}

const restartInterface = async () => {
  try {
    loading.value = true
    await restartOpenVPNInterface(interfaceId)
    await loadInterface()
  } catch (error) {
    console.error('Failed to restart interface:', error)
  } finally {
    loading.value = false
  }
}

const reloadInterface = async () => {
  try {
    loading.value = true
    await reloadOpenVPNInterface(interfaceId)
    await loadInterface()
  } catch (error) {
    console.error('Failed to reload interface:', error)
  } finally {
    loading.value = false
  }
}

const closeCreateClientModal = () => {
  showCreateClientModal.value = false
  clientFormData.value = {
    interface_id: interfaceId,
    client_name: '',
    client_type: 'client',
    user_id: '',
    assigned_ip: '',
    server_networks: '',
    peer_networks: '',
    cert_validity_days: 365,
    key_size: 4096
  }
}

const submitCreateClient = async () => {
  try {
    creatingClient.value = true

    // Map server_networks and peer_networks to OpenVPN API format
    const payload = {
      ...clientFormData.value,
      push_routes: clientFormData.value.server_networks
        ? clientFormData.value.server_networks.split(',').map(n => n.trim()).filter(n => n)
        : [],
      iroutes: clientFormData.value.peer_networks
        ? clientFormData.value.peer_networks.split(',').map(n => n.trim()).filter(n => n)
        : []
    }

    // Remove the fields that are not part of the API
    delete payload.server_networks
    delete payload.peer_networks

    await createOpenVPNClient(payload)
    await loadInterface()
    closeCreateClientModal()
  } catch (error) {
    console.error('Failed to create OpenVPN client:', error)
    alert('Failed to create client: ' + (error.message || 'Unknown error'))
  } finally {
    creatingClient.value = false
  }
}

const getStatusClass = (status) => {
  const statusInfo = formatStatus(status)
  return `${statusInfo.bgColor} ${statusInfo.textColor}`
}

onMounted(() => {
  loadInterface()
})
</script>
