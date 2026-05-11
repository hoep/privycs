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
                    <!-- IPSec Key Icon -->
                    <div class="w-10 h-10 rounded-lg flex items-center justify-center bg-info-600">
                      <StrongSwanIcon class="w-6 h-6 text-white" />
                    </div>
                    <div>
                      <h2 class="text-lg font-semibold text-text">Create IPSec/IKEv2 Interface</h2>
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
                          <div class="h-0.5 w-full bg-info-600" />
                        </div>
                        <div class="relative flex h-8 w-8 items-center justify-center rounded-full bg-info-600 hover:bg-info-900">
                          <CheckIcon class="h-5 w-5 text-white" aria-hidden="true" />
                          <span class="sr-only">{{ step.name }}</span>
                        </div>
                      </template>
                      <template v-else-if="stepIdx === currentStep">
                        <div class="absolute inset-0 flex items-center" aria-hidden="true">
                          <div class="h-0.5 w-full bg-surface-tertiary" />
                        </div>
                        <div class="relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-info-600 bg-surface" aria-current="step">
                          <span class="h-2.5 w-2.5 rounded-full bg-info-600" aria-hidden="true" />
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
                <!-- Step 1: Interface Type & Basic -->
                <div v-if="currentStep === 0" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-text mb-2">Basic Configuration</h3>
                    <p class="text-sm text-text-secondary">Choose interface type and agent</p>
                  </div>

                  <!-- Interface Type Selection -->
                  <div>
                    <label class="text-base font-semibold text-text mb-4 flex items-center">
                      Interface Type
                      <HelpTooltip :text="helpTexts.interfaceType" />
                    </label>
                    <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                      <button
                        v-for="type in interfaceTypes"
                        :key="type.id"
                        type="button"
                        @click="formData.interface_type = type.id"
                        :class="[
                          'p-5 rounded-lg border-2 transition-all text-left',
                          formData.interface_type === type.id
                            ? 'border-info-600 bg-info-50 dark:bg-info-900/20'
                            : 'border-border hover:border-info-400 dark:hover:border-info-500'
                        ]"
                      >
                        <component :is="type.icon" class="h-6 w-6 mb-2" :class="formData.interface_type === type.id ? 'text-info-600' : 'text-text-secondary'" />
                        <h4 class="font-semibold text-text">{{ type.name }}</h4>
                        <p class="text-xs text-text-secondary mt-1">{{ type.description }}</p>
                      </button>
                    </div>
                  </div>

                  <!-- Overlay Client Parent Selection - only show when overlay_clients is selected -->
                  <div v-if="formData.interface_type === 'overlay_clients'" class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4">
                    <label class="flex items-center text-sm font-medium text-text mb-3">
                      <GlobeAltIcon class="h-5 w-5 mr-2 text-info-600" />
                      Parent Overlay Provider <span class="text-error-500 ml-1">*</span>
                      <HelpTooltip :text="helpTexts.overlayParent" />
                    </label>
                    <p class="text-xs text-text-secondary mb-3">
                      Select the overlay provider interface that will route traffic from this client. This can be a WireGuard, OpenVPN, or IPSec overlay provider.
                    </p>

                    <div v-if="loadingOverlayProviders" class="flex items-center justify-center py-4">
                      <svg class="animate-spin h-5 w-5 text-info-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      <span class="ml-2 text-sm text-text-secondary">Loading overlay providers...</span>
                    </div>

                    <div v-else-if="overlayProviderInterfaces.length === 0" class="rounded-md bg-warning-50 dark:bg-warning-900/30 p-3">
                      <div class="flex">
                        <ExclamationTriangleIcon class="h-5 w-5 text-warning-400" />
                        <div class="ml-3">
                          <p class="text-sm text-warning-700 dark:text-warning-300">
                            No overlay provider interfaces found. Please create a WireGuard, OpenVPN, or IPSec overlay provider first.
                          </p>
                        </div>
                      </div>
                    </div>

                    <p v-if="formData.interface_type === 'overlay_clients' && !formData.overlay_provider_interface_id && overlayProviderInterfaces.length > 0"
                       class="text-xs text-error-500 mb-2">
                      Overlay clients must link to a provider interface.
                    </p>
                    <div v-if="overlayProviderInterfaces.length > 0" class="space-y-2">
                      <div
                        v-for="provider in overlayProviderInterfaces"
                        :key="`${provider.vpn_type}-${provider.id}`"
                        @click="selectOverlayParent(provider)"
                        :class="[
                          'p-3 rounded-lg border-2 cursor-pointer transition-all flex items-center justify-between',
                          isSelectedOverlayParent(provider)
                            ? 'border-info-600 bg-info-50 dark:bg-info-900/30'
                            : 'border-border hover:border-info-400 dark:hover:border-info-500'
                        ]"
                      >
                        <div class="flex items-center">
                          <div :class="[
                            'w-8 h-8 rounded-full flex items-center justify-center mr-3',
                            getVpnTypeBadgeClass(provider.vpn_type)
                          ]">
                            <span class="text-xs font-bold text-white">{{ getVpnTypeShort(provider.vpn_type) }}</span>
                          </div>
                          <div>
                            <p class="font-medium text-text">{{ provider.name || provider.interface_name }}</p>
                            <p class="text-xs text-text-secondary">{{ provider.agent_id }} - {{ getVpnTypeName(provider.vpn_type) }}</p>
                          </div>
                        </div>
                        <div v-if="isSelectedOverlayParent(provider)">
                          <CheckCircleIcon class="h-5 w-5 text-info-600" />
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Agent Selection -->
                  <div>
                    <label class="flex items-center text-sm font-medium text-text mb-2">
                      Target Agent <span class="text-error-500 ml-1">*</span>
                      <HelpTooltip :text="helpTexts.targetAgent" />
                    </label>
                    <Menu as="div" class="relative">
                      <MenuButton class="inline-flex w-full justify-between gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                        {{ selectedAgent?.agent_id || selectedAgent?.id || 'Select Agent' }}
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
                            <MenuItem v-for="agent in agents" :key="agent.agent_id || agent.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="selectAgent(agent)"
                                :class="[
                                  active ? 'bg-surface-tertiary text-text' : 'text-text',
                                  'flex items-center px-4 py-2 text-sm w-full text-left'
                                ]"
                              >
                                <span :class="[agent.status === 'connected' ? 'bg-success-500' : 'bg-text-tertiary', 'inline-block w-2 h-2 rounded-full mr-2']"></span>
                                {{ agent.agent_id || agent.id || '(unnamed agent)' }}
                              </button>
                            </MenuItem>
                          </div>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- Interface Name -->
                  <div>
                    <label class="flex items-center text-sm font-medium text-text mb-2">
                      Interface Name <span class="text-error-500 ml-1">*</span>
                      <HelpTooltip :text="helpTexts.interfaceName" />
                    </label>
                    <input
                      v-model="formData.interface_name"
                      type="text"
                      placeholder="e.g., vpn-provider-us"
                      class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                    />
                    <p class="mt-1 text-xs text-text-secondary">Used in swanctl configuration (lowercase, no spaces)</p>
                  </div>

                  <!-- IKE Version -->
                  <div>
                    <label class="flex items-center text-sm font-medium text-text mb-2">
                      IKE Version
                      <HelpTooltip :text="helpTexts.ikeVersion" />
                    </label>
                    <div class="flex space-x-4">
                      <label class="flex items-center">
                        <input
                          type="radio"
                          v-model="formData.ike_version"
                          :value="2"
                          class="h-4 w-4 border-border text-info-600 focus:ring-info-600"
                        />
                        <span class="ml-2 text-sm text-text">IKEv2 (Recommended)</span>
                      </label>
                      <label class="flex items-center">
                        <input
                          type="radio"
                          v-model="formData.ike_version"
                          :value="1"
                          class="h-4 w-4 border-border text-info-600 focus:ring-info-600"
                        />
                        <span class="ml-2 text-sm text-text">IKEv1 (Legacy)</span>
                      </label>
                    </div>
                  </div>

                  <!-- Post-Quantum Safe (RFC 8784 PPK) -->
                  <div class="rounded-lg border-2 p-4" :class="formData.pq_safe ? 'border-success-300 bg-success-50/40 dark:border-success-700 dark:bg-success-900/20' : 'border-border bg-surface-secondary'">
                    <div class="flex items-start gap-3">
                      <input
                        id="ipsec-wizard-pq-safe-toggle"
                        v-model="formData.pq_safe"
                        type="checkbox"
                        class="mt-0.5 h-4 w-4 rounded border-border text-success-600 focus:ring-success-500"
                      />
                      <div class="flex-1">
                        <label for="ipsec-wizard-pq-safe-toggle" class="block text-sm font-semibold cursor-pointer" :class="formData.pq_safe ? 'text-success-800 dark:text-success-200' : 'text-text'">
                          PQ-Safe (Post-Quantum Resistant)
                        </label>
                        <p class="mt-1 text-xs" :class="formData.pq_safe ? 'text-success-700 dark:text-success-300' : 'text-text-secondary'">
                          Generates a 256-bit RFC 8784 Postquantum Preshared Key (PPK) and mixes it into every IKE_AUTH exchange. The tunnel stays confidential against future quantum attacks as long as either the classical (EC)DH agreement or the PPK remains unbroken.
                        </p>
                        <div v-if="formData.pq_safe" class="mt-2 rounded bg-warning-50 dark:bg-warning-900/30 p-2 border border-warning-200 dark:border-warning-800">
                          <p class="text-xs text-warning-800 dark:text-warning-200">
                            <strong>Compatibility:</strong> Requires strongSwan ≥ 5.9.6 on both ends. iOS native VPN and Windows IKEv2 do <strong>not</strong> support PPK and will fail to connect. Use only for strongSwan-to-strongSwan deployments.
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 2: Network Configuration -->
                <div v-if="currentStep === 1" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-text mb-2">Network Configuration</h3>
                    <p class="text-sm text-text-secondary">Configure endpoints and traffic selectors</p>
                  </div>

                  <!-- Server VPN Address (for roadwarrior and overlay_clients) -->
                  <div v-if="formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients'">
                    <label class="flex items-center text-sm font-medium text-text mb-2">
                      Server VPN Address <span class="text-error-500 ml-1">*</span>
                      <HelpTooltip :text="helpTexts.serverAddress" />
                    </label>
                    <input
                      v-model="formData.address"
                      type="text"
                      placeholder="e.g., 10.100.125.254/24"
                      class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono"
                    />
                    <p class="mt-1 text-xs text-text-secondary">Server's IP in CIDR notation. Defines gateway and client pool network (e.g., 10.100.125.254 = gateway, .0/24 = pool)</p>
                  </div>

                  <!-- Remote Addresses -->
                  <div>
                    <label class="flex items-center text-sm font-medium text-text mb-2">
                      Remote Address
                      <span v-if="formData.interface_type !== 'roadwarrior' && formData.interface_type !== 'overlay_clients'" class="text-error-500 ml-1">*</span>
                      <HelpTooltip :text="remoteAddressHelpText" />
                    </label>
                    <input
                      v-model="formData.remote_addrs"
                      type="text"
                      :placeholder="remoteAddressPlaceholder"
                      :disabled="formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients'"
                      :class="[
                        'w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500',
                        (formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients') ? 'bg-surface-secondary cursor-not-allowed' : ''
                      ]"
                    />
                    <p class="mt-1 text-xs text-text-secondary">{{ remoteAddressDescription }}</p>
                  </div>

                  <!-- Local Addresses (optional) -->
                  <div>
                    <label class="flex items-center text-sm font-medium text-text mb-2">
                      Local Address
                      <HelpTooltip :text="helpTexts.localAddress" />
                    </label>
                    <input
                      v-model="formData.local_addrs"
                      type="text"
                      placeholder="%any (default - all interfaces)"
                      class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                    />
                    <p class="mt-1 text-xs text-text-secondary">Leave empty for %any (recommended)</p>
                  </div>

                  <!-- Traffic Selectors -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="flex items-center text-sm font-medium text-text mb-2">
                        Local Traffic Selector
                        <HelpTooltip :text="helpTexts.localTrafficSelector" />
                      </label>
                      <input
                        v-model="formData.local_ts"
                        type="text"
                        placeholder="0.0.0.0/0"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono text-sm"
                      />
                      <p class="mt-1 text-xs text-text-secondary">Networks to send through tunnel</p>
                    </div>
                    <div>
                      <label class="flex items-center text-sm font-medium text-text mb-2">
                        Remote Traffic Selector
                        <HelpTooltip :text="helpTexts.remoteTrafficSelector" />
                      </label>
                      <input
                        v-model="formData.remote_ts"
                        type="text"
                        placeholder="0.0.0.0/0"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono text-sm"
                      />
                      <p class="mt-1 text-xs text-text-secondary">Networks reachable via tunnel</p>
                    </div>
                  </div>

                  <!-- UDP Encapsulation -->
                  <div class="flex items-center">
                    <input
                      v-model="formData.encap"
                      type="checkbox"
                      class="h-4 w-4 rounded border-border text-info-600 focus:ring-info-600"
                    />
                    <label class="ml-2 text-sm text-text flex items-center">
                      Force UDP encapsulation (NAT-T)
                      <HelpTooltip :text="helpTexts.forceUdpEncap" />
                    </label>
                  </div>
                </div>

                <!-- Step 3: Authentication -->
                <div v-if="currentStep === 2" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-text mb-2">Authentication</h3>
                    <p class="text-sm text-text-secondary">Configure authentication method and credentials</p>
                  </div>

                  <!-- Auth Method -->
                  <div>
                    <label class="text-base font-semibold text-text mb-4 flex items-center">
                      Authentication Method
                      <HelpTooltip :text="helpTexts.authMethod" />
                    </label>
                    <div class="grid grid-cols-2 gap-4">
                      <button
                        v-for="method in authMethods"
                        :key="method.id"
                        type="button"
                        @click="formData.auth_method = method.id"
                        :class="[
                          'p-4 rounded-lg border-2 transition-all text-left',
                          formData.auth_method === method.id
                            ? 'border-info-600 bg-info-50 dark:bg-info-900/20'
                            : 'border-border hover:border-info-400'
                        ]"
                      >
                        <component :is="method.icon" class="h-5 w-5 mb-2" :class="formData.auth_method === method.id ? 'text-info-600' : 'text-text-secondary'" />
                        <h4 class="font-semibold text-text text-sm">{{ method.name }}</h4>
                        <p class="text-xs text-text-secondary mt-1">{{ method.description }}</p>
                      </button>
                    </div>
                  </div>

                  <!-- Identity Fields Info Box -->
                  <div class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4">
                    <div class="flex items-start space-x-3">
                      <ShieldCheckIcon class="h-5 w-5 text-info-600 dark:text-info-400 mt-0.5 flex-shrink-0" />
                      <div class="flex-1">
                        <h4 class="text-sm font-semibold text-info-900 dark:text-info-300">Connection Identities - Critical for Differentiation</h4>
                        <p class="text-sm text-info-700 dark:text-info-400 mt-1">
                          <strong>Local Identity</strong> and <strong>Remote Identity</strong> are the primary fields strongSwan uses to distinguish between multiple IPSec connections.
                          All connections share UDP ports 500/4500 - these identities determine which tunnel handles which traffic.
                        </p>
                        <p v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="text-sm text-info-700 dark:text-info-400 mt-2 font-medium">
                          For {{ formData.interface_type === 'overlay_providers' ? 'Overlay Provider' : 'Site-to-Site' }} connections, both identities are required for security verification and connection routing.
                        </p>
                      </div>
                    </div>
                  </div>

                  <!-- Local Identity -->
                  <div>
                    <label class="flex items-center text-sm font-medium text-text mb-2">
                      Local Identity <span class="text-error-500 ml-1">*</span>
                      <span class="ml-2 px-1.5 py-0.5 text-xs font-medium bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-400 rounded">Key Differentiator</span>
                      <HelpTooltip :text="helpTexts.localIdentity" />
                    </label>
                    <input
                      v-model="formData.local_id"
                      type="text"
                      placeholder="e.g., user@provider.com or my-gateway.example.com"
                      class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                    />
                    <p class="mt-1 text-xs text-text-secondary">Your unique identity for this connection (email, FQDN, or certificate DN). Must be unique per interface!</p>
                  </div>

                  <!-- Remote Identity -->
                  <div>
                    <label class="flex items-center text-sm font-medium text-text mb-2">
                      Remote Identity
                      <span v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="text-error-500 ml-1">*</span>
                      <span v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="ml-2 px-1.5 py-0.5 text-xs font-medium bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-400 rounded">Key Differentiator</span>
                      <HelpTooltip :text="(formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site') ? helpTexts.remoteIdentity : helpTexts.remoteIdentityOptional" />
                    </label>
                    <input
                      v-model="formData.remote_id"
                      type="text"
                      :placeholder="(formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site') ? 'e.g., vpn.mullvad.net or partner-gateway.example.com (REQUIRED)' : 'e.g., vpn.provider.com (optional for Road Warrior)'"
                      class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                    />
                    <p v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="mt-1 text-xs text-warning-600 dark:text-warning-400 font-medium">
                      Required: Verifies the remote server identity and distinguishes this connection from others
                    </p>
                    <p v-else class="mt-1 text-xs text-text-secondary">
                      Optional for Road Warrior: Leave empty or use %any to accept any client identity
                    </p>
                  </div>

                  <!-- PSK Input (for psk auth) -->
                  <div v-if="formData.auth_method === 'psk'">
                    <label class="flex items-center text-sm font-medium text-text mb-2">
                      Pre-Shared Key <span class="text-error-500 ml-1">*</span>
                      <HelpTooltip :text="helpTexts.preSharedKey" />
                    </label>
                    <div class="relative">
                      <input
                        v-model="formData.psk"
                        :type="showPsk ? 'text' : 'password'"
                        placeholder="Enter pre-shared key"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 pr-10 font-mono"
                      />
                      <button
                        type="button"
                        @click="showPsk = !showPsk"
                        class="absolute inset-y-0 right-0 flex items-center pr-3"
                      >
                        <EyeIcon v-if="!showPsk" class="h-5 w-5 text-text-secondary" />
                        <EyeSlashIcon v-else class="h-5 w-5 text-text-secondary" />
                      </button>
                    </div>
                    <p class="mt-1 text-xs text-text-secondary">Will be encrypted before storage</p>
                  </div>

                  <!-- EAP Username/Password (for eap-mschapv2) -->
                  <div v-if="formData.auth_method === 'eap-mschapv2'" class="space-y-4">
                    <div>
                      <label class="flex items-center text-sm font-medium text-text mb-2">
                        EAP Username <span class="text-error-500 ml-1">*</span>
                        <HelpTooltip :text="helpTexts.eapUsername" />
                      </label>
                      <input
                        v-model="formData.eap_identity"
                        type="text"
                        placeholder="VPN username"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                      />
                    </div>
                    <div>
                      <label class="flex items-center text-sm font-medium text-text mb-2">
                        EAP Password <span class="text-error-500 ml-1">*</span>
                        <HelpTooltip :text="helpTexts.eapPassword" />
                      </label>
                      <div class="relative">
                        <input
                          v-model="formData.eap_secret"
                          :type="showEapSecret ? 'text' : 'password'"
                          placeholder="VPN password"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 pr-10"
                        />
                        <button
                          type="button"
                          @click="showEapSecret = !showEapSecret"
                          class="absolute inset-y-0 right-0 flex items-center pr-3"
                        >
                          <EyeIcon v-if="!showEapSecret" class="h-5 w-5 text-text-secondary" />
                          <EyeSlashIcon v-else class="h-5 w-5 text-text-secondary" />
                        </button>
                      </div>
                    </div>
                  </div>

                  <!-- Certificate Selection (for pubkey auth) -->
                  <div v-if="formData.auth_method === 'pubkey'" class="space-y-4">
                    <!-- No Certificates Available Warning -->
                    <div v-if="cas.length === 0 || certificates.length === 0" class="rounded-lg border border-warning-200 dark:border-warning-800 bg-warning-50 dark:bg-warning-900/20 p-4">
                      <div class="flex items-start space-x-3">
                        <ExclamationTriangleIcon class="h-5 w-5 text-warning-600 dark:text-warning-400 mt-0.5 flex-shrink-0" />
                        <div class="flex-1">
                          <h4 class="text-sm font-medium text-warning-900 dark:text-warning-300">
                            {{ cas.length === 0 ? 'No Certificate Authority found' : 'No Certificates found' }}
                          </h4>
                          <p class="text-sm text-warning-700 dark:text-warning-400 mt-1">
                            {{ cas.length === 0
                              ? 'You need a CA to issue certificates. Create one now with a single click.'
                              : 'No client certificates exist yet. Create one now to use certificate authentication.'
                            }}
                          </p>
                          <button
                            type="button"
                            @click="createQuickCertificate"
                            :disabled="creatingCertificate"
                            class="mt-3 inline-flex items-center rounded-md bg-warning-600 px-3 py-1.5 text-sm font-semibold text-white shadow-sm hover:bg-warning-500 disabled:opacity-50"
                          >
                            <span v-if="creatingCertificate" class="flex items-center">
                              <svg class="animate-spin -ml-0.5 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                              </svg>
                              {{ certificateCreationStatus }}
                            </span>
                            <span v-else class="flex items-center">
                              <PlusIcon class="h-4 w-4 mr-1.5" />
                              {{ cas.length === 0 ? 'Create CA + Certificate' : 'Create Client Certificate' }}
                            </span>
                          </button>
                        </div>
                      </div>
                    </div>

                    <!-- Certificate Selection (when available) -->
                    <template v-if="cas.length > 0">
                      <div>
                        <label class="flex items-center text-sm font-medium text-text mb-2">
                          CA Certificate <span class="text-error-500 ml-1">*</span>
                          <HelpTooltip :text="helpTexts.caCertificate" />
                        </label>
                        <ThemedSelect
                          v-model="formData.ca_cert_id"
                          :options="caOptions"
                          placeholder="Select CA..."
                        />
                      </div>
                      <div>
                        <label class="flex items-center text-sm font-medium text-text mb-2">
                          Local Certificate
                          <HelpTooltip :text="helpTexts.localCertificate" />
                        </label>
                        <ThemedSelect
                          v-model="formData.local_cert_id"
                          :options="certificateOptions"
                          placeholder="Select certificate..."
                        />
                        <p v-if="!formData.local_cert_id && formData.ca_cert_id" class="mt-1 text-xs text-info-600 dark:text-info-400">
                          No certificate selected - one will be auto-created as "{{ formData.interface_name || 'interface' }}-cert" on submit
                        </p>
                      </div>
                    </template>

                    <!-- Success Message after Creation -->
                    <div v-if="certificateCreatedMessage" class="rounded-lg border border-success-200 dark:border-success-800 bg-success-50 dark:bg-success-900/20 p-4">
                      <div class="flex items-center space-x-2">
                        <CheckCircleIcon class="h-5 w-5 text-success-600 dark:text-success-400" />
                        <p class="text-sm text-success-800 dark:text-success-200">{{ certificateCreatedMessage }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 4: Review -->
                <div v-if="currentStep === 3" class="space-y-6">
                  <div>
                    <h3 class="text-lg font-semibold text-text mb-2">Review Configuration</h3>
                    <p class="text-sm text-text-secondary">Verify your settings before creating the interface</p>
                  </div>

                  <div class="rounded-lg border border-border overflow-hidden">
                    <dl class="divide-y divide-border">
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-surface-secondary/50">
                        <dt class="text-sm font-medium text-text-secondary">Interface Type</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">{{ getTypeName(formData.interface_type) }}</dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-text-secondary">Agent</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0 flex items-center gap-2">
                          {{ selectedAgent?.agent_id || selectedAgent?.id || '-' }}
                          <span v-if="formData.pq_safe" class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-300">PQ-Safe</span>
                        </dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-surface-secondary/50">
                        <dt class="text-sm font-medium text-text-secondary">Interface Name</dt>
                        <dd class="mt-1 text-sm font-mono text-text sm:col-span-2 sm:mt-0">{{ formData.interface_name || '-' }}</dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-text-secondary">IKE Version</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">IKEv{{ formData.ike_version }}</dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-surface-secondary/50">
                        <dt class="text-sm font-medium text-text-secondary">Remote Address</dt>
                        <dd class="mt-1 text-sm font-mono text-text sm:col-span-2 sm:mt-0">{{ formData.remote_addrs || '-' }}</dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-text-secondary">Authentication</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">{{ getAuthName(formData.auth_method) }}</dd>
                      </div>
                      <div class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6 bg-surface-secondary/50">
                        <dt class="text-sm font-medium text-text-secondary">Local Identity</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">{{ formData.local_id || '-' }}</dd>
                      </div>
                      <div v-if="formData.encap" class="px-4 py-3 sm:grid sm:grid-cols-3 sm:gap-4 sm:px-6">
                        <dt class="text-sm font-medium text-text-secondary">NAT-T</dt>
                        <dd class="mt-1 text-sm text-text sm:col-span-2 sm:mt-0">
                          <span class="inline-flex items-center rounded-md bg-info-50 dark:bg-info-900/20 px-2 py-1 text-xs font-medium text-info-700 dark:text-info-400">
                            Forced UDP encapsulation
                          </span>
                        </dd>
                      </div>
                    </dl>
                  </div>

                  <!-- Security Note for PSK -->
                  <div v-if="formData.auth_method === 'psk'" class="rounded-lg border border-warning-200 dark:border-warning-800 bg-warning-50 dark:bg-warning-900/20 p-4">
                    <div class="flex items-start space-x-3">
                      <ExclamationTriangleIcon class="h-5 w-5 text-warning-600 dark:text-warning-400 mt-0.5 flex-shrink-0" />
                      <div class="flex-1">
                        <h4 class="text-sm font-medium text-warning-900 dark:text-warning-300">Security Note</h4>
                        <p class="text-sm text-warning-700 dark:text-warning-400 mt-1">
                          Pre-shared keys are encrypted before storage. For production use, consider certificate-based authentication.
                        </p>
                      </div>
                    </div>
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
                  :class="canProceed ? 'bg-info-600 hover:bg-info-500' : 'bg-surface-tertiary'"
                  @click="nextStep"
                >
                  Continue
                </button>
                <button
                  v-else
                  type="button"
                  :disabled="creating"
                  class="inline-flex w-full justify-center rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500 sm:w-auto disabled:opacity-50"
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
  ChevronDownIcon,
  UserGroupIcon,
  BuildingOfficeIcon,
  GlobeAltIcon,
  LockClosedIcon,
  ShieldCheckIcon,
  UserIcon,
  EyeIcon,
  EyeSlashIcon,
  ExclamationTriangleIcon,
  PlusIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import { createIPSecInterface, getIPSecCAs, getIPSecCertificates, createIPSecCA, issueIPSecCertificate } from '@/services/ipsecApi'
import { apiRequest } from '@/config/api'
import { getProviderInterfaces } from '@/services/overlayApi'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import HelpTooltip from '@/components/ui/HelpTooltip.vue'
import { useToast } from '@/composables/useToast'

// Help text definitions for all form fields
const helpTexts = {
  // Step 1 - Basic Configuration
  interfaceType: 'The type of VPN connection determines how endpoints connect: Road Warrior for mobile users, Site-to-Site for fixed locations, Overlay Exit for routing traffic through VPN providers.',
  targetAgent: 'The Privycs agent that will manage this IPSec connection. Each agent runs on a server and handles VPN tunnel establishment and traffic routing.',
  interfaceName: 'A unique identifier for this connection used in strongSwan configuration. Use lowercase letters, numbers, and hyphens only (e.g., vpn-office, mobile-users).',
  ikeVersion: 'IKEv2 is recommended for better security, faster reconnection, and MOBIKE support. Use IKEv1 only for compatibility with legacy devices.',

  // Step 2 - Network Configuration
  serverAddress: 'The server\'s VPN address in CIDR notation (e.g., 10.100.125.254/24). This defines both the gateway IP (10.100.125.254) that clients route through, and the network range (10.100.125.0/24) for the virtual IP pool.',
  remoteAddress: 'The hostname or IP address of the remote VPN gateway. For Road Warrior servers, use %any to accept connections from any address.',
  localAddress: 'The local IP address to use for the VPN connection. Leave empty or use %any to automatically select the appropriate interface.',
  localTrafficSelector: 'CIDR notation defining which local networks should be routed through the tunnel (e.g., 10.0.0.0/24). Use 0.0.0.0/0 for all traffic.',
  remoteTrafficSelector: 'CIDR notation defining which remote networks are accessible through the tunnel. Use 0.0.0.0/0 to route all internet traffic through the VPN.',
  forceUdpEncap: 'Forces UDP encapsulation (NAT-T) on port 4500 even without NAT detection. Enable this if your ISP blocks ESP protocol or you are behind restrictive firewalls.',

  // Step 3 - Authentication
  authMethod: 'Choose how both endpoints authenticate: PSK uses a shared secret, Certificate uses X.509 certificates, EAP-MSCHAPv2 uses username/password.',
  localIdentity: 'CRITICAL FOR INTERFACE DIFFERENTIATION: This is the primary identifier strongSwan uses to distinguish between multiple IPSec connections. Each interface MUST have a unique Local Identity. Format: email (user@provider.com), FQDN, IP, or certificate DN.',
  remoteIdentity: 'CRITICAL FOR INTERFACE DIFFERENTIATION: The expected identity of the remote VPN server. For Overlay Providers and Site-to-Site connections, this MUST be set to verify the server and distinguish connections. strongSwan uses Local + Remote Identity to match incoming/outgoing connections.',
  remoteIdentityOptional: 'Expected identity of the remote endpoint. For Road Warrior servers accepting multiple clients, leave empty or use %any.',
  preSharedKey: 'A secret string known by both endpoints for symmetric authentication. Should be at least 32 random characters for security.',
  eapUsername: 'Username for EAP-MSCHAPv2 authentication. This is typically provided by your VPN provider or Active Directory.',
  eapPassword: 'Password for EAP-MSCHAPv2 authentication. Will be encrypted before storage in the database.',
  localCertificate: 'Your X.509 certificate used to authenticate this endpoint. Must include the private key for signing.',
  caCertificate: 'The Certificate Authority certificate used to verify the remote endpoint\'s certificate chain.',

  // Overlay-specific
  overlayParent: 'For overlay client interfaces, you must select an existing overlay provider as the parent. All traffic from clients connecting to this interface will be routed through the selected provider. This enables chained VPN routing across different protocols (e.g., IPSec clients routed through WireGuard provider).'
}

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
  { id: 'basic', name: 'Basic' },
  { id: 'network', name: 'Network' },
  { id: 'auth', name: 'Authentication' },
  { id: 'review', name: 'Review' }
]

const currentStep = ref(0)
const creating = ref(false)
const selectedAgent = ref(null)
const showPsk = ref(false)
const showEapSecret = ref(false)

// Data for certificate selection
const certificates = ref([])
const cas = ref([])

// Certificate creation state
const creatingCertificate = ref(false)
const certificateCreationStatus = ref('')
const certificateCreatedMessage = ref('')

// Overlay provider interfaces (for parent selection)
const overlayProviderInterfaces = ref([])
const loadingOverlayProviders = ref(false)

// Form Data
const formData = ref({
  agent_id: '',
  interface_name: '',
  interface_type: 'roadwarrior',
  ike_version: 2,
  address: '', // Server VPN address in CIDR (e.g., 10.100.125.254/24)
  local_addrs: '',
  remote_addrs: '',
  // For roadwarrior interfaces (the wizard's default), remote_ts='0.0.0.0/0'
  // combined with start_action='trap' installs a catch-all kernel xfrm policy
  // that drops all matching traffic until a client connects. Backend
  // validateIPSecSanity rejects this combination — defaulting to 'dynamic'
  // lets strongSwan pick the right value per-connection at IKE_AUTH time.
  local_ts: '0.0.0.0/0',
  remote_ts: 'dynamic',
  encap: false,
  auth_method: 'psk',
  local_id: '',
  remote_id: '',
  psk: '',
  eap_identity: '',
  eap_secret: '',
  local_cert_id: '',
  ca_cert_id: '',
  autostart: true,
  // Post-quantum safe (RFC 8784 PPK). Default OFF — see AddIPSecInterface
  // for the rationale. Mobile clients (iOS NEVPN, Windows IKEv2) do not
  // support PPK and would fail to connect to a PQ-Safe interface.
  pq_safe: false,
  // Overlay client specific
  overlay_provider_interface_id: null,
  overlay_provider_vpn_type: null
})

// Interface types
const interfaceTypes = [
  {
    id: 'roadwarrior',
    name: 'Road Warrior',
    description: 'Remote access VPN for mobile users',
    icon: UserGroupIcon
  },
  {
    id: 'site_to_site',
    name: 'Site-to-Site',
    description: 'Connect two networks securely',
    icon: BuildingOfficeIcon
  },
  {
    id: 'overlay_providers',
    name: 'Overlay Provider',
    description: 'Connect to external VPN provider (Mullvad, NordVPN, etc.)',
    icon: GlobeAltIcon
  },
  {
    id: 'overlay_clients',
    name: 'Overlay Client',
    description: 'Accept clients and route through an overlay provider',
    icon: ShieldCheckIcon
  }
]

// Authentication methods
const authMethods = [
  {
    id: 'psk',
    name: 'Pre-Shared Key',
    description: 'Simple shared secret',
    icon: LockClosedIcon
  },
  {
    id: 'pubkey',
    name: 'Certificate',
    description: 'X.509 certificate authentication',
    icon: ShieldCheckIcon
  },
  {
    id: 'eap-mschapv2',
    name: 'EAP-MSCHAPv2',
    description: 'Username/password with EAP',
    icon: UserIcon
  }
]

// Computed options for selects
const certificateOptions = computed(() => {
  return certificates.value.map(cert => ({
    value: cert.id,
    label: `${cert.common_name} (${cert.issuer_cn || 'self-signed'})`
  }))
})

const caOptions = computed(() => {
  return cas.value.map(ca => ({
    value: ca.id,
    label: `${ca.name} (${ca.common_name})`
  }))
})

// Dynamic Remote Address UI based on interface type
const remoteAddressPlaceholder = computed(() => {
  switch (formData.value.interface_type) {
    case 'roadwarrior':
      return '%any (accepts all clients)'
    case 'site_to_site':
      return 'e.g., vpn.partner-office.com or 203.0.113.1'
    case 'overlay_providers':
      return 'e.g., vpn.mullvad.net or us-nyc-wg-001.relays.mullvad.net'
    default:
      return 'Remote VPN gateway address'
  }
})

const remoteAddressDescription = computed(() => {
  switch (formData.value.interface_type) {
    case 'roadwarrior':
      return 'Road Warrior servers accept connections from any client (%any is set automatically)'
    case 'site_to_site':
      return 'The IP address or hostname of the remote office VPN gateway'
    case 'overlay_providers':
      return 'The VPN provider server address (check your provider documentation)'
    default:
      return 'Remote VPN gateway hostname or IP'
  }
})

const remoteAddressHelpText = computed(() => {
  switch (formData.value.interface_type) {
    case 'roadwarrior':
      return 'For Road Warrior (server mode), the agent accepts incoming connections from mobile clients. The remote address is automatically set to %any. Clients will connect TO this agent using its public address.'
    case 'site_to_site':
      return 'Enter the public IP or hostname of the remote site VPN gateway. Both sites need each other\'s address configured.'
    case 'overlay_providers':
      return 'Enter the VPN provider\'s server address. Examples: vpn.mullvad.net, us-east.privateinternetaccess.com. Check your provider\'s IKEv2 documentation.'
    default:
      return helpTexts.remoteAddress
  }
})

// Validation
const canProceed = computed(() => {
  switch (currentStep.value) {
    case 0: // Basic
      // For overlay_clients, also require parent provider selection
      if (formData.value.interface_type === 'overlay_clients') {
        return formData.value.agent_id && formData.value.interface_name && formData.value.overlay_provider_interface_id && formData.value.overlay_provider_vpn_type
      }
      return formData.value.agent_id && formData.value.interface_name && formData.value.interface_type
    case 1: // Network
      return formData.value.remote_addrs
    case 2: // Auth
      if (!formData.value.auth_method || !formData.value.local_id) return false
      // Remote Identity is REQUIRED for overlay_providers and site_to_site (security + differentiation)
      if ((formData.value.interface_type === 'overlay_providers' || formData.value.interface_type === 'site_to_site') && !formData.value.remote_id) return false
      if (formData.value.auth_method === 'psk' && !formData.value.psk) return false
      if (formData.value.auth_method === 'pubkey' && !formData.value.local_cert_id && !formData.value.ca_cert_id) return false
      if (formData.value.auth_method === 'eap-mschapv2' && (!formData.value.eap_identity || !formData.value.eap_secret)) return false
      return true
    case 3: // Review
      return true
    default:
      return true
  }
})

// Methods
const selectAgent = (agent) => {
  selectedAgent.value = agent
  formData.value.agent_id = agent.agent_id || agent.id
}

// Create CA and/or Certificate with sensible defaults
const createQuickCertificate = async () => {
  creatingCertificate.value = true
  certificateCreatedMessage.value = ''

  try {
    let caId = null

    // Step 1: Create CA if none exists
    if (cas.value.length === 0) {
      certificateCreationStatus.value = 'Creating CA...'

      const interfaceName = formData.value.interface_name || 'ipsec'
      const agentId = formData.value.agent_id

      if (!agentId) {
        showToast('Please select an agent first', 'error')
        creatingCertificate.value = false
        return
      }

      const caData = {
        agent_id: agentId,
        name: `${interfaceName}-ca`,
        common_name: `${interfaceName} IPSec CA`,
        organization: 'Privycs',
        country: 'DE',
        validity_days: 3650, // 10 years
        key_type: 'rsa',  // Backend default is RSA
        key_size: 4096
      }

      const caResponse = await createIPSecCA(caData)
      caId = caResponse.ca?.id || caResponse.id
      cas.value = [caResponse.ca || caResponse]

      // Small delay for UX feedback
      await new Promise(resolve => setTimeout(resolve, 500))
    } else {
      caId = cas.value[0].id
    }

    // Step 2: Create Client Certificate
    certificateCreationStatus.value = 'Issuing certificate...'

    const interfaceName = formData.value.interface_name || 'ipsec-client'
    const certData = {
      common_name: `${interfaceName}-cert`,
      cert_type: 'client',
      validity_days: 365
    }

    const certResponse = await issueIPSecCertificate(caId, certData)
    const newCert = certResponse.certificate || certResponse

    certificates.value = [...certificates.value, newCert]

    // Auto-select the newly created certificate and CA
    formData.value.local_cert_id = newCert.id
    formData.value.ca_cert_id = caId

    certificateCreatedMessage.value = `Certificate "${newCert.common_name}" created and selected successfully.`
    showToast('Certificate created successfully', 'success')

  } catch (error) {
    console.error('Failed to create certificate:', error)
    showToast(`Failed to create certificate: ${error.message}`, 'error')
  } finally {
    creatingCertificate.value = false
    certificateCreationStatus.value = ''
  }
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
  showPsk.value = false
  showEapSecret.value = false
  creatingCertificate.value = false
  certificateCreationStatus.value = ''
  certificateCreatedMessage.value = ''
  formData.value = {
    agent_id: '',
    interface_name: '',
    interface_type: 'roadwarrior',
    ike_version: 2,
    address: '',
    local_addrs: '',
    remote_addrs: '',
    local_ts: '0.0.0.0/0',
    remote_ts: '0.0.0.0/0',
    encap: false,
    auth_method: 'psk',
    local_id: '',
    remote_id: '',
    psk: '',
    eap_identity: '',
    eap_secret: '',
    local_cert_id: '',
    ca_cert_id: '',
    autostart: true,
    // Overlay client specific
    overlay_provider_interface_id: null,
    overlay_provider_vpn_type: null
  }
  overlayProviderInterfaces.value = []
  emit('close')
}

const createInterface = async () => {
  try {
    creating.value = true

    // Auto-create certificate if pubkey auth with CA but no cert selected
    if (formData.value.auth_method === 'pubkey' && formData.value.ca_cert_id && !formData.value.local_cert_id) {
      try {
        const certName = `${formData.value.interface_name}-cert`
        showToast(`Auto-creating certificate "${certName}"...`, 'info')
        const certResponse = await issueIPSecCertificate(formData.value.ca_cert_id, {
          common_name: certName,
          cert_type: 'client',
          validity_days: 365
        })
        const newCert = certResponse.certificate || certResponse
        formData.value.local_cert_id = newCert.id
        certificates.value = [...certificates.value, newCert]
      } catch (certError) {
        console.error('Failed to auto-create certificate:', certError)
        showToast('Failed to auto-create certificate: ' + (certError.message || 'Unknown error'), 'error')
        creating.value = false
        return
      }
    }

    // Build request payload
    const payload = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: formData.value.interface_type,
      ike_version: formData.value.ike_version,
      auth_method: formData.value.auth_method,
      local_id: formData.value.local_id,
      autostart: formData.value.autostart,
      pq_safe: formData.value.pq_safe
    }

    // Add optional fields
    if (formData.value.address) {
      payload.address = formData.value.address
    }
    if (formData.value.local_addrs) {
      payload.local_addrs = formData.value.local_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.remote_addrs) {
      payload.remote_addrs = formData.value.remote_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.remote_id) {
      payload.remote_id = formData.value.remote_id
    }
    if (formData.value.local_ts) {
      payload.local_ts = formData.value.local_ts.split(',').map(s => s.trim())
    }
    if (formData.value.remote_ts) {
      payload.remote_ts = formData.value.remote_ts.split(',').map(s => s.trim())
    }
    if (formData.value.encap) {
      payload.encap = true
    }

    // Auth-specific fields
    if (formData.value.auth_method === 'psk') {
      payload.psk = formData.value.psk
    } else if (formData.value.auth_method === 'pubkey') {
      // API expects local_certs as array
      if (formData.value.local_cert_id) {
        payload.local_certs = [formData.value.local_cert_id]
      }
      if (formData.value.ca_cert_id) {
        payload.ca_certs = [formData.value.ca_cert_id]
      }
    } else if (formData.value.auth_method === 'eap-mschapv2') {
      payload.eap_identity = formData.value.eap_identity
      payload.eap_secret = formData.value.eap_secret
    }

    // Overlay client specific - add parent provider reference
    if (formData.value.interface_type === 'overlay_clients' && formData.value.overlay_provider_interface_id) {
      payload.overlay_provider_interface_id = formData.value.overlay_provider_interface_id
      payload.overlay_provider_vpn_type = formData.value.overlay_provider_vpn_type
    }

    const response = await createIPSecInterface(payload)

    showToast(`IPSec interface "${formData.value.interface_name}" created successfully`, 'success')
    emit('complete', response)
    closeWizard()
  } catch (error) {
    console.error('Failed to create IPSec interface:', error)
    showToast('Failed to create interface: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    creating.value = false
  }
}

// Helper functions
const getTypeName = (typeId) => {
  const type = interfaceTypes.find(t => t.id === typeId)
  return type?.name || typeId
}

const getAuthName = (methodId) => {
  const method = authMethods.find(m => m.id === methodId)
  return method?.name || methodId
}

// Overlay parent selection helpers
const selectOverlayParent = (provider) => {
  formData.value.overlay_provider_interface_id = provider.id
  formData.value.overlay_provider_vpn_type = provider.vpn_type
}

const isSelectedOverlayParent = (provider) => {
  return formData.value.overlay_provider_interface_id === provider.id &&
         formData.value.overlay_provider_vpn_type === provider.vpn_type
}

const getVpnTypeBadgeClass = (vpnType) => {
  switch (vpnType) {
    case 'wireguard':
      return 'bg-proto-ipsec-600'
    case 'openvpn':
      return 'bg-proto-openvpn-600'
    case 'ipsec':
      return 'bg-info-600'
    default:
      return 'bg-text-tertiary'
  }
}

const getVpnTypeShort = (vpnType) => {
  switch (vpnType) {
    case 'wireguard':
      return 'WG'
    case 'openvpn':
      return 'OV'
    case 'ipsec':
      return 'IP'
    default:
      return '?'
  }
}

const getVpnTypeName = (vpnType) => {
  switch (vpnType) {
    case 'wireguard':
      return 'WireGuard Overlay Provider'
    case 'openvpn':
      return 'OpenVPN Overlay Provider'
    case 'ipsec':
      return 'IPSec Overlay Provider'
    default:
      return 'Unknown Type'
  }
}

// Load overlay provider interfaces from all protocols
const loadOverlayProviders = async () => {
  loadingOverlayProviders.value = true
  try {
    // Fetch overlay providers from the unified API
    const response = await getProviderInterfaces()
    // Response should contain interfaces from all protocols
    overlayProviderInterfaces.value = response.interfaces || response || []
  } catch (error) {
    console.warn('Failed to load overlay provider interfaces:', error)
    overlayProviderInterfaces.value = []
  } finally {
    loadingOverlayProviders.value = false
  }
}

// Fetch CAs and certificates
const fetchCAsAndCerts = async () => {
  try {
    const caResponse = await getIPSecCAs()
    cas.value = caResponse.cas || []

    if (cas.value.length > 0) {
      const allCerts = []
      for (const ca of cas.value) {
        try {
          const certResponse = await getIPSecCertificates(ca.id)
          allCerts.push(...(certResponse.certificates || []))
        } catch (err) {
          console.warn(`Failed to fetch certificates for CA ${ca.id}:`, err)
        }
      }
      certificates.value = allCerts
    }
  } catch (error) {
    console.warn('Failed to fetch CAs:', error)
  }
}

// Auto-set remote_addrs based on interface type and load overlay providers
watch(() => formData.value.interface_type, (newType) => {
  if (newType === 'roadwarrior' || newType === 'overlay_clients') {
    // Both roadwarrior and overlay_clients act as servers accepting incoming connections
    formData.value.remote_addrs = '%any'
  } else if (formData.value.remote_addrs === '%any') {
    // Clear %any when switching to site_to_site or overlay_providers
    formData.value.remote_addrs = ''
  }

  // Load overlay provider interfaces when overlay_clients is selected
  if (newType === 'overlay_clients') {
    loadOverlayProviders()
  } else {
    // Reset overlay selection when switching away from overlay_clients
    formData.value.overlay_provider_interface_id = null
    formData.value.overlay_provider_vpn_type = null
  }
}, { immediate: true })

// Initialize on open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    fetchCAsAndCerts()
  }
}, { immediate: true })
</script>
