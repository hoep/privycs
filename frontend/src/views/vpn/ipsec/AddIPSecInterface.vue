<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="max-w-4xl mx-auto px-6 py-6">
        <div class="flex items-center space-x-4">
          <router-link
            to="/vpn/ipsec/interfaces"
            class="flex items-center justify-center w-10 h-10 rounded-lg bg-surface-secondary hover:bg-surface-tertiary transition-colors"
          >
            <ArrowLeftIcon class="w-5 h-5 text-text-secondary" />
          </router-link>
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-info-600 rounded-lg flex items-center justify-center">
              <StrongSwanIcon class="w-6 h-6 text-white" />
            </div>
            <div>
              <span class="ekg">// CREATE IPSEC INTERFACE</span>
              <h1 class="text-2xl font-semibold text-text">Create IPSec Interface</h1>
              <p class="text-sm text-text-secondary">Configure a new IKEv2/IPSec connection</p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-4xl mx-auto px-6 py-8">
      <!-- Progress Steps -->
      <nav aria-label="Progress" class="mb-8">
        <ol class="flex items-center justify-between">
          <li v-for="(step, index) in steps" :key="step.id" class="relative flex-1">
            <div class="flex items-center">
              <span
                :class="[
                  currentStep > index
                    ? 'bg-info-600 text-white'
                    : currentStep === index
                    ? 'bg-info-600 text-white ring-4 ring-info-100 dark:ring-info-900/30'
                    : 'bg-surface-secondary text-text-secondary',
                  'flex h-10 w-10 items-center justify-center rounded-full font-semibold'
                ]"
              >
                <CheckIcon v-if="currentStep > index" class="h-5 w-5" />
                <span v-else>{{ index + 1 }}</span>
              </span>
              <span
                v-if="index < steps.length - 1"
                :class="[
                  currentStep > index ? 'bg-info-600' : 'bg-border',
                  'h-0.5 flex-1 mx-2'
                ]"
              ></span>
            </div>
            <span class="absolute -bottom-6 left-0 text-xs font-medium" :class="[currentStep >= index ? 'text-info-600' : 'text-text-secondary', currentStep === index ? '' : 'hidden sm:block']">
              {{ step.name }}
            </span>
          </li>
        </ol>
      </nav>

      <div class="mt-12">
        <!-- Step 1: Basic Configuration -->
        <div v-show="currentStep === 0" class="card p-6">
          <h2 class="text-lg font-semibold text-text mb-6">Basic Configuration</h2>

          <div class="space-y-6">
            <!-- Agent Selection -->
            <div>
              <label class="flex items-center text-sm font-medium text-text mb-2">
                Agent <span class="text-danger-500 ml-1">*</span>
                <HelpTooltip :text="helpTexts.agent" />
              </label>
              <AppListbox
                v-model="formData.agent_id"
                :options="agents.map(a => ({ value: a.id, label: a.id }))"
                placeholder="Select an agent..."
              />
              <p class="mt-1.5 text-xs text-text-secondary">The agent where this IPSec interface will be created</p>
            </div>

            <!-- Interface Name -->
            <div>
              <label class="flex items-center text-sm font-medium text-text mb-2">
                Interface Name <span class="text-danger-500 ml-1">*</span>
                <HelpTooltip :text="helpTexts.interfaceName" />
              </label>
              <input
                v-model="formData.interface_name"
                type="text"
                placeholder="e.g., vpn-mullvad-de"
                class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
              />
              <p class="mt-1.5 text-xs text-text-secondary">Used in swanctl configuration (no spaces, lowercase)</p>
            </div>

            <!-- Interface Type -->
            <div>
              <label class="flex items-center text-sm font-medium text-text mb-2">
                Interface Type <span class="text-danger-500 ml-1">*</span>
                <HelpTooltip :text="helpTexts.interfaceType" />
              </label>
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                <button
                  v-for="type in interfaceTypes"
                  :key="type.value"
                  @click="formData.interface_type = type.value"
                  :class="[
                    formData.interface_type === type.value
                      ? 'ring-2 ring-info-600 bg-info-50 dark:bg-info-900/20'
                      : 'ring-1 ring-border hover:ring-info-400',
                    'rounded-lg p-4 text-left transition-all'
                  ]"
                >
                  <component :is="type.icon" class="h-6 w-6 mb-2" :class="formData.interface_type === type.value ? 'text-info-600' : 'text-text-secondary'" />
                  <p class="font-medium text-text">{{ type.label }}</p>
                  <p class="text-xs text-text-secondary mt-1">{{ type.description }}</p>
                </button>
              </div>
            </div>

            <!-- IKE Version -->
            <div>
              <label class="flex items-center text-sm font-medium text-text mb-2">
                IKE Version
                <HelpTooltip :text="helpTexts.ikeVersion" />
              </label>
              <AppRadioGroup
                v-model="formData.ike_version"
                layout="inline"
                :options="[
                  { value: 2, label: 'IKEv2 (Recommended)' },
                  { value: 1, label: 'IKEv1 (Legacy)' },
                ]"
              />
            </div>
          </div>
        </div>

        <!-- Step 2: Network Configuration -->
        <div v-show="currentStep === 1" class="card p-6">
          <h2 class="text-lg font-semibold text-text mb-6">Network Configuration</h2>

          <div class="space-y-6">
            <!-- Server Address (for roadwarrior and overlay_clients) -->
            <div v-if="formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients'">
              <label class="flex items-center text-sm font-medium text-text mb-2">
                Server VPN Address <span class="text-danger-500 ml-1">*</span>
                <HelpTooltip :text="helpTexts.serverAddress" />
              </label>
              <input
                v-model="formData.address"
                type="text"
                placeholder="e.g., 10.100.125.254/24"
                class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background font-mono"
              />
              <p class="mt-1.5 text-xs text-text-secondary">Server's IP in CIDR notation. Defines gateway (10.100.125.254) and client pool network (10.100.125.0/24)</p>
              <SubnetWarning :cidr="formData.address" />
            </div>

            <!-- Local Addresses -->
            <div>
              <label class="flex items-center text-sm font-medium text-text mb-2">
                Local Addresses
                <HelpTooltip :text="helpTexts.localAddrs" />
              </label>
              <input
                v-model="formData.local_addrs"
                type="text"
                placeholder="%any (default) or specific IPs"
                class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
              />
              <p class="mt-1.5 text-xs text-text-secondary">Leave empty for %any (all interfaces), or comma-separated IPs</p>
            </div>

            <!-- Remote Addresses -->
            <div>
              <label class="flex items-center text-sm font-medium text-text mb-2">
                Remote Addresses <span v-if="formData.interface_type !== 'roadwarrior' && formData.interface_type !== 'overlay_clients'" class="text-danger-500 ml-1">*</span>
                <HelpTooltip :text="helpTexts.remoteAddrs" />
              </label>
              <input
                v-model="formData.remote_addrs"
                type="text"
                placeholder="e.g., vpn.example.com or 203.0.113.1"
                class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
              />
              <p class="mt-1.5 text-xs text-text-secondary">Remote VPN gateway hostname or IP (comma-separated for multiple)</p>
            </div>

            <!-- Ports -->
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  Local IKE Port
                  <HelpTooltip :text="helpTexts.localPort" />
                </label>
                <NumberInput
                  v-model="formData.local_port"
                  placeholder="500"
                />
              </div>
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  Remote IKE Port
                  <HelpTooltip :text="helpTexts.remotePort" />
                </label>
                <NumberInput
                  v-model="formData.remote_port"
                  placeholder="500"
                />
              </div>
            </div>

            <!-- Traffic Selectors -->
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  Local Traffic Selector
                  <HelpTooltip :text="helpTexts.localTs" />
                </label>
                <input
                  v-model="formData.local_ts"
                  type="text"
                  placeholder="0.0.0.0/0"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
                />
                <p class="mt-1.5 text-xs text-text-secondary">Networks to send through tunnel</p>
              </div>
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  Remote Traffic Selector
                  <HelpTooltip :text="helpTexts.remoteTs" />
                </label>
                <input
                  v-model="formData.remote_ts"
                  type="text"
                  placeholder="0.0.0.0/0"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
                />
                <p class="mt-1.5 text-xs text-text-secondary">Networks reachable via tunnel</p>
              </div>
            </div>

            <!-- UDP Encapsulation -->
            <div class="flex items-center gap-2">
              <AppSwitch v-model="formData.encap" />
              <label class="text-sm text-text flex items-center">
                Force UDP encapsulation (NAT-T)
                <HelpTooltip :text="helpTexts.encap" />
              </label>
            </div>
          </div>
        </div>

        <!-- Step 3: Authentication -->
        <div v-show="currentStep === 2" class="card p-6">
          <h2 class="text-lg font-semibold text-text mb-6">Authentication</h2>

          <div class="space-y-6">
            <!-- Auth Method -->
            <div>
              <label class="flex items-center text-sm font-medium text-text mb-2">
                Authentication Method <span class="text-danger-500 ml-1">*</span>
                <HelpTooltip :text="helpTexts.authMethod" />
              </label>
              <div class="grid grid-cols-2 gap-4">
                <button
                  v-for="method in authMethods"
                  :key="method.value"
                  @click="formData.auth_method = method.value"
                  :class="[
                    formData.auth_method === method.value
                      ? 'ring-2 ring-info-600 bg-info-50 dark:bg-info-900/20'
                      : 'ring-1 ring-border hover:ring-info-400',
                    'rounded-lg p-4 text-left transition-all'
                  ]"
                >
                  <component :is="method.icon" class="h-5 w-5 mb-2" :class="formData.auth_method === method.value ? 'text-info-600' : 'text-text-secondary'" />
                  <p class="font-medium text-text">{{ method.label }}</p>
                  <p class="text-xs text-text-secondary mt-1">{{ method.description }}</p>
                </button>
              </div>
            </div>

            <!-- Local ID -->
            <div>
              <label class="flex items-center text-sm font-medium text-text mb-2">
                Local Identity <span class="text-danger-500 ml-1">*</span>
                <HelpTooltip :text="helpTexts.localId" />
              </label>
              <input
                v-model="formData.local_id"
                type="text"
                placeholder="e.g., user@example.com or CN=client"
                class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
              />
              <p class="mt-1.5 text-xs text-text-secondary">Your identity (email, DN, or @fqdn)</p>
            </div>

            <!-- Remote ID -->
            <div>
              <label class="flex items-center text-sm font-medium text-text mb-2">
                Remote Identity
                <HelpTooltip :text="helpTexts.remoteId" />
              </label>
              <input
                v-model="formData.remote_id"
                type="text"
                placeholder="e.g., vpn.provider.com"
                class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
              />
              <p class="mt-1.5 text-xs text-text-secondary">Leave empty to accept any remote identity</p>
            </div>

            <!-- PSK (for psk auth) -->
            <div v-if="formData.auth_method === 'psk'">
              <label class="flex items-center text-sm font-medium text-text mb-2">
                Pre-Shared Key <span class="text-danger-500 ml-1">*</span>
                <HelpTooltip :text="helpTexts.psk" />
              </label>
              <div class="relative">
                <input
                  v-model="formData.psk"
                  :type="showPsk ? 'text' : 'password'"
                  placeholder="Enter pre-shared key"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 pr-10 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background font-mono"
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
              <p class="mt-1.5 text-xs text-text-secondary">Will be encrypted before storage</p>
            </div>

            <!-- Certificate Selection (for pubkey auth) -->
            <div v-if="formData.auth_method === 'pubkey'" class="space-y-4">
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  Local Certificate
                  <HelpTooltip :text="helpTexts.localCert" />
                </label>
                <AppListbox
                  v-model="formData.local_cert_id"
                  :options="certificates.map(c => ({ value: c.id, label: c.ca_name ? `${c.common_name} (${c.ca_name})` : c.common_name }))"
                  placeholder="Select certificate..."
                />
              </div>
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  CA Certificate
                  <HelpTooltip :text="helpTexts.caCert" />
                </label>
                <AppListbox
                  v-model="formData.ca_cert_id"
                  :options="cas.map(c => ({ value: c.id, label: `${c.name} (${c.common_name})` }))"
                  placeholder="Select CA..."
                />
              </div>
            </div>

            <!-- EAP Username/Password (for eap-mschapv2) -->
            <div v-if="formData.auth_method === 'eap-mschapv2'" class="space-y-4">
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  EAP Username <span class="text-danger-500 ml-1">*</span>
                  <HelpTooltip :text="helpTexts.eapUsername" />
                </label>
                <input
                  v-model="formData.eap_identity"
                  type="text"
                  placeholder="VPN username"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
                />
              </div>
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  EAP Password <span class="text-danger-500 ml-1">*</span>
                  <HelpTooltip :text="helpTexts.eapPassword" />
                </label>
                <div class="relative">
                  <input
                    v-model="formData.eap_secret"
                    :type="showEapSecret ? 'text' : 'password'"
                    placeholder="VPN password"
                    class="block w-full rounded-lg border-0 py-2.5 px-3 pr-10 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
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
          </div>
        </div>

        <!-- Step 4: Advanced Settings -->
        <div v-show="currentStep === 3" class="card p-6">
          <h2 class="text-lg font-semibold text-text mb-6">Advanced Settings</h2>

          <div class="space-y-6">
            <!-- Crypto Proposals -->
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  IKE Proposals
                  <HelpTooltip :text="helpTexts.ikeProposals" />
                </label>
                <input
                  v-model="formData.ike_proposals"
                  type="text"
                  placeholder="aes256gcm16-sha384-ecp384"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background font-mono text-sm"
                />
              </div>
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  ESP Proposals
                  <HelpTooltip :text="helpTexts.espProposals" />
                </label>
                <input
                  v-model="formData.esp_proposals"
                  type="text"
                  placeholder="aes256gcm16-sha384"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background font-mono text-sm"
                />
              </div>
            </div>

            <!-- Lifetimes -->
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  IKE Lifetime
                  <HelpTooltip :text="helpTexts.ikeLifetime" />
                </label>
                <input
                  v-model="formData.ike_lifetime"
                  type="text"
                  placeholder="4h"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
                />
              </div>
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  ESP Lifetime
                  <HelpTooltip :text="helpTexts.espLifetime" />
                </label>
                <input
                  v-model="formData.esp_lifetime"
                  type="text"
                  placeholder="1h"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
                />
              </div>
            </div>

            <!-- DPD Settings -->
            <div class="grid grid-cols-3 gap-4">
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  DPD Delay
                  <HelpTooltip :text="helpTexts.dpdDelay" />
                </label>
                <input
                  v-model="formData.dpd_delay"
                  type="text"
                  placeholder="30s"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
                />
              </div>
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  DPD Timeout
                  <HelpTooltip :text="helpTexts.dpdTimeout" />
                </label>
                <input
                  v-model="formData.dpd_timeout"
                  type="text"
                  placeholder="120s"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 bg-background"
                />
              </div>
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  DPD Action
                  <HelpTooltip :text="helpTexts.dpdAction" />
                </label>
                <AppListbox
                  v-model="formData.dpd_action"
                  :options="[
                    { value: 'restart', label: 'Restart' },
                    { value: 'clear', label: 'Clear' },
                    { value: 'trap', label: 'Trap' },
                    { value: 'none', label: 'None' },
                  ]"
                  placeholder="Select DPD action..."
                />
              </div>
            </div>

            <!-- Actions -->
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  Start Action
                  <HelpTooltip :text="helpTexts.startAction" />
                </label>
                <AppListbox
                  v-model="formData.start_action"
                  :options="[
                    { value: 'none', label: 'None' },
                    { value: 'trap', label: 'Trap (on-demand)' },
                    { value: 'start', label: 'Start (immediate)' },
                  ]"
                  placeholder="Select start action..."
                />
              </div>
              <div>
                <label class="flex items-center text-sm font-medium text-text mb-2">
                  Close Action
                  <HelpTooltip :text="helpTexts.closeAction" />
                </label>
                <AppListbox
                  v-model="formData.close_action"
                  :options="[
                    { value: 'none', label: 'None' },
                    { value: 'trap', label: 'Trap' },
                    { value: 'restart', label: 'Restart' },
                  ]"
                  placeholder="Select close action..."
                />
              </div>
            </div>

            <!-- Toggles -->
            <div class="space-y-3">
              <div class="flex items-center gap-2">
                <AppSwitch v-model="formData.mobike" />
                <label class="text-sm text-text flex items-center">
                  Enable MOBIKE (mobile IKE)
                  <HelpTooltip :text="helpTexts.mobike" />
                </label>
              </div>
              <div class="flex items-center gap-2">
                <AppSwitch v-model="formData.autostart" />
                <label class="text-sm text-text flex items-center">
                  Start automatically on agent boot
                  <HelpTooltip :text="helpTexts.autostart" />
                </label>
              </div>
            </div>

            <!-- Post-Quantum Safe (RFC 8784 PPK) -->
            <div class="mt-6 rounded-lg border-2 p-4" :class="formData.pq_safe ? 'border-success-300 bg-success-50/40 dark:border-success-700 dark:bg-success-900/20' : 'border-border bg-surface-secondary'">
              <div class="flex items-start gap-3">
                <AppSwitch v-model="formData.pq_safe" class="mt-0.5" />
                <div class="flex-1">
                  <label class="block text-sm font-semibold cursor-pointer" :class="formData.pq_safe ? 'text-success-800 dark:text-success-200' : 'text-text'">
                    PQ-Safe (Post-Quantum Resistant)
                  </label>
                  <p class="mt-1 text-xs" :class="formData.pq_safe ? 'text-success-700 dark:text-success-300' : 'text-text-secondary'">
                    Gives every client its own 256-bit RFC 8784 Postquantum Preshared Key (PPK), mixed into the IKE_AUTH exchange. The tunnel stays confidential against future quantum attacks as long as either the classical (EC)DH agreement or the PPK remains unbroken, the same protection the WireGuard preshared keys give.
                  </p>
                  <div v-if="formData.pq_safe" class="mt-2 rounded bg-warning-50 dark:bg-warning-900/30 p-2 border border-warning-200 dark:border-warning-800">
                    <p class="text-xs text-warning-800 dark:text-warning-200">
                      Starts in <strong>optional</strong> mode: clients that cannot use a PPK (Windows IKEv2, the native iOS/macOS profile) still connect without it. Switch to <strong>required</strong> in the interface settings once all clients have a fresh profile.
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Step 5: Review -->
        <div v-show="currentStep === 4" class="card p-6">
          <h2 class="text-lg font-semibold text-text mb-6">Review Configuration</h2>

          <div class="space-y-6">
            <!-- Summary -->
            <dl class="divide-y divide-border">
              <div class="py-3 grid grid-cols-3 gap-4">
                <dt class="text-sm font-medium text-text-secondary">Agent</dt>
                <dd class="text-sm text-text col-span-2">{{ formData.agent_id }}</dd>
              </div>
              <div class="py-3 grid grid-cols-3 gap-4">
                <dt class="text-sm font-medium text-text-secondary">Interface Name</dt>
                <dd class="text-sm text-text col-span-2 font-mono">{{ formData.interface_name }}</dd>
              </div>
              <div class="py-3 grid grid-cols-3 gap-4">
                <dt class="text-sm font-medium text-text-secondary">Type</dt>
                <dd class="text-sm text-text col-span-2">{{ getTypeLabel(formData.interface_type) }}</dd>
              </div>
              <div class="py-3 grid grid-cols-3 gap-4">
                <dt class="text-sm font-medium text-text-secondary">IKE Version</dt>
                <dd class="text-sm text-text col-span-2">IKEv{{ formData.ike_version }}</dd>
              </div>
              <div class="py-3 grid grid-cols-3 gap-4">
                <dt class="text-sm font-medium text-text-secondary">Remote Address</dt>
                <dd class="text-sm text-text col-span-2 font-mono">{{ formData.remote_addrs || '%any' }}</dd>
              </div>
              <div class="py-3 grid grid-cols-3 gap-4">
                <dt class="text-sm font-medium text-text-secondary">Authentication</dt>
                <dd class="text-sm text-text col-span-2">{{ getAuthLabel(formData.auth_method) }}</dd>
              </div>
              <div class="py-3 grid grid-cols-3 gap-4">
                <dt class="text-sm font-medium text-text-secondary">Local Identity</dt>
                <dd class="text-sm text-text col-span-2">{{ formData.local_id }}</dd>
              </div>
              <div class="py-3 grid grid-cols-3 gap-4">
                <dt class="text-sm font-medium text-text-secondary">Autostart</dt>
                <dd class="text-sm text-text col-span-2">{{ formData.autostart ? 'Yes' : 'No' }}</dd>
              </div>
              <div class="py-3 grid grid-cols-3 gap-4">
                <dt class="text-sm font-medium text-text-secondary">PQ-Safe</dt>
                <dd class="text-sm col-span-2 flex items-center gap-2" :class="formData.pq_safe ? 'text-success-700 dark:text-success-300 font-medium' : 'text-text'">
                  <span :class="formData.pq_safe ? 'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-success-100 dark:bg-success-900/30' : ''">
                    {{ formData.pq_safe ? 'Enabled (RFC 8784 PPK)' : 'Disabled (classical only)' }}
                  </span>
                </dd>
              </div>
            </dl>

            <!-- Warnings -->
            <div v-if="formData.auth_method === 'psk'" class="rounded-md bg-warning-50 dark:bg-warning-900/20 p-4">
              <div class="flex">
                <ExclamationTriangleIcon class="h-5 w-5 text-warning-400" aria-hidden="true" />
                <div class="ml-3">
                  <h3 class="text-sm font-medium text-warning-800 dark:text-warning-300">Security Note</h3>
                  <p class="mt-2 text-sm text-warning-700 dark:text-warning-400">
                    Pre-shared keys are encrypted before storage, but certificate-based authentication provides stronger security.
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Navigation Buttons -->
        <div class="flex items-center justify-between mt-8">
          <button
            v-if="currentStep > 0"
            @click="currentStep--"
            class="inline-flex items-center rounded-md bg-surface px-4 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary"
          >
            <ArrowLeftIcon class="h-4 w-4 mr-2" />
            Previous
          </button>
          <div v-else></div>

          <div class="flex space-x-3">
            <router-link
              to="/vpn/ipsec/interfaces"
              class="inline-flex items-center rounded-md bg-surface px-4 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary"
            >
              Cancel
            </router-link>
            <button
              v-if="currentStep < steps.length - 1"
              @click="nextStep"
              :disabled="!canProceed"
              class="inline-flex items-center rounded-md bg-info-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Next
              <ArrowRightIcon class="h-4 w-4 ml-2" />
            </button>
            <button
              v-else
              @click="createInterface"
              :disabled="creating"
              class="inline-flex items-center rounded-md bg-info-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500 disabled:opacity-50"
            >
              <span v-if="creating">Creating...</span>
              <span v-else>Create Interface</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useToast } from '@/composables/useToast'
import AppListbox from '@/components/ui/AppListbox.vue'
import SubnetWarning from '@/components/ui/SubnetWarning.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppRadioGroup from '@/components/ui/AppRadioGroup.vue'
import {
  ArrowLeftIcon,
  ArrowRightIcon,
  CheckIcon,
  EyeIcon,
  EyeSlashIcon,
  ExclamationTriangleIcon,
  UserGroupIcon,
  BuildingOfficeIcon,
  GlobeAltIcon,
  LockClosedIcon,
  ShieldCheckIcon,
  UserIcon,
  IdentificationIcon,
  ServerIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import { createIPSecInterface, getIPSecCAs, getIPSecCertificates } from '@/services/ipsecApi'
import { apiRequest } from '@/config/api'
import HelpTooltip from '@/components/ui/HelpTooltip.vue'

// Help text definitions for all form fields (English)
const helpTexts = {
  // Basic Configuration
  agent: tr('The Privycs agent that will manage this IPSec connection. Each agent runs on a server and handles VPN tunnel establishment and traffic routing.'),
  interfaceName: tr('A unique identifier for this connection used in strongSwan swanctl configuration. Use lowercase letters, numbers, and hyphens only.'),
  interfaceType: tr('Road Warrior: for mobile clients connecting from various locations. Site-to-Site: for permanent connections between two fixed networks. Overlay Exit: for routing traffic through external VPN providers.'),
  ikeVersion: tr('IKEv2 offers better security, MOBIKE support for seamless network switching, and faster reconnection. Use IKEv1 only for legacy device compatibility.'),

  // Network Configuration
  serverAddress: tr('The server\'s VPN address in CIDR notation (e.g., 10.100.125.254/24). This defines both the gateway IP (10.100.125.254) that clients route through, and the network range (10.100.125.0/24) for the virtual IP pool. Similar to WireGuard and OpenVPN address configuration.'),
  localAddrs: tr('Local IP address(es) for the VPN endpoint. Use %any (default) to listen on all interfaces, or specify explicit IPs for multi-homed setups.'),
  remoteAddrs: tr('Remote VPN gateway hostname or IP address. Can be comma-separated for multiple addresses (failover). Use %any for Road Warrior servers.'),
  localPort: tr('Local UDP port for IKE negotiation. Default is 500, or 4500 when NAT-T is used. Only change if you have specific port requirements.'),
  remotePort: tr('Remote UDP port for IKE negotiation. Default is 500. Some providers use non-standard ports for obfuscation.'),
  localTs: tr('Traffic selector defining which local networks to route through the tunnel. CIDR format (e.g., 10.0.0.0/24). Use 0.0.0.0/0 for all traffic.'),
  remoteTs: tr('Traffic selector for remote networks accessible via tunnel. Use 0.0.0.0/0 to route all traffic, or specific subnets for split tunneling.'),
  encap: tr('Force UDP encapsulation (NAT-T) on port 4500 even without NAT detection. Enable if ESP protocol is blocked by your ISP or firewall.'),

  // Authentication
  authMethod: tr('PSK: shared secret (simple but less scalable). Certificate: X.509 for strongest security. EAP-MSCHAPv2: username/password via EAP. EAP-TLS: certificate via EAP.'),
  localId: tr('This endpoint\'s identity during IKE negotiation. Formats: email (user@example.com), FQDN (@hostname), Distinguished Name (CN=...), or IP address.'),
  remoteId: tr('Expected identity of the remote endpoint. Leave empty or %any to accept any identity. Required for strict identity matching.'),
  psk: tr('Shared secret string known by both endpoints. Should be at least 32 random characters. Avoid dictionary words or predictable patterns.'),
  localCert: tr('Your X.509 certificate for this endpoint. Must include the private key. Used to prove your identity to the remote peer.'),
  caCert: tr('Certificate Authority used to verify remote certificates. All valid client/peer certificates must be signed by this CA or its intermediates.'),
  eapUsername: tr('Username for EAP authentication. Typically provided by your VPN provider or from Active Directory/LDAP.'),
  eapPassword: tr('Password for EAP authentication. Will be encrypted before storage in the database.'),

  // Advanced Settings
  ikeProposals: tr('Cryptographic algorithms for IKE SA negotiation. Format: encryption-integrity-dhgroup (e.g., aes256gcm16-sha384-ecp384). Leave empty for strongSwan defaults.'),
  espProposals: tr('Cryptographic algorithms for ESP (data encryption). Format: encryption-integrity (e.g., aes256gcm16-sha384). Leave empty for strongSwan defaults.'),
  ikeLifetime: tr('How long the IKE SA remains valid before rekeying. Format: number with suffix (s/m/h/d). Default: 4h. Shorter = more secure but more overhead.'),
  espLifetime: tr('How long the ESP SA (child SA) remains valid. Format: number with suffix. Default: 1h. Should be shorter than IKE lifetime.'),
  dpdDelay: tr('Dead Peer Detection interval - how often to check if the peer is alive. Format: number with suffix (e.g., 30s). Default: 30s.'),
  dpdTimeout: tr('Time to wait for DPD response before declaring peer dead. Format: number with suffix (e.g., 120s). Should be > dpdDelay.'),
  dpdAction: tr('Action when peer is declared dead. Restart: reconnect immediately. Clear: remove SA. Trap: install trap policy. None: do nothing.'),
  startAction: tr('Action on strongSwan startup. None: passive wait. Trap: on-demand connection. Start: initiate connection immediately.'),
  closeAction: tr('Action when SA is closed by peer. None: do nothing. Trap: install trap for on-demand. Restart: reconnect immediately.'),
  mobike: tr('MOBIKE (RFC 4555) enables seamless IP address changes without re-authentication. Essential for mobile clients switching between WiFi and cellular.'),
  autostart: tr('Automatically initiate this connection when the Privycs agent starts. Useful for always-on VPN tunnels.')
}

const router = useRouter()
const route = useRoute()
const toast = useToast()

// Steps
const steps = [
  { id: 'basic', name: tr('Basic') },
  { id: 'network', name: tr('Network') },
  { id: 'auth', name: tr('Authentication') },
  { id: 'advanced', name: tr('Advanced') },
  { id: 'review', name: tr('Review') }
]

const currentStep = ref(0)
const creating = ref(false)
const showPsk = ref(false)
const showEapSecret = ref(false)

// Data
const agents = ref([])
const certificates = ref([])
const cas = ref([])

// Form data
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
  local_cert_id: '',
  ca_cert_id: '',
  eap_identity: '',
  eap_secret: '',
  ike_proposals: '',
  esp_proposals: '',
  ike_lifetime: '',
  esp_lifetime: '',
  dpd_delay: '',
  dpd_timeout: '',
  dpd_action: 'restart',
  start_action: 'none',
  close_action: 'none',
  mobike: true,
  autostart: false,
  // Post-quantum safe (RFC 8784 PPK). When true, every client gets its own
  // 256-bit PPK; strongSwan mixes it into the IKE_AUTH exchange alongside
  // the classical (EC)DH agreement. The interface starts in "optional" mode,
  // so clients without PPK support still connect.
  pq_safe: false
})

// Interface types
const interfaceTypes = [
  {
    value: 'roadwarrior',
    label: tr('Road Warrior'),
    description: tr('Remote access VPN for mobile users'),
    icon: UserGroupIcon
  },
  {
    value: 'site_to_site',
    label: tr('Site-to-Site'),
    description: tr('Connect two networks securely'),
    icon: BuildingOfficeIcon
  },
  {
    value: 'overlay_providers',
    label: tr('Overlay Provider'),
    description: tr('Connect to external VPN provider'),
    icon: GlobeAltIcon
  },
  {
    value: 'overlay_clients',
    label: tr('Overlay Client'),
    description: tr('Accept clients, route through overlay'),
    icon: ShieldCheckIcon
  }
]

// Auth methods
const authMethods = [
  {
    value: 'psk',
    label: tr('Pre-Shared Key'),
    description: tr('Simple shared secret'),
    icon: LockClosedIcon
  },
  {
    value: 'pubkey',
    label: tr('Certificate'),
    description: tr('X.509 certificate authentication'),
    icon: ShieldCheckIcon
  },
  {
    value: 'eap-mschapv2',
    label: tr('EAP-MSCHAPv2'),
    description: tr('Username/password with EAP'),
    icon: UserIcon
  },
  {
    value: 'eap-tls',
    label: tr('EAP-TLS'),
    description: tr('Certificate with EAP'),
    icon: IdentificationIcon
  }
]

// Validation
const canProceed = computed(() => {
  switch (currentStep.value) {
    case 0: // Basic
      return formData.value.agent_id && formData.value.interface_name && formData.value.interface_type
    case 1: // Network
      // A road-warrior server accepts clients from anywhere (remote %any, the
      // strongSwan default when unset); what it needs is its own address and
      // pool. Only a site-to-site tunnel must name its peer.
      if (formData.value.interface_type === 'roadwarrior' || formData.value.interface_type === 'overlay_clients') {
        return !!formData.value.address
      }
      return !!formData.value.remote_addrs
    case 2: // Auth
      if (!formData.value.auth_method || !formData.value.local_id) return false
      if (formData.value.auth_method === 'psk' && !formData.value.psk) return false
      if (formData.value.auth_method === 'pubkey' && !formData.value.local_cert_id) return false
      if (formData.value.auth_method === 'eap-mschapv2' && (!formData.value.eap_identity || !formData.value.eap_secret)) return false
      return true
    case 3: // Advanced
      return true
    default:
      return true
  }
})

// Methods
function nextStep() {
  if (canProceed.value && currentStep.value < steps.length - 1) {
    currentStep.value++
  }
}

async function fetchAgents() {
  try {
    const response = await apiRequest('/api/v1/agents', { method: 'GET' })
    // API returns array directly, not wrapped in object
    const list = Array.isArray(response) ? response : (response.agents || [])
    // Exclude the gateway-host pseudo-agent (privycs-system) by id only: the
    // backend already drops it, and is_system_agent is also true for a REAL
    // agent on the gateway host, which must stay selectable.
    agents.value = list.filter(a => a.id !== 'privycs-system' && a.id !== 'system-agent')
  } catch (error) {
    console.error('Failed to fetch agents:', error)
  }
}

async function fetchCAs() {
  try {
    const response = await getIPSecCAs()
    cas.value = response.cas || []
  } catch (error) {
    console.error('Failed to fetch CAs:', error)
  }
}

async function fetchCertificates() {
  try {
    // Fetch all certificates from all CAs
    const allCerts = []
    for (const ca of cas.value) {
      const response = await getIPSecCertificates(ca.id)
      allCerts.push(...(response.certificates || []))
    }
    certificates.value = allCerts
  } catch (error) {
    console.error('Failed to fetch certificates:', error)
  }
}

async function createInterface() {
  creating.value = true
  try {
    // Build request data
    const data = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: formData.value.interface_type,
      ike_version: formData.value.ike_version,
      auth_method: formData.value.auth_method,
      local_id: formData.value.local_id
    }

    // Add optional fields if provided
    if (formData.value.address) {
      data.address = formData.value.address
    }
    if (formData.value.local_addrs) {
      data.local_addrs = formData.value.local_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.remote_addrs) {
      data.remote_addrs = formData.value.remote_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.remote_id) data.remote_id = formData.value.remote_id
    if (formData.value.local_port) data.local_port = formData.value.local_port
    if (formData.value.remote_port) data.remote_port = formData.value.remote_port
    if (formData.value.local_ts) data.local_ts = formData.value.local_ts.split(',').map(s => s.trim())
    if (formData.value.remote_ts) data.remote_ts = formData.value.remote_ts.split(',').map(s => s.trim())
    if (formData.value.encap) data.encap = true

    // Auth-specific fields
    if (formData.value.auth_method === 'psk') {
      data.psk = formData.value.psk
    } else if (formData.value.auth_method === 'pubkey') {
      if (formData.value.local_cert_id) data.local_cert_id = formData.value.local_cert_id
      // The API field is ca_id (CreateIPSecInterfaceRequest); ca_cert_id was ignored.
      if (formData.value.ca_cert_id) data.ca_id = formData.value.ca_cert_id
    } else if (formData.value.auth_method === 'eap-mschapv2') {
      data.eap_identity = formData.value.eap_identity
      data.eap_secret = formData.value.eap_secret
    }

    // Advanced settings
    if (formData.value.ike_proposals) data.ike_proposals = formData.value.ike_proposals.split(',').map(s => s.trim())
    if (formData.value.esp_proposals) data.esp_proposals = formData.value.esp_proposals.split(',').map(s => s.trim())
    if (formData.value.ike_lifetime) data.ike_lifetime = formData.value.ike_lifetime
    if (formData.value.esp_lifetime) data.esp_lifetime = formData.value.esp_lifetime
    if (formData.value.dpd_delay) data.dpd_delay = formData.value.dpd_delay
    if (formData.value.dpd_timeout) data.dpd_timeout = formData.value.dpd_timeout
    if (formData.value.dpd_action) data.dpd_action = formData.value.dpd_action
    if (formData.value.start_action) data.start_action = formData.value.start_action
    if (formData.value.close_action) data.close_action = formData.value.close_action
    data.mobike = formData.value.mobike
    data.autostart = formData.value.autostart
    data.pq_safe = formData.value.pq_safe

    await createIPSecInterface(data)
    toast.success(tr('IPSec interface created successfully'))
    router.push('/vpn/ipsec/interfaces')
  } catch (error) {
    console.error('Failed to create interface:', error)
    toast.error(tr('Failed to create interface: {0}', [error.message]))
  } finally {
    creating.value = false
  }
}

// Helper functions
function getTypeLabel(type) {
  const labels = {
    roadwarrior: tr('Road Warrior'),
    site_to_site: tr('Site-to-Site'),
    overlay_providers: tr('Overlay Provider'),
    overlay_clients: tr('Overlay Client')
  }
  return labels[type] || type
}

function getAuthLabel(method) {
  const labels = {
    psk: tr('Pre-Shared Key (PSK)'),
    pubkey: tr('X.509 Certificate'),
    'eap-mschapv2': tr('EAP-MSCHAPv2'),
    'eap-tls': tr('EAP-TLS'),
    'eap-radius': tr('EAP-RADIUS')
  }
  return labels[method] || method
}

// Lifecycle
onMounted(async () => {
  // The list's add menu links here with ?type=site_to_site; preselect it
  // (only types this form offers).
  const presetType = route.query.type
  if (typeof presetType === 'string' && interfaceTypes.some(t => t.value === presetType)) {
    formData.value.interface_type = presetType
  }
  await fetchAgents()
  await fetchCAs()
  if (cas.value.length > 0) {
    await fetchCertificates()
  }
})
</script>
