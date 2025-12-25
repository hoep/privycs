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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl">
              <!-- Progress Bar -->
              <div class="bg-white dark:bg-gray-800 px-4 py-5 border-b border-gray-200 dark:border-gray-700 sm:px-6">
                <nav aria-label="Progress">
                  <ol role="list" class="flex items-center">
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
                          <div class="h-0.5 w-full bg-gray-200 dark:bg-gray-700" />
                        </div>
                        <div class="relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-primary-600 bg-white dark:bg-gray-800" aria-current="step">
                          <span class="h-2.5 w-2.5 rounded-full bg-primary-600" aria-hidden="true" />
                          <span class="sr-only">{{ step.name }}</span>
                        </div>
                      </template>
                      <template v-else>
                        <div class="absolute inset-0 flex items-center" aria-hidden="true">
                          <div class="h-0.5 w-full bg-gray-200 dark:bg-gray-700" />
                        </div>
                        <div class="group relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 hover:border-gray-400">
                          <span class="h-2.5 w-2.5 rounded-full bg-transparent group-hover:bg-gray-300" aria-hidden="true" />
                          <span class="sr-only">{{ step.name }}</span>
                        </div>
                      </template>
                      <span class="absolute -bottom-6 left-1/2 -translate-x-1/2 text-xs font-medium text-gray-500 dark:text-gray-400 whitespace-nowrap">
                        {{ step.name }}
                      </span>
                    </li>
                  </ol>
                </nav>
              </div>

              <!-- Step Content -->
              <div class="px-4 py-6 sm:px-6">
                <!-- Step 1: Use Case Selection -->
                <div v-if="currentStep === 0" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
                      What do you want to achieve?
                    </h3>
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                      Select your primary use case to help us configure the interface correctly.
                    </p>
                  </div>

                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div
                      v-for="useCase in useCases"
                      :key="useCase.id"
                      class="relative flex cursor-pointer rounded-lg border p-4 hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
                      :class="[
                        wizardData.useCase === useCase.id
                          ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                          : 'border-gray-300 dark:border-gray-600'
                      ]"
                      @click="selectUseCase(useCase.id)"
                    >
                      <div class="flex flex-1 flex-col">
                        <div class="flex items-center">
                          <component :is="useCase.icon" class="h-6 w-6 text-primary-600 dark:text-primary-400 mr-3" />
                          <span class="block text-sm font-medium text-gray-900 dark:text-white">
                            {{ useCase.title }}
                          </span>
                        </div>
                        <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
                          {{ useCase.description }}
                        </p>
                        <div class="mt-3">
                          <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset"
                            :class="useCase.badgeClass"
                          >
                            {{ useCase.badge }}
                          </span>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 2: Configuration Explanation -->
                <div v-if="currentStep === 1" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
                      Recommended Configuration
                    </h3>
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                      Based on your use case, we recommend the following configuration. You can adjust these settings if needed.
                    </p>
                  </div>

                  <!-- Manual Role Selection -->
                  <div>
                    <label class="block text-sm font-medium text-gray-900 dark:text-white mb-3">
                      Interface Role
                    </label>
                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                      <div
                        v-for="role in roles"
                        :key="role.id"
                        class="relative flex cursor-pointer rounded-lg border p-3 hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
                        :class="[
                          wizardData.role === role.id
                            ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-gray-300 dark:border-gray-600'
                        ]"
                        @click="wizardData.role = role.id"
                      >
                        <div class="flex flex-1 flex-col">
                          <span class="block text-sm font-medium text-gray-900 dark:text-white">
                            {{ role.name }}
                          </span>
                          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                            {{ role.description }}
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Manual Mode Selection -->
                  <div>
                    <label class="block text-sm font-medium text-gray-900 dark:text-white mb-3">
                      Interface Mode
                    </label>
                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                      <div
                        v-for="mode in modes"
                        :key="mode.id"
                        class="relative flex cursor-pointer rounded-lg border p-3 hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
                        :class="[
                          wizardData.mode === mode.id
                            ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-gray-300 dark:border-gray-600'
                        ]"
                        @click="selectMode(mode.id)"
                      >
                        <div class="flex flex-1 flex-col">
                          <span class="block text-sm font-medium text-gray-900 dark:text-white">
                            {{ mode.name }}
                          </span>
                          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                            {{ mode.description }}
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Configuration Summary -->
                  <div class="rounded-lg border-2 border-primary-200 dark:border-primary-800 bg-primary-50 dark:bg-primary-900/20 p-6">
                    <div class="space-y-4">
                      <div>
                        <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-2">
                          Selected Configuration
                        </h4>
                        <p class="text-sm text-gray-600 dark:text-gray-300">
                          Role: {{ recommendedConfig.roleName }} | Mode: {{ recommendedConfig.modeName }}
                        </p>
                      </div>

                      <div class="border-t border-primary-200 dark:border-primary-800 pt-4">
                        <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-2">
                          NAT Configuration: {{ recommendedConfig.natStatus }}
                        </h4>
                        <p class="text-sm text-gray-600 dark:text-gray-300">
                          {{ recommendedConfig.natExplanation }}
                        </p>
                      </div>
                    </div>
                  </div>

                  <div class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4">
                    <div class="flex">
                      <InformationCircleIcon class="h-5 w-5 text-info-600 dark:text-info-400 mr-3 flex-shrink-0 mt-0.5" />
                      <div>
                        <h5 class="text-sm font-medium text-info-900 dark:text-info-300 mb-1">
                          What this means:
                        </h5>
                        <ul class="text-sm text-info-700 dark:text-info-400 space-y-1 list-disc list-inside">
                          <li v-for="point in recommendedConfig.keyPoints" :key="point">
                            {{ point }}
                          </li>
                        </ul>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 3: Network Configuration -->
                <div v-if="currentStep === 2" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
                      Network Configuration
                    </h3>
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                      Configure the network settings for your interface.
                    </p>
                  </div>

                  <div class="space-y-4">
                    <!-- Agent Selection -->
                    <div>
                      <label for="agent-select" class="block text-sm font-medium text-gray-900 dark:text-white">
                        Target Agent
                      </label>
                      <Menu as="div" class="relative mt-1">
                        <MenuButton class="relative w-full cursor-pointer rounded-md bg-white dark:bg-gray-700 py-2 pl-3 pr-10 text-left shadow-sm border border-gray-300 dark:border-gray-600 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm">
                          <span class="block truncate text-gray-900 dark:text-white">
                            {{ wizardData.agentId || 'Select an agent' }}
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
                                @click="wizardData.agentId = agent"
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                                  'relative cursor-pointer select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                <span :class="[wizardData.agentId === agent ? 'font-semibold' : 'font-normal', 'block truncate']">
                                  {{ agent }}
                                </span>
                                <span
                                  v-if="wizardData.agentId === agent"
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

                    <div>
                      <label for="interface-name" class="block text-sm font-medium text-gray-900 dark:text-white">
                        Interface Name
                      </label>
                      <input
                        id="interface-name"
                        v-model="wizardData.interfaceName"
                        type="text"
                        placeholder="wg0"
                        :class="[
                          'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm',
                          wizardErrors.interfaceName
                            ? 'border-error-300 dark:border-error-700 bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-error-500 dark:focus:border-error-600'
                            : 'border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-primary-500'
                        ]"
                        @blur="wizardErrors.interfaceName = validateInterfaceName(wizardData.interfaceName)"
                      />
                      <p v-if="!wizardErrors.interfaceName" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        {{ suggestAvailableInterfaceName() ? `Suggested: ${suggestAvailableInterfaceName()}` : 'Example: wg0, wg1, vpn0' }}
                      </p>
                      <p v-else class="mt-1 text-xs text-error-600 dark:text-error-400">
                        {{ wizardErrors.interfaceName }}
                      </p>
                    </div>

                    <div>
                      <label for="listen-port" class="block text-sm font-medium text-gray-900 dark:text-white">
                        Listen Port
                      </label>
                      <div class="relative mt-1">
                        <input
                          id="listen-port"
                          v-model.number="wizardData.listenPort"
                          type="number"
                          placeholder="51820"
                          :disabled="wizardData.mode === 'client'"
                          :class="[
                            'block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm pr-10 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none',
                            wizardData.mode === 'client'
                              ? 'bg-gray-100 dark:bg-gray-800 text-gray-500 border-gray-300 dark:border-gray-600'
                              : wizardErrors.listenPort
                                ? 'border-error-300 dark:border-error-700 bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-error-500 dark:focus:border-error-600'
                                : 'border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-primary-500'
                          ]"
                          @blur="wizardErrors.listenPort = validateListenPort(wizardData.listenPort)"
                        />
                        <div v-if="wizardData.mode !== 'client'" class="absolute inset-y-0 right-0 flex flex-col border-l border-gray-300 dark:border-gray-600">
                          <button
                            type="button"
                            @click="wizardData.listenPort = Math.min(65535, (wizardData.listenPort || 0) + 1)"
                            class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 rounded-tr-md flex items-center justify-center flex-1"
                          >
                            <ChevronUpIcon class="h-3 w-3 text-gray-400" />
                          </button>
                          <button
                            type="button"
                            @click="wizardData.listenPort = Math.max(0, (wizardData.listenPort || 0) - 1)"
                            class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 rounded-br-md flex items-center justify-center flex-1 border-t border-gray-300 dark:border-gray-600"
                          >
                            <ChevronDownIcon class="h-3 w-3 text-gray-400" />
                          </button>
                        </div>
                      </div>
                      <p v-if="!wizardErrors.listenPort" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        {{ wizardData.mode === 'client' ? 'Not required for client mode' : `Suggested: ${suggestedPort}` }}
                      </p>
                      <p v-else class="mt-1 text-xs text-error-600 dark:text-error-400">
                        {{ wizardErrors.listenPort }}
                      </p>
                    </div>

                    <div>
                      <label for="ipv4-address" class="block text-sm font-medium text-gray-900 dark:text-white">
                        IPv4 Interface Address (CIDR)
                      </label>
                      <input
                        id="ipv4-address"
                        v-model="wizardData.ipv4Address"
                        type="text"
                        placeholder="10.8.0.1/24"
                        :class="[
                          'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm',
                          wizardErrors.ipv4Address
                            ? 'border-error-300 dark:border-error-700 bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-error-500 dark:focus:border-error-600'
                            : 'border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-primary-500'
                        ]"
                        @blur="wizardErrors.ipv4Address = validateIPv4Address(wizardData.ipv4Address)"
                      />
                      <p v-if="!wizardErrors.ipv4Address" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        Private IPv4 address range for the VPN network
                      </p>
                      <p v-else class="mt-1 text-xs text-error-600 dark:text-error-400">
                        {{ wizardErrors.ipv4Address }}
                      </p>
                    </div>

                    <div>
                      <label for="ipv6-address" class="block text-sm font-medium text-gray-900 dark:text-white">
                        IPv6 Interface Address (CIDR) <span class="text-gray-500 text-xs">(Optional)</span>
                      </label>
                      <input
                        id="ipv6-address"
                        v-model="wizardData.ipv6Address"
                        type="text"
                        placeholder="fd00:cafe::/64"
                        :class="[
                          'mt-1 block w-full rounded-md shadow-sm focus:ring-primary-500 sm:text-sm',
                          wizardErrors.ipv6Address
                            ? 'border-error-300 dark:border-error-700 bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-error-500 dark:focus:border-error-600'
                            : 'border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:border-primary-500'
                        ]"
                        @blur="wizardErrors.ipv6Address = wizardData.ipv6Address ? validateIPv6Address(wizardData.ipv6Address) : ''"
                      />
                      <p v-if="!wizardErrors.ipv6Address" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        Private IPv6 address range for dual-stack VPN (e.g., fd00::/64)
                      </p>
                      <p v-else class="mt-1 text-xs text-error-600 dark:text-error-400">
                        {{ wizardErrors.ipv6Address }}
                      </p>
                    </div>

                    <div>
                      <label for="mtu" class="block text-sm font-medium text-gray-900 dark:text-white">
                        MTU (Maximum Transmission Unit)
                      </label>
                      <div class="relative mt-1">
                        <input
                          id="mtu"
                          v-model.number="wizardData.mtu"
                          type="number"
                          min="1280"
                          max="9000"
                          placeholder="1420"
                          class="block w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm pr-10 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                        />
                        <div class="absolute inset-y-0 right-0 flex flex-col border-l border-gray-300 dark:border-gray-600">
                          <button
                            type="button"
                            @click="wizardData.mtu = Math.min(9000, (wizardData.mtu || 1420) + 10)"
                            class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 rounded-tr-md flex items-center justify-center flex-1"
                          >
                            <ChevronUpIcon class="h-3 w-3 text-gray-400" />
                          </button>
                          <button
                            type="button"
                            @click="wizardData.mtu = Math.max(1280, (wizardData.mtu || 1420) - 10)"
                            class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 rounded-br-md flex items-center justify-center flex-1 border-t border-gray-300 dark:border-gray-600"
                          >
                            <ChevronDownIcon class="h-3 w-3 text-gray-400" />
                          </button>
                        </div>
                      </div>
                      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        Recommended: 1420 bytes (range: 1280-9000)
                      </p>
                    </div>
                  </div>
                </div>

                <!-- Step 4 (overlay-provider only): Provider Import -->
                <div v-if="currentStep === 3 && wizardData.role === 'overlay-provider'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
                      Overlay Providers
                    </h3>
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                      Configure external VPN providers for multi-hop routing. Add at least one provider.
                    </p>
                  </div>

                  <!-- Provider List Placeholder -->
                  <div class="rounded-lg border-2 border-dashed border-gray-300 dark:border-gray-600 p-6 text-center">
                    <ShareIcon class="mx-auto h-12 w-12 text-gray-400" />
                    <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No providers configured</h3>
                    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                      Overlay provider management will be available in the full implementation.
                    </p>
                    <div class="mt-4">
                      <button
                        type="button"
                        class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
                        @click="wizardData.overlayProviders = [{id: 'placeholder', name: 'Example Provider', country: 'US'}]"
                      >
                        Add Placeholder Provider
                      </button>
                    </div>
                  </div>

                  <!-- Selected Providers -->
                  <div v-if="wizardData.overlayProviders.length > 0" class="space-y-2">
                    <h4 class="text-sm font-medium text-gray-900 dark:text-white">Selected Providers</h4>
                    <div class="space-y-2">
                      <div
                        v-for="provider in wizardData.overlayProviders"
                        :key="provider.id"
                        class="flex items-center justify-between rounded-lg border border-gray-200 dark:border-gray-700 p-3"
                      >
                        <div>
                          <p class="text-sm font-medium text-gray-900 dark:text-white">{{ provider.name }}</p>
                          <p class="text-xs text-gray-500 dark:text-gray-400">{{ provider.country }}</p>
                        </div>
                        <button
                          type="button"
                          @click="wizardData.overlayProviders = []"
                          class="text-error-600 hover:text-error-800 dark:text-error-400 dark:hover:text-error-300 text-sm"
                        >
                          Remove
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 5 (overlay-provider only): Routing Policy -->
                <div v-if="currentStep === 4 && wizardData.role === 'overlay-provider'" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
                      Routing Policy
                    </h3>
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                      Configure how providers are selected for routing your traffic.
                    </p>
                  </div>

                  <!-- Selection Strategy -->
                  <div>
                    <label class="block text-sm font-medium text-gray-900 dark:text-white mb-3">
                      Selection Strategy
                    </label>
                    <div class="space-y-2">
                      <div
                        v-for="strategy in ['manual', 'lowest_latency', 'country_preference', 'round_robin', 'random']"
                        :key="strategy"
                        class="relative flex cursor-pointer rounded-lg border p-3 hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
                        :class="[
                          wizardData.routingPolicy.selectionStrategy === strategy
                            ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-gray-300 dark:border-gray-600'
                        ]"
                        @click="wizardData.routingPolicy.selectionStrategy = strategy"
                      >
                        <div class="flex flex-1 items-center justify-between">
                          <span class="text-sm font-medium text-gray-900 dark:text-white capitalize">
                            {{ strategy.replace('_', ' ') }}
                          </span>
                          <CheckIcon
                            v-if="wizardData.routingPolicy.selectionStrategy === strategy"
                            class="h-5 w-5 text-primary-600 dark:text-primary-400"
                          />
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Rotation Interval -->
                  <div>
                    <label for="rotation-interval" class="block text-sm font-medium text-gray-900 dark:text-white">
                      Rotation Interval (minutes, 0 = disabled)
                    </label>
                    <input
                      id="rotation-interval"
                      v-model.number="wizardData.routingPolicy.rotationIntervalMinutes"
                      type="number"
                      min="0"
                      max="1440"
                      placeholder="0"
                      class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                    />
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      Automatically rotate providers every N minutes (0 to disable)
                    </p>
                  </div>
                </div>

                <!-- Review Step (always last) -->
                <div v-if="currentStep === steps.length - 1" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
                      Review Configuration
                    </h3>
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                      Please review your configuration before creating the interface.
                    </p>
                  </div>

                  <div class="rounded-lg border border-gray-200 dark:border-gray-700 overflow-hidden">
                    <dl class="divide-y divide-gray-200 dark:divide-gray-700">
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-gray-50 dark:bg-gray-700/50">
                        <dt class="text-sm font-medium text-gray-900 dark:text-white">
                          Use Case
                        </dt>
                        <dd class="mt-1 text-sm text-gray-700 dark:text-gray-300 sm:col-span-2 sm:mt-0">
                          {{ useCases.find(uc => uc.id === wizardData.useCase)?.title }}
                        </dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-gray-900 dark:text-white">
                          Target Agent
                        </dt>
                        <dd class="mt-1 text-sm text-gray-700 dark:text-gray-300 sm:col-span-2 sm:mt-0">
                          {{ wizardData.agentId }}
                        </dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-gray-50 dark:bg-gray-700/50">
                        <dt class="text-sm font-medium text-gray-900 dark:text-white">
                          Interface Role
                        </dt>
                        <dd class="mt-1 text-sm text-gray-700 dark:text-gray-300 sm:col-span-2 sm:mt-0">
                          {{ recommendedConfig.roleName }}
                        </dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-gray-50 dark:bg-gray-700/50">
                        <dt class="text-sm font-medium text-gray-900 dark:text-white">
                          Interface Mode
                        </dt>
                        <dd class="mt-1 text-sm text-gray-700 dark:text-gray-300 sm:col-span-2 sm:mt-0">
                          {{ recommendedConfig.modeName }}
                        </dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-gray-900 dark:text-white">
                          Interface Name
                        </dt>
                        <dd class="mt-1 text-sm text-gray-700 dark:text-gray-300 sm:col-span-2 sm:mt-0">
                          {{ wizardData.interfaceName }}
                        </dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-gray-50 dark:bg-gray-700/50">
                        <dt class="text-sm font-medium text-gray-900 dark:text-white">
                          Listen Port
                        </dt>
                        <dd class="mt-1 text-sm text-gray-700 dark:text-gray-300 sm:col-span-2 sm:mt-0">
                          {{ wizardData.listenPort || 'Not set (client mode)' }}
                        </dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-gray-900 dark:text-white">
                          IPv4 Address
                        </dt>
                        <dd class="mt-1 text-sm text-gray-700 dark:text-gray-300 sm:col-span-2 sm:mt-0">
                          {{ wizardData.ipv4Address }}
                        </dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-gray-50 dark:bg-gray-700/50" v-if="wizardData.ipv6Address">
                        <dt class="text-sm font-medium text-gray-900 dark:text-white">
                          IPv6 Address
                        </dt>
                        <dd class="mt-1 text-sm text-gray-700 dark:text-gray-300 sm:col-span-2 sm:mt-0">
                          {{ wizardData.ipv6Address }}
                        </dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6" :class="wizardData.ipv6Address ? '' : 'bg-gray-50 dark:bg-gray-700/50'">
                        <dt class="text-sm font-medium text-gray-900 dark:text-white">
                          MTU
                        </dt>
                        <dd class="mt-1 text-sm text-gray-700 dark:text-gray-300 sm:col-span-2 sm:mt-0">
                          {{ wizardData.mtu }} bytes
                        </dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-gray-50 dark:bg-gray-700/50">
                        <dt class="text-sm font-medium text-gray-900 dark:text-white">
                          NAT Status
                        </dt>
                        <dd class="mt-1 text-sm sm:col-span-2 sm:mt-0">
                          <span
                            class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset"
                            :class="recommendedConfig.natEnabled ? 'bg-success-50 dark:bg-success-900/20 text-success-700 dark:text-success-400 ring-success-600/20' : 'bg-gray-50 dark:bg-gray-700 text-gray-700 dark:text-gray-300 ring-gray-600/20'"
                          >
                            {{ recommendedConfig.natStatus }}
                          </span>
                        </dd>
                      </div>
                    </dl>
                  </div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="bg-gray-50 dark:bg-gray-700/50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6 gap-3">
                <button
                  v-if="currentStep < steps.length - 1"
                  type="button"
                  :disabled="!canProceed"
                  class="inline-flex w-full justify-center rounded-md px-3 py-2 text-sm font-semibold text-white shadow-sm sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                  :class="canProceed ? 'bg-primary-600 hover:bg-primary-500' : 'bg-gray-400'"
                  @click="nextStep"
                >
                  Continue
                </button>
                <button
                  v-else
                  type="button"
                  class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 sm:w-auto"
                  @click="completeWizard"
                >
                  Create Interface
                </button>
                <button
                  v-if="currentStep > 0"
                  type="button"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto"
                  @click="prevStep"
                >
                  Back
                </button>
                <button
                  type="button"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto"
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
import { ref, computed } from 'vue'
import { Dialog, DialogPanel, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  CheckIcon,
  InformationCircleIcon,
  GlobeAltIcon,
  ServerIcon,
  ShareIcon,
  ArrowsRightLeftIcon,
  ChevronDownIcon,
  ChevronUpIcon
} from '@heroicons/vue/24/outline'
import { useInterfaceValidation } from '@/composables/useInterfaceValidation.js'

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

const currentStep = ref(0)
// Dynamic steps based on interface role
// Dynamic steps - extra steps only for overlay-provider
const steps = computed(() => {
  const baseSteps = [
    { id: 'use-case', name: 'Use Case' },
    { id: 'config', name: 'Configuration' },
    { id: 'network', name: 'Network' }
  ]

  // Add overlay-specific steps ONLY for overlay-provider role
  if (wizardData.value.role === 'overlay-provider') {
    baseSteps.push(
      { id: 'providers', name: 'Providers' },
      { id: 'policy', name: 'Policy' }
    )
  }

  baseSteps.push({ id: 'review', name: 'Review' })
  return baseSteps
})

// Initialize validation composable FIRST
const existingInterfacesRef = computed(() => props.existingInterfaces)
const {
  errors,
  suggestAvailablePort,
  suggestAvailableInterfaceName,
  validateInterfaceName,
  validateListenPort,
  validateIPv4Address,
  validateIPv6Address
} = useInterfaceValidation(existingInterfacesRef)

// Computed: Suggested port (reactive to interface changes)
const suggestedPort = computed(() => suggestAvailablePort() || 51820)

// Now we can use suggestAvailablePort
const wizardData = ref({
  useCase: null,
  agentId: '',
  role: 'server',
  mode: 'server',
  interfaceName: 'wg0',
  listenPort: suggestedPort.value,
  ipv4Address: '10.8.0.1/24',
  ipv6Address: '',
  mtu: 1420,
  natConfig: {
    enableIPv4NAT: true,
    enableIPv6NAT: false
  },
  // Overlay-specific fields (only used for overlay-provider role)
  overlayProviders: [],
  routingPolicy: {
    selectionStrategy: 'manual',
    preferredCountries: [],
    rotationIntervalMinutes: 0
  }
})

// Track validation errors for wizard fields
const wizardErrors = ref({
  interfaceName: '',
  listenPort: '',
  ipv4Address: '',
  ipv6Address: ''
})

const roles = [
  {
    id: 'server',
    name: 'Server',
    description: 'VPN server accepting client connections'
  },
  {
    id: 'routing',
    name: 'Routing',
    description: 'Network router forwarding traffic'
  },
  {
    id: 'overlay',
    name: 'Overlay',
    description: 'Mesh network participant'
  }
]

const modes = [
  {
    id: 'server',
    name: 'Server',
    description: 'Accepts incoming connections only'
  },
  {
    id: 'client',
    name: 'Client',
    description: 'Initiates outgoing connections only'
  },
  {
    id: 'hybrid',
    name: 'Hybrid',
    description: 'Both accepts and initiates connections'
  }
]

const useCases = [
  {
    id: 'vpn-server',
    title: 'VPN Server',
    description: 'Provide VPN access to remote clients for secure internet browsing',
    icon: GlobeAltIcon,
    badge: 'Most Common',
    badgeClass: 'bg-info-50 dark:bg-info-900/20 text-info-700 dark:text-info-400 ring-info-600/20',
    role: 'server',
    mode: 'server'
  },
  {
    id: 'site-to-site',
    title: 'Site-to-Site VPN',
    description: 'Connect two office networks transparently without NAT',
    icon: ArrowsRightLeftIcon,
    badge: 'Enterprise',
    badgeClass: 'bg-secondary-50 dark:bg-secondary-900/20 text-secondary-700 dark:text-secondary-400 ring-secondary-600/20',
    role: 'routing',
    mode: 'hybrid'
  },
  {
    id: 'mesh-network',
    title: 'Mesh Network Node',
    description: 'Join a mesh VPN as a peer node for distributed networking',
    icon: ShareIcon,
    badge: 'Advanced',
    badgeClass: 'bg-success-50 dark:bg-success-900/20 text-success-700 dark:text-success-400 ring-success-600/20',
    role: 'overlay',
    mode: 'hybrid'
  },
  {
    id: 'exit-node',
    title: 'Exit Node',
    description: 'Route traffic from mesh network to internet as exit point',
    icon: ServerIcon,
    badge: 'Specialized',
    badgeClass: 'bg-warning-50 dark:bg-warning-900/20 text-warning-700 dark:text-warning-400 ring-warning-600/20',
    role: 'overlay',
    mode: 'client'
  },
  {
    id: 'overlay-provider',
    title: 'Overlay VPN Provider',
    description: 'Multi-hop VPN with automatic provider selection and rotation',
    icon: ShareIcon,
    badge: 'Multi-Hop',
    badgeClass: 'bg-secondary-50 dark:bg-secondary-900/20 text-secondary-700 dark:text-secondary-400 ring-secondary-600/20',
    role: 'overlay-provider',
    mode: 'client'
  }
]

const recommendedConfig = computed(() => {
  const role = wizardData.value.role
  const mode = wizardData.value.mode

  // Role names and explanations
  const roleInfo = {
    server: {
      name: 'Server',
      explanation: 'Acts as a VPN server, accepting connections from clients and providing internet access.'
    },
    routing: {
      name: 'Routing',
      explanation: 'Functions as a network router, forwarding traffic between sites without modification.'
    },
    overlay: {
      name: 'Overlay',
      explanation: 'Participates in a mesh network, forwarding traffic between peers.'
    },
    'overlay-provider': {
      name: 'Overlay Provider',
      explanation: 'Uses external VPN providers for multi-hop routing with automatic provider selection.'
    }
  }

  // Mode names and explanations
  const modeInfo = {
    server: {
      name: 'Server Mode',
      explanation: 'Listens on a port for incoming client connections. Clients will connect to this interface.'
    },
    client: {
      name: 'Client Mode',
      explanation: 'Initiates outgoing connections only. Does not accept incoming connections.'
    },
    hybrid: {
      name: 'Hybrid Mode',
      explanation: 'Both listens for connections and connects to remote peers. Enables bidirectional communication.'
    }
  }

  // NAT configuration based on Role+Mode
  let natEnabled = false
  let natExplanation = ''
  let keyPoints = []

  if (role === 'server') {
    // Server role: Always NAT (all modes)
    natEnabled = true
    natExplanation = 'NAT is enabled to route client traffic to the internet. All client traffic appears to come from the server.'
    keyPoints = [
      'Clients can browse the internet through this server',
      'Server IP masquerades client traffic',
      'Ideal for remote work and secure browsing'
    ]
  } else if (role === 'routing') {
    // Routing role: Never NAT (all modes)
    natEnabled = false
    natExplanation = 'NAT is disabled to preserve source IPs. Networks can communicate transparently as if on same LAN.'
    keyPoints = [
      'Connects networks directly',
      'Preserves original source IP addresses',
      'Networks appear as one unified network'
    ]
  } else if (role === 'overlay') {
    // Overlay role: Selective NAT (only client mode)
    if (mode === 'client') {
      natEnabled = true
      natExplanation = 'NAT is enabled for internet routing. Mesh traffic destined for internet is masqueraded through this node.'
      keyPoints = [
        'Provides internet access to mesh',
        'Acts as gateway node',
        'Selective NAT only for internet traffic'
      ]
    } else {
      natEnabled = false
      natExplanation = 'No NAT for peer-to-peer mesh communication. Peers communicate directly using their VPN addresses.'
      keyPoints = [
        'Equal peer in mesh network',
        'Can forward traffic between peers',
        'No central authority or server'
      ]
    }
  } else if (role === 'overlay-provider') {
    // Overlay Provider: NAT enabled for multi-hop routing
    natEnabled = true
    natExplanation = 'NAT is enabled to route traffic through external VPN providers. Multi-hop connection for enhanced privacy.'
    keyPoints = [
      'Routes traffic through multiple VPN hops',
      'Automatic provider selection and rotation',
      'Enhanced privacy and anonymity'
    ]
  }

  return {
    roleName: roleInfo[role]?.name || role,
    roleExplanation: roleInfo[role]?.explanation || '',
    modeName: modeInfo[mode]?.name || mode,
    modeExplanation: modeInfo[mode]?.explanation || '',
    natStatus: natEnabled ? 'Enabled' : 'Disabled',
    natEnabled,
    natExplanation,
    keyPoints
  }
})

const canProceed = computed(() => {
  if (currentStep.value === 0) {
    return wizardData.value.useCase !== null
  }
  if (currentStep.value === 2) {
    // Check that all required fields are filled AND no validation errors exist
    const hasRequiredFields = wizardData.value.agentId && wizardData.value.interfaceName && wizardData.value.ipv4Address
    const hasNoErrors = !wizardErrors.value.interfaceName &&
                        !wizardErrors.value.listenPort &&
                        !wizardErrors.value.ipv4Address &&
                        !wizardErrors.value.ipv6Address
    return hasRequiredFields && hasNoErrors
  }
  // Step 3: Providers (only for overlay-provider)
  if (currentStep.value === 3 && wizardData.value.role === 'overlay-provider') {
    return wizardData.value.overlayProviders.length > 0
  }
  // Step 4: Policy (only for overlay-provider) - always can proceed
  if (currentStep.value === 4 && wizardData.value.role === 'overlay-provider') {
    return true
  }
  return true
})

const selectUseCase = (useCaseId) => {
  wizardData.value.useCase = useCaseId
  const useCase = useCases.find(uc => uc.id === useCaseId)
  if (useCase) {
    wizardData.value.role = useCase.role
    wizardData.value.mode = useCase.mode

    // Update listen port based on mode
    if (useCase.mode === 'client') {
      wizardData.value.listenPort = 0
    } else if (!wizardData.value.listenPort) {
      wizardData.value.listenPort = suggestedPort.value
    }
  }
}

const selectMode = (modeId) => {
  wizardData.value.mode = modeId

  // Update listen port based on mode
  if (modeId === 'client') {
    wizardData.value.listenPort = 0
  } else if (!wizardData.value.listenPort || wizardData.value.listenPort === 0) {
    wizardData.value.listenPort = suggestedPort.value
  }
}

const nextStep = () => {
  if (canProceed.value && currentStep.value < steps.value.length - 1) {
    currentStep.value++
  }
}

const prevStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const closeWizard = () => {
  currentStep.value = 0
  wizardData.value = {
    useCase: null,
    agentId: '',
    role: 'server',
    mode: 'server',
    interfaceName: 'wg0',
    listenPort: suggestedPort.value,
    ipv4Address: '10.8.0.1/24',
    ipv6Address: '',
    mtu: 1420,
    natConfig: {
      enableIPv4NAT: true,
      enableIPv6NAT: false
    },
    overlayProviders: [],
    routingPolicy: {
      selectionStrategy: 'manual',
      preferredCountries: [],
      rotationIntervalMinutes: 0
    }
  }
  emit('close')
}

const completeWizard = () => {
  // Build address array with IPv4 and optionally IPv6
  const addresses = [wizardData.value.ipv4Address]
  if (wizardData.value.ipv6Address) {
    addresses.push(wizardData.value.ipv6Address)
  }

  // Map overlay-provider to overlay for backend compatibility
  // Backend only supports: server, routing, overlay
  const backendRole = wizardData.value.role === 'overlay-provider' ? 'overlay' : wizardData.value.role

  emit('complete', {
    agent_id: wizardData.value.agentId,
    interface_name: wizardData.value.interfaceName,
    interface_role: backendRole,
    interface_mode: wizardData.value.mode,
    listen_port: wizardData.value.listenPort,
    address: addresses,
    dns: [],
    mtu: wizardData.value.mtu,
    nat_config: recommendedConfig.value.natEnabled ? {
      enable_ipv4_nat: wizardData.value.natConfig.enableIPv4NAT,
      enable_ipv6_nat: wizardData.value.natConfig.enableIPv6NAT
    } : {
      enable_ipv4_nat: false,
      enable_ipv6_nat: false
    }
  })
  closeWizard()
}
</script>
