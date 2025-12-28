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
                  Create OpenVPN Interface
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Configure a new OpenVPN server or client interface
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Progress Steps -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <nav aria-label="Progress">
        <ol role="list" class="flex items-center justify-center">
          <li v-for="(step, index) in steps" :key="step.name" :class="index !== steps.length - 1 ? 'pr-8 sm:pr-20' : ''" class="relative">
            <template v-if="currentStep > index + 1">
              <div class="absolute inset-0 flex items-center" aria-hidden="true">
                <div class="h-0.5 w-full bg-primary-600"></div>
              </div>
              <span class="relative flex h-8 w-8 items-center justify-center rounded-full bg-primary-600">
                <CheckIcon class="h-5 w-5 text-white" />
              </span>
            </template>
            <template v-else-if="currentStep === index + 1">
              <div class="absolute inset-0 flex items-center" aria-hidden="true">
                <div class="h-0.5 w-full bg-gray-200 dark:bg-gray-700"></div>
              </div>
              <span class="relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-primary-600 bg-white dark:bg-gray-900">
                <span class="h-2.5 w-2.5 rounded-full bg-primary-600"></span>
              </span>
            </template>
            <template v-else>
              <div class="absolute inset-0 flex items-center" aria-hidden="true">
                <div class="h-0.5 w-full bg-gray-200 dark:bg-gray-700"></div>
              </div>
              <span class="relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900">
                <span class="h-2.5 w-2.5 rounded-full bg-transparent"></span>
              </span>
            </template>
            <span class="absolute top-10 left-1/2 transform -translate-x-1/2 w-max text-xs font-medium" :class="currentStep >= index + 1 ? 'text-primary-600 dark:text-primary-400' : 'text-gray-500 dark:text-gray-400'">
              {{ step.name }}
            </span>
          </li>
        </ol>
      </nav>
    </div>

    <!-- Step Content -->
    <div class="max-w-4xl mx-auto px-6 pb-12">
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-8">

        <!-- Step 1: Role & Mode Selection -->
        <div v-if="currentStep === 1" class="space-y-8">
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-2">Select Interface Role & Mode</h2>
            <p class="text-sm text-gray-500 dark:text-gray-400">Choose the primary purpose and connection type for this OpenVPN interface</p>
          </div>

          <!-- Role Selection -->
          <div>
            <label class="text-base font-semibold text-gray-900 dark:text-white mb-4 block">Interface Role</label>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <button
                v-for="role in roles"
                :key="role.id"
                type="button"
                @click="formData.interface_role = role.id"
                :class="[
                  'p-6 rounded-lg border-2 transition-all text-left',
                  formData.interface_role === role.id
                    ? 'border-primary-600 bg-primary-50 dark:bg-primary-900/20'
                    : 'border-gray-300 dark:border-gray-600 hover:border-primary-400 dark:hover:border-primary-500'
                ]"
              >
                <div class="flex items-start space-x-4">
                  <div :class="['p-2 rounded-lg', role.iconBg]">
                    <component :is="role.icon" class="h-6 w-6" :class="role.iconColor" />
                  </div>
                  <div class="flex-1">
                    <h3 class="font-semibold text-gray-900 dark:text-white">{{ role.name }}</h3>
                    <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">{{ role.description }}</p>
                  </div>
                </div>
              </button>
            </div>
          </div>

          <!-- Mode Selection -->
          <div>
            <label class="text-base font-semibold text-gray-900 dark:text-white mb-4 block">Interface Mode</label>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
              <button
                v-for="mode in modes"
                :key="mode.id"
                type="button"
                @click="formData.interface_mode = mode.id"
                :class="[
                  'p-6 rounded-lg border-2 transition-all text-left',
                  formData.interface_mode === mode.id
                    ? 'border-primary-600 bg-primary-50 dark:bg-primary-900/20'
                    : 'border-gray-300 dark:border-gray-600 hover:border-primary-400 dark:hover:border-primary-500'
                ]"
              >
                <h3 class="font-semibold text-gray-900 dark:text-white">{{ mode.name }}</h3>
                <p class="text-sm text-gray-500 dark:text-gray-400 mt-2">{{ mode.description }}</p>
              </button>
            </div>
          </div>

          <!-- Role + Mode Combination Info -->
          <div v-if="formData.interface_role && formData.interface_mode" class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4">
            <div class="flex items-start space-x-3">
              <InformationCircleIcon class="h-5 w-5 text-info-600 dark:text-info-400 mt-0.5" />
              <div class="flex-1">
                <h4 class="text-sm font-medium text-info-900 dark:text-info-300">Configuration: {{ getRoleModeLabel }}</h4>
                <p class="text-sm text-info-700 dark:text-info-400 mt-1">{{ getRoleModeDescription }}</p>
              </div>
            </div>
          </div>

          <!-- Overlay Provider Configuration (shown when overlay_clients role is selected) -->
          <div v-if="formData.interface_role === 'overlay_clients'" class="space-y-4 p-4 rounded-lg border border-primary-200 dark:border-primary-700 bg-primary-50 dark:bg-primary-900/20">
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white flex items-center gap-2">
              <AdjustmentsHorizontalIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
              Overlay Provider Configuration
            </h4>

            <!-- Provider Interface Selection -->
            <div>
              <label for="overlay-provider-interface" class="block text-sm font-medium text-gray-900 dark:text-white">
                Provider Interface
              </label>
              <select
                id="overlay-provider-interface"
                v-model="formData.overlay_provider_interface_id"
                class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              >
                <option :value="null">Select provider interface...</option>
                <option v-for="iface in overlayProviderInterfaces" :key="`${iface.vpn_type}-${iface.id}`" :value="iface.id">
                  {{ iface.display_name }}
                </option>
              </select>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                Link to any overlay_providers interface (WireGuard or OpenVPN)
              </p>
            </div>

            <!-- Routing Policy Selection -->
            <div>
              <label for="overlay-routing-policy" class="block text-sm font-medium text-gray-900 dark:text-white">
                Routing Policy
              </label>
              <select
                id="overlay-routing-policy"
                v-model="formData.overlay_routing_policy"
                class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              >
                <option v-for="policy in overlayRoutingPolicies" :key="policy.id" :value="policy.id">
                  {{ policy.name }}
                </option>
              </select>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ overlayRoutingPolicies.find(p => p.id === formData.overlay_routing_policy)?.description }}
              </p>
            </div>

            <div v-if="overlayProviderInterfaces.length === 0" class="text-sm text-warning-600 dark:text-warning-400 flex items-center gap-2">
              <XCircleIcon class="h-4 w-4" />
              No overlay provider interfaces found. Create a WireGuard or OpenVPN interface with overlay_providers role first.
            </div>
          </div>
        </div>

        <!-- Step 2: Basic Configuration -->
        <div v-if="currentStep === 2" class="space-y-6">
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-2">Basic Configuration</h2>
            <p class="text-sm text-gray-500 dark:text-gray-400">Configure the fundamental interface settings</p>
          </div>

          <form @submit.prevent class="space-y-6">
            <!-- Agent Selection -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Target Agent <span class="text-error-500">*</span>
              </label>
              <Menu as="div" class="relative">
                <MenuButton class="inline-flex w-full justify-between gap-x-1.5 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600">
                  {{ selectedAgent?.name || 'Select Agent' }}
                  <ChevronDownIcon class="-mr-1 h-5 w-5 text-gray-400" />
                </MenuButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform opacity-100 scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-md bg-white dark:bg-gray-700 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none max-h-60 overflow-auto">
                    <div class="py-1">
                      <MenuItem v-for="agent in agents" :key="agent.id" v-slot="{ active }">
                        <button
                          type="button"
                          @click="selectAgent(agent)"
                          :class="[
                            active ? 'bg-gray-100 dark:bg-gray-600 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300',
                            'flex items-center px-4 py-2 text-sm w-full text-left'
                          ]"
                        >
                          <span :class="[agent.status === 'connected' ? 'bg-success-500' : 'bg-gray-400', 'inline-block w-2 h-2 rounded-full mr-2']"></span>
                          {{ agent.name }}
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
              <p v-if="!formData.agent_id" class="mt-1 text-xs text-error-600 dark:text-error-400">Agent selection required</p>
            </div>

            <!-- Interface Name -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Interface Name <span class="text-error-500">*</span>
              </label>
              <input
                v-model="formData.interface_name"
                type="text"
                required
                placeholder="ovpn0"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">OpenVPN interface name (e.g., ovpn0, ovpn1)</p>
            </div>

            <!-- Port -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Listen Port <span class="text-error-500">*</span>
              </label>
              <input
                v-model.number="formData.port"
                type="number"
                min="1"
                max="65535"
                required
                placeholder="1194"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Default: 1194 (UDP) or 443 (TCP)</p>
            </div>

            <!-- Protocol -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Protocol</label>
              <select
                v-model="formData.protocol"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500"
              >
                <option value="udp">UDP (Recommended)</option>
                <option value="tcp">TCP</option>
              </select>
            </div>

            <!-- Server Network with Interface IP -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Interface IP / Server Network <span class="text-error-500">*</span>
              </label>
              <input
                v-model="formData.server_network"
                @input="parseServerNetwork"
                type="text"
                required
                placeholder="10.8.0.254/24"
                :class="[
                  'w-full rounded-md bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono',
                  serverNetworkError ? 'border-error-500 focus:border-error-500 focus:ring-error-500' : 'border-gray-300 dark:border-gray-600'
                ]"
              />
              <p v-if="serverNetworkError" class="mt-1 text-xs text-error-500">{{ serverNetworkError }}</p>
              <div v-else-if="networkInfo" class="mt-2 p-3 bg-info-50 dark:bg-info-900/20 rounded-lg border border-info-200 dark:border-info-800">
                <div class="flex items-start space-x-2">
                  <InformationCircleIcon class="h-4 w-4 text-info-600 dark:text-info-400 mt-0.5 flex-shrink-0" />
                  <div class="text-xs text-info-700 dark:text-info-300 space-y-1">
                    <p><span class="font-medium">Interface IP:</span> <code class="bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.interfaceIP }}</code></p>
                    <p><span class="font-medium">Network:</span> <code class="bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.network }}</code></p>
                    <p><span class="font-medium">Client IP Range:</span> <code class="bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.clientRange }}</code></p>
                    <p><span class="font-medium">Available IPs:</span> {{ networkInfo.availableCount }}</p>
                  </div>
                </div>
              </div>
              <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                Enter the interface IP with CIDR notation (e.g., <code class="bg-gray-100 dark:bg-gray-700 px-1 rounded">10.8.0.254/24</code>).
                The interface will use this IP, clients get IPs from the remaining pool.
              </p>
            </div>

            <!-- IPv6 Server Network -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                IPv6 Interface IP / Server Network
              </label>
              <input
                v-model="formData.server_network_ipv6"
                @input="parseServerNetworkIPv6"
                type="text"
                placeholder="fd00:vpn::1/64"
                :class="[
                  'w-full rounded-md bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono',
                  serverNetworkIPv6Error ? 'border-error-500 focus:border-error-500 focus:ring-error-500' : 'border-gray-300 dark:border-gray-600'
                ]"
              />
              <p v-if="serverNetworkIPv6Error" class="mt-1 text-xs text-error-500">{{ serverNetworkIPv6Error }}</p>
              <div v-else-if="networkInfoIPv6" class="mt-2 p-3 bg-secondary-50 dark:bg-secondary-900/20 rounded-lg border border-secondary-200 dark:border-secondary-800">
                <div class="flex items-start space-x-2">
                  <InformationCircleIcon class="h-4 w-4 text-secondary-600 dark:text-secondary-400 mt-0.5 flex-shrink-0" />
                  <div class="text-xs text-secondary-700 dark:text-secondary-300 space-y-1">
                    <p><span class="font-medium">Interface IPv6:</span> <code class="bg-secondary-100 dark:bg-secondary-800 px-1 rounded">{{ networkInfoIPv6.interfaceIP }}</code></p>
                    <p><span class="font-medium">Network:</span> <code class="bg-secondary-100 dark:bg-secondary-800 px-1 rounded">{{ networkInfoIPv6.network }}</code></p>
                  </div>
                </div>
              </div>
              <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                Optional: IPv6 interface address with prefix (e.g., <code class="bg-gray-100 dark:bg-gray-700 px-1 rounded">fd00:vpn::1/64</code>)
              </p>
            </div>

            <!-- DNS Servers -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">DNS Servers</label>
              <input
                v-model="formData.dns_servers"
                type="text"
                placeholder="1.1.1.1, 8.8.8.8"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Comma-separated DNS server IPs to push to clients</p>
            </div>

            <!-- Push Routes -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Push Routes</label>
              <input
                v-model="formData.push_routes"
                type="text"
                placeholder="192.168.1.0/24, 10.0.0.0/8"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Comma-separated routes to push to clients</p>
            </div>
          </form>
        </div>

        <!-- Step 3: Review -->
        <div v-if="currentStep === 3" class="space-y-6">
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-2">Review Configuration</h2>
            <p class="text-sm text-gray-500 dark:text-gray-400">Verify your settings before creating the interface</p>
          </div>

          <dl class="divide-y divide-gray-200 dark:divide-gray-700">
            <div class="py-4">
              <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Role & Mode</dt>
              <dd class="mt-1 text-sm text-gray-900 dark:text-white">{{ getRoleModeLabel }}</dd>
            </div>
            <div class="py-4">
              <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Agent</dt>
              <dd class="mt-1 text-sm text-gray-900 dark:text-white">{{ selectedAgent?.name || '-' }}</dd>
            </div>
            <div class="py-4">
              <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Interface Name</dt>
              <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-white">{{ formData.interface_name || '-' }}</dd>
            </div>
            <div class="py-4">
              <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Listen Port</dt>
              <dd class="mt-1 text-sm text-gray-900 dark:text-white">{{ formData.protocol.toUpperCase() }}:{{ formData.port }}</dd>
            </div>
            <div class="py-4">
              <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Server Network (IPv4)</dt>
              <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-white">
                {{ formData.server_network || '-' }}
                <span v-if="networkInfo" class="text-gray-500 dark:text-gray-400 ml-2">(Interface: {{ networkInfo.interfaceIP }})</span>
              </dd>
            </div>
            <div v-if="formData.server_network_ipv6" class="py-4">
              <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Server Network (IPv6)</dt>
              <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-white">
                {{ formData.server_network_ipv6 }}
                <span v-if="networkInfoIPv6" class="text-gray-500 dark:text-gray-400 ml-2">(Interface: {{ networkInfoIPv6.interfaceIP }})</span>
              </dd>
            </div>
            <div v-if="formData.dns_servers" class="py-4">
              <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">DNS Servers</dt>
              <dd class="mt-1 text-sm text-gray-900 dark:text-white">{{ formData.dns_servers }}</dd>
            </div>
            <div v-if="formData.push_routes" class="py-4">
              <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Push Routes</dt>
              <dd class="mt-1 text-sm text-gray-900 dark:text-white">{{ formData.push_routes }}</dd>
            </div>
            <!-- Overlay Configuration (only shown for overlay_clients role) -->
            <template v-if="formData.interface_role === 'overlay_clients'">
              <div class="py-4">
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Provider Interface</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-white">
                  {{ overlayProviderInterfaces.find(i => i.id === formData.overlay_provider_interface_id)?.display_name || 'Not selected' }}
                </dd>
              </div>
              <div class="py-4">
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Routing Policy</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-white">
                  {{ overlayRoutingPolicies.find(p => p.id === formData.overlay_routing_policy)?.name || formData.overlay_routing_policy }}
                </dd>
              </div>
            </template>
          </dl>
        </div>

        <!-- Navigation Buttons -->
        <div class="mt-8 flex justify-between pt-6 border-t border-gray-200 dark:border-gray-700">
          <button
            v-if="currentStep > 1"
            type="button"
            @click="previousStep"
            class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
          >
            Previous
          </button>
          <div v-else></div>

          <div class="flex items-center space-x-3">
            <router-link
              to="/vpn/openvpn/interfaces"
              class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
            >
              Cancel
            </router-link>
            <button
              v-if="currentStep < 3"
              type="button"
              @click="nextStep"
              :disabled="!canProceed"
              class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Next
            </button>
            <button
              v-else
              type="button"
              @click="createInterface"
              :disabled="creating"
              class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-500 disabled:opacity-50"
            >
              {{ creating ? 'Creating...' : 'Create Interface' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  GlobeAltIcon,
  CheckIcon,
  InformationCircleIcon,
  ChevronDownIcon,
  ServerIcon,
  ShareIcon,
  CloudIcon,
  AdjustmentsHorizontalIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import { createOpenVPNInterface } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api'

const router = useRouter()

// Steps
const steps = [
  { name: 'Role & Mode', number: 1 },
  { name: 'Configuration', number: 2 },
  { name: 'Review', number: 3 }
]

const currentStep = ref(1)
const creating = ref(false)
const agents = ref([])
const selectedAgent = ref(null)

// Form Data
const formData = ref({
  agent_id: '',
  interface_name: 'ovpn0',
  interface_role: '',
  interface_mode: '',
  port: 1194,
  protocol: 'udp',
  server_network: '10.8.0.254/24',
  server_network_ipv6: '',
  dns_servers: '',
  push_routes: '',
  // Overlay client settings (when role is overlay_clients)
  overlay_provider_interface_id: null,
  overlay_routing_policy: 'lowest_latency'
})

// Overlay provider interfaces (OpenVPN type)
const overlayProviderInterfaces = ref([])

// Overlay routing policies (same as WireGuard for consistency)
const overlayRoutingPolicies = [
  { id: 'lowest_latency', name: 'Lowest Latency', description: 'Route through provider with lowest latency' },
  { id: 'round_robin', name: 'Round Robin', description: 'Rotate between healthy providers' },
  { id: 'geo_nearest', name: 'Geo Nearest', description: 'Route based on client country' },
  { id: 'manual', name: 'Manual', description: 'Use specific provider peer' }
]

// Fetch ALL overlay provider interfaces (both WireGuard and OpenVPN)
const fetchOverlayProviderInterfaces = async () => {
  try {
    const allProviders = []

    // Fetch WireGuard overlay provider interfaces
    try {
      const { getProviderInterfaces } = await import('@/services/overlayApi.js')
      const wgData = await getProviderInterfaces()
      const wgInterfaces = (wgData.interfaces || []).map(iface => ({
        ...iface,
        vpn_type: 'wireguard',
        display_name: `${iface.interface_name} (${iface.agent_id}) [WireGuard]`
      }))
      allProviders.push(...wgInterfaces)
    } catch (err) {
      console.warn('Failed to fetch WireGuard overlay providers:', err)
    }

    // Fetch OpenVPN overlay provider interfaces
    try {
      const ovpnResponse = await apiRequest('/api/v1/openvpn/interfaces')
      if (ovpnResponse && Array.isArray(ovpnResponse)) {
        const ovpnInterfaces = ovpnResponse
          .filter(iface => iface.interface_role === 'overlay_providers')
          .map(iface => ({
            ...iface,
            vpn_type: 'openvpn',
            display_name: `${iface.interface_name} (${iface.agent_id}) [OpenVPN]`
          }))
        allProviders.push(...ovpnInterfaces)
      }
    } catch (err) {
      console.warn('Failed to fetch OpenVPN overlay providers:', err)
    }

    overlayProviderInterfaces.value = allProviders
  } catch (err) {
    console.error('Failed to fetch overlay provider interfaces:', err)
    overlayProviderInterfaces.value = []
  }
}

// Network validation state
const serverNetworkError = ref('')
const serverNetworkIPv6Error = ref('')
const networkInfo = ref(null)
const networkInfoIPv6 = ref(null)

// Parse IPv4 CIDR and calculate network info
const parseServerNetwork = () => {
  const input = formData.value.server_network
  serverNetworkError.value = ''
  networkInfo.value = null

  if (!input) return

  // Parse IP/CIDR format
  const match = input.match(/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\/(\d{1,2})$/)
  if (!match) {
    serverNetworkError.value = 'Invalid format. Use IP/CIDR notation (e.g., 10.8.0.254/24)'
    return
  }

  const octets = [parseInt(match[1]), parseInt(match[2]), parseInt(match[3]), parseInt(match[4])]
  const prefix = parseInt(match[5])

  // Validate octets
  if (octets.some(o => o < 0 || o > 255)) {
    serverNetworkError.value = 'Invalid IP address. Each octet must be 0-255'
    return
  }

  // Validate prefix
  if (prefix < 8 || prefix > 30) {
    serverNetworkError.value = 'Prefix must be between /8 and /30'
    return
  }

  // Calculate network details
  const interfaceIP = octets.join('.')
  const mask = ~((1 << (32 - prefix)) - 1) >>> 0
  const ipInt = (octets[0] << 24) + (octets[1] << 16) + (octets[2] << 8) + octets[3]
  const networkInt = (ipInt & mask) >>> 0
  const broadcastInt = (networkInt | ~mask) >>> 0

  const networkIP = [
    (networkInt >>> 24) & 255,
    (networkInt >>> 16) & 255,
    (networkInt >>> 8) & 255,
    networkInt & 255
  ].join('.')

  const firstHost = networkInt + 1
  const lastHost = broadcastInt - 1
  const interfaceIPInt = ipInt >>> 0

  // Calculate client range (excluding interface IP, network, and broadcast)
  let rangeStart = firstHost
  let rangeEnd = lastHost

  // Format range IPs
  const formatIP = (int) => [
    (int >>> 24) & 255,
    (int >>> 16) & 255,
    (int >>> 8) & 255,
    int & 255
  ].join('.')

  // Adjust range description based on interface IP position
  let clientRange = ''
  const totalHosts = lastHost - firstHost + 1
  let availableCount = totalHosts - 1 // Minus interface IP

  if (interfaceIPInt === firstHost) {
    clientRange = `${formatIP(firstHost + 1)} - ${formatIP(lastHost)}`
  } else if (interfaceIPInt === lastHost) {
    clientRange = `${formatIP(firstHost)} - ${formatIP(lastHost - 1)}`
  } else if (interfaceIPInt > firstHost && interfaceIPInt < lastHost) {
    clientRange = `${formatIP(firstHost)} - ${formatIP(interfaceIPInt - 1)}, ${formatIP(interfaceIPInt + 1)} - ${formatIP(lastHost)}`
  } else {
    serverNetworkError.value = 'Interface IP must be within the network range'
    return
  }

  networkInfo.value = {
    interfaceIP,
    network: `${networkIP}/${prefix}`,
    clientRange,
    availableCount,
    firstHost: formatIP(firstHost),
    lastHost: formatIP(lastHost),
    prefix
  }
}

// Parse IPv6 CIDR
const parseServerNetworkIPv6 = () => {
  const input = formData.value.server_network_ipv6
  serverNetworkIPv6Error.value = ''
  networkInfoIPv6.value = null

  if (!input) return

  // Basic IPv6/prefix validation
  const match = input.match(/^([a-fA-F0-9:]+)\/(\d{1,3})$/)
  if (!match) {
    serverNetworkIPv6Error.value = 'Invalid format. Use IPv6/prefix notation (e.g., fd00:vpn::1/64)'
    return
  }

  const ipv6 = match[1]
  const prefix = parseInt(match[2])

  // Validate prefix
  if (prefix < 48 || prefix > 126) {
    serverNetworkIPv6Error.value = 'Prefix must be between /48 and /126 for VPN use'
    return
  }

  // Basic IPv6 format check (simplified)
  if (!ipv6.includes(':')) {
    serverNetworkIPv6Error.value = 'Invalid IPv6 address format'
    return
  }

  // Calculate network (simplified - just show the prefix)
  const parts = ipv6.split('::')
  let networkPrefix = ipv6
  if (parts.length === 2) {
    // Has :: compression
    networkPrefix = parts[0] || '0'
  }

  networkInfoIPv6.value = {
    interfaceIP: ipv6,
    network: `${networkPrefix}::/${prefix}`,
    prefix
  }
}

// Initialize network info on mount
const initNetworkInfo = () => {
  if (formData.value.server_network) {
    parseServerNetwork()
  }
}

// Roles - matching WireGuard UX exactly
const roles = [
  {
    id: 'server',
    name: 'VPN Server',
    description: 'Standard OpenVPN server for remote client access',
    icon: ServerIcon,
    iconBg: 'bg-primary-100 dark:bg-primary-900/30',
    iconColor: 'text-primary-600 dark:text-primary-400'
  },
  {
    id: 'routing',
    name: 'Site-to-Site',
    description: 'Connect remote networks and offices with transparent routing',
    icon: ShareIcon,
    iconBg: 'bg-info-100 dark:bg-info-900/30',
    iconColor: 'text-info-600 dark:text-info-400'
  },
  {
    id: 'overlay_providers',
    name: 'Overlay Providers',
    description: 'Interface for external VPN provider connections (Mullvad, NordVPN, etc.). Outgoing connections only.',
    icon: CloudIcon,
    iconBg: 'bg-secondary-100 dark:bg-secondary-900/30',
    iconColor: 'text-secondary-600 dark:text-secondary-400'
  },
  {
    id: 'overlay_clients',
    name: 'Overlay Clients',
    description: 'Server for clients that route through external VPN providers. Link to provider interface.',
    icon: CloudIcon,
    iconBg: 'bg-warning-100 dark:bg-warning-900/30',
    iconColor: 'text-warning-600 dark:text-warning-400'
  }
]

// Modes - matching WireGuard UX
const modes = [
  {
    id: 'server',
    name: 'Server Mode',
    description: 'Listen for incoming connections'
  },
  {
    id: 'client',
    name: 'Client Mode',
    description: 'Connect to remote server'
  },
  {
    id: 'hybrid',
    name: 'Hybrid Mode',
    description: 'Both listen and connect'
  }
]

// Computed
const canProceed = computed(() => {
  if (currentStep.value === 1) {
    return formData.value.interface_role && formData.value.interface_mode
  }
  if (currentStep.value === 2) {
    return formData.value.agent_id &&
           formData.value.interface_name &&
           formData.value.port &&
           formData.value.server_network
  }
  return true
})

const getRoleModeLabel = computed(() => {
  const role = roles.find(r => r.id === formData.value.interface_role)
  const mode = modes.find(m => m.id === formData.value.interface_mode)
  if (role && mode) {
    return `${role.name} - ${mode.name}`
  }
  return ''
})

const getRoleModeDescription = computed(() => {
  const { interface_role, interface_mode } = formData.value

  const descriptions = {
    'server-server': 'OpenVPN server listening for client connections. Clients route all traffic through the VPN.',
    'server-client': 'OpenVPN client connecting to a remote server. Unusual configuration for server role.',
    'server-hybrid': 'OpenVPN server that also acts as client to another server. Useful for cascading VPNs.',
    'routing-server': 'Site-to-site VPN listening for connections. Routes between local and remote networks.',
    'routing-client': 'Site-to-site VPN connecting to remote site. Establishes network-to-network tunnel.',
    'routing-hybrid': 'Site-to-site VPN with bidirectional connections. Both sites can initiate the tunnel.',
    'overlay_providers-server': 'Provider interface listening for overlay client connections.',
    'overlay_providers-client': 'Connect to external VPN provider (Mullvad, NordVPN, etc.) in isolated namespace.',
    'overlay_providers-hybrid': 'Provider interface with both incoming and outgoing connections.',
    'overlay_clients-server': 'Server for end-users whose traffic routes through overlay providers.',
    'overlay_clients-client': 'Client connecting to overlay routing infrastructure.',
    'overlay_clients-hybrid': 'Overlay client with hybrid connectivity to provider interfaces.'
  }

  return descriptions[`${interface_role}-${interface_mode}`] || 'Select a role and mode to see configuration details.'
})

// Helper function to map interface_role to valid interface_type
// Valid interface_type values are: 'server', 'client', 'p2p'
const getInterfaceTypeFromRole = (role, mode) => {
  const typeMapping = {
    'server': 'server',
    'client': 'client',
    'routing': 'p2p',
    'overlay': mode === 'client' ? 'client' : 'server',
    'overlay_providers': 'client', // Connects to external VPN providers
    'overlay_clients': 'server'    // VPN server for end-users
  }
  return typeMapping[role] || 'server'
}

// Methods
const nextStep = () => {
  if (canProceed.value && currentStep.value < 3) {
    currentStep.value++
  }
}

const previousStep = () => {
  if (currentStep.value > 1) {
    currentStep.value--
  }
}

const selectAgent = (agent) => {
  selectedAgent.value = agent
  formData.value.agent_id = agent.id
}

const createInterface = async () => {
  // Validate network config
  if (serverNetworkError.value) {
    alert('Please fix the server network configuration')
    return
  }

  try {
    creating.value = true

    // Parse DNS servers and push routes
    const push_dns = formData.value.dns_servers
      ? formData.value.dns_servers.split(',').map(s => s.trim()).filter(s => s)
      : []

    const push_routes = formData.value.push_routes
      ? formData.value.push_routes.split(',').map(s => s.trim()).filter(s => s)
      : []

    const payload = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: getInterfaceTypeFromRole(formData.value.interface_role, formData.value.interface_mode),
      interface_role: formData.value.interface_role,
      interface_mode: formData.value.interface_mode,
      listen_port: formData.value.port,
      protocol: formData.value.protocol,
      server_network: formData.value.server_network,
      server_network_ipv6: formData.value.server_network_ipv6 || undefined,
      push_dns: push_dns.length > 0 ? push_dns : undefined,
      push_routes: push_routes.length > 0 ? push_routes : undefined,
      device_type: 'tun',
      topology: 'subnet'
    }

    // Add overlay provider configuration if overlay_clients role
    if (formData.value.interface_role === 'overlay_clients') {
      const selectedProvider = overlayProviderInterfaces.value.find(
        i => i.id === formData.value.overlay_provider_interface_id
      )
      payload.overlay_provider_interface_id = formData.value.overlay_provider_interface_id
      payload.overlay_provider_vpn_type = selectedProvider?.vpn_type || null
      payload.overlay_routing_policy = formData.value.overlay_routing_policy
    }

    const response = await createOpenVPNInterface(payload)

    // Redirect to interface list
    router.push('/vpn/openvpn/interfaces')
  } catch (error) {
    console.error('Failed to create OpenVPN interface:', error)
    alert('Failed to create interface: ' + (error.message || 'Unknown error'))
  } finally {
    creating.value = false
  }
}

// Lifecycle
onMounted(async () => {
  // Initialize network info for default value
  initNetworkInfo()

  // Fetch overlay provider interfaces for linking
  fetchOverlayProviderInterfaces()

  try {
    const response = await apiRequest('/api/v1/agents')
    if (response && Array.isArray(response)) {
      agents.value = response.map(agent => ({
        id: agent.id,
        name: agent.id,
        status: agent.status || 'disconnected'
      }))
    }
  } catch (error) {
    console.error('Failed to load agents:', error)
    // Fallback agent
    agents.value = [{ id: 'agent-privycs-dev', name: 'agent-privycs-dev', status: 'connected' }]
  }
})
</script>
