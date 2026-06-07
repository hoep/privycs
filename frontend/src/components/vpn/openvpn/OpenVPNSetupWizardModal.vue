<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="closeWizard">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="relative transform overflow-hidden modal text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl">
              <!-- Header with Progress Steps -->
              <div class="px-4 py-5 border-b border-border sm:px-6">
                <div class="flex items-center justify-between mb-6">
                  <div class="flex items-center space-x-3">
                    <!-- OpenVPN Logo -->
                    <div class="w-10 h-10 rounded-lg flex items-center justify-center" style="background-color: rgb(var(--color-proto-openvpn));">
                      <svg viewBox="0 0 24 24" class="w-6 h-6 text-white" fill="currentColor">
                        <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 17.93c-3.95-.49-7-3.85-7-7.93 0-.62.08-1.21.21-1.79L9 15v1c0 1.1.9 2 2 2v1.93zm6.9-2.54c-.26-.81-1-1.39-1.9-1.39h-1v-3c0-.55-.45-1-1-1H8v-2h2c.55 0 1-.45 1-1V7h2c1.1 0 2-.9 2-2v-.41c2.93 1.19 5 4.06 5 7.41 0 2.08-.8 3.97-2.1 5.39z"/>
                      </svg>
                    </div>
                    <div>
                      <h2 class="text-lg font-semibold text-text">Create OpenVPN Interface</h2>
                      <p class="text-sm text-text-secondary">Setup Wizard</p>
                    </div>
                  </div>
                </div>

                <!-- Progress Bar -->
                <nav aria-label="Progress">
                  <ol role="list" class="flex items-center justify-center">
                    <li v-for="(step, stepIdx) in steps" :key="step.id" :class="[stepIdx !== steps.length - 1 ? 'pr-8 sm:pr-20' : '', 'relative']">
                      <template v-if="stepIdx < currentStep">
                        <div class="absolute inset-0 flex items-center" aria-hidden="true">
                          <div class="h-0.5 w-full bg-primary-600" />
                        </div>
                        <div class="relative flex h-8 w-8 items-center justify-center rounded-full bg-primary-600 hover:bg-primary-900">
                          <CheckIcon class="h-5 w-5 text-white" aria-hidden="true" />
                          <span class="sr-only">{{ step.name }}</span>
                        </div>
                      </template>
                      <template v-else-if="stepIdx === currentStep">
                        <div class="absolute inset-0 flex items-center" aria-hidden="true">
                          <div class="h-0.5 w-full bg-surface-tertiary" />
                        </div>
                        <div class="relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-primary-600 bg-surface" aria-current="step">
                          <span class="h-2.5 w-2.5 rounded-full bg-primary-600" aria-hidden="true" />
                          <span class="sr-only">{{ step.name }}</span>
                        </div>
                      </template>
                      <template v-else>
                        <div class="absolute inset-0 flex items-center" aria-hidden="true">
                          <div class="h-0.5 w-full bg-surface-tertiary" />
                        </div>
                        <div class="group relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-border bg-surface hover:border-border">
                          <span class="h-2.5 w-2.5 rounded-full bg-transparent group-hover:bg-surface-tertiary" aria-hidden="true" />
                          <span class="sr-only">{{ step.name }}</span>
                        </div>
                      </template>
                      <span class="absolute -bottom-6 left-1/2 -translate-x-1/2 text-xs font-medium text-text-secondary whitespace-nowrap">
                        {{ step.name }}
                      </span>
                    </li>
                  </ol>
                </nav>
              </div>

              <!-- Step Content -->
              <div class="px-4 py-6 sm:px-6 max-h-[60vh] overflow-y-auto">
                <!-- Step 1: Role & Mode Selection -->
                <div v-if="currentStep === 0" class="space-y-8">
                  <div>
                    <h3 class="text-lg font-semibold text-text mb-2">Select Interface Role & Mode</h3>
                    <p class="text-sm text-text-secondary">Choose the primary purpose and connection type for this OpenVPN interface</p>
                  </div>

                  <!-- Role Selection -->
                  <div>
                    <label class="text-base font-semibold text-text mb-4 block">Interface Role</label>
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
                            : 'border-border hover:border-primary-400 dark:hover:border-primary-500'
                        ]"
                      >
                        <div class="flex items-start space-x-4">
                          <div :class="['p-2 rounded-lg', role.iconBg]">
                            <component :is="role.icon" class="h-6 w-6" :class="role.iconColor" />
                          </div>
                          <div class="flex-1">
                            <h4 class="font-semibold text-text">{{ role.name }}</h4>
                            <p class="text-sm text-text-secondary mt-1">{{ role.description }}</p>
                          </div>
                        </div>
                      </button>
                    </div>
                  </div>

                  <!-- Mode Selection -->
                  <div>
                    <label class="text-base font-semibold text-text mb-4 block">Interface Mode</label>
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
                            : 'border-border hover:border-primary-400 dark:hover:border-primary-500'
                        ]"
                      >
                        <h4 class="font-semibold text-text">{{ mode.name }}</h4>
                        <p class="text-sm text-text-secondary mt-2">{{ mode.description }}</p>
                      </button>
                    </div>
                  </div>

                  <!-- Role + Mode Combination Info -->
                  <div v-if="formData.interface_role && formData.interface_mode" class="rounded-lg border border-primary-200 dark:border-primary-800 bg-primary-50 dark:bg-primary-900/20 p-4">
                    <div class="flex items-start space-x-3">
                      <InformationCircleIcon class="h-5 w-5 text-primary-600 dark:text-primary-400 mt-0.5" />
                      <div class="flex-1">
                        <h4 class="text-sm font-medium text-info-900 dark:text-info-300">Configuration: {{ getRoleModeLabel }}</h4>
                        <p class="text-sm text-info-700 dark:text-info-400 mt-1">{{ getRoleModeDescription }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- Overlay Provider Configuration (shown when overlay_clients role is selected) -->
                  <div v-if="formData.interface_role === 'overlay_clients'" class="space-y-4 p-4 rounded-lg border border-primary-200 dark:border-primary-700 bg-primary-50 dark:bg-primary-900/20">
                    <h4 class="text-sm font-semibold text-text flex items-center gap-2">
                      <AdjustmentsHorizontalIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
                      Overlay Provider Configuration
                    </h4>

                    <!-- Provider Interface Selection -->
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Provider Interface <span class="text-error-500">*</span>
                      </label>
                      <div class="mt-1">
                        <ThemedSelect
                          v-model="formData.overlay_provider_interface_id"
                          :options="overlayProviderInterfaceOptions"
                          placeholder="Select provider interface..."
                        />
                      </div>
                      <p v-if="!overlayProviderError" class="mt-1 text-xs text-text-secondary">
                        Link to any overlay_providers interface (WireGuard or OpenVPN)
                      </p>
                      <p v-else class="mt-1 text-xs text-error-500">{{ overlayProviderError }}</p>
                    </div>

                    <!-- Routing Policy Selection -->
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Routing Policy
                      </label>
                      <div class="mt-1">
                        <ThemedSelect
                          v-model="formData.overlay_routing_policy"
                          :options="overlayRoutingPolicyOptions"
                          placeholder="Select routing policy..."
                        />
                      </div>
                      <p class="mt-1 text-xs text-text-secondary">
                        {{ overlayRoutingPolicies.find(p => p.id === formData.overlay_routing_policy)?.description }}
                      </p>
                    </div>

                    <div v-if="overlayProviderInterfaces.length === 0" class="text-sm text-primary-600 dark:text-primary-400 flex items-center gap-2">
                      <XCircleIcon class="h-4 w-4" />
                      No overlay provider interfaces found. Create a WireGuard or OpenVPN interface with overlay_providers role first.
                    </div>
                  </div>
                </div>

                <!-- Step 2: Basic Configuration -->
                <div v-if="currentStep === 1" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-text mb-2">Basic Configuration</h3>
                    <p class="text-sm text-text-secondary">Configure the fundamental interface settings</p>
                  </div>

                  <form @submit.prevent class="space-y-6">
                    <!-- Agent Selection -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">
                        Target Agent <span class="text-error-500">*</span>
                      </label>
                      <Menu as="div" class="relative">
                        <MenuButton class="inline-flex w-full justify-between gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                          {{ selectedAgent?.name || 'Select Agent' }}
                          <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-tertiary" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none max-h-60 overflow-auto">
                            <div class="py-1">
                              <MenuItem v-for="agent in agents" :key="agent.id" v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="selectAgent(agent)"
                                  :class="[
                                    active ? 'bg-surface-tertiary text-text' : 'text-text',
                                    'flex items-center px-4 py-2 text-sm w-full text-left'
                                  ]"
                                >
                                  <span :class="[agent.status === 'connected' ? 'bg-success-500' : 'bg-text-tertiary', 'inline-block w-2 h-2 rounded-full mr-2']"></span>
                                  {{ agent.name }}
                                </button>
                              </MenuItem>
                            </div>
                          </MenuItems>
                        </transition>
                      </Menu>
                      <p v-if="!formData.agent_id" class="mt-1 text-xs text-primary-600 dark:text-primary-400">Agent selection required</p>
                    </div>

                    <!-- Interface Name -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">
                        Interface Name <span class="text-error-500">*</span>
                      </label>
                      <input
                        v-model="formData.interface_name"
                        @input="checkNameConflict"
                        type="text"
                        required
                        placeholder="ovpn0"
                        :class="[
                          'w-full rounded-md bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500',
                          nameConflictWarning ? 'border-warning-500' : 'border-border'
                        ]"
                      />
                      <p v-if="nameConflictWarning" class="mt-1 text-xs text-warning-600 dark:text-warning-400">
                        {{ nameConflictWarning }}
                      </p>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        Suggested next available name. Format: ovpn0, ovpn1, etc.
                      </p>
                    </div>

                    <!-- Listen Port (hidden for client mode) -->
                    <div v-if="!isClientMode">
                      <label class="block text-sm font-medium text-text mb-2">
                        Listen Port <span class="text-error-500">*</span>
                      </label>
                      <NumberInput
                        v-model="formData.port"
                        :min="1"
                        :max="65535"
                        placeholder="1194"
                        @update:modelValue="checkPortConflict"
                      />
                      <p v-if="portConflictWarning" class="mt-1 text-xs text-warning-600 dark:text-warning-400">
                        {{ portConflictWarning }}
                      </p>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        Suggested next available port. Default: 1194 (UDP) or 443 (TCP)
                      </p>
                    </div>

                    <!-- Protocol (hidden for client mode) -->
                    <div v-if="!isClientMode">
                      <label class="block text-sm font-medium text-text mb-2">Protocol</label>
                      <ThemedSelect
                        v-model="formData.protocol"
                        :options="protocolOptions"
                        placeholder="Select protocol"
                      />
                    </div>

                    <!-- Server Network with Interface IP -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">
                        {{ isClientMode ? 'Internal Network (veth)' : 'Interface IP / Server Network' }}
                        <span v-if="!isClientMode" class="text-error-500">*</span>
                      </label>
                      <input
                        v-model="formData.server_network"
                        @input="parseServerNetwork"
                        type="text"
                        required
                        placeholder="10.8.0.254/24"
                        :class="[
                          'w-full rounded-md bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono',
                          serverNetworkError ? 'border-error-500 focus:border-error-500 focus:ring-error-500' : 'border-border'
                        ]"
                      />
                      <p v-if="serverNetworkError" class="mt-1 text-xs text-error-500">{{ serverNetworkError }}</p>
                      <div v-else-if="networkInfo" class="mt-2 p-3 bg-primary-50 dark:bg-primary-900/20 rounded-lg border border-primary-200 dark:border-primary-800">
                        <div class="flex items-start space-x-2">
                          <InformationCircleIcon class="h-4 w-4 text-primary-600 dark:text-primary-400 mt-0.5 flex-shrink-0" />
                          <div class="text-xs text-primary-700 dark:text-primary-300 space-y-1">
                            <p><span class="font-medium">Interface IP:</span> <code class="bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.interfaceIP }}</code></p>
                            <p><span class="font-medium">Network:</span> <code class="bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.network }}</code></p>
                            <p><span class="font-medium">Client IP Range:</span> <code class="bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.clientRange }}</code></p>
                            <p><span class="font-medium">Available IPs:</span> {{ networkInfo.availableCount }}</p>
                          </div>
                        </div>
                      </div>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        Enter the interface IP with CIDR notation (e.g., <code class="bg-surface-tertiary px-1 rounded">10.8.0.254/24</code>).
                      </p>
                    </div>

                    <!-- IPv6 Server Network -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">
                        IPv6 Interface IP / Server Network
                      </label>
                      <input
                        v-model="formData.server_network_ipv6"
                        @input="parseServerNetworkIPv6"
                        type="text"
                        placeholder="fd00:vpn::1/64"
                        :class="[
                          'w-full rounded-md bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono',
                          serverNetworkIPv6Error ? 'border-error-500 focus:border-error-500 focus:ring-error-500' : 'border-border'
                        ]"
                      />
                      <p v-if="serverNetworkIPv6Error" class="mt-1 text-xs text-error-500">{{ serverNetworkIPv6Error }}</p>
                      <div v-else-if="networkInfoIPv6" class="mt-2 p-3 bg-primary-50 dark:bg-primary-900/20 rounded-lg border border-primary-200 dark:border-primary-800">
                        <div class="flex items-start space-x-2">
                          <InformationCircleIcon class="h-4 w-4 text-primary-600 dark:text-primary-400 mt-0.5 flex-shrink-0" />
                          <div class="text-xs text-secondary-700 dark:text-secondary-300 space-y-1">
                            <p><span class="font-medium">Interface IPv6:</span> <code class="bg-secondary-100 dark:bg-secondary-800 px-1 rounded">{{ networkInfoIPv6.interfaceIP }}</code></p>
                            <p><span class="font-medium">Network:</span> <code class="bg-secondary-100 dark:bg-secondary-800 px-1 rounded">{{ networkInfoIPv6.network }}</code></p>
                          </div>
                        </div>
                      </div>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        Optional: IPv6 interface address with prefix (e.g., <code class="bg-surface-tertiary px-1 rounded">fd00:vpn::1/64</code>)
                      </p>
                    </div>

                    <!-- DNS Servers -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">DNS Servers</label>
                      <input
                        v-model="formData.dns_servers"
                        type="text"
                        placeholder="1.1.1.1, 8.8.8.8"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                      />
                      <p class="mt-1 text-xs text-text-secondary">Comma-separated DNS server IPs to push to clients</p>
                    </div>

                    <!-- Push Routes -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Push Routes</label>
                      <input
                        v-model="formData.push_routes"
                        type="text"
                        placeholder="192.168.1.0/24, 10.0.0.0/8"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                      />
                      <p class="mt-1 text-xs text-text-secondary">Comma-separated routes to push to clients</p>
                    </div>

                    <!-- Additional Options Row -->
                    <div class="grid grid-cols-1 md:grid-cols-3 gap-4 pt-4 border-t border-border">
                      <!-- MTU -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Tunnel MTU</label>
                        <NumberInput
                          v-model="formData.tun_mtu"
                          :min="576"
                          :max="9000"
                          placeholder="1500"
                        />
                        <p class="mt-1 text-xs text-text-secondary">Default: 1500 bytes</p>
                      </div>

                      <!-- Description -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Description</label>
                        <input
                          v-model="formData.description"
                          type="text"
                          placeholder="Optional notes"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                        />
                        <p class="mt-1 text-xs text-text-secondary">Interface notes</p>
                      </div>

                      <!-- Auto-Start -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Auto-Start</label>
                        <div class="flex items-center mt-2">
                          <button
                            type="button"
                            :class="[
                              formData.autostart ? 'bg-primary-600' : 'bg-surface-tertiary',
                              'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2'
                            ]"
                            role="switch"
                            :aria-checked="formData.autostart"
                            @click="formData.autostart = !formData.autostart"
                          >
                            <span
                              :class="[
                                formData.autostart ? 'translate-x-5' : 'translate-x-0',
                                'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                              ]"
                            />
                          </button>
                          <span class="ml-3 text-sm text-text">{{ formData.autostart ? 'Enabled' : 'Disabled' }}</span>
                        </div>
                        <p class="mt-1 text-xs text-text-secondary">Start on boot</p>
                      </div>
                    </div>
                  </form>
                </div>

                <!-- Step 3: Review -->
                <div v-if="currentStep === 2" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-text mb-2">Review Configuration</h3>
                    <p class="text-sm text-text-secondary">Verify your settings before creating the interface</p>
                  </div>

                  <div class="rounded-lg border border-border overflow-hidden">
                    <dl class="divide-y divide-border">
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-surface-secondary/50">
                        <dt class="text-sm font-medium text-text-secondary">Role & Mode</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">{{ getRoleModeLabel }}</dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-text-secondary">Agent</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">{{ selectedAgent?.name || '-' }}</dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-surface-secondary/50">
                        <dt class="text-sm font-medium text-text-secondary">Interface Name</dt>
                        <dd class="mt-1 text-sm font-mono text-text sm:col-span-2 sm:mt-0">{{ formData.interface_name || '-' }}</dd>
                      </div>
                      <div v-if="!isClientMode" class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-text-secondary">Listen Port</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">{{ formData.protocol.toUpperCase() }}:{{ formData.port }}</dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6" :class="isClientMode ? '' : 'bg-surface-secondary/50'">
                        <dt class="text-sm font-medium text-text-secondary">Server Network (IPv4)</dt>
                        <dd class="mt-1 text-sm font-mono text-text sm:col-span-2 sm:mt-0">
                          {{ formData.server_network || '-' }}
                          <span v-if="networkInfo" class="text-text-secondary ml-2">(Interface: {{ networkInfo.interfaceIP }})</span>
                        </dd>
                      </div>
                      <div v-if="formData.server_network_ipv6" class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-text-secondary">Server Network (IPv6)</dt>
                        <dd class="mt-1 text-sm font-mono text-text sm:col-span-2 sm:mt-0">
                          {{ formData.server_network_ipv6 }}
                          <span v-if="networkInfoIPv6" class="text-text-secondary ml-2">(Interface: {{ networkInfoIPv6.interfaceIP }})</span>
                        </dd>
                      </div>
                      <div v-if="formData.dns_servers" class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-surface-secondary/50">
                        <dt class="text-sm font-medium text-text-secondary">DNS Servers</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">{{ formData.dns_servers }}</dd>
                      </div>
                      <div v-if="formData.push_routes" class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-text-secondary">Push Routes</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">{{ formData.push_routes }}</dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-surface-secondary/50">
                        <dt class="text-sm font-medium text-text-secondary">MTU</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">{{ formData.tun_mtu || 1500 }} bytes</dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-text-secondary">Auto-Start</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">
                          <span
                            class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset"
                            :class="formData.autostart ? 'bg-primary-50 dark:bg-primary-900/20 text-success-700 dark:text-success-400 ring-success-600/20' : 'bg-surface-secondary text-text-secondary ring-border'"
                          >
                            {{ formData.autostart ? 'Enabled' : 'Disabled' }}
                          </span>
                        </dd>
                      </div>
                      <div v-if="formData.description" class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-surface-secondary/50">
                        <dt class="text-sm font-medium text-text-secondary">Description</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">{{ formData.description }}</dd>
                      </div>
                      <!-- Overlay Configuration (only shown for overlay_clients role) -->
                      <template v-if="formData.interface_role === 'overlay_clients'">
                        <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-surface-secondary/50">
                          <dt class="text-sm font-medium text-text-secondary">Provider Interface</dt>
                          <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">
                            {{ overlayProviderInterfaces.find(i => i.id === formData.overlay_provider_interface_id)?.display_name || 'Not selected' }}
                          </dd>
                        </div>
                        <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                          <dt class="text-sm font-medium text-text-secondary">Routing Policy</dt>
                          <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">
                            {{ overlayRoutingPolicies.find(p => p.id === formData.overlay_routing_policy)?.name || formData.overlay_routing_policy }}
                          </dd>
                        </div>
                      </template>
                    </dl>
                  </div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="bg-surface-secondary/50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6 gap-3 border-t border-border">
                <button
                  v-if="currentStep < steps.length - 1"
                  type="button"
                  :disabled="!canProceed"
                  class="inline-flex w-full justify-center rounded-md px-3 py-2 text-sm font-semibold text-white shadow-sm sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                  :class="canProceed ? 'bg-primary-600 hover:bg-primary-500' : 'bg-surface-tertiary'"
                  @click="nextStep"
                >
                  Continue
                </button>
                <button
                  v-else
                  type="button"
                  :disabled="creating"
                  class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 sm:w-auto disabled:opacity-50"
                  @click="createInterface"
                >
                  {{ creating ? 'Creating...' : 'Create Interface' }}
                </button>
                <button
                  v-if="currentStep > 0"
                  type="button"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto"
                  @click="previousStep"
                >
                  Back
                </button>
                <button
                  type="button"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto"
                  @click="closeWizard"
                >
                  Cancel
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  CheckIcon,
  InformationCircleIcon,
  ChevronDownIcon,
  ServerIcon,
  ShareIcon,
  GlobeAltIcon,
  CloudIcon,
  AdjustmentsHorizontalIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import { createOpenVPNInterface } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  agents: {
    type: Array,
    default: () => []
  },
  existingInterfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'complete'])

const { showToast } = useToast()

// Steps
const steps = [
  { id: 'role-mode', name: 'Role & Mode' },
  { id: 'config', name: 'Configuration' },
  { id: 'review', name: 'Review' }
]

const currentStep = ref(0)
const creating = ref(false)
const selectedAgent = ref(null)

// Select options
const protocolOptions = [
  { value: 'udp', label: 'UDP (Recommended)' },
  { value: 'tcp', label: 'TCP' }
]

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
  overlay_provider_interface_id: null,
  overlay_routing_policy: 'lowest_latency',
  // Essential advanced options
  tun_mtu: 1500,
  description: '',
  autostart: true
})

// Overlay provider interfaces
const overlayProviderInterfaces = ref([])

// Port conflict warning
const portConflictWarning = ref('')

// Name conflict warning
const nameConflictWarning = ref('')

// Network validation state
const serverNetworkError = ref('')
const serverNetworkIPv6Error = ref('')
const networkInfo = ref(null)
const networkInfoIPv6 = ref(null)

// Computed values — scoped by the currently-selected agent so collisions
// are evaluated only against interfaces on the same network namespace.
const usedPorts = computed(() => {
  const agentId = formData.value.agent_id
  return props.existingInterfaces
    .filter(iface => !agentId || iface.agent_id === agentId)
    .map(iface => iface.listen_port)
    .filter(port => port && port > 0)
})

const usedNames = computed(() => {
  const agentId = formData.value.agent_id
  return props.existingInterfaces
    .filter(iface => !agentId || iface.agent_id === agentId)
    .map(iface => iface.interface_name)
})

const isClientMode = computed(() => {
  return formData.value.interface_mode === 'client'
})

// Overlay-clients role MUST link to a provider interface. Used both as
// an inline error and as a step-progression gate.
const overlayProviderError = computed(() => {
  if (formData.value.interface_role !== 'overlay_clients') return ''
  if (!formData.value.overlay_provider_interface_id) {
    return 'Overlay clients must link to a provider interface.'
  }
  return ''
})

const canProceed = computed(() => {
  if (currentStep.value === 0) {
    if (!formData.value.interface_role || !formData.value.interface_mode) return false
    // overlay_clients role can't advance without a provider link.
    if (overlayProviderError.value) return false
    return true
  }
  if (currentStep.value === 1) {
    if (isClientMode.value) {
      return formData.value.agent_id && formData.value.interface_name
    }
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
    'overlay_providers-server': 'VPN Provider server listening for connections from external VPN services.',
    'overlay_providers-client': 'VPN Provider client connecting to external VPN services.',
    'overlay_providers-hybrid': 'VPN Provider with bidirectional connectivity.',
    'overlay_clients-server': 'Server for end-users whose traffic routes through overlay providers.',
    'overlay_clients-client': 'Client connecting to overlay routing infrastructure.',
    'overlay_clients-hybrid': 'Overlay client with hybrid connectivity to provider interfaces.'
  }
  return descriptions[`${interface_role}-${interface_mode}`] || 'Select a role and mode to see configuration details.'
})

// Overlay routing policies
const overlayRoutingPolicies = [
  { id: 'lowest_latency', name: 'Lowest Latency', description: 'Route through provider with lowest latency' },
  { id: 'round_robin', name: 'Round Robin', description: 'Rotate between healthy providers' },
  { id: 'geo_nearest', name: 'Geo Nearest', description: 'Route based on client country' },
  { id: 'manual', name: 'Manual', description: 'Use specific provider peer' }
]

const overlayProviderInterfaceOptions = computed(() => {
  return overlayProviderInterfaces.value.map(iface => ({
    value: iface.id,
    label: iface.display_name
  }))
})

const overlayRoutingPolicyOptions = overlayRoutingPolicies.map(policy => ({
  value: policy.id,
  label: policy.name
}))

// Roles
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
    iconBg: 'bg-primary-100 dark:bg-primary-900/30',
    iconColor: 'text-primary-600 dark:text-primary-400'
  },
  {
    id: 'overlay_providers',
    name: 'VPN Provider',
    description: 'Interface for external VPN provider connections.',
    icon: GlobeAltIcon,
    iconBg: 'bg-warning-100 dark:bg-warning-900/30',
    iconColor: 'text-warning-600 dark:text-warning-400'
  },
  {
    id: 'overlay_clients',
    name: 'Overlay Clients',
    description: 'Server for clients that route through external VPN providers.',
    icon: CloudIcon,
    iconBg: 'bg-primary-100 dark:bg-primary-900/30',
    iconColor: 'text-primary-600 dark:text-primary-400'
  }
]

// Modes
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

// Helper functions
const suggestAvailablePort = () => {
  let port = 1194
  while (usedPorts.value.includes(port) && port < 65535) {
    port++
  }
  return port <= 65535 ? port : 1194
}

const suggestAvailableInterfaceName = () => {
  let index = 0
  let name = `ovpn${index}`
  while (usedNames.value.includes(name) && index < 100) {
    index++
    name = `ovpn${index}`
  }
  return index < 100 ? name : 'ovpn0'
}

const checkPortConflict = () => {
  const port = formData.value.port
  if (!port || port < 1) {
    portConflictWarning.value = ''
    return
  }
  // Scope conflict check by selected agent — distinct agents have
  // separate network stacks so port reuse is allowed across agents.
  // Cross-protocol entries are included (props.existingInterfaces is the
  // merged WG+OpenVPN+IPSec list when invoked through UnifiedAddInterfaceModal).
  const agentId = formData.value.agent_id
  const conflictingInterface = props.existingInterfaces
    .filter(iface => !agentId || iface.agent_id === agentId)
    .find(iface => iface.listen_port === port)
  if (conflictingInterface) {
    const suggestedPort = suggestAvailablePort()
    const proto = conflictingInterface.protocol ? ` (${conflictingInterface.protocol})` : ''
    portConflictWarning.value = `Port ${port} is already in use by "${conflictingInterface.interface_name}"${proto}. Suggested: ${suggestedPort}`
  } else {
    portConflictWarning.value = ''
  }
}

const checkNameConflict = () => {
  const name = formData.value.interface_name
  if (!name || !name.trim()) {
    nameConflictWarning.value = ''
    return
  }
  if (usedNames.value.includes(name)) {
    const suggestedName = suggestAvailableInterfaceName()
    nameConflictWarning.value = `Name "${name}" is already in use. Suggested: ${suggestedName}`
  } else {
    nameConflictWarning.value = ''
  }
}

// Parse IPv4 CIDR and calculate network info
const parseServerNetwork = () => {
  const input = formData.value.server_network
  serverNetworkError.value = ''
  networkInfo.value = null

  if (!input) return

  const match = input.match(/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\/(\d{1,2})$/)
  if (!match) {
    serverNetworkError.value = 'Invalid format. Use IP/CIDR notation (e.g., 10.8.0.254/24)'
    return
  }

  const octets = [parseInt(match[1]), parseInt(match[2]), parseInt(match[3]), parseInt(match[4])]
  const prefix = parseInt(match[5])

  if (octets.some(o => o < 0 || o > 255)) {
    serverNetworkError.value = 'Invalid IP address. Each octet must be 0-255'
    return
  }

  if (prefix < 8 || prefix > 30) {
    serverNetworkError.value = 'Prefix must be between /8 and /30'
    return
  }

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

  const formatIP = (int) => [
    (int >>> 24) & 255,
    (int >>> 16) & 255,
    (int >>> 8) & 255,
    int & 255
  ].join('.')

  let clientRange = ''
  const totalHosts = lastHost - firstHost + 1
  let availableCount = totalHosts - 1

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

  const match = input.match(/^([a-fA-F0-9:]+)\/(\d{1,3})$/)
  if (!match) {
    serverNetworkIPv6Error.value = 'Invalid format. Use IPv6/prefix notation (e.g., fd00:vpn::1/64)'
    return
  }

  const ipv6 = match[1]
  const prefix = parseInt(match[2])

  if (prefix < 48 || prefix > 126) {
    serverNetworkIPv6Error.value = 'Prefix must be between /48 and /126 for VPN use'
    return
  }

  if (!ipv6.includes(':')) {
    serverNetworkIPv6Error.value = 'Invalid IPv6 address format'
    return
  }

  const parts = ipv6.split('::')
  let networkPrefix = ipv6
  if (parts.length === 2) {
    networkPrefix = parts[0] || '0'
  }

  networkInfoIPv6.value = {
    interfaceIP: ipv6,
    network: `${networkPrefix}::/${prefix}`,
    prefix
  }
}

// Fetch overlay provider interfaces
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
      const ovpnInterfacesList = ovpnResponse?.interfaces || []
      if (Array.isArray(ovpnInterfacesList)) {
        const ovpnInterfaces = ovpnInterfacesList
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

// Helper function to map interface_role to valid interface_type
const getInterfaceTypeFromRole = (role, mode) => {
  const typeMapping = {
    'server': 'server',
    'client': 'client',
    'routing': 'p2p',
    'overlay': mode === 'client' ? 'client' : 'server',
    'overlay_providers': 'server',
    'overlay_clients': 'server'
  }
  return typeMapping[role] || 'server'
}

// Methods
const selectAgent = (agent) => {
  selectedAgent.value = agent
  formData.value.agent_id = agent.id
}

const nextStep = () => {
  if (canProceed.value && currentStep.value < steps.length - 1) {
    currentStep.value++
  }
}

const previousStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const closeWizard = () => {
  currentStep.value = 0
  selectedAgent.value = null
  formData.value = {
    agent_id: '',
    interface_name: suggestAvailableInterfaceName(),
    interface_role: '',
    interface_mode: '',
    port: suggestAvailablePort(),
    protocol: 'udp',
    server_network: '10.8.0.254/24',
    server_network_ipv6: '',
    dns_servers: '',
    push_routes: '',
    overlay_provider_interface_id: null,
    overlay_routing_policy: 'lowest_latency',
    tun_mtu: 1500,
    description: '',
    autostart: true
  }
  serverNetworkError.value = ''
  serverNetworkIPv6Error.value = ''
  networkInfo.value = null
  networkInfoIPv6.value = null
  portConflictWarning.value = ''
  nameConflictWarning.value = ''
  emit('close')
}

const createInterface = async () => {
  if (!isClientMode.value && serverNetworkError.value) {
    showToast('Please fix the server network configuration', 'error')
    return
  }

  try {
    creating.value = true

    const push_dns = (!isClientMode.value && formData.value.dns_servers)
      ? formData.value.dns_servers.split(',').map(s => s.trim()).filter(s => s)
      : []

    const push_routes = (!isClientMode.value && formData.value.push_routes)
      ? formData.value.push_routes.split(',').map(s => s.trim()).filter(s => s)
      : []

    let payload = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: getInterfaceTypeFromRole(formData.value.interface_role, formData.value.interface_mode),
      interface_role: formData.value.interface_role,
      interface_mode: formData.value.interface_mode,
      device_type: 'tun',
      topology: 'subnet',
      // Essential advanced options
      tun_mtu: formData.value.tun_mtu || 1500,
      description: formData.value.description || '',
      autostart: formData.value.autostart
    }

    if (!isClientMode.value) {
      payload.listen_port = formData.value.port
      payload.protocol = formData.value.protocol
      payload.server_network = formData.value.server_network
      if (formData.value.server_network_ipv6) {
        payload.server_network_ipv6 = formData.value.server_network_ipv6
      }
      if (push_dns.length > 0) {
        payload.push_dns = push_dns
      }
      if (push_routes.length > 0) {
        payload.push_routes = push_routes
      }
    } else {
      if (formData.value.server_network) {
        payload.server_network = formData.value.server_network
      }
      if (formData.value.server_network_ipv6) {
        payload.server_network_ipv6 = formData.value.server_network_ipv6
      }
    }

    if (formData.value.interface_role === 'overlay_clients') {
      const selectedProvider = overlayProviderInterfaces.value.find(
        i => i.id === formData.value.overlay_provider_interface_id
      )
      payload.overlay_provider_interface_id = formData.value.overlay_provider_interface_id
      payload.overlay_provider_vpn_type = selectedProvider?.vpn_type || null
      payload.overlay_routing_policy = formData.value.overlay_routing_policy
    }

    const response = await createOpenVPNInterface(payload)

    showToast(`OpenVPN interface "${formData.value.interface_name}" created successfully`, 'success')
    emit('complete', response)
    closeWizard()
  } catch (error) {
    console.error('Failed to create OpenVPN interface:', error)
    showToast('Failed to create interface: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    creating.value = false
  }
}

// Initialize on open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    formData.value.port = suggestAvailablePort()
    formData.value.interface_name = suggestAvailableInterfaceName()
    parseServerNetwork()
    fetchOverlayProviderInterfaces()
  }
}, { immediate: true })
</script>
