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
              <div class="w-10 h-10 bg-secondary-600 rounded-lg flex items-center justify-center">
                <svg class="w-6 h-6 text-white" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z" />
                </svg>
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  PKI Management
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage Certificate Authorities and PKI infrastructure
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-2.5 py-1 text-xs font-medium text-primary-700 dark:text-primary-300 ring-1 ring-inset ring-primary-700/10">
              OpenVPN
            </span>
            <button
              @click="openCreateModal"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-secondary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-secondary-500"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" />
              Create CA
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Certificate Authorities</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.total }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                  <svg class="h-7 w-7 text-secondary-600 dark:text-secondary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z" />
                  </svg>
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
        </div>

        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Certificates Issued</p>
                <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ stats.issued }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <svg class="h-7 w-7 text-success-600 dark:text-success-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
        </div>

        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Revoked</p>
                <p class="mt-3 text-4xl font-bold text-error-600 dark:text-error-400 tabular-nums leading-tight">{{ stats.revoked }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                  <svg class="h-7 w-7 text-error-600 dark:text-error-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                  </svg>
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-gradient-to-r from-error-500 to-error-600"></div>
        </div>
      </div>

      <!-- CAs Table -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 overflow-hidden">
        <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Certificate Authorities</h2>
        </div>

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-secondary-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">Loading CAs...</p>
        </div>

        <div v-else-if="cas.length === 0" class="p-12 text-center">
          <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z" />
          </svg>
          <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No Certificate Authorities</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Get started by creating a new CA.</p>
          <div class="mt-6">
            <button
              @click="openCreateModal"
              class="inline-flex items-center rounded-md bg-secondary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-secondary-500"
            >
              <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
              Create CA
            </button>
          </div>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('name')" class="group inline-flex">
                    CA Name
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('agent_id')" class="group inline-flex">
                    Agent
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('key_size')" class="group inline-flex">
                    Key Size
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'key_size' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'key_size' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('ca_serial')" class="group inline-flex">
                    Serial
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'ca_serial' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'ca_serial' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('certificates_issued')" class="group inline-flex">
                    Issued
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'certificates_issued' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'certificates_issued' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="ca in sortedCAs" :key="ca.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                <td class="px-6 py-4 whitespace-nowrap">
                  <router-link
                    :to="`/vpn/openvpn/pki/cas/${ca.id}`"
                    class="text-sm font-medium text-primary-600 dark:text-primary-400 hover:text-primary-900 hover:underline"
                  >
                    {{ ca.name }}
                  </router-link>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 dark:text-gray-300">
                  {{ ca.agent_id }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 dark:text-gray-300">
                  {{ ca.key_size }} bit
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  #{{ ca.ca_serial }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 dark:text-gray-300">
                  {{ ca.certificates_issued || 0 }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm">
                  <button
                    @click="openCADetail(ca)"
                    class="p-1.5 text-gray-400 hover:text-primary-600 dark:hover:text-primary-400 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-md transition-colors"
                    title="Quick View"
                  >
                    <EyeIcon class="h-5 w-5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Create CA Modal -->
    <div v-if="showCreateModal" class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center z-50 p-4">
      <div class="bg-white dark:bg-gray-800 rounded-lg max-w-2xl w-full mx-4 max-h-[90vh] overflow-y-auto">
        <div class="sticky top-0 bg-white dark:bg-gray-800 px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">Create Certificate Authority</h3>
            <button @click="closeCreateModal" class="text-gray-400 hover:text-gray-500">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
        </div>

        <form @submit.prevent="submitCreate" class="p-6 space-y-6">
          <!-- Agent Selection -->
          <Listbox v-model="selectedAgent" as="div">
            <ListboxLabel class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Agent <span class="text-error-500">*</span>
            </ListboxLabel>
            <div class="relative">
              <ListboxButton class="relative w-full cursor-pointer rounded-md bg-white dark:bg-gray-700 py-2 pl-3 pr-10 text-left text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-secondary-500 sm:text-sm sm:leading-6">
                <span class="block truncate">{{ selectedAgent || 'Select agent...' }}</span>
                <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                  <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                </span>
              </ListboxButton>
              <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                  <ListboxOption v-for="agent in availableAgents" :key="agent" :value="agent" v-slot="{ active, selected }">
                    <li :class="[active ? 'bg-secondary-600 text-white' : 'text-gray-900 dark:text-white', 'relative cursor-pointer select-none py-2 pl-3 pr-9']">
                      <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ agent }}</span>
                      <span v-if="selected" :class="[active ? 'text-white' : 'text-secondary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                        <CheckIcon class="h-5 w-5" aria-hidden="true" />
                      </span>
                    </li>
                  </ListboxOption>
                </ListboxOptions>
              </transition>
            </div>
          </Listbox>

          <!-- CA Name -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              CA Name <span class="text-error-500">*</span>
            </label>
            <input
              v-model="formData.name"
              type="text"
              required
              placeholder="Privycs OpenVPN CA"
              class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-secondary-500 focus:ring-secondary-500"
            />
          </div>

          <!-- Organization Details -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Organization
              </label>
              <input
                v-model="formData.organization"
                type="text"
                placeholder="Privycs Inc"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-secondary-500 focus:ring-secondary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Organizational Unit
              </label>
              <input
                v-model="formData.organizational_unit"
                type="text"
                placeholder="IT Security"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-secondary-500 focus:ring-secondary-500"
              />
            </div>
          </div>

          <!-- Location -->
          <div class="grid grid-cols-3 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Country
              </label>
              <input
                v-model="formData.country"
                type="text"
                maxlength="2"
                placeholder="US"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-secondary-500 focus:ring-secondary-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">2-letter code</p>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                State/Province
              </label>
              <input
                v-model="formData.state"
                type="text"
                placeholder="California"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-secondary-500 focus:ring-secondary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                City
              </label>
              <input
                v-model="formData.city"
                type="text"
                placeholder="San Francisco"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-secondary-500 focus:ring-secondary-500"
              />
            </div>
          </div>

          <!-- Email -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Email
            </label>
            <input
              v-model="formData.email"
              type="email"
              placeholder="admin@privycs.com"
              class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-secondary-500 focus:ring-secondary-500"
            />
          </div>

          <!-- Key Settings -->
          <div class="grid grid-cols-2 gap-4">
            <Listbox v-model="selectedKeySize" as="div">
              <ListboxLabel class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Key Size <span class="text-error-500">*</span>
              </ListboxLabel>
              <div class="relative">
                <ListboxButton class="relative w-full cursor-pointer rounded-md bg-white dark:bg-gray-700 py-2 pl-3 pr-10 text-left text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-secondary-500 sm:text-sm sm:leading-6">
                  <span class="block truncate">{{ selectedKeySize.label }}</span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                  </span>
                </ListboxButton>
                <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                  <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <ListboxOption v-for="option in keySizeOptions" :key="option.value" :value="option" v-slot="{ active, selected }">
                      <li :class="[active ? 'bg-secondary-600 text-white' : 'text-gray-900 dark:text-white', 'relative cursor-pointer select-none py-2 pl-3 pr-9']">
                        <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ option.label }}</span>
                        <span v-if="selected" :class="[active ? 'text-white' : 'text-secondary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" aria-hidden="true" />
                        </span>
                      </li>
                    </ListboxOption>
                  </ListboxOptions>
                </transition>
              </div>
            </Listbox>
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Validity (days) <span class="text-error-500">*</span>
              </label>
              <input
                v-model.number="formData.validity_days"
                type="number"
                required
                min="1"
                placeholder="3650"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-secondary-500 focus:ring-secondary-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Default: 10 years</p>
            </div>
          </div>

          <!-- Actions -->
          <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
            <button
              type="button"
              @click="closeCreateModal"
              class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
            >
              Cancel
            </button>
            <button
              type="submit"
              :disabled="creating || !formData.name || !formData.agent_id"
              class="px-4 py-2 text-sm font-medium text-white bg-secondary-600 rounded-md hover:bg-secondary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ creating ? 'Creating CA...' : 'Create CA' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- CA Detail Modal -->
    <TransitionRoot as="template" :show="showDetailModal && !!selectedCA">
      <Dialog class="relative z-50" @close="closeCADetail">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl border border-gray-200 dark:border-gray-700">
                <!-- Header -->
                <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
                  <DialogTitle as="h3" class="text-lg font-semibold text-gray-900 dark:text-white">
                    {{ selectedCA?.name }}
                  </DialogTitle>
                  <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Certificate Authority Details</p>
                </div>

                <!-- Content -->
                <div class="px-6 py-5 space-y-6 max-h-[60vh] overflow-y-auto">
                  <!-- Basic Information -->
                  <div>
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">Basic Information</h4>
                    <dl class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2">
                      <div>
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">CA Name</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA?.name }}</dd>
                      </div>
                      <div>
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Agent ID</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA?.agent_id }}</dd>
                      </div>
                      <div>
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Serial Number</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300 font-mono">#{{ selectedCA?.ca_serial }}</dd>
                      </div>
                      <div>
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Key Size</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA?.key_size }} bit</dd>
                      </div>
                      <div v-if="selectedCA?.key_algorithm">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Algorithm</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA.key_algorithm }}</dd>
                      </div>
                      <div v-if="selectedCA?.digest_algorithm">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Digest</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA.digest_algorithm }}</dd>
                      </div>
                    </dl>
                  </div>

                  <!-- Certificate Statistics -->
                  <div>
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">Certificate Statistics</h4>
                    <div v-if="loadingStats" class="flex items-center justify-center py-4">
                      <div class="h-5 w-5 animate-spin rounded-full border-2 border-secondary-600 border-r-transparent"></div>
                      <span class="ml-2 text-sm text-gray-500 dark:text-gray-400">Loading statistics...</span>
                    </div>
                    <dl v-else class="grid grid-cols-2 gap-4 sm:grid-cols-4">
                      <div class="bg-info-50 dark:bg-info-900/20 rounded-lg p-3 text-center">
                        <dt class="text-xs font-medium text-info-600 dark:text-info-400">Interfaces</dt>
                        <dd class="mt-1 text-xl font-semibold text-info-700 dark:text-info-300">{{ caStats.interfaces }}</dd>
                      </div>
                      <div class="bg-success-50 dark:bg-success-900/20 rounded-lg p-3 text-center">
                        <dt class="text-xs font-medium text-success-600 dark:text-success-400">Clients Issued</dt>
                        <dd class="mt-1 text-xl font-semibold text-success-700 dark:text-success-300">{{ caStats.clientsIssued }}</dd>
                      </div>
                      <div class="bg-success-50 dark:bg-success-900/20 rounded-lg p-3 text-center">
                        <dt class="text-xs font-medium text-success-600 dark:text-success-400">Active</dt>
                        <dd class="mt-1 text-xl font-semibold text-success-700 dark:text-success-300">{{ caStats.clientsActive }}</dd>
                      </div>
                      <div class="bg-error-50 dark:bg-error-900/20 rounded-lg p-3 text-center">
                        <dt class="text-xs font-medium text-error-600 dark:text-error-400">Revoked</dt>
                        <dd class="mt-1 text-xl font-semibold text-error-700 dark:text-error-300">{{ caStats.clientsRevoked }}</dd>
                      </div>
                    </dl>
                  </div>

                  <!-- Organization Details -->
                  <div v-if="selectedCA?.organization || selectedCA?.country">
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">Organization</h4>
                    <dl class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2">
                      <div v-if="selectedCA?.organization">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Organization</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA.organization }}</dd>
                      </div>
                      <div v-if="selectedCA?.organizational_unit">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Organizational Unit</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA.organizational_unit }}</dd>
                      </div>
                      <div v-if="selectedCA?.country">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Country</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA.country }}</dd>
                      </div>
                      <div v-if="selectedCA?.state">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">State/Province</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA.state }}</dd>
                      </div>
                      <div v-if="selectedCA?.locality">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">City/Locality</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA.locality }}</dd>
                      </div>
                      <div v-if="selectedCA?.email">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Email</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ selectedCA.email }}</dd>
                      </div>
                    </dl>
                  </div>

                  <!-- Validity Period -->
                  <div>
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">Validity Period</h4>
                    <dl class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2">
                      <div v-if="selectedCA?.not_before">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Valid From</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ new Date(selectedCA.not_before).toLocaleString() }}</dd>
                      </div>
                      <div v-if="selectedCA?.not_after">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Valid Until</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ new Date(selectedCA.not_after).toLocaleString() }}</dd>
                      </div>
                      <div v-if="selectedCA?.created_at">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Created At</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ new Date(selectedCA.created_at).toLocaleString() }}</dd>
                      </div>
                      <div v-if="selectedCA?.updated_at">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Last Updated</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ new Date(selectedCA.updated_at).toLocaleString() }}</dd>
                      </div>
                    </dl>
                  </div>

                  <!-- File Paths -->
                  <div v-if="selectedCA?.ca_cert_path || selectedCA?.ca_key_path">
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">File Locations</h4>
                    <dl class="grid grid-cols-1 gap-y-3">
                      <div v-if="selectedCA?.ca_cert_path">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Certificate Path</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300 font-mono bg-gray-100 dark:bg-gray-700 p-2 rounded">{{ selectedCA.ca_cert_path }}</dd>
                      </div>
                      <div v-if="selectedCA?.ca_key_path">
                        <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Private Key Path</dt>
                        <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300 font-mono bg-gray-100 dark:bg-gray-700 p-2 rounded">{{ selectedCA.ca_key_path }}</dd>
                      </div>
                    </dl>
                  </div>
                </div>

                <!-- Footer -->
                <div class="px-6 pb-6 pt-2 sm:flex sm:flex-row-reverse sm:gap-3">
                  <button
                    type="button"
                    @click="closeCADetail"
                    class="inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-4 py-2 text-sm font-semibold text-gray-900 dark:text-gray-100 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:w-auto transition-colors"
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
import { ref, computed, onMounted } from 'vue'
import { PlusIcon, XMarkIcon, EyeIcon } from '@heroicons/vue/24/outline'
import { ChevronUpDownIcon, CheckIcon, ChevronDownIcon, ChevronUpIcon } from '@heroicons/vue/20/solid'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Listbox, ListboxButton, ListboxOptions, ListboxOption, ListboxLabel } from '@headlessui/vue'
import { getOpenVPNCAs, createOpenVPNCA, getOpenVPNInterfaces, getOpenVPNClients } from '@/services/openvpnApi'
import { useToast } from '@/composables/useToast'

const { showToast } = useToast()

const loading = ref(true)
const cas = ref([])
const showCreateModal = ref(false)
const showDetailModal = ref(false)
const selectedCA = ref(null)
const creating = ref(false)
const availableAgents = ref([])
const sortColumn = ref(null)
const sortOrder = ref(null)

// CA Detail Statistics
const loadingStats = ref(false)
const caStats = ref({
  interfaces: 0,
  clientsIssued: 0,
  clientsRevoked: 0,
  clientsActive: 0
})

const formData = ref({
  agent_id: '',
  name: '',
  organization: '',
  organizational_unit: '',
  country: '',
  state: '',
  city: '',
  email: '',
  key_size: 4096,
  validity_days: 3650
})

// Computed stats from CA data
const stats = computed(() => {
  const total = cas.value.length
  // Count CAs with certificates_issued > 0 (if available)
  const issued = cas.value.reduce((sum, ca) => sum + (ca.certificates_issued || 0), 0)
  // Count CAs with certificates_revoked > 0 (if available)
  const revoked = cas.value.reduce((sum, ca) => sum + (ca.certificates_revoked || 0), 0)

  return {
    total,
    issued,
    revoked
  }
})

// Sorted CAs
const sortedCAs = computed(() => {
  let sorted = [...cas.value]

  if (sortColumn.value && sortOrder.value) {
    sorted.sort((a, b) => {
      const aVal = a[sortColumn.value]
      const bVal = b[sortColumn.value]

      if (aVal === null || aVal === undefined) return 1
      if (bVal === null || bVal === undefined) return -1

      if (typeof aVal === 'string' && typeof bVal === 'string') {
        return sortOrder.value === 'asc'
          ? aVal.localeCompare(bVal)
          : bVal.localeCompare(aVal)
      }

      if (typeof aVal === 'number' && typeof bVal === 'number') {
        return sortOrder.value === 'asc' ? aVal - bVal : bVal - aVal
      }

      return 0
    })
  }

  return sorted
})

// Sort function
const sortBy = (column) => {
  if (sortColumn.value === column) {
    // Same column clicked: cycle through states
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      // Third click: clear sorting
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// Key size options
const keySizeOptions = [
  { value: 2048, label: '2048 bit' },
  { value: 3072, label: '3072 bit' },
  { value: 4096, label: '4096 bit (recommended)' }
]

const selectedKeySize = computed({
  get: () => keySizeOptions.find(opt => opt.value === formData.value.key_size) || keySizeOptions[2],
  set: (option) => { formData.value.key_size = option.value }
})

const selectedAgent = computed({
  get: () => formData.value.agent_id,
  set: (agentId) => { formData.value.agent_id = agentId }
})

const loadCAs = async () => {
  try {
    loading.value = true
    const response = await getOpenVPNCAs()

    // API returns { cas: [...], total: X }
    if (response && response.cas) {
      cas.value = response.cas || []
    } else if (response && Array.isArray(response)) {
      // Fallback if API returns array directly
      cas.value = response
    }
  } catch (error) {
    console.error('Failed to load OpenVPN CAs:', error)
    showToast('Failed to load Certificate Authorities', 'error')
  } finally {
    loading.value = false
  }
}

// Load available agents from interfaces
const loadAvailableAgents = async () => {
  try {
    const response = await getOpenVPNInterfaces()
    const interfaces = response.data || response || []
    const agents = new Set(interfaces.map(iface => iface.agent_id).filter(Boolean))
    availableAgents.value = Array.from(agents).sort()

    // If no agents, add default
    if (availableAgents.value.length === 0) {
      availableAgents.value = ['agent-privycs-dev']
    }
  } catch (error) {
    console.error('Failed to load agents:', error)
    // Fallback to default agent
    availableAgents.value = ['agent-privycs-dev']
  }
}

const closeCreateModal = () => {
  showCreateModal.value = false
  // Reset form
  formData.value = {
    agent_id: '',
    name: '',
    organization: '',
    organizational_unit: '',
    country: '',
    state: '',
    city: '',
    email: '',
    key_size: 4096,
    validity_days: 3650
  }
}

const openCreateModal = () => {
  showCreateModal.value = true
  loadAvailableAgents()
}

const openCADetail = async (ca) => {
  selectedCA.value = ca
  showDetailModal.value = true
  // Reset and load statistics
  caStats.value = { interfaces: 0, clientsIssued: 0, clientsRevoked: 0, clientsActive: 0 }
  await loadCAStatistics(ca.id)
}

const closeCADetail = () => {
  showDetailModal.value = false
  selectedCA.value = null
  caStats.value = { interfaces: 0, clientsIssued: 0, clientsRevoked: 0, clientsActive: 0 }
}

// Load statistics for a specific CA (interfaces and client certificates)
const loadCAStatistics = async (caId) => {
  try {
    loadingStats.value = true

    // Get all interfaces
    const interfacesResponse = await getOpenVPNInterfaces()
    const allInterfaces = interfacesResponse.data?.interfaces || interfacesResponse.interfaces || interfacesResponse.data || []

    // Filter interfaces using this CA
    const caInterfaces = allInterfaces.filter(iface => iface.ca_id === parseInt(caId))
    caStats.value.interfaces = caInterfaces.length

    // Get all clients for interfaces using this CA
    let totalIssued = 0
    let totalRevoked = 0

    for (const iface of caInterfaces) {
      try {
        const clientsResponse = await getOpenVPNClients({ interface_id: iface.id })
        const clients = clientsResponse.data?.clients || clientsResponse.clients || []

        totalIssued += clients.length
        totalRevoked += clients.filter(c => c.certificate_revoked).length
      } catch (err) {
        console.warn(`Failed to load clients for interface ${iface.id}:`, err)
      }
    }

    caStats.value.clientsIssued = totalIssued
    caStats.value.clientsRevoked = totalRevoked
    caStats.value.clientsActive = totalIssued - totalRevoked

  } catch (error) {
    console.error('Failed to load CA statistics:', error)
  } finally {
    loadingStats.value = false
  }
}

const submitCreate = async () => {
  try {
    creating.value = true

    // Prepare data (remove empty optional fields)
    const data = {
      agent_id: formData.value.agent_id,
      name: formData.value.name,
      key_size: formData.value.key_size,
      days_valid: formData.value.validity_days
    }

    if (formData.value.organization) data.organization = formData.value.organization
    if (formData.value.organizational_unit) data.organizational_unit = formData.value.organizational_unit
    if (formData.value.country) data.country = formData.value.country
    if (formData.value.state) data.state = formData.value.state
    if (formData.value.city) data.locality = formData.value.city
    if (formData.value.email) data.email = formData.value.email

    await createOpenVPNCA(data)

    showToast(`CA "${data.name}" created successfully`, 'success')

    // Reload CAs and close modal
    await loadCAs()
    closeCreateModal()
  } catch (error) {
    console.error('Failed to create OpenVPN CA:', error)
    showToast(error.message || 'Failed to create Certificate Authority', 'error')
  } finally {
    creating.value = false
  }
}

onMounted(() => {
  loadCAs()
})
</script>
