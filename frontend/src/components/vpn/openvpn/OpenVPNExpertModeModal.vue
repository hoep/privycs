<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="closeModal">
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-5xl sm:p-6">
              <!-- Header -->
              <div class="sm:flex sm:items-start mb-6">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full sm:mx-0 sm:h-10 sm:w-10" style="background-color: #EA7E20;">
                  <svg viewBox="0 0 24 24" class="h-6 w-6 text-white" fill="currentColor">
                    <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 17.93c-3.95-.49-7-3.85-7-7.93 0-.62.08-1.21.21-1.79L9 15v1c0 1.1.9 2 2 2v1.93zm6.9-2.54c-.26-.81-1-1.39-1.9-1.39h-1v-3c0-.55-.45-1-1-1H8v-2h2c.55 0 1-.45 1-1V7h2c1.1 0 2-.9 2-2v-.41c2.93 1.19 5 4.06 5 7.41 0 2.08-.8 3.97-2.1 5.39z"/>
                  </svg>
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left w-full">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                    OpenVPN Expert Configuration
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      Configure all OpenVPN interface settings in a single view.
                    </p>
                  </div>
                </div>
              </div>

              <!-- Form Content -->
              <form @submit.prevent="handleSubmit" class="mt-0">
                <!-- Top Section: 3 Column Layout -->
                <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-6">
                  <!-- Column 1: Basic Settings -->
                  <div class="space-y-4">
                    <!-- Agent Selection -->
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Target Agent
                      </label>
                      <Menu as="div" class="relative mt-1">
                        <MenuButton class="relative w-full cursor-pointer rounded-md bg-surface py-2 pl-3 pr-10 text-left shadow-sm border border-border focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm">
                          <span class="block truncate text-text">
                            {{ selectedAgent?.name || 'Select an agent' }}
                          </span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" aria-hidden="true" />
                          </span>
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-for="agent in agents" :key="agent.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="selectAgent(agent)"
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  'relative cursor-pointer select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                <span class="flex items-center">
                                  <span :class="[agent.status === 'connected' ? 'bg-success-500' : 'bg-text-tertiary', 'inline-block w-2 h-2 rounded-full mr-2']"></span>
                                  <span :class="[formData.agent_id === agent.id ? 'font-semibold' : 'font-normal', 'block truncate']">
                                    {{ agent.name }}
                                  </span>
                                </span>
                                <span
                                  v-if="formData.agent_id === agent.id"
                                  :class="[
                                    active ? 'text-white' : 'text-primary-600 dark:text-primary-400',
                                    'absolute inset-y-0 right-0 flex items-center pr-4'
                                  ]"
                                >
                                  <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                      <p class="mt-1 text-xs text-text-secondary">
                        Select the agent where this interface will be created
                      </p>
                    </div>

                    <!-- Interface Name -->
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Interface Name
                      </label>
                      <input
                        v-model="formData.interface_name"
                        @input="checkNameConflict"
                        type="text"
                        required
                        :class="[
                          'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm',
                          nameConflictWarning
                            ? 'border-warning-500'
                            : 'border-border bg-surface text-text focus:border-primary-500'
                        ]"
                        placeholder="ovpn0"
                      />
                      <p v-if="nameConflictWarning" class="mt-1 text-xs text-warning-600 dark:text-warning-400">
                        {{ nameConflictWarning }}
                      </p>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        Suggested: {{ suggestAvailableInterfaceName() }}
                      </p>
                    </div>

                    <!-- Listen Port -->
                    <div v-if="formData.interface_mode !== 'client'">
                      <label class="block text-sm font-medium text-text">
                        Listen Port
                      </label>
                      <div class="mt-1">
                        <NumberInput
                          v-model="formData.port"
                          :min="1"
                          :max="65535"
                          placeholder="1194"
                          @update:modelValue="checkPortConflict"
                        />
                      </div>
                      <p v-if="portConflictWarning" class="mt-1 text-xs text-warning-600 dark:text-warning-400">
                        {{ portConflictWarning }}
                      </p>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        Suggested: {{ suggestAvailablePort() }}
                      </p>
                    </div>

                    <!-- Protocol -->
                    <div v-if="formData.interface_mode !== 'client'">
                      <label class="block text-sm font-medium text-text">
                        Protocol
                      </label>
                      <ThemedSelect
                        v-model="formData.protocol"
                        :options="protocolOptions"
                        class="mt-1"
                      />
                    </div>
                  </div>

                  <!-- Column 2: Interface Role Selection -->
                  <div>
                    <label class="text-base font-semibold text-text">Interface Role</label>
                    <p class="text-sm text-text-secondary mb-3">
                      Select the primary purpose of this interface
                    </p>
                    <fieldset>
                      <legend class="sr-only">Interface Role</legend>
                      <div class="space-y-3">
                        <div
                          v-for="role in roles"
                          :key="role.id"
                          class="relative flex items-start rounded-lg border p-3 cursor-pointer hover:bg-surface-secondary/50 transition-colors"
                          :class="[
                            formData.interface_role === role.id
                              ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                              : 'border-border'
                          ]"
                          @click="formData.interface_role = role.id"
                        >
                          <div class="flex h-6 items-center">
                            <input
                              :id="role.id"
                              :value="role.id"
                              v-model="formData.interface_role"
                              name="role"
                              type="radio"
                              class="h-4 w-4 border-border text-primary-600 focus:ring-primary-600"
                            />
                          </div>
                          <div class="ml-3 flex-1">
                            <label :for="role.id" class="block text-sm font-medium text-text cursor-pointer">
                              {{ role.name }}
                            </label>
                            <p class="text-xs text-text-secondary mt-1">
                              {{ role.description }}
                            </p>
                          </div>
                        </div>
                      </div>
                    </fieldset>

                    <!-- Overlay Provider Configuration -->
                    <div v-if="formData.interface_role === 'overlay_clients'" class="mt-4 space-y-3 p-4 rounded-lg border border-primary-200 dark:border-primary-700 bg-primary-50 dark:bg-primary-900/20">
                      <h4 class="text-sm font-semibold text-text flex items-center gap-2">
                        <AdjustmentsHorizontalIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
                        Overlay Provider Configuration
                      </h4>

                      <div>
                        <label class="block text-sm font-medium text-text">
                          Provider Interface <span class="text-error-500">*</span>
                        </label>
                        <ThemedSelect
                          v-model="formData.overlay_provider_interface_id"
                          :options="overlayProviderInterfaceOptions"
                          class="mt-1"
                        />
                        <p v-if="!overlayProviderError" class="mt-1 text-xs text-text-secondary">
                          Link to any overlay_providers interface
                        </p>
                        <p v-else class="mt-1 text-xs text-error-500">{{ overlayProviderError }}</p>
                      </div>

                      <div>
                        <label class="block text-sm font-medium text-text">
                          Routing Policy
                        </label>
                        <ThemedSelect
                          v-model="formData.overlay_routing_policy"
                          :options="overlayRoutingPolicyOptions"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          {{ overlayRoutingPolicies.find(p => p.id === formData.overlay_routing_policy)?.description }}
                        </p>
                      </div>

                      <div v-if="overlayProviderInterfaces.length === 0" class="text-sm text-primary-600 dark:text-primary-400 flex items-center gap-2">
                        <XCircleIcon class="h-4 w-4" />
                        No overlay provider interfaces found.
                      </div>
                    </div>
                  </div>

                  <!-- Column 3: Interface Mode Selection -->
                  <div class="space-y-4">
                    <label class="text-base font-semibold text-text">Interface Mode</label>
                    <p class="text-sm text-text-secondary mb-3">
                      Select how this interface connects
                    </p>
                    <fieldset>
                      <legend class="sr-only">Interface Mode</legend>
                      <div class="space-y-3">
                        <div
                          v-for="mode in modes"
                          :key="mode.id"
                          class="relative flex items-start rounded-lg border p-3 cursor-pointer hover:bg-surface-secondary/50 transition-colors"
                          :class="[
                            formData.interface_mode === mode.id
                              ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                              : 'border-border'
                          ]"
                          @click="selectMode(mode.id)"
                        >
                          <div class="flex h-6 items-center">
                            <input
                              :id="mode.id"
                              :value="mode.id"
                              v-model="formData.interface_mode"
                              name="mode"
                              type="radio"
                              class="h-4 w-4 border-border text-primary-600 focus:ring-primary-600"
                            />
                          </div>
                          <div class="ml-3 flex-1">
                            <label :for="mode.id" class="block text-sm font-medium text-text cursor-pointer">
                              {{ mode.name }}
                            </label>
                            <p class="text-xs text-text-secondary mt-1">
                              {{ mode.description }}
                            </p>
                          </div>
                        </div>
                      </div>
                    </fieldset>

                    <!-- Role + Mode Info -->
                    <div v-if="formData.interface_role && formData.interface_mode" class="rounded-lg border border-primary-200 dark:border-primary-800 bg-primary-50 dark:bg-primary-900/20 p-3">
                      <div class="flex items-start space-x-2">
                        <InformationCircleIcon class="h-4 w-4 text-primary-600 dark:text-primary-400 mt-0.5 flex-shrink-0" />
                        <div class="flex-1">
                          <h4 class="text-xs font-medium text-info-900 dark:text-info-300">{{ getRoleModeLabel }}</h4>
                          <p class="text-xs text-info-700 dark:text-info-400 mt-1">{{ getRoleModeDescription }}</p>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Bottom Section: Network Configuration (Full Width) -->
                <div class="space-y-4 border-t border-border pt-6">
                  <h4 class="text-base font-semibold text-text mb-4">Network Configuration</h4>
                  <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">

                    <!-- Server Network IPv4 -->
                    <div>
                      <label class="block text-sm font-medium text-text">
                        {{ formData.interface_mode === 'client' ? 'Internal Network (veth)' : 'Interface IP / Server Network' }}
                      </label>
                      <input
                        v-model="formData.server_network"
                        @input="parseServerNetwork"
                        type="text"
                        required
                        :class="[
                          'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm font-mono',
                          serverNetworkError
                            ? 'border-error-500 focus:border-error-500 focus:ring-error-500'
                            : 'border-border bg-surface text-text focus:border-primary-500'
                        ]"
                        placeholder="10.8.0.254/24"
                      />
                      <p v-if="serverNetworkError" class="mt-1 text-xs text-error-500">{{ serverNetworkError }}</p>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        IP/CIDR notation
                      </p>
                    </div>

                    <!-- Server Network IPv6 -->
                    <div>
                      <label class="block text-sm font-medium text-text">
                        IPv6 Network <span class="text-text-secondary text-xs">(Optional)</span>
                      </label>
                      <input
                        v-model="formData.server_network_ipv6"
                        @input="parseServerNetworkIPv6"
                        type="text"
                        :class="[
                          'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm font-mono',
                          serverNetworkIPv6Error
                            ? 'border-error-500'
                            : 'border-border bg-surface text-text focus:border-primary-500'
                        ]"
                        placeholder="fd00:vpn::1/64"
                      />
                      <p v-if="serverNetworkIPv6Error" class="mt-1 text-xs text-error-500">{{ serverNetworkIPv6Error }}</p>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        IPv6 with prefix
                      </p>
                    </div>

                    <!-- DNS Servers -->
                    <div>
                      <label class="block text-sm font-medium text-text">
                        DNS Servers
                      </label>
                      <input
                        v-model="formData.dns_servers"
                        type="text"
                        class="mt-1 block w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                        placeholder="1.1.1.1, 8.8.8.8"
                      />
                      <p class="mt-1 text-xs text-text-secondary">
                        Comma-separated
                      </p>
                    </div>

                    <!-- Push Routes -->
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Push Routes
                      </label>
                      <input
                        v-model="formData.push_routes"
                        type="text"
                        class="mt-1 block w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                        placeholder="192.168.1.0/24"
                      />
                      <p class="mt-1 text-xs text-text-secondary">
                        Comma-separated CIDR
                      </p>
                    </div>
                  </div>

                  <!-- Network Info Display -->
                  <div v-if="networkInfo" class="p-3 bg-primary-50 dark:bg-primary-900/20 rounded-lg border border-primary-200 dark:border-primary-800">
                    <div class="grid grid-cols-2 md:grid-cols-4 gap-4 text-xs">
                      <div>
                        <span class="font-medium text-primary-700 dark:text-primary-300">Interface IP:</span>
                        <code class="ml-1 bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.interfaceIP }}</code>
                      </div>
                      <div>
                        <span class="font-medium text-primary-700 dark:text-primary-300">Network:</span>
                        <code class="ml-1 bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.network }}</code>
                      </div>
                      <div>
                        <span class="font-medium text-primary-700 dark:text-primary-300">Client Range:</span>
                        <code class="ml-1 bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.clientRange }}</code>
                      </div>
                      <div>
                        <span class="font-medium text-primary-700 dark:text-primary-300">Available IPs:</span>
                        <span class="ml-1">{{ networkInfo.availableCount }}</span>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Advanced Options Section (Collapsible) -->
                <div class="border-t border-border pt-6">
                  <button
                    type="button"
                    @click="showAdvancedOptions = !showAdvancedOptions"
                    class="flex items-center justify-between w-full text-left"
                  >
                    <h4 class="text-base font-semibold text-text">Advanced Options</h4>
                    <ChevronDownIcon
                      :class="[showAdvancedOptions ? 'rotate-180' : '', 'h-5 w-5 text-text-secondary transition-transform duration-200']"
                    />
                  </button>

                  <div v-show="showAdvancedOptions" class="mt-4 space-y-6">
                    <!-- Row 1: General Settings -->
                    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
                      <!-- Description -->
                      <div class="lg:col-span-2">
                        <label class="block text-sm font-medium text-text">
                          Description
                        </label>
                        <input
                          v-model="formData.description"
                          type="text"
                          class="mt-1 block w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                          placeholder="Interface description or notes"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          Optional notes for this interface
                        </p>
                      </div>

                      <!-- Auto-Start -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">
                          Auto-Start
                        </label>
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
                        <p class="mt-1 text-xs text-text-secondary">
                          Start on boot
                        </p>
                      </div>

                      <!-- MTU -->
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Tunnel MTU
                        </label>
                        <NumberInput
                          v-model="formData.tun_mtu"
                          :min="576"
                          :max="9000"
                          placeholder="1500"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          Default: 1500
                        </p>
                      </div>
                    </div>

                    <!-- Row 2: Security Settings -->
                    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
                      <!-- Cipher -->
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Cipher
                        </label>
                        <ThemedSelect
                          v-model="formData.cipher"
                          :options="cipherOptions"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          Data encryption
                        </p>
                      </div>

                      <!-- Auth Digest -->
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Auth Digest
                        </label>
                        <ThemedSelect
                          v-model="formData.auth"
                          :options="authOptions"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          HMAC authentication
                        </p>
                      </div>

                      <!-- Compression -->
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Compression
                        </label>
                        <ThemedSelect
                          v-model="formData.compression"
                          :options="compressionOptions"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          LZ4 recommended
                        </p>
                      </div>

                      <!-- Verbosity -->
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Log Verbosity
                        </label>
                        <ThemedSelect
                          v-model="formData.verbosity"
                          :options="verbosityOptions"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          0=silent, 9=debug
                        </p>
                      </div>
                    </div>

                    <!-- Row 3: Connection Settings -->
                    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
                      <!-- Keepalive Interval -->
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Keepalive Interval
                        </label>
                        <NumberInput
                          v-model="formData.keepalive_interval"
                          :min="1"
                          :max="3600"
                          placeholder="10"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          Ping every N seconds
                        </p>
                      </div>

                      <!-- Keepalive Timeout -->
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Keepalive Timeout
                        </label>
                        <NumberInput
                          v-model="formData.keepalive_timeout"
                          :min="10"
                          :max="3600"
                          placeholder="60"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          Restart after N sec
                        </p>
                      </div>

                      <!-- Max Clients -->
                      <div v-if="formData.interface_mode !== 'client'">
                        <label class="block text-sm font-medium text-text">
                          Max Clients
                        </label>
                        <NumberInput
                          v-model="formData.max_clients"
                          :min="1"
                          :max="10000"
                          placeholder="100"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          Concurrent limit
                        </p>
                      </div>

                      <!-- Client-to-Client -->
                      <div v-if="formData.interface_mode !== 'client'">
                        <label class="block text-sm font-medium text-text mb-2">
                          Client-to-Client
                        </label>
                        <button
                          type="button"
                          :class="[
                            formData.client_to_client ? 'bg-primary-600' : 'bg-surface-tertiary',
                            'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2'
                          ]"
                          role="switch"
                          :aria-checked="formData.client_to_client"
                          @click="formData.client_to_client = !formData.client_to_client"
                        >
                          <span
                            :class="[
                              formData.client_to_client ? 'translate-x-5' : 'translate-x-0',
                              'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                            ]"
                          />
                        </button>
                        <p class="mt-1 text-xs text-text-secondary">
                          Allow inter-client
                        </p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="mt-6 flex gap-3 justify-end border-t border-border pt-6">
                  <button
                    type="button"
                    class="rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary"
                    @click="closeModal"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="!isFormValid || creating"
                    :class="[
                      'inline-flex justify-center rounded-md px-3 py-2 text-sm font-semibold text-white shadow-sm focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2',
                      isFormValid && !creating
                        ? 'bg-primary-600 hover:bg-primary-500 focus-visible:outline-primary-600'
                        : 'bg-surface-tertiary cursor-not-allowed'
                    ]"
                  >
                    {{ creating ? 'Creating...' : 'Create Interface' }}
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  CheckIcon,
  ChevronDownIcon,
  InformationCircleIcon,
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

const creating = ref(false)
const selectedAgent = ref(null)

// Select options
const protocolOptions = [
  { value: 'udp', label: 'UDP (Recommended)' },
  { value: 'tcp', label: 'TCP' }
]

// Advanced option select arrays
const cipherOptions = [
  { value: 'AES-256-GCM', label: 'AES-256-GCM (Recommended)' },
  { value: 'AES-128-GCM', label: 'AES-128-GCM' },
  { value: 'AES-256-CBC', label: 'AES-256-CBC' },
  { value: 'AES-128-CBC', label: 'AES-128-CBC' },
  { value: 'CHACHA20-POLY1305', label: 'ChaCha20-Poly1305' }
]

const authOptions = [
  { value: 'SHA256', label: 'SHA256 (Recommended)' },
  { value: 'SHA384', label: 'SHA384' },
  { value: 'SHA512', label: 'SHA512' },
  { value: 'SHA1', label: 'SHA1 (Legacy)' }
]

const compressionOptions = [
  { value: 'none', label: 'None (Recommended)' },
  { value: 'lz4-v2', label: 'LZ4 v2' },
  { value: 'lz4', label: 'LZ4' },
  { value: 'lzo', label: 'LZO (Legacy)' }
]

const verbosityOptions = [
  { value: 0, label: '0 - Silent' },
  { value: 1, label: '1 - Minimal' },
  { value: 2, label: '2 - Low' },
  { value: 3, label: '3 - Normal (Default)' },
  { value: 4, label: '4 - Detailed' },
  { value: 5, label: '5 - Debug' },
  { value: 6, label: '6 - Verbose Debug' }
]

// Form Data
const formData = ref({
  agent_id: '',
  interface_name: 'ovpn0',
  interface_role: 'server',
  interface_mode: 'server',
  port: 1194,
  protocol: 'udp',
  server_network: '10.8.0.254/24',
  server_network_ipv6: '',
  dns_servers: '',
  push_routes: '',
  overlay_provider_interface_id: null,
  overlay_routing_policy: 'lowest_latency',
  // Advanced options
  tun_mtu: 1500,
  description: '',
  autostart: true,
  compression: 'none',
  cipher: 'AES-256-GCM',
  auth: 'SHA256',
  keepalive_interval: 10,
  keepalive_timeout: 60,
  max_clients: 100,
  client_to_client: false,
  verbosity: 3
})

// Advanced options visibility toggle
const showAdvancedOptions = ref(false)

// Overlay provider interfaces
const overlayProviderInterfaces = ref([])

// Validation state
const portConflictWarning = ref('')
const nameConflictWarning = ref('')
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

// Overlay-clients role MUST link to a provider interface.
const overlayProviderError = computed(() => {
  if (formData.value.interface_role !== 'overlay_clients') return ''
  if (!formData.value.overlay_provider_interface_id) {
    return 'Overlay clients must link to a provider interface.'
  }
  return ''
})

const isFormValid = computed(() => {
  const hasRequiredFields = formData.value.agent_id &&
                           formData.value.interface_name &&
                           formData.value.interface_role &&
                           formData.value.interface_mode

  if (overlayProviderError.value) return false

  const isClientMode = formData.value.interface_mode === 'client'

  if (isClientMode) {
    return hasRequiredFields
  }

  return hasRequiredFields &&
         formData.value.port &&
         formData.value.server_network &&
         !serverNetworkError.value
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
    'server-server': 'OpenVPN server listening for client connections.',
    'server-client': 'OpenVPN client connecting to a remote server.',
    'server-hybrid': 'OpenVPN server that also acts as client.',
    'routing-server': 'Site-to-site VPN listening for connections.',
    'routing-client': 'Site-to-site VPN connecting to remote site.',
    'routing-hybrid': 'Site-to-site VPN with bidirectional connections.',
    'overlay_providers-server': 'VPN Provider server for external VPN services.',
    'overlay_providers-client': 'VPN Provider client connecting to external VPN.',
    'overlay_providers-hybrid': 'VPN Provider with bidirectional connectivity.',
    'overlay_clients-server': 'Server for clients routing through providers.',
    'overlay_clients-client': 'Client connecting to overlay infrastructure.',
    'overlay_clients-hybrid': 'Overlay client with hybrid connectivity.'
  }
  return descriptions[`${interface_role}-${interface_mode}`] || 'Select a role and mode.'
})

// Overlay routing policies
const overlayRoutingPolicies = [
  { id: 'lowest_latency', name: 'Lowest Latency', description: 'Route through provider with lowest latency' },
  { id: 'round_robin', name: 'Round Robin', description: 'Rotate between healthy providers' },
  { id: 'geo_nearest', name: 'Geo Nearest', description: 'Route based on client country' },
  { id: 'manual', name: 'Manual', description: 'Use specific provider peer' }
]

const overlayProviderInterfaceOptions = computed(() => {
  const options = [{ value: null, label: 'Select provider interface...' }]
  overlayProviderInterfaces.value.forEach(iface => {
    options.push({ value: iface.id, label: iface.display_name })
  })
  return options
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
    description: 'Standard OpenVPN server for remote client access'
  },
  {
    id: 'routing',
    name: 'Site-to-Site',
    description: 'Connect remote networks with transparent routing'
  },
  {
    id: 'overlay_providers',
    name: 'VPN Provider',
    description: 'Interface for external VPN provider connections'
  },
  {
    id: 'overlay_clients',
    name: 'Overlay Clients',
    description: 'Server for clients routing through providers'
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
  // Scope by selected agent — same-port-on-different-agent is fine
  // (separate Linux network namespaces). Cross-protocol entries are
  // included via the merged existingInterfaces array.
  const agentId = formData.value.agent_id
  const conflictingInterface = props.existingInterfaces
    .filter(iface => !agentId || iface.agent_id === agentId)
    .find(iface => iface.listen_port === port)
  if (conflictingInterface) {
    const proto = conflictingInterface.protocol ? ` (${conflictingInterface.protocol})` : ''
    portConflictWarning.value = `Port ${port} is already in use by "${conflictingInterface.interface_name}"${proto}. Suggested: ${suggestAvailablePort()}`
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
    nameConflictWarning.value = `Name "${name}" is already in use. Suggested: ${suggestAvailableInterfaceName()}`
  } else {
    nameConflictWarning.value = ''
  }
}

const selectAgent = (agent) => {
  selectedAgent.value = agent
  formData.value.agent_id = agent.id
}

const selectMode = (modeId) => {
  formData.value.interface_mode = modeId
  if (modeId === 'client') {
    formData.value.port = 0
  } else if (!formData.value.port || formData.value.port === 0) {
    formData.value.port = suggestAvailablePort()
  }
}

// Parse IPv4 CIDR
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
    serverNetworkError.value = 'Invalid IP address'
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
    clientRange = `${formatIP(firstHost)} - ${formatIP(lastHost)}`
    availableCount = totalHosts - 1
  } else {
    serverNetworkError.value = 'Interface IP must be within the network range'
    return
  }

  networkInfo.value = {
    interfaceIP,
    network: `${networkIP}/${prefix}`,
    clientRange,
    availableCount,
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
    serverNetworkIPv6Error.value = 'Invalid format. Use IPv6/prefix notation'
    return
  }

  const ipv6 = match[1]
  const prefix = parseInt(match[2])

  if (prefix < 48 || prefix > 126) {
    serverNetworkIPv6Error.value = 'Prefix must be between /48 and /126'
    return
  }

  if (!ipv6.includes(':')) {
    serverNetworkIPv6Error.value = 'Invalid IPv6 address format'
    return
  }

  networkInfoIPv6.value = {
    interfaceIP: ipv6,
    network: `${ipv6}/${prefix}`,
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
  }
}

// Helper function to map interface_role to valid interface_type
const getInterfaceTypeFromRole = (role, mode) => {
  const typeMapping = {
    'server': 'server',
    'client': 'client',
    'routing': 'p2p',
    'overlay_providers': 'server',
    'overlay_clients': 'server'
  }
  return typeMapping[role] || 'server'
}

const closeModal = () => {
  emit('close')
}

const handleSubmit = async () => {
  if (!isFormValid.value) return

  const isClientMode = formData.value.interface_mode === 'client'

  if (!isClientMode && serverNetworkError.value) {
    showToast('Please fix the server network configuration', 'error')
    return
  }

  try {
    creating.value = true

    const push_dns = (!isClientMode && formData.value.dns_servers)
      ? formData.value.dns_servers.split(',').map(s => s.trim()).filter(s => s)
      : []

    const push_routes = (!isClientMode && formData.value.push_routes)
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
      // Advanced options
      tun_mtu: formData.value.tun_mtu || 1500,
      description: formData.value.description || '',
      autostart: formData.value.autostart,
      compression: formData.value.compression || 'none',
      cipher: formData.value.cipher || 'AES-256-GCM',
      auth: formData.value.auth || 'SHA256',
      keepalive_interval: formData.value.keepalive_interval || 10,
      keepalive_timeout: formData.value.keepalive_timeout || 60,
      max_clients: formData.value.max_clients || 100,
      client_to_client: formData.value.client_to_client || false,
      verbosity: formData.value.verbosity || 3
    }

    if (!isClientMode) {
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
    closeModal()
  } catch (error) {
    console.error('Failed to create OpenVPN interface:', error)
    showToast('Failed to create interface: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    creating.value = false
  }
}

// Initialize on modal open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    formData.value.port = suggestAvailablePort()
    formData.value.interface_name = suggestAvailableInterfaceName()
    parseServerNetwork()
    fetchOverlayProviderInterfaces()
    selectedAgent.value = null
  }
}, { immediate: true })
</script>
