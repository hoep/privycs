<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-info-600 to-info-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Connectivity
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage networks, routing templates, and agent assignments
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <router-link
              to="/connectivity/networks"
              :class="[
                $route.path === '/connectivity/networks'
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <GlobeAltIcon class="h-4 w-4" />
              <span>Networks</span>
            </router-link>
            <router-link
              to="/connectivity/network-groups"
              :class="[
                $route.path === '/connectivity/network-groups'
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <Square3Stack3DIcon class="h-4 w-4" />
              <span>Network Groups</span>
            </router-link>
            <router-link
              to="/connectivity/templates"
              :class="[
                $route.path === '/connectivity/templates'
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <MapIcon class="h-4 w-4" />
              <span>Route Templates</span>
            </router-link>
            <router-link
              to="/connectivity/groups"
              :class="[
                $route.path === '/connectivity/groups'
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ServerIcon class="h-4 w-4" />
              <span>Agent Groups</span>
            </router-link>
            <router-link
              to="/connectivity/assignments"
              :class="[
                $route.path === '/connectivity/assignments'
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ArrowsRightLeftIcon class="h-4 w-4" />
              <span>Assignments</span>
            </router-link>
          </nav>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-6 py-8 space-y-6">

    <!-- Networks Table -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
      <div class="p-6 border-b border-gray-200 dark:border-gray-700">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Active Networks</h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Manage network definitions for routing</p>
          </div>
          <div class="flex items-center space-x-4">
            <!-- Pagination Controls -->
            <div v-if="totalPages > 1" class="flex items-center space-x-2">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage === 1"
                class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronLeftIcon class="h-5 w-5" />
              </button>
              <span class="text-sm text-gray-600 dark:text-gray-400">
                Page {{ currentPage }} of {{ totalPages }}
              </span>
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage === totalPages"
                class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronRightIcon class="h-5 w-5" />
              </button>
            </div>

            <div class="flex items-center space-x-3">
              <button
                @click="openCreateModal"
                class="inline-flex items-center px-4 py-2 bg-info-600 hover:bg-info-700 text-white text-sm font-medium rounded-lg transition-colors"
              >
                <PlusIcon class="h-5 w-5 mr-2" />
                Add Network
              </button>
              <button
                @click="loadNetworks"
                :disabled="isLoading"
                class="inline-flex items-center px-4 py-2 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 text-sm font-medium rounded-lg hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
              >
                <ArrowPathIcon :class="['h-5 w-5 mr-2', isLoading && 'animate-spin']" />
                Refresh
              </button>
            </div>
          </div>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-gray-50 dark:bg-gray-900/50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                <button @click="sortBy('network_name')" class="group inline-flex">
                  Network Name
                  <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                    <ChevronDownIcon v-if="sortColumn === 'network_name' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'network_name' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                <button @click="sortBy('network_cidr')" class="group inline-flex">
                  CIDR
                  <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                    <ChevronDownIcon v-if="sortColumn === 'network_cidr' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'network_cidr' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                <button @click="sortBy('network_type')" class="group inline-flex">
                  Type
                  <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                    <ChevronDownIcon v-if="sortColumn === 'network_type' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'network_type' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Location
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Status
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
            <tr v-if="sortedNetworks.length === 0 && !isLoading">
              <td colspan="6" class="px-6 py-12 text-center">
                <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
                <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">No networks defined</p>
                <p class="text-xs text-gray-400">Click "Add Network" to create your first network</p>
              </td>
            </tr>
            <tr v-if="isLoading">
              <td colspan="6" class="px-6 py-12 text-center">
                <ArrowPathIcon class="mx-auto h-12 w-12 text-gray-400 animate-spin" />
                <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading networks...</p>
              </td>
            </tr>
            <tr v-for="network in paginatedNetworks" :key="network.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div class="flex-shrink-0 h-8 w-8 bg-info-100 dark:bg-info-900/30 rounded-lg flex items-center justify-center">
                    <GlobeAltIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
                  </div>
                  <div class="ml-3">
                    <div class="text-sm font-medium text-gray-900 dark:text-white">{{ network.network_name }}</div>
                    <div v-if="network.description" class="text-xs text-gray-500 dark:text-gray-400">{{ network.description }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <code class="text-sm font-mono text-gray-900 dark:text-white">{{ network.network_cidr }}</code>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium" :class="getTypeColor(network.network_type)">
                  {{ network.network_type }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                {{ network.location || '-' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="network.is_active ? 'text-success-600 dark:text-success-400' : 'text-error-600 dark:text-error-400'" class="inline-flex items-center text-sm font-medium">
                  <span :class="network.is_active ? 'bg-success-400' : 'bg-error-400'" class="w-2 h-2 rounded-full mr-2"></span>
                  {{ network.is_active ? 'Active' : 'Inactive' }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                <button
                  @click="openEditModal(network)"
                  class="text-info-600 hover:text-info-900 dark:text-info-400"
                  title="Edit network"
                >
                  <PencilIcon class="h-5 w-5" />
                </button>
                <button
                  @click="confirmDelete(network)"
                  class="text-error-600 hover:text-error-900 dark:text-error-400"
                  title="Delete network"
                >
                  <TrashIcon class="h-5 w-5" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="sortedNetworks.length > 0" class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-500 dark:text-gray-400">
            Showing {{ ((currentPage - 1) * itemsPerPage) + 1 }} to {{ Math.min(currentPage * itemsPerPage, sortedNetworks.length) }} of {{ sortedNetworks.length }} network(s)
          </span>
        </div>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <TransitionRoot appear :show="isModalOpen" as="template">
      <Dialog as="div" @close="closeModal" class="relative z-50">
        <TransitionChild
          as="template"
          enter="duration-300 ease-out"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="duration-200 ease-in"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black/30" />
        </TransitionChild>

        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4 text-center">
            <TransitionChild
              as="template"
              enter="duration-300 ease-out"
              enter-from="opacity-0 scale-95"
              enter-to="opacity-100 scale-100"
              leave="duration-200 ease-in"
              leave-from="opacity-100 scale-100"
              leave-to="opacity-0 scale-95"
            >
              <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-2xl bg-white dark:bg-gray-800 p-6 text-left align-middle shadow-xl transition-all">
                <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                  {{ isEditMode ? 'Edit Network' : 'Create Network' }}
                </DialogTitle>

                <form @submit.prevent="handleSubmit" class="mt-6 space-y-4">
                  <!-- Network Name -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Network Name <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="formData.network_name"
                      type="text"
                      required
                      class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                      placeholder="e.g., Corporate LAN"
                    />
                  </div>

                  <!-- Network CIDR -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Network CIDR <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="formData.network_cidr"
                      type="text"
                      required
                      :class="[
                        'w-full px-3 py-2 border rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white font-mono focus:ring-2 focus:ring-info-500 focus:border-transparent',
                        cidrError ? 'border-error-500 dark:border-error-500' : 'border-gray-300 dark:border-gray-600'
                      ]"
                      placeholder="e.g., 10.0.0.0/8 or 2001:db8::/32"
                      @input="validateCidrInput"
                    />
                    <p v-if="cidrError" class="mt-1 text-xs text-error-500">{{ cidrError }}</p>
                    <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">Use CIDR notation (IPv4: 192.168.1.0/24, IPv6: 2a01:4f8::/32)</p>
                  </div>

                  <!-- Network Type -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Network Type <span class="text-error-500">*</span>
                    </label>
                    <Listbox v-model="formData.network_type">
                      <div class="relative w-full">
                        <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-white dark:bg-gray-700 px-3 py-2 text-sm font-medium text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 focus:ring-2 focus:ring-info-500">
                          <span :class="formData.network_type ? '' : 'text-gray-500 dark:text-gray-400'">
                            {{ getNetworkTypeLabel }}
                          </span>
                          <ChevronDownIcon class="-mr-1 size-5 text-gray-500 dark:text-gray-400" aria-hidden="true" />
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute left-0 right-0 z-10 mt-2 origin-top-left rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg max-h-60 overflow-auto focus:outline-none">
                            <ListboxOption
                              v-for="type in networkTypes"
                              :key="type.value"
                              :value="type.value"
                              v-slot="{ active, selected }"
                              as="template"
                            >
                              <li
                                :class="[
                                  active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300',
                                  selected ? 'font-semibold' : '',
                                  'flex items-center px-4 py-2 text-sm cursor-pointer'
                                ]"
                              >
                                <component
                                  :is="type.icon"
                                  :class="[
                                    active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400',
                                    'mr-3 size-5'
                                  ]"
                                />
                                {{ type.label }}
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Location -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Location
                    </label>
                    <input
                      v-model="formData.location"
                      type="text"
                      class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                      placeholder="e.g., Headquarters - Floor 3"
                    />
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Description
                    </label>
                    <textarea
                      v-model="formData.description"
                      rows="3"
                      class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                      placeholder="Optional description for this network"
                    ></textarea>
                  </div>

                  <!-- VLAN ID -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      VLAN ID
                    </label>
                    <div class="relative flex items-center">
                      <input
                        v-model.number="formData.vlan_id"
                        type="number"
                        min="1"
                        max="4094"
                        class="w-full px-3 py-2 pr-16 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                        placeholder="Optional VLAN ID (1-4094)"
                      />
                      <div class="absolute right-1 flex flex-col">
                        <button
                          type="button"
                          @click="incrementVlanId"
                          class="px-2 py-0.5 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-600 rounded transition-colors"
                          :disabled="formData.vlan_id !== null && formData.vlan_id >= 4094"
                        >
                          <ChevronUpIcon class="h-4 w-4" />
                        </button>
                        <button
                          type="button"
                          @click="decrementVlanId"
                          class="px-2 py-0.5 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-600 rounded transition-colors"
                          :disabled="formData.vlan_id !== null && formData.vlan_id <= 1"
                        >
                          <ChevronDownIcon class="h-4 w-4" />
                        </button>
                      </div>
                    </div>
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Valid range: 1-4094</p>
                  </div>

                  <!-- Active Status -->
                  <div class="flex items-center">
                    <input
                      v-model="formData.is_active"
                      type="checkbox"
                      id="is_active"
                      class="h-4 w-4 text-info-600 focus:ring-info-500 border-gray-300 rounded"
                    />
                    <label for="is_active" class="ml-2 block text-sm text-gray-700 dark:text-gray-300">
                      Network is active
                    </label>
                  </div>

                  <!-- Form Actions -->
                  <div class="mt-6 flex justify-end space-x-3">
                    <button
                      type="button"
                      @click="closeModal"
                      class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="isSaving"
                      class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-info-600 border border-transparent rounded-lg hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500 disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ArrowPathIcon v-if="isSaving" class="h-4 w-4 mr-2 animate-spin" />
                      {{ isSaving ? 'Saving...' : (isEditMode ? 'Update Network' : 'Create Network') }}
                    </button>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { listNetworks, createNetwork, updateNetwork, deleteNetwork as deleteNetworkApi, type Network } from '@/services/routingApi'
import { isValidCIDR } from '@/utils/cidrValidation'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption
} from '@headlessui/vue'
import {
  GlobeAltIcon,
  MapIcon,
  ArrowsRightLeftIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  ArrowPathIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronUpDownIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  BuildingOfficeIcon,
  CloudIcon,
  ShieldCheckIcon,
  ServerIcon,
  WifiIcon,
  CpuChipIcon,
  UserGroupIcon,
  Square3Stack3DIcon
} from '@heroicons/vue/24/outline'

// State
const networks = ref<Network[]>([])
const isLoading = ref(false)
const isSaving = ref(false)
const isModalOpen = ref(false)
const isEditMode = ref(false)
const currentEditId = ref<string | null>(null)
const cidrError = ref<string | null>(null)

// Pagination
const currentPage = ref(1)
const itemsPerPage = 25

// Sorting
const sortColumn = ref<keyof Network>('network_name')
const sortOrder = ref<'asc' | 'desc'>('asc')

// Network Types Configuration
const networkTypes = [
  { value: 'datacenter', label: 'Datacenter', icon: ServerIcon },
  { value: 'office', label: 'Office', icon: BuildingOfficeIcon },
  { value: 'remote_office', label: 'Remote Office', icon: BuildingOfficeIcon },
  { value: 'cloud_vpc', label: 'Cloud VPC', icon: CloudIcon },
  { value: 'vpn_subnet', label: 'VPN Subnet', icon: ShieldCheckIcon },
  { value: 'management', label: 'Management', icon: CpuChipIcon },
  { value: 'dmz', label: 'DMZ', icon: ShieldCheckIcon },
  { value: 'customer_network', label: 'Customer Network', icon: UserGroupIcon },
  { value: 'partner_network', label: 'Partner Network', icon: WifiIcon },
  { value: 'other', label: 'Other', icon: GlobeAltIcon }
]

// Form Data
const formData = ref({
  network_name: '',
  network_cidr: '',
  network_type: '',
  location: '',
  description: '',
  vlan_id: null as number | null,
  is_active: true
})

// Get network type label for display
const getNetworkTypeLabel = computed(() => {
  const type = networkTypes.find(t => t.value === formData.value.network_type)
  return type ? type.label : 'Select type...'
})

// Computed
const sortedNetworks = computed(() => {
  const sorted = [...networks.value].sort((a, b) => {
    const aVal = a[sortColumn.value]
    const bVal = b[sortColumn.value]

    if (aVal === null || aVal === undefined) return 1
    if (bVal === null || bVal === undefined) return -1

    if (typeof aVal === 'string' && typeof bVal === 'string') {
      return sortOrder.value === 'asc'
        ? aVal.localeCompare(bVal)
        : bVal.localeCompare(aVal)
    }

    return sortOrder.value === 'asc'
      ? (aVal < bVal ? -1 : 1)
      : (aVal > bVal ? -1 : 1)
  })
  return sorted
})

const totalPages = computed(() => Math.ceil(sortedNetworks.value.length / itemsPerPage))

const paginatedNetworks = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return sortedNetworks.value.slice(start, end)
})

// Methods
async function loadNetworks() {
  isLoading.value = true
  try {
    networks.value = await listNetworks()
  } catch (error) {
    console.error('Failed to load networks:', error)
  } finally {
    isLoading.value = false
  }
}

function sortBy(column: keyof Network) {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// CIDR Validation
function validateCidrInput() {
  const cidr = formData.value.network_cidr.trim()
  if (!cidr) {
    cidrError.value = null
    return
  }
  if (!isValidCIDR(cidr)) {
    cidrError.value = 'Invalid CIDR notation. Use IPv4 (e.g., 10.0.0.0/8) or IPv6 (e.g., 2a01:4f8::/32)'
  } else {
    cidrError.value = null
  }
}

function getTypeColor(type: string): string {
  const colors: Record<string, string> = {
    lan: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300',
    wan: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    vpn: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300',
    datacenter: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    cloud: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    dmz: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300',
    management: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    guest: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300',
    iot: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    other: 'bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-300'
  }
  return colors[type] || colors.other
}

// VLAN ID increment/decrement functions
function incrementVlanId() {
  if (formData.value.vlan_id === null) {
    formData.value.vlan_id = 1
  } else if (formData.value.vlan_id < 4094) {
    formData.value.vlan_id++
  }
}

function decrementVlanId() {
  if (formData.value.vlan_id === null) {
    formData.value.vlan_id = 4094
  } else if (formData.value.vlan_id > 1) {
    formData.value.vlan_id--
  }
}

function openCreateModal() {
  isEditMode.value = false
  currentEditId.value = null
  cidrError.value = null
  formData.value = {
    network_name: '',
    network_cidr: '',
    network_type: '',
    location: '',
    description: '',
    vlan_id: null,
    is_active: true
  }
  isModalOpen.value = true
}

function openEditModal(network: Network) {
  isEditMode.value = true
  currentEditId.value = network.id
  cidrError.value = null
  formData.value = {
    network_name: network.network_name,
    network_cidr: network.network_cidr,
    network_type: network.network_type,
    location: network.location || '',
    description: network.description || '',
    vlan_id: network.vlan_id,
    is_active: network.is_active
  }
  isModalOpen.value = true
}

function closeModal() {
  isModalOpen.value = false
}

async function handleSubmit() {
  // Validate CIDR before submit
  validateCidrInput()
  if (cidrError.value) {
    return
  }

  isSaving.value = true
  try {
    if (isEditMode.value && currentEditId.value) {
      await updateNetwork(currentEditId.value, formData.value)
    } else {
      await createNetwork(formData.value)
    }
    await loadNetworks()
    closeModal()
  } catch (error) {
    console.error('Failed to save network:', error)
    alert(`Failed to ${isEditMode.value ? 'update' : 'create'} network. Please check the console for details.`)
  } finally {
    isSaving.value = false
  }
}

async function confirmDelete(network: Network) {
  if (confirm(`Are you sure you want to delete network "${network.network_name}"?\n\nThis action cannot be undone.`)) {
    try {
      await deleteNetworkApi(network.id)
      await loadNetworks()
    } catch (error) {
      console.error('Failed to delete network:', error)
      alert('Failed to delete network. Please check the console for details.')
    }
  }
}

// Lifecycle
onMounted(loadNetworks)
</script>

<style scoped>
/* Additional styles if needed */
</style>
