<template>
  <PortalShell crumb="My Devices">
    <span class="pk">[ My Devices ]</span>
    <h1 class="ph1">My Devices</h1>
    <p class="ph1-sub">{{ subtitle }}</p>

    <div style="margin-top:24px">
      <!-- loading -->
      <div v-if="loading" class="pempty">
        <span>Loading your devices…</span>
      </div>

      <!-- could not be loaded -->
      <div v-else-if="loadError && devices.length === 0" class="pempty">
        <b>Your devices could not be loaded</b>
        <span>{{ loadError }}</span>
        <button class="pbtn pbtn-ghost" style="margin-top:12px" @click="loadDevices">Try again</button>
      </div>

      <!-- empty -->
      <div v-else-if="devices.length === 0" class="pempty">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><rect x="7" y="2.5" width="10" height="19" rx="2.4"/><path d="M11 18h2"/></svg>
        <b>No devices assigned to your account</b>
        <span>Contact your administrator to get access.</span>
      </div>

      <!-- devices -->
      <div v-else>
        <div v-for="device in devices" :key="device.id + device.type" class="pdev">
          <span class="dmk"><ProtocolLogo :protocol="device.type" size="md" /></span>
          <div class="dm">
            <div class="dn">
              <b>{{ device.name || 'Unnamed Device' }}</b>
              <span class="st" :class="{ off: !device.is_connected }"></span>
            </div>
            <div class="meta">
              {{ protocolName(device) }} ·
              {{ device.interface }} @ {{ device.agent }}
            </div>
            <div v-if="deviceAddress(device)" class="ip">{{ deviceAddress(device) }}</div>
          </div>
          <div class="da">
            <button class="dl" title="Download config" @click="openConfigModal(device)">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 4v12M7 11l5 5 5-5M5 20h14"/></svg>
            </button>
            <button class="del" title="Remove device" @click="confirmDelete(device)">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M5 7h14M9 7V5h6v2M7 7l1 13h8l1-13"/></svg>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Delete Confirmation -->
    <TransitionRoot as="template" :show="showDeleteConfirm">
      <Dialog as="div" class="relative z-50" @close="showDeleteConfirm = false">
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
              <DialogPanel class="dlg dlg--sm">
                <div class="dlg-head">
                  <span class="gi"><TrashIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> CONFIRM REMOVE <span class="br">]</span></span>
                    <DialogTitle as="h3">Remove Device</DialogTitle>
                    <p class="sub">
                      Are you sure you want to remove
                      <b>{{ deleteTarget?.name || 'this device' }}</b>?
                      This will disconnect the device from the VPN.
                    </p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showDeleteConfirm = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div v-if="deleteError" class="dlg-body">
                  <div class="pnote err">{{ deleteError }}</div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="showDeleteConfirm = false">Cancel</button>
                    <button type="button" class="btn btn-danger" :disabled="deleting" @click="deleteDevice">
                      {{ deleting ? 'Removing…' : 'Remove' }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Config Download Modal -->
    <TransitionRoot as="template" :show="showConfigModal">
      <Dialog as="div" class="relative z-50" @close="closeConfigModal">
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
              <DialogPanel class="dlg dlg--lg">
                <div class="dlg-head">
                  <span class="gi"><ArrowDownTrayIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> DEVICE CONFIG <span class="br">]</span></span>
                    <DialogTitle as="h3">Download Configuration</DialogTitle>
                    <p class="sub">{{ configDevice?.name || 'Unnamed Device' }}</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeConfigModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <!-- Loading -->
                  <div v-if="configLoading" class="flex items-center justify-center py-12">
                    <div class="animate-spin rounded-full h-12 w-12 border-b-2" style="border-color:var(--teal)"></div>
                  </div>

                  <!-- Error -->
                  <div v-else-if="configError" class="flex items-start gap-2" style="background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.3);border-radius:12px;padding:14px 16px">
                    <ExclamationTriangleIcon aria-hidden="true" style="width:18px;height:18px;flex:none;margin-top:1px;color:var(--danger-fg)" />
                    <span style="font-size:13.5px;color:var(--danger-fg)">{{ configError }}</span>
                  </div>

                  <!-- IPSec: a profile per platform -->
                  <template v-else-if="configDevice?.type === 'ipsec'">
                    <p style="margin:0;font-size:13.5px;line-height:1.5;color:var(--fg-2)">
                      Choose the profile for your device. On iPhone, iPad and Mac open the file and install it in the
                      settings. On Android open it with the strongSwan app.
                    </p>
                    <div class="flex flex-wrap gap-3" style="margin-top:16px">
                      <button type="button" class="btn btn-primary" :disabled="!!profileLoading" @click="downloadIPSecProfile('ios')">
                        <ArrowDownTrayIcon aria-hidden="true" />
                        {{ profileLoading === 'ios' ? 'Downloading…' : 'iPhone, iPad, Mac' }}
                      </button>
                      <button type="button" class="btn btn-primary" :disabled="!!profileLoading" @click="downloadIPSecProfile('android')">
                        <ArrowDownTrayIcon aria-hidden="true" />
                        {{ profileLoading === 'android' ? 'Downloading…' : 'Android' }}
                      </button>
                    </div>
                  </template>

                  <!-- Content -->
                  <template v-else>
                    <div class="grid grid-cols-1 gap-4" :class="{ 'sm:grid-cols-2': hasQR }">
                      <div>
                        <h4 class="sec-t">Configuration Preview</h4>
                        <div style="margin-top:8px;max-height:16rem;overflow:auto;white-space:pre;font-family:var(--mono);font-size:12px;line-height:1.5;background:var(--surface-2);border:1px solid var(--line);border-radius:11px;padding:14px">{{ configText }}</div>
                      </div>
                      <div v-if="hasQR">
                        <h4 class="sec-t">QR Code (Mobile Import)</h4>
                        <div class="rounded-xl flex items-center justify-center h-64" style="margin-top:8px;background:#fff">
                          <canvas v-show="!qrError" ref="qrCanvas" class="max-w-full max-h-full"></canvas>
                          <p v-if="qrError" class="text-center px-4" style="color:#333;font-size:13px">{{ qrError }}</p>
                        </div>
                      </div>
                    </div>

                    <div class="flex items-start gap-2" style="margin-top:16px;background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:12px 14px">
                      <InformationCircleIcon aria-hidden="true" style="width:17px;height:17px;flex:none;margin-top:1px;color:var(--teal)" />
                      <span style="font-size:13px;line-height:1.45;color:var(--fg-2)">{{ appHint }}</span>
                    </div>
                  </template>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="closeConfigModal">Close</button>
                    <button
                      v-if="configText && !configLoading && !configError"
                      type="button"
                      class="btn btn-ghost"
                      @click="copyConfig"
                    >
                      <ClipboardDocumentIcon aria-hidden="true" />
                      {{ copied ? 'Copied!' : 'Copy' }}
                    </button>
                    <button
                      v-if="configText && !configLoading && !configError"
                      type="button"
                      class="btn btn-primary"
                      @click="downloadConfigFile"
                    >
                      <ArrowDownTrayIcon aria-hidden="true" />
                      Download
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </PortalShell>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, nextTick, onMounted, onUnmounted } from 'vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import {
  TrashIcon,
  XMarkIcon,
  ArrowDownTrayIcon,
  ClipboardDocumentIcon,
  InformationCircleIcon,
  ExclamationTriangleIcon,
} from '@heroicons/vue/24/outline'
import QRCode from 'qrcode'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import PortalShell from '@/components/layout/PortalShell.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'

const loading = ref(true)
const devices = ref([])
const showDeleteConfirm = ref(false)
const deleteTarget = ref(null)
const deleting = ref(false)
const deleteError = ref('')
const loadError = ref('')

const showConfigModal = ref(false)
const configDevice = ref(null)
const configText = ref('')
const configLoading = ref(false)
const configError = ref('')
const qrCanvas = ref(null)
const qrError = ref('')
const copied = ref(false)
const profileLoading = ref('')

const PROTOCOLS = { wireguard: tr('WireGuard'), openvpn: tr('OpenVPN'), ipsec: tr('IPSec') }
const protocolName = (d) => (d.obfuscation_enabled ? 'AmneziaWG' : PROTOCOLS[d.type] || d.type)
const deviceAddress = (d) => d.address || d.allowed_ips
const hasQR = computed(() => configDevice.value?.type === 'wireguard')
const appHint = computed(() => {
  if (configDevice.value?.type === 'openvpn') return tr('Download the .ovpn file and import it into OpenVPN Connect or another OpenVPN client.')
  if (configDevice.value?.obfuscation_enabled) return tr('Scan with the AmneziaWG mobile app to import instantly, or download the .conf for desktop. The plain WireGuard app cannot connect to this server.')
  return tr('Scan with the WireGuard mobile app to import instantly, or download the .conf for desktop.')
})

const subtitle = computed(() => {
  const n = devices.value.length
  if (loading.value) return tr('Loading…')
  if (n === 0) return tr('No devices yet.')
  return tr('{0} device{1} · download a config or remove a device you no longer use.', [n, n === 1 ? '' : 's'])
})

// The refresh in the background keeps the last list when it fails.
async function loadDevices() {
  try {
    const data = await apiRequest('/api/v1/self/devices')
    devices.value = data.devices || []
    loadError.value = ''
  } catch (e) {
    loadError.value = apiErrorText(e)
  } finally { loading.value = false }
}

function confirmDelete(device) {
  deleteTarget.value = device
  deleteError.value = ''
  showDeleteConfirm.value = true
}

async function openConfigModal(device) {
  configDevice.value = device
  configText.value = ''
  configError.value = ''
  qrError.value = ''
  copied.value = false
  showConfigModal.value = true
  if (device.type === 'ipsec') return
  configLoading.value = true
  try {
    const data = await apiRequest(`/api/v1/self/devices/${device.id}/config?type=${device.type}`)
    configText.value = data.config || ''
    if (!configText.value) {
      configError.value = tr('No configuration available for this device.')
    }
  } catch (e) {
    console.error('Failed to load config:', e)
    configError.value = apiErrorText(e)
  } finally {
    configLoading.value = false
    if (configText.value && hasQR.value) {
      await nextTick()
      await renderDeviceQR()
    }
  }
}

function closeConfigModal() {
  showConfigModal.value = false
  configDevice.value = null
  configText.value = ''
  configError.value = ''
  qrError.value = ''
  copied.value = false
}

async function renderDeviceQR() {
  const cfg = configText.value
  if (!cfg) return
  await nextTick()
  if (!qrCanvas.value) { await nextTick() }
  if (!qrCanvas.value) return
  const isLong = cfg.length > 400
  const render = (ec) => QRCode.toCanvas(qrCanvas.value, cfg, { width: isLong ? 280 : 220, margin: 2, errorCorrectionLevel: ec, color: { dark: '#000000', light: '#FFFFFF' } })
  try { qrError.value = ''; await render(isLong ? 'M' : 'L') }
  catch (e) { try { await render('L') } catch (e2) { qrError.value = tr('Config too large for a QR code ({0} bytes) — use the download below.', [cfg.length]) } }
}

function saveFile(blob, extension) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${configDevice.value?.name || 'privycs'}.${extension}`
  a.click()
  URL.revokeObjectURL(url)
}

function downloadConfigFile() {
  if (!configText.value) return
  saveFile(new Blob([configText.value], { type: 'text/plain' }), configDevice.value?.type === 'openvpn' ? 'ovpn' : 'conf')
}

async function downloadIPSecProfile(format) {
  profileLoading.value = format
  try {
    const blob = await apiRequest(`/api/v1/connect/my-configs/ipsec-${configDevice.value.id}?format=${format}`, { responseType: 'blob' })
    saveFile(blob, format === 'android' ? 'sswan' : 'mobileconfig')
  } catch (e) {
    configError.value = apiErrorText(e)
  } finally { profileLoading.value = '' }
}

function copyConfig() {
  if (!configText.value) return
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(configText.value)
      .then(() => { copied.value = true; setTimeout(() => { copied.value = false }, 1800) })
      .catch(() => {})
  } else {
    const textArea = document.createElement('textarea')
    textArea.value = configText.value
    textArea.style.position = 'fixed'
    textArea.style.left = '-999999px'
    document.body.appendChild(textArea)
    textArea.select()
    try {
      document.execCommand('copy')
      copied.value = true
      setTimeout(() => { copied.value = false }, 1800)
    } catch (e) {
      console.error('Copy failed:', e)
    }
    document.body.removeChild(textArea)
  }
}

async function deleteDevice() {
  if (!deleteTarget.value) return
  deleting.value = true
  deleteError.value = ''
  try {
    await apiRequest(`/api/v1/self/devices/${deleteTarget.value.id}?type=${deleteTarget.value.type}`, { method: 'DELETE' })
    devices.value = devices.value.filter(d => !(d.id === deleteTarget.value.id && d.type === deleteTarget.value.type))
    showDeleteConfirm.value = false
  } catch (e) {
    deleteError.value = apiErrorText(e)
  } finally { deleting.value = false }
}

// Auto-refresh so a device's connect/disconnect state stays live in the portal.
const DEVICES_REFRESH_INTERVAL = 30000
let devicesRefreshId = null

onMounted(() => {
  loadDevices()
  devicesRefreshId = setInterval(loadDevices, DEVICES_REFRESH_INTERVAL)
})

onUnmounted(() => {
  if (devicesRefreshId) {
    clearInterval(devicesRefreshId)
    devicesRefreshId = null
  }
})
</script>
