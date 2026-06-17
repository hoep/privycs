<template>
  <div class="set-pane">
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ SYSTEM ]</span>
        <h2>DNS Configuration</h2>
        <p>Configure internal domain suffixes, upstream forwarders, custom DNS records, and CoreDNS settings.</p>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="scard">
      <div class="scard-b" style="text-align:center;padding:48px 24px">
        <ArrowPathIcon class="mx-auto h-8 w-8 animate-spin" style="color:var(--teal)" />
        <p class="fh" style="margin-top:10px">Loading DNS settings…</p>
      </div>
    </div>

    <div v-else>
      <!-- Domain Suffixes Section -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><GlobeAltIcon class="h-5 w-5" /></span>
          <div><b>Domain Suffixes</b><div class="sub">Internal domains for service discovery and VPN DNS resolution. The first suffix is the primary domain.</div></div>
        </div>
        <div class="scard-b">
          <div style="display:flex;flex-direction:column;gap:8px">
            <div
              v-for="(suffix, index) in config.domain_suffixes"
              :key="index"
              class="prow"
              style="padding:10px 12px;border:1px solid var(--line);border-radius:10px;margin:0"
              :style="index === 0 ? 'border-color:var(--line-teal);background:rgba(0,205,171,.06)' : ''"
            >
              <div style="display:flex;flex-direction:column;gap:0">
                <AppTooltip text="Move up">
                  <button @click="moveSuffix(index, -1)" :disabled="index === 0" class="btn btn-ghost btn-sm" style="padding:1px 4px"><ChevronUpIcon class="h-3.5 w-3.5" /></button>
                </AppTooltip>
                <AppTooltip text="Move down">
                  <button @click="moveSuffix(index, 1)" :disabled="index === config.domain_suffixes.length - 1" class="btn btn-ghost btn-sm" style="padding:1px 4px"><ChevronDownIcon class="h-3.5 w-3.5" /></button>
                </AppTooltip>
              </div>
              <span class="mono txt" style="flex:1">{{ suffix }}</span>
              <span v-if="index === 0" class="keytag" style="color:var(--teal);background:rgba(0,205,171,.12);border-color:var(--line-teal)">Primary</span>
              <button v-if="config.domain_suffixes.length > 1" @click="removeSuffix(index)" class="btn btn-ghost btn-sm" style="color:var(--danger-fg)" title="Remove suffix"><XMarkIcon class="h-4 w-4" /></button>
            </div>
          </div>

          <div style="display:flex;align-items:center;gap:10px;margin-top:14px">
            <input type="text" v-model="newSuffix" placeholder="e.g., corp.internal" @keyup.enter="addSuffix" class="inp mono" style="max-width:360px" />
            <button @click="addSuffix" :disabled="!newSuffix.trim()" class="btn btn-primary btn-sm"><PlusIcon class="h-4 w-4" /> Add</button>
          </div>
          <p class="fh" style="margin-top:10px">
            Service records will use the primary suffix (e.g., <code style="color:var(--fg-2)">gateway.{{ config.domain_suffixes[0] || 'privycs.internal' }}</code>).
            Additional suffixes create separate CoreDNS zones for custom DNS resolution.
          </p>
        </div>
      </div>

      <!-- Upstream Forward Servers Section -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><ArrowsRightLeftIcon class="h-5 w-5" /></span>
          <div><b>Upstream Forward Servers</b><div class="sub">Default upstream DNS forwarders for all agents. Used by CoreDNS to resolve external domains.</div></div>
        </div>
        <div class="scard-b">
          <div class="sgrid2">
            <div>
              <label class="fl">Primary Forwarder</label>
              <input type="text" v-model="config.upstream_forward_servers[0]" placeholder="e.g., 10.100.10.8 or 8.8.8.8" class="inp mono" />
            </div>
            <div>
              <label class="fl">Secondary Forwarder</label>
              <input type="text" v-model="config.upstream_forward_servers[1]" placeholder="e.g., 10.100.11.8 or 8.8.4.4" class="inp mono" />
            </div>
          </div>
          <p class="fh" style="margin-top:12px">Leave empty to use the per-agent upstream DNS server configuration. These global forwarders serve as defaults.</p>
        </div>
      </div>

      <!-- Internal DNS Records Section -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><ServerStackIcon class="h-5 w-5" /></span>
          <div><b>Internal DNS Records</b><div class="sub">Custom DNS entries resolved by CoreDNS for VPN clients</div></div>
          <button @click="addRecord" class="btn btn-primary btn-sm" style="margin-left:auto"><PlusIcon class="h-4 w-4" /> Add Record</button>
        </div>
        <div class="scard-b">
          <div v-if="config.internal_dns_records.length === 0" class="fh" style="text-align:center;padding:24px 0">
            No custom DNS records configured. Click "Add Record" to create one.
          </div>
          <table v-else class="stbl min-w-full table-fixed">
            <thead>
              <tr>
                <th style="width:20%">Hostname</th>
                <th style="width:20%">IP Address</th>
                <th style="width:25%">Domain</th>
                <th style="width:22%">FQDN</th>
                <th class="r" style="width:13%">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(record, index) in config.internal_dns_records" :key="index">
                <td>
                  <input type="text" v-model="record.hostname" placeholder="hostname" class="inp mono" style="padding:8px 10px" />
                </td>
                <td>
                  <input
                    type="text"
                    v-model="record.ip"
                    @input="onIpInput(record)"
                    placeholder="10.100.10.150"
                    :title="record.ip ? `Record type: ${record.type}` : ''"
                    class="inp mono"
                    style="padding:8px 10px"
                    :style="record.ip && !isValidIP(record.ip) ? 'border-color:var(--danger-fg)' : ''"
                  />
                  <p v-if="record.ip && !isValidIP(record.ip)" class="fh" style="color:var(--danger-fg);margin-top:4px">Invalid IP address</p>
                </td>
                <td>
                  <Listbox v-model="record.domain" as="div">
                    <div class="relative" :ref="(el: any) => setDomainRef(index, el)">
                      <ListboxButton class="sel" style="text-align:left;display:flex;align-items:center;justify-content:space-between;padding:8px 10px" @click="updateDropdownPosition(index)">
                        <span class="mono txt">{{ record.domain || config.domain_suffixes[0] }}</span>
                        <ChevronUpDownIcon class="h-5 w-5" style="color:var(--fg-3);flex:none" aria-hidden="true" />
                      </ListboxButton>
                      <Teleport to="body">
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions
                            class="fixed z-[9999] max-h-60 overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-border focus:outline-none sm:text-sm"
                            :style="domainDropdownStyles[index]"
                          >
                            <ListboxOption v-for="suffix in config.domain_suffixes" :key="suffix" :value="suffix" v-slot="{ active, selected }" as="template">
                              <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                                <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate font-mono']">
                                  {{ suffix }}
                                </span>
                                <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                  <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                </span>
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </Teleport>
                    </div>
                  </Listbox>
                </td>
                <td class="mono dim txt-xs" style="white-space:nowrap">
                  {{ record.hostname ? record.hostname + '.' : '' }}{{ record.domain || config.domain_suffixes[0] || 'privycs.internal' }}
                </td>
                <td class="r">
                  <div class="flex items-center justify-end gap-1">
                    <AppTooltip text="Move up">
                      <button @click="moveRecord(index, -1)" :disabled="index === 0" class="btn btn-ghost btn-sm" style="padding:4px"><ChevronUpIcon class="h-4 w-4" /></button>
                    </AppTooltip>
                    <AppTooltip text="Move down">
                      <button @click="moveRecord(index, 1)" :disabled="index === config.internal_dns_records.length - 1" class="btn btn-ghost btn-sm" style="padding:4px"><ChevronDownIcon class="h-4 w-4" /></button>
                    </AppTooltip>
                    <AppTooltip text="Remove record">
                      <button @click="removeRecord(index)" class="btn btn-ghost btn-sm" style="padding:4px;color:var(--danger-fg)"><TrashIcon class="h-4 w-4" /></button>
                    </AppTooltip>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          <div v-if="config.internal_dns_records.length > 0" style="padding-top:12px">
            <span class="fh">{{ config.internal_dns_records.length }} item(s)</span>
          </div>
        </div>
      </div>

      <!-- CoreDNS Settings Section -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><Cog6ToothIcon class="h-5 w-5" /></span>
          <div><b>CoreDNS Settings</b><div class="sub">CoreDNS server configuration for VPN client DNS resolution</div></div>
        </div>
        <div class="scard-b">
          <div class="sgrid2">
            <div>
              <label class="fl">DNS Port</label>
              <div class="relative">
                <input
                  type="text"
                  inputmode="numeric"
                  :value="config.coredns_port"
                  @input="onPortInput($event)"
                  class="inp mono"
                  style="padding-right:40px"
                />
                <div class="absolute inset-y-0 right-0 flex flex-col" style="border-left:1px solid var(--line-2)">
                  <button type="button" @click="adjustPort(1)" class="flex-1 flex items-center justify-center px-1.5" style="color:var(--fg-3)"><ChevronUpIcon class="h-3 w-3" /></button>
                  <button type="button" @click="adjustPort(-1)" class="flex-1 flex items-center justify-center px-1.5" style="color:var(--fg-3);border-top:1px solid var(--line-2)"><ChevronDownIcon class="h-3 w-3" /></button>
                </div>
              </div>
              <p class="fh">Standard DNS port is 53. VPN clients must use this port.</p>
            </div>
            <div>
              <label class="fl">Bind Mode</label>
              <!-- Bind Mode Dropdown - Headless UI Menu (kept for icons + descriptions) -->
              <Menu as="div" class="relative">
                <MenuButton class="sel" style="text-align:left;display:flex;align-items:center;justify-content:space-between">
                  <span class="flex items-center">
                    <component :is="getBindModeIcon(config.bind_mode)" class="h-5 w-5 flex-shrink-0" style="color:var(--fg-3)" />
                    <span class="ml-3 block truncate">{{ getBindModeLabel(config.bind_mode) }}</span>
                  </span>
                  <ChevronUpDownIcon class="h-5 w-5" style="color:var(--fg-3);flex:none" aria-hidden="true" />
                </MenuButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <MenuItems class="absolute z-50 mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <MenuItem v-for="mode in bindModes" :key="mode.value" v-slot="{ active }">
                      <button
                        @click="config.bind_mode = mode.value"
                        :class="[
                          active ? 'bg-primary-600 text-white' : 'text-text',
                          'relative w-full cursor-default select-none py-2 pl-3 pr-9 text-left'
                        ]"
                      >
                        <div class="flex items-center">
                          <component :is="mode.icon" :class="[active ? 'text-white' : 'text-text-secondary', 'h-5 w-5 flex-shrink-0']" />
                          <div class="ml-3">
                            <span :class="[config.bind_mode === mode.value ? 'font-semibold' : 'font-normal', 'block truncate']">
                              {{ mode.label }}
                            </span>
                            <span :class="[active ? 'text-primary-100' : 'text-text-tertiary', 'block text-xs truncate']">
                              {{ mode.description }}
                            </span>
                          </div>
                        </div>
                        <span v-if="config.bind_mode === mode.value" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" aria-hidden="true" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
              <p class="fh">Controls which interfaces CoreDNS listens on.</p>
            </div>
          </div>

          <!-- Bind mode warning -->
          <div v-if="config.bind_mode === 'all'" class="flex items-start gap-3 p-3 rounded-lg" style="margin-top:14px;background:rgba(245,158,11,.1);border:1px solid rgba(245,158,11,.3)">
            <ExclamationTriangleIcon class="h-5 w-5 flex-shrink-0 mt-0.5" style="color:var(--warn-fg)" />
            <p class="txt" style="color:var(--warn-fg)">
              Binding to all interfaces exposes CoreDNS on public IPs. This creates a DNS amplification risk. Use "Internal IPs Only" unless you have specific requirements.
            </p>
          </div>

          <!-- Upstream forwarding toggle -->
          <div class="setrow" style="margin-top:14px;border-top:1px solid var(--line);padding-top:16px;border-bottom:0">
            <div>
              <div class="t">Upstream DNS Forwarding</div>
              <div class="d">Forward non-internal queries to upstream DNS servers</div>
            </div>
            <AppSwitch v-model="config.upstream_forward_enabled" size="md" />
          </div>
        </div>
      </div>

      <!-- SSL Trust Packages Section -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><ShieldCheckIcon class="h-5 w-5" /></span>
          <div><b>SSL Trust Packages</b><div class="sub">Download platform-specific installers to trust the Privycs Web CA certificate for HTTPS access to internal domains</div></div>
        </div>
        <div class="scard-b">
          <!-- CA Status -->
          <div v-if="webCAStatus" class="flex items-start gap-3 p-3 rounded-lg" style="background:rgba(0,205,171,.08);border:1px solid var(--line-teal)">
            <CheckCircleIcon class="h-5 w-5 flex-shrink-0 mt-0.5" style="color:var(--teal)" />
            <div class="txt">
              <p style="font-weight:600;color:var(--fg)">{{ webCAStatus.common_name }}</p>
              <p style="color:var(--fg-2);margin-top:2px">
                Key: {{ webCAStatus.key_type?.toUpperCase() }} |
                Expires: {{ formatDate(webCAStatus.expires_at) }} |
                Certs issued: {{ webCAStatus.serial_counter }}
              </p>
              <p class="mono fh" style="color:var(--fg-4);margin-top:2px" :title="webCAStatus.fingerprint_sha256">
                SHA-256: {{ webCAStatus.fingerprint_sha256 }}
              </p>
            </div>
          </div>
          <div v-else-if="!isLoadingCA" class="flex items-start gap-3 p-3 rounded-lg" style="background:var(--surface-2);border:1px solid var(--line)">
            <ExclamationTriangleIcon class="h-5 w-5 flex-shrink-0 mt-0.5" style="color:var(--fg-4)" />
            <p class="txt" style="color:var(--fg-2)">No Web CA exists yet. Save DNS settings to auto-generate the CA and SSL certificates.</p>
          </div>

          <!-- Download Buttons Grid -->
          <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3" style="margin-top:14px">
            <button @click="downloadTrustPackage('ios')" class="trust-tile">
              <svg class="h-8 w-8" viewBox="0 0 24 24" fill="currentColor">
                <path d="M18.71 19.5c-.83 1.24-1.71 2.45-3.05 2.47-1.34.03-1.77-.79-3.29-.79-1.53 0-2 .77-3.27.82-1.31.05-2.3-1.32-3.14-2.53C4.25 17 2.94 12.45 4.7 9.39c.87-1.52 2.43-2.48 4.12-2.51 1.28-.02 2.5.87 3.29.87.78 0 2.26-1.07 3.8-.91.65.03 2.47.26 3.64 1.98-.09.06-2.17 1.28-2.15 3.81.03 3.02 2.65 4.03 2.68 4.04-.03.07-.42 1.44-1.38 2.83M13 3.5c.73-.83 1.94-1.46 2.94-1.5.13 1.17-.34 2.35-1.04 3.19-.69.85-1.83 1.51-2.95 1.42-.15-1.15.41-2.35 1.05-3.11z"/>
              </svg>
              <span class="lbl">iOS / macOS</span>
              <span class="ext">.mobileconfig</span>
            </button>
            <button @click="downloadTrustPackage('windows')" class="trust-tile">
              <svg class="h-8 w-8" viewBox="0 0 24 24" fill="currentColor">
                <path d="M0 3.449L9.75 2.1v9.451H0m10.949-9.602L24 0v11.4H10.949M0 12.6h9.75v9.451L0 20.699M10.949 12.6H24V24l-12.9-1.801"/>
              </svg>
              <span class="lbl">Windows</span>
              <span class="ext">.cmd</span>
            </button>
            <button @click="downloadTrustPackage('linux')" class="trust-tile">
              <svg class="h-8 w-8" viewBox="0 0 24 24" fill="currentColor">
                <path d="M12.504 0c-.155 0-.315.008-.48.021-4.226.333-3.105 4.807-3.17 6.298-.076 1.092-.3 1.953-1.05 3.02-.885 1.051-2.127 2.75-2.716 4.521-.278.832-.41 1.684-.287 2.489a.424.424 0 00-.11.135c-.26.268-.45.6-.663.839-.199.199-.485.267-.797.4-.313.136-.658.269-.864.68-.09.189-.136.394-.132.602 0 .199.027.4.055.536.058.399.116.728.04.97-.249.68-.28 1.145-.106 1.484.174.334.535.47.94.601.81.2 1.91.135 2.774.6.926.466 1.866.67 2.616.47.526-.116.97-.464 1.208-.946.587-.003 1.23-.269 2.26-.334.699-.058 1.574.267 2.577.2.025.134.063.198.114.333l.003.003c.391.778 1.113 1.368 1.884 1.43.868.074 1.68-.535 1.94-1.268a2.142 2.142 0 00.087-.326c.199.045.381.064.524.041a.526.526 0 00.408-.329c.04-.125.072-.29.072-.479 0-.194-.032-.403-.096-.612-.156-.546-.483-1.17-.816-1.697-.162-.268-.337-.503-.457-.696-.07-.107-.137-.2-.18-.285-.04-.073-.073-.146-.073-.221 0-.129.021-.27.045-.385.055-.333.095-.672.022-1.028-.075-.334-.286-.675-.63-.892-.143-.085-.252-.138-.321-.167-.184-.068-.317-.13-.543-.244-.399-.201-.688-.41-1.005-.7-.33-.316-.64-.64-.949-.927-.308-.283-.612-.539-.907-.713-.368-.201-.722-.34-1.107-.437.076-.248.076-.497.061-.745.016-.397.016-.802.016-1.218 0-.268-.018-.55-.076-.824-.075-.373-.247-.737-.49-.963a1.284 1.284 0 00-.367-.27c.036-.04.075-.08.116-.12.869-.879 1.447-1.876 1.762-2.999.361-1.298.395-2.836-.02-4.555C15.68.87 14.17.03 12.504 0z"/>
              </svg>
              <span class="lbl">Linux</span>
              <span class="ext">.sh</span>
            </button>
            <button @click="downloadTrustPackage('android')" class="trust-tile">
              <svg class="h-8 w-8" viewBox="0 0 24 24" fill="currentColor">
                <path d="M17.523 15.341a.85.85 0 01-.849-.849.85.85 0 01.849-.849.85.85 0 01.849.849.85.85 0 01-.849.849m-11.046 0a.85.85 0 01-.849-.849.85.85 0 01.849-.849.85.85 0 01.849.849.85.85 0 01-.849.849m11.4-6.02l2.009-3.48a.42.42 0 00-.153-.571.42.42 0 00-.571.153l-2.036 3.527A12.286 12.286 0 0012 7.594a12.29 12.29 0 00-5.126 1.356L4.838 5.423a.42.42 0 00-.571-.153.42.42 0 00-.153.571l2.009 3.48C2.559 11.428 0 15.455 0 20.045h24c0-4.59-2.559-8.617-6.123-10.724"/>
              </svg>
              <span class="lbl">Android</span>
              <span class="ext">.crt</span>
            </button>
            <button @click="downloadTrustPackage('ca.pem')" class="trust-tile">
              <LockClosedIcon class="h-8 w-8" />
              <span class="lbl">CA Certificate</span>
              <span class="ext">.pem</span>
            </button>
          </div>

          <p class="fh" style="margin-top:12px">
            Install these trust packages on client devices to enable trusted HTTPS for internal domains
            ({{ config.domain_suffixes.map(s => '*.' + s).join(', ') }}).
            The iOS/macOS profile is signed for seamless installation.
          </p>
        </div>
      </div>

      <!-- Status Message -->
      <div v-if="message" class="rounded-lg p-3" style="margin-bottom:18px" :style="messageType === 'success' ? 'background:rgba(0,205,171,.08);border:1px solid var(--line-teal)' : 'background:rgba(239,68,68,.08);border:1px solid rgba(239,68,68,.3)'">
        <div class="flex items-center gap-2">
          <CheckCircleIcon v-if="messageType === 'success'" class="h-5 w-5" style="color:var(--teal)" />
          <XCircleIcon v-else class="h-5 w-5" style="color:var(--danger-fg)" />
          <p class="txt" style="font-weight:500" :style="messageType === 'success' ? 'color:var(--fg)' : 'color:var(--danger-fg)'">{{ message }}</p>
        </div>
      </div>

      <!-- Action Buttons -->
      <div class="btnbar" style="justify-content:flex-end">
        <button @click="saveSettings" :disabled="isSaving" class="btn btn-primary btn-sm">
          <ArrowPathIcon v-if="isSaving" class="animate-spin h-4 w-4" />
          {{ isSaving ? 'Saving…' : 'Save Settings' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, markRaw, type Component } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems, Listbox, ListboxButton, ListboxOption, ListboxOptions } from '@headlessui/vue'
import {
  GlobeAltIcon,
  ServerStackIcon,
  Cog6ToothIcon,
  PlusIcon,
  TrashIcon,
  ArrowPathIcon,
  ExclamationTriangleIcon,
  XMarkIcon,
  ArrowsRightLeftIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ChevronUpDownIcon,
  CheckIcon,
  CheckCircleIcon,
  XCircleIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  ComputerDesktopIcon,
  SignalIcon,
  GlobeEuropeAfricaIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'

interface InternalDNSRecord {
  hostname: string
  ip: string
  type: string
  domain: string
}

interface DNSSettings {
  domain_suffix: string
  domain_suffixes: string[]
  internal_dns_records: InternalDNSRecord[]
  coredns_port: number
  bind_mode: string
  upstream_forward_enabled: boolean
  upstream_forward_servers: string[]
}

// Constants
const recordTypes = ['A', 'AAAA']

const bindModes: { value: string; label: string; description: string; icon: Component }[] = [
  { value: 'internal', label: 'Internal IPs Only', description: 'RFC1918 addresses only (Recommended)', icon: markRaw(ShieldCheckIcon) },
  { value: 'localhost', label: 'Localhost Only', description: 'Bind to 127.0.0.1 only', icon: markRaw(ComputerDesktopIcon) },
  { value: 'veth', label: 'Namespace VETHs', description: 'Bind to namespace virtual interfaces', icon: markRaw(SignalIcon) },
  { value: 'all', label: 'All Interfaces', description: 'Bind on all IPs (security risk)', icon: markRaw(GlobeEuropeAfricaIcon) }
]

// Form state
const config = reactive<DNSSettings>({
  domain_suffix: 'privycs.internal',
  domain_suffixes: ['privycs.internal'],
  internal_dns_records: [],
  coredns_port: 53,
  bind_mode: 'internal',
  upstream_forward_enabled: true,
  upstream_forward_servers: ['', '']
})

// UI state
const isLoading = ref(true)
const isSaving = ref(false)
const message = ref('')
const messageType = ref<'success' | 'error'>('success')
const newSuffix = ref('')
const isLoadingCA = ref(false)
const webCAStatus = ref<any>(null)

// Domain dropdown positioning (Teleport to body requires manual coordinates)
const domainRefs = ref<Record<number, HTMLElement | null>>({})
const domainDropdownStyles = reactive<Record<number, Record<string, string>>>({})

const setDomainRef = (index: number, el: HTMLElement | null) => {
  domainRefs.value[index] = el
}

const updateDropdownPosition = (index: number) => {
  const el = domainRefs.value[index]
  if (!el) return
  const rect = el.getBoundingClientRect()
  domainDropdownStyles[index] = {
    top: `${rect.bottom + 4}px`,
    left: `${rect.left}px`,
    width: `${rect.width}px`
  }
}

// Helpers
const getBindModeLabel = (value: string): string => {
  return bindModes.find(m => m.value === value)?.label || value
}

const getBindModeIcon = (value: string): Component => {
  return bindModes.find(m => m.value === value)?.icon || ShieldCheckIcon
}

// IP validation
const ipv4Regex = /^(\d{1,3}\.){3}\d{1,3}$/
const ipv6Regex = /^([0-9a-fA-F]{0,4}:){2,7}[0-9a-fA-F]{0,4}$/

const isValidIPv4 = (ip: string): boolean => {
  if (!ipv4Regex.test(ip)) return false
  return ip.split('.').every(octet => {
    const n = parseInt(octet, 10)
    return n >= 0 && n <= 255
  })
}

const isValidIPv6 = (ip: string): boolean => {
  return ipv6Regex.test(ip) || /^::$/.test(ip) || /^::1$/.test(ip)
}

const isValidIP = (ip: string): boolean => {
  return isValidIPv4(ip) || isValidIPv6(ip)
}

const detectRecordType = (ip: string): 'A' | 'AAAA' => {
  return ip.includes(':') ? 'AAAA' : 'A'
}

const onIpInput = (record: InternalDNSRecord) => {
  if (record.ip) {
    record.type = detectRecordType(record.ip)
  }
}

// Load settings
const loadSettings = async () => {
  isLoading.value = true
  try {
    const data = await apiRequest('/api/v1/settings/dns')
    if (data && data.settings) {
      config.domain_suffix = data.settings.domain_suffix || 'privycs.internal'
      config.domain_suffixes = data.settings.domain_suffixes || [config.domain_suffix]
      const records = data.settings.internal_dns_records || []
      const defaultDomain = config.domain_suffixes[0] || 'privycs.internal'
      records.forEach((r: InternalDNSRecord) => {
        if (!r.domain) r.domain = defaultDomain
        r.type = r.ip ? detectRecordType(r.ip) : (r.type || 'A')
      })
      config.internal_dns_records = records
      config.coredns_port = data.settings.coredns_port || 53
      config.bind_mode = data.settings.bind_mode || 'internal'
      config.upstream_forward_enabled = data.settings.upstream_forward_enabled !== false
      const servers = data.settings.upstream_forward_servers || []
      config.upstream_forward_servers = [servers[0] || '', servers[1] || '']
    }
  } catch (error) {
    console.error('[DnsSettings] Failed to load settings:', error)
    showMessage('Failed to load DNS settings', 'error')
  } finally {
    isLoading.value = false
  }
}

// Save settings
const saveSettings = async () => {
  // Validate IPs before saving
  const invalidRecords = config.internal_dns_records.filter(r => r.ip && !isValidIP(r.ip))
  if (invalidRecords.length > 0) {
    showMessage(`${invalidRecords.length} record(s) have invalid IP addresses. Please fix them before saving.`, 'error')
    return
  }

  isSaving.value = true
  try {
    const forwarders = config.upstream_forward_servers.filter(s => s && s.trim())

    const data = await apiRequest('/api/v1/settings/dns', {
      method: 'PUT',
      body: JSON.stringify({
        domain_suffix: config.domain_suffixes[0] || config.domain_suffix,
        domain_suffixes: config.domain_suffixes,
        internal_dns_records: config.internal_dns_records,
        coredns_port: config.coredns_port,
        bind_mode: config.bind_mode,
        upstream_forward_enabled: config.upstream_forward_enabled,
        upstream_forward_servers: forwarders
      })
    })

    if (data && data.success) {
      showMessage('DNS settings saved successfully. Configuration will be synced to all agents.', 'success')
    } else {
      showMessage(data?.error || 'Failed to save DNS settings', 'error')
    }
  } catch (error) {
    console.error('[DnsSettings] Failed to save settings:', error)
    showMessage('Failed to save DNS settings', 'error')
  } finally {
    isSaving.value = false
  }
}

// Domain suffix management
const addSuffix = () => {
  const suffix = newSuffix.value.trim().toLowerCase()
  if (suffix && !config.domain_suffixes.includes(suffix)) {
    config.domain_suffixes.push(suffix)
    newSuffix.value = ''
  }
}

const removeSuffix = (index: number) => {
  if (config.domain_suffixes.length > 1) {
    config.domain_suffixes.splice(index, 1)
  }
}

const moveSuffix = (index: number, direction: number) => {
  const newIndex = index + direction
  if (newIndex < 0 || newIndex >= config.domain_suffixes.length) return
  const item = config.domain_suffixes.splice(index, 1)[0]
  config.domain_suffixes.splice(newIndex, 0, item)
}

// Port management
const onPortInput = (event: Event) => {
  const val = parseInt((event.target as HTMLInputElement).value, 10)
  if (!isNaN(val) && val >= 1 && val <= 65535) {
    config.coredns_port = val
  }
}

const adjustPort = (delta: number) => {
  const next = config.coredns_port + delta
  if (next >= 1 && next <= 65535) {
    config.coredns_port = next
  }
}

// Record management
const addRecord = () => {
  config.internal_dns_records.push({
    hostname: '',
    ip: '',
    type: 'A',
    domain: config.domain_suffixes[0] || 'privycs.internal'
  })
}

const removeRecord = (index: number) => {
  config.internal_dns_records.splice(index, 1)
}

const moveRecord = (index: number, direction: number) => {
  const newIndex = index + direction
  if (newIndex < 0 || newIndex >= config.internal_dns_records.length) return
  const item = config.internal_dns_records.splice(index, 1)[0]
  config.internal_dns_records.splice(newIndex, 0, item)
}

const showMessage = (msg: string, type: 'success' | 'error') => {
  message.value = msg
  messageType.value = type
  setTimeout(() => {
    message.value = ''
  }, 5000)
}

// Web CA status
const loadWebCAStatus = async () => {
  isLoadingCA.value = true
  try {
    const data = await apiRequest('/api/v1/settings/dns/web-ca/status')
    if (data?.success && data.ca_exists) {
      webCAStatus.value = data.ca
    } else {
      webCAStatus.value = null
    }
  } catch (error) {
    console.error('[DnsSettings] Failed to load Web CA status:', error)
    webCAStatus.value = null
  } finally {
    isLoadingCA.value = false
  }
}

const downloadTrustPackage = async (platform: string) => {
  try {
    const token = localStorage.getItem('auth-token')
    const response = await fetch(`/api/v1/settings/dns/trust-package/${platform}`, {
      headers: { 'Authorization': `Bearer ${token}` }
    })
    if (!response.ok) {
      showMessage(`Failed to download ${platform} trust package`, 'error')
      return
    }
    const blob = await response.blob()
    const disposition = response.headers.get('Content-Disposition')
    const filenameMatch = disposition?.match(/filename="(.+)"/)
    const filename = filenameMatch ? filenameMatch[1] : `privycs-trust-${platform}`

    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  } catch (error) {
    console.error('[DnsSettings] Failed to download trust package:', error)
    showMessage(`Failed to download ${platform} trust package`, 'error')
  }
}

const formatDate = (dateStr: string): string => {
  if (!dateStr) return 'N/A'
  return new Date(dateStr).toLocaleDateString('en-US', { year: 'numeric', month: 'short', day: 'numeric' })
}

// Initialize
onMounted(() => {
  loadSettings()
  loadWebCAStatus()
})
</script>

<style scoped>
.trust-tile {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--card);
  color: var(--fg-3);
  transition: .2s;
}
.trust-tile:hover {
  border-color: var(--line-teal);
  background: var(--surface-2);
  color: var(--teal);
  transform: translateY(-2px);
}
.trust-tile .lbl { font-size: 12px; font-weight: 600; color: var(--fg-2); }
.trust-tile:hover .lbl { color: var(--fg); }
.trust-tile .ext { font-family: var(--mono); font-size: 10px; color: var(--fg-4); }
</style>
