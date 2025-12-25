<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn/openvpn/clients"
              class="p-2 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg transition-colors"
            >
              <svg class="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-info-600 rounded-lg flex items-center justify-center">
                <UserIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  {{ client?.client_name || 'Loading...' }}
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  OpenVPN Client Details
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span v-if="client && client.is_connected" class="inline-flex items-center gap-x-1.5 rounded-md bg-success-50 dark:bg-success-900/30 px-2.5 py-1 text-xs font-medium text-success-700 dark:text-success-300 ring-1 ring-inset ring-success-600/20">
              <div class="flex-none rounded-full bg-success-500/20 p-1">
                <div class="h-1.5 w-1.5 rounded-full bg-success-500"></div>
              </div>
              Connected
            </span>
            <span v-else-if="client" class="inline-flex items-center gap-x-1.5 rounded-md bg-gray-50 dark:bg-gray-700 px-2.5 py-1 text-xs font-medium text-gray-700 dark:text-gray-300 ring-1 ring-inset ring-gray-600/20">
              <div class="flex-none rounded-full bg-gray-500/20 p-1">
                <div class="h-1.5 w-1.5 rounded-full bg-gray-500"></div>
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

    <div v-if="loadingClient" class="max-w-7xl mx-auto px-6 py-12 text-center">
      <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
      <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">Loading client details...</p>
    </div>

    <div v-else-if="!client" class="max-w-7xl mx-auto px-6 py-12 text-center">
      <p class="text-error-600 dark:text-error-400">Client not found</p>
      <router-link to="/vpn/openvpn/clients" class="mt-4 inline-block text-primary-600">
        Back to Clients
      </router-link>
    </div>

    <div v-else class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Connection Status</p>
              <p class="mt-2 text-lg font-bold" :class="client.is_connected ? 'text-success-600 dark:text-success-400' : 'text-gray-600 dark:text-gray-400'">
                {{ client.is_connected ? 'Connected' : 'Offline' }}
              </p>
            </div>
            <div class="p-2.5" :class="client.is_connected ? 'bg-success-100 dark:bg-success-900/30' : 'bg-gray-100 dark:bg-gray-700'">
              <svg class="h-7 w-7" :class="client.is_connected ? 'text-success-600 dark:text-success-400' : 'text-gray-600 dark:text-gray-400'" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M8.288 15.038a5.25 5.25 0 017.424 0M5.106 11.856c3.807-3.808 9.98-3.808 13.788 0M1.924 8.674c5.565-5.565 14.587-5.565 20.152 0M12.53 18.22l-.53.53-.53-.53a.75.75 0 011.06 0z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Certificate Status</p>
              <p class="mt-2 text-lg font-bold" :class="client.certificate_revoked ? 'text-error-600 dark:text-error-400' : 'text-success-600 dark:text-success-400'">
                {{ client.certificate_revoked ? 'Revoked' : 'Valid' }}
              </p>
            </div>
            <div class="p-2.5" :class="client.certificate_revoked ? 'bg-error-100 dark:bg-error-900/30' : 'bg-success-100 dark:bg-success-900/30'">
              <svg class="h-7 w-7" :class="client.certificate_revoked ? 'text-error-600 dark:text-error-400' : 'text-success-600 dark:text-success-400'" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Data Received</p>
              <p class="mt-2 text-lg font-bold text-gray-900 dark:text-white">{{ formatBytes(client.bytes_received) }}</p>
            </div>
            <div class="p-2.5 bg-info-100 dark:bg-info-900/30">
              <svg class="h-7 w-7 text-info-600 dark:text-info-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5M16.5 12L12 16.5m0 0L7.5 12m4.5 4.5V3" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Data Sent</p>
              <p class="mt-2 text-lg font-bold text-gray-900 dark:text-white">{{ formatBytes(client.bytes_sent) }}</p>
            </div>
            <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30">
              <svg class="h-7 w-7 text-secondary-600 dark:text-secondary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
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
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
            <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
              <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Client Information</h2>
            </div>
            <div class="p-6">
              <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2">
                <div>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Client Name</dt>
                  <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ client.client_name }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Client Type</dt>
                  <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ client.client_type }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Assigned IP</dt>
                  <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-gray-300">{{ client.assigned_ip || '-' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Virtual Address</dt>
                  <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-gray-300">{{ client.virtual_address || '-' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Real Address</dt>
                  <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-gray-300">{{ client.real_address || '-' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Connected Since</dt>
                  <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ client.connected_since ? formatDate(client.connected_since) : '-' }}</dd>
                </div>
              </dl>
            </div>
          </div>

          <!-- Certificate Information -->
          <div class="mt-6 bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
            <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
              <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Certificate Information</h2>
            </div>
            <div class="p-6">
              <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2">
                <div>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Common Name</dt>
                  <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-gray-300">{{ client.certificate_cn }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Serial Number</dt>
                  <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-gray-300">{{ client.certificate_serial || '-' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Fingerprint</dt>
                  <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-gray-300 break-all">{{ client.certificate_fingerprint || '-' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Expires At</dt>
                  <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ client.certificate_expires_at ? formatDate(client.certificate_expires_at) : '-' }}</dd>
                </div>
                <div class="sm:col-span-2">
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Status</dt>
                  <dd class="mt-1">
                    <span v-if="client.certificate_revoked" class="inline-flex items-center rounded-md bg-error-50 dark:bg-error-900/30 px-2 py-1 text-xs font-medium text-error-700 dark:text-error-300 ring-1 ring-inset ring-error-600/20">
                      Revoked
                    </span>
                    <span v-else class="inline-flex items-center rounded-md bg-success-50 dark:bg-success-900/30 px-2 py-1 text-xs font-medium text-success-700 dark:text-success-300 ring-1 ring-inset ring-success-600/20">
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
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
            <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
              <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Quick Actions</h2>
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
                @click="showQRCode = true"
                class="w-full inline-flex items-center justify-center gap-x-2 rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white hover:bg-info-500"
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
          <div class="mt-6 bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
            <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
              <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Traffic Statistics</h2>
            </div>
            <div class="p-6 space-y-4">
              <div>
                <div class="flex items-center justify-between text-sm mb-1">
                  <span class="text-gray-500 dark:text-gray-400">Bytes Received</span>
                  <span class="font-medium text-gray-900 dark:text-white">{{ formatBytes(client.bytes_received) }}</span>
                </div>
                <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                  <div class="bg-info-600 h-2 rounded-full" :style="{ width: getTrafficPercentage(client.bytes_received) + '%' }"></div>
                </div>
              </div>
              <div>
                <div class="flex items-center justify-between text-sm mb-1">
                  <span class="text-gray-500 dark:text-gray-400">Bytes Sent</span>
                  <span class="font-medium text-gray-900 dark:text-white">{{ formatBytes(client.bytes_sent) }}</span>
                </div>
                <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                  <div class="bg-secondary-600 h-2 rounded-full" :style="{ width: getTrafficPercentage(client.bytes_sent) + '%' }"></div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- QR Code Modal -->
    <div v-if="showQRCode" class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center z-50 p-4">
      <div class="bg-white dark:bg-gray-800 rounded-lg max-w-lg w-full mx-4">
        <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">Client Configuration QR Code</h3>
            <button @click="closeQRCode" class="text-gray-400 hover:text-gray-500">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
        </div>

        <div class="p-6">
          <!-- QR Code Display -->
          <div v-if="qrCodeDataUrl" class="flex flex-col items-center space-y-4">
            <div class="bg-white p-4 rounded-lg">
              <img :src="qrCodeDataUrl" alt="QR Code" class="w-64 h-64" />
            </div>
            <p class="text-sm text-gray-600 dark:text-gray-400 text-center">
              Scan this QR code with your mobile device to import the VPN configuration
            </p>
            <p class="text-xs text-gray-500 dark:text-gray-400 text-center">
              Client: {{ client?.client_name }}
            </p>
          </div>

          <!-- Loading State -->
          <div v-else-if="generatingQR" class="flex flex-col items-center space-y-4 py-8">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="text-sm text-gray-500 dark:text-gray-400">Generating QR code...</p>
          </div>

          <!-- Error State -->
          <div v-else-if="qrError" class="flex flex-col items-center space-y-4 py-8">
            <div class="rounded-full bg-error-100 dark:bg-error-900/30 p-3">
              <svg class="h-6 w-6 text-error-600 dark:text-error-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126zM12 15.75h.007v.008H12v-.008z" />
              </svg>
            </div>
            <p class="text-sm text-error-600 dark:text-error-400">{{ qrError }}</p>
          </div>

          <!-- Actions -->
          <div class="flex justify-end space-x-3 mt-6 pt-4 border-t border-gray-200 dark:border-gray-700">
            <button
              @click="downloadQRCode"
              :disabled="!qrCodeDataUrl"
              class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Download PNG
            </button>
            <button
              @click="closeQRCode"
              class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-500"
            >
              Close
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { UserIcon, ArrowDownTrayIcon, XMarkIcon, ArrowPathIcon, QrCodeIcon } from '@heroicons/vue/24/outline'
import {
  getOpenVPNClient,
  downloadOpenVPNClientConfig,
  disconnectOpenVPNClient,
  regenerateOpenVPNClientCert,
  revokeOpenVPNClientCert
} from '@/services/openvpnApi'
import { formatBytes } from '@/types/openvpn'
import QRCode from 'qrcode'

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

    if (response.status === 'success' && response.data) {
      client.value = response.data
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
    const blob = await downloadOpenVPNClientConfig(clientId)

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
  } finally {
    loading.value = false
  }
}

const disconnectClient = async () => {
  if (!confirm('Are you sure you want to disconnect this client?')) return

  try {
    loading.value = true
    await disconnectOpenVPNClient(clientId)
    await loadClient()
  } catch (error) {
    console.error('Failed to disconnect client:', error)
  } finally {
    loading.value = false
  }
}

const regenerateCert = async () => {
  if (!confirm('Are you sure you want to regenerate the certificate? This will invalidate the old certificate.')) return

  try {
    loading.value = true
    await regenerateOpenVPNClientCert(clientId)
    await loadClient()
  } catch (error) {
    console.error('Failed to regenerate certificate:', error)
  } finally {
    loading.value = false
  }
}

const revokeCert = async () => {
  if (!confirm('Are you sure you want to revoke this certificate? This action cannot be undone.')) return

  try {
    loading.value = true
    await revokeOpenVPNClientCert(clientId)
    await loadClient()
  } catch (error) {
    console.error('Failed to revoke certificate:', error)
  } finally {
    loading.value = false
  }
}

const generateQRCode = async () => {
  try {
    generatingQR.value = true
    qrError.value = null
    showQRCode.value = true

    // Download the .ovpn config as text
    const blob = await downloadOpenVPNClientConfig(clientId)
    const configText = await blob.text()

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
    qrError.value = error.message || 'Failed to generate QR code'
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
  return new Date(dateString).toLocaleString()
}

const getTrafficPercentage = (bytes) => {
  const maxBytes = Math.max(client.value.bytes_received, client.value.bytes_sent)
  return maxBytes > 0 ? (bytes / maxBytes) * 100 : 0
}

onMounted(() => {
  loadClient()
})
</script>
