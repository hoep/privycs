<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-info-600 to-cyan-600 rounded-lg flex items-center justify-center">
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
          <button
            @click="openCreateModal"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-info-600 hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Create Template
          </button>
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
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Route Templates Table -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Templates</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                {{ templates.length }} template(s) defined
              </p>
            </div>
            <button
              @click="loadTemplates"
              :disabled="loading"
              class="inline-flex items-center px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loading ? 'animate-spin' : '']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Loading State -->
        <div v-if="loading" class="p-12 text-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-info-600 mx-auto"></div>
          <p class="mt-4 text-gray-500 dark:text-gray-400">Loading templates...</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="templates.length === 0" class="p-12 text-center">
          <MapIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No route templates</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            Get started by creating your first route template.
          </p>
          <div class="mt-6">
            <button
              @click="openCreateModal"
              class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-info-600 hover:bg-info-700"
            >
              <PlusIcon class="h-4 w-4 mr-2" />
              Create First Template
            </button>
          </div>
        </div>

        <!-- Templates Table -->
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Template Name
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Destination
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Gateway
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Interface
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Metric
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Network
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Assignments
                </th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr
                v-for="template in templates"
                :key="template.id"
                class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
              >
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm font-medium text-gray-900 dark:text-white">
                    {{ template.template_name }}
                  </div>
                  <div v-if="template.description" class="text-xs text-gray-500 dark:text-gray-400">
                    {{ template.description }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <code class="text-sm font-mono text-gray-900 dark:text-white">
                    {{ template.destination_cidr }}
                  </code>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <code v-if="template.gateway" class="text-sm font-mono text-gray-700 dark:text-gray-300">
                    {{ template.gateway }}
                  </code>
                  <span v-else class="text-sm text-gray-400 italic">N/A</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="template.interface_name" class="inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300">
                    {{ template.interface_name }}
                  </span>
                  <span v-else class="text-sm text-gray-400 italic">N/A</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700 dark:text-gray-300">
                  {{ template.metric || '-' }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="getNetworkName(template.destination_network_id)" class="text-sm text-gray-700 dark:text-gray-300">
                    {{ getNetworkName(template.destination_network_id) }}
                  </span>
                  <span v-else class="text-sm text-gray-400 italic">-</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-300">
                    {{ template.assignment_count || 0 }} assignments
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                  <button
                    @click="openEditModal(template)"
                    class="text-info-600 hover:text-info-900 dark:text-info-400 dark:hover:text-info-300"
                  >
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  <button
                    @click="confirmDelete(template)"
                    class="text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300"
                  >
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Validation Error Modal -->
    <TransitionRoot appear :show="showValidationError" as="template">
      <Dialog as="div" @close="showValidationError = false" class="relative z-50">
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
              <DialogPanel class="w-full max-w-md transform overflow-hidden rounded-2xl bg-white dark:bg-gray-800 p-6 text-left align-middle shadow-xl transition-all">
                <div class="flex items-start space-x-3">
                  <div class="flex-shrink-0">
                    <ExclamationTriangleIcon class="h-6 w-6 text-warning-600 dark:text-warning-400" />
                  </div>
                  <div class="flex-1">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                      Validation Error
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-700 dark:text-gray-300 whitespace-pre-line">
                        {{ validationErrorMessage }}
                      </p>
                    </div>
                  </div>
                </div>

                <div class="mt-6 flex justify-end">
                  <button
                    type="button"
                    @click="showValidationError = false"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-info-600 border border-transparent rounded-lg hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500"
                  >
                    OK
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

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
                  {{ isEditMode ? 'Edit Route Template' : 'Create Route Template' }}
                </DialogTitle>

                <form @submit.prevent="handleSubmit" class="mt-6 space-y-4">
                  <!-- Template Name -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Template Name <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="formData.template_name"
                      type="text"
                      required
                      class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                      placeholder="e.g., Corporate Network Route"
                    />
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Description
                    </label>
                    <textarea
                      v-model="formData.description"
                      rows="2"
                      class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                      placeholder="Optional description for this route template"
                    ></textarea>
                  </div>

                  <!-- Destination CIDR -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Destination CIDR
                    </label>
                    <input
                      v-model="formData.destination_cidr"
                      type="text"
                      class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white font-mono focus:ring-2 focus:ring-info-500 focus:border-transparent"
                      placeholder="e.g., 10.0.0.0/8"
                    />
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Use CIDR notation (e.g., 192.168.1.0/24) OR select a Network below</p>
                  </div>

                  <!-- Gateway IP -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Gateway IP
                    </label>
                    <input
                      v-model="formData.gateway"
                      type="text"
                      :class="[
                        'w-full px-3 py-2 border rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white font-mono focus:ring-2 focus:border-transparent',
                        gatewayError ? 'border-error-500 dark:border-error-500 focus:ring-error-500' : 'border-gray-300 dark:border-gray-600 focus:ring-info-500'
                      ]"
                      placeholder="e.g., 192.168.1.1 or 2001:db8::1"
                    />
                    <p v-if="gatewayError" class="mt-1 text-xs text-error-600 dark:text-error-400">{{ gatewayError }}</p>
                    <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">IPv4 or IPv6 address</p>
                  </div>

                  <!-- Interface Name -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Interface Name
                    </label>
                    <input
                      v-model="formData.interface_name"
                      type="text"
                      class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                      placeholder="e.g., eth0, wg0"
                    />
                  </div>

                  <!-- Metric -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Metric
                    </label>
                    <div class="relative">
                      <input
                        v-model.number="formData.metric"
                        type="number"
                        min="0"
                        max="999"
                        class="w-full px-3 py-2 pr-8 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                        placeholder="0"
                      />
                      <div class="absolute right-1 top-1/2 -translate-y-1/2 flex flex-col">
                        <button
                          type="button"
                          @click="formData.metric = Math.min((formData.metric || 0) + 1, 999)"
                          class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded"
                        >
                          <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                        </button>
                        <button
                          type="button"
                          @click="formData.metric = Math.max((formData.metric || 0) - 1, 0)"
                          class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded"
                        >
                          <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                        </button>
                      </div>
                    </div>
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Lower values have higher priority (0-999)</p>
                  </div>

                  <!-- Network -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Network
                    </label>
                    <Listbox v-model="formData.destination_network_id">
                      <div class="relative w-full">
                        <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-white dark:bg-gray-700 px-3 py-2 text-sm font-medium text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 focus:ring-2 focus:ring-info-500">
                          <span :class="formData.destination_network_id ? '' : 'text-gray-500 dark:text-gray-400'">
                            {{ getNetworkLabel }}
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
                            <ListboxOption :value="null" v-slot="{ active, selected }">
                              <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate text-gray-500 dark:text-gray-400']">
                                  None
                                </span>
                                <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                              </div>
                            </ListboxOption>
                            <ListboxOption v-for="network in networks" :key="network.id" :value="network.id" v-slot="{ active, selected }">
                              <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                                  {{ network.network_name }} ({{ network.network_cidr }})
                                </span>
                                <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                              </div>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Optional: Associate this route with a network</p>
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
                      {{ isSaving ? 'Saving...' : (isEditMode ? 'Update Template' : 'Create Template') }}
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
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  listRouteTemplates,
  createRouteTemplate,
  updateRouteTemplate,
  deleteRouteTemplate,
  listNetworks,
  type RouteTemplate,
  type Network
} from '@/services/routingApi'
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
  MapIcon,
  PlusIcon,
  ArrowPathIcon,
  PencilIcon,
  TrashIcon,
  GlobeAltIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  CheckIcon,
  ExclamationTriangleIcon,
  Square3Stack3DIcon
} from '@heroicons/vue/24/outline'
import { isValidIP } from '@/utils/ipValidation'

interface RouteTemplateExtended extends RouteTemplate {
  assignment_count?: number
}

const templates = ref<RouteTemplateExtended[]>([])
const networks = ref<Network[]>([])
const loading = ref(false)
const isSaving = ref(false)
const isModalOpen = ref(false)
const isEditMode = ref(false)
const currentEditId = ref<string | null>(null)

// Validation error modal state
const showValidationError = ref(false)
const validationErrorMessage = ref('')

const formData = ref({
  template_name: '',
  description: '',
  destination_cidr: '',
  gateway: '',
  interface_name: '',
  metric: 0,
  destination_network_id: null as string | null,
  routing_table_id: 0, // Main routing table (0-252 allowed by DB constraint)
  failover_enabled: false,
  failover_gateway: '',
  health_check_enabled: false,
  health_check_interval: 30,
  health_check_timeout: 5,
  tags: [] as string[],
  is_active: true
})

const getNetworkLabel = computed(() => {
  if (!formData.value.destination_network_id) return 'Select network...'
  const network = networks.value.find(n => n.id === formData.value.destination_network_id)
  return network ? `${network.network_name} (${network.network_cidr})` : 'Select network...'
})

// IP validation computed properties
const gatewayError = computed(() => {
  if (!formData.value.gateway || formData.value.gateway.trim() === '') return ''
  return isValidIP(formData.value.gateway) ? '' : 'Invalid IP address (IPv4 or IPv6)'
})

const failoverGatewayError = computed(() => {
  if (!formData.value.failover_gateway || formData.value.failover_gateway.trim() === '') return ''
  return isValidIP(formData.value.failover_gateway) ? '' : 'Invalid IP address (IPv4 or IPv6)'
})

function showValidationModal(message: string) {
  validationErrorMessage.value = message
  showValidationError.value = true
}

function getNetworkName(networkId: string | null | undefined): string {
  if (!networkId) return ''
  const network = networks.value.find(n => n.id === networkId)
  return network?.network_name || ''
}

async function loadTemplates() {
  loading.value = true
  try {
    templates.value = await listRouteTemplates()
  } catch (error) {
    console.error('Failed to load templates:', error)
  } finally {
    loading.value = false
  }
}

async function loadNetworks() {
  try {
    networks.value = await listNetworks()
  } catch (error) {
    console.error('Failed to load networks:', error)
  }
}

function openCreateModal() {
  isEditMode.value = false
  currentEditId.value = null
  formData.value = {
    template_name: '',
    description: '',
    destination_cidr: '',
    gateway: '',
    interface_name: '',
    metric: 0,
    destination_network_id: null,
    routing_table_id: 0, // Main routing table (0-252 allowed by DB constraint)
    failover_enabled: false,
    failover_gateway: '',
    health_check_enabled: false,
    health_check_interval: 30,
    health_check_timeout: 5,
    tags: [],
    is_active: true
  }
  isModalOpen.value = true
}

function openEditModal(template: RouteTemplateExtended) {
  isEditMode.value = true
  currentEditId.value = template.id
  formData.value = {
    template_name: template.template_name,
    description: template.description || '',
    destination_cidr: template.destination_cidr || '',
    gateway: template.gateway || '',
    interface_name: template.interface_name || '',
    metric: template.metric,
    destination_network_id: template.destination_network_id || null,
    routing_table_id: template.routing_table_id || 0, // Main routing table (0-252 allowed by DB constraint)
    failover_enabled: template.failover_enabled || false,
    failover_gateway: template.failover_gateway || '',
    health_check_enabled: template.health_check_enabled || false,
    health_check_interval: template.health_check_interval || 30,
    health_check_timeout: template.health_check_timeout || 5,
    tags: template.tags || [],
    is_active: template.is_active !== undefined ? template.is_active : true
  }
  isModalOpen.value = true
}

function closeModal() {
  isModalOpen.value = false
}

async function handleSubmit() {
  // Validate template name
  if (!formData.value.template_name) {
    showValidationModal('Please fill in Template Name')
    return
  }

  // Validate: Either destination_network_id OR destination_cidr must be set (not both, not neither)
  const hasNetwork = !!formData.value.destination_network_id
  const hasCidr = !!formData.value.destination_cidr && formData.value.destination_cidr.trim() !== ''

  if (!hasNetwork && !hasCidr) {
    showValidationModal('Please specify either a Network or a Destination CIDR.\n\nYou must select one option to define where traffic should be routed.')
    return
  }
  if (hasNetwork && hasCidr) {
    showValidationModal('Cannot specify both Network and Destination CIDR.\n\nPlease choose EITHER a Network OR a Destination CIDR (not both).')
    return
  }

  // Validate Gateway IP if provided
  if (formData.value.gateway && formData.value.gateway.trim() !== '') {
    if (!isValidIP(formData.value.gateway)) {
      showValidationModal('Invalid Gateway IP address.\n\nPlease enter a valid IPv4 or IPv6 address.')
      return
    }
  }

  // Validate Failover Gateway IP if provided
  if (formData.value.failover_gateway && formData.value.failover_gateway.trim() !== '') {
    if (!isValidIP(formData.value.failover_gateway)) {
      showValidationModal('Invalid Failover Gateway IP address.\n\nPlease enter a valid IPv4 or IPv6 address.')
      return
    }
  }

  isSaving.value = true
  try {
    // CRITICAL: destination_cidr and destination_network_id are mutually exclusive
    // Database constraint: (destination_network_id IS NOT NULL AND destination_cidr IS NULL)
    //                   OR (destination_network_id IS NULL AND destination_cidr IS NOT NULL)
    const payload = {
      template_name: formData.value.template_name,
      description: formData.value.description || '',
      // If network is selected, send destination_cidr as null
      // If CIDR is entered, send destination_network_id as null
      destination_cidr: hasNetwork ? null : (formData.value.destination_cidr || null),
      destination_network_id: hasCidr ? null : (formData.value.destination_network_id || null),
      gateway: (formData.value.gateway && formData.value.gateway.trim() !== '') ? formData.value.gateway : null,
      interface_name: (formData.value.interface_name && formData.value.interface_name.trim() !== '') ? formData.value.interface_name : null,
      metric: formData.value.metric || 0,
      routing_table_id: formData.value.routing_table_id,
      failover_enabled: formData.value.failover_enabled,
      failover_gateway: (formData.value.failover_gateway && formData.value.failover_gateway.trim() !== '') ? formData.value.failover_gateway : null,
      health_check_enabled: formData.value.health_check_enabled,
      health_check_interval: formData.value.health_check_interval,
      health_check_timeout: formData.value.health_check_timeout,
      tags: formData.value.tags || [],
      is_active: formData.value.is_active
    }

    if (isEditMode.value && currentEditId.value) {
      await updateRouteTemplate(currentEditId.value, payload)
    } else {
      await createRouteTemplate(payload)
    }
    await loadTemplates()
    closeModal()
  } catch (error) {
    console.error('Failed to save template:', error)
    showValidationModal(`Failed to ${isEditMode.value ? 'update' : 'create'} template.\n\nPlease check the console for details.`)
  } finally {
    isSaving.value = false
  }
}

async function confirmDelete(template: RouteTemplateExtended) {
  if (confirm(`Are you sure you want to delete template "${template.template_name}"?\n\nThis action cannot be undone.`)) {
    try {
      await deleteRouteTemplate(template.id)
      await loadTemplates()
    } catch (error) {
      console.error('Failed to delete template:', error)
      alert('Failed to delete template. Please check the console for details.')
    }
  }
}

onMounted(() => {
  loadTemplates()
  loadNetworks()
})
</script>
