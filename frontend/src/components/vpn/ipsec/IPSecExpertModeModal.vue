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
            <DialogPanel class="relative transform overflow-hidden modal text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl">
              <!-- Header -->
              <div class="px-4 py-5 border-b border-border sm:px-6">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-3">
                    <div class="w-10 h-10 rounded-lg flex items-center justify-center bg-info-600">
                      <StrongSwanIcon class="w-6 h-6 text-white" />
                    </div>
                    <div>
                      <h2 class="text-lg font-semibold text-text">Create IPSec/IKEv2 Interface</h2>
                      <p class="text-sm text-text-secondary">Expert Mode - Full Configuration</p>
                    </div>
                  </div>
                  <button
                    type="button"
                    class="rounded-md text-text-secondary hover:text-text"
                    @click="closeModal"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Tab Navigation -->
              <div class="border-b border-border">
                <nav class="grid grid-cols-4 -mb-px px-6" aria-label="Tabs">
                  <button
                    v-for="tab in tabs"
                    :key="tab.id"
                    @click="activeTab = tab.id"
                    :class="[
                      'min-h-[56px] py-3 flex items-center justify-center gap-2 border-b-2 font-medium text-sm transition-colors',
                      activeTab === tab.id
                        ? 'border-info-500 text-info-600 dark:text-info-400'
                        : 'border-transparent text-text-secondary hover:text-text hover:border-border'
                    ]"
                  >
                    <component
                      :is="tab.icon"
                      :class="[
                        activeTab === tab.id ? 'text-info-500' : 'text-text-tertiary',
                        'h-5 w-5 flex-shrink-0'
                      ]"
                    />
                    <span>{{ tab.name }}</span>
                    <!-- Validation indicator - always takes space -->
                    <span
                      :class="['h-2 w-2 rounded-full flex-shrink-0', !isTabValid(tab.id) ? 'bg-error-500' : 'bg-transparent']"
                      :title="!isTabValid(tab.id) ? 'Required fields missing' : ''"
                    ></span>
                  </button>
                </nav>
              </div>

              <!-- Tab Content - Fixed height to prevent modal jumping -->
              <div class="px-4 py-6 sm:px-6 h-[420px] overflow-y-auto">
                <!-- Tab 1: Basic & Identity -->
                <div v-show="activeTab === 'basic'" class="space-y-6">
                  <!-- Basic Configuration -->
                  <div class="grid grid-cols-2 gap-4">
                    <!-- Agent Selection -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Agent <span class="text-error-500">*</span></label>
                      <ThemedSelect
                        v-model="formData.agent_id"
                        :options="agentOptions"
                        placeholder="Select agent..."
                      />
                    </div>

                    <!-- Interface Name -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Interface Name <span class="text-error-500">*</span></label>
                      <input
                        v-model="formData.interface_name"
                        type="text"
                        placeholder="e.g., vpn-provider-us"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                      />
                    </div>

                    <!-- Interface Type -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Interface Type <span class="text-error-500">*</span></label>
                      <ThemedSelect
                        v-model="formData.interface_type"
                        :options="interfaceTypeOptions"
                        placeholder="Select type..."
                      />
                    </div>

                    <!-- IKE Version -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">IKE Version</label>
                      <ThemedSelect
                        v-model="formData.ike_version"
                        :options="ikeVersionOptions"
                        placeholder="Select version..."
                      />
                    </div>
                  </div>

                  <!-- Overlay Client Parent Selection -->
                  <div v-if="formData.interface_type === 'overlay_clients'" class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4">
                    <label class="flex items-center text-sm font-medium text-text mb-3">
                      <GlobeAltIcon class="h-5 w-5 mr-2 text-info-600" />
                      Parent Overlay Provider <span class="text-error-500 ml-1">*</span>
                    </label>
                    <p class="text-xs text-text-secondary mb-3">
                      Select the overlay provider interface that will route traffic from this client.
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
                            No overlay provider interfaces found. Create a WireGuard, OpenVPN, or IPSec overlay provider first.
                          </p>
                        </div>
                      </div>
                    </div>

                    <p v-if="formData.interface_type === 'overlay_clients' && !formData.overlay_provider_interface_id && overlayProviderInterfaces.length > 0 && !loadingOverlayProviders"
                       class="text-xs text-error-500 mb-2">
                      Overlay clients must link to a provider interface.
                    </p>
                    <div v-if="overlayProviderInterfaces.length > 0 && !loadingOverlayProviders" class="space-y-2 max-h-40 overflow-y-auto">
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

                  <!-- Identity Section -->
                  <div class="border-t border-border pt-6">
                    <h4 class="text-sm font-semibold text-text mb-4 flex items-center">
                      <FingerPrintIcon class="h-5 w-5 mr-2 text-info-600" />
                      IKE Identities
                    </h4>

                    <!-- Identity Info Box -->
                    <div class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-3 mb-4">
                      <div class="flex items-start space-x-2">
                        <InformationCircleIcon class="h-5 w-5 text-info-600 dark:text-info-400 mt-0.5 flex-shrink-0" />
                        <div class="flex-1">
                          <p class="text-xs text-info-700 dark:text-info-400">
                            <strong>Local Identity</strong> and <strong>Remote Identity</strong> are the key fields strongSwan uses to differentiate IPSec connections.
                            <span v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="font-semibold"> Both are required for {{ formData.interface_type === 'overlay_providers' ? 'Overlay Provider' : 'Site-to-Site' }} connections.</span>
                          </p>
                        </div>
                      </div>
                    </div>

                    <div class="grid grid-cols-2 gap-4">
                      <!-- Local Identity -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">
                          Local Identity <span class="text-error-500">*</span>
                          <span class="ml-1 px-1 py-0.5 text-xs font-medium bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-400 rounded">Differentiator</span>
                        </label>
                        <input
                          v-model="formData.local_id"
                          type="text"
                          placeholder="user@provider.com"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                        <p class="mt-1 text-xs text-text-tertiary">Must be unique per interface</p>
                      </div>

                      <!-- Remote Identity -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">
                          Remote Identity
                          <span v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="text-error-500">*</span>
                          <span v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="ml-1 px-1 py-0.5 text-xs font-medium bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-400 rounded">Differentiator</span>
                        </label>
                        <input
                          v-model="formData.remote_id"
                          type="text"
                          :placeholder="(formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site') ? 'vpn.provider.com (REQUIRED)' : 'Optional'"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                        <p v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="mt-1 text-xs text-warning-600 dark:text-warning-400">Required for server verification</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Tab 2: Network -->
                <div v-show="activeTab === 'network'" class="space-y-6">
                  <!-- Server VPN Address (for roadwarrior and overlay_clients) -->
                  <div v-if="formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients'">
                    <label class="block text-sm font-medium text-text mb-2">Server VPN Address</label>
                    <input
                      v-model="formData.address"
                      type="text"
                      placeholder="e.g., 10.100.125.254/24"
                      class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono"
                    />
                    <p class="mt-1 text-xs text-text-secondary">Server's IP in CIDR. Defines gateway (10.100.125.254) and client pool (.0/24)</p>
                  </div>

                  <div class="grid grid-cols-2 gap-4">
                    <!-- Local Addresses -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Local Addresses</label>
                      <input
                        v-model="formData.local_addrs"
                        type="text"
                        placeholder="%any (default)"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                      />
                      <p class="mt-1 text-xs text-text-secondary">Comma-separated IPs or %any</p>
                    </div>

                    <!-- Remote Addresses -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Remote Addresses <span class="text-error-500">*</span></label>
                      <input
                        v-model="formData.remote_addrs"
                        type="text"
                        placeholder="vpn.provider.com"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                      />
                      <p class="mt-1 text-xs text-text-secondary">Gateway hostname or IP</p>
                    </div>

                    <!-- Local Port -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Local IKE Port</label>
                      <input
                        v-model.number="formData.local_port"
                        type="number"
                        placeholder="500"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                      />
                    </div>

                    <!-- Remote Port -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Remote IKE Port</label>
                      <input
                        v-model.number="formData.remote_port"
                        type="number"
                        placeholder="500"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                      />
                    </div>

                    <!-- Local Traffic Selector -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Local Traffic Selector</label>
                      <input
                        v-model="formData.local_ts"
                        type="text"
                        placeholder="0.0.0.0/0"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono text-sm"
                      />
                    </div>

                    <!-- Remote Traffic Selector -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Remote Traffic Selector</label>
                      <input
                        v-model="formData.remote_ts"
                        type="text"
                        placeholder="0.0.0.0/0"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono text-sm"
                      />
                    </div>
                  </div>

                  <!-- UDP Encapsulation -->
                  <div class="pt-2">
                    <label class="flex items-center">
                      <input
                        v-model="formData.encap"
                        type="checkbox"
                        class="h-4 w-4 rounded border-border text-info-600 focus:ring-info-600"
                      />
                      <span class="ml-2 text-sm text-text">Force UDP encapsulation (NAT-T)</span>
                    </label>
                    <p class="mt-1 ml-6 text-xs text-text-secondary">Enable for networks with NAT devices between peers</p>
                  </div>
                </div>

                <!-- Tab 3: Authentication -->
                <div v-show="activeTab === 'auth'" class="space-y-6">
                  <div class="grid grid-cols-2 gap-4">
                    <!-- Auth Method -->
                    <div class="col-span-2">
                      <label class="block text-sm font-medium text-text mb-2">Authentication Method <span class="text-error-500">*</span></label>
                      <ThemedSelect
                        v-model="formData.auth_method"
                        :options="authMethodOptions"
                        placeholder="Select method..."
                      />
                    </div>

                    <!-- PSK -->
                    <div v-if="formData.auth_method === 'psk'" class="col-span-2">
                      <label class="block text-sm font-medium text-text mb-2">Pre-Shared Key <span class="text-error-500">*</span></label>
                      <div class="relative">
                        <input
                          v-model="formData.psk"
                          :type="showPsk ? 'text' : 'password'"
                          placeholder="Enter PSK"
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
                      <p class="mt-1 text-xs text-text-secondary">The shared secret key for IKE authentication</p>
                    </div>

                    <!-- EAP Username -->
                    <div v-if="formData.auth_method === 'eap-mschapv2'">
                      <label class="block text-sm font-medium text-text mb-2">EAP Username <span class="text-error-500">*</span></label>
                      <input
                        v-model="formData.eap_identity"
                        type="text"
                        placeholder="VPN username"
                        class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                      />
                    </div>

                    <!-- EAP Password -->
                    <div v-if="formData.auth_method === 'eap-mschapv2'">
                      <label class="block text-sm font-medium text-text mb-2">EAP Password <span class="text-error-500">*</span></label>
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

                    <!-- Certificate Selection (pubkey) -->
                    <div v-if="formData.auth_method === 'pubkey'">
                      <label class="block text-sm font-medium text-text mb-2">CA Certificate <span class="text-error-500">*</span></label>
                      <ThemedSelect
                        v-model="formData.ca_cert_id"
                        :options="caOptions"
                        placeholder="Select CA..."
                      />
                    </div>

                    <div v-if="formData.auth_method === 'pubkey'">
                      <label class="block text-sm font-medium text-text mb-2">Local Certificate</label>
                      <ThemedSelect
                        v-model="formData.local_cert_id"
                        :options="certificateOptions"
                        placeholder="Select certificate..."
                      />
                      <p v-if="!formData.local_cert_id && formData.ca_cert_id" class="mt-1 text-xs text-info-600 dark:text-info-400">
                        Auto-create "{{ formData.interface_name || 'interface' }}-cert" on submit
                      </p>
                    </div>

                    <!-- EAP-TLS Notice -->
                    <div v-if="formData.auth_method === 'eap-tls'" class="col-span-2">
                      <div class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4">
                        <div class="flex items-start space-x-2">
                          <InformationCircleIcon class="h-5 w-5 text-info-600 dark:text-info-400 mt-0.5 flex-shrink-0" />
                          <div class="flex-1">
                            <p class="text-sm text-info-700 dark:text-info-400">
                              EAP-TLS requires certificate-based authentication. Please ensure both local and CA certificates are configured in the PKI management section.
                            </p>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Tab 4: Security & Options -->
                <div v-show="activeTab === 'security'" class="space-y-6">
                  <!-- Cryptographic Settings -->
                  <div>
                    <h4 class="text-sm font-semibold text-text mb-4 flex items-center">
                      <LockClosedIcon class="h-5 w-5 mr-2 text-info-600" />
                      Cryptographic Settings
                    </h4>
                    <div class="grid grid-cols-2 gap-4">
                      <!-- IKE Proposals -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">IKE Proposals</label>
                        <input
                          v-model="formData.ike_proposals"
                          type="text"
                          placeholder="aes256gcm16-sha384-ecp384"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono text-sm"
                        />
                        <p class="mt-1 text-xs text-text-secondary">Comma-separated cipher suites</p>
                      </div>

                      <!-- ESP Proposals -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">ESP Proposals</label>
                        <input
                          v-model="formData.esp_proposals"
                          type="text"
                          placeholder="aes256gcm16-sha384"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono text-sm"
                        />
                        <p class="mt-1 text-xs text-text-secondary">Comma-separated cipher suites</p>
                      </div>

                      <!-- IKE Lifetime -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">IKE Lifetime</label>
                        <input
                          v-model="formData.ike_lifetime"
                          type="text"
                          placeholder="4h"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- ESP Lifetime -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">ESP Lifetime</label>
                        <input
                          v-model="formData.esp_lifetime"
                          type="text"
                          placeholder="1h"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>
                    </div>
                  </div>

                  <!-- Dead Peer Detection -->
                  <div class="border-t border-border pt-6">
                    <h4 class="text-sm font-semibold text-text mb-4 flex items-center">
                      <SignalIcon class="h-5 w-5 mr-2 text-info-600" />
                      Dead Peer Detection (DPD)
                    </h4>
                    <div class="grid grid-cols-3 gap-4">
                      <!-- DPD Delay -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">DPD Delay</label>
                        <input
                          v-model="formData.dpd_delay"
                          type="text"
                          placeholder="30s"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- DPD Timeout -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">DPD Timeout</label>
                        <input
                          v-model="formData.dpd_timeout"
                          type="text"
                          placeholder="120s"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- DPD Action -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">DPD Action</label>
                        <ThemedSelect
                          v-model="formData.dpd_action"
                          :options="dpdActionOptions"
                          placeholder="Select..."
                        />
                      </div>
                    </div>
                  </div>

                  <!-- Actions & Options -->
                  <div class="border-t border-border pt-6">
                    <h4 class="text-sm font-semibold text-text mb-4 flex items-center">
                      <Cog6ToothIcon class="h-5 w-5 mr-2 text-info-600" />
                      Actions & Options
                    </h4>
                    <div class="grid grid-cols-3 gap-4">
                      <!-- Start Action -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Start Action</label>
                        <ThemedSelect
                          v-model="formData.start_action"
                          :options="startActionOptions"
                          placeholder="Select..."
                        />
                      </div>

                      <!-- Close Action -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Close Action</label>
                        <ThemedSelect
                          v-model="formData.close_action"
                          :options="closeActionOptions"
                          placeholder="Select..."
                        />
                      </div>

                      <!-- Rekey Time -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Rekey Time</label>
                        <input
                          v-model="formData.rekey_time"
                          type="text"
                          placeholder="4h"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>
                    </div>

                    <!-- Toggles -->
                    <div class="flex flex-wrap gap-6 mt-6">
                      <label class="flex items-center">
                        <input
                          v-model="formData.mobike"
                          type="checkbox"
                          class="h-4 w-4 rounded border-border text-info-600 focus:ring-info-600"
                        />
                        <span class="ml-2 text-sm text-text">Enable MOBIKE</span>
                      </label>
                      <label class="flex items-center">
                        <input
                          v-model="formData.autostart"
                          type="checkbox"
                          class="h-4 w-4 rounded border-border text-info-600 focus:ring-info-600"
                        />
                        <span class="ml-2 text-sm text-text">Auto-start on boot</span>
                      </label>
                    </div>

                    <!-- Post-Quantum Safe (RFC 8784 PPK) -->
                    <div class="mt-6 rounded-lg border-2 p-4" :class="formData.pq_safe ? 'border-success-300 bg-success-50/40 dark:border-success-700 dark:bg-success-900/20' : 'border-border bg-surface-secondary'">
                      <div class="flex items-start gap-3">
                        <input
                          id="ipsec-expert-pq-safe-toggle"
                          v-model="formData.pq_safe"
                          type="checkbox"
                          class="mt-0.5 h-4 w-4 rounded border-border text-success-600 focus:ring-success-500"
                        />
                        <div class="flex-1">
                          <label for="ipsec-expert-pq-safe-toggle" class="block text-sm font-semibold cursor-pointer" :class="formData.pq_safe ? 'text-success-800 dark:text-success-200' : 'text-text'">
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
                </div>
              </div>

              <!-- Footer -->
              <div class="bg-surface-secondary/50 px-6 py-4 border-t border-border">
                <div class="flex items-center justify-between">
                  <!-- Left side: Cancel or Back -->
                  <div>
                    <button
                      v-if="currentTabIndex === 0"
                      type="button"
                      @click="closeModal"
                      :disabled="creating"
                      class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-secondary disabled:opacity-50 transition-colors"
                    >
                      Cancel
                    </button>
                    <button
                      v-else
                      type="button"
                      @click="goToPreviousTab"
                      :disabled="creating"
                      class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-secondary disabled:opacity-50 transition-colors flex items-center gap-2"
                    >
                      <ChevronLeftIcon class="h-4 w-4" />
                      Back
                    </button>
                  </div>

                  <!-- Right side: Continue or Create -->
                  <div>
                    <button
                      v-if="currentTabIndex < tabs.length - 1"
                      type="button"
                      @click="goToNextTab"
                      class="px-4 py-2 text-sm font-medium text-white bg-info-600 hover:bg-info-500 rounded-lg transition-colors flex items-center gap-2"
                    >
                      Continue
                      <ChevronRightIcon class="h-4 w-4" />
                    </button>
                    <button
                      v-else
                      type="button"
                      :disabled="!canCreate || creating"
                      class="px-4 py-2 text-sm font-medium text-white bg-info-600 hover:bg-info-500 rounded-lg disabled:opacity-50 disabled:cursor-not-allowed transition-colors flex items-center"
                      @click="createInterface"
                    >
                      <svg v-if="creating" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      {{ creating ? 'Creating...' : 'Create Interface' }}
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
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  XMarkIcon,
  EyeIcon,
  EyeSlashIcon,
  GlobeAltIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  InformationCircleIcon,
  FingerPrintIcon,
  LockClosedIcon,
  SignalIcon,
  Cog6ToothIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import { createIPSecInterface, getIPSecCAs, getIPSecCertificates, issueIPSecCertificate } from '@/services/ipsecApi'
import { getProviderInterfaces } from '@/services/overlayApi'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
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

// Tab Navigation
const tabs = [
  { id: 'basic', name: 'Basic & Identity', icon: FingerPrintIcon },
  { id: 'network', name: 'Network', icon: GlobeAltIcon },
  { id: 'auth', name: 'Authentication', icon: LockClosedIcon },
  { id: 'security', name: 'Security & Options', icon: Cog6ToothIcon }
]

const activeTab = ref('basic')

// Tab navigation
const currentTabIndex = computed(() => tabs.findIndex(t => t.id === activeTab.value))

const goToNextTab = () => {
  const nextIndex = currentTabIndex.value + 1
  if (nextIndex < tabs.length) {
    activeTab.value = tabs[nextIndex].id
  }
}

const goToPreviousTab = () => {
  const prevIndex = currentTabIndex.value - 1
  if (prevIndex >= 0) {
    activeTab.value = tabs[prevIndex].id
  }
}

const creating = ref(false)
const showPsk = ref(false)
const showEapSecret = ref(false)

// Data for certificates
const certificates = ref([])
const cas = ref([])

// Overlay provider interfaces (for parent selection)
const overlayProviderInterfaces = ref([])
const loadingOverlayProviders = ref(false)

// Form Data with all options
const formData = ref({
  agent_id: '',
  interface_name: '',
  interface_type: 'roadwarrior',
  ike_version: 2,
  address: '', // Server VPN address in CIDR (e.g., 10.100.125.254/24)
  local_addrs: '',
  remote_addrs: '',
  local_port: null,
  remote_port: null,
  local_ts: '',
  remote_ts: '',
  encap: false,
  auth_method: 'psk',
  local_id: '',
  remote_id: '',
  psk: '',
  eap_identity: '',
  eap_secret: '',
  local_cert_id: '',
  ca_cert_id: '',
  ike_proposals: '',
  esp_proposals: '',
  ike_lifetime: '',
  esp_lifetime: '',
  dpd_delay: '',
  dpd_timeout: '',
  dpd_action: 'restart',
  start_action: 'none',
  close_action: 'none',
  rekey_time: '',
  mobike: true,
  autostart: false,
  // Overlay client specific
  overlay_provider_interface_id: null,
  overlay_provider_vpn_type: null,
  // Post-quantum safe (RFC 8784 PPK). Default OFF — strongSwan-to-
  // strongSwan only, mobile clients (iOS NEVPN, Windows IKEv2) cannot
  // negotiate against a PPK-required interface.
  pq_safe: false
})

// Select options
const agentOptions = computed(() => {
  return props.agents.map(agent => ({
    value: agent.agent_id || agent.id,
    label: agent.agent_id || agent.id
  }))
})

const interfaceTypeOptions = [
  { value: 'roadwarrior', label: 'Road Warrior (Remote Access)' },
  { value: 'site_to_site', label: 'Site-to-Site' },
  { value: 'overlay_providers', label: 'Overlay Provider' },
  { value: 'overlay_clients', label: 'Overlay Client' }
]

const ikeVersionOptions = [
  { value: 2, label: 'IKEv2 (Recommended)' },
  { value: 1, label: 'IKEv1 (Legacy)' }
]

const authMethodOptions = [
  { value: 'psk', label: 'Pre-Shared Key (PSK)' },
  { value: 'pubkey', label: 'X.509 Certificate' },
  { value: 'eap-mschapv2', label: 'EAP-MSCHAPv2' },
  { value: 'eap-tls', label: 'EAP-TLS' }
]

const dpdActionOptions = [
  { value: 'restart', label: 'Restart' },
  { value: 'clear', label: 'Clear' },
  { value: 'trap', label: 'Trap' },
  { value: 'none', label: 'None' }
]

const startActionOptions = [
  { value: 'none', label: 'None' },
  { value: 'trap', label: 'Trap (on-demand)' },
  { value: 'start', label: 'Start (immediate)' }
]

const closeActionOptions = [
  { value: 'none', label: 'None' },
  { value: 'trap', label: 'Trap' },
  { value: 'restart', label: 'Restart' }
]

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

// Tab validation
const isTabValid = (tabId) => {
  switch (tabId) {
    case 'basic':
      if (!formData.value.agent_id || !formData.value.interface_name || !formData.value.local_id) return false
      if ((formData.value.interface_type === 'overlay_providers' || formData.value.interface_type === 'site_to_site') && !formData.value.remote_id) return false
      if (formData.value.interface_type === 'overlay_clients' && !formData.value.overlay_provider_interface_id) return false
      return true
    case 'network':
      return !!formData.value.remote_addrs
    case 'auth':
      if (!formData.value.auth_method) return false
      if (formData.value.auth_method === 'psk' && !formData.value.psk) return false
      if (formData.value.auth_method === 'pubkey' && !formData.value.local_cert_id && !formData.value.ca_cert_id) return false
      if (formData.value.auth_method === 'eap-mschapv2' && (!formData.value.eap_identity || !formData.value.eap_secret)) return false
      return true
    case 'security':
      return true // Security tab has no required fields
    default:
      return true
  }
}

// Overall Validation
const canCreate = computed(() => {
  return isTabValid('basic') && isTabValid('network') && isTabValid('auth')
})

// Methods
const closeModal = () => {
  activeTab.value = 'basic'
  showPsk.value = false
  showEapSecret.value = false
  overlayProviderInterfaces.value = []
  formData.value = {
    agent_id: '',
    interface_name: '',
    interface_type: 'roadwarrior',
    ike_version: 2,
    address: '',
    local_addrs: '',
    remote_addrs: '',
    local_port: null,
    remote_port: null,
    local_ts: '',
    remote_ts: '',
    encap: false,
    auth_method: 'psk',
    local_id: '',
    remote_id: '',
    psk: '',
    eap_identity: '',
    eap_secret: '',
    local_cert_id: '',
    ca_cert_id: '',
    ike_proposals: '',
    esp_proposals: '',
    ike_lifetime: '',
    esp_lifetime: '',
    dpd_delay: '',
    dpd_timeout: '',
    dpd_action: 'restart',
    start_action: 'none',
    close_action: 'none',
    rekey_time: '',
    mobike: true,
    autostart: false,
    overlay_provider_interface_id: null,
    overlay_provider_vpn_type: null,
    pq_safe: false
  }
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

    // Build request payload with all provided values
    const payload = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: formData.value.interface_type,
      ike_version: formData.value.ike_version,
      auth_method: formData.value.auth_method,
      local_id: formData.value.local_id,
      mobike: formData.value.mobike,
      autostart: formData.value.autostart,
      pq_safe: formData.value.pq_safe
    }

    // Network settings
    if (formData.value.address) {
      payload.address = formData.value.address
    }
    if (formData.value.local_addrs) {
      payload.local_addrs = formData.value.local_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.remote_addrs) {
      payload.remote_addrs = formData.value.remote_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.local_port) payload.local_port = formData.value.local_port
    if (formData.value.remote_port) payload.remote_port = formData.value.remote_port
    if (formData.value.local_ts) {
      payload.local_ts = formData.value.local_ts.split(',').map(s => s.trim())
    }
    if (formData.value.remote_ts) {
      payload.remote_ts = formData.value.remote_ts.split(',').map(s => s.trim())
    }
    if (formData.value.encap) payload.encap = true
    if (formData.value.remote_id) payload.remote_id = formData.value.remote_id

    // Authentication
    if (formData.value.auth_method === 'psk') {
      payload.psk = formData.value.psk
    } else if (formData.value.auth_method === 'pubkey') {
      // API expects local_certs and ca_certs as arrays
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

    // Crypto settings
    if (formData.value.ike_proposals) {
      payload.ike_proposals = formData.value.ike_proposals.split(',').map(s => s.trim())
    }
    if (formData.value.esp_proposals) {
      payload.esp_proposals = formData.value.esp_proposals.split(',').map(s => s.trim())
    }
    if (formData.value.ike_lifetime) payload.ike_lifetime = formData.value.ike_lifetime
    if (formData.value.esp_lifetime) payload.esp_lifetime = formData.value.esp_lifetime

    // DPD and actions
    if (formData.value.dpd_delay) payload.dpd_delay = formData.value.dpd_delay
    if (formData.value.dpd_timeout) payload.dpd_timeout = formData.value.dpd_timeout
    if (formData.value.dpd_action) payload.dpd_action = formData.value.dpd_action
    if (formData.value.start_action) payload.start_action = formData.value.start_action
    if (formData.value.close_action) payload.close_action = formData.value.close_action
    if (formData.value.rekey_time) payload.rekey_time = formData.value.rekey_time

    // Overlay client specific - add parent provider reference
    if (formData.value.interface_type === 'overlay_clients' && formData.value.overlay_provider_interface_id) {
      payload.overlay_provider_interface_id = formData.value.overlay_provider_interface_id
      payload.overlay_provider_vpn_type = formData.value.overlay_provider_vpn_type
    }

    const response = await createIPSecInterface(payload)

    showToast(`IPSec interface "${formData.value.interface_name}" created successfully`, 'success')
    emit('complete', response)
    closeModal()
  } catch (error) {
    console.error('Failed to create IPSec interface:', error)
    showToast('Failed to create interface: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    creating.value = false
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

// Load overlay provider interfaces from all protocols
const loadOverlayProviders = async () => {
  loadingOverlayProviders.value = true
  try {
    const response = await getProviderInterfaces()
    overlayProviderInterfaces.value = response.interfaces || response || []
  } catch (error) {
    console.warn('Failed to load overlay provider interfaces:', error)
    overlayProviderInterfaces.value = []
  } finally {
    loadingOverlayProviders.value = false
  }
}

// Overlay provider selection helpers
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

// Watch interface type changes to load overlay providers
watch(() => formData.value.interface_type, (newType) => {
  // Auto-set remote_addrs for server-type interfaces
  if (newType === 'roadwarrior' || newType === 'overlay_clients') {
    formData.value.remote_addrs = '%any'
  } else if (formData.value.remote_addrs === '%any') {
    formData.value.remote_addrs = ''
  }

  if (newType === 'overlay_clients') {
    loadOverlayProviders()
  } else {
    formData.value.overlay_provider_interface_id = null
    formData.value.overlay_provider_vpn_type = null
  }
})

// Initialize on open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    fetchCAsAndCerts()
    // Load overlay providers if overlay_clients is already selected
    if (formData.value.interface_type === 'overlay_clients') {
      loadOverlayProviders()
    }
  }
}, { immediate: true })
</script>
