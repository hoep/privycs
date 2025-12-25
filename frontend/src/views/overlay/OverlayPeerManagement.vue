<template>
  <div class="px-4 sm:px-6 lg:px-8">
    <!-- Header -->
    <div class="sm:flex sm:items-center">
      <div class="sm:flex-auto">
        <h1 class="text-2xl font-semibold leading-6 text-gray-900 dark:text-white">Overlay Peers</h1>
        <p class="mt-2 text-sm text-gray-700 dark:text-gray-300">
          Manage network namespace-based overlay VPN peers for multi-hop routing
        </p>
      </div>
      <div class="mt-4 sm:ml-16 sm:mt-0 sm:flex-none">
        <button
          @click="refreshPeers"
          type="button"
          class="block rounded-md bg-primary-600 px-3 py-2 text-center text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
        >
          <ArrowPathIcon class="h-5 w-5 inline-block mr-1" :class="{ 'animate-spin': loading }" />
          Refresh
        </button>
      </div>
    </div>

    <!-- Stats Cards -->
    <div class="mt-8 grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
      <div class="overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 py-5 shadow sm:p-6">
        <dt class="truncate text-sm font-medium text-gray-500 dark:text-gray-400">Total Peers</dt>
        <dd class="mt-1 text-3xl font-semibold tracking-tight text-gray-900 dark:text-white">{{ stats.total }}</dd>
      </div>
      <div class="overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 py-5 shadow sm:p-6">
        <dt class="truncate text-sm font-medium text-gray-500 dark:text-gray-400">Active Namespaces</dt>
        <dd class="mt-1 text-3xl font-semibold tracking-tight text-success-600 dark:text-success-400">{{ stats.active }}</dd>
      </div>
      <div class="overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 py-5 shadow sm:p-6">
        <dt class="truncate text-sm font-medium text-gray-500 dark:text-gray-400">Inactive Peers</dt>
        <dd class="mt-1 text-3xl font-semibold tracking-tight text-gray-600 dark:text-gray-400">{{ stats.inactive }}</dd>
      </div>
      <div class="overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 py-5 shadow sm:p-6">
        <dt class="truncate text-sm font-medium text-gray-500 dark:text-gray-400">Countries</dt>
        <dd class="mt-1 text-3xl font-semibold tracking-tight text-primary-600 dark:text-primary-400">{{ stats.countries }}</dd>
      </div>
    </div>

    <!-- Peers Table -->
    <div class="mt-8 flow-root">
      <div class="-mx-4 -my-2 overflow-x-auto sm:-mx-6 lg:-mx-8">
        <div class="inline-block min-w-full py-2 align-middle sm:px-6 lg:px-8">
          <div class="overflow-hidden shadow ring-1 ring-black ring-opacity-5 dark:ring-white dark:ring-opacity-10 sm:rounded-lg">
            <table class="min-w-full divide-y divide-gray-300 dark:divide-gray-700">
              <thead class="bg-gray-50 dark:bg-gray-900">
                <tr>
                  <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-sm font-semibold text-gray-900 dark:text-white sm:pl-6">
                    Peer ID
                  </th>
                  <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
                    Country
                  </th>
                  <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
                    Endpoint
                  </th>
                  <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
                    Namespace
                  </th>
                  <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
                    Status
                  </th>
                  <th scope="col" class="relative py-3.5 pl-3 pr-4 sm:pr-6">
                    <span class="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-200 dark:divide-gray-800 bg-white dark:bg-gray-800">
                <tr v-for="peer in peers" :key="peer.peer_id" class="hover:bg-gray-50 dark:hover:bg-gray-700">
                  <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-gray-900 dark:text-white sm:pl-6">
                    #{{ peer.peer_id }}
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-300">
                    <span class="inline-flex items-center rounded-md bg-info-50 dark:bg-info-900/30 px-2 py-1 text-xs font-medium text-info-700 dark:text-info-300 ring-1 ring-inset ring-info-700/10 dark:ring-info-300/20">
                      {{ peer.country_code || 'N/A' }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-300">
                    <code class="text-xs">{{ peer.endpoint }}</code>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-300">
                    <code class="text-xs">{{ peer.namespace }}</code>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span
                      v-if="peer.status === 'active'"
                      class="inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium text-success-700 dark:text-success-300 ring-1 ring-inset ring-success-600/20 dark:ring-success-300/30"
                    >
                      <svg class="h-1.5 w-1.5 fill-green-500 dark:fill-green-400" viewBox="0 0 6 6">
                        <circle cx="3" cy="3" r="3" />
                      </svg>
                      Active
                    </span>
                    <span
                      v-else-if="peer.status === 'created'"
                      class="inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium text-warning-700 dark:text-warning-300 ring-1 ring-inset ring-warning-600/20 dark:ring-warning-300/30"
                    >
                      <svg class="h-1.5 w-1.5 fill-yellow-500 dark:fill-yellow-400" viewBox="0 0 6 6">
                        <circle cx="3" cy="3" r="3" />
                      </svg>
                      Created
                    </span>
                    <span
                      v-else
                      class="inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium text-gray-600 dark:text-gray-400 ring-1 ring-inset ring-gray-500/20 dark:ring-gray-400/30"
                    >
                      <svg class="h-1.5 w-1.5 fill-gray-400" viewBox="0 0 6 6">
                        <circle cx="3" cy="3" r="3" />
                      </svg>
                      Inactive
                    </span>
                  </td>
                  <td class="relative whitespace-nowrap py-4 pl-3 pr-4 text-right text-sm font-medium sm:pr-6">
                    <Menu as="div" class="relative inline-block text-left">
                      <MenuButton class="flex items-center rounded-full text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-gray-800">
                        <span class="sr-only">Open options</span>
                        <EllipsisVerticalIcon class="h-5 w-5" />
                      </MenuButton>
                      <transition
                        enter-active-class="transition ease-out duration-100"
                        enter-from-class="transform opacity-0 scale-95"
                        enter-to-class="transform opacity-100 scale-100"
                        leave-active-class="transition ease-in duration-75"
                        leave-from-class="transform opacity-100 scale-100"
                        leave-to-class="transform opacity-0 scale-95"
                      >
                        <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-white dark:bg-gray-800 shadow-lg ring-1 ring-black ring-opacity-5 dark:ring-white dark:ring-opacity-10 focus:outline-none">
                          <div class="py-1">
                            <MenuItem v-if="peer.status !== 'active'" v-slot="{ active }">
                              <button
                                @click="activatePeer(peer)"
                                :class="[
                                  active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300',
                                  'group flex items-center px-4 py-2 text-sm w-full'
                                ]"
                              >
                                <PlayIcon class="mr-3 h-5 w-5 text-success-500" />
                                Activate Peer
                              </button>
                            </MenuItem>
                            <MenuItem v-if="peer.status === 'active'" v-slot="{ active }">
                              <button
                                @click="deactivatePeer(peer)"
                                :class="[
                                  active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300',
                                  'group flex items-center px-4 py-2 text-sm w-full'
                                ]"
                              >
                                <StopIcon class="mr-3 h-5 w-5 text-error-500" />
                                Deactivate Peer
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="viewPeerDetails(peer)"
                                :class="[
                                  active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300',
                                  'group flex items-center px-4 py-2 text-sm w-full'
                                ]"
                              >
                                <InformationCircleIcon class="mr-3 h-5 w-5 text-gray-400" />
                                View Details
                              </button>
                            </MenuItem>
                            <div class="border-t border-gray-100 dark:border-gray-700"></div>
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="deletePeer(peer)"
                                :class="[
                                  active ? 'bg-error-50 dark:bg-error-900/20 text-error-700 dark:text-error-400' : 'text-error-600 dark:text-error-400',
                                  'group flex items-center px-4 py-2 text-sm w-full'
                                ]"
                              >
                                <TrashIcon class="mr-3 h-5 w-5 text-error-500" />
                                Delete Peer
                              </button>
                            </MenuItem>
                          </div>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </td>
                </tr>

                <!-- Empty state -->
                <tr v-if="!loading && peers.length === 0">
                  <td colspan="6" class="px-6 py-14 text-center">
                    <div class="flex flex-col items-center">
                      <GlobeAltIcon class="h-12 w-12 text-gray-400 dark:text-gray-600" />
                      <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No peers found</h3>
                      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                        Import overlay VPN configurations to get started
                      </p>
                    </div>
                  </td>
                </tr>

                <!-- Loading state -->
                <tr v-if="loading">
                  <td colspan="6" class="px-6 py-14 text-center">
                    <div class="flex flex-col items-center">
                      <ArrowPathIcon class="h-12 w-12 text-primary-600 animate-spin" />
                      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading peers...</p>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>

    <!-- Peer Details Modal -->
    <TransitionRoot :show="detailsModalOpen" as="template">
      <Dialog as="div" class="relative z-50" @close="detailsModalOpen = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 dark:bg-gray-900 dark:bg-opacity-75 transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div v-if="selectedPeer">
                  <div class="sm:flex sm:items-start">
                    <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                      <GlobeAltIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                    </div>
                    <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left w-full">
                      <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                        Peer #{{ selectedPeer.peer_id }} Details
                      </DialogTitle>
                      <div class="mt-4 space-y-3">
                        <div>
                          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Country</dt>
                          <dd class="mt-1 text-sm text-gray-900 dark:text-white">{{ selectedPeer.country_code || 'N/A' }}</dd>
                        </div>
                        <div>
                          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Endpoint</dt>
                          <dd class="mt-1 text-sm text-gray-900 dark:text-white">
                            <code class="text-xs bg-gray-100 dark:bg-gray-700 px-2 py-1 rounded">{{ selectedPeer.endpoint }}</code>
                          </dd>
                        </div>
                        <div>
                          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Namespace</dt>
                          <dd class="mt-1 text-sm text-gray-900 dark:text-white">
                            <code class="text-xs bg-gray-100 dark:bg-gray-700 px-2 py-1 rounded">{{ selectedPeer.namespace }}</code>
                          </dd>
                        </div>
                        <div>
                          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Interface ID</dt>
                          <dd class="mt-1 text-sm text-gray-900 dark:text-white">{{ selectedPeer.interface_id }}</dd>
                        </div>
                        <div>
                          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Status</dt>
                          <dd class="mt-1 text-sm text-gray-900 dark:text-white">{{ selectedPeer.status }}</dd>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    type="button"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto"
                    @click="detailsModalOpen = false"
                  >
                    Close
                  </button>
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
import { ref, onMounted, computed } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems, Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import {
  ArrowPathIcon,
  EllipsisVerticalIcon,
  GlobeAltIcon,
  InformationCircleIcon,
  PlayIcon,
  StopIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import * as overlayApi from '@/services/overlayApi'
import { useToast } from '@/composables/useToast'

const { showToast } = useToast()

const loading = ref(false)
const peers = ref([])
const detailsModalOpen = ref(false)
const selectedPeer = ref(null)

const stats = computed(() => {
  const total = peers.value.length
  const active = peers.value.filter(p => p.status === 'active').length
  const inactive = peers.value.filter(p => p.status === 'inactive').length
  const countries = new Set(peers.value.map(p => p.country_code).filter(Boolean)).size

  return { total, active, inactive, countries }
})

const refreshPeers = async () => {
  loading.value = true
  try {
    const result = await overlayApi.listNamespaces()
    peers.value = result.namespaces || []
  } catch (error) {
    console.error('Failed to load peers:', error)
    showToast('Failed to load peers: ' + error.message, 'error')
  } finally {
    loading.value = false
  }
}

const activatePeer = async (peer) => {
  try {
    showToast('Activating peer...', 'info')
    await overlayApi.activatePeerNamespace(peer.peer_id, peer.interface_id)
    showToast(`Peer #${peer.peer_id} activated successfully`, 'success')
    await refreshPeers()
  } catch (error) {
    console.error('Failed to activate peer:', error)
    showToast('Failed to activate peer: ' + error.message, 'error')
  }
}

const deactivatePeer = async (peer) => {
  try {
    showToast('Deactivating peer...', 'info')
    await overlayApi.deactivatePeerNamespace(peer.peer_id)
    showToast(`Peer #${peer.peer_id} deactivated successfully`, 'success')
    await refreshPeers()
  } catch (error) {
    console.error('Failed to deactivate peer:', error)
    showToast('Failed to deactivate peer: ' + error.message, 'error')
  }
}

const viewPeerDetails = (peer) => {
  selectedPeer.value = peer
  detailsModalOpen.value = true
}

const deletePeer = async (peer) => {
  if (!confirm(`Are you sure you want to delete peer #${peer.peer_id}?\n\nThis will also delete the peer from the database.`)) {
    return
  }

  try {
    showToast('Deleting peer...', 'info')
    // First deactivate if active
    if (peer.status === 'active') {
      await overlayApi.deactivatePeerNamespace(peer.peer_id)
    }
    // Then delete the peer from database
    await overlayApi.deletePeer(peer.peer_id)
    showToast(`Peer #${peer.peer_id} deleted successfully`, 'success')
    await refreshPeers()
  } catch (error) {
    console.error('Failed to delete peer:', error)
    showToast('Failed to delete peer: ' + error.message, 'error')
  }
}

onMounted(() => {
  refreshPeers()
})
</script>
