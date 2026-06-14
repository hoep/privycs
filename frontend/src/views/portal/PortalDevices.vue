<template>
  <div>
    <PortalSidebar />
    <div class="max-w-5xl mx-auto px-6 py-8">
        <h1 class="text-2xl font-bold text-text mb-6">My Devices</h1>

        <div v-if="loading" class="flex justify-center py-12">
          <div class="animate-spin w-8 h-8 border-2 border-primary-600 border-t-transparent rounded-full" />
        </div>

        <div v-else-if="devices.length === 0" class="text-center py-12 bg-surface border border-border rounded-xl">
          <DevicePhoneMobileIcon class="w-12 h-12 mx-auto text-text-tertiary mb-3" />
          <p class="text-text-secondary">No devices assigned to your account</p>
          <p class="text-sm text-text-tertiary mt-1">Contact your administrator to get access</p>
        </div>

        <div v-else class="space-y-3">
          <div v-for="device in devices" :key="device.id + device.type"
            class="bg-surface border border-border rounded-xl p-5 flex items-center justify-between">
            <div class="flex items-center gap-4">
              <div class="w-3 h-3 rounded-full flex-shrink-0"
                :class="device.is_connected ? 'bg-success-500' : 'bg-border-secondary'" />
              <div>
                <p class="font-semibold text-text">{{ device.name || 'Unnamed Device' }}</p>
                <p class="text-sm text-text-tertiary">
                  {{ device.type === 'wireguard' ? 'WireGuard' : 'IPSec' }}
                  <span class="mx-1">|</span>
                  {{ device.interface }} @ {{ device.agent }}
                </p>
                <p v-if="device.allowed_ips" class="text-xs text-text-tertiary mt-0.5 font-mono">
                  {{ device.allowed_ips }}
                </p>
              </div>
            </div>
            <div class="flex items-center gap-2">
              <button v-if="device.type === 'wireguard'" @click="downloadConfig(device)"
                class="p-2 text-primary-600 hover:bg-[rgba(0,205,171,0.08)] hover:bg-[rgba(0,205,171,0.12)] rounded-lg transition-colors"
                title="Download config">
                <ArrowDownTrayIcon class="w-5 h-5" />
              </button>
              <AppTooltip text="Remove device">
              <button @click="confirmDelete(device)"
                class="p-2 text-error-500 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-lg transition-colors"
               >
                <TrashIcon class="w-5 h-5" />
              </button>
              </AppTooltip>
            </div>
          </div>
        </div>

        <!-- Delete Confirmation -->
        <TransitionRoot :show="showDeleteConfirm" as="template">
          <Dialog @close="showDeleteConfirm = false" class="relative z-50">
            <div class="fixed inset-0 bg-overlay" />
            <div class="fixed inset-0 flex items-center justify-center p-4">
              <DialogPanel class="w-full max-w-md bg-surface rounded-xl border border-border shadow-xl p-6">
                <DialogTitle class="text-lg font-semibold text-text">Remove Device</DialogTitle>
                <p class="text-sm text-text-secondary mt-2">
                  Are you sure you want to remove <span class="font-medium text-text">{{ deleteTarget?.name }}</span>?
                  This will disconnect the device from the VPN.
                </p>
                <div class="flex justify-end gap-3 mt-6">
                  <button @click="showDeleteConfirm = false"
                    class="px-4 py-2 text-sm font-medium text-text-secondary border border-border rounded-lg hover:bg-surface-hover">
                    Cancel
                  </button>
                  <button @click="deleteDevice" :disabled="deleting"
                    class="px-4 py-2 text-sm font-medium text-white bg-error-600 hover:bg-error-700 rounded-lg">
                    {{ deleting ? 'Removing...' : 'Remove' }}
                  </button>
                </div>
              </DialogPanel>
            </div>
          </Dialog>
        </TransitionRoot>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { DevicePhoneMobileIcon, TrashIcon, ArrowDownTrayIcon } from '@heroicons/vue/24/outline'
import { TransitionRoot, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { apiRequest } from '@/config/api'
import PortalSidebar from '@/components/layout/PortalSidebar.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const loading = ref(true)
const devices = ref([])
const showDeleteConfirm = ref(false)
const deleteTarget = ref(null)
const deleting = ref(false)

async function loadDevices() {
  loading.value = true
  try {
    const data = await apiRequest('/api/v1/self/devices')
    devices.value = data.devices || []
  } catch { devices.value = [] }
  finally { loading.value = false }
}

function confirmDelete(device) {
  deleteTarget.value = device
  showDeleteConfirm.value = true
}

async function downloadConfig(device) {
  try {
    const data = await apiRequest(`/api/v1/self/devices/${device.id}/config?type=${device.type}`)
    if (data.config) {
      const blob = new Blob([data.config], { type: 'text/plain' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `${device.name || 'privycs'}.conf`
      a.click()
      URL.revokeObjectURL(url)
    }
  } catch (e) {
    console.error('Failed to download config:', e)
  }
}

async function deleteDevice() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await apiRequest(`/api/v1/self/devices/${deleteTarget.value.id}?type=${deleteTarget.value.type}`, { method: 'DELETE' })
    devices.value = devices.value.filter(d => !(d.id === deleteTarget.value.id && d.type === deleteTarget.value.type))
    showDeleteConfirm.value = false
  } catch (e) {
    console.error('Failed to delete device:', e)
  } finally { deleting.value = false }
}

onMounted(loadDevices)
</script>
