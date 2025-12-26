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
        <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-5xl sm:p-6">
              <!-- Header -->
              <div class="sm:flex sm:items-start mb-6">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/20 sm:mx-0 sm:h-10 sm:w-10">
                  <Cog6ToothIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left w-full">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                    Advanced Interface Configuration
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-gray-500 dark:text-gray-400">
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
                      <label for="agent-select" class="block text-sm font-medium text-gray-900 dark:text-white">
                        Target Agent
                      </label>
                      <Menu as="div" class="relative mt-1">
                        <MenuButton class="relative w-full cursor-pointer rounded-md bg-white dark:bg-gray-700 py-2 pl-3 pr-10 text-left shadow-sm border border-border focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm">
                          <span class="block truncate text-gray-900 dark:text-white">
                            {{ formData.agentId || 'Select an agent' }}
                          </span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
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
                          <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-for="agent in agents" :key="agent" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.agentId = agent"
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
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
                      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        Select the agent where this interface will be created
                      </p>
                    </div>

                    <!-- Interface Name -->
                    <div>
                      <label for="interface-name" class="block text-sm font-medium text-gray-900 dark:text-white">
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
                            ? 'border-error-300 dark:border-error-600 text-error-900 dark:text-error-300 placeholder-red-300 dark:placeholder-red-500 focus:border-error-500'
                            : 'border-border bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-primary-500'
                        ]"
                        placeholder="wg0"
                        @blur="errors.interfaceName = validateInterfaceName(formData.interfaceName)"
                      />
                      <p v-if="errors.interfaceName" class="mt-1 text-sm text-error-600 dark:text-error-400">
                        {{ errors.interfaceName }}
                      </p>
                      <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        WireGuard interface name (e.g., wg0, wg1). Suggested: {{ suggestedName }}
                      </p>
                    </div>

                    <!-- Listen Port -->
                    <div>
                      <label for="listen-port-col1" class="block text-sm font-medium text-gray-900 dark:text-white">
                        Listen Port
                      </label>
                      <div class="relative mt-1">
                        <input
                          id="listen-port-col1"
                          v-model.number="formData.listenPort"
                          type="number"
                          min="0"
                          max="65535"
                          :class="[
                            'block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm pr-10 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none',
                            errors.listenPort
                              ? 'border-error-300 dark:border-error-600 text-error-900 dark:text-error-300 focus:border-error-500'
                              : 'border-border bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-primary-500'
                          ]"
                          placeholder="51820"
                          @blur="errors.listenPort = validateListenPort(formData.listenPort, props.initialData.listenPort, props.initialData.interfaceName)"
                        />
                        <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                          <button
                            type="button"
                            @click="formData.listenPort = Math.min(65535, (formData.listenPort || 0) + 1)"
                            class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 rounded-tr-md flex items-center justify-center flex-1"
                          >
                            <ChevronUpIcon class="h-3 w-3 text-gray-400" />
                          </button>
                          <button
                            type="button"
                            @click="formData.listenPort = Math.max(0, (formData.listenPort || 0) - 1)"
                            class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 rounded-br-md flex items-center justify-center flex-1 border-t border-border"
                          >
                            <ChevronDownIcon class="h-3 w-3 text-gray-400" />
                          </button>
                        </div>
                      </div>
                      <p v-if="errors.listenPort" class="mt-1 text-sm text-error-600 dark:text-error-400">
                        {{ errors.listenPort }}
                      </p>
                      <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        Suggested: {{ suggestedPort }}
                      </p>
                    </div>

                    <!-- MTU -->
                    <div>
                      <label for="mtu-col1" class="block text-sm font-medium text-gray-900 dark:text-white">
                        MTU
                      </label>
                      <div class="relative mt-1">
                        <input
                          id="mtu-col1"
                          v-model.number="formData.mtu"
                          type="number"
                          min="1280"
                          max="9000"
                          :class="[
                            'block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm pr-10 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none',
                            errors.mtu
                              ? 'border-error-300 dark:border-error-600 text-error-900 dark:text-error-300 focus:border-error-500'
                              : 'border-border bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-primary-500'
                          ]"
                          placeholder="1420"
                          @blur="errors.mtu = validateMTU(formData.mtu)"
                        />
                        <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                          <button
                            type="button"
                            @click="formData.mtu = Math.min(9000, (formData.mtu || 1420) + 10)"
                            class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 rounded-tr-md flex items-center justify-center flex-1"
                          >
                            <ChevronUpIcon class="h-3 w-3 text-gray-400" />
                          </button>
                          <button
                            type="button"
                            @click="formData.mtu = Math.max(1280, (formData.mtu || 1420) - 10)"
                            class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 rounded-br-md flex items-center justify-center flex-1 border-t border-border"
                          >
                            <ChevronDownIcon class="h-3 w-3 text-gray-400" />
                          </button>
                        </div>
                      </div>
                      <p v-if="errors.mtu" class="mt-1 text-sm text-error-600 dark:text-error-400">
                        {{ errors.mtu }}
                      </p>
                      <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        Default: 1420 (range: 1280-9000)
                      </p>
                    </div>
                  </div>

                  <!-- Column 2: Interface Role Selection -->
                  <div>
                  <label class="text-base font-semibold text-gray-900 dark:text-white">Interface Role</label>
                  <p class="text-sm text-gray-500 dark:text-gray-400 mb-3">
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
                            class="h-4 w-4 border-gray-300 text-primary-600 focus:ring-primary-600"
                          />
                        </div>
                        <div class="ml-3 flex-1">
                          <label :for="role.id" class="block text-sm font-medium text-gray-900 dark:text-white cursor-pointer">
                            {{ role.name }}
                          </label>
                          <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                            {{ role.description }}
                          </p>
                          <div class="mt-2 flex items-center gap-2">
                            <span
                              v-if="role.natBehavior === 'always'"
                              class="inline-flex items-center rounded-md bg-success-50 dark:bg-success-900/20 px-2 py-1 text-xs font-medium text-success-700 dark:text-success-400 ring-1 ring-inset ring-green-600/20 dark:ring-green-500/20"
                            >
                              <CheckCircleIcon class="h-3 w-3 mr-1" />
                              Always NAT
                            </span>
                            <span
                              v-else-if="role.natBehavior === 'never'"
                              class="inline-flex items-center rounded-md bg-surface-secondary px-2 py-1 text-xs font-medium text-gray-700 dark:text-gray-300 ring-1 ring-inset ring-gray-600/20 dark:ring-gray-500/20"
                            >
                              <XCircleIcon class="h-3 w-3 mr-1" />
                              No NAT
                            </span>
                            <span
                              v-else-if="role.natBehavior === 'selective'"
                              class="inline-flex items-center rounded-md bg-info-50 dark:bg-info-900/20 px-2 py-1 text-xs font-medium text-info-700 dark:text-info-400 ring-1 ring-inset ring-blue-600/20 dark:ring-blue-500/20"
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
                        v-model="formData.overlayProviderInterfaceId"
                        class="mt-1 block w-full rounded-md border-border bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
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
                        v-model="formData.overlayRoutingPolicy"
                        class="mt-1 block w-full rounded-md border-border bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                      >
                        <option v-for="policy in overlayRoutingPolicies" :key="policy.id" :value="policy.id">
                          {{ policy.name }}
                        </option>
                      </select>
                      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        {{ overlayRoutingPolicies.find(p => p.id === formData.overlayRoutingPolicy)?.description }}
                      </p>
                    </div>

                    <div v-if="overlayProviderInterfaces.length === 0" class="text-sm text-warning-600 dark:text-warning-400 flex items-center gap-2">
                      <XCircleIcon class="h-4 w-4" />
                      No overlay provider interfaces found. Create a WireGuard or OpenVPN interface with overlay_providers role first.
                    </div>
                  </div>
                  </div>

                  <!-- Column 3: Interface Mode Selection & NAT -->
                  <div class="space-y-4">
                  <label class="text-base font-semibold text-gray-900 dark:text-white">Interface Mode</label>
                  <p class="text-sm text-gray-500 dark:text-gray-400 mb-3">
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
                            class="h-4 w-4 border-gray-300 text-primary-600 focus:ring-primary-600"
                          />
                        </div>
                        <div class="ml-3 flex-1">
                          <label :for="mode.id" class="block text-sm font-medium text-gray-900 dark:text-white cursor-pointer">
                            {{ mode.name }}
                          </label>
                          <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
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
                          <h4 class="text-sm font-medium text-gray-900 dark:text-white">NAT Configuration</h4>
                          <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                            {{ natConfigDescription }}
                          </p>
                        </div>
                        <span
                          class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset"
                          :class="natEnabled ? 'bg-success-50 dark:bg-success-900/20 text-success-700 dark:text-success-400 ring-green-600/20 dark:ring-green-500/20' : 'bg-surface-secondary text-gray-700 dark:text-gray-300 ring-gray-600/20 dark:ring-gray-500/20'"
                        >
                          {{ natEnabled ? 'Enabled' : 'Disabled' }}
                        </span>
                      </div>

                      <div v-if="natEnabled" class="space-y-3">
                        <div class="flex items-center justify-between">
                          <label for="ipv4-nat" class="text-sm font-medium text-gray-900 dark:text-white">
                            IPv4 NAT
                          </label>
                          <button
                            type="button"
                            :class="[
                              formData.natConfig.enableIPv4NAT ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700',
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
                          <label for="ipv6-nat" class="text-sm font-medium text-gray-900 dark:text-white">
                            IPv6 NAT
                          </label>
                          <button
                            type="button"
                            :class="[
                              formData.natConfig.enableIPv6NAT ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700',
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
                  <h4 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Network Addresses</h4>
                  <div class="grid grid-cols-1 md:grid-cols-3 gap-4">

                  <!-- IPv4 Address -->
                  <div>
                    <label for="ipv4-address" class="block text-sm font-medium text-gray-900 dark:text-white">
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
                          ? 'border-error-300 dark:border-error-600 text-error-900 dark:text-error-300 placeholder-red-300 dark:placeholder-red-500 focus:border-error-500'
                          : 'border-border bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-primary-500'
                      ]"
                      placeholder="10.8.0.1/24"
                      @blur="errors.address = validateIPv4Address(formData.address)"
                    />
                    <p v-if="errors.address" class="mt-1 text-sm text-error-600 dark:text-error-400">
                      {{ errors.address }}
                    </p>
                    <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      VPN IPv4 address with CIDR notation
                    </p>
                  </div>

                  <!-- IPv6 Address -->
                  <div>
                    <label for="ipv6-address" class="block text-sm font-medium text-gray-900 dark:text-white">
                      IPv6 Address <span class="text-gray-500 text-xs">(Optional)</span>
                    </label>
                    <input
                      id="ipv6-address"
                      v-model="formData.ipv6Address"
                      type="text"
                      :class="[
                        'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm',
                        errors.ipv6Address
                          ? 'border-error-300 dark:border-error-600 text-error-900 dark:text-error-300 placeholder-red-300 dark:placeholder-red-500 focus:border-error-500'
                          : 'border-border bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-primary-500'
                      ]"
                      placeholder="fd00:cafe::/64"
                      @blur="errors.ipv6Address = formData.ipv6Address ? validateIPv6Address(formData.ipv6Address) : ''"
                    />
                    <p v-if="errors.ipv6Address" class="mt-1 text-sm text-error-600 dark:text-error-400">
                      {{ errors.ipv6Address }}
                    </p>
                    <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      Private IPv6 address range for dual-stack VPN (e.g., fd00::/64)
                    </p>
                  </div>

                  <!-- DNS Servers -->
                  <div>
                    <label for="dns-servers" class="block text-sm font-medium text-gray-900 dark:text-white">
                      DNS Servers (Optional)
                    </label>
                    <input
                      id="dns-servers"
                      v-model="formData.dns"
                      type="text"
                      :class="[
                        'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm',
                        errors.dns
                          ? 'border-error-300 dark:border-error-600 text-error-900 dark:text-error-300 placeholder-red-300 dark:placeholder-red-500 focus:border-error-500'
                          : 'border-border bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-primary-500'
                      ]"
                      placeholder="1.1.1.1, 8.8.8.8"
                      @blur="errors.dns = validateDNS(formData.dns)"
                    />
                    <p v-if="errors.dns" class="mt-1 text-sm text-error-600 dark:text-error-400">
                      {{ errors.dns }}
                    </p>
                    <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      Comma-separated DNS server IPs
                    </p>
                  </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="mt-6 flex gap-3 justify-end border-t border-border pt-6">
                  <button
                    type="button"
                    class="rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600"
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
                        : 'bg-gray-400 dark:bg-gray-600 cursor-not-allowed'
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
  CheckIcon
} from '@heroicons/vue/24/outline'
import { useInterfaceValidation } from '@/composables/useInterfaceValidation.js'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  agents: {
    type: Array,
    required: true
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

// Initialize validation composable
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
} = useInterfaceValidation(existingInterfacesRef)

const emit = defineEmits(['close', 'submit'])

// Suggest available values on mount
const suggestedPort = computed(() => suggestAvailablePort())
const suggestedName = computed(() => suggestAvailableInterfaceName())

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
  overlayRoutingPolicy: props.initialData.overlayRoutingPolicy || 'lowest_latency'
})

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
      console.log('[InterfaceRoleModeModal] Modal opened, props.initialData:', data)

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
        overlayRoutingPolicy: data.overlayRoutingPolicy || 'lowest_latency'
      }

      console.log('[InterfaceRoleModeModal] formData set to:', formData.value)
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

    overlayProviderInterfaces.value = allProviders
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
  errors.value.listenPort = validateListenPort(newValue, props.initialData.listenPort, props.initialData.interfaceName)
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

// Computed property for form validity (used to disable submit button)
const isFormValid = computed(() => {
  return formData.value.agentId &&
         formData.value.interfaceName &&
         formData.value.address &&
         !errors.value.interfaceName &&
         !errors.value.listenPort &&
         !errors.value.address
})

const handleSubmit = () => {
  // Check if agent is selected
  if (!formData.value.agentId) {
    console.log('No agent selected')
    return
  }

  // Validate all fields before submission
  const isValid = validateAll({
    interfaceName: formData.value.interfaceName,
    listenPort: formData.value.listenPort,
    address: formData.value.address,
    dns: formData.value.dns
  })

  if (!isValid) {
    console.log('Validation failed:', errors.value)
    return
  }

  // Validate IPv6 if provided
  if (formData.value.ipv6Address) {
    const ipv6Error = validateIPv6Address(formData.value.ipv6Address)
    if (ipv6Error) {
      errors.value.ipv6Address = ipv6Error
      console.log('IPv6 validation failed:', ipv6Error)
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
    }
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

  emit('submit', submitData)
  closeModal()
}
</script>
