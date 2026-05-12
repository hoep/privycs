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
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/20 sm:mx-0 sm:h-10 sm:w-10">
                  <Cog6ToothIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left w-full">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                    Advanced Interface Configuration
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      Configure Role and Mode for advanced WireGuard interface setup with automatic NAT configuration.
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
                      <label for="agent-select" class="block text-sm font-medium text-text">
                        Target Agent
                      </label>
                      <Menu as="div" class="relative mt-1">
                        <MenuButton class="relative w-full cursor-pointer rounded-md bg-surface py-2 pl-3 pr-10 text-left shadow-sm border border-border focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm">
                          <span class="block truncate text-text">
                            {{ formData.agentId || 'Select an agent' }}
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
                            <MenuItem v-for="agent in agents" :key="agent" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.agentId = agent"
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  'relative cursor-pointer select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                <span :class="[formData.agentId === agent ? 'font-semibold' : 'font-normal', 'block truncate']">
                                  {{ agent }}
                                </span>
                                <span
                                  v-if="formData.agentId === agent"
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
                      <label for="interface-name" class="block text-sm font-medium text-text">
                        Interface Name
                      </label>
                      <input
                        id="interface-name"
                        v-model="formData.interfaceName"
                        type="text"
                        required
                        :class="[
                          'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm',
                          errors.interfaceName
                            ? 'border-error-300 dark:border-error-600 text-error-900 dark:text-error-300 placeholder-error-300 dark:placeholder-error-500 focus:border-error-500'
                            : 'border-border bg-surface text-text focus:border-primary-500'
                        ]"
                        placeholder="wg0"
                        @blur="errors.interfaceName = validateInterfaceName(formData.interfaceName)"
                      />
                      <p v-if="errors.interfaceName" class="mt-1 text-sm text-primary-600 dark:text-primary-400">
                        {{ errors.interfaceName }}
                      </p>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        WireGuard interface name (e.g., wg0, wg1). Suggested: {{ suggestedName }}
                      </p>
                    </div>

                    <!-- Listen Port -->
                    <div>
                      <label for="listen-port-col1" class="block text-sm font-medium text-text">
                        Listen Port
                      </label>
                      <div class="mt-1">
                        <NumberInput
                          id="listen-port-col1"
                          v-model="formData.listenPort"
                          :min="0"
                          :max="65535"
                          placeholder="51820"
                          @blur="errors.listenPort = validateListenPort(formData.listenPort, props.initialData.listenPort, props.initialData.interfaceName, formData.agentId)"
                        />
                      </div>
                      <p v-if="errors.listenPort" class="mt-1 text-sm text-primary-600 dark:text-primary-400">
                        {{ errors.listenPort }}
                      </p>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        Suggested: {{ suggestedPort }}
                      </p>
                    </div>

                    <!-- MTU -->
                    <div>
                      <label for="mtu-col1" class="block text-sm font-medium text-text">
                        MTU
                      </label>
                      <div class="mt-1">
                        <NumberInput
                          id="mtu-col1"
                          v-model="formData.mtu"
                          :min="1280"
                          :max="9000"
                          :step="10"
                          placeholder="1420"
                          @blur="errors.mtu = validateMTU(formData.mtu)"
                        />
                      </div>
                      <p v-if="errors.mtu" class="mt-1 text-sm text-primary-600 dark:text-primary-400">
                        {{ errors.mtu }}
                      </p>
                      <p v-else class="mt-1 text-xs text-text-secondary">
                        Default: 1420 (range: 1280-9000)
                      </p>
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
                        class="relative flex items-start rounded-lg border p-4 cursor-pointer hover:bg-surface-secondary/50 transition-colors"
                        :class="[
                          formData.role === role.id
                            ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-border'
                        ]"
                        @click="formData.role = role.id"
                      >
                        <div class="flex h-6 items-center">
                          <input
                            :id="role.id"
                            :value="role.id"
                            v-model="formData.role"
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
                          <div class="mt-2 flex items-center gap-2">
                            <span
                              v-if="role.natBehavior === 'always'"
                              class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/20 px-2 py-1 text-xs font-medium text-success-700 dark:text-success-400 ring-1 ring-inset ring-success-600/20 dark:ring-success-500/20"
                            >
                              <CheckCircleIcon class="h-3 w-3 mr-1" />
                              Always NAT
                            </span>
                            <span
                              v-else-if="role.natBehavior === 'never'"
                              class="inline-flex items-center rounded-md bg-surface-secondary px-2 py-1 text-xs font-medium text-text-secondary ring-1 ring-inset ring-border"
                            >
                              <XCircleIcon class="h-3 w-3 mr-1" />
                              No NAT
                            </span>
                            <span
                              v-else-if="role.natBehavior === 'selective'"
                              class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/20 px-2 py-1 text-xs font-medium text-info-700 dark:text-info-400 ring-1 ring-inset ring-info-600/20 dark:ring-info-500/20"
                            >
                              <AdjustmentsHorizontalIcon class="h-3 w-3 mr-1" />
                              Selective NAT
                            </span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </fieldset>

                  <!-- Overlay Provider Configuration (shown when overlay_clients role is selected) -->
                  <div v-if="formData.role === 'overlay_clients'" class="mt-4 space-y-3 p-4 rounded-lg border border-primary-200 dark:border-primary-700 bg-primary-50 dark:bg-primary-900/20">
                    <h4 class="text-sm font-semibold text-text flex items-center gap-2">
                      <AdjustmentsHorizontalIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
                      Overlay Provider Configuration
                    </h4>

                    <!-- Provider Interface Selection -->
                    <div>
                      <label for="overlay-provider-interface" class="block text-sm font-medium text-text">
                        Provider Interface <span class="text-error-500">*</span>
                      </label>
                      <ThemedSelect
                        v-model="formData.overlayProviderInterfaceId"
                        :options="overlayProviderInterfaceOptions"
                        class="mt-1"
                      />
                      <p v-if="!overlayProviderError" class="mt-1 text-xs text-text-secondary">
                        Link to any overlay_providers interface (WireGuard or OpenVPN)
                      </p>
                      <p v-else class="mt-1 text-xs text-error-500">{{ overlayProviderError }}</p>
                    </div>

                    <!-- Routing Policy Selection -->
                    <div>
                      <label for="overlay-routing-policy" class="block text-sm font-medium text-text">
                        Routing Policy
                      </label>
                      <ThemedSelect
                        v-model="formData.overlayRoutingPolicy"
                        :options="overlayRoutingPolicyOptions"
                        class="mt-1"
                      />
                      <p class="mt-1 text-xs text-text-secondary">
                        {{ overlayRoutingPolicies.find(p => p.id === formData.overlayRoutingPolicy)?.description }}
                      </p>
                    </div>

                    <div v-if="overlayProviderInterfaces.length === 0" class="text-sm text-primary-600 dark:text-primary-400 flex items-center gap-2">
                      <XCircleIcon class="h-4 w-4" />
                      No overlay provider interfaces found. Create a WireGuard or OpenVPN interface with overlay_providers role first.
                    </div>
                  </div>
                  </div>

                  <!-- Column 3: Interface Mode Selection & NAT -->
                  <div class="space-y-4">
                  <label class="text-base font-semibold text-text">Interface Mode</label>
                  <p class="text-sm text-text-secondary mb-3">
                    Select how this interface connects to the network
                  </p>
                  <fieldset>
                    <legend class="sr-only">Interface Mode</legend>
                    <div class="space-y-3">
                      <div
                        v-for="mode in modes"
                        :key="mode.id"
                        class="relative flex items-start rounded-lg border p-4 cursor-pointer hover:bg-surface-secondary/50 transition-colors"
                        :class="[
                          formData.mode === mode.id
                            ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-border'
                        ]"
                        @click="formData.mode = mode.id"
                      >
                        <div class="flex h-6 items-center">
                          <input
                            :id="mode.id"
                            :value="mode.id"
                            v-model="formData.mode"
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

                    <!-- NAT Configuration -->
                    <div class="rounded-lg border border-border p-4 bg-surface-secondary/50">
                      <div class="flex items-center justify-between mb-3">
                        <div>
                          <h4 class="text-sm font-medium text-text">NAT Configuration</h4>
                          <p class="text-xs text-text-secondary mt-1">
                            {{ natConfigDescription }}
                          </p>
                        </div>
                        <span
                          class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset"
                          :class="natEnabled ? 'bg-primary-50 dark:bg-primary-900/20 text-success-700 dark:text-success-400 ring-success-600/20 dark:ring-success-500/20' : 'bg-surface-secondary text-text-secondary ring-border'"
                        >
                          {{ natEnabled ? 'Enabled' : 'Disabled' }}
                        </span>
                      </div>

                      <div v-if="natEnabled" class="space-y-3">
                        <div class="flex items-center justify-between">
                          <label for="ipv4-nat" class="text-sm font-medium text-text">
                            IPv4 NAT
                          </label>
                          <button
                            type="button"
                            :class="[
                              formData.natConfig.enableIPv4NAT ? 'bg-primary-600' : 'bg-surface-tertiary',
                              'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2'
                            ]"
                            role="switch"
                            :aria-checked="formData.natConfig.enableIPv4NAT"
                            @click="formData.natConfig.enableIPv4NAT = !formData.natConfig.enableIPv4NAT"
                          >
                            <span
                              aria-hidden="true"
                              :class="[
                                formData.natConfig.enableIPv4NAT ? 'translate-x-5' : 'translate-x-0',
                                'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                              ]"
                            />
                          </button>
                        </div>

                        <div class="flex items-center justify-between">
                          <label for="ipv6-nat" class="text-sm font-medium text-text">
                            IPv6 NAT
                          </label>
                          <button
                            type="button"
                            :class="[
                              formData.natConfig.enableIPv6NAT ? 'bg-primary-600' : 'bg-surface-tertiary',
                              'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2'
                            ]"
                            role="switch"
                            :aria-checked="formData.natConfig.enableIPv6NAT"
                            @click="formData.natConfig.enableIPv6NAT = !formData.natConfig.enableIPv6NAT"
                          >
                            <span
                              aria-hidden="true"
                              :class="[
                                formData.natConfig.enableIPv6NAT ? 'translate-x-5' : 'translate-x-0',
                                'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                              ]"
                            />
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                <!-- End Column 3 -->

                <!-- Bottom Section: Network Configuration (Full Width) -->
                <div class="space-y-4 border-t border-border pt-6">
                  <h4 class="text-base font-semibold text-text mb-4">Network Addresses</h4>
                  <div class="grid grid-cols-1 md:grid-cols-3 gap-4">

                  <!-- IPv4 Address -->
                  <div>
                    <label for="ipv4-address" class="block text-sm font-medium text-text">
                      IPv4 Address
                    </label>
                    <input
                      id="ipv4-address"
                      v-model="formData.address"
                      type="text"
                      required
                      :class="[
                        'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm',
                        errors.address
                          ? 'border-error-300 dark:border-error-600 text-error-900 dark:text-error-300 placeholder-error-300 dark:placeholder-error-500 focus:border-error-500'
                          : 'border-border bg-surface text-text focus:border-primary-500'
                      ]"
                      placeholder="10.8.0.1/24"
                      @blur="errors.address = validateIPv4Address(formData.address)"
                    />
                    <p v-if="errors.address" class="mt-1 text-sm text-primary-600 dark:text-primary-400">
                      {{ errors.address }}
                    </p>
                    <p v-else class="mt-1 text-xs text-text-secondary">
                      VPN IPv4 address with CIDR notation
                    </p>
                  </div>

                  <!-- IPv6 Address -->
                  <div>
                    <label for="ipv6-address" class="block text-sm font-medium text-text">
                      IPv6 Address <span class="text-text-secondary text-xs">(Optional)</span>
                    </label>
                    <input
                      id="ipv6-address"
                      v-model="formData.ipv6Address"
                      type="text"
                      :class="[
                        'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm',
                        errors.ipv6Address
                          ? 'border-error-300 dark:border-error-600 text-error-900 dark:text-error-300 placeholder-error-300 dark:placeholder-error-500 focus:border-error-500'
                          : 'border-border bg-surface text-text focus:border-primary-500'
                      ]"
                      placeholder="fd00:cafe::/64"
                      @blur="errors.ipv6Address = formData.ipv6Address ? validateIPv6Address(formData.ipv6Address) : ''"
                    />
                    <p v-if="errors.ipv6Address" class="mt-1 text-sm text-primary-600 dark:text-primary-400">
                      {{ errors.ipv6Address }}
                    </p>
                    <p v-else class="mt-1 text-xs text-text-secondary">
                      Private IPv6 address range for dual-stack VPN (e.g., fd00::/64)
                    </p>
                  </div>

                  <!-- DNS Servers -->
                  <div>
                    <label for="dns-servers" class="block text-sm font-medium text-text">
                      DNS Servers (Optional)
                    </label>
                    <input
                      id="dns-servers"
                      v-model="formData.dns"
                      type="text"
                      :class="[
                        'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm',
                        errors.dns
                          ? 'border-error-300 dark:border-error-600 text-error-900 dark:text-error-300 placeholder-error-300 dark:placeholder-error-500 focus:border-error-500'
                          : 'border-border bg-surface text-text focus:border-primary-500'
                      ]"
                      placeholder="1.1.1.1, 8.8.8.8"
                      @blur="errors.dns = validateDNS(formData.dns)"
                    />
                    <p v-if="errors.dns" class="mt-1 text-sm text-primary-600 dark:text-primary-400">
                      {{ errors.dns }}
                    </p>
                    <p v-else class="mt-1 text-xs text-text-secondary">
                      Comma-separated DNS server IPs
                    </p>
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

                      <!-- FwMark -->
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Firewall Mark
                        </label>
                        <NumberInput
                          v-model="formData.fwMark"
                          :min="0"
                          :max="4294967295"
                          placeholder="0"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          0 = disabled
                        </p>
                      </div>
                    </div>

                    <!-- Row 2: Routing Settings -->
                    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
                      <!-- Routing Table -->
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Routing Table
                        </label>
                        <ThemedSelect
                          v-model="formData.table"
                          :options="tableOptions"
                          class="mt-1"
                        />
                        <p class="mt-1 text-xs text-text-secondary">
                          Routing table selection
                        </p>
                      </div>
                    </div>

                    <!-- Row 3: Hook Scripts -->
                    <div class="space-y-4">
                      <h5 class="text-sm font-medium text-text">Hook Scripts</h5>
                      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <!-- PreUp -->
                        <div>
                          <label class="block text-sm font-medium text-text">
                            PreUp
                          </label>
                          <textarea
                            v-model="formData.preUp"
                            rows="3"
                            class="mt-1 block w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono resize-y"
                            placeholder="iptables -A FORWARD ...&#10;(one command per line)"
                          ></textarea>
                          <p class="mt-1 text-xs text-text-secondary">
                            Commands before interface up (one per line)
                          </p>
                        </div>

                        <!-- PostUp -->
                        <div>
                          <label class="block text-sm font-medium text-text">
                            PostUp
                          </label>
                          <textarea
                            v-model="formData.postUp"
                            rows="3"
                            class="mt-1 block w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono resize-y"
                            placeholder="iptables -A FORWARD ...&#10;(one command per line)"
                          ></textarea>
                          <p class="mt-1 text-xs text-text-secondary">
                            Commands after interface up (one per line)
                          </p>
                        </div>

                        <!-- PreDown -->
                        <div>
                          <label class="block text-sm font-medium text-text">
                            PreDown
                          </label>
                          <textarea
                            v-model="formData.preDown"
                            rows="3"
                            class="mt-1 block w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono resize-y"
                            placeholder="iptables -D FORWARD ...&#10;(one command per line)"
                          ></textarea>
                          <p class="mt-1 text-xs text-text-secondary">
                            Commands before interface down (one per line)
                          </p>
                        </div>

                        <!-- PostDown -->
                        <div>
                          <label class="block text-sm font-medium text-text">
                            PostDown
                          </label>
                          <textarea
                            v-model="formData.postDown"
                            rows="3"
                            class="mt-1 block w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono resize-y"
                            placeholder="iptables -D FORWARD ...&#10;(one command per line)"
                          ></textarea>
                          <p class="mt-1 text-xs text-text-secondary">
                            Commands after interface down (one per line)
                          </p>
                        </div>
                      </div>
                    </div>

                    <!-- AmneziaWG obfuscation (DPI bypass) — same self-
                         contained section used in the wizard. Capability
                         gating uses selected agent's awg_capable flag from
                         agentDetails. Disables toggle when the kernel
                         module is not loaded on that host. -->
                    <div class="pt-4 border-t border-border">
                      <ObfuscationSection
                        v-model="formData.obfuscation"
                        :awg-capable="selectedAgentAWGCapable"
                      />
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
                    :disabled="!isFormValid"
                    :class="[
                      'inline-flex justify-center rounded-md px-3 py-2 text-sm font-semibold text-white shadow-sm focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2',
                      isFormValid
                        ? 'bg-primary-600 hover:bg-primary-500 focus-visible:outline-primary-600'
                        : 'bg-surface-tertiary cursor-not-allowed'
                    ]"
                  >
                    Apply Configuration
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- Variant-switch confirmation modal. Shown when the operator flips
       obfuscation_enabled on an existing interface — the agent has to swap
       systemd units (wg-quick@ <-> awg-quick@), which briefly disconnects
       all connected peers. -->
  <TransitionRoot appear :show="showVariantSwitchWarning" as="template">
    <Dialog as="div" class="relative z-50" @close="cancelVariantSwitch">
      <TransitionChild
        as="template"
        enter="ease-out duration-200"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-150"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/40 backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-200"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-150"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-lg rounded-xl bg-surface border-2 border-warning-400 dark:border-warning-500 p-6 shadow-2xl">
              <div class="flex items-start gap-3">
                <ExclamationTriangleIcon class="h-6 w-6 flex-shrink-0 text-warning-600 dark:text-warning-400" />
                <div class="flex-1 min-w-0">
                  <DialogTitle as="h3" class="text-lg font-semibold text-text">
                    All peers will disconnect — manual re-distribution needed
                  </DialogTitle>

                  <div class="mt-3 space-y-3 text-sm text-text-secondary">
                    <p>
                      You changed obfuscation settings on this interface. Per the
                      AmneziaWG specification, the tunnel-wide parameters
                      (<code class="font-mono text-xs">H1-H4, S1-S4, I1-I5, Jc/Jmin/Jmax</code>)
                      must match between server and every connected peer.
                    </p>
                    <p>
                      Once you save, the agent restarts the interface and starts
                      accepting handshakes with the
                      <span class="font-medium text-text">new</span>
                      values. <span class="font-semibold text-text">Every existing peer
                      configuration becomes stale</span> — the peer's AmneziaWG client
                      sends with the old H1/S1/I1 and the server drops it as
                      invalid.
                    </p>
                    <div class="rounded-md bg-warning-50 dark:bg-warning-900/30 border border-warning-300 dark:border-warning-700 p-3">
                      <p class="font-medium text-text">What you must do after saving:</p>
                      <ol class="mt-1.5 ml-4 list-decimal space-y-0.5 text-xs">
                        <li>Open Peers view for this interface.</li>
                        <li>For each peer: download the fresh <code class="font-mono">.conf</code> (or show QR).</li>
                        <li>Distribute the new config to the user.</li>
                        <li>User re-imports / re-scans in their AmneziaWG client.</li>
                      </ol>
                      <p class="mt-2 text-xs text-text-tertiary">
                        Peer identity (private key, allowed IPs, name) is preserved —
                        only the <code class="font-mono">[Interface]</code> section
                        of the .conf changes.
                      </p>
                    </div>
                  </div>

                  <div class="mt-5 flex justify-end gap-3">
                    <button
                      type="button"
                      class="rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary"
                      @click="cancelVariantSwitch"
                    >
                      Cancel
                    </button>
                    <button
                      type="button"
                      class="rounded-md bg-warning-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-warning-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-warning-600"
                      @click="confirmVariantSwitch"
                    >
                      Apply and disconnect peers
                    </button>
                  </div>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, watch, nextTick } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  Cog6ToothIcon,
  CheckCircleIcon,
  XCircleIcon,
  AdjustmentsHorizontalIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  CheckIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'

// Routing table options for WireGuard
const tableOptions = [
  { value: 'auto', label: 'Auto (Default)' },
  { value: 'off', label: 'Off (No routing)' },
  { value: 'main', label: 'Main (Table 254)' },
  { value: 'custom', label: 'Custom (Enter Number)' }
]
import { useInterfaceValidation } from '@/composables/useInterfaceValidation.js'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import ObfuscationSection from '@/components/interfaces/ObfuscationSection.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  agents: {
    // String-array of agent IDs, used to render the picker list.
    type: Array,
    required: true
  },
  agentDetails: {
    // Array of full agent objects { id, name, awg_capable, ... }.
    // Used to look up the selected agent's AmneziaWG capability and disable
    // the obfuscation toggle when the kernel module is not loaded on that
    // host. Optional — falls back to optimistic-true behaviour when empty.
    type: Array,
    default: () => []
  },
  existingInterfaces: {
    type: Array,
    default: () => []
  },
  initialData: {
    type: Object,
    default: () => ({
      agentId: '',
      interfaceName: 'wg0',
      role: 'server',
      mode: 'server',
      listenPort: 51820,
      address: '10.8.0.1/24',
      ipv6Address: '',
      dns: '',
      mtu: 1420,
      natConfig: {
        enableIPv4NAT: true,
        enableIPv6NAT: false
      }
    })
  }
})

// Initialize validation composable. Pass a function accessor for the
// agent id so name/CIDR uniqueness is scoped to the selected agent
// TDZ guard: useInterfaceValidation's `usedNames` computed calls the
// 2nd-arg getter to scope name-uniqueness checks by agent. That getter
// MUST NOT read `formData` directly because formData is `const`-declared
// further below — `suggestAvailableInterfaceName()` is invoked during
// formData's initial value computation (line further below references
// `suggestedName.value`), which makes the closure fire BEFORE the
// `formData` binding is initialised → "Cannot access 'r' before
// initialization" / ReferenceError at runtime.
//
// Mutable wrapper sidesteps the TDZ: the closure returns null during the
// brief setup window before formData exists, then we re-point it after
// formData is declared. Subsequent reactive recomputations see the real
// getter and scope name suggestions per selected agent.
const agentIdGetterRef = { current: () => null }
const existingInterfacesRef = computed(() => props.existingInterfaces)
const {
  errors,
  suggestAvailablePort,
  suggestAvailableInterfaceName,
  validateInterfaceName,
  validateListenPort,
  validateIPv4Address,
  validateIPv6Address,
  validateDNS,
  validateMTU,
  validateAll,
  clearErrors
} = useInterfaceValidation(existingInterfacesRef, () => agentIdGetterRef.current())

const emit = defineEmits(['close', 'submit'])

// Suggest available values on mount
const suggestedPort = computed(() => suggestAvailablePort())
const suggestedName = computed(() => suggestAvailableInterfaceName())

// AmneziaWG capability for the currently-selected agent. Looks up the
// agentDetails prop for the selected agent ID and returns its awg_capable
// flag. If no agent details are passed, falls back to optimistic-true so
// the toggle stays operable (server-side adapter validates on apply).
const selectedAgentAWGCapable = computed(() => {
  const selected = formData.value?.agentId
  if (!selected) return false
  if (!Array.isArray(props.agentDetails) || props.agentDetails.length === 0) {
    return true
  }
  const match = props.agentDetails.find(a => (a?.id || a?.name) === selected)
  if (!match) return false
  return match.awg_capable === true
})

const formData = ref({
  agentId: props.initialData.agentId || '',
  interfaceName: props.initialData.interfaceName || suggestedName.value || 'wg0',
  role: props.initialData.role || 'server',
  mode: props.initialData.mode || 'server',
  listenPort: props.initialData.listenPort ?? suggestedPort.value ?? 51820,
  address: props.initialData.address || '10.8.0.1/24',
  ipv6Address: props.initialData.ipv6Address || '',
  dns: props.initialData.dns || '',
  mtu: props.initialData.mtu || 1420,
  natConfig: {
    enableIPv4NAT: props.initialData.natConfig?.enableIPv4NAT ?? true,
    enableIPv6NAT: props.initialData.natConfig?.enableIPv6NAT ?? false
  },
  overlayProviderInterfaceId: props.initialData.overlayProviderInterfaceId || null,
  overlayRoutingPolicy: props.initialData.overlayRoutingPolicy || 'lowest_latency',
  // Advanced options
  fwMark: props.initialData.fwMark || 0,
  table: props.initialData.table || 'auto',
  description: props.initialData.description || '',
  autostart: props.initialData.autostart ?? true,
  preUp: props.initialData.preUp || '',
  postUp: props.initialData.postUp || '',
  preDown: props.initialData.preDown || '',
  postDown: props.initialData.postDown || '',
  // AmneziaWG obfuscation. initialData carries the v-model shape
  // {obfuscation_enabled, obfuscation_config} when this modal is used
  // for editing an existing interface that already has AWG configured.
  obfuscation: props.initialData.obfuscation || {
    obfuscation_enabled: props.initialData.obfuscation_enabled || false,
    obfuscation_config: props.initialData.obfuscation_config || null,
  },
})

// Wire the agentId getter now that formData is initialised — see the TDZ
// guard comment above the useInterfaceValidation call.
agentIdGetterRef.current = () => formData.value?.agentId || null

// Advanced options visibility toggle
const showAdvancedOptions = ref(false)

// Watch for modal opening to update formData with current initialData
// This ensures edit mode properly populates fields with existing interface values
// Also clears validation errors to prevent showing stale errors from previous edits
// Use nextTick to ensure props are fully updated before reading them
watch(
  () => props.open,
  async (isOpen) => {
    if (isOpen) {
      // Wait for next tick to ensure props.initialData is fully updated
      await nextTick()

      // Now read props.initialData directly - it should have the latest values
      const data = props.initialData || {}

      // Log for debugging

      // Clear all validation errors from previous edits
      clearErrors()

      // Fetch overlay provider interfaces for linking
      fetchOverlayProviderInterfaces()

      // Reset formData with current initialData values
      formData.value = {
        agentId: data.agentId || '',
        interfaceName: data.interfaceName || suggestedName.value || 'wg0',
        role: data.role || 'server',
        mode: data.mode || 'server',
        listenPort: data.listenPort ?? suggestedPort.value ?? 51820,
        address: data.address || '10.8.0.1/24',
        ipv6Address: data.ipv6Address || '',
        dns: data.dns || '',
        mtu: data.mtu || 1420,
        natConfig: {
          enableIPv4NAT: data.natConfig?.enableIPv4NAT ?? true,
          enableIPv6NAT: data.natConfig?.enableIPv6NAT ?? false
        },
        overlayProviderInterfaceId: data.overlayProviderInterfaceId || null,
        overlayRoutingPolicy: data.overlayRoutingPolicy || 'lowest_latency',
        // Advanced options
        fwMark: data.fwMark || 0,
        table: data.table || 'auto',
        description: data.description || '',
        autostart: data.autostart ?? true,
        preUp: data.preUp || '',
        postUp: data.postUp || '',
        preDown: data.preDown || '',
        postDown: data.postDown || '',
        // AmneziaWG obfuscation — the watch handler used to silently drop
        // this field because the initial ref() default included it but the
        // reset path did not, so opening the edit modal cleared the AWG
        // pre-fill on every interaction. UnifiedInterfacesView's handleEdit
        // passes the flag flat (obfuscation_enabled / obfuscation_config)
        // straight from the API; reshape into the {enabled, config} envelope
        // that ObfuscationSection's v-model expects.
        obfuscation: data.obfuscation || {
          obfuscation_enabled: data.obfuscation_enabled || false,
          obfuscation_config: data.obfuscation_config || null,
        },
      }

    }
  }
)

const roles = [
  {
    id: 'server',
    name: 'Server Role',
    description: 'VPN server providing internet access to clients. Always enables NAT for client internet routing.',
    natBehavior: 'always'
  },
  {
    id: 'routing',
    name: 'Routing Role',
    description: 'Site-to-site VPN router. Preserves source IPs, never uses NAT for transparent routing.',
    natBehavior: 'never'
  },
  {
    id: 'overlay_providers',
    name: 'Overlay Providers',
    description: 'Interface for external VPN provider peers (Mullvad, NordVPN, etc.). Outgoing connections only.',
    natBehavior: 'never'
  },
  {
    id: 'overlay_clients',
    name: 'Overlay Clients',
    description: 'Server for clients that route through external VPN providers. Link to provider interface.',
    natBehavior: 'always'
  }
]

// Overlay provider interfaces (fetched from API)
const overlayProviderInterfaces = ref([])
const overlayRoutingPolicies = [
  { id: 'lowest_latency', name: 'Lowest Latency', description: 'Route through provider with lowest latency' },
  { id: 'round_robin', name: 'Round Robin', description: 'Rotate between healthy providers' },
  { id: 'geo_nearest', name: 'Geo Nearest', description: 'Route based on client country' },
  { id: 'manual', name: 'Manual', description: 'Use specific provider peer' }
]

// ThemedSelect options computed from data
const overlayProviderInterfaceOptions = computed(() => {
  const options = [{ value: null, label: 'Select provider interface...' }]
  overlayProviderInterfaces.value.forEach(iface => {
    options.push({ value: iface.id, label: iface.display_name })
  })
  return options
})

const overlayRoutingPolicyOptions = computed(() => {
  return overlayRoutingPolicies.map(policy => ({
    value: policy.id,
    label: policy.name
  }))
})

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
      const { apiRequest } = await import('@/config/api')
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

    // Filter to only show provider interfaces on the selected agent
    if (formData.value.agentId) {
      overlayProviderInterfaces.value = allProviders.filter(p => p.agent_id === formData.value.agentId)
    } else {
      overlayProviderInterfaces.value = allProviders
    }
  } catch (err) {
    console.error('Failed to fetch overlay provider interfaces:', err)
  }
}

const modes = [
  {
    id: 'server',
    name: 'Server Mode',
    description: 'Listen for incoming connections. Requires ListenPort configuration.'
  },
  {
    id: 'client',
    name: 'Client Mode',
    description: 'Connect to remote peer. Requires endpoint configuration, no listen port.'
  },
  {
    id: 'hybrid',
    name: 'Hybrid Mode',
    description: 'Both listen and connect. Requires both ListenPort and at least one peer endpoint.'
  }
]

const natEnabled = computed(() => {
  const role = formData.value.role
  const mode = formData.value.mode

  // Server role: Always NAT (all modes)
  if (role === 'server') return true

  // Overlay clients role: Always NAT (routing through provider)
  if (role === 'overlay_clients') return true

  // Routing role: Never NAT (all modes)
  if (role === 'routing') return false

  // Overlay role: Only client mode (exit node)
  if (role === 'overlay' && mode === 'client') return true

  return false
})

const natConfigDescription = computed(() => {
  const role = formData.value.role
  const mode = formData.value.mode

  if (role === 'server') {
    return 'Server role always enables NAT for internet routing'
  }

  if (role === 'overlay_clients') {
    return 'Overlay clients always enable NAT for routing through provider'
  }

  if (role === 'routing') {
    return 'Routing role never uses NAT to preserve source IPs'
  }

  if (role === 'overlay') {
    if (mode === 'client') {
      return 'Overlay client mode enables NAT as exit node'
    }
    return 'Overlay server/hybrid mode uses pure forwarding without NAT'
  }

  return 'NAT configuration based on Role and Mode combination'
})

// Auto-adjust NAT config and listen port when role/mode changes
watch([() => formData.value.role, () => formData.value.mode], ([newRole, newMode], [oldRole, oldMode]) => {
  // Adjust NAT config
  if (natEnabled.value) {
    formData.value.natConfig.enableIPv4NAT = true
  } else {
    formData.value.natConfig.enableIPv4NAT = false
    formData.value.natConfig.enableIPv6NAT = false
  }

  // Adjust listen port for mode changes
  if (newMode !== oldMode) {
    if (newMode === 'client') {
      formData.value.listenPort = 0
    } else if (formData.value.listenPort === 0) {
      formData.value.listenPort = 51820
    }
  }
})

// Reactive validation watchers - validate fields as user types
// This ensures validation happens consistently regardless of blur events
watch(() => formData.value.interfaceName, (newValue) => {
  if (newValue !== '') {
    errors.value.interfaceName = validateInterfaceName(newValue, props.initialData.interfaceName)
  }
})

watch(() => formData.value.listenPort, (newValue) => {
  errors.value.listenPort = validateListenPort(newValue, props.initialData.listenPort, props.initialData.interfaceName, formData.value.agentId)
})

// Re-validate port when agent changes (ports are agent-specific)
watch(() => formData.value.agentId, () => {
  if (formData.value.listenPort) {
    errors.value.listenPort = validateListenPort(formData.value.listenPort, props.initialData.listenPort, props.initialData.interfaceName, formData.value.agentId)
  }
  // Re-filter provider interfaces for the selected agent
  fetchOverlayProviderInterfaces()
})

watch(() => formData.value.address, (newValue) => {
  if (newValue !== '') {
    errors.value.address = validateIPv4Address(newValue, props.initialData.address)
  }
})

watch(() => formData.value.ipv6Address, (newValue) => {
  if (newValue !== '') {
    errors.value.ipv6Address = validateIPv6Address(newValue)
  } else {
    errors.value.ipv6Address = ''
  }
})

watch(() => formData.value.dns, (newValue) => {
  errors.value.dns = validateDNS(newValue)
})

watch(() => formData.value.mtu, (newValue) => {
  errors.value.mtu = validateMTU(newValue)
})

const closeModal = () => {
  emit('close')
}

// Overlay-clients role MUST link to a provider interface. Surfaced both
// as an inline error and as a submit-disable predicate.
const overlayProviderError = computed(() => {
  if (formData.value.role !== 'overlay_clients') return ''
  if (!formData.value.overlayProviderInterfaceId) {
    return 'Overlay clients must link to a provider interface.'
  }
  return ''
})

// Computed property for form validity (used to disable submit button)
const isFormValid = computed(() => {
  return formData.value.agentId &&
         formData.value.interfaceName &&
         formData.value.address &&
         !errors.value.interfaceName &&
         !errors.value.listenPort &&
         !errors.value.address &&
         !overlayProviderError.value
})

// Variant-switch warning state. Shown when an operator toggles
// obfuscation_enabled on/off on an existing (edit) interface. The agent
// has to tear down the old systemd unit and start the other variant
// (wg-quick@ vs awg-quick@), which briefly disconnects all connected
// peers. Confirm before submitting.
const showVariantSwitchWarning = ref(false)
const pendingSubmitData = ref(null)

// True when this modal is being used to EDIT an existing interface (vs
// CREATE a new one). Best signal: initialData has interfaceName matching
// the prefilled formData AND initialData has obfuscation_enabled defined.
const isEditMode = computed(() => {
  const init = props.initialData || {}
  return Boolean(init.interfaceName && init.obfuscation_enabled !== undefined)
})

// Tracks any obfuscation change that breaks existing peer .confs:
//   - obfuscation_enabled flipped on→off or off→on (interface variant
//     swap between wg-quick@ and awg-quick@)
//   - obfuscation_config tunnel-wide fields changed (H1-H4, S1-S4, I1-I5,
//     Jc/Jmin/Jmax) — per AmneziaWG spec these MUST match server and
//     ALL peers. Once the operator saves new values here the existing
//     peer .conf files become stale and must be re-downloaded + re-
//     imported in every peer's AmneziaWG client.
const variantWillSwitch = computed(() => {
  if (!isEditMode.value) return false
  const initialObf = props.initialData?.obfuscation_enabled === true
  const currentObf = formData.value?.obfuscation?.obfuscation_enabled === true
  // On/off flip is the biggest break (peer client has to switch between
  // vanilla and AWG modes too).
  if (initialObf !== currentObf) return true
  // If obfuscation stays disabled, no AWG fields are in play either way.
  if (!currentObf) return false
  // Both sides enabled — compare the tunnel-wide config fields. Any
  // change breaks existing peer .confs.
  const a = props.initialData?.obfuscation_config || {}
  const b = formData.value?.obfuscation?.obfuscation_config || {}
  const fields = ['jc', 'jmin', 'jmax', 's1', 's2', 's3', 's4',
                  'h1', 'h2', 'h3', 'h4', 'i1', 'i2', 'i3', 'i4', 'i5']
  for (const f of fields) {
    if ((a[f] ?? null) !== (b[f] ?? null)) return true
  }
  return false
})

const handleSubmit = () => {

  // Check if agent is selected
  if (!formData.value.agentId) {
    return
  }

  // overlay_clients role requires a provider interface link — block
  // submit even if user bypasses the disabled-button (e.g., keyboard).
  if (overlayProviderError.value) {
    return
  }

  // Validate all fields before submission
  const isValid = validateAll({
    interfaceName: formData.value.interfaceName,
    listenPort: formData.value.listenPort,
    address: formData.value.address,
    dns: formData.value.dns,
    agentId: formData.value.agentId
  }, {
    interfaceName: props.initialData.interfaceName,
    listenPort: props.initialData.listenPort,
    address: props.initialData.address
  })


  if (!isValid) {
    return
  }

  // Validate IPv6 if provided
  if (formData.value.ipv6Address) {
    const ipv6Error = validateIPv6Address(formData.value.ipv6Address)
    if (ipv6Error) {
      errors.value.ipv6Address = ipv6Error
      return
    }
  }

  // Parse DNS servers from comma-separated string
  const dnsServers = formData.value.dns
    ? formData.value.dns.split(',').map(s => s.trim()).filter(s => s)
    : []

  // Build address array with IPv4 and optionally IPv6
  const addresses = [formData.value.address]
  if (formData.value.ipv6Address) {
    addresses.push(formData.value.ipv6Address)
  }

  // Build submission data
  const submitData = {
    agent_id: formData.value.agentId,
    interface_name: formData.value.interfaceName,
    interface_role: formData.value.role,
    interface_mode: formData.value.mode,
    listen_port: formData.value.listenPort,
    address: addresses,
    dns: dnsServers,
    mtu: formData.value.mtu,
    nat_config: natEnabled.value ? {
      enable_ipv4_nat: formData.value.natConfig.enableIPv4NAT,
      enable_ipv6_nat: formData.value.natConfig.enableIPv6NAT
    } : {
      enable_ipv4_nat: false,
      enable_ipv6_nat: false
    },
    // Advanced options
    fw_mark: formData.value.fwMark || 0,
    table: formData.value.table || 'auto',
    description: formData.value.description || '',
    autostart: formData.value.autostart,
    pre_up: formData.value.preUp || '',
    post_up: formData.value.postUp || '',
    pre_down: formData.value.preDown || '',
    post_down: formData.value.postDown || '',
    // AmneziaWG (DPI bypass) — flat per gateway API contract. Defensive
    // optional-chaining: formData.value.obfuscation should always be an
    // object (initialised from props.initialData and managed by the
    // ObfuscationSection's v-model), but race conditions during modal
    // mount/unmount or watcher-driven resets have shown undefined here.
    // Treat undefined as "obfuscation off" (safe default).
    obfuscation_enabled: formData.value.obfuscation?.obfuscation_enabled || false,
    obfuscation_config: formData.value.obfuscation?.obfuscation_config || null,
  }

  // Add overlay provider configuration if overlay_clients role
  if (formData.value.role === 'overlay_clients') {
    const selectedProvider = overlayProviderInterfaces.value.find(
      i => i.id === formData.value.overlayProviderInterfaceId
    )
    submitData.overlay_provider_interface_id = formData.value.overlayProviderInterfaceId
    submitData.overlay_provider_vpn_type = selectedProvider?.vpn_type || null
    submitData.overlay_routing_policy = formData.value.overlayRoutingPolicy
  }

  // If this is an EDIT and the obfuscation variant has flipped, show the
  // confirmation dialog instead of submitting immediately. The agent will
  // tear down the active systemd unit and switch wg-quick@ <-> awg-quick@,
  // which briefly disconnects all connected peers.
  if (variantWillSwitch.value) {
    pendingSubmitData.value = submitData
    showVariantSwitchWarning.value = true
    return
  }

  emit('submit', submitData)
  closeModal()
}

// Called when the operator confirms the variant switch.
const confirmVariantSwitch = () => {
  if (pendingSubmitData.value) {
    emit('submit', pendingSubmitData.value)
    pendingSubmitData.value = null
  }
  showVariantSwitchWarning.value = false
  closeModal()
}

// Called when the operator cancels the variant switch. Modal stays open
// so the user can fix the toggle.
const cancelVariantSwitch = () => {
  pendingSubmitData.value = null
  showVariantSwitchWarning.value = false
}
</script>
