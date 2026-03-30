<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Connectivity
                </h1>
                <p class="text-sm text-text-secondary">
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
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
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
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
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
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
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
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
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
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ArrowsRightLeftIcon class="h-4 w-4" />
              <span>Assignments</span>
            </router-link>
            <router-link
              to="/connectivity/domain-routing"
              :class="[
                $route.path === '/connectivity/domain-routing'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <GlobeAltIcon class="h-4 w-4" />
              <span>Domain Routing</span>
            </router-link>
            <router-link
              to="/connectivity/services"
              :class="[
                $route.path === '/connectivity/services'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <CircleStackIcon class="h-4 w-4" />
              <span>Services</span>
            </router-link>
          </nav>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-6 py-8 space-y-6">

    <!-- Stat Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Networks</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ networks.length }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">All defined network entries</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">IPv4 Networks</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ ipv4Count }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <ServerIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Networks using IPv4 addressing</p>
        </div>
        <div class="h-1 bg-secondary-500"></div>
      </div>

      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">IPv6 Networks</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ ipv6Count }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <CloudIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Networks using IPv6 addressing</p>
        </div>
        <div class="h-1 bg-success-500"></div>
      </div>

      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">CIDR Ranges</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ uniqueCidrCount }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <MapPinIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Unique CIDR ranges defined</p>
        </div>
        <div class="h-1 bg-warning-500"></div>
      </div>
    </div>

    <!-- Networks Table -->
    <div class="card">
      <div class="p-6 border-b border-border">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-semibold text-text">Active Networks</h3>
            <p class="mt-1 text-sm text-text-secondary">Manage network definitions for routing</p>
          </div>
          <div class="flex items-center space-x-4">
            <!-- Pagination Controls -->
            <div v-if="totalPages > 1" class="flex items-center space-x-2">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage === 1"
                class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronLeftIcon class="h-5 w-5" />
              </button>
              <span class="text-sm text-text-secondary">
                Page {{ currentPage }} of {{ totalPages }}
              </span>
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage === totalPages"
                class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronRightIcon class="h-5 w-5" />
              </button>
            </div>

            <div class="flex items-center space-x-3">
              <button
                @click="openCreateModal"
                class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors"
              >
                <PlusIcon class="h-5 w-5 mr-2" />
                Add Network
              </button>
              <button
                @click="loadNetworks"
                :disabled="isLoading"
                class="inline-flex items-center px-4 py-2 bg-surface border border-border text-text text-sm font-medium rounded-lg hover:bg-surface-tertiary transition-colors"
              >
                <ArrowPathIcon :class="['h-5 w-5 mr-2', isLoading && 'animate-spin']" />
                Refresh
              </button>
            </div>
          </div>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('network_name')" class="group inline-flex">
                  Network Name
                  <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'network_name' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'network_name' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('network_cidr')" class="group inline-flex">
                  CIDR
                  <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'network_cidr' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'network_cidr' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('network_type')" class="group inline-flex">
                  Type
                  <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'network_type' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'network_type' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Location
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Status
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-surface divide-y divide-border">
            <tr v-if="sortedNetworks.length === 0 && !isLoading">
              <td colspan="6" class="px-6 py-12 text-center">
                <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
                <p class="mt-2 text-sm text-text-secondary">No networks defined</p>
                <p class="text-xs text-text-secondary">Click "Add Network" to create your first network</p>
              </td>
            </tr>
            <tr v-if="isLoading">
              <td colspan="6" class="px-6 py-12 text-center">
                <ArrowPathIcon class="mx-auto h-12 w-12 text-text-secondary animate-spin" />
                <p class="mt-2 text-sm text-text-secondary">Loading networks...</p>
              </td>
            </tr>
            <tr v-for="network in paginatedNetworks" :key="network.id" class="hover:bg-surface-hover">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div class="flex-shrink-0 h-8 w-8 bg-primary-100 dark:bg-primary-900/30 rounded-lg flex items-center justify-center">
                    <GlobeAltIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div class="ml-3">
                    <div class="text-sm font-medium text-text">{{ network.network_name }}</div>
                    <div v-if="network.description" class="text-xs text-text-secondary">{{ network.description }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <code class="text-sm font-mono text-text">{{ network.network_cidr }}</code>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium" :class="getTypeColor(network.network_type)">
                  {{ network.network_type }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                {{ network.location || '-' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="network.is_active ? 'text-primary-600 dark:text-primary-400' : 'text-primary-600 dark:text-primary-400'" class="inline-flex items-center text-sm font-medium">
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

      <div v-if="sortedNetworks.length > 0" class="px-6 py-4 border-t border-border">
        <div class="flex items-center justify-between">
          <span class="text-sm text-text-secondary">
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
              <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-2xl bg-surface p-6 text-left align-middle shadow-xl transition-all">
                <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                  {{ isEditMode ? 'Edit Network' : 'Create Network' }}
                </DialogTitle>

                <form @submit.prevent="handleSubmit" class="mt-6 space-y-4">
                  <!-- Network Name -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Network Name <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="formData.network_name"
                      type="text"
                      required
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      placeholder="e.g., Corporate LAN"
                    />
                  </div>

                  <!-- Network CIDR -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Network CIDR <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="formData.network_cidr"
                      type="text"
                      required
                      :class="[
                        'w-full px-3 py-2 border rounded-lg bg-surface text-text font-mono focus:ring-2 focus:ring-primary-500 focus:border-transparent',
                        cidrError ? 'border-error-500 dark:border-error-500' : 'border-border'
                      ]"
                      placeholder="e.g., 10.0.0.0/8 or 2001:db8::/32"
                      @input="validateCidrInput"
                    />
                    <p v-if="cidrError" class="mt-1 text-xs text-error-500">{{ cidrError }}</p>
                    <p v-else class="mt-1 text-xs text-text-secondary">Use CIDR notation (IPv4: 192.168.1.0/24, IPv6: 2a01:4f8::/32)</p>
                  </div>

                  <!-- Network Type -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Network Type <span class="text-error-500">*</span>
                    </label>
                    <Listbox v-model="formData.network_type">
                      <div class="relative w-full">
                        <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary focus:ring-2 focus:ring-primary-500">
                          <span :class="formData.network_type ? '' : 'text-text-secondary'">
                            {{ getNetworkTypeLabel }}
                          </span>
                          <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute left-0 right-0 z-10 mt-2 origin-top-left rounded-md card shadow-lg max-h-60 overflow-auto focus:outline-none">
                            <ListboxOption
                              v-for="type in networkTypes"
                              :key="type.value"
                              :value="type.value"
                              v-slot="{ active, selected }"
                              as="template"
                            >
                              <li
                                :class="[
                                  active ? 'bg-surface-tertiary text-text' : 'text-text',
                                  selected ? 'font-semibold' : '',
                                  'flex items-center px-4 py-2 text-sm cursor-pointer'
                                ]"
                              >
                                <component
                                  :is="type.icon"
                                  :class="[
                                    active ? 'text-text' : 'text-text-secondary',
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
                    <label class="block text-sm font-medium text-text mb-1">
                      Location
                    </label>
                    <input
                      v-model="formData.location"
                      type="text"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      placeholder="e.g., Headquarters - Floor 3"
                    />
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Description
                    </label>
                    <textarea
                      v-model="formData.description"
                      rows="3"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      placeholder="Optional description for this network"
                    ></textarea>
                  </div>

                  <!-- VLAN ID (optional) -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      VLAN ID <span class="text-text-tertiary">(optional)</span>
                    </label>
                    <input
                      v-model.number="formData.vlan_id"
                      type="number"
                      min="1"
                      max="4094"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      placeholder="Leave empty for no VLAN"
                    />
                    <p class="mt-1 text-xs text-text-secondary">Valid range: 1-4094 (leave empty if not using VLAN)</p>
                  </div>

                  <!-- Active Status -->
                  <div class="flex items-center">
                    <input
                      v-model="formData.is_active"
                      type="checkbox"
                      id="is_active"
                      class="h-4 w-4 text-info-600 focus:ring-primary-500 border-border rounded"
                    />
                    <label for="is_active" class="ml-2 block text-sm text-text">
                      Network is active
                    </label>
                  </div>

                  <!-- Form Actions -->
                  <div class="mt-6 flex justify-end space-x-3">
                    <button
                      type="button"
                      @click="closeModal"
                      class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="isSaving"
                      class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-600 border border-transparent rounded-lg hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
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
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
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
  Square3Stack3DIcon,
  CircleStackIcon,
  MapPinIcon
} from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'

const { showConfirm } = useDialog()
const { showToast } = useToast()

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
const itemsPerPage = 20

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

// Stat card computeds
const ipv4Count = computed(() => networks.value.filter(n => n.network_cidr && !n.network_cidr.includes(':')).length)
const ipv6Count = computed(() => networks.value.filter(n => n.network_cidr && n.network_cidr.includes(':')).length)
const uniqueCidrCount = computed(() => new Set(networks.value.map(n => n.network_cidr)).size)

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
    other: 'bg-surface-secondary text-text dark:bg-surface-tertiary dark:text-text-secondary'
  }
  return colors[type] || colors.other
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

  // Prepare data - convert empty VLAN ID to null
  const submitData = {
    ...formData.value,
    vlan_id: formData.value.vlan_id || null
  }

  // Validate VLAN ID if provided
  if (submitData.vlan_id !== null && (submitData.vlan_id < 1 || submitData.vlan_id > 4094)) {
    showToast('VLAN ID must be between 1 and 4094', 'error')
    return
  }

  isSaving.value = true
  try {
    if (isEditMode.value && currentEditId.value) {
      await updateNetwork(currentEditId.value, submitData)
    } else {
      await createNetwork(submitData)
    }
    await loadNetworks()
    closeModal()
  } catch (error) {
    console.error('Failed to save network:', error)
    showToast(`Failed to ${isEditMode.value ? 'update' : 'create'} network`, 'error')
  } finally {
    isSaving.value = false
  }
}

async function confirmDelete(network: Network) {
  const confirmed = await showConfirm({
    title: 'Delete Network',
    message: `Are you sure you want to delete network "${network.network_name}"? This action cannot be undone.`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  try {
    await deleteNetworkApi(network.id)
    await loadNetworks()
  } catch (error) {
    console.error('Failed to delete network:', error)
    showToast('Failed to delete network', 'error')
  }
}

// Lifecycle
onMounted(loadNetworks)
</script>

<style scoped>
/* Additional styles if needed */
</style>
