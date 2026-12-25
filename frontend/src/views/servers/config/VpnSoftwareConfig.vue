<template>
  <div>
    <!-- Section header -->
    <div class="sec-head">
      <h2>VPN Software</h2>
      <p>Install and manage VPN software packages on this agent</p>
    </div>

    <!-- Panel -->
    <div class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
            <rect x="4" y="4" width="16" height="16" rx="2" />
            <path d="M8 4v16" />
          </svg>
        </span>
        <div class="pt">
          <b>VPN Software</b>
          <span>Install and manage VPN software packages</span>
        </div>
        <div class="ph-act">
          <button class="btn btn-primary btn-sm" @click="refreshStatus" :disabled="loading">
            <ArrowPathIcon :class="['h-4 w-4', loading ? 'animate-spin' : '']" />
            Refresh Status
          </button>
        </div>
      </div>

      <div class="pnl-b">
        <!-- Loading State -->
        <div v-if="loading && !softwareStatus" class="py-10 text-center">
          <ArrowPathIcon class="h-7 w-7 mx-auto text-teal animate-spin" />
          <p class="mt-3" style="font-size: 13px; color: var(--fg-3)">Checking installed software...</p>
        </div>

        <!-- VPN software cards -->
        <div v-else class="vsoft">
          <!-- WireGuard -->
          <div class="vcard">
            <div class="vcard-h">
              <span class="vi" style="background: rgba(136, 23, 26, 0.12)">
                <ProtocolLogo protocol="wireguard" size="lg" style="width: 26px; height: 26px" />
              </span>
              <div>
                <b>WireGuard</b>
                <span>Modern VPN Protocol</span>
              </div>
            </div>
            <div class="vcard-b">
              <div class="vver">Version</div>
              <div class="vverv">{{ formatVersion(softwareStatus?.wireguard?.version, 'wireguard') || '—' }}</div>

              <div class="vrow">
                <div class="flex items-center justify-between">
                  <span>Kernel Module</span>
                  <StatusPill :active="softwareStatus?.wireguard?.kernel_module" activeText="Loaded" inactiveText="Not loaded" />
                </div>
              </div>
              <div class="vrow">
                <div class="flex items-center justify-between">
                  <span>Tools</span>
                  <StatusPill :active="softwareStatus?.wireguard?.tools" />
                </div>
              </div>

              <!-- Install Options or Service Controls -->
              <div class="vstat">
                <template v-if="!softwareStatus?.wireguard?.installed">
                  <div class="lbl">Install Options</div>
                  <div class="space-y-3 mb-4">
                    <AppSwitch
                      v-model="installOptions.wireguard.kernelModule"
                      size="md"
                      label="Include kernel module"
                      :disabled="softwareStatus?.is_container"
                    />
                    <p v-if="softwareStatus?.is_container" class="-mt-1" style="font-size: 11.5px; color: var(--fg-4); line-height: 1.4">
                      Container detected &mdash; the kernel module is provided by the host and cannot be installed here. Userspace tools only.
                    </p>
                    <AppSwitch
                      v-model="installOptions.wireguard.tools"
                      size="md"
                      label="Include tools (wg, wg-quick)"
                    />
                  </div>
                  <button
                    class="btn btn-primary btn-sm w-full"
                    style="justify-content: center"
                    @click="installSoftware('wireguard')"
                    :disabled="installing.wireguard"
                  >
                    <ArrowDownTrayIcon v-if="!installing.wireguard" class="h-4 w-4" />
                    <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
                    {{ installing.wireguard ? 'Installing...' : 'Install WireGuard' }}
                  </button>
                </template>
                <template v-else>
                  <div class="lbl">Service Status</div>
                  <div class="flex items-center justify-between mb-2">
                    <StatusBadge :status="softwareStatus?.wireguard?.service_running ? 'running' : 'stopped'" />
                  </div>
                  <p style="font-size: 11.5px; color: var(--fg-4); line-height: 1.4">WireGuard uses per-interface services (wg-quick@interface)</p>
                </template>

                <!-- Manual kernel-module install commands: shown only when module is missing and installable -->
                <div
                  v-if="!softwareStatus?.wireguard?.kernel_module && !softwareStatus?.is_container"
                  class="mt-4 pt-4"
                  style="border-top: 1px solid var(--line)"
                >
                  <p class="mb-3" style="font-size: 11.5px; color: var(--fg-3)">
                    The kernel module is not loaded. Install it on this host:
                  </p>
                  <button
                    type="button"
                    class="btn btn-primary btn-sm w-full mb-3"
                    style="justify-content: center"
                    @click="installSoftware('wireguard')"
                    :disabled="installing.wireguard"
                  >
                    <ArrowDownTrayIcon v-if="!installing.wireguard" class="h-4 w-4" />
                    <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
                    {{ installing.wireguard ? 'Installing…' : 'Install kernel module' }}
                  </button>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1.5 rounded"
                    style="font-size: 11.5px; font-weight: 600; color: var(--teal)"
                    @click="showWgCmds = !showWgCmds"
                    :aria-expanded="showWgCmds"
                    aria-controls="wg-manual-cmds"
                  >
                    <ChevronDownIcon
                      :class="['h-3.5 w-3.5 transition-transform duration-200', showWgCmds ? 'rotate-180' : '']"
                    />
                    {{ showWgCmds ? 'Hide manual install commands' : 'Show manual install commands' }}
                  </button>

                  <div v-if="showWgCmds" id="wg-manual-cmds" class="mt-3">
                    <p class="mb-2" style="font-size: 11.5px; color: var(--fg-3)">
                      Run on the host as root, then reload this page.
                    </p>
                    <div class="relative">
                      <pre
                        class="overflow-x-auto whitespace-pre p-3 pr-12 leading-relaxed"
                        style="font-family: var(--mono); font-size: 11.5px; color: var(--fg); background: var(--surface-2); border: 1px solid var(--line); border-radius: 9px"
                      >{{ kernelInstallCmds.wireguard }}</pre>
                      <button
                        type="button"
                        class="absolute top-2 right-2 p-1.5 rounded"
                        style="background: var(--surface-2); border: 1px solid var(--line); color: var(--fg-3)"
                        @click="copyCommands('wireguard')"
                        aria-label="Copy WireGuard install commands"
                        title="Copy to clipboard"
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- AmneziaWG -->
          <div class="vcard featured">
            <div class="vcard-h">
              <span class="vi" style="background: rgba(99, 102, 241, 0.12)">
                <ProtocolLogo protocol="amneziawg" size="lg" style="width: 26px; height: 26px" />
              </span>
              <div>
                <b>AmneziaWG</b>
                <span>DPI-resistant WireGuard fork</span>
              </div>
            </div>
            <div class="vcard-b">
              <div class="vver">Version</div>
              <div class="vverv">{{ formatVersion(softwareStatus?.amneziawg?.version, 'amneziawg') || '—' }}</div>

              <div class="vrow">
                <div class="flex items-center justify-between">
                  <span>Kernel Module</span>
                  <StatusPill :active="softwareStatus?.amneziawg?.kernel_module" activeText="Loaded" inactiveText="Not loaded" />
                </div>
              </div>
              <div class="vrow">
                <div class="flex items-center justify-between">
                  <span>Tools</span>
                  <StatusPill :active="softwareStatus?.amneziawg?.tools" />
                </div>
              </div>

              <!-- Install Options or Service Controls -->
              <div class="vstat">
                <template v-if="!softwareStatus?.amneziawg?.installed">
                  <div class="lbl">Install Options</div>
                  <div class="space-y-3 mb-4">
                    <AppSwitch
                      v-model="installOptions.amneziawg.kernelModule"
                      size="md"
                      label="Include kernel module (DKMS)"
                      :disabled="softwareStatus?.is_container"
                    />
                    <p v-if="softwareStatus?.is_container" class="-mt-1" style="font-size: 11.5px; color: var(--fg-4); line-height: 1.4">
                      Container detected &mdash; the kernel module is provided by the host and cannot be installed here. Userspace tools only.
                    </p>
                    <AppSwitch
                      v-model="installOptions.amneziawg.tools"
                      size="md"
                      label="Include tools (awg, awg-quick)"
                    />
                  </div>
                  <button
                    class="btn btn-primary btn-sm w-full"
                    style="justify-content: center"
                    @click="installSoftware('amneziawg')"
                    :disabled="installing.amneziawg"
                  >
                    <ArrowDownTrayIcon v-if="!installing.amneziawg" class="h-4 w-4" />
                    <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
                    {{ installing.amneziawg ? 'Installing...' : 'Install AmneziaWG' }}
                  </button>
                </template>
                <template v-else>
                  <div class="lbl">Service Status</div>
                  <div class="flex items-center justify-between mb-2">
                    <StatusBadge :status="softwareStatus?.amneziawg?.service_running ? 'running' : 'stopped'" />
                  </div>
                  <p style="font-size: 11.5px; color: var(--fg-4); line-height: 1.4">AmneziaWG uses per-interface services (awg-quick@interface)</p>
                </template>

                <!-- Manual kernel-module install commands: shown only when module is missing and installable -->
                <div
                  v-if="!softwareStatus?.amneziawg?.kernel_module && !softwareStatus?.is_container"
                  class="mt-4 pt-4"
                  style="border-top: 1px solid var(--line)"
                >
                  <p class="mb-3" style="font-size: 11.5px; color: var(--fg-3)">
                    The kernel module is not loaded. Install it on this host (DKMS build):
                  </p>
                  <button
                    type="button"
                    class="btn btn-primary btn-sm w-full mb-3"
                    style="justify-content: center"
                    @click="installSoftware('amneziawg')"
                    :disabled="installing.amneziawg"
                  >
                    <ArrowDownTrayIcon v-if="!installing.amneziawg" class="h-4 w-4" />
                    <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
                    {{ installing.amneziawg ? 'Installing…' : 'Install kernel module' }}
                  </button>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1.5 rounded"
                    style="font-size: 11.5px; font-weight: 600; color: var(--teal)"
                    @click="showAwgCmds = !showAwgCmds"
                    :aria-expanded="showAwgCmds"
                    aria-controls="awg-manual-cmds"
                  >
                    <ChevronDownIcon
                      :class="['h-3.5 w-3.5 transition-transform duration-200', showAwgCmds ? 'rotate-180' : '']"
                    />
                    {{ showAwgCmds ? 'Hide manual install commands' : 'Show manual install commands' }}
                  </button>

                  <div v-if="showAwgCmds" id="awg-manual-cmds" class="mt-3">
                    <p class="mb-2" style="font-size: 11.5px; color: var(--fg-3)">
                      Run on the host as root, then reload this page.
                    </p>
                    <div class="relative">
                      <pre
                        class="overflow-x-auto whitespace-pre p-3 pr-12 leading-relaxed"
                        style="font-family: var(--mono); font-size: 11.5px; color: var(--fg); background: var(--surface-2); border: 1px solid var(--line); border-radius: 9px"
                      >{{ kernelInstallCmds.amneziawg }}</pre>
                      <button
                        type="button"
                        class="absolute top-2 right-2 p-1.5 rounded"
                        style="background: var(--surface-2); border: 1px solid var(--line); color: var(--fg-3)"
                        @click="copyCommands('amneziawg')"
                        aria-label="Copy AmneziaWG install commands"
                        title="Copy to clipboard"
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- OpenVPN -->
          <div class="vcard">
            <div class="vcard-h">
              <span class="vi" style="background: rgba(234, 126, 32, 0.12)">
                <ProtocolLogo protocol="openvpn" size="lg" style="width: 26px; height: 26px" />
              </span>
              <div>
                <b>OpenVPN</b>
                <span>SSL/TLS VPN</span>
              </div>
            </div>
            <div class="vcard-b">
              <div class="vver">Version</div>
              <div class="vverv">{{ formatVersion(softwareStatus?.openvpn?.version, 'openvpn') || '—' }}</div>

              <div class="vrow">
                <div class="flex items-center justify-between">
                  <span>OpenVPN Server</span>
                  <StatusPill :active="softwareStatus?.openvpn?.server" />
                </div>
              </div>
              <div class="vrow">
                <div class="flex items-center justify-between">
                  <span>Easy-RSA</span>
                  <StatusPill :active="softwareStatus?.openvpn?.easyrsa" />
                </div>
              </div>

              <!-- Install Options or Service Controls -->
              <div class="vstat">
                <template v-if="!softwareStatus?.openvpn?.installed">
                  <div class="lbl">Install Options</div>
                  <div class="space-y-3 mb-4">
                    <AppSwitch v-model="installOptions.openvpn.server" size="md" label="OpenVPN server" />
                    <AppSwitch v-model="installOptions.openvpn.easyrsa" size="md" label="Easy-RSA (certificate tools)" />
                  </div>
                  <button
                    class="btn btn-primary btn-sm w-full"
                    style="justify-content: center"
                    @click="installSoftware('openvpn')"
                    :disabled="installing.openvpn"
                  >
                    <ArrowDownTrayIcon v-if="!installing.openvpn" class="h-4 w-4" />
                    <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
                    {{ installing.openvpn ? 'Installing...' : 'Install OpenVPN' }}
                  </button>
                </template>
                <template v-else>
                  <div class="lbl">Service Status</div>
                  <div class="flex items-center justify-between mb-3">
                    <StatusBadge :status="softwareStatus?.openvpn?.service_running ? 'running' : 'stopped'" />
                  </div>
                  <button
                    v-if="!softwareStatus?.openvpn?.service_enabled"
                    class="btn btn-sm w-full"
                    style="justify-content: center; background: var(--ok-fg); color: #04231d"
                    @click="enableService('openvpn')"
                    :disabled="enabling.openvpn"
                  >
                    Enable
                  </button>
                  <button
                    v-else
                    class="btn btn-sm w-full"
                    style="justify-content: center; background: var(--warn-fg); color: #04231d"
                    @click="disableService('openvpn')"
                    :disabled="enabling.openvpn"
                  >
                    Disable
                  </button>
                </template>
              </div>
            </div>
          </div>

          <!-- strongSwan (IPSec/IKEv2) -->
          <div class="vcard">
            <div class="vcard-h">
              <span class="vi" style="background: rgba(51, 103, 145, 0.14)">
                <ProtocolLogo protocol="strongswan" size="lg" style="width: 26px; height: 26px" />
              </span>
              <div>
                <b>strongSwan</b>
                <span>IPSec / IKEv2</span>
              </div>
            </div>
            <div class="vcard-b">
              <div class="vver">Version</div>
              <div class="vverv">{{ formatVersion(softwareStatus?.strongswan?.version, 'strongswan') || '—' }}</div>

              <div class="vrow">
                <div class="flex items-center justify-between">
                  <span>strongSwan Core</span>
                  <StatusPill :active="softwareStatus?.strongswan?.core" />
                </div>
              </div>
              <div class="vrow">
                <div class="flex items-center justify-between">
                  <span>swanctl</span>
                  <StatusPill :active="softwareStatus?.strongswan?.swanctl" />
                </div>
              </div>
              <div class="vrow">
                <div class="flex items-center justify-between">
                  <span>charon-systemd</span>
                  <StatusPill :active="softwareStatus?.strongswan?.charon" />
                </div>
              </div>

              <!-- Install Options or Service Controls -->
              <div class="vstat">
                <template v-if="!softwareStatus?.strongswan?.installed">
                  <div class="lbl">Install Options</div>
                  <div class="space-y-3 mb-4">
                    <AppSwitch v-model="installOptions.strongswan.core" size="md" label="strongSwan core" />
                    <AppSwitch v-model="installOptions.strongswan.swanctl" size="md" label="swanctl (modern CLI)" />
                    <AppSwitch v-model="installOptions.strongswan.charon" size="md" label="charon-systemd (daemon)" />
                  </div>
                  <button
                    class="btn btn-primary btn-sm w-full"
                    style="justify-content: center"
                    @click="installSoftware('strongswan')"
                    :disabled="installing.strongswan"
                  >
                    <ArrowDownTrayIcon v-if="!installing.strongswan" class="h-4 w-4" />
                    <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
                    {{ installing.strongswan ? 'Installing...' : 'Install strongSwan' }}
                  </button>
                </template>
                <template v-else>
                  <div class="lbl">Service Status</div>
                  <div class="flex items-center justify-between mb-3">
                    <StatusBadge :status="softwareStatus?.strongswan?.service_running ? 'running' : 'stopped'" />
                  </div>
                  <button
                    v-if="!softwareStatus?.strongswan?.service_enabled"
                    class="btn btn-sm w-full"
                    style="justify-content: center; background: var(--ok-fg); color: #04231d"
                    @click="enableService('strongswan')"
                    :disabled="enabling.strongswan"
                  >
                    Enable
                  </button>
                  <button
                    v-else
                    class="btn btn-sm w-full"
                    style="justify-content: center; background: var(--warn-fg); color: #04231d"
                    @click="disableService('strongswan')"
                    :disabled="enabling.strongswan"
                  >
                    Disable
                  </button>
                </template>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Installation Terminal Output -->
    <div v-if="terminalOutput" class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
            <rect x="3" y="4" width="18" height="16" rx="2" />
            <path d="M7 9l3 3-3 3M13 15h4" />
          </svg>
        </span>
        <div class="pt">
          <b>Installation Output</b>
          <span>Live output from the package installer</span>
        </div>
        <div class="ph-act">
          <button class="btn btn-ghost btn-sm" @click="terminalOutput = ''">
            <XMarkIcon class="h-4 w-4" />
            Close
          </button>
        </div>
      </div>
      <div class="pnl-b">
        <pre
          class="overflow-y-auto whitespace-pre-wrap p-4"
          style="max-height: 20rem; font-family: var(--mono); font-size: 12.5px; color: var(--ok-fg); background: var(--surface-2); border: 1px solid var(--line); border-radius: 9px"
        >{{ terminalOutput }}</pre>
      </div>
    </div>

    <!-- Error Display -->
    <div v-if="error" class="note amber" style="margin-top: 14px">
      <span class="ni">
        <ExclamationCircleIcon class="h-5 w-5" />
      </span>
      <div class="nb">
        <b>Error.</b> {{ error }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr, wordTitle } from '@/i18n'
import { ref, onMounted, h } from 'vue'
import {
  ArrowPathIcon,
  ArrowDownTrayIcon,
  XMarkIcon,
  ExclamationCircleIcon,
  ChevronDownIcon,
  ClipboardDocumentIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'

// Status Badge Component — agent-config-kit pill styling (render function, see
// StatusPill below for why not a string template).
const badgeLabels = { installed: tr('Installed'), not_installed: tr('Not Installed'), running: tr('Running'), stopped: tr('Stopped') }
const StatusBadge = {
  props: ['status'],
  setup(props) {
    return () => {
      const status = props.status || ''
      const tone = (status === 'installed' || status === 'running')
        ? { color: 'var(--ok-fg)', background: 'rgba(34,197,94,.12)', borderColor: 'rgba(34,197,94,.3)' }
        : status === 'stopped'
          ? { color: 'var(--warn-fg)', background: 'rgba(245,158,11,.12)', borderColor: 'rgba(245,158,11,.3)' }
          : { color: 'var(--fg-4)', background: 'var(--surface-2)' }
      const label = badgeLabels[status] || (wordTitle(status))
      return h('span', {
        class: 'inline-flex items-center gap-1.5 whitespace-nowrap',
        style: [{
          fontFamily: 'var(--mono)',
          fontSize: '10.5px',
          fontWeight: 600,
          letterSpacing: '.04em',
          textTransform: 'uppercase',
          padding: '4px 9px',
          borderRadius: '999px',
          border: '1px solid var(--line)'
        }, tone]
      }, label)
    }
  }
}

// Status Pill Component for component status — agent-config-kit pill styling.
// A render function, not a string `template`: the production build of Vue has
// no template compiler, so a string template rendered nothing and every
// status on this page was blank (unit tests use the full build and passed).
const pillBase = {
  fontFamily: 'var(--mono)',
  fontSize: '10.5px',
  fontWeight: 600,
  padding: '3px 8px',
  borderRadius: '6px',
  border: '1px solid var(--line)'
}
const StatusPill = {
  props: {
    active: Boolean,
    activeText: { type: String, default: tr('Installed') },
    inactiveText: { type: String, default: tr('Not installed') }
  },
  setup(props) {
    return () => h('span', {
      class: 'inline-flex items-center',
      style: [
        pillBase,
        props.active
          ? { color: 'var(--ok-fg)', background: 'rgba(34,197,94,.12)', borderColor: 'rgba(34,197,94,.3)' }
          : { color: 'var(--fg-4)', background: 'var(--surface-2)' }
      ]
    }, props.active ? props.activeText : props.inactiveText)
  }
}

const props = defineProps({
  serverId: {
    type: String,
    required: true
  }
})

const { showToast } = useToast()

// ── Manual kernel-module install commands ──────────────────────────────────
const kernelInstallCmds = {
  wireguard: `# WireGuard is in-kernel on modern kernels; otherwise install the package:
sudo modprobe wireguard 2>/dev/null || {
  sudo apt-get update
  sudo apt-get install -y wireguard wireguard-tools
  sudo modprobe wireguard
}`,
  amneziawg: `# 1) Build prerequisites + kernel headers (proxmox-headers for -pve kernels, else linux-headers)
sudo apt-get update
sudo apt-get install -y build-essential dkms dwarves gnupg2 ca-certificates curl
[[ "$(uname -r)" == *-pve ]] && sudo apt-get install -y "proxmox-headers-$(uname -r)" || sudo apt-get install -y "linux-headers-$(uname -r)"
# 2) Amnezia PPA (signed keyring, key id 57290828)
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL "https://keyserver.ubuntu.com/pks/lookup?op=get&search=0x57290828" | sudo gpg --dearmor --yes -o /etc/apt/keyrings/amnezia.gpg
echo "deb [signed-by=/etc/apt/keyrings/amnezia.gpg] https://ppa.launchpadcontent.net/amnezia/ppa/ubuntu jammy main" | sudo tee /etc/apt/sources.list.d/amnezia.list
sudo apt-get update
# 3) Install AmneziaWG (DKMS builds the module against your kernel)
sudo apt-get install -y amneziawg-dkms amneziawg-tools
echo amneziawg | sudo tee /etc/modules-load.d/amneziawg.conf
sudo modprobe amneziawg`
}

// Toggle visibility for each card's manual-install section
const showWgCmds = ref(false)
const showAwgCmds = ref(false)

// Clipboard helper — supports HTTP (no isSecureContext) via execCommand fallback
const copyCommands = async (protocol) => {
  const text = kernelInstallCmds[protocol]
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      const textarea = document.createElement('textarea')
      textarea.value = text
      textarea.style.position = 'fixed'
      textarea.style.left = '-9999px'
      document.body.appendChild(textarea)
      textarea.select()
      document.execCommand('copy')
      document.body.removeChild(textarea)
    }
    showToast(tr('Copied to clipboard'), 'success')
  } catch {
    showToast(tr('Failed to copy to clipboard'), 'error')
  }
}
// ── end manual kernel-module install commands ──────────────────────────────

const loading = ref(false)
const error = ref('')
const terminalOutput = ref('')
const softwareStatus = ref(null)

const installing = ref({
  wireguard: false,
  amneziawg: false,
  openvpn: false,
  strongswan: false
})

const enabling = ref({
  wireguard: false,
  amneziawg: false,
  openvpn: false,
  strongswan: false
})

const installOptions = ref({
  wireguard: {
    kernelModule: true,
    tools: true
  },
  amneziawg: {
    kernelModule: true,
    tools: true
  },
  openvpn: {
    server: true,
    easyrsa: true
  },
  strongswan: {
    core: true,
    swanctl: true,
    charon: true
  }
})

// Format version string for better display
const formatVersion = (version, type) => {
  if (!version) return ''

  if (type === 'wireguard') {
    const match = version.match(/v[\d.]+/)
    return match ? match[0] : version.split(' ')[0]
  }

  if (type === 'amneziawg') {
    // awg --version output is similar to wg --version: "wireguard-tools v1.0.20210914 - https://..."
    // with a small AmneziaWG-specific prefix in some builds.
    const match = version.match(/v[\d.]+/)
    return match ? match[0] : version.split(' ')[0]
  }

  if (type === 'openvpn') {
    const match = version.match(/OpenVPN\s+([\d._a-zA-Z]+)/)
    return match ? match[1] : version.split(' ')[0]
  }

  if (type === 'strongswan') {
    const match = version.match(/U([\d.]+)/)
    return match ? `U${match[1]}` : version.split('\n')[0].split(' ').pop()
  }

  return version
}

const refreshStatus = async () => {
  loading.value = true
  error.value = ''

  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/vpn-software/status`, {
      method: 'GET'
    })
    softwareStatus.value = response
    // Containers (LXC/docker) share the host kernel — never offer to
    // install the kernel module there; force userspace-only defaults.
    if (response?.is_container) {
      installOptions.value.wireguard.kernelModule = false
      installOptions.value.amneziawg.kernelModule = false
    }
  } catch (err) {
    error.value = err.message || tr('Failed to get software status')
    console.error('Failed to get VPN software status:', err)
  } finally {
    loading.value = false
  }
}

const installSoftware = async (software) => {
  installing.value[software] = true
  error.value = ''
  terminalOutput.value = tr("Installing {0}...\n", [software])

  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/vpn-software/install`, {
      method: 'POST',
      data: {
        software: software,
        options: installOptions.value[software]
      }
    })

    // The agent's reply is {success, result: {output, message}, error}.
    const out = response.result?.output ?? response.output
    if (out) {
      terminalOutput.value += out
    }
    if (!response.success && response.error) {
      terminalOutput.value += `\n${response.error}\n`
    }

    if (response.success) {
      showToast(tr('{0} installed successfully', [software]), 'success')
      await refreshStatus()
    } else {
      error.value = response.error || tr('Failed to install {0}', [software])
    }
  } catch (err) {
    error.value = err.message || tr('Failed to install {0}', [software])
    console.error(`Failed to install ${software}:`, err)
  } finally {
    installing.value[software] = false
  }
}

const enableService = async (software) => {
  enabling.value[software] = true
  error.value = ''

  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/vpn-software/enable`, {
      method: 'POST',
      data: { software: software }
    })

    if (response.success) {
      showToast(tr('{0} service enabled', [software]), 'success')
      await refreshStatus()
    } else {
      error.value = response.error || tr('Failed to enable {0}', [software])
    }
  } catch (err) {
    error.value = err.message || tr('Failed to enable {0}', [software])
  } finally {
    enabling.value[software] = false
  }
}

const disableService = async (software) => {
  enabling.value[software] = true
  error.value = ''

  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/vpn-software/disable`, {
      method: 'POST',
      data: { software: software }
    })

    if (response.success) {
      showToast(tr('{0} service disabled', [software]), 'success')
      await refreshStatus()
    } else {
      error.value = response.error || tr('Failed to disable {0}', [software])
    }
  } catch (err) {
    error.value = err.message || tr('Failed to disable {0}', [software])
  } finally {
    enabling.value[software] = false
  }
}

onMounted(() => {
  refreshStatus()
})
</script>
