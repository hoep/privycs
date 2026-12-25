<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn/openvpn/clients"
              class="p-2 hover:bg-surface-tertiary rounded-lg transition-colors"
            >
              <svg class="h-5 w-5 text-text-tertiary" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <UserIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <span class="ekg">// OPENVPN · CLIENT</span>
              <h1 class="text-2xl font-semibold text-text">
                  {{ client?.client_name || 'Loading...' }}
                </h1>
                <p class="text-sm text-text-secondary">
                  OpenVPN Client Details
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span v-if="client && client.is_connected" class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-50 dark:bg-primary-900/30 px-2.5 py-1 text-xs font-medium text-success-700 dark:text-success-300 ring-1 ring-inset ring-success-600/20">
              <div class="flex-none rounded-full bg-success-500/20 p-1">
                <div class="h-1.5 w-1.5 rounded-full bg-success-500"></div>
              </div>
              Connected
            </span>
            <span v-else-if="client" class="inline-flex items-center gap-x-1.5 rounded-md bg-surface-secondary px-2.5 py-1 text-xs font-medium text-text ring-1 ring-inset ring-border">
              <div class="flex-none rounded-full bg-text-tertiary/20 p-1">
                <div class="h-1.5 w-1.5 rounded-full bg-text-tertiary"></div>
              </div>
              Offline
            </span>

            <!-- Action Buttons -->
            <div v-if="client" class="flex items-center space-x-2">
              <button
                @click="downloadConfig"
                :disabled="loading"
                class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-500 disabled:opacity-50"
              >
                <ArrowDownTrayIcon class="h-4 w-4" />
                Download Config
              </button>
              <button
                v-if="client.is_connected"
                @click="disconnectClient"
                :disabled="loading"
                class="inline-flex items-center gap-x-1.5 rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white hover:bg-error-500 disabled:opacity-50"
              >
                <XMarkIcon class="h-4 w-4" />
                Disconnect
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="loadingClient" class="py-12 text-center">
      <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
      <p class="mt-4 text-sm text-text-secondary">Loading client details...</p>
    </div>

    <div v-else-if="!client" class="py-12 text-center">
      <p class="text-primary-600 dark:text-primary-400">Client not found</p>
      <router-link to="/vpn/openvpn/clients" class="mt-4 inline-block text-primary-600">
        Back to Clients
      </router-link>
    </div>

    <div v-else class="py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-text-secondary">Connection Status</p>
              <p class="mt-2 text-lg font-bold" :class="client.is_connected ? 'text-primary-600 dark:text-primary-400' : 'text-text-secondary'">
                {{ client.is_connected ? 'Connected' : 'Offline' }}
              </p>
            </div>
            <div class="p-2.5" :class="client.is_connected ? 'bg-primary-100 dark:bg-primary-900/30' : 'bg-surface-tertiary'">
              <svg class="h-7 w-7" :class="client.is_connected ? 'text-primary-600 dark:text-primary-400' : 'text-text-secondary'" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M8.288 15.038a5.25 5.25 0 017.424 0M5.106 11.856c3.807-3.808 9.98-3.808 13.788 0M1.924 8.674c5.565-5.565 14.587-5.565 20.152 0M12.53 18.22l-.53.53-.53-.53a.75.75 0 011.06 0z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-text-secondary">Certificate Status</p>
              <p class="mt-2 text-lg font-bold" :class="client.certificate_revoked ? 'text-primary-600 dark:text-primary-400' : 'text-primary-600 dark:text-primary-400'">
                {{ client.certificate_revoked ? 'Revoked' : 'Valid' }}
              </p>
            </div>
            <div class="p-2.5" :class="client.certificate_revoked ? 'bg-primary-100 dark:bg-primary-900/30' : 'bg-primary-100 dark:bg-primary-900/30'">
              <svg class="h-7 w-7" :class="client.certificate_revoked ? 'text-primary-600 dark:text-primary-400' : 'text-primary-600 dark:text-primary-400'" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-text-secondary">Data Received</p>
              <p class="mt-2 text-lg font-bold text-text">{{ formatBytes(client.bytes_received) }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30">
              <svg class="h-7 w-7 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5M16.5 12L12 16.5m0 0L7.5 12m4.5 4.5V3" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-text-secondary">Data Sent</p>
              <p class="mt-2 text-lg font-bold text-text">{{ formatBytes(client.bytes_sent) }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30">
              <svg class="h-7 w-7 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5m-13.5-9L12 3m0 0l4.5 4.5M12 3v13.5" />
              </svg>
            </div>
          </div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Client Information -->
        <div class="lg:col-span-2">
          <div class="bg-surface rounded-xl shadow-sm border border-border">
            <div class="px-6 py-4 border-b border-border">
              <h2 class="text-lg font-semibold text-text">Client Information</h2>
            </div>
            <div class="p-6">
              <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2">
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Client Name</dt>
                  <dd class="mt-1 text-sm text-text">{{ client.client_name }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Client Type</dt>
                  <dd class="mt-1 text-sm text-text">{{ client.client_type }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Assigned IP</dt>
                  <dd class="mt-1 text-sm font-mono text-text">{{ client.assigned_ip || '-' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Virtual Address</dt>
                  <dd class="mt-1 text-sm font-mono text-text">{{ client.virtual_address || '-' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Real Address</dt>
                  <dd class="mt-1 text-sm font-mono text-text">{{ client.real_address || '-' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Connected Since</dt>
                  <dd class="mt-1 text-sm text-text">{{ client.connected_since ? formatDate(client.connected_since) : '-' }}</dd>
                </div>
              </dl>
            </div>
          </div>

          <!-- Certificate Information -->
          <div class="mt-6 bg-surface rounded-xl shadow-sm border border-border">
            <div class="px-6 py-4 border-b border-border">
              <h2 class="text-lg font-semibold text-text">Certificate Information</h2>
            </div>
            <div class="p-6">
              <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2">
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Common Name</dt>
                  <dd class="mt-1 text-sm font-mono text-text">{{ client.certificate_cn }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Serial Number</dt>
                  <dd class="mt-1 text-sm font-mono text-text">{{ client.certificate_serial || '-' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Fingerprint</dt>
                  <dd class="mt-1 text-sm font-mono text-text break-all">{{ client.certificate_fingerprint || '-' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Expires At</dt>
                  <dd class="mt-1 text-sm text-text">{{ client.certificate_expires_at ? formatDate(client.certificate_expires_at) : '-' }}</dd>
                </div>
                <div class="sm:col-span-2">
                  <dt class="text-sm font-medium text-text-secondary">Status</dt>
                  <dd class="mt-1">
                    <span v-if="client.certificate_revoked" class="inline-flex items-center rounded-md bg-error-50 dark:bg-error-900/30 px-2 py-1 text-xs font-medium text-primary-700 dark:text-primary-300 ring-1 ring-inset ring-error-600/20">
                      Revoked
                    </span>
                    <span v-else class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-2 py-1 text-xs font-medium text-success-700 dark:text-success-300 ring-1 ring-inset ring-success-600/20">
                      Valid
                    </span>
                  </dd>
                </div>
              </dl>
            </div>
          </div>
        </div>

        <!-- QR Code & Actions -->
        <div>
          <div class="bg-surface rounded-xl shadow-sm border border-border">
            <div class="px-6 py-4 border-b border-border">
              <h2 class="text-lg font-semibold text-text">Quick Actions</h2>
            </div>
            <div class="p-6 space-y-3">
              <button
                @click="downloadConfig"
                :disabled="loading"
                class="w-full inline-flex items-center justify-center gap-x-2 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-500 disabled:opacity-50"
              >
                <ArrowDownTrayIcon class="h-5 w-5" />
                Download .ovpn Config
              </button>

              <button
                @click="generateQRCode"
                class="w-full inline-flex items-center justify-center gap-x-2 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-700"
              >
                <QrCodeIcon class="h-5 w-5" />
                Show QR Code
              </button>

              <button
                v-if="client.is_connected"
                @click="disconnectClient"
                :disabled="loading"
                class="w-full inline-flex items-center justify-center gap-x-2 rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white hover:bg-error-500 disabled:opacity-50"
              >
                <XMarkIcon class="h-5 w-5" />
                Disconnect Client
              </button>

              <button
                v-if="!client.certificate_revoked"
                @click="regenerateCert"
                :disabled="loading"
                class="w-full inline-flex items-center justify-center gap-x-2 rounded-md bg-warning-600 px-3 py-2 text-sm font-semibold text-white hover:bg-warning-500 disabled:opacity-50"
              >
                <ArrowPathIcon class="h-5 w-5" />
                Regenerate Certificate
              </button>

              <button
                v-if="!client.certificate_revoked"
                @click="revokeCert"
                :disabled="loading"
                class="w-full inline-flex items-center justify-center gap-x-2 rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white hover:bg-error-500 disabled:opacity-50"
              >
                <XMarkIcon class="h-5 w-5" />
                Revoke Certificate
              </button>
            </div>
          </div>

          <!-- Traffic Stats -->
          <div class="mt-6 bg-surface rounded-xl shadow-sm border border-border">
            <div class="px-6 py-4 border-b border-border">
              <h2 class="text-lg font-semibold text-text">Traffic Statistics</h2>
            </div>
            <div class="p-6 space-y-4">
              <div>
                <div class="flex items-center justify-between text-sm mb-1">
                  <span class="text-text-secondary">Bytes Received</span>
                  <span class="font-medium text-text">{{ formatBytes(client.bytes_received) }}</span>
                </div>
                <div class="w-full bg-surface-tertiary rounded-full h-2">
                  <div class="bg-primary-600 h-2 rounded-full" :style="{ width: getTrafficPercentage(client.bytes_received) + '%' }"></div>
                </div>
              </div>
              <div>
                <div class="flex items-center justify-between text-sm mb-1">
                  <span class="text-text-secondary">Bytes Sent</span>
                  <span class="font-medium text-text">{{ formatBytes(client.bytes_sent) }}</span>
                </div>
                <div class="w-full bg-surface-tertiary rounded-full h-2">
                  <div class="bg-primary-600 h-2 rounded-full" :style="{ width: getTrafficPercentage(client.bytes_sent) + '%' }"></div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- QR Code Modal -->
    <TransitionRoot as="template" :show="showQRCode">
      <Dialog as="div" class="relative z-50" @close="closeQRCode">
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
                  <span class="gi">
                    <QrCodeIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> OPENVPN &middot; CLIENT <span class="br">]</span></span>
                    <DialogTitle as="h3">Client Configuration QR Code</DialogTitle>
                    <p class="sub">{{ client?.client_name }}</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeQRCode">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <!-- QR Code Display -->
                  <div v-if="qrCodeDataUrl" class="flex flex-col items-center space-y-4">
                    <div class="bg-white p-4 rounded-lg">
                      <img :src="qrCodeDataUrl" alt="QR Code" class="w-64 h-64" />
                    </div>
                    <p class="text-sm text-text-secondary text-center">
                      Scan this QR code with your mobile device to import the VPN configuration
                    </p>
                    <p class="text-xs text-text-secondary text-center">
                      Client: {{ client?.client_name }}
                    </p>
                  </div>

                  <!-- Loading State -->
                  <div v-else-if="generatingQR" class="flex flex-col items-center space-y-4 py-8">
                    <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
                    <p class="text-sm text-text-secondary">Generating QR code...</p>
                  </div>

                  <!-- Error State -->
                  <div v-else-if="qrError" class="flex flex-col items-center space-y-4 py-8">
                    <div class="rounded-full bg-primary-100 dark:bg-primary-900/30 p-3">
                      <svg class="h-6 w-6 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126zM12 15.75h.007v.008H12v-.008z" />
                      </svg>
                    </div>
                    <p class="text-sm text-primary-600 dark:text-primary-400">{{ qrError }}</p>
                  </div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button
                      type="button"
                      class="btn btn-ghost"
                      :class="!qrCodeDataUrl ? 'btn-disabled' : ''"
                      :disabled="!qrCodeDataUrl"
                      @click="downloadQRCode"
                    >
                      Download PNG
                    </button>
                    <button type="button" class="btn btn-primary" @click="closeQRCode">
                      Close
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { UserIcon, ArrowDownTrayIcon, XMarkIcon, ArrowPathIcon, QrCodeIcon } from '@heroicons/vue/24/outline'
import {
  getOpenVPNClient,
  downloadOpenVPNClientConfig,
  disconnectOpenVPNClient,
  regenerateOpenVPNClientCert,
  revokeOpenVPNClientCert
} from '@/services/openvpnApi'
import { formatBytes } from '@/types/openvpn'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import QRCode from 'qrcode'

const { showConfirm } = useDialog()
const { showToast } = useToast()

const route = useRoute()
const clientId = route.params.id

const loadingClient = ref(true)
const loading = ref(false)
const client = ref(null)
const showQRCode = ref(false)
const qrCodeDataUrl = ref(null)
const generatingQR = ref(false)
const qrError = ref(null)

const loadClient = async () => {
  try {
    loadingClient.value = true
    const response = await getOpenVPNClient(clientId)

    // The API answers with the client itself; an older envelope put it under
    // data. Expecting only the envelope left every client "not found".
    const data = response?.status === 'success' ? response.data : response
    if (data && data.id) {
      client.value = data
    }
  } catch (error) {
    console.error('Failed to load OpenVPN client:', error)
  } finally {
    loadingClient.value = false
  }
}

const downloadConfig = async () => {
  try {
    loading.value = true
    const blob = new Blob([await downloadOpenVPNClientConfig(clientId)], { type: 'application/x-openvpn-profile' })

    // Create download link
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${client.value.client_name}.ovpn`
    document.body.appendChild(a)
    a.click()
    window.URL.revokeObjectURL(url)
    document.body.removeChild(a)
  } catch (error) {
    console.error('Failed to download config:', error)
    // Say why, e.g. that the site has no public address yet.
    showToast(tr('Failed to download config: {0}', [(error.message || tr('Unknown error'))]), 'error')
  } finally {
    loading.value = false
  }
}

const disconnectClient = async () => {
  const confirmed = await showConfirm({
    title: tr('Disconnect Client'),
    message: tr('Are you sure you want to disconnect this client?'),
    confirmText: tr('Disconnect'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    loading.value = true
    await disconnectOpenVPNClient(clientId)
    await loadClient()
  } catch (error) {
    console.error('Failed to disconnect client:', error)
    showToast(tr('Failed to disconnect client: {0}', [(error.message || tr('Unknown error'))]), 'error')
  } finally {
    loading.value = false
  }
}

const regenerateCert = async () => {
  const confirmed = await showConfirm({
    title: tr('Regenerate Certificate'),
    message: tr('Are you sure you want to regenerate the certificate? This will invalidate the old certificate.'),
    confirmText: tr('Regenerate'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    loading.value = true
    const updated = await regenerateOpenVPNClientCert(clientId)
    if (updated?.warning) showToast(updated.warning, 'warning', 15000)
    await loadClient()
  } catch (error) {
    console.error('Failed to regenerate certificate:', error)
    showToast(tr('Failed to regenerate certificate: {0}', [(error.message || tr('Unknown error'))]), 'error')
  } finally {
    loading.value = false
  }
}

const revokeCert = async () => {
  const confirmed = await showConfirm({
    title: tr('Revoke Certificate'),
    message: tr('Are you sure you want to revoke this certificate? This action cannot be undone.'),
    confirmText: tr('Revoke'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    loading.value = true
    await revokeOpenVPNClientCert(clientId)
    await loadClient()
  } catch (error) {
    console.error('Failed to revoke certificate:', error)
    showToast(tr('Failed to revoke certificate: {0}', [(error.message || tr('Unknown error'))]), 'error')
  } finally {
    loading.value = false
  }
}

const generateQRCode = async () => {
  try {
    generatingQR.value = true
    qrError.value = null
    showQRCode.value = true

    const configText = await downloadOpenVPNClientConfig(clientId)

    // Generate QR code from config text
    qrCodeDataUrl.value = await QRCode.toDataURL(configText, {
      width: 400,
      margin: 2,
      color: {
        dark: '#000000',
        light: '#FFFFFF'
      }
    })
  } catch (error) {
    console.error('Failed to generate QR code:', error)
    qrError.value = error.message || tr('Failed to generate QR code')
  } finally {
    generatingQR.value = false
  }
}

const closeQRCode = () => {
  showQRCode.value = false
  qrCodeDataUrl.value = null
  qrError.value = null
}

const downloadQRCode = () => {
  if (!qrCodeDataUrl.value) return

  const a = document.createElement('a')
  a.href = qrCodeDataUrl.value
  a.download = `${client.value.client_name}_qr.png`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
}

const formatDate = (dateString) => {
  if (!dateString) return '-'
  return showDateTime(dateString)
}

const getTrafficPercentage = (bytes) => {
  const maxBytes = Math.max(client.value.bytes_received, client.value.bytes_sent)
  return maxBytes > 0 ? (bytes / maxBytes) * 100 : 0
}

onMounted(() => {
  loadClient()
})
</script>
