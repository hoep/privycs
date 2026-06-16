<template>
  <!-- WireGuard Peer Edit Modal — Headless UI Dialog reskinned to the
       console design system (paged .tabs2 layout). Focus trap, ESC handler,
       ARIA wiring all from @headlessui/vue. -->
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" aria-labelledby="modal-title" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" aria-hidden="true" />
      </TransitionChild>

      <div class="fixed inset-0 z-50 overflow-y-auto">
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
            <DialogPanel class="relative transform rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-3xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ EDIT PEER ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text" id="modal-title">
                      Edit Peer
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">
                      Update peer configuration for {{ peer?.peer_name || peer?.connection_name || 'peer' }}
                    </p>
                  </div>
                  <button
                    type="button"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @click="handleClose"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Loading State -->
              <div v-if="loading" class="flex items-center justify-center py-12">
                <div class="inline-block h-8 w-8 animate-spin rounded-full border-2 border-solid border-[var(--teal)] border-r-transparent"></div>
                <span class="ml-3" style="color:var(--fg-3)">Loading peer data...</span>
              </div>

              <!-- Form -->
              <form v-else @submit.prevent="handleSubmit">
                <div class="px-6 pt-5">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Identity</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Keys</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Network</button>
                    <button type="button" :class="{ active: page === 3 }" @click="page = 3">Connectivity</button>
                  </div>
                </div>

                <div class="px-6 py-5 max-h-[75vh] overflow-y-auto">
                  <!-- Quick-glance status pill (Connected/Disconnected) + country chip. -->
                  <div
                    v-if="peer?.is_connected !== undefined || peer?.country_code"
                    class="flex items-center gap-2 p-3 rounded-md mb-4"
                    :class="peer?.is_connected ? 'bg-success-50 dark:bg-success-900/20' : 'bg-error-50 dark:bg-error-900/20'"
                  >
                    <span class="flex h-2 w-2 rounded-full" :class="peer?.is_connected ? 'bg-success-500' : 'bg-error-500'"></span>
                    <span class="text-sm font-medium" :class="peer?.is_connected ? 'text-success-700 dark:text-success-300' : 'text-error-700 dark:text-error-300'">
                      {{ peer?.is_connected ? 'Connected' : 'Disconnected' }}
                    </span>
                    <span v-if="peer?.country_code" class="ml-auto inline-flex items-center gap-1.5 text-xs" style="color:var(--fg-3)">
                      <FlagIcon :country-code="peer.country_code" :show-tooltip="false" size="sm" />
                      <span class="font-mono uppercase">{{ peer.country_code }}</span>
                    </span>
                  </div>

                  <!-- PAGE 1: Identity & Access -->
                  <div v-show="page === 0" class="space-y-4">
                    <!-- Peer Name & Peer Type -->
                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <div>
                        <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                          Peer Name <span class="text-xs text-text-tertiary">(Optional)</span>
                        </label>
                        <input
                          v-model="formData.peer_name"
                          type="text"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          placeholder="John's Laptop"
                        />
                        <p v-if="isProviderInterface && peerNameByteCount > 0" class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">
                          {{ peerNameByteCount }}/15 bytes
                        </p>
                        <p v-if="peerNameValidation.error" class="mt-1.5 text-[11.5px] text-error-500">
                          {{ peerNameValidation.error }}
                        </p>
                      </div>

                      <div>
                        <PeerTypeSelector
                          v-model="formData.peer_type"
                          label="Device Type"
                          :show-preview="false"
                        />
                      </div>
                    </div>

                    <!-- User Assignment (hide for provider interfaces) -->
                    <div v-if="!isProviderInterface">
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        Assigned User <span class="text-xs text-text-tertiary">(Optional)</span>
                      </label>
                      <Listbox v-model="formData.user_id" as="div">
                        <div class="relative">
                          <ListboxButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                            <span :class="[formData.user_id ? 'text-text' : 'text-[var(--fg-4)]']" class="block truncate">
                              {{ selectedUserLabel }}
                            </span>
                            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                              <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" aria-hidden="true" />
                            </span>
                          </ListboxButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
                            <ListboxOptions class="absolute z-[9999] mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-border focus:outline-none sm:text-sm">
                              <ListboxOption :value="''" v-slot="{ active, selected }" as="template">
                                <li :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                                  <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate italic']">
                                    No user assigned
                                  </span>
                                  <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-[var(--teal)]">
                                    <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                  </span>
                                </li>
                              </ListboxOption>
                              <ListboxOption v-for="user in sortedUsers" :key="user.id" :value="user.id" v-slot="{ active, selected }" as="template">
                                <li :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                                  <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">
                                    {{ user.display_name || user.email }}
                                  </span>
                                  <span class="block text-xs truncate" :class="active ? 'text-[var(--teal)] opacity-70' : 'text-text-secondary'">
                                    {{ user.email }} - {{ user.role }}
                                  </span>
                                  <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-[var(--teal)]">
                                    <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                  </span>
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>

                    <!-- Tunnel Type Selector -->
                    <div v-if="!isProviderInterface">
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        Tunnel Type
                      </label>
                      <div class="grid grid-cols-2 gap-4">
                        <button
                          type="button"
                          @click="formData.tunnel_type = 'full'"
                          :class="[
                            formData.tunnel_type === 'full'
                              ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] text-[var(--teal)]'
                              : 'border-[var(--line-2)] hover:border-[var(--teal)] text-text-secondary',
                            'relative p-4 border-2 rounded-lg transition-all cursor-pointer'
                          ]"
                        >
                          <div class="flex items-center justify-between">
                            <h4 class="text-sm font-semibold">Full Tunnel</h4>
                            <div v-if="formData.tunnel_type === 'full'" class="flex h-5 w-5 items-center justify-center rounded-full bg-[var(--teal)]">
                              <CheckIcon class="h-3 w-3 text-white" />
                            </div>
                          </div>
                          <p class="mt-1 text-xs text-left">Route all traffic through VPN (0.0.0.0/0)</p>
                        </button>

                        <button
                          type="button"
                          @click="formData.tunnel_type = 'split'"
                          :class="[
                            formData.tunnel_type === 'split'
                              ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] text-[var(--teal)]'
                              : 'border-[var(--line-2)] hover:border-[var(--teal)] text-text-secondary',
                            'relative p-4 border-2 rounded-lg transition-all cursor-pointer'
                          ]"
                        >
                          <div class="flex items-center justify-between">
                            <h4 class="text-sm font-semibold">Split Tunnel</h4>
                            <div v-if="formData.tunnel_type === 'split'" class="flex h-5 w-5 items-center justify-center rounded-full bg-[var(--teal)]">
                              <CheckIcon class="h-3 w-3 text-white" />
                            </div>
                          </div>
                          <p class="mt-1 text-xs text-left">Route specific networks only</p>
                        </button>
                      </div>
                    </div>

                    <!-- Overlay Client Info (for overlay_clients interfaces) -->
                    <div v-if="isOverlayClientInterface" class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4">
                      <div class="flex items-start">
                        <GlobeAltIcon class="h-5 w-5 text-info-500 mt-0.5" />
                        <div class="ml-3">
                          <h4 class="text-sm font-medium text-info-800 dark:text-info-400">VPN Exit Routing Client</h4>
                          <p class="mt-1 text-xs text-info-700 dark:text-info-300">
                            This peer is on an overlay clients interface and will be routed through VPN exit points.
                            Traffic routing is managed via the VPN Exit Routing configuration.
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- PAGE 2: Keys -->
                  <div v-show="page === 1" class="space-y-4">
                    <!-- Keys Section (Read-only for edit mode) -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Public Key</label>
                      <div class="flex items-center gap-2">
                        <input
                          :value="peer?.public_key || peer?.identifier"
                          type="text"
                          readonly
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text opacity-70 cursor-not-allowed focus:outline-none"
                        />
                        <AppTooltip text="Copy public key">
                          <button
                            type="button"
                            @click="copyPublicKey"
                            class="inline-flex items-center rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3 py-2.5 text-sm font-medium text-text-secondary hover:text-text transition-colors"
                          >
                            <ClipboardDocumentIcon class="h-4 w-4" />
                          </button>
                        </AppTooltip>
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Public key cannot be changed after creation</p>
                    </div>

                    <!-- WireGuard Interface IPs -->
                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <div>
                        <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Interface IP (IPv4)</label>
                        <input
                          v-model="formData.wg_interface_ip"
                          type="text"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          placeholder="10.0.0.2/32"
                        />
                      </div>
                      <div>
                        <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Interface IP (IPv6)</label>
                        <input
                          v-model="formData.wg_interface_ipv6"
                          type="text"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          placeholder="fd00::2/128"
                        />
                      </div>
                    </div>

                    <!-- Endpoint (for provider interfaces) -->
                    <div v-if="isProviderInterface">
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Endpoint</label>
                      <input
                        v-model="formData.endpoint"
                        type="text"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        placeholder="vpn.example.com:51820"
                      />
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">VPN provider server endpoint (hostname:port or IP:port)</p>
                    </div>
                  </div>

                  <!-- PAGE 3: Network -->
                  <div v-show="page === 2" class="space-y-4">
                    <!-- Network Selector for Split Tunnel (routing interfaces) -->
                    <NetworkSelector
                      v-if="formData.tunnel_type === 'split' && isRoutingInterface"
                      v-model:serverNetworks="formData.server_networks"
                      v-model:peerNetworks="formData.peer_networks"
                      serverLabel="Server Networks"
                      peerLabel="Networks Behind Peer"
                      serverHelpText="Networks accessible through the VPN server. Added to the peer's AllowedIPs so traffic for these networks is routed through the WireGuard tunnel."
                      peerHelpText="Networks that exist behind this peer (e.g., a branch office LAN). Added to the server's routing table so traffic for these networks is sent through this peer's tunnel."
                    />

                    <!-- Allowed IPs — editable in BOTH full and split tunnel modes. -->
                    <div v-if="(isServerOrStandardInterface || isOverlayClientInterface) && !isProviderInterface">
                      <div class="flex items-center justify-between mb-1.5">
                        <AppTooltip text="The [Peer] AllowedIPs string the client's downloaded .conf file contains — what the client routes through the tunnel. Edit to change which networks are tunneled. Saved to peer.server_networks; the runtime config generator combines this with the v0.8.1.185 ::/0 default-claim to produce the final .conf value.">
                          <label class="block text-[12.5px] font-medium text-[var(--fg-2)]">
                            Allowed IPs (in client .conf)
                          </label>
                        </AppTooltip>
                        <button
                          type="button"
                          @click="showAllowedIpsGenerator = true"
                          class="inline-flex items-center gap-2 rounded-md bg-[var(--teal)] px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:opacity-90 transition-colors"
                        >
                          Generate
                        </button>
                      </div>
                      <textarea
                        v-model="formData.allowed_ips"
                        rows="3"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        placeholder="0.0.0.0/0, ::/0"
                      ></textarea>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">
                        Edit to change which networks the client routes through the tunnel.
                        An empty value or "0.0.0.0/0, ::/0" yields full tunnel; specific
                        networks switch the peer to split tunnel automatically.
                        Cryptokey routing IPs (peer's own host IPs) come from the IPv4/IPv6 fields on the Keys page.
                      </p>
                    </div>

                    <!-- Full Tunnel Info -->
                    <div v-if="formData.tunnel_type === 'full' && !isProviderInterface" class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4">
                      <div class="flex items-start">
                        <GlobeAltIcon class="h-5 w-5 text-info-500 mt-0.5" />
                        <div class="ml-3">
                          <h4 class="text-sm font-medium text-info-800 dark:text-info-400">Full Tunnel Mode</h4>
                          <p class="mt-1 text-xs text-info-700 dark:text-info-300">
                            {{ isOverlayClientInterface
                              ? 'All traffic from this peer will be routed through the VPN overlay exit provider (0.0.0.0/0, ::/0). Switch to Split Tunnel to define specific networks.'
                              : 'All traffic from this peer will be routed through the VPN server (0.0.0.0/0, ::/0).'
                            }}
                          </p>
                        </div>
                      </div>
                    </div>

                    <!-- AmneziaWG per-peer Jc/Jmin/Jmax override -->
                    <PeerObfuscationOverrideSection
                      v-if="interfaceData?.obfuscation_enabled"
                      v-model="formData.obfuscation_overrides"
                      :parent-defaults="interfaceData?.obfuscation_config || {}"
                    />
                  </div>

                  <!-- PAGE 4: Connectivity -->
                  <div v-show="page === 3" class="space-y-4">
                    <!-- Bypass Networks (only for overlay_clients interfaces, hidden when split tunnel shows AllowedIPs) -->
                    <BypassNetworkSelector
                      v-if="isOverlayClientInterface && formData.tunnel_type === 'full'"
                      v-model="formData.bypass_networks"
                    />

                    <!-- Excluded Networks (overlay_clients interfaces only) -->
                    <ExcludedNetworkSelector
                      v-if="isOverlayClientInterface"
                      v-model="formData.excluded_networks"
                      label="Excluded Networks"
                      helpText="Networks excluded from the VPN tunnel via CIDR subtraction. Traffic for these networks uses the client's local gateway instead of the VPN."
                    />

                    <!-- DNS Only flag (overlay routing exclusion) -->
                    <div v-if="isProviderInterface" class="flex items-start gap-3 p-3 rounded-md bg-surface-secondary">
                      <AppSwitch
                        v-model="formData.dns_only"
                        label="DNS Only"
                        description="Exclude this exit from standard overlay routing (geo, latency, round-robin, failover). It will still be available for DNS routing policies."
                      />
                    </div>

                    <!-- Persistent Keepalive -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Persistent Keepalive (seconds)</label>
                      <div class="flex items-center gap-3">
                        <NumberInput
                          v-model="formData.persistent_keepalive"
                          :min="0"
                          :max="65535"
                          placeholder="25"
                          class="w-32"
                        />
                        <button
                          type="button"
                          @click="formData.persistent_keepalive = 25"
                          class="text-xs text-[var(--teal)] hover:opacity-80"
                        >
                          Set recommended (25s)
                        </button>
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">0 to disable, 25 recommended for NAT traversal</p>
                    </div>

                    <p
                      v-if="!isOverlayClientInterface && !isProviderInterface"
                      class="text-[11.5px] text-[var(--fg-4)] py-2"
                    >
                      No additional connectivity options for this interface type. Persistent keepalive applies to all peers.
                    </p>
                  </div>

                  <!-- Error Message (always visible) -->
                  <div v-if="formError" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4 mt-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400 flex-shrink-0" aria-hidden="true" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-400">{{ formError }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="px-6 py-4 border-t border-border flex items-center justify-between gap-3">
                  <span class="text-[11.5px] font-mono text-[var(--fg-4)]">step {{ page + 1 }} of 4</span>
                  <div class="flex gap-3">
                    <button v-if="page === 0" type="button" @click="handleClose" class="btn btn-ghost btn-sm">Cancel</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost btn-sm">Back</button>
                    <button
                      v-if="page < 3"
                      type="button"
                      @click="page++"
                      class="btn btn-primary btn-sm"
                    >
                      Continue
                    </button>
                    <button
                      v-else
                      type="submit"
                      :disabled="saving || !peerNameValidation.valid"
                      class="btn btn-primary btn-sm inline-flex items-center gap-2"
                      :style="(saving || !peerNameValidation.valid) ? 'opacity:.5;cursor:not-allowed' : ''"
                    >
                      <span v-if="saving" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                      {{ saving ? 'Saving...' : 'Save Changes' }}
                    </button>
                  </div>
                </div>
              </form>

              <!-- Allowed IPs Generator Modal — rendered as a CHILD of this
                   DialogPanel so HeadlessUI's outside-click check treats
                   clicks inside the generator as inside this panel. -->
              <AllowedIpsGeneratorModal
                :open="showAllowedIpsGenerator"
                :initial-allowed-ips="formData.allowed_ips"
                :tunnel-type="formData.tunnel_type"
                @close="showAllowedIpsGenerator = false"
                @apply="handleAllowedIpsGenerated"
              />
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  Listbox,
  ListboxButton,
  ListboxOption,
  ListboxOptions,
} from '@headlessui/vue'
import {
  PencilIcon,
  XMarkIcon,
  ExclamationCircleIcon,
  GlobeAltIcon,
  ClipboardDocumentIcon,
  ChevronUpDownIcon,
  UsersIcon
} from '@heroicons/vue/24/outline'
import { CheckIcon } from '@heroicons/vue/20/solid'
import { apiRequest } from '@/config/api'
import { listPeerBypassNetworks, addPeerBypassNetwork, deletePeerBypassNetwork, listPeerExcludedNetworks, addPeerExcludedNetwork, deletePeerExcludedNetwork } from '@/services/overlayClientRoutingApi'
import PeerTypeSelector from '@/components/peers/PeerTypeSelector.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import PeerObfuscationOverrideSection from '@/components/peers/PeerObfuscationOverrideSection.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import { useToast } from '@/composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  peer: {
    type: Object,
    default: null
  },
  interfaceRole: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['close', 'updated'])

const { showToast } = useToast()
const loading = ref(false)
const saving = ref(false)
const formError = ref('')
// Paged (.tabs2) layout: 0 = Identity, 1 = Keys, 2 = Network, 3 = Connectivity.
const page = ref(0)
const showAllowedIpsGenerator = ref(false)
const handleAllowedIpsGenerated = (generatedIPs) => {
  formData.value.allowed_ips = generatedIPs
  showAllowedIpsGenerator.value = false
}
const users = ref([])
const interfaceData = ref(null)

// Peer name validation constants (for overlay_providers)
const PEER_NAME_MAX_BYTES = 15
const PEER_NAME_FORBIDDEN_CHARS = /[\/\s\0]/
const PEER_NAME_FORBIDDEN_START = /^[0-9]/

const formData = ref({
  peer_name: '',
  peer_type: 'client',
  user_id: '',
  wg_interface_ip: '',
  wg_interface_ipv6: '',
  tunnel_type: 'full',
  server_networks: '',
  peer_networks: '',
  allowed_ips: '',
  endpoint: '',
  persistent_keepalive: 25,
  bypass_networks: '',
  excluded_networks: '',
  // dns_only flags an exit/peer as participating only in DNS routing policies,
  // excluded from overlay routing (geo, latency, round-robin, failover).
  // Required for parity with the row badge in UnifiedExitPointsView.
  dns_only: false,
  // AmneziaWG per-peer override of Jc/Jmin/Jmax. Loaded from peer data
  // on mount; null means inherit parent interface defaults.
  obfuscation_overrides: null,
})

// Computed: Interface role checks
const isProviderInterface = computed(() => {
  return props.interfaceRole === 'overlay_providers' || interfaceData.value?.interface_role === 'overlay_providers'
})

const isOverlayClientInterface = computed(() => {
  return props.interfaceRole === 'overlay_clients' || interfaceData.value?.interface_role === 'overlay_clients'
})

const isRoutingInterface = computed(() => {
  return props.interfaceRole === 'routing' || interfaceData.value?.interface_role === 'routing'
})

const isServerOrStandardInterface = computed(() => {
  const role = props.interfaceRole || interfaceData.value?.interface_role
  return role === 'server' || role === 'standard' || !role
})

// Alphabetically sorted user dropdown (A->Z, case-insensitive) by visible label.
const sortedUsers = computed(() =>
  [...(users.value ?? [])].sort((a, b) =>
    String(a.display_name || a.email || '').localeCompare(String(b.display_name || b.email || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Computed: User label
const selectedUserLabel = computed(() => {
  if (!formData.value.user_id) return 'No user assigned'
  const user = users.value.find(u => u.id === formData.value.user_id)
  return user ? (user.display_name || user.email) : 'Unknown user'
})

// Computed: Peer name validation (strict only for overlay_providers)
const peerNameValidation = computed(() => {
  const name = formData.value.peer_name
  if (!name || name.trim() === '') {
    return { valid: true, error: '' }
  }

  if (!isProviderInterface.value) {
    return { valid: true, error: '' }
  }

  if (PEER_NAME_FORBIDDEN_CHARS.test(name)) {
    return { valid: false, error: 'Name cannot contain / (slash), spaces or special characters' }
  }

  if (PEER_NAME_FORBIDDEN_START.test(name)) {
    return { valid: false, error: 'Name should not start with a number' }
  }

  const byteLength = new TextEncoder().encode(name).length
  if (byteLength > PEER_NAME_MAX_BYTES) {
    return {
      valid: false,
      error: `Name too long: ${byteLength}/${PEER_NAME_MAX_BYTES} bytes (max 15 bytes for Linux interface names)`
    }
  }

  return { valid: true, error: '' }
})

const peerNameByteCount = computed(() => {
  const name = formData.value.peer_name
  if (!name) return 0
  return new TextEncoder().encode(name).length
})

// Load data when modal opens
watch(() => props.open, async (isOpen) => {
  if (isOpen && props.peer) {
    page.value = 0
    loading.value = true
    formError.value = ''
    try {
      // Load users
      const userData = await apiRequest('/api/v1/users')
      users.value = userData.users || []

      // Load interface data if we have interface_id
      if (props.peer.interface_id) {
        try {
          const interfaceResponse = await apiRequest(`/api/v1/interfaces/${props.peer.interface_id}`)
          interfaceData.value = interfaceResponse
        } catch (err) {
          console.warn('Could not load interface data:', err)
        }
      }

      // Parse allowed_ips to extract IPv4 and IPv6
      // Handle both native (allowed_ips) and unified (assigned_networks) field names
      const rawAllowedIps = props.peer.allowed_ips || props.peer.assigned_networks || ''
      let ipv4 = ''
      let ipv6 = ''
      if (rawAllowedIps && rawAllowedIps.length > 0) {
        const allowedIpsArray = Array.isArray(rawAllowedIps)
          ? rawAllowedIps
          : rawAllowedIps.split(',').map(ip => ip.trim())

        for (const ip of allowedIpsArray) {
          const trimmedIp = ip.trim()
          if (trimmedIp.includes(':') && !ipv6) {
            ipv6 = trimmedIp
          } else if (trimmedIp.includes('.') && !ipv4) {
            ipv4 = trimmedIp
          }
        }
      }

      // Determine tunnel type — `server_networks` describes what the
      // CLIENT routes through the VPN, BEFORE excluded-network subtraction.
      //   - server_networks == "0.0.0.0/0[, ::/0]" → Full Tunnel intent
      //     (route everything, optionally minus excluded networks)
      //   - server_networks == specific subnets    → Split Tunnel intent
      //     (route only those subnets through the VPN)
      // The previous test treated any non-empty server_networks as split,
      // which mis-classified Full-Tunnel-with-Excluded peers as split and
      // suppressed the excluded-networks reload below (Z701). Now we
      // parse the CIDRs and only call it split when at least one entry
      // is NOT 0.0.0.0/0 and NOT ::/0. peer_networks (routing-peer
      // networks behind the peer) keeps its old "non-empty = split"
      // semantics — those really do imply a specific-subnets split.
      const fullCatchAllCIDRs = new Set(['0.0.0.0/0', '::/0'])
      const snRaw = (props.peer.server_networks || '').trim()
      const snItems = snRaw ? snRaw.split(',').map(s => s.trim()).filter(Boolean) : []
      const snImpliesSplit = snItems.length > 0 && snItems.some(c => !fullCatchAllCIDRs.has(c))
      const pnNonEmpty = !!(props.peer.peer_networks && props.peer.peer_networks.trim().length > 0)
      const isSplitTunnel = snImpliesSplit || pnNonEmpty

      // Handle both native API field names (peer_name, allowed_ips) and unified API field names (connection_name, assigned_networks, identifier)
      const peerName = props.peer.peer_name || props.peer.connection_name || ''
      const allowedIps = props.peer.allowed_ips || props.peer.assigned_networks || ''
      const publicKey = props.peer.public_key || props.peer.identifier || ''

      // Populate form
      // The Allowed IPs field shows the [Peer] AllowedIPs string the client
      // would see in the downloaded .conf — NOT the server-side cryptokey
      // routing IPs (peer's own host IPs, which duplicate the wg_interface_ip
      // / wg_interface_ipv6 fields above and are not what the user expects).
      // Use the new client_allowed_ips field that the API computes server-side
      // via ComputeWGClientAllowedIPsBase. Falls back to the legacy logic only
      // when the field is missing (older API or non-wireguard protocols).
      const isOverlay = interfaceData.value?.interface_role === 'overlay_clients'
      const clientAllowedIps = props.peer.client_allowed_ips ||
        (isOverlay && props.peer.server_networks
          ? props.peer.server_networks
          : (allowedIps ? (Array.isArray(allowedIps) ? allowedIps.join(', ') : allowedIps) : ''))

      formData.value = {
        peer_name: peerName,
        peer_type: props.peer.peer_type || 'client',
        user_id: props.peer.user_id || '',
        wg_interface_ip: ipv4 || props.peer.wg_interface_ip || '',
        wg_interface_ipv6: ipv6 || '',
        tunnel_type: isSplitTunnel ? 'split' : 'full',
        server_networks: props.peer.server_networks || '',
        peer_networks: props.peer.peer_networks || '',
        allowed_ips: clientAllowedIps,
        endpoint: props.peer.endpoint || '',
        persistent_keepalive: props.peer.persistent_keepalive || 25,
        bypass_networks: '',
        excluded_networks: '',
        dns_only: props.peer.dns_only === true,
        // AWG per-peer override Jc/Jmin/Jmax (null if peer inherits).
        obfuscation_overrides: props.peer.obfuscation_overrides || null,
      }

      // Load bypass networks for overlay_clients
      if (isOverlayClientInterface.value) {
        try {
          const bypassData = await listPeerBypassNetworks(props.peer.id)
          if (bypassData && bypassData.networks && bypassData.networks.length > 0) {
            formData.value.bypass_networks = bypassData.networks.map(n => n.network).join(', ')
          }
        } catch (err) {
          console.warn('Failed to load bypass networks:', err)
        }
      }

      // Load excluded networks unconditionally. The previous gate on
      // tunnel_type === 'full' was wrong in two ways: (a) the tunnel_type
      // computation above can mis-classify Full-Tunnel-with-Excluded as
      // split (now fixed), and (b) a peer that already has excluded
      // networks in DB IS by definition a full-tunnel-with-exclusions
      // peer — we want those rows to appear in the form regardless of
      // what the heuristic above decided. If the API returns no rows
      // (the common split-only case), the field stays empty and the
      // UI renders the same as before. Defensive: also re-classify the
      // tunnel as 'full' when we discover excluded rows — the heuristic
      // never wins against a hard data signal.
      try {
        const excludedData = await listPeerExcludedNetworks(props.peer.id)
        if (excludedData && excludedData.networks && excludedData.networks.length > 0) {
          formData.value.excluded_networks = excludedData.networks.map(n => n.network).join(', ')
          formData.value.tunnel_type = 'full'
        }
      } catch (err) {
        console.warn('Failed to load excluded networks:', err)
      }
    } catch (err) {
      console.error('Failed to load data:', err)
      formError.value = 'Failed to load peer data'
    } finally {
      loading.value = false
    }
  }
}, { immediate: true })

const copyPublicKey = async () => {
  const publicKey = props.peer?.public_key || props.peer?.identifier
  if (!publicKey) return
  try {
    await navigator.clipboard.writeText(publicKey)
    showToast('Public key copied to clipboard', 'success')
  } catch (err) {
    // Fallback for HTTP
    const textArea = document.createElement('textarea')
    textArea.value = publicKey
    document.body.appendChild(textArea)
    textArea.select()
    document.execCommand('copy')
    document.body.removeChild(textArea)
    showToast('Public key copied to clipboard', 'success')
  }
}

const handleClose = () => {
  formError.value = ''
  emit('close')
}

const handleSubmit = async () => {
  if (!props.peer?.id) return

  if (!peerNameValidation.value.valid) {
    formError.value = peerNameValidation.value.error
    return
  }

  saving.value = true
  formError.value = ''

  try {
    // Build allowed_ips array
    const allowedIps = []
    if (formData.value.wg_interface_ip) {
      allowedIps.push(...formData.value.wg_interface_ip.split(',').map(ip => ip.trim()).filter(ip => ip))
    }
    if (formData.value.wg_interface_ipv6) {
      allowedIps.push(...formData.value.wg_interface_ipv6.split(',').map(ip => ip.trim()).filter(ip => ip))
    }

    // formData.allowed_ips contains the CLIENT-side [Peer] AllowedIPs (what
    // the user sees in their downloaded .conf). It is NOT appended to the
    // cryptokey allowed_ips array — that would corrupt server-side routing
    // (entries like ::/0 or 10.0.0.0/24 would become additional cryptokey
    // targets, breaking which packets get routed to which peer).
    //
    // Instead it is persisted to peer.server_networks, which the runtime
    // wireguard_client_config.go generator reads to compute the .conf's
    // [Peer] AllowedIPs at download time. This matches the existing
    // behavior for routing-interface peers (NetworkSelector also writes to
    // server_networks) and for overlay_clients (the server_networks field
    // already drives their .conf AllowedIPs). The shared helper
    // ComputeWGClientAllowedIPsBase confirms this mapping is canonical.
    // Capture the user-edited Allowed IPs regardless of tunnel_type. The
    // value is the client-side [Peer] AllowedIPs (what's in the .conf) and
    // is persisted to server_networks. Empty / 0.0.0.0/0,::/0 → full-tunnel
    // path in the runtime generator; specific networks → split-tunnel.
    const serverNetworksFromAllowedIPs = formData.value.allowed_ips !== undefined
      ? formData.value.allowed_ips
      : undefined

    const updateData = {
      peer_name: formData.value.peer_name,
      peer_type: formData.value.peer_type,
      user_id: formData.value.user_id || null,
      persistent_keepalive: formData.value.persistent_keepalive || 0,
      allowed_ips: allowedIps,
      dns_only: formData.value.dns_only === true
    }

    // Add endpoint for provider interfaces
    if (isProviderInterface.value && formData.value.endpoint) {
      updateData.endpoint = formData.value.endpoint
    }

    // Tunnel type and networks (for routing interfaces)
    if (isRoutingInterface.value) {
      updateData.tunnel_type = formData.value.tunnel_type
      if (formData.value.tunnel_type === 'split') {
        updateData.server_networks = formData.value.server_networks || ''
        updateData.peer_networks = formData.value.peer_networks || ''
      } else {
        updateData.server_networks = ''
        updateData.peer_networks = ''
      }
    }

    // For server/standard interfaces
    if (isServerOrStandardInterface.value && !isOverlayClientInterface.value) {
      updateData.tunnel_type = formData.value.tunnel_type
      if (formData.value.tunnel_type === 'full') {
        updateData.server_networks = ''
        updateData.peer_networks = ''
      }
    }

    // Persist the user-edited Allowed IPs (.conf) value to server_networks
    // for non-routing peers. Routing interfaces already wrote their
    // server_networks above from the NetworkSelector's own field; we don't
    // overwrite those here.
    if (serverNetworksFromAllowedIPs !== undefined && !isRoutingInterface.value) {
      updateData.server_networks = serverNetworksFromAllowedIPs
    }

    // AWG per-peer override Jc/Jmin/Jmax — sent only when non-null so
    // omission stores SQL NULL (peer inherits parent interface). Server
    // UnmarshalJSON rejects any non-allowed AWG field at decode time.
    if (formData.value.obfuscation_overrides) {
      updateData.obfuscation_overrides = formData.value.obfuscation_overrides
    } else {
      // Explicit null clears any existing override on this peer.
      updateData.obfuscation_overrides = null
    }

    await apiRequest(`/api/v1/peers/${props.peer.id}`, {
      method: 'PUT',
      body: JSON.stringify(updateData)
    })

    // Handle bypass networks for overlay clients
    if (isOverlayClientInterface.value && formData.value.bypass_networks) {
      // Get current bypass networks
      const currentBypass = await listPeerBypassNetworks(props.peer.id)
      const currentNetworks = (currentBypass?.networks || []).map(n => n.network)
      const newNetworks = formData.value.bypass_networks.split(',').map(n => n.trim()).filter(n => n)

      // Delete removed networks. deletePeerBypassNetwork's second arg is
      // the CIDR string (it goes into the request body as `network`),
      // not the row id — the previous `networkEntry.id` caused the
      // backend to see `network: <numeric>` which matched no row, so
      // delete-from-edit-modal silently no-op'd and the entries
      // reappeared next time the modal opened. The Network Access
      // ("VPN Exit Routing") modal already passed the CIDR correctly,
      // which is why deletes from THAT path worked.
      for (const network of currentNetworks) {
        if (!newNetworks.includes(network)) {
          await deletePeerBypassNetwork(props.peer.id, network)
        }
      }

      // Add new networks
      for (const network of newNetworks) {
        if (!currentNetworks.includes(network)) {
          await addPeerBypassNetwork(props.peer.id, network)
        }
      }
    }

    // Handle excluded networks for full tunnel peers (all interface types)
    if (formData.value.tunnel_type === 'full') {
      const currentExcluded = await listPeerExcludedNetworks(props.peer.id)
      const currentExclNetworks = (currentExcluded?.networks || []).map(n => n.network)
      const newExclNetworks = formData.value.excluded_networks
        ? formData.value.excluded_networks.split(',').map(n => n.trim()).filter(n => n)
        : []

      // Delete removed excluded networks
      for (const network of currentExclNetworks) {
        if (!newExclNetworks.includes(network)) {
          await deletePeerExcludedNetwork(props.peer.id, network)
        }
      }

      // Add new excluded networks
      for (const network of newExclNetworks) {
        if (!currentExclNetworks.includes(network)) {
          await addPeerExcludedNetwork(props.peer.id, network)
        }
      }
    }

    showToast(`${formData.value.peer_name || 'Peer'} updated successfully`, 'success')
    emit('updated')
    emit('close')
  } catch (err) {
    console.error('Failed to update peer:', err)
    formError.value = err.response?.data?.message || err.message || 'Failed to update peer'
    showToast(`Failed to update: ${formError.value}`, 'error')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
/* Page tab bar — pill segmented control, matches the interface expert dialogs */
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 18px; flex-wrap: wrap; }
.tabs2 button { font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: #04231d; background: var(--teal); }
</style>
