<template>
  <div>
    <!-- sc-head -->
    <div class="sc-head">
      <div class="l">
        <h2>Subnet Calculator</h2>
        <p>Subtract excluded ranges from your base networks — output ready for WireGuard or OpenVPN split-tunnel configs.</p>
      </div>
    </div>

    <!-- sc-inputs: Base + Excluded -->
    <div class="sc-inputs">
      <!-- Base Networks -->
      <div class="scbox base">
        <div class="sbh">
          <span class="t"><span class="d teal"></span> Base Networks</span>
          <Menu as="div" class="relative inline-block">
            <MenuButton class="presetbtn">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12h14"/></svg>
              Presets
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-95" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-64 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-for="preset in allowedPresets" :key="preset.key" v-slot="{ active }">
                    <button
                      @click="setAllowedPreset(preset.value)"
                      :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex flex-col items-start px-4 py-2 text-sm w-full text-left']"
                    >
                      <span class="font-medium">{{ preset.label }}</span>
                      <span class="text-xs text-text-tertiary mt-0.5 font-mono">{{ preset.value }}</span>
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>
        <div class="sbb">
          <textarea
            v-model="allowedIPs"
            placeholder="0.0.0.0/0, ::/0"
          ></textarea>
          <div class="qchips">
            <span class="qchip" @click="setAllowedPreset('0.0.0.0/0, ::/0')">0.0.0.0/0</span>
            <span class="qchip" @click="setAllowedPreset('::/0')">::/0</span>
            <span class="qchip" @click="setAllowedPreset('10.0.0.0/8')">10.0.0.0/8</span>
          </div>
        </div>
      </div>

      <!-- Excluded Networks -->
      <div class="scbox excl">
        <div class="sbh">
          <span class="t"><span class="d red"></span> Excluded Networks</span>
          <Menu as="div" class="relative inline-block">
            <MenuButton class="presetbtn">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12h14"/></svg>
              Presets
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-95" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-72 max-h-96 overflow-y-auto origin-top-right rounded-md bg-surface border border-border shadow-lg">
                <!-- IPv4 Section -->
                <div class="px-3 py-1.5 text-xs font-semibold text-text-tertiary uppercase tracking-wide bg-surface-tertiary">
                  IPv4 Only
                </div>
                <div class="py-1">
                  <MenuItem v-for="preset in excludedPresetsIPv4" :key="preset.key" v-slot="{ active }">
                    <button
                      @click="addExcludedPreset(preset.value)"
                      :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex flex-col items-start px-4 py-2 text-sm w-full text-left']"
                    >
                      <span class="font-medium">{{ preset.label }}</span>
                    </button>
                  </MenuItem>
                </div>
                <!-- IPv6 Section -->
                <div class="px-3 py-1.5 text-xs font-semibold text-text-tertiary uppercase tracking-wide bg-surface-tertiary">
                  IPv6 Only
                </div>
                <div class="py-1">
                  <MenuItem v-for="preset in excludedPresetsIPv6" :key="preset.key" v-slot="{ active }">
                    <button
                      @click="addExcludedPreset(preset.value)"
                      :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex flex-col items-start px-4 py-2 text-sm w-full text-left']"
                    >
                      <span class="font-medium">{{ preset.label }}</span>
                    </button>
                  </MenuItem>
                </div>
                <!-- Dual-Stack Section -->
                <div class="px-3 py-1.5 text-xs font-semibold text-text-tertiary uppercase tracking-wide bg-surface-tertiary">
                  Dual-Stack (IPv4 + IPv6)
                </div>
                <div class="py-1">
                  <MenuItem v-for="preset in excludedPresetsDualStack" :key="preset.key" v-slot="{ active }">
                    <button
                      @click="addExcludedPreset(preset.value)"
                      :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex flex-col items-start px-4 py-2 text-sm w-full text-left']"
                    >
                      <span class="font-medium">{{ preset.label }}</span>
                    </button>
                  </MenuItem>
                </div>
                <!-- Microsoft 365 Section -->
                <div class="px-3 py-1.5 text-xs font-semibold text-text-tertiary uppercase tracking-wide bg-surface-tertiary flex items-center gap-1.5">
                  <svg class="h-3.5 w-3.5 text-info-500" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M11.5 2.5v9h-9v-9h9zm1 0h9v9h-9v-9zm-1 10v9h-9v-9h9zm1 0h9v9h-9v-9z"/>
                  </svg>
                  Microsoft 365
                </div>
                <div class="py-1">
                  <MenuItem v-for="preset in excludedPresetsM365" :key="preset.key" v-slot="{ active }">
                    <button
                      @click="addExcludedPreset(preset.value)"
                      :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex flex-col items-start px-4 py-2 text-sm w-full text-left']"
                    >
                      <span class="font-medium">{{ preset.label }}</span>
                      <span class="text-xs text-text-tertiary mt-0.5">{{ preset.desc }}</span>
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>
        <div class="sbb">
          <textarea
            v-model="excludedIPs"
            placeholder="10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, fc00::/7"
          ></textarea>
          <div class="qchips">
            <span class="qchip add" @click="addExcludedPreset('10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16')">RFC1918</span>
            <span class="qchip add" @click="addExcludedPreset('fc00::/7')">fc00::/7</span>
            <span class="qchip add" @click="addExcludedPreset('100.64.0.0/10')">100.64.0.0/10</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Picker: Defined Networks -->
    <div class="picker">
      <div class="pick-h">
        <span class="pt">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>
          Defined Networks
        </span>
        <span class="filt2">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg>
          <input v-model="networkFilter" placeholder="Filter networks…">
        </span>
        <span class="pc"><b>{{ selectedDefinedNetworks.length }}</b> selected</span>
        <button class="addbtn" @click="addSelectedToExcluded">Add to excluded</button>
      </div>
      <div class="pick-grid">
        <span
          v-for="net in filteredDefinedNetworks"
          :key="net.id"
          class="nchip"
          :class="{ on: selectedDefinedNetworks.includes(net.network_cidr) }"
          @click="toggleDefinedNetwork(net)"
        >
          <span class="nd" :class="net.network_cidr.includes(':') ? 'v6' : 'v4'"></span>
          <span class="nn">{{ net.network_name }}</span>
          <span class="nc">{{ net.network_cidr }}</span>
          <span class="nk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3"><path d="M5 12l5 5L20 7"/></svg>
          </span>
        </span>
        <span v-if="filteredDefinedNetworks.length === 0" class="text-xs text-text-tertiary p-2">
          {{ definedNetworks.length === 0 ? 'No defined networks found.' : 'No networks match the filter.' }}
        </span>
      </div>
    </div>

    <!-- Action row: Cloud fetcher + Calculate button -->
    <div class="sc-action">
      <div class="cloudbox">
        <span class="ci2">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M4 15a4 4 0 0 0 4 4h9a4 4 0 0 0 1-7.9A6 6 0 0 0 6 9a4 4 0 0 0-2 6z"/></svg>
        </span>
        <div class="cl">
          <b>Cloud Services IP Fetcher</b>
          <span>append a provider's published ranges to exclusions</span>
        </div>
        <!-- Provider select (Headless UI) -->
        <Listbox v-model="selectedCloudProvider" as="div" class="relative" style="min-width:150px">
          <ListboxButton class="sel" style="text-align:left;font-size:13px;padding:9px 34px 9px 12px">
            {{ cloudProviders.find(p => p.id === selectedCloudProvider)?.name || 'Select provider' }}
          </ListboxButton>
          <ListboxOptions class="absolute z-20 mt-1 w-full max-h-60 overflow-auto rounded-[11px] bg-surface border border-border py-1 shadow-lg focus:outline-none">
            <ListboxOption v-for="p in cloudProviders" :key="p.id" :value="p.id" v-slot="{ active, selected }">
              <div :class="['px-3 py-2 text-[13px] cursor-pointer', active ? 'bg-surface-hover' : '', selected ? 'text-[var(--teal)] font-medium' : 'text-text']">{{ p.name }}</div>
            </ListboxOption>
          </ListboxOptions>
        </Listbox>
        <!-- Service select (Headless UI, only if provider has services) -->
        <Listbox
          v-if="selectedProvider.services && selectedProvider.services.length > 0"
          v-model="selectedCloudService"
          as="div" class="relative" style="min-width:150px"
        >
          <ListboxButton class="sel" style="text-align:left;font-size:13px;padding:9px 34px 9px 12px">
            {{ selectedProvider.services.find(s => s.value === selectedCloudService)?.label || 'All Services' }}
          </ListboxButton>
          <ListboxOptions class="absolute z-20 mt-1 w-full max-h-60 overflow-auto rounded-[11px] bg-surface border border-border py-1 shadow-lg focus:outline-none">
            <ListboxOption v-for="svc in selectedProvider.services" :key="svc.value" :value="svc.value" v-slot="{ active, selected }">
              <div :class="['px-3 py-2 text-[13px] cursor-pointer', active ? 'bg-surface-hover' : '', selected ? 'text-[var(--teal)] font-medium' : 'text-text']">{{ svc.label }}</div>
            </ListboxOption>
          </ListboxOptions>
        </Listbox>
        <button class="cfb" @click="fetchCloudIPs" :disabled="cloudFetchLoading">
          <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" style="vertical-align:-2px"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg>
          {{ cloudFetchLoading ? 'Fetching…' : 'Fetch IPs' }}
        </button>
        <span v-if="cloudFetchError" class="text-xs" style="color:var(--danger-fg)">{{ cloudFetchError }}</span>
        <span v-if="cloudFetchCount > 0 && !cloudFetchError" class="text-xs" style="color:var(--ok-fg)">Added {{ cloudFetchCount }} ranges</span>
      </div>

      <button class="calcbtn" @click="calculate">
        <b>
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><rect x="4" y="3" width="16" height="18" rx="2"/><path d="M8 7h8M8 11h8M8 15h5"/></svg>
          Calculate Subnets
        </b>
        <span>base − excluded → CIDR ranges</span>
      </button>
    </div>

    <!-- Results v2 -->
    <div class="resv2">
      <!-- Summary bar -->
      <div class="sumbar">
        <div class="si">
          <div class="k">Result Ranges</div>
          <div class="v teal">{{ networks.length || '—' }}</div>
        </div>
        <div class="si">
          <div class="k">Addresses Covered</div>
          <div class="v">{{ networks.length > 0 ? networks.filter(n => n.version === 4).length + networks.filter(n => n.version === 6).length : '—' }}<small v-if="networks.length > 0"> nets</small></div>
        </div>
        <div class="si">
          <div class="k">Base / Excluded</div>
          <div class="v">
            {{ allowedIPs ? allowedIPs.split(/[,;\n]+/).filter(s => s.trim()).length : 0 }}
            <small> / </small>
            {{ excludedIPs ? excludedIPs.split(/[,;\n]+/).filter(s => s.trim()).length : 0 }}
          </div>
        </div>
        <div class="si">
          <div class="k">IP Version</div>
          <div class="v">
            <template v-if="networks.length > 0">
              <template v-if="networks.some(n => n.version === 4) && networks.some(n => n.version === 6)">IPv4<small> + v6</small></template>
              <template v-else-if="networks.some(n => n.version === 4)">IPv4</template>
              <template v-else>IPv6</template>
            </template>
            <template v-else>—</template>
          </div>
        </div>
      </div>

      <!-- Format tabs + copy -->
      <div class="rctrl">
        <div class="fmt-tabs">
          <button
            class="ft"
            :class="{ on: activeFormat === 'wg' }"
            @click="activeFormat = 'wg'"
          >
            <span class="pm">
              <svg viewBox="-0.6 -0.6 26.2 25.2" fill="#88171A"><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272z"/></svg>
            </span>
            WireGuard AllowedIPs
          </button>
          <button
            class="ft"
            :class="{ on: activeFormat === 'ovpn' }"
            @click="activeFormat = 'ovpn'"
          >
            <span class="pm">
              <svg viewBox="0 0 24 24" fill="#EA7E20"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
            </span>
            OpenVPN Routes
          </button>
          <button
            class="ft"
            :class="{ on: activeFormat === 'list' }"
            @click="activeFormat = 'list'"
          >
            <span class="pm">
              <svg viewBox="0 0 24 24" fill="none" stroke="var(--teal)" stroke-width="2"><path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01"/></svg>
            </span>
            Plain List
          </button>
        </div>
        <button
          class="copybtn"
          @click="copyToClipboard(activeFormat === 'wg' ? result : activeFormat === 'ovpn' ? openVPNRoutes : networks.map(n => n.toString()).join('\n'))"
          :disabled="!result && !openVPNRoutes"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15V5a2 2 0 0 1 2-2h10"/></svg>
          Copy
        </button>
      </div>

      <!-- Output pre -->
      <div class="resout2">
        <pre style="margin:0;font-family:inherit;white-space:pre-wrap;word-break:break-all;overflow-wrap:anywhere">
          <template v-if="error"><span style="color:var(--danger-fg)">{{ error }}</span>
          </template>
          <template v-else-if="activeFormat === 'wg' && result">{{ result }}</template>
          <template v-else-if="activeFormat === 'ovpn' && openVPNRoutes">{{ openVPNRoutes }}</template>
          <template v-else-if="activeFormat === 'list' && networks.length > 0">{{ networks.map(n => n.toString()).join('\n') }}</template>
          <template v-else><span style="color:var(--fg-4);font-style:italic">Results will appear here after you click Calculate Subnets…</span></template>
        </pre>
      </div>
    </div>

    <!-- How It Works -->
    <details class="how" style="margin-top:18px">
      <summary>
        <span class="ci">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 16v-4M12 8h.01"/></svg>
        </span>
        How It Works
        <svg class="chev" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M6 9l6 6 6-6"/></svg>
      </summary>
      <div class="howb">
        <p style="margin-top:16px">The calculator performs CIDR arithmetic: it subtracts every <b>excluded network</b> from your <b>base networks</b>, producing the minimal set of ranges that covers everything in the base but nothing in the exclusions. The output is formatted for WireGuard <span style="color:var(--teal)">AllowedIPs</span>, OpenVPN <span style="color:var(--teal)">push "route …"</span> directives, or a plain CIDR list — ideal for split tunnels that route all traffic except local LANs.</p>
      </div>
    </details>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { showTime } from '@/utils/dateTime'
import { ref, computed, onMounted } from 'vue'
import {
  PlusIcon,
  ChevronDownIcon,
  ClipboardDocumentIcon,
  ExclamationCircleIcon,
  InformationCircleIcon,
  ArrowPathIcon,
  CommandLineIcon,
  GlobeAltIcon,
  ServerStackIcon,
  CloudIcon
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems, Disclosure, DisclosureButton, DisclosurePanel, Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import { apiRequest } from '@/config/api'
import { CalculatorIcon } from '@heroicons/vue/24/solid'
import {
  calculateAllowedIPs,
  formatAsOpenVPNPushRoutes,
  COMMON_EXCLUSIONS,
  DEFAULT_ALLOWED
} from '@/utils/ipSubnetCalculator'

// Form state
const allowedIPs = ref(DEFAULT_ALLOWED.fullTunnel)
const excludedIPs = ref('')

// Defined networks from /api/v1/networks
const definedNetworks = ref([])
const selectedDefinedNetworks = ref([])

onMounted(async () => {
  try {
    const data = await apiRequest('/api/v1/networks', { method: 'GET' })
    definedNetworks.value = (data.networks || []).filter(n => n.network_cidr)
  } catch (err) {
    console.error('Failed to load defined networks:', err)
  }
})

function toggleDefinedNetwork(net) {
  const idx = selectedDefinedNetworks.value.indexOf(net.network_cidr)
  if (idx >= 0) {
    // Remove from selection and from excludedIPs
    selectedDefinedNetworks.value.splice(idx, 1)
    const cidrs = excludedIPs.value.split(',').map(s => s.trim()).filter(s => s && s !== net.network_cidr)
    excludedIPs.value = cidrs.join(', ')
  } else {
    // Add to selection and to excludedIPs
    selectedDefinedNetworks.value.push(net.network_cidr)
    addExcludedPreset(net.network_cidr)
  }
}

function clearSelectedDefinedNetworks() {
  const toRemove = new Set(selectedDefinedNetworks.value)
  const cidrs = excludedIPs.value.split(',').map(s => s.trim()).filter(s => s && !toRemove.has(s))
  excludedIPs.value = cidrs.join(', ')
  selectedDefinedNetworks.value = []
}

// Results
const result = ref('')
const networks = ref([])
const error = ref('')
const openVPNRoutes = ref('')
const openVPNExcludedRoutes = computed(() => {
  if (!excludedIPs.value || !excludedIPs.value.trim()) return ''
  return excludedIPs.value.split(',').map(s => s.trim()).filter(s => s).join('\n')
})

// Cloud Services IP Fetcher state
const selectedCloudProvider = ref('microsoft')
const selectedCloudService = ref('all')
const cloudFetchLoading = ref(false)
const cloudFetchError = ref('')
const cloudFetchLastUpdated = ref('')
const cloudFetchCount = ref(0)

// Cloud providers configuration
const cloudProviders = [
  {
    id: 'microsoft',
    name: 'Microsoft 365',
    description: tr('Exchange, Teams, SharePoint, OneDrive'),
    icon: CloudIcon,
    color: 'text-info-500',
    endpoint: '/api/v1/tools/m365-endpoints',
    services: [
      { value: 'all', label: tr('All Services') },
      { value: 'optimize', label: tr('Optimize Category (Critical)') },
      { value: 'allow', label: tr('Allow Category (Important)') },
      { value: 'exchange', label: tr('Exchange Online') },
      { value: 'sharepoint', label: tr('SharePoint Online') },
      { value: 'teams', label: tr('Microsoft Teams') },
      { value: 'common', label: tr('Common Services') }
    ]
  },
  {
    id: 'aws',
    name: 'Amazon AWS',
    description: tr('EC2, S3, CloudFront, Lambda'),
    icon: ServerStackIcon,
    color: 'text-proto-openvpn-500',
    endpoint: '/api/v1/tools/cloud-ips/aws',
    services: [
      { value: 'all', label: tr('All AWS Services') },
      { value: 'EC2', label: tr('EC2 (Compute)') },
      { value: 'S3', label: tr('S3 (Storage)') },
      { value: 'CLOUDFRONT', label: tr('CloudFront (CDN)') },
      { value: 'AMAZON', label: tr('Amazon Services') },
      { value: 'ROUTE53', label: tr('Route 53 (DNS)') },
      { value: 'DYNAMODB', label: tr('DynamoDB') },
      { value: 'GLOBALACCELERATOR', label: tr('Global Accelerator') }
    ]
  },
  {
    id: 'google',
    name: 'Google',
    description: tr('GCP, YouTube, Google Services'),
    icon: GlobeAltIcon,
    color: 'text-error-500',
    endpoint: '/api/v1/tools/cloud-ips/google',
    services: [
      { value: 'all', label: tr('All Google Services (YouTube, etc.)') },
      { value: 'cloud', label: tr('Google Cloud Platform Only') }
    ]
  },
  {
    id: 'cloudflare',
    name: 'Cloudflare',
    description: tr('CDN, DNS, DDoS Protection'),
    icon: CloudIcon,
    color: 'text-proto-openvpn-400',
    endpoint: '/api/v1/tools/cloud-ips/cloudflare',
    services: []
  },
  {
    id: 'github',
    name: 'GitHub',
    description: tr('Git, Actions, Pages, Copilot'),
    icon: ServerStackIcon,
    color: 'text-text-tertiary',
    endpoint: '/api/v1/tools/cloud-ips/github',
    services: []
  },
  {
    id: 'zoom',
    name: 'Zoom',
    description: tr('Video Conferencing'),
    icon: CloudIcon,
    color: 'text-info-400',
    endpoint: '/api/v1/tools/cloud-ips/zoom',
    services: []
  },
  {
    id: 'netflix',
    name: 'Netflix',
    description: tr('Streaming (Open Connect CDN)'),
    icon: CloudIcon,
    color: 'text-error-600',
    endpoint: '/api/v1/tools/cloud-ips/netflix',
    services: []
  },
  {
    id: 'fastly',
    name: 'Fastly CDN',
    description: tr('CDN for streaming services'),
    icon: ServerStackIcon,
    color: 'text-error-400',
    endpoint: '/api/v1/tools/cloud-ips/fastly',
    services: []
  },
  {
    id: 'akamai',
    name: 'Akamai CDN',
    description: tr('CDN for Disney+, HBO, etc.'),
    icon: ServerStackIcon,
    color: 'text-info-500',
    endpoint: '/api/v1/tools/cloud-ips/akamai',
    services: []
  },
  {
    id: 'apple',
    name: 'Apple',
    description: tr('Apple TV+, iCloud, App Store'),
    icon: CloudIcon,
    color: 'text-text-tertiary',
    endpoint: '/api/v1/tools/cloud-ips/apple',
    services: []
  }
]

// Computed: Selected provider object
const selectedProvider = computed(() => {
  return cloudProviders.find(p => p.id === selectedCloudProvider.value) || cloudProviders[0]
})

// Computed: Selected service label
const selectedServiceLabel = computed(() => {
  const provider = selectedProvider.value
  if (!provider.services || provider.services.length === 0) return ''
  const svc = provider.services.find(s => s.value === selectedCloudService.value)
  return svc ? svc.label : provider.services[0].label
})

// Platform selection for VPN bypass scripts
const policyRoutingPlatform = ref('linux')

// Helper: Parse excluded CIDRs
const parsedExcludedCidrs = computed(() => {
  if (!excludedIPs.value || !excludedIPs.value.trim()) {
    return { all: [], ipv4: [], ipv6: [] }
  }

  const cidrs = excludedIPs.value
    .split(/[,;\n]+/)
    .map(s => s.trim())
    .filter(s => s.length > 0 && (s.includes('.') || s.includes(':')))

  const ipv4 = cidrs.filter(c => c.includes('.') && !c.includes(':'))
  const ipv6 = cidrs.filter(c => c.includes(':'))

  return { all: cidrs, ipv4, ipv6 }
})

// Stats for excluded CIDRs
const excludedCidrCount = computed(() => parsedExcludedCidrs.value.all.length)
const excludedIpv4Count = computed(() => parsedExcludedCidrs.value.ipv4.length)
const excludedIpv6Count = computed(() => parsedExcludedCidrs.value.ipv6.length)

// Linux wg-quick PostUp/PostDown config
const linuxPolicyConfig = computed(() => {
  const { ipv4, ipv6 } = parsedExcludedCidrs.value
  if (ipv4.length === 0 && ipv6.length === 0) return ''

  let config = `[Interface]
PrivateKey = YOUR_PRIVATE_KEY
Address = 10.0.0.2/32
DNS = 1.1.1.1

`

  ipv4.forEach(cidr => {
    config += `PostUp = ip route add ${cidr} via $(ip route show default | grep -oP 'via \\K[^ ]+') metric 10\n`
  })

  ipv6.forEach(cidr => {
    config += `PostUp = ip -6 route add ${cidr} via $(ip -6 route show default | grep -oP 'via \\K[^ ]+') metric 10\n`
  })

  config += `\n`

  ipv4.forEach(cidr => {
    config += `PostDown = ip route del ${cidr}\n`
  })

  ipv6.forEach(cidr => {
    config += `PostDown = ip -6 route del ${cidr}\n`
  })

  config += `
[Peer]
PublicKey = SERVER_PUBLIC_KEY
AllowedIPs = 0.0.0.0/0, ::/0
Endpoint = vpn.example.com:51820`

  return config
})

// Windows add-routes.bat script
const windowsAddRoutesScript = computed(() => {
  const { ipv4, ipv6 } = parsedExcludedCidrs.value
  if (ipv4.length === 0 && ipv6.length === 0) return '@echo off\necho No routes to add.\npause'

  let script = `@echo off
setlocal enabledelayedexpansion

echo Detecting default gateway...
for /f "tokens=3" %%i in ('route print 0.0.0.0 ^| findstr "0.0.0.0"') do (
    set GATEWAY=%%i
    goto :found
)
:found

if "%GATEWAY%"=="" (
    echo ERROR: Could not detect IPv4 default gateway
    pause
    exit /b 1
)

echo IPv4 Gateway detected: %GATEWAY%
`

  if (ipv6.length > 0) {
    script += `
set IF_IDX=
for /f "tokens=1,5" %%a in ('netsh interface ipv6 show route ^| findstr "::/0"') do (
    if "%%a"=="No" set IF_IDX=%%b
    if "%%a"=="Yes" set IF_IDX=%%b
)
if defined IF_IDX (
    echo IPv6 Default Route Interface: %IF_IDX%
) else (
    echo WARNING: No IPv6 default route found - skipping IPv6 routes
)
`
  }

  script += `echo.
echo Adding bypass routes...
echo.

`

  ipv4.forEach(cidr => {
    const [network, prefix] = cidr.split('/')
    const mask = prefixToMask(parseInt(prefix))
    script += `route add ${network} mask ${mask} %GATEWAY% metric 5\n`
  })

  if (ipv6.length > 0) {
    script += `\nif defined IF_IDX (\n`
    ipv6.forEach(cidr => {
      script += `    netsh interface ipv6 add route ${cidr} interface=%IF_IDX% metric=5\n`
    })
    script += `)\n`
  }

  const totalRoutes = ipv4.length + ipv6.length
  script += `
echo.
echo ${totalRoutes} route(s) added successfully.
echo Now connect WireGuard.
pause`

  return script
})

// Windows remove-routes.bat script
const windowsRemoveRoutesScript = computed(() => {
  const { ipv4, ipv6 } = parsedExcludedCidrs.value
  if (ipv4.length === 0 && ipv6.length === 0) return '@echo off\necho No routes to remove.\npause'

  let script = `@echo off
echo Removing bypass routes...
echo.

`

  ipv4.forEach(cidr => {
    const [network, prefix] = cidr.split('/')
    const mask = prefixToMask(parseInt(prefix))
    script += `route delete ${network} mask ${mask}\n`
  })

  if (ipv6.length > 0) {
    script += `
set IF_IDX=
for /f "tokens=1,5" %%a in ('netsh interface ipv6 show route ^| findstr "::/0"') do (
    if "%%a"=="No" set IF_IDX=%%b
    if "%%a"=="Yes" set IF_IDX=%%b
)
if defined IF_IDX (
`
    ipv6.forEach(cidr => {
      script += `    netsh interface ipv6 delete route ${cidr} interface=%IF_IDX%\n`
    })
    script += `)\n`
  }

  const totalRoutes = ipv4.length + ipv6.length
  script += `
echo.
echo ${totalRoutes} route(s) removed.
pause`

  return script
})

// macOS shell script
const macosPolicyConfig = computed(() => {
  const { ipv4, ipv6 } = parsedExcludedCidrs.value
  if (ipv4.length === 0 && ipv6.length === 0) return ''

  let script = `#!/bin/bash
# VPN Bypass Script for macOS
# Run with: sudo ./vpn-bypass.sh add|remove

GATEWAY=$(route -n get default 2>/dev/null | grep gateway | awk '{print $2}')
GATEWAY6=$(route -n get -inet6 default 2>/dev/null | grep gateway | awk '{print $2}')

if [ -z "$GATEWAY" ]; then
    echo "ERROR: Could not detect IPv4 default gateway"
    exit 1
fi

echo "IPv4 Gateway: $GATEWAY"
[ -n "$GATEWAY6" ] && echo "IPv6 Gateway: $GATEWAY6"
echo ""

case "$1" in
    add)
        echo "Adding bypass routes..."
`

  ipv4.forEach(cidr => {
    script += `        route add -net ${cidr} "$GATEWAY"\n`
  })

  if (ipv6.length > 0) {
    script += `        [ -n "$GATEWAY6" ] && {\n`
    ipv6.forEach(cidr => {
      script += `            route add -inet6 ${cidr} "$GATEWAY6"\n`
    })
    script += `        }\n`
  }

  script += `        echo "Routes added. Connect WireGuard now."
        ;;
    remove)
        echo "Removing bypass routes..."
`

  ipv4.forEach(cidr => {
    script += `        route delete -net ${cidr}\n`
  })

  if (ipv6.length > 0) {
    ipv6.forEach(cidr => {
      script += `        route delete -inet6 ${cidr}\n`
    })
  }

  script += `        echo "Routes removed."
        ;;
    *)
        echo "Usage: $0 {add|remove}"
        exit 1
        ;;
esac`

  return script
})

function prefixToMask(prefix) {
  if (prefix < 0 || prefix > 32) return '255.255.255.255'
  const mask = (~0 << (32 - prefix)) >>> 0
  return [
    (mask >>> 24) & 255,
    (mask >>> 16) & 255,
    (mask >>> 8) & 255,
    mask & 255
  ].join('.')
}

// Presets for allowed IPs
const allowedPresets = [
  { key: 'fullTunnel', label: tr('Full Tunnel (Dual-Stack)'), value: DEFAULT_ALLOWED.fullTunnel },
  { key: 'ipv4Only', label: tr('Full Tunnel (IPv4 Only)'), value: DEFAULT_ALLOWED.fullTunnelIPv4Only },
  { key: 'ipv6Only', label: tr('Full Tunnel (IPv6 Only)'), value: DEFAULT_ALLOWED.fullTunnelIPv6Only }
]

// Presets for excluded IPs - IPv4 only
const excludedPresetsIPv4 = [
  { key: 'privateIPv4', label: tr('Private Networks (RFC1918)'), value: COMMON_EXCLUSIONS.privateNetworksIPv4 },
  { key: 'allLocalIPv4', label: tr('All Local Networks'), value: COMMON_EXCLUSIONS.allLocalIPv4 },
  { key: 'comprehensiveIPv4', label: tr('All Special-Use (IANA)'), value: COMMON_EXCLUSIONS.comprehensiveIPv4 }
]

// Presets for excluded IPs - IPv6 only
const excludedPresetsIPv6 = [
  { key: 'privateIPv6', label: tr('ULA (fc00::/7)'), value: COMMON_EXCLUSIONS.privateNetworksIPv6 },
  { key: 'allLocalIPv6', label: tr('All Local Networks'), value: COMMON_EXCLUSIONS.allLocalIPv6 },
  { key: 'comprehensiveIPv6', label: tr('All Special-Use (IANA)'), value: COMMON_EXCLUSIONS.comprehensiveIPv6 }
]

// Presets for excluded IPs - Dual-Stack
const excludedPresetsDualStack = [
  { key: 'privateDual', label: tr('Private Networks'), value: COMMON_EXCLUSIONS.privateNetworks },
  { key: 'loopback', label: tr('Loopback'), value: COMMON_EXCLUSIONS.loopback },
  { key: 'linkLocal', label: tr('Link-Local'), value: COMMON_EXCLUSIONS.linkLocal },
  { key: 'multicast', label: tr('Multicast'), value: COMMON_EXCLUSIONS.multicast },
  { key: 'allLocal', label: tr('All Local Networks'), value: COMMON_EXCLUSIONS.allLocal },
  { key: 'comprehensive', label: tr('All Special-Use (IANA)'), value: COMMON_EXCLUSIONS.comprehensive }
]

// Presets for Microsoft 365 / Office 365
const excludedPresetsM365 = [
  { key: 'm365Auth', label: tr('Authentication Only'), value: COMMON_EXCLUSIONS.m365Auth, desc: tr('Azure AD / Entra ID Login') },
  { key: 'm365Core', label: tr('Core Services'), value: COMMON_EXCLUSIONS.m365Core, desc: tr('Exchange, SharePoint, Teams') },
  { key: 'm365Full', label: tr('Full M365'), value: COMMON_EXCLUSIONS.m365Full, desc: tr('All Optimize + Allow endpoints') },
  { key: 'm365TeamsMedia', label: tr('Teams Media'), value: COMMON_EXCLUSIONS.m365TeamsMedia, desc: tr('Voice/Video (UDP 3478-3481)') },
  { key: 'm365Exchange', label: tr('Exchange Online'), value: COMMON_EXCLUSIONS.m365Exchange, desc: tr('Mail, Calendar, Contacts') },
  { key: 'm365SharePoint', label: tr('SharePoint Online'), value: COMMON_EXCLUSIONS.m365SharePoint, desc: tr('Files, OneDrive') }
]

// Set allowed preset
function setAllowedPreset(value) {
  allowedIPs.value = value
}

// Add excluded preset (appends to existing)
function addExcludedPreset(value) {
  if (excludedIPs.value.trim()) {
    excludedIPs.value = excludedIPs.value.trim() + ', ' + value
  } else {
    excludedIPs.value = value
  }
}

// Calculate subnets
function calculate() {
  const calcResult = calculateAllowedIPs(allowedIPs.value, excludedIPs.value)

  if (calcResult.error) {
    error.value = calcResult.error
    result.value = ''
    networks.value = []
    openVPNRoutes.value = ''
  } else {
    error.value = ''
    result.value = calcResult.result
    networks.value = calcResult.networks
    openVPNRoutes.value = formatAsOpenVPNPushRoutes(calcResult.networks).join('\n')
  }
}

// Fetch cloud provider IPs from backend API
async function fetchCloudIPs() {
  cloudFetchLoading.value = true
  cloudFetchError.value = ''
  cloudFetchCount.value = 0

  try {
    const provider = selectedProvider.value
    let endpoint = provider.endpoint

    // Add service parameter for providers that support it
    if (provider.services && provider.services.length > 0) {
      if (provider.id === 'microsoft') {
        endpoint = `${provider.endpoint}/${selectedCloudService.value}`
      } else if (provider.id === 'aws' && selectedCloudService.value !== 'all') {
        endpoint = `${provider.endpoint}/${selectedCloudService.value}`
      } else if (provider.id === 'google') {
        endpoint = `${provider.endpoint}?type=${selectedCloudService.value}`
      }
    }

    const response = await apiRequest(endpoint)

    if (response.success && response.all_cidrs) {
      // Append to excluded IPs
      if (excludedIPs.value.trim()) {
        excludedIPs.value = excludedIPs.value.trim() + ', ' + response.all_cidrs
      } else {
        excludedIPs.value = response.all_cidrs
      }

      cloudFetchCount.value = response.count || 0
      cloudFetchLastUpdated.value = showTime(new Date())

      // Auto-clear success message after 5 seconds
      setTimeout(() => {
        cloudFetchCount.value = 0
      }, 5000)
    } else {
      cloudFetchError.value = response.error || tr('Failed to fetch {0} IPs', [provider.name])
    }
  } catch (err) {
    cloudFetchError.value = err.message || tr('Failed to fetch IPs')
  } finally {
    cloudFetchLoading.value = false
  }
}

// Copy to clipboard with fallback for HTTP
async function copyToClipboard(text) {
  if (!text) return

  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      // Fallback for HTTP contexts
      const textArea = document.createElement('textarea')
      textArea.value = text
      textArea.style.position = 'fixed'
      textArea.style.left = '-999999px'
      textArea.style.top = '-999999px'
      document.body.appendChild(textArea)
      textArea.focus()
      textArea.select()
      document.execCommand('copy')
      textArea.remove()
    }
  } catch (err) {
    console.error('Failed to copy:', err)
  }
}

// Active output format for the unified result panel (wg / ovpn / list)
const activeFormat = ref('wg')

// Filter ref for the defined networks picker
const networkFilter = ref('')

// Computed: filtered defined networks for the picker
const filteredDefinedNetworks = computed(() => {
  if (!networkFilter.value) return definedNetworks.value
  const f = networkFilter.value.toLowerCase()
  return definedNetworks.value.filter(n =>
    (n.network_name || '').toLowerCase().includes(f) ||
    (n.network_cidr || '').toLowerCase().includes(f)
  )
})

// Add all selected defined networks to excludedIPs and clear selection
function addSelectedToExcluded() {
  const sel = selectedDefinedNetworks.value.slice()
  if (!sel.length) return
  const cur = excludedIPs.value.trim()
  excludedIPs.value = cur ? cur + ', ' + sel.join(', ') : sel.join(', ')
  selectedDefinedNetworks.value = []
}

</script>

<style scoped>
.dx-live{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--ok-fg);border:1px solid rgba(34,197,94,.3);background:rgba(34,197,94,.1);border-radius:9999px;padding:7px 13px}
.dx-live .pdot{width:7px;height:7px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 8px var(--ok-fg);animation:pulse 2.4s infinite}

.pnl{border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden;margin-bottom:18px}
.pnl-h{display:flex;align-items:center;justify-content:space-between;gap:14px;padding:18px 22px;border-bottom:1px solid var(--line)}
.pnl-h .hl{display:flex;align-items:center;gap:11px}
.pnl-h .hi{width:32px;height:32px;border-radius:9px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.pnl-h .hi svg{width:17px;height:17px}
.pnl-h h3{font-size:16px;font-weight:700;letter-spacing:-.01em;margin:0}
.pnl-h .sub{font-size:12px;color:var(--fg-3);margin-top:2px}
.pnl-b{padding:22px}

.calc-grid{display:grid;grid-template-columns:1fr 1fr;gap:18px}
.fl{display:block;font-size:13px;font-weight:600;margin-bottom:8px}
.fl .opt{color:var(--fg-4);font-weight:400}
.ta{width:100%;box-sizing:border-box;font-family:var(--mono);font-size:13px;line-height:1.6;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:12px;padding:14px;outline:none;resize:vertical;min-height:100px;transition:.2s}
.ta:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.ta::placeholder{color:var(--fg-4)}
.fhint{font-family:var(--mono);font-size:11px;color:var(--fg-4);margin-top:9px}
.presetbtn{display:inline-flex;align-items:center;gap:8px;font-family:var(--sans);font-size:13px;font-weight:600;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:8px 14px;cursor:pointer;transition:.18s}
.presetbtn:hover{border-color:var(--line-teal);color:var(--teal)}
.presetbtn svg{width:13px;height:13px}

.defnet{margin-top:18px}
.defnet-h{display:flex;align-items:center;gap:9px;font-size:13px;font-weight:600;color:var(--fg-2);margin-bottom:14px}
.defnet-h svg{width:16px;height:16px;color:var(--teal)}
.chips{display:grid;grid-template-columns:1fr 1fr;gap:9px}
.netchip{display:flex;align-items:center;gap:8px;font-family:var(--mono);font-size:11.5px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:9px;padding:9px 12px;cursor:pointer;transition:.16s;min-width:0}
.netchip:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}
.netchip .nm{color:var(--fg-3);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;flex:1;min-width:0}
.netchip .cidr{color:var(--teal);font-weight:600;flex:none}
.netchip .pl{color:var(--fg-4);flex:none}

.toolcard{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
.toolcard .tch{display:flex;align-items:center;gap:11px;padding:16px 18px;border-bottom:1px solid var(--line)}
.toolcard .tci{width:32px;height:32px;border-radius:9px;display:flex;align-items:center;justify-content:center;flex:none}
.toolcard .tci svg{width:17px;height:17px}
.toolcard .tct b{font-size:14px;font-weight:600;display:block}
.toolcard .tct span{font-family:var(--mono);font-size:10.5px;color:var(--fg-4)}
.toolcard .tcb{padding:18px}
.sel{width:100%;box-sizing:border-box;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:12px 38px 12px 14px;outline:none;cursor:pointer;appearance:none;transition:.2s;background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 24 24' fill='none' stroke='%235C7280' stroke-width='2.5'%3E%3Cpath d='M6 9l6 6 6-6'/%3E%3C/svg%3E");background-repeat:no-repeat;background-position:right 14px center}
.sel:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.bigbtn{display:flex;align-items:center;justify-content:center;gap:9px;width:100%;font-family:var(--sans);font-size:14px;font-weight:600;border-radius:12px;padding:14px;cursor:pointer;transition:.18s;border:0}
.bigbtn.prime{background:var(--teal);color:#04231d;box-shadow:0 10px 24px -10px rgba(0,205,171,.6)}
.bigbtn.prime:hover{background:var(--teal-2);transform:translateY(-1px)}
.bigbtn svg{width:16px;height:16px}

.results{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-top:18px}
.rescard{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
.rescard .rh{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:15px 18px;border-bottom:1px solid var(--line)}
.rescard .rhl{display:flex;align-items:center;gap:11px}
.rescard .rmk{width:30px;height:30px;border-radius:8px;display:flex;align-items:center;justify-content:center;flex:none}
.rescard .rmk svg{width:18px;height:18px}
.rescard .rt b{font-size:14px;font-weight:600;display:block}
.rescard .rt span{font-family:var(--mono);font-size:10.5px;color:var(--fg-4)}
.copybtn{display:inline-flex;align-items:center;gap:6px;font-family:var(--sans);font-size:12px;font-weight:600;color:var(--fg-2);background:transparent;border:1px solid var(--line-2);border-radius:9px;padding:7px 12px;cursor:pointer;transition:.16px}
.copybtn:hover{border-color:var(--line-teal);color:var(--teal)}.copybtn svg{width:13px;height:13px}
.resout{font-family:var(--mono);font-size:12px;line-height:1.7;color:var(--fg-3);padding:16px 18px;min-height:120px;white-space:pre-wrap;word-break:break-word}

details.how{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
details.how summary{display:flex;align-items:center;gap:11px;padding:18px 22px;cursor:pointer;list-style:none;font-size:15px;font-weight:600}
details.how summary::-webkit-details-marker{display:none}
details.how summary .ci{width:18px;height:18px;color:var(--teal)}.details.how summary .ci svg{width:18px;height:18px}
details.how summary .chev{width:18px;height:18px;color:var(--fg-3);margin-left:auto;transition:transform .2s}
details.how[open] summary .chev{transform:rotate(180deg)}
details.how .howb{padding:0 22px 22px;font-size:13.5px;line-height:1.7;color:var(--fg-2);border-top:1px solid var(--line)}

/* MTU discovery */
.mtu-grid{display:grid;grid-template-columns:380px 1fr;gap:18px;align-items:start}
.tgt-sel{margin-bottom:14px}
.toolbar-mini{display:flex;gap:14px;font-family:var(--sans);font-size:12.5px;font-weight:600;margin:14px 0}
.toolbar-mini a{color:var(--teal);cursor:pointer}.toolbar-mini a:hover{text-decoration:underline}
.filt{position:relative;margin-bottom:6px}
.filt svg{position:absolute;left:13px;top:50%;transform:translateY(-50%);width:15px;height:15px;color:var(--fg-4)}
.filt input{width:100%;box-sizing:border-box;font-family:var(--sans);font-size:13.5px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 14px 11px 38px;outline:none}
.filt input:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.tgrp{margin-top:8px}
.tgrp-h{display:flex;align-items:center;gap:10px;font-family:var(--mono);font-size:11px;font-weight:600;color:var(--fg-3);padding:9px 4px;border-bottom:1px solid var(--line);margin-bottom:6px}
.tgrp-h .mtu{margin-left:auto;color:var(--fg-4)}
.titem{display:flex;align-items:center;gap:11px;padding:9px 6px;border-radius:9px;cursor:pointer;transition:.15s}
.titem:hover{background:rgba(0,205,171,.05)}
.titem .cb{width:18px;height:18px;border-radius:5px;border:1.5px solid var(--line-2);flex:none;display:flex;align-items:center;justify-content:center;transition:.15s}
.titem.on .cb{background:var(--teal);border-color:var(--teal)}
.titem .cb svg{width:12px;height:12px;color:#04231d;opacity:0}.titem.on .cb svg{opacity:1}
.titem .dot{width:7px;height:7px;border-radius:50%;background:var(--fg-4);flex:none}
.titem.online .dot{background:var(--ok-fg);box-shadow:0 0 5px var(--ok-fg)}
.titem .nm{font-size:13px;color:var(--fg-2)}

.mtulist{display:flex;flex-direction:column}
.mrow{padding:14px 4px;border-bottom:1px solid var(--line)}
.mrow:last-child{border-bottom:0}
.mrow .m1{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.mrow .iname{font-family:var(--mono);font-size:13.5px;font-weight:700;color:var(--fg)}
.mrow .rolep{font-family:var(--mono);font-size:10px;font-weight:600;padding:2px 8px;border-radius:6px}
.rolep.server{color:#7fd0ff;background:rgba(59,130,246,.12);border:1px solid rgba(59,130,246,.28)}
.rolep.routing{color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal)}
.rolep.overlay_clients{color:#c4a6ff;background:rgba(168,130,255,.12);border:1px solid rgba(168,130,255,.3)}
.rolep.overlay_providers{color:var(--warn-fg);background:rgba(245,158,11,.12);border:1px solid rgba(245,158,11,.3)}
.mrow .enc{font-size:12.5px;color:var(--fg-3)}
.mrow .mtus{margin-left:auto;display:flex;align-items:center;gap:16px;font-family:var(--mono);font-size:12px;color:var(--fg-3)}
.mrow .mtus b{color:var(--fg);font-weight:600}
.mrow .mtus .okp{color:var(--ok-fg);font-weight:600}
.mrow .desc{font-family:var(--mono);font-size:11px;color:var(--fg-4);margin-top:6px;line-height:1.5}
/* MTU budget bar */
.mbudget{display:flex;align-items:center;gap:12px;margin-top:9px}
.mbudget .bar{flex:1;height:9px;border-radius:5px;overflow:hidden;display:flex;background:rgba(255,255,255,.06)}
.mbudget .bar .eff{background:linear-gradient(90deg,var(--teal-deep),var(--teal))}
.mbudget .bar .ov{background:repeating-linear-gradient(45deg,rgba(245,158,11,.5),rgba(245,158,11,.5) 4px,transparent 4px,transparent 8px);border-left:1px solid rgba(245,158,11,.5)}
.mbudget .lab{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);white-space:nowrap;flex:none}
.mbudget .lab b{color:var(--teal);font-weight:600}
.mbudget .lab .ovl{color:var(--warn-fg)}
.mrow.warn{background:rgba(245,158,11,.04)}
.mrow .mtus .warnp{color:var(--warn-fg);font-weight:600}

/* MTU kpi strip */
.mkpis{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:18px}
.mkpi{position:relative;border:1px solid var(--line);border-radius:16px;background:var(--card);padding:18px 20px;overflow:hidden}
.mkpi .top{display:flex;align-items:center;justify-content:space-between}
.mkpi .l{font-family:var(--mono);font-size:10.5px;letter-spacing:.07em;text-transform:uppercase;color:var(--fg-3)}
.mkpi .mk{width:30px;height:30px;border-radius:9px;display:flex;align-items:center;justify-content:center;flex:none}
.mkpi .mk svg{width:16px;height:16px}
.mkpi .v{font-size:30px;font-weight:700;letter-spacing:-.025em;line-height:1;margin:14px 0 4px}
.mkpi .v small{font-size:14px;color:var(--fg-4);font-weight:500}
.mkpi .d{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.mkpi .acc{position:absolute;left:0;right:0;bottom:0;height:3px}
.dbar{display:inline-flex;align-items:center;gap:8px}
.dbar .t{width:46px;height:6px;border-radius:4px;background:rgba(255,255,255,.07);overflow:hidden;display:inline-block}
.dbar .t i{display:block;height:100%;border-radius:4px;background:var(--teal)}
@media(max-width:1100px){.mkpis{grid-template-columns:1fr 1fr}}

/* protocol group headers in config list */
.protohdr{display:flex;align-items:center;gap:10px;padding:14px 4px 10px;margin-top:4px}
.protohdr:first-child{margin-top:0}
.protohdr .pm{width:22px;height:22px;display:flex;flex:none}.protohdr .pm svg{width:22px;height:22px}
.protohdr .pn{font-family:var(--mono);font-size:12px;font-weight:700;letter-spacing:.04em;color:var(--fg-2)}
.protohdr .pcnt{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);background:var(--surface-2);border:1px solid var(--line);border-radius:7px;padding:2px 8px}
.protohdr .ln{flex:1;height:1px;background:var(--line)}
/* sparkline */
.mspark{display:inline-flex;align-items:center;gap:7px;margin-left:14px}
.mspark svg{width:60px;height:18px;display:block}
.mspark .sl{font-family:var(--mono);font-size:9.5px;color:var(--fg-4)}
/* multi-target live test */
.runlist{display:flex;flex-direction:column;gap:10px;margin-bottom:18px}
.runt{border:1px solid var(--line);border-radius:13px;background:var(--surface-2);padding:13px 16px}
.runt .rh3{display:flex;align-items:center;gap:10px;margin-bottom:9px}
.runt .rh3 b{font-size:13.5px;font-weight:600}
.runt .rh3 .stg{margin-left:auto;font-family:var(--mono);font-size:10.5px;font-weight:600;padding:3px 9px;border-radius:7px}
.runt .rh3 .stg.run{color:var(--teal);background:rgba(0,205,171,.12);border:1px solid var(--line-teal)}
.runt .rh3 .stg.ok{color:var(--ok-fg);background:rgba(34,197,94,.12);border:1px solid rgba(34,197,94,.28)}
.runt .rh3 .stg.un{color:var(--danger-fg);background:rgba(238,66,61,.12);border:1px solid rgba(238,66,61,.3)}
.runt .prog{height:6px;border-radius:4px;background:rgba(0,205,171,.12);overflow:hidden}
.runt .prog i{display:block;height:100%;background:var(--teal);border-radius:4px;transition:width .3s}
.runt .rq{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);margin-top:7px}
.applybtn{font-family:var(--sans);font-size:11px;font-weight:600;color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal);border-radius:7px;padding:4px 10px;cursor:pointer;transition:.15s}
.applybtn:hover{background:var(--teal);color:#04231d}

.mtbl{width:100%;border-collapse:collapse;font-size:13px;margin-top:6px}
.mtbl thead th{text-align:left;font-family:var(--mono);font-size:10.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);font-weight:500;padding:11px 14px;border-bottom:1px solid var(--line)}
.mtbl tbody td{padding:13px 14px;border-bottom:1px solid rgba(255,255,255,.05);font-family:var(--mono);font-size:12.5px}
.mtbl .st-un{color:var(--danger-fg);font-weight:600}
.mtbl .st-ok{color:var(--ok-fg);font-weight:600}
.runbox{border:1px solid var(--line);border-radius:14px;background:var(--surface-2);padding:16px 18px;margin-top:16px}
.runbox .rt2{display:flex;align-items:center;justify-content:space-between;margin-bottom:11px}
.runbox .rt2 b{font-size:14px;font-weight:600}
.runbox .un{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--danger-fg);background:rgba(238,66,61,.12);border:1px solid rgba(238,66,61,.3);border-radius:7px;padding:3px 9px}
.runbox .prog{height:6px;border-radius:4px;background:rgba(0,205,171,.15);overflow:hidden}
.runbox .prog i{display:block;height:100%;background:var(--teal);border-radius:4px}
.runbox .q{font-family:var(--mono);font-size:11px;color:var(--fg-4);margin-top:8px}

@media(max-width:1100px){.calc-grid,.results,.mtu-grid{grid-template-columns:1fr}.chips{grid-template-columns:1fr}}

/* ===== subnet calculator v2 ===== */
.sc-head{display:flex;align-items:flex-end;justify-content:space-between;gap:16px;margin-bottom:18px;flex-wrap:wrap}
.sc-head .l h2{font-size:18px;font-weight:700;letter-spacing:-.01em;margin:0}
.sc-head .l p{font-size:13px;color:var(--fg-3);margin:5px 0 0}
.sc-inputs{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-bottom:18px}
.scbox{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
.scbox.base{border-top:3px solid var(--teal)}
.scbox.excl{border-top:3px solid var(--danger-fg)}
.scbox .sbh{display:flex;align-items:center;justify-content:space-between;gap:10px;padding:15px 18px;border-bottom:1px solid var(--line)}
.scbox .sbh .t{display:flex;align-items:center;gap:10px;font-size:14px;font-weight:700}
.scbox .sbh .t .d{width:8px;height:8px;border-radius:50%}
.scbox .sbh .t .d.teal{background:var(--teal);box-shadow:0 0 7px var(--teal)}
.scbox .sbh .t .d.red{background:var(--danger-fg);box-shadow:0 0 7px var(--danger-fg)}
.scbox .sbb{padding:16px 18px}
.scbox textarea{width:100%;box-sizing:border-box;font-family:var(--mono);font-size:13px;line-height:1.65;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:13px;outline:none;resize:vertical;min-height:84px;transition:.2s}
.scbox textarea:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.qchips{display:flex;flex-wrap:wrap;gap:7px;margin-top:11px}
.qchip{font-family:var(--mono);font-size:11px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:8px;padding:5px 10px;cursor:pointer;transition:.15s}
.qchip:hover{border-color:var(--line-teal);color:var(--teal)}
.qchip.add::before{content:"+ ";color:var(--fg-4)}

/* picker */
.picker{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden;margin-bottom:18px}
.pick-h{display:flex;align-items:center;gap:12px;flex-wrap:wrap;padding:15px 18px;border-bottom:1px solid var(--line)}
.pick-h .pt{display:flex;align-items:center;gap:10px;font-size:14px;font-weight:700}
.pick-h .pt svg{width:17px;height:17px;color:var(--teal)}
.pick-h .filt2{flex:1;min-width:200px;position:relative}
.pick-h .filt2 svg{position:absolute;left:12px;top:50%;transform:translateY(-50%);width:14px;height:14px;color:var(--fg-4)}
.pick-h .filt2 input{width:100%;box-sizing:border-box;font-size:13px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:9px;padding:9px 12px 9px 34px;outline:none}
.pick-h .filt2 input:focus{border-color:var(--teal)}
.pick-h .pc{font-family:var(--mono);font-size:12px;color:var(--fg-3)}.pick-h .pc b{color:var(--teal)}
.pick-h .addbtn{font-family:var(--sans);font-size:12.5px;font-weight:600;color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal);border-radius:9px;padding:8px 14px;cursor:pointer;transition:.15s}
.pick-h .addbtn:hover{background:var(--teal);color:#04231d}
.pick-grid{max-height:230px;overflow:auto;padding:12px 18px;display:grid;grid-template-columns:1fr 1fr 1fr;gap:8px}
.nchip{display:flex;align-items:center;gap:9px;font-family:var(--mono);font-size:11.5px;background:var(--surface-2);border:1px solid var(--line);border-radius:9px;padding:9px 11px;cursor:pointer;transition:.14s;min-width:0}
.nchip:hover{border-color:var(--line-teal)}
.nchip.on{border-color:var(--teal);background:rgba(0,205,171,.08)}
.nchip .nd{width:7px;height:7px;border-radius:50%;flex:none}
.nchip .nd.v4{background:var(--teal)}.nchip .nd.v6{background:#c4a6ff}
.nchip .nn{color:var(--fg-3);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;flex:1;min-width:0}
.nchip .nc{color:var(--fg);font-weight:600;flex:none}
.nchip.on .nc{color:var(--teal)}
.nchip .nk{margin-left:auto;width:15px;height:15px;border-radius:4px;border:1.5px solid var(--line-2);flex:none;display:flex;align-items:center;justify-content:center}
.nchip.on .nk{background:var(--teal);border-color:var(--teal)}
.nchip .nk svg{width:10px;height:10px;color:#04231d;opacity:0}.nchip.on .nk svg{opacity:1}

/* action bar */
.sc-action{display:grid;grid-template-columns:1fr auto;gap:18px;align-items:stretch;margin-bottom:18px}
.cloudbox{border:1px solid var(--line);border-radius:16px;background:var(--card);padding:16px 18px;display:flex;align-items:center;gap:14px;flex-wrap:wrap}
.cloudbox .ci2{width:34px;height:34px;border-radius:10px;background:rgba(59,130,246,.12);color:#7fd0ff;display:flex;align-items:center;justify-content:center;flex:none}
.cloudbox .ci2 svg{width:18px;height:18px}
.cloudbox .cl{flex:1;min-width:120px}.cloudbox .cl b{font-size:13.5px;font-weight:600;display:block}.cloudbox .cl span{font-size:11.5px;color:var(--fg-3)}
.cloudbox select{width:auto;min-width:150px;font-size:13px;padding:9px 34px 9px 12px}
.cloudbox .cfb{display:inline-flex;align-items:center;gap:7px;font-family:var(--sans);font-size:12.5px;font-weight:600;color:#7fd0ff;background:rgba(59,130,246,.1);border:1px solid rgba(59,130,246,.28);border-radius:9px;padding:9px 14px;cursor:pointer;transition:.15s}
.cloudbox .cfb:hover{background:rgba(59,130,246,.2)}
.calcbtn{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:4px;min-width:220px;background:var(--teal);color:#04231d;border:0;border-radius:16px;cursor:pointer;font-family:var(--sans);transition:.18s;box-shadow:0 14px 30px -12px rgba(0,205,171,.6);padding:0 28px}
.calcbtn:hover{background:var(--teal-2);transform:translateY(-1px)}
.calcbtn b{font-size:15px;font-weight:700;display:flex;align-items:center;gap:9px}.calcbtn b svg{width:18px;height:18px}
.calcbtn span{font-family:var(--mono);font-size:10.5px;opacity:.7}

@media(max-width:760px){.sc-inputs,.sc-action,.pick-grid{grid-template-columns:1fr}.calcbtn{padding:14px 28px}}

/* results */
.resv2{border:1px solid var(--line-teal);border-radius:18px;background:var(--card);overflow:hidden}
.resv2 .sumbar{display:flex;flex-wrap:wrap;border-bottom:1px solid var(--line)}
.resv2 .sumbar .si{flex:1;padding:16px 20px;border-right:1px solid var(--line)}
.resv2 .sumbar .si:last-child{border-right:0}
.resv2 .sumbar .si .k{font-family:var(--mono);font-size:9.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4)}
.resv2 .sumbar .si .v{font-size:23px;font-weight:700;letter-spacing:-.02em;margin-top:5px}
.resv2 .sumbar .si .v.teal{color:var(--teal)}
.resv2 .rctrl{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:12px;padding:12px 18px;border-bottom:1px solid var(--line)}
.fmt-tabs{display:flex;flex-wrap:wrap;gap:8px}
.fmt-tabs .ft{display:inline-flex;align-items:center;gap:7px;font-family:var(--sans);font-size:13px;font-weight:600;color:var(--fg-3);background:transparent;border:1px solid var(--line-2);border-radius:10px;padding:8px 14px;cursor:pointer;transition:.15s}
.fmt-tabs .ft:hover{border-color:var(--line-teal)}
.fmt-tabs .ft.on{color:var(--teal);background:rgba(0,205,171,.1);border-color:var(--line-teal)}
.fmt-tabs .ft .pm{width:15px;height:15px;display:flex}.fmt-tabs .ft .pm svg{width:15px;height:15px}
.resout2{font-family:var(--mono);font-size:12px;line-height:1.75;color:var(--fg-2);padding:18px;white-space:pre-wrap;word-break:break-all;overflow-wrap:anywhere;background:var(--ink-2)}
.resout2 .cidr{color:var(--teal)}.resout2 .kw{color:#c4a6ff}.resout2 .mask{color:var(--fg-3)}

/* skinned scrollbars */
.pick-grid,.resout2,.mtulist,.npscroll{scrollbar-width:thin;scrollbar-color:var(--line-2) transparent}
.pick-grid::-webkit-scrollbar,.resout2::-webkit-scrollbar,.mtulist::-webkit-scrollbar{width:10px;height:10px}
.pick-grid::-webkit-scrollbar-track,.resout2::-webkit-scrollbar-track,.mtulist::-webkit-scrollbar-track{background:transparent}
.pick-grid::-webkit-scrollbar-thumb,.resout2::-webkit-scrollbar-thumb,.mtulist::-webkit-scrollbar-thumb{background:var(--line-2);border-radius:9px;border:2px solid transparent;background-clip:padding-box}
.pick-grid::-webkit-scrollbar-thumb:hover,.resout2::-webkit-scrollbar-thumb:hover,.mtulist::-webkit-scrollbar-thumb:hover{background:var(--line-teal);background-clip:padding-box}
.pick-grid::-webkit-scrollbar-corner,.resout2::-webkit-scrollbar-corner{background:transparent}
.resout2::-webkit-scrollbar-thumb{background:rgba(0,205,171,.3);background-clip:padding-box}
.resout2::-webkit-scrollbar-thumb:hover{background:rgba(0,205,171,.55);background-clip:padding-box}
</style>
