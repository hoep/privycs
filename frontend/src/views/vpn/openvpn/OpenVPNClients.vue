<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn"
              class="p-2 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg transition-colors"
            >
              <svg class="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-blue-600 rounded-lg flex items-center justify-center">
                <UsersIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  OpenVPN Clients
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage OpenVPN client certificates and connections
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span class="inline-flex items-center rounded-md bg-indigo-50 dark:bg-indigo-900/30 px-2.5 py-1 text-xs font-medium text-indigo-700 dark:text-indigo-300 ring-1 ring-inset ring-indigo-700/10">
              OpenVPN
            </span>
            <button
              @click="openCreateModal"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-500"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" />
              Create Client
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Total Clients</p>
              <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">{{ stats.total }}</p>
            </div>
            <div class="p-2.5 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
              <UsersIcon class="h-7 w-7 text-blue-600 dark:text-blue-400" />
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Connected</p>
              <p class="mt-2 text-3xl font-bold text-green-600 dark:text-green-400">{{ stats.connected }}</p>
            </div>
            <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
              <svg class="h-7 w-7 text-green-600 dark:text-green-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Disconnected</p>
              <p class="mt-2 text-3xl font-bold text-gray-600 dark:text-gray-400">{{ stats.disconnected }}</p>
            </div>
            <div class="p-2.5 bg-gray-100 dark:bg-gray-700 rounded-lg">
              <svg class="h-7 w-7 text-gray-600 dark:text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Revoked</p>
              <p class="mt-2 text-3xl font-bold text-red-600 dark:text-red-400">{{ stats.revoked }}</p>
            </div>
            <div class="p-2.5 bg-red-100 dark:bg-red-900/30 rounded-lg">
              <svg class="h-7 w-7 text-red-600 dark:text-red-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
              </svg>
            </div>
          </div>
        </div>
      </div>

      <!-- Clients List -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Clients</h2>
        </div>

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-indigo-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">Loading clients...</p>
        </div>

        <div v-else-if="clients.length === 0" class="p-12 text-center">
          <UsersIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No clients</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">OpenVPN clients will appear here once created on an interface.</p>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Client Name</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Interface</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">IP Address</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Type</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Connection</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Status</th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="client in clients" :key="client.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                <td class="px-6 py-4 whitespace-nowrap">
                  <router-link :to="`/vpn/openvpn/clients/${client.id}`" class="text-sm font-medium text-indigo-600 dark:text-indigo-400 hover:text-indigo-900">
                    {{ client.client_name }}
                  </router-link>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 dark:text-gray-300">
                  {{ getInterfaceName(client.interface_id) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm font-mono text-gray-500 dark:text-gray-400">
                  {{ client.assigned_ip || client.virtual_address || '-' }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  {{ getClientTypeLabel(client.client_type) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="client.is_connected" class="inline-flex items-center gap-x-1.5">
                    <div class="flex-none rounded-full bg-green-500/20 p-1">
                      <div class="h-1.5 w-1.5 rounded-full bg-green-500"></div>
                    </div>
                    <p class="text-xs leading-5 text-green-700 dark:text-green-400">Connected</p>
                  </span>
                  <span v-else class="inline-flex items-center gap-x-1.5">
                    <div class="flex-none rounded-full bg-gray-500/20 p-1">
                      <div class="h-1.5 w-1.5 rounded-full bg-gray-500"></div>
                    </div>
                    <p class="text-xs leading-5 text-gray-700 dark:text-gray-400">Disconnected</p>
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="client.certificate_revoked" class="inline-flex items-center rounded-md bg-red-50 dark:bg-red-900/30 px-2 py-1 text-xs font-medium text-red-700 dark:text-red-300 ring-1 ring-inset ring-red-600/20">
                    Revoked
                  </span>
                  <span v-else class="inline-flex items-center rounded-md bg-green-50 dark:bg-green-900/30 px-2 py-1 text-xs font-medium text-green-700 dark:text-green-300 ring-1 ring-inset ring-green-600/20">
                    Valid
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                  <router-link :to="`/vpn/openvpn/clients/${client.id}`" class="text-indigo-600 hover:text-indigo-900 dark:text-indigo-400 dark:hover:text-indigo-300">
                    Manage
                  </router-link>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Create Client Modal -->
    <TransitionRoot appear :show="showCreateModal" as="template">
      <Dialog as="div" class="relative z-50" @close="closeCreateModal">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black/50 backdrop-blur-sm" />
        </TransitionChild>

        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 scale-95"
              enter-to="opacity-100 scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 scale-100"
              leave-to="opacity-0 scale-95"
            >
              <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-xl bg-white dark:bg-gray-800 shadow-2xl transition-all">
                <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
                  <div class="flex items-center justify-between">
                    <DialogTitle class="text-lg font-medium text-gray-900 dark:text-white">
                      Create OpenVPN Client
                    </DialogTitle>
                    <button @click="closeCreateModal" class="text-gray-400 hover:text-gray-500 dark:hover:text-gray-300">
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <form @submit.prevent="submitCreate" class="p-6 space-y-6">
                  <!-- Interface Selection -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Interface <span class="text-red-500">*</span>
                    </label>
                    <Listbox v-model="formData.interface_id" @update:modelValue="onInterfaceChange">
                      <div class="relative">
                        <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-700 py-2.5 pl-3 pr-10 text-left ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-blue-500 sm:text-sm">
                          <span :class="[formData.interface_id ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400']">
                            {{ selectedInterfaceLabel }}
                          </span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                          </span>
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-800 py-1 text-base shadow-lg ring-1 ring-black/5 dark:ring-gray-700 focus:outline-none sm:text-sm">
                            <ListboxOption
                              v-for="iface in interfaces"
                              :key="iface.id"
                              :value="iface.id"
                              v-slot="{ active, selected }"
                              as="template"
                            >
                              <li :class="[
                                active ? 'bg-blue-600 text-white' : 'text-gray-900 dark:text-gray-100',
                                'relative cursor-pointer select-none py-2 pl-10 pr-4'
                              ]">
                                <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">
                                  {{ iface.interface_name }}
                                  <span :class="[active ? 'text-blue-200' : 'text-gray-500 dark:text-gray-400']" class="ml-2 text-xs">
                                    {{ iface.server_network }} - {{ iface.status }}
                                  </span>
                                </span>
                                <span v-if="selected" :class="[active ? 'text-white' : 'text-blue-600']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                  <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                </span>
                              </li>
                            </ListboxOption>
                            <li v-if="interfaces.length === 0" class="relative cursor-default select-none py-2 px-4 text-gray-500 dark:text-gray-400">
                              No interfaces available. Create an OpenVPN interface first.
                            </li>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Select the OpenVPN interface for this client</p>
                  </div>

                  <!-- Client Name -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Client Name <span class="text-red-500">*</span>
                    </label>
                    <input
                      v-model="formData.client_name"
                      type="text"
                      required
                      placeholder="client-laptop"
                      class="w-full rounded-lg border-0 py-2.5 px-3 text-gray-900 dark:text-white bg-white dark:bg-gray-700 ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-500 sm:text-sm"
                    />
                  </div>

                  <!-- Client Type -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Client Type <span class="text-red-500">*</span>
                    </label>
                    <Listbox v-model="formData.client_type">
                      <div class="relative">
                        <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-700 py-2.5 pl-3 pr-10 text-left ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-blue-500 sm:text-sm">
                          <span class="flex items-center">
                            <component :is="getClientTypeIcon(formData.client_type)" class="h-5 w-5 text-gray-400 mr-2" />
                            <span class="text-gray-900 dark:text-white">{{ getClientTypeLabel(formData.client_type) }}</span>
                          </span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                          </span>
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-800 py-1 text-base shadow-lg ring-1 ring-black/5 dark:ring-gray-700 focus:outline-none sm:text-sm">
                            <ListboxOption
                              v-for="type in clientTypes"
                              :key="type.value"
                              :value="type.value"
                              v-slot="{ active, selected }"
                              as="template"
                            >
                              <li :class="[
                                active ? 'bg-blue-600 text-white' : 'text-gray-900 dark:text-gray-100',
                                'relative cursor-pointer select-none py-2 pl-10 pr-4'
                              ]">
                                <span class="flex items-center">
                                  <component :is="type.icon" :class="[active ? 'text-white' : 'text-gray-400', 'h-5 w-5 mr-2']" />
                                  <span :class="[selected ? 'font-medium' : 'font-normal']">{{ type.label }}</span>
                                </span>
                                <span v-if="selected" :class="[active ? 'text-white' : 'text-blue-600']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                  <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                </span>
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Network Configuration -->
                  <NetworkSelector
                    v-model:serverNetworks="formData.server_networks"
                    v-model:peerNetworks="formData.peer_networks"
                    serverLabel="Networks Behind Server"
                    peerLabel="Networks Behind Client"
                    serverHelpText="Networks this client can reach through the VPN server"
                    peerHelpText="Networks behind this client that the server can route to"
                  />

                  <!-- User Assignment -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      User ID
                    </label>
                    <input
                      v-model="formData.user_id"
                      type="text"
                      placeholder="user@example.com"
                      class="w-full rounded-lg border-0 py-2.5 px-3 text-gray-900 dark:text-white bg-white dark:bg-gray-700 ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-500 sm:text-sm"
                    />
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Optional: Assign to specific user</p>
                  </div>

                  <!-- IP Assignment -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Static IP Address
                    </label>
                    <input
                      v-model="formData.assigned_ip"
                      type="text"
                      placeholder="10.8.0.10"
                      class="w-full rounded-lg border-0 py-2.5 px-3 text-gray-900 dark:text-white bg-white dark:bg-gray-700 ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-500 sm:text-sm"
                    />
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Leave empty for dynamic IP assignment</p>
                  </div>

                  <!-- Certificate Settings -->
                  <div class="grid grid-cols-2 gap-4">
                    <!-- Certificate Validity with custom spinner -->
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                        Certificate Validity (days)
                      </label>
                      <div class="relative">
                        <input
                          v-model.number="formData.cert_validity_days"
                          type="text"
                          inputmode="numeric"
                          :max="maxCertValidityDays"
                          min="1"
                          placeholder="365"
                          class="w-full rounded-lg border-0 py-2.5 pl-3 pr-12 text-gray-900 dark:text-white bg-white dark:bg-gray-700 ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-500 sm:text-sm"
                          @input="validateCertDays"
                        />
                        <div class="absolute inset-y-0 right-0 flex flex-col border-l border-gray-300 dark:border-gray-600">
                          <button
                            type="button"
                            @click="incrementDays"
                            class="flex-1 flex items-center justify-center px-2 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-600 rounded-tr-lg transition-colors"
                          >
                            <ChevronUpIcon class="h-4 w-4" />
                          </button>
                          <button
                            type="button"
                            @click="decrementDays"
                            class="flex-1 flex items-center justify-center px-2 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-600 rounded-br-lg transition-colors border-t border-gray-300 dark:border-gray-600"
                          >
                            <ChevronDownIcon class="h-4 w-4" />
                          </button>
                        </div>
                      </div>
                      <p v-if="maxCertValidityDays && maxCertValidityDays < 3650" class="mt-1 text-xs text-amber-600 dark:text-amber-400">
                        Max {{ maxCertValidityDays }} days (CA limit)
                      </p>
                    </div>

                    <!-- Key Size -->
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                        Key Size
                      </label>
                      <Listbox v-model="formData.key_size">
                        <div class="relative">
                          <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-700 py-2.5 pl-3 pr-10 text-left ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-blue-500 sm:text-sm">
                            <span class="text-gray-900 dark:text-white">{{ formData.key_size }} bit</span>
                            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                              <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                            </span>
                          </ListboxButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
                            <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-800 py-1 text-base shadow-lg ring-1 ring-black/5 dark:ring-gray-700 focus:outline-none sm:text-sm">
                              <ListboxOption
                                v-for="size in keySizes"
                                :key="size.value"
                                :value="size.value"
                                v-slot="{ active, selected }"
                                as="template"
                              >
                                <li :class="[
                                  active ? 'bg-blue-600 text-white' : 'text-gray-900 dark:text-gray-100',
                                  'relative cursor-pointer select-none py-2 pl-10 pr-4'
                                ]">
                                  <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">
                                    {{ size.label }}
                                  </span>
                                  <span v-if="selected" :class="[active ? 'text-white' : 'text-blue-600']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                    <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                  </span>
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>
                  </div>

                  <!-- Actions -->
                  <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
                    <button
                      type="button"
                      @click="closeCreateModal"
                      class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="creating || !formData.interface_id"
                      class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-lg hover:bg-blue-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                    >
                      {{ creating ? 'Creating...' : 'Create Client' }}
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

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot,
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption
} from '@headlessui/vue'
import {
  UsersIcon,
  PlusIcon,
  XMarkIcon,
  CheckIcon,
  ChevronUpDownIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ComputerDesktopIcon,
  ServerIcon,
  DevicePhoneMobileIcon
} from '@heroicons/vue/24/outline'
import { getOpenVPNClients, getOpenVPNInterfaces, createOpenVPNClient } from '@/services/openvpnApi'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'

const loading = ref(true)
const clients = ref([])
const interfaces = ref([])
const showCreateModal = ref(false)
const creating = ref(false)

const formData = ref({
  interface_id: null,
  client_name: '',
  client_type: 'client',
  user_id: '',
  assigned_ip: '',
  server_networks: '',
  peer_networks: '',
  cert_validity_days: 365,
  key_size: 4096
})

const stats = ref({
  total: 0,
  connected: 0,
  disconnected: 0,
  revoked: 0
})

// Client type options
const clientTypes = [
  { value: 'client', label: 'Standard Client', icon: ComputerDesktopIcon },
  { value: 'server', label: 'Server-to-Server', icon: ServerIcon },
  { value: 'mobile', label: 'Mobile Device', icon: DevicePhoneMobileIcon }
]

// Key size options
const keySizes = [
  { value: 2048, label: '2048 bit' },
  { value: 3072, label: '3072 bit' },
  { value: 4096, label: '4096 bit (Recommended)' }
]

// Computed: Selected interface label
const selectedInterfaceLabel = computed(() => {
  if (!formData.value.interface_id) return 'Select interface...'
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface ? iface.interface_name : 'Select interface...'
})

// Computed: Selected interface object
const selectedInterface = computed(() => {
  return interfaces.value.find(i => i.id === formData.value.interface_id)
})

// Computed: Max certificate validity days based on CA
const maxCertValidityDays = computed(() => {
  if (!selectedInterface.value) return 3650 // Default 10 years
  // The CA's days_valid is typically stored with the interface or can be fetched
  // For now we'll use a reasonable default, but this should be fetched from the CA
  return selectedInterface.value.ca_days_valid || 3650
})

// Helper functions
const getClientTypeLabel = (type) => {
  const found = clientTypes.find(t => t.value === type)
  return found ? found.label : type
}

const getClientTypeIcon = (type) => {
  const found = clientTypes.find(t => t.value === type)
  return found ? found.icon : ComputerDesktopIcon
}

const getInterfaceName = (interfaceId) => {
  const iface = interfaces.value.find(i => i.id === interfaceId)
  return iface ? iface.interface_name : `Interface #${interfaceId}`
}

// Certificate days controls
const incrementDays = () => {
  const current = formData.value.cert_validity_days || 0
  const newValue = current + 30
  formData.value.cert_validity_days = Math.min(newValue, maxCertValidityDays.value)
}

const decrementDays = () => {
  const current = formData.value.cert_validity_days || 0
  formData.value.cert_validity_days = Math.max(current - 30, 1)
}

const validateCertDays = () => {
  if (formData.value.cert_validity_days > maxCertValidityDays.value) {
    formData.value.cert_validity_days = maxCertValidityDays.value
  }
  if (formData.value.cert_validity_days < 1) {
    formData.value.cert_validity_days = 1
  }
}

// When interface changes, validate cert days
const onInterfaceChange = () => {
  validateCertDays()
}

const loadClients = async () => {
  try {
    loading.value = true
    const response = await getOpenVPNClients()

    if (response && response.clients) {
      clients.value = response.clients || []
      stats.value.total = response.total || 0

      // Calculate stats
      stats.value.connected = clients.value.filter(c => c.is_connected).length
      stats.value.disconnected = clients.value.filter(c => !c.is_connected && !c.certificate_revoked).length
      stats.value.revoked = clients.value.filter(c => c.certificate_revoked).length
    }
  } catch (error) {
    console.error('Failed to load OpenVPN clients:', error)
  } finally {
    loading.value = false
  }
}

const loadInterfaces = async () => {
  try {
    const response = await getOpenVPNInterfaces()
    if (response && response.interfaces) {
      // Only show server interfaces (clients can only be created on server interfaces)
      interfaces.value = response.interfaces.filter(i => i.interface_type === 'server')
    }
  } catch (error) {
    console.error('Failed to load OpenVPN interfaces:', error)
  }
}

const openCreateModal = async () => {
  // Load interfaces when opening modal
  await loadInterfaces()
  showCreateModal.value = true
}

const closeCreateModal = () => {
  showCreateModal.value = false
  // Reset form
  formData.value = {
    interface_id: null,
    client_name: '',
    client_type: 'client',
    user_id: '',
    assigned_ip: '',
    server_networks: '',
    peer_networks: '',
    cert_validity_days: 365,
    key_size: 4096
  }
}

const submitCreate = async () => {
  if (!formData.value.interface_id) {
    alert('Please select an interface')
    return
  }

  try {
    creating.value = true

    // Map server_networks and peer_networks to OpenVPN API format
    const payload = {
      client_name: formData.value.client_name,
      client_type: formData.value.client_type,
      user_id: formData.value.user_id || undefined,
      assigned_ip: formData.value.assigned_ip || undefined,
      cert_validity_days: formData.value.cert_validity_days,
      key_size: formData.value.key_size,
      push_routes: formData.value.server_networks
        ? formData.value.server_networks.split(',').map(n => n.trim()).filter(n => n)
        : [],
      iroutes: formData.value.peer_networks
        ? formData.value.peer_networks.split(',').map(n => n.trim()).filter(n => n)
        : []
    }

    await createOpenVPNClient(formData.value.interface_id, payload)

    // Success - reload clients and close modal
    await loadClients()
    closeCreateModal()
  } catch (error) {
    console.error('Failed to create OpenVPN client:', error)
    alert('Failed to create client: ' + (error.message || 'Unknown error'))
  } finally {
    creating.value = false
  }
}

onMounted(() => {
  loadClients()
})
</script>
