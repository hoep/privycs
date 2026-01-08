<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn/openvpn/interfaces"
              class="p-2 hover:bg-surface-tertiary rounded-lg transition-colors"
            >
              <svg class="h-5 w-5 text-text-tertiary" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  {{ interface_data?.interface_name || 'Loading...' }}
                </h1>
                <p class="text-sm text-text-secondary">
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
                class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-700 disabled:opacity-50"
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
      <p class="mt-4 text-sm text-text-secondary">Loading interface details...</p>
    </div>

    <div v-else-if="!interface_data" class="max-w-7xl mx-auto px-6 py-12 text-center">
      <p class="text-primary-600 dark:text-primary-400">Interface not found</p>
      <router-link to="/vpn/openvpn/interfaces" class="mt-4 inline-block text-primary-600">
        Back to Interfaces
      </router-link>
    </div>

    <div v-else class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-text-secondary">Total Clients</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ interface_data.client_count || 0 }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <UsersIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>

        <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-text-secondary">Connected</p>
              <p class="mt-2 text-3xl font-bold text-primary-600 dark:text-primary-400">{{ interface_data.connected_clients || 0 }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <svg class="h-7 w-7 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-text-secondary">Listen Port</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ interface_data.listen_port }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <svg class="h-7 w-7 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M5.25 14.25h13.5m-13.5 0a3 3 0 01-3-3m3 3a3 3 0 100 6h13.5a3 3 0 100-6m-16.5-3a3 3 0 013-3h13.5a3 3 0 013 3m-19.5 0a4.5 4.5 0 01.9-2.7L5.737 5.1a3.375 3.375 0 012.7-1.35h7.126c1.062 0 2.062.5 2.7 1.35l2.587 3.45a4.5 4.5 0 01.9 2.7m0 0a3 3 0 01-3 3m0 3h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008zm-3 6h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-text-secondary">Protocol</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ interface_data.protocol?.toUpperCase() }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <svg class="h-7 w-7 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
              </svg>
            </div>
          </div>
        </div>
      </div>

      <!-- Tabs -->
      <div class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="border-b border-border">
          <nav class="-mb-px flex space-x-8 px-6" aria-label="Tabs">
            <button
              @click="activeTab = 'overview'"
              :class="[
                activeTab === 'overview'
                  ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                  : 'border-transparent text-text-secondary hover:border-border hover:text-text',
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
                  : 'border-transparent text-text-secondary hover:border-border hover:text-text',
                'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium'
              ]"
            >
              Clients
              <span class="ml-2 rounded-full bg-surface-tertiary px-2 py-0.5 text-xs font-medium">
                {{ interface_data.client_count || 0 }}
              </span>
            </button>
            <button
              @click="activeTab = 'configuration'"
              :class="[
                activeTab === 'configuration'
                  ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                  : 'border-transparent text-text-secondary hover:border-border hover:text-text',
                'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium'
              ]"
            >
              Configuration
            </button>
            <button
              v-if="isOverlayClientInterface"
              @click="activeTab = 'exitpool'"
              :class="[
                activeTab === 'exitpool'
                  ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                  : 'border-transparent text-text-secondary hover:border-border hover:text-text',
                'flex items-center gap-2 whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium'
              ]"
            >
              <LinkIcon class="h-4 w-4" />
              Exit Pool
            </button>
            <button
              v-if="isOverlayProviderInterface"
              @click="activeTab = 'exits'"
              :class="[
                activeTab === 'exits'
                  ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                  : 'border-transparent text-text-secondary hover:border-border hover:text-text',
                'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium'
              ]"
            >
              Exits
            </button>
          </nav>
        </div>

        <!-- Tab Content -->
        <div class="p-6">
          <!-- Overview Tab -->
          <div v-if="activeTab === 'overview'">
            <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2">
              <div>
                <dt class="text-sm font-medium text-text-secondary">Interface Name</dt>
                <dd class="mt-1 text-sm text-text">{{ interface_data.interface_name }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Interface Type</dt>
                <dd class="mt-1 text-sm text-text">{{ interface_data.interface_type }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Listen Address</dt>
                <dd class="mt-1 text-sm font-mono text-text">{{ interface_data.listen_address }}:{{ interface_data.listen_port }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Protocol</dt>
                <dd class="mt-1 text-sm text-text">{{ interface_data.protocol?.toUpperCase() }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Device Type</dt>
                <dd class="mt-1 text-sm text-text">{{ interface_data.device_type }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Topology</dt>
                <dd class="mt-1 text-sm text-text">{{ interface_data.topology }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Server Network</dt>
                <dd class="mt-1 text-sm font-mono text-text">{{ interface_data.server_network || '-' }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Cipher</dt>
                <dd class="mt-1 text-sm text-text">{{ interface_data.cipher }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Auth Digest</dt>
                <dd class="mt-1 text-sm text-text">{{ interface_data.auth_digest }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Max Clients</dt>
                <dd class="mt-1 text-sm text-text">{{ interface_data.max_clients }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Autostart</dt>
                <dd class="mt-1 text-sm text-text">{{ interface_data.autostart ? 'Enabled' : 'Disabled' }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Process ID</dt>
                <dd class="mt-1 text-sm font-mono text-text">{{ interface_data.process_id || '-' }}</dd>
              </div>
            </dl>
          </div>

          <!-- Clients Tab -->
          <div v-if="activeTab === 'clients'">
            <!-- Header with Add Client Button -->
            <div class="mb-4 flex items-center justify-between">
              <h3 class="text-lg font-medium text-text">Interface Clients</h3>
              <button
                @click="showCreateClientModal = true"
                class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
              >
                <PlusIcon class="-ml-0.5 h-5 w-5" />
                Add Client
              </button>
            </div>

            <div v-if="interface_data.clients && interface_data.clients.length > 0" class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead>
                  <tr>
                    <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase">Client Name</th>
                    <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase">IP Address</th>
                    <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase">Status</th>
                    <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase">Connection</th>
                    <th scope="col" class="px-3 py-3 text-right text-xs font-medium text-text-secondary uppercase">Actions</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-border">
                  <tr v-for="client in interface_data.clients" :key="client.id" class="hover:bg-surface-tertiary">
                    <td class="px-3 py-4 whitespace-nowrap text-sm font-medium text-text">
                      {{ client.client_name }}
                    </td>
                    <td class="px-3 py-4 whitespace-nowrap text-sm font-mono text-text-secondary">
                      {{ client.assigned_ip || client.virtual_address || '-' }}
                    </td>
                    <td class="px-3 py-4 whitespace-nowrap">
                      <span v-if="client.certificate_revoked" class="inline-flex items-center rounded-md bg-error-50 dark:bg-error-900/30 px-2 py-1 text-xs font-medium text-primary-700 dark:text-primary-300">
                        Revoked
                      </span>
                      <span v-else class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-2 py-1 text-xs font-medium text-success-700 dark:text-success-300">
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
                        <div class="flex-none rounded-full bg-text-tertiary/20 p-1">
                          <div class="h-1.5 w-1.5 rounded-full bg-text-tertiary"></div>
                        </div>
                        <p class="text-xs text-text-secondary">Offline</p>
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
              <UsersIcon class="mx-auto h-12 w-12 text-text-tertiary" />
              <h3 class="mt-2 text-sm font-medium text-text">No clients</h3>
              <p class="mt-1 text-sm text-text-secondary">Add clients to this interface to get started.</p>
            </div>
          </div>

          <!-- Configuration Tab -->
          <div v-if="activeTab === 'configuration'">
            <div class="space-y-4">
              <div>
                <h3 class="text-sm font-medium text-text mb-2">Push Routes</h3>
                <div v-if="interface.push_routes && interface.push_routes.length > 0" class="flex flex-wrap gap-2">
                  <span v-for="(route, idx) in interface.push_routes" :key="idx" class="inline-flex items-center rounded-md bg-surface-tertiary px-2 py-1 text-xs font-medium text-text-secondary">
                    {{ route }}
                  </span>
                </div>
                <p v-else class="text-sm text-text-secondary">No routes configured</p>
              </div>

              <div>
                <h3 class="text-sm font-medium text-text mb-2">Push DNS</h3>
                <div v-if="interface.push_dns && interface.push_dns.length > 0" class="flex flex-wrap gap-2">
                  <span v-for="(dns, idx) in interface.push_dns" :key="idx" class="inline-flex items-center rounded-md bg-primary-100 dark:bg-primary-900/30 px-2 py-1 text-xs font-medium text-info-600 dark:text-info-300">
                    {{ dns }}
                  </span>
                </div>
                <p v-else class="text-sm text-text-secondary">No DNS servers configured</p>
              </div>

              <div>
                <h3 class="text-sm font-medium text-text mb-2">Configuration File</h3>
                <p class="text-sm font-mono text-text-secondary">{{ interface_data.config_file_path }}</p>
              </div>
            </div>
          </div>

          <!-- Exit Pool Tab (overlay_clients only) -->
          <div v-if="activeTab === 'exitpool' && isOverlayClientInterface" class="space-y-6">
            <!-- Primary Provider Section -->
            <div class="bg-surface rounded-xl shadow-sm border border-border">
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <LinkIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div>
                    <h3 class="text-lg font-semibold text-text">Primary Provider</h3>
                    <p class="text-sm text-text-secondary">
                      All exits from this provider are automatically available
                    </p>
                  </div>
                </div>
              </div>

              <div class="p-6">
                <!-- Loading state -->
                <div v-if="primaryProviderLoading" class="flex items-center justify-center py-4">
                  <div class="animate-spin h-6 w-6 border-2 border-primary-500 border-t-transparent rounded-full"></div>
                </div>

                <!-- No provider linked -->
                <div v-else-if="!interface_data.overlay_provider_interface_id" class="text-center py-4">
                  <GlobeAltIcon class="h-10 w-10 text-text-tertiary mx-auto mb-2" />
                  <p class="text-sm text-text-secondary">No primary provider configured</p>
                  <p class="text-xs text-text-tertiary mt-1">
                    Link this client interface to a provider interface to access exits
                  </p>
                </div>

                <!-- Provider info -->
                <div v-else-if="primaryProvider" class="space-y-4">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-4">
                      <div class="w-12 h-12 bg-primary-600 rounded-lg flex items-center justify-center">
                        <GlobeAltIcon class="w-7 h-7 text-white" />
                      </div>
                      <div>
                        <div class="font-medium text-text text-lg">{{ primaryProvider.interface_name }}</div>
                        <div class="flex items-center space-x-3 text-sm text-text-secondary">
                          <span>{{ primaryProvider.agent_id }}</span>
                          <span class="text-text-tertiary">|</span>
                          <span>{{ primaryProvider.interface_type === 'wireguard' ? 'WireGuard' : 'OpenVPN' }}</span>
                        </div>
                      </div>
                    </div>
                    <button
                      @click="navigateToProvider"
                      class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-50 dark:bg-primary-900/20 px-3 py-2 text-sm font-medium text-primary-600 dark:text-primary-400 hover:bg-primary-100 dark:hover:bg-primary-900/30 transition-colors"
                    >
                      <ArrowTopRightOnSquareIcon class="h-4 w-4" />
                      View Provider
                    </button>
                  </div>

                  <!-- Provider stats -->
                  <div class="grid grid-cols-3 gap-4 pt-4 border-t border-border">
                    <div class="text-center">
                      <div class="text-2xl font-bold text-text">{{ primaryProvider.peer_count || primaryProvider.client_count || 0 }}</div>
                      <div class="text-xs text-text-secondary">Total Exits</div>
                    </div>
                    <div class="text-center">
                      <div class="text-2xl font-bold text-success-600">{{ primaryProvider.connected_peers || primaryProvider.connected_clients || 0 }}</div>
                      <div class="text-xs text-text-secondary">Connected</div>
                    </div>
                    <div class="text-center">
                      <div class="text-2xl font-bold text-text-tertiary">
                        {{ (primaryProvider.peer_count || primaryProvider.client_count || 0) - (primaryProvider.connected_peers || primaryProvider.connected_clients || 0) }}
                      </div>
                      <div class="text-xs text-text-secondary">Offline</div>
                    </div>
                  </div>

                  <!-- Routing policy -->
                  <div v-if="interface_data.overlay_routing_policy" class="pt-4 border-t border-border">
                    <div class="flex items-center justify-between">
                      <span class="text-sm text-text-secondary">Routing Policy</span>
                      <span class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium bg-info-50 text-info-700 dark:bg-info-900/20 dark:text-info-400">
                        {{ interface_data.overlay_routing_policy }}
                      </span>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Cross-Protocol Additional Exits Section -->
            <div class="space-y-2">
              <div class="flex items-center space-x-2 px-1">
                <h3 class="text-sm font-medium text-text-secondary">Additional Cross-Protocol Exits</h3>
                <div class="flex-1 h-px bg-border"></div>
              </div>
              <p class="text-xs text-text-tertiary px-1 mb-4">
                Assign exits from other providers or protocols to extend your exit pool beyond the primary provider.
              </p>

              <!-- ExitAssignmentPanel for cross-protocol assignments -->
              <ExitAssignmentPanel
                :interface-id="interface_data.id"
                vpn-type="openvpn"
                @updated="loadInterface"
              />
            </div>
          </div>

          <!-- Exits Tab (overlay_providers only) - Same structure as WireGuard -->
          <div v-if="activeTab === 'exits' && isOverlayProviderInterface" class="space-y-4">
            <!-- Header with stats -->
            <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <GlobeAltIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div>
                    <h3 class="text-lg font-semibold text-text">VPN Exit Points</h3>
                    <p class="text-sm text-text-secondary">
                      {{ interface_data.client_count || 0 }} exit points configured on this provider interface
                    </p>
                  </div>
                </div>
                <div class="flex items-center space-x-4">
                  <div class="text-center">
                    <div class="text-2xl font-bold text-success-600">{{ interface_data.connected_clients || 0 }}</div>
                    <div class="text-xs text-text-secondary">Connected</div>
                  </div>
                  <div class="text-center">
                    <div class="text-2xl font-bold text-text-secondary">{{ (interface_data.client_count || 0) - (interface_data.connected_clients || 0) }}</div>
                    <div class="text-xs text-text-secondary">Offline</div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Exits List -->
            <div class="bg-surface rounded-xl shadow-sm border border-border">
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-center justify-between">
                  <input
                    v-model="exitSearch"
                    type="text"
                    placeholder="Search exits by name, country, or endpoint..."
                    class="w-full max-w-md rounded-md border-border bg-background text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                  />
                  <div class="flex items-center space-x-2">
                    <select
                      v-model="exitHealthFilter"
                      class="rounded-md border-border bg-background text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                    >
                      <option value="all">All Status</option>
                      <option value="healthy">Healthy</option>
                      <option value="unhealthy">Unhealthy</option>
                      <option value="offline">Offline</option>
                    </select>
                  </div>
                </div>
              </div>

              <div class="divide-y divide-border max-h-[600px] overflow-y-auto">
                <div
                  v-for="client in filteredExitClients"
                  :key="client.id"
                  class="px-6 py-3 hover:bg-surface-secondary transition-colors"
                >
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-4">
                      <!-- Connection status indicator -->
                      <div
                        :class="[
                          'w-2.5 h-2.5 rounded-full',
                          client.is_connected ? 'bg-success-500 animate-pulse' : 'bg-text-tertiary'
                        ]"
                      ></div>

                      <!-- Exit info -->
                      <div>
                        <div class="font-medium text-text">{{ client.client_name }}</div>
                        <div class="flex items-center space-x-3 text-xs text-text-secondary mt-0.5">
                          <span v-if="client.real_address" :title="client.real_address">{{ truncateEndpoint(client.real_address) }}</span>
                          <span v-if="client.virtual_address" class="font-mono">{{ client.virtual_address }}</span>
                          <span v-if="client.latency_ms" class="flex items-center">
                            <ClockIcon class="h-3 w-3 mr-1" />
                            {{ client.latency_ms }}ms
                          </span>
                        </div>
                      </div>
                    </div>

                    <div class="flex items-center space-x-4">
                      <!-- Traffic stats -->
                      <div class="text-right text-xs">
                        <div class="text-text-secondary">
                          <span class="text-success-600">↓</span> {{ formatBytes(client.bytes_received) }}
                        </div>
                        <div class="text-text-secondary">
                          <span class="text-primary-600">↑</span> {{ formatBytes(client.bytes_sent) }}
                        </div>
                      </div>

                      <!-- Health status badge -->
                      <span
                        :class="[
                          'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium',
                          getHealthClass(client.health_status || (client.is_connected ? 'healthy' : 'offline'))
                        ]"
                      >
                        {{ client.health_status || (client.is_connected ? 'connected' : 'offline') }}
                      </span>
                    </div>
                  </div>
                </div>

                <div v-if="filteredExitClients.length === 0" class="p-8 text-center">
                  <p class="text-text-secondary">No exit points match your filter</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Add Client Modal -->
    <div v-if="showCreateClientModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div class="bg-surface rounded-lg max-w-2xl w-full mx-4 max-h-[90vh] overflow-hidden flex flex-col">
        <!-- Sticky Header -->
        <div class="px-6 py-4 border-b border-border flex items-center justify-between">
          <h3 class="text-lg font-medium text-text">Add Client to Interface</h3>
          <button @click="closeCreateClientModal" class="text-text-tertiary hover:text-text-secondary">
            <XMarkIcon class="h-6 w-6" />
          </button>
        </div>

        <!-- Scrollable Content -->
        <div class="flex-1 overflow-y-auto p-6">
          <form @submit.prevent="submitCreateClient" class="space-y-6">
            <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
              <!-- Client Name -->
              <div class="sm:col-span-2">
                <label class="block text-sm font-medium text-text">
                  Client Name *
                </label>
                <input
                  v-model="clientFormData.client_name"
                  type="text"
                  required
                  placeholder="client-01"
                  class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 bg-surface text-text sm:text-sm"
                />
              </div>

              <!-- Client Type -->
              <div class="sm:col-span-2">
                <label class="block text-sm font-medium text-text">
                  Client Type
                </label>
                <select
                  v-model="clientFormData.client_type"
                  class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 bg-surface text-text sm:text-sm"
                >
                  <option value="client">Standard Client</option>
                  <option value="server">Server-to-Server</option>
                  <option value="mobile">Mobile Device</option>
                </select>
              </div>

              <!-- Network Configuration (only for non-overlay_clients interfaces) -->
              <div v-if="!isOverlayClientInterface" class="sm:col-span-2">
                <NetworkSelector
                  v-model:serverNetworks="clientFormData.server_networks"
                  v-model:peerNetworks="clientFormData.peer_networks"
                  serverLabel="Networks Behind Server"
                  peerLabel="Networks Behind Client"
                  serverHelpText="Networks this client can reach through the VPN server"
                  peerHelpText="Networks behind this client that the server can route to"
                />
              </div>

              <!-- Bypass Networks (only for overlay_clients interfaces) -->
              <div v-if="isOverlayClientInterface" class="sm:col-span-2">
                <BypassNetworkSelector v-model="clientFormData.bypass_networks" />
              </div>

              <!-- User ID (Optional) -->
              <div>
                <label class="block text-sm font-medium text-text">
                  User ID (Optional)
                </label>
                <input
                  v-model="clientFormData.user_id"
                  type="text"
                  placeholder="user123"
                  class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 bg-surface text-text sm:text-sm"
                />
                <p class="mt-1 text-xs text-text-secondary">Link client to user account</p>
              </div>

              <!-- Static IP (Optional) -->
              <div>
                <label class="block text-sm font-medium text-text">
                  Static IP (Optional)
                </label>
                <input
                  v-model="clientFormData.assigned_ip"
                  type="text"
                  placeholder="10.8.0.100"
                  pattern="^(?:[0-9]{1,3}\.){3}[0-9]{1,3}$"
                  class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 bg-surface text-text sm:text-sm"
                />
                <p class="mt-1 text-xs text-text-secondary">Leave empty for dynamic IP</p>
              </div>

              <!-- Certificate Validity -->
              <div>
                <label class="block text-sm font-medium text-text">
                  Certificate Validity (Days)
                </label>
                <NumberInput
                  v-model="clientFormData.cert_validity_days"
                  :min="1"
                  :max="3650"
                  inputClass="mt-1"
                />
              </div>

              <!-- Key Size -->
              <div>
                <label class="block text-sm font-medium text-text">
                  Key Size (bits)
                </label>
                <select
                  v-model.number="clientFormData.key_size"
                  class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 bg-surface text-text sm:text-sm"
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
        <div class="px-6 py-4 border-t border-border flex justify-end space-x-3">
          <button
            @click="closeCreateClientModal"
            type="button"
            class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-md hover:bg-surface-tertiary"
          >
            Cancel
          </button>
          <button
            @click="submitCreateClient"
            :disabled="creatingClient"
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-500 disabled:opacity-50"
          >
            {{ creatingClient ? 'Adding...' : 'Add Client' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { GlobeAltIcon, UsersIcon, PlayIcon, StopIcon, ArrowPathIcon, PlusIcon, XMarkIcon, LinkIcon, ArrowTopRightOnSquareIcon, ClockIcon } from '@heroicons/vue/24/outline'
import {
  getOpenVPNInterface,
  startOpenVPNInterface,
  stopOpenVPNInterface,
  restartOpenVPNInterface,
  reloadOpenVPNInterface,
  createOpenVPNClient
} from '@/services/openvpnApi'
import { addPeerBypassNetwork } from '@/services/overlayClientRoutingApi'
import { formatStatus } from '@/types/openvpn'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import { useOpenVPNWebSocket } from '@/composables/useOpenVPNWebSocket'
import { useToast } from '@/composables/useToast'
import NumberInput from '@/components/ui/NumberInput.vue'
import ExitAssignmentPanel from '@/components/overlay/ExitAssignmentPanel.vue'
import { apiRequest } from '@/config/api.js'

const { showToast } = useToast()

const route = useRoute()
const router = useRouter()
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
// Initialize activeTab from query parameter if provided, otherwise default to 'overview'
const activeTab = ref(route.query.tab || 'overview')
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
  bypass_networks: '',
  cert_validity_days: 365,
  key_size: 4096
})

// Primary provider state (for overlay_clients)
const primaryProvider = ref(null)
const primaryProviderLoading = ref(false)

// Exit points search and filter (for overlay_providers)
const exitSearch = ref('')
const exitHealthFilter = ref('all')

// Check if this interface is an overlay_clients interface
const isOverlayClientInterface = computed(() => {
  return interface_data.value?.interface_role === 'overlay_clients'
})

// Check if this interface is an overlay_providers interface
const isOverlayProviderInterface = computed(() => {
  return interface_data.value?.interface_role === 'overlay_providers'
})

// Filter exit clients based on search and health filter (for overlay_providers)
const filteredExitClients = computed(() => {
  if (!interface_data.value?.clients) return []

  let clients = [...interface_data.value.clients]

  // Apply search filter
  if (exitSearch.value) {
    const search = exitSearch.value.toLowerCase()
    clients = clients.filter(client =>
      client.client_name?.toLowerCase().includes(search) ||
      client.real_address?.toLowerCase().includes(search) ||
      client.virtual_address?.toLowerCase().includes(search)
    )
  }

  // Apply health filter
  if (exitHealthFilter.value !== 'all') {
    clients = clients.filter(client => {
      const status = client.health_status || (client.is_connected ? 'healthy' : 'offline')
      return status === exitHealthFilter.value
    })
  }

  return clients
})

// Helper functions for exits display
const truncateEndpoint = (endpoint) => {
  if (!endpoint) return ''
  if (endpoint.length <= 30) return endpoint
  return endpoint.substring(0, 27) + '...'
}

const formatBytes = (bytes) => {
  if (!bytes || bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return (bytes / Math.pow(1024, i)).toFixed(1) + ' ' + units[i]
}

const getHealthClass = (status) => {
  switch (status) {
    case 'healthy':
    case 'connected':
      return 'bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-300'
    case 'degraded':
      return 'bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300'
    case 'unhealthy':
    case 'unreachable':
      return 'bg-error-100 dark:bg-error-900/30 text-error-700 dark:text-error-300'
    case 'offline':
    default:
      return 'bg-surface-tertiary text-text-secondary'
  }
}

const loadInterface = async () => {
  try {
    loadingInterface.value = true
    const response = await getOpenVPNInterface(interfaceId)

    // Response IS the interface object directly (not wrapped)
    if (response && response.id) {
      // Allow overlay_clients and overlay_providers interfaces
      if (response.interface_role !== 'overlay_clients' && response.interface_role !== 'overlay_providers') {
        console.warn('Interface detail view only available for overlay interfaces')
        router.push('/interfaces')
        return
      }

      interface_data.value = response

      // Load primary provider for overlay_clients
      if (response.overlay_provider_interface_id) {
        loadPrimaryProvider()
      }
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
    bypass_networks: '',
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
    delete payload.bypass_networks

    const createdClient = await createOpenVPNClient(payload)

    // For overlay_clients interfaces, save bypass networks if provided
    if (isOverlayClientInterface.value && clientFormData.value.bypass_networks) {
      const bypassNetworks = clientFormData.value.bypass_networks.split(',').map(n => n.trim()).filter(n => n)
      const clientId = createdClient?.id || createdClient?.client_id

      if (clientId && bypassNetworks.length > 0) {
        for (const network of bypassNetworks) {
          try {
            await addPeerBypassNetwork(clientId, network)
          } catch (err) {
            console.error('Failed to add bypass network:', network, err)
          }
        }
      }
    }

    await loadInterface()
    closeCreateClientModal()
  } catch (error) {
    console.error('Failed to create OpenVPN client:', error)
    showToast('Failed to create client: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    creatingClient.value = false
  }
}

const getStatusClass = (status) => {
  const statusInfo = formatStatus(status)
  return `${statusInfo.bgColor} ${statusInfo.textColor}`
}

// Load primary provider details for overlay_clients
const loadPrimaryProvider = async () => {
  if (!interface_data.value?.overlay_provider_interface_id) {
    primaryProvider.value = null
    return
  }

  primaryProviderLoading.value = true
  try {
    const response = await apiRequest(`/api/v1/interfaces/${interface_data.value.overlay_provider_interface_id}`)
    primaryProvider.value = response
  } catch (err) {
    console.error('Failed to load primary provider:', err)
    primaryProvider.value = null
  } finally {
    primaryProviderLoading.value = false
  }
}

// Navigate to provider interface
const navigateToProvider = () => {
  if (primaryProvider.value?.id) {
    // Route to WireGuard or OpenVPN detail view based on interface type
    const interfaceType = primaryProvider.value.interface_type
    if (interfaceType === 'wireguard') {
      router.push(`/interfaces/wireguard/${primaryProvider.value.id}`)
    } else {
      router.push(`/interfaces/openvpn/${primaryProvider.value.id}`)
    }
  }
}

onMounted(() => {
  loadInterface()
})
</script>
