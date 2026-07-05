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

      <!-- empty -->
      <div v-else-if="devices.length === 0" class="pempty">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><rect x="7" y="2.5" width="10" height="19" rx="2.4"/><path d="M11 18h2"/></svg>
        <b>No devices assigned to your account</b>
        <span>Contact your administrator to get access.</span>
      </div>

      <!-- devices -->
      <div v-else>
        <div v-for="device in devices" :key="device.id + device.type" class="pdev">
          <span class="dmk"><ProtocolLogo :protocol="device.type === 'wireguard' ? 'wireguard' : 'ipsec'" size="md" /></span>
          <div class="dm">
            <div class="dn">
              <b>{{ device.name || 'Unnamed Device' }}</b>
              <span class="st" :class="{ off: !device.is_connected }"></span>
            </div>
            <div class="meta">
              {{ device.type === 'wireguard' ? 'WireGuard' : 'IPSec' }} ·
              {{ device.interface }} @ {{ device.agent }}
            </div>
            <div v-if="device.allowed_ips" class="ip">{{ device.allowed_ips }}</div>
          </div>
          <div class="da">
            <button v-if="device.type === 'wireguard'" class="dl" title="Download config" @click="downloadConfig(device)">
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
  </PortalShell>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { TrashIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import PortalShell from '@/components/layout/PortalShell.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'

const loading = ref(true)
const devices = ref([])
const showDeleteConfirm = ref(false)
const deleteTarget = ref(null)
const deleting = ref(false)

const subtitle = computed(() => {
  const n = devices.value.length
  if (loading.value) return 'Loading…'
  if (n === 0) return 'No devices yet.'
  return `${n} device${n === 1 ? '' : 's'} · download a config or remove a device you no longer use.`
})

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
