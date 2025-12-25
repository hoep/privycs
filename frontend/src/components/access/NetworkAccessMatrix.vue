<template>
  <div>
    <!-- Stats Overview Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Total Grants -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Grants</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.total }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <ShieldCheckIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">All network access grants</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
      </div>

      <!-- Active Grants -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active Grants</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.active }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Currently active grants</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
      </div>

      <!-- Expiring Soon -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Expiring Soon</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.expiring }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <ClockIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Grants expiring within 7 days</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
      </div>

      <!-- Protected Networks -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Protected Networks</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.networks }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <GlobeAltIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Networks with access grants</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
      </div>
    </div>

    <!-- Filter Bar with Grant Access Button -->
    <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
      <div class="flex items-center space-x-2 flex-wrap gap-2">
        <!-- Search -->
        <div class="relative">
          <input
            type="text"
            v-model="filters.search"
            placeholder="Search users, networks..."
            class="block w-64 rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-success-600 sm:text-sm sm:leading-6 bg-surface dark:bg-gray-800 dark:text-white"
          />
          <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
            <MagnifyingGlassIcon class="h-5 w-5 text-text-secondary" />
          </div>
        </div>

        <!-- User Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
            {{ selectedUserName || 'All Users' }}
            <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-64 origin-top-right rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 max-h-64 overflow-y-auto">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.user_id = null" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UsersIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    All Users
                  </button>
                </MenuItem>
                <MenuItem v-for="user in users" :key="user.id" v-slot="{ active }">
                  <button @click="filters.user_id = user.id" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UserIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    {{ user.email }}
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Network Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
            {{ selectedNetworkName || 'All Networks' }}
            <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-64 origin-top-right rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 max-h-64 overflow-y-auto">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.network_id = null" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <GlobeAltIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    All Networks
                  </button>
                </MenuItem>
                <MenuItem v-for="network in networks" :key="network.id" v-slot="{ active }">
                  <button @click="filters.network_id = network.id" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <GlobeAltIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    {{ network.name }} ({{ network.cidr }})
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Access Type Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
            {{ filters.access_type ? formatAccessType(filters.access_type) : 'All Access Types' }}
            <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.access_type = null" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    All Access Types
                  </button>
                </MenuItem>
                <MenuItem v-for="type in accessTypes" :key="type.value" v-slot="{ active }">
                  <button @click="filters.access_type = type.value" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    {{ type.label }}
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>
      </div>

      <!-- Grant Access Button -->
      <button
        @click="openGrantModal"
        class="inline-flex items-center gap-x-1.5 rounded-md bg-success-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-success-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-success-600"
      >
        <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
        Grant Access
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="mt-8 pb-12">
      <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
        <div class="px-4 py-12 text-center bg-surface">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-success-600 border-r-transparent"></div>
          <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading access grants...</p>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="mt-8 pb-12">
      <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
        <div class="px-4 py-12 text-center bg-surface">
          <p class="text-sm text-error-600 dark:text-error-400">{{ error }}</p>
          <button
            @click="fetchData"
            class="mt-4 inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-success-600 hover:bg-success-700"
          >
            Retry
          </button>
        </div>
      </div>
    </div>

    <!-- Access Grants Table -->
    <div v-else-if="filteredGrants.length === 0" class="mt-8 pb-12">
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="px-4 py-12 text-center">
          <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No access grants</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Get started by granting network access to users.</p>
          <div class="mt-6">
            <button
              @click="openGrantModal"
              class="inline-flex items-center rounded-md bg-success-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-success-500"
            >
              <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
              Grant Access
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Table View -->
    <div v-else class="mt-8 bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
      <div class="p-6 border-b border-gray-200 dark:border-gray-700">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Access Control Matrix</h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Manage network access permissions for users and groups</p>
          </div>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-gray-50 dark:bg-gray-900/50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                <button @click="sortBy('subject')" class="group inline-flex">
                  Subject
                  <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                    <ChevronDownIcon v-if="sortColumn === 'subject' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'subject' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                <button @click="sortBy('object')" class="group inline-flex">
                  Object
                  <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                    <ChevronDownIcon v-if="sortColumn === 'object' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'object' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                <button @click="sortBy('access_type')" class="group inline-flex">
                  Access Type
                  <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                    <ChevronDownIcon v-if="sortColumn === 'access_type' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'access_type' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                <button @click="sortBy('priority')" class="group inline-flex">
                  Priority
                  <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                    <ChevronDownIcon v-if="sortColumn === 'priority' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'priority' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Status</th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Actions</th>
            </tr>
          </thead>
          <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                <tr v-for="grant in filteredGrants" :key="grant.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center">
                      <div class="flex-shrink-0 h-8 w-8 bg-gray-200 dark:bg-gray-700 rounded-full flex items-center justify-center">
                        <component :is="grant.grant_source === 'user_group' ? UserGroupIcon : UserIcon" class="h-4 w-4 text-gray-600 dark:text-gray-300" />
                      </div>
                      <div class="ml-3">
                        <div class="text-sm font-medium text-gray-900 dark:text-white">
                          {{ grant.grant_source === 'user_group' ? grant.group_name : (grant.user_email || 'Unknown') }}
                        </div>
                        <div class="text-gray-500 dark:text-gray-400 text-xs">
                          {{ grant.grant_source === 'user_group' ? 'User Group' : 'Individual User' }}
                        </div>
                      </div>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <div class="flex items-center">
                      <component :is="grant.grant_target === 'network_group' ? Square3Stack3DIcon : GlobeAltIcon" class="h-4 w-4 mr-2" :class="grant.grant_target === 'network_group' ? 'text-info-600 dark:text-info-400' : 'text-gray-600 dark:text-gray-300'" />
                      <div>
                        <div class="text-sm font-medium text-gray-900 dark:text-white">
                          {{ grant.grant_target === 'network_group' ? grant.network_group : (grant.network_name || 'All Networks') }}
                        </div>
                        <div class="text-gray-500 dark:text-gray-400 text-xs">
                          {{ grant.grant_target === 'network_group' ? 'Network Group' : (grant.network_cidr || 'All Networks') }}
                        </div>
                      </div>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span :class="[
                      'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium',
                      getAccessTypeBadgeClass(grant.access_type)
                    ]">
                      {{ formatAccessType(grant.access_type) }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span :class="[
                      'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium',
                      grant.is_active ? 'bg-success-50 text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-500/10 dark:text-success-400 dark:ring-success-500/20' : 'bg-gray-50 text-gray-700 ring-1 ring-inset ring-gray-600/20 dark:bg-gray-500/10 dark:text-gray-400 dark:ring-gray-500/20'
                    ]">
                      {{ grant.is_active ? 'Active' : 'Inactive' }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-400">
                    {{ grant.expires_at ? formatDate(grant.expires_at) : 'Never' }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <button
                      @click="revokeAccess(grant)"
                      class="text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300"
                    >
                      Revoke
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

    <!-- Grant Access Modal - Enhanced with Headless UI -->
    <div v-if="showGrantModal" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex min-h-screen items-center justify-center p-4">
        <div class="fixed inset-0 bg-black bg-opacity-50" @click="closeGrantModal"></div>
        <div class="relative bg-white dark:bg-gray-800 rounded-lg p-6 w-full max-w-md shadow-xl">
          <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Grant Network Access</h3>

          <form @submit.prevent="saveGrant" class="space-y-4">
            <!-- Grant Type Selection -->
            <div>
              <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">Grant To</label>
              <Menu as="div" class="relative mt-1">
                <MenuButton class="relative w-full cursor-default rounded-md bg-white dark:bg-gray-700 py-1.5 pl-3 pr-10 text-left text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="flex items-center">
                    <component :is="grantForm.grant_type === 'user' ? UserIcon : UserGroupIcon" class="h-5 w-5 flex-shrink-0 text-gray-500 dark:text-gray-400" />
                    <span class="ml-3 block truncate">{{ selectedGrantTypeLabel }}</span>
                  </span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-gray-500 dark:text-gray-400" />
                  </span>
                </MenuButton>

                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <MenuItem v-slot="{ active }" v-for="type in grantTypes" :key="type.value">
                      <button
                        type="button"
                        @click="grantForm.grant_type = type.value"
                        :class="[
                          active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                          'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                        ]"
                      >
                        <div class="flex items-center">
                          <component :is="type.value === 'user' ? UserIcon : UserGroupIcon" :class="[active ? 'text-white' : 'text-gray-500 dark:text-gray-400', 'h-5 w-5 flex-shrink-0']" />
                          <span :class="[grantForm.grant_type === type.value ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                            {{ type.label }}
                          </span>
                        </div>

                        <span v-if="grantForm.grant_type === type.value" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
            </div>

            <!-- User Selection (if grant_type === 'user') -->
            <div v-if="grantForm.grant_type === 'user'">
              <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">User</label>
              <Menu as="div" class="relative mt-1">
                <MenuButton class="relative w-full cursor-default rounded-md bg-white dark:bg-gray-700 py-1.5 pl-3 pr-10 text-left text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="flex items-center">
                    <UserIcon class="h-5 w-5 flex-shrink-0 text-gray-500 dark:text-gray-400" />
                    <span class="ml-3 block truncate">{{ selectedGrantUserLabel }}</span>
                  </span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-gray-500 dark:text-gray-400" />
                  </span>
                </MenuButton>

                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <MenuItem v-slot="{ active }" v-for="user in users" :key="user.id">
                      <button
                        type="button"
                        @click="grantForm.user_id = user.id"
                        :class="[
                          active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                          'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                        ]"
                      >
                        <div class="flex items-center">
                          <UserIcon :class="[active ? 'text-white' : 'text-gray-500 dark:text-gray-400', 'h-5 w-5 flex-shrink-0']" />
                          <div class="ml-3 flex-1 min-w-0">
                            <span :class="[grantForm.user_id === user.id ? 'font-semibold' : 'font-normal', 'block truncate']">
                              {{ user.email }}
                            </span>
                            <span v-if="user.first_name && user.last_name" class="text-xs opacity-75 truncate block">
                              {{ user.first_name }} {{ user.last_name }}
                            </span>
                          </div>
                        </div>

                        <span v-if="grantForm.user_id === user.id" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
            </div>

            <!-- Group Selection (if grant_type === 'group') -->
            <div v-else>
              <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">User Group</label>
              <Menu as="div" class="relative mt-1">
                <MenuButton class="relative w-full cursor-default rounded-md bg-white dark:bg-gray-700 py-1.5 pl-3 pr-10 text-left text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="flex items-center">
                    <UserGroupIcon class="h-5 w-5 flex-shrink-0 text-gray-500 dark:text-gray-400" />
                    <span class="ml-3 block truncate">{{ selectedGrantGroupLabel }}</span>
                  </span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-gray-500 dark:text-gray-400" />
                  </span>
                </MenuButton>

                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <MenuItem v-slot="{ active }" v-for="group in userGroups" :key="group.id">
                      <button
                        type="button"
                        @click="grantForm.group_id = group.id"
                        :class="[
                          active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                          'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                        ]"
                      >
                        <div class="flex items-center">
                          <UserGroupIcon :class="[active ? 'text-white' : 'text-gray-500 dark:text-gray-400', 'h-5 w-5 flex-shrink-0']" />
                          <div class="ml-3 flex-1 min-w-0">
                            <span :class="[grantForm.group_id === group.id ? 'font-semibold' : 'font-normal', 'block truncate']">
                              {{ group.group_name || group.name }}
                            </span>
                            <span v-if="group.description" class="text-xs opacity-75 truncate block">
                              {{ group.description }}
                            </span>
                          </div>
                        </div>

                        <span v-if="grantForm.group_id === group.id" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
            </div>

            <!-- Network Target Type Selection -->
            <div>
              <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">Target Type</label>
              <Menu as="div" class="relative mt-1">
                <MenuButton class="relative w-full cursor-default rounded-md bg-white dark:bg-gray-700 py-1.5 pl-3 pr-10 text-left text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="flex items-center">
                    <component :is="grantForm.network_target_type === 'network' ? GlobeAltIcon : Square3Stack3DIcon" class="h-5 w-5 flex-shrink-0 text-gray-500 dark:text-gray-400" />
                    <span class="ml-3 block truncate">{{ selectedNetworkTargetTypeLabel }}</span>
                  </span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-gray-500 dark:text-gray-400" />
                  </span>
                </MenuButton>

                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <MenuItem v-slot="{ active }" v-for="type in networkTargetTypes" :key="type.value">
                      <button
                        type="button"
                        @click="grantForm.network_target_type = type.value"
                        :class="[
                          active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                          'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                        ]"
                      >
                        <div class="flex items-center">
                          <component :is="type.value === 'network' ? GlobeAltIcon : Square3Stack3DIcon" :class="[active ? 'text-white' : 'text-gray-500 dark:text-gray-400', 'h-5 w-5 flex-shrink-0']" />
                          <span :class="[grantForm.network_target_type === type.value ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                            {{ type.label }}
                          </span>
                        </div>

                        <span v-if="grantForm.network_target_type === type.value" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
            </div>

            <!-- Network Selection (if network_target_type === 'network') -->
            <div v-if="grantForm.network_target_type === 'network'">
              <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">Network</label>
              <Menu as="div" class="relative mt-1">
                <MenuButton class="relative w-full cursor-default rounded-md bg-white dark:bg-gray-700 py-1.5 pl-3 pr-10 text-left text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="flex items-center">
                    <GlobeAltIcon class="h-5 w-5 flex-shrink-0 text-gray-500 dark:text-gray-400" />
                    <span class="ml-3 block truncate">{{ selectedGrantNetworkLabel }}</span>
                  </span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-gray-500 dark:text-gray-400" />
                  </span>
                </MenuButton>

                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <!-- All Networks Option -->
                    <MenuItem v-slot="{ active }">
                      <button
                        type="button"
                        @click="grantForm.network_id = 'all'"
                        :class="[
                          active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                          'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                        ]"
                      >
                        <div class="flex items-center">
                          <GlobeAltIcon :class="[active ? 'text-white' : 'text-gray-500 dark:text-gray-400', 'h-5 w-5 flex-shrink-0']" />
                          <span :class="[grantForm.network_id === 'all' ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                            All Networks
                          </span>
                        </div>

                        <span v-if="grantForm.network_id === 'all'" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" />
                        </span>
                      </button>
                    </MenuItem>

                    <!-- Individual Networks -->
                    <MenuItem v-slot="{ active }" v-for="network in networks" :key="network.id">
                      <button
                        type="button"
                        @click="grantForm.network_id = network.id"
                        :class="[
                          active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                          'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                        ]"
                      >
                        <div class="flex items-center">
                          <GlobeAltIcon :class="[active ? 'text-white' : 'text-gray-500 dark:text-gray-400', 'h-5 w-5 flex-shrink-0']" />
                          <span :class="[grantForm.network_id === network.id ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                            {{ network.name }}
                          </span>
                        </div>

                        <span v-if="grantForm.network_id === network.id" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
            </div>

            <!-- Network Group Selection (if network_target_type === 'network_group') -->
            <div v-else>
              <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">Network Group</label>
              <Menu as="div" class="relative mt-1">
                <MenuButton class="relative w-full cursor-default rounded-md bg-white dark:bg-gray-700 py-1.5 pl-3 pr-10 text-left text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="flex items-center">
                    <Square3Stack3DIcon class="h-5 w-5 flex-shrink-0 text-gray-500 dark:text-gray-400" />
                    <span class="ml-3 block truncate">{{ selectedGrantNetworkGroupLabel }}</span>
                  </span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-gray-500 dark:text-gray-400" />
                  </span>
                </MenuButton>

                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <MenuItem v-slot="{ active }" v-for="group in networkGroups" :key="group.id">
                      <button
                        type="button"
                        @click="grantForm.network_group_id = group.id"
                        :class="[
                          active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                          'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                        ]"
                      >
                        <div class="flex items-center">
                          <Square3Stack3DIcon :class="[active ? 'text-white' : 'text-gray-500 dark:text-gray-400', 'h-5 w-5 flex-shrink-0']" />
                          <div class="ml-3 flex-1 min-w-0">
                            <span :class="[grantForm.network_group_id === group.id ? 'font-semibold' : 'font-normal', 'block truncate']">
                              {{ group.group_name }}
                            </span>
                            <span v-if="group.description" class="text-xs opacity-75 truncate block">
                              {{ group.description }}
                            </span>
                          </div>
                        </div>

                        <span v-if="grantForm.network_group_id === group.id" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
            </div>

            <!-- Access Type Selection -->
            <div>
              <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">Access Type</label>
              <Menu as="div" class="relative mt-1">
                <MenuButton class="relative w-full cursor-default rounded-md bg-white dark:bg-gray-700 py-1.5 pl-3 pr-10 text-left text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="flex items-center">
                    <ShieldCheckIcon class="h-5 w-5 flex-shrink-0 text-gray-500 dark:text-gray-400" />
                    <span class="ml-3 block truncate">{{ selectedGrantAccessTypeLabel }}</span>
                  </span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-gray-500 dark:text-gray-400" />
                  </span>
                </MenuButton>

                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <MenuItem v-slot="{ active }" v-for="type in accessTypes" :key="type.value">
                      <button
                        type="button"
                        @click="grantForm.access_type = type.value"
                        :class="[
                          active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                          'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                        ]"
                      >
                        <div class="flex items-center">
                          <ShieldCheckIcon :class="[active ? 'text-white' : 'text-gray-500 dark:text-gray-400', 'h-5 w-5 flex-shrink-0']" />
                          <span :class="[grantForm.access_type === type.value ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                            {{ type.label }}
                          </span>
                        </div>

                        <span v-if="grantForm.access_type === type.value" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
            </div>

            <!-- Expires At -->
            <div>
              <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">
                <ClockIcon class="h-4 w-4 inline-block mr-1" />
                Expires At (Optional)
              </label>
              <input type="datetime-local" v-model="grantForm.expires_at" class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-2 text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-600">
            </div>

            <div class="flex space-x-3 mt-6">
              <button type="submit" class="flex-1 bg-success-600 text-white px-4 py-2 rounded-md hover:bg-success-500 font-semibold shadow-sm focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-success-600">
                Grant Access
              </button>
              <button type="button" @click="closeGrantModal" class="flex-1 bg-gray-300 dark:bg-gray-600 text-gray-900 dark:text-white px-4 py-2 rounded-md hover:bg-gray-400 dark:hover:bg-gray-500 font-semibold shadow-sm">
                Cancel
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  ShieldCheckIcon,
  CheckCircleIcon,
  ClockIcon,
  GlobeAltIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  PlusIcon,
  UsersIcon,
  UserIcon,
  CheckIcon,
  UserGroupIcon,
  Square3Stack3DIcon
} from '@heroicons/vue/24/outline'

// Mock data - replace with real API calls
const loading = ref(false)
const error = ref(null)
const grants = ref([])
const users = ref([])
const networks = ref([])

// Sorting
const sortColumn = ref('subject')
const sortOrder = ref<'asc' | 'desc'>('asc')

// Grant Access Modal
const showGrantModal = ref(false)
const grantForm = ref({
  grant_type: 'user', // 'user' or 'group'
  user_id: '',
  group_id: '',
  network_target_type: 'network', // 'network' or 'network_group'
  network_id: 'all', // Default to 'All Networks'
  network_group_id: '',
  access_type: 'full',
  expires_at: ''
})
const userGroups = ref([])
const networkGroups = ref([])

const filters = ref({
  search: '',
  user_id: null,
  network_id: null,
  access_type: null
})

const stats = computed(() => ({
  total: grants.value.length,
  active: grants.value.filter(g => g.is_active).length,
  expiring: grants.value.filter(g => g.expires_at && new Date(g.expires_at) < new Date(Date.now() + 7 * 24 * 60 * 60 * 1000)).length,
  networks: new Set(grants.value.map(g => g.network_id)).size
}))

const accessTypes = [
  { value: 'full', label: 'Full Access' },
  { value: 'ssh_only', label: 'SSH Only' },
  { value: 'web_only', label: 'Web Only' },
  { value: 'rdp_only', label: 'RDP Only' },
  { value: 'custom', label: 'Custom' }
]

const grantTypes = [
  { value: 'user', label: 'Individual User' },
  { value: 'group', label: 'User Group' }
]

const networkTargetTypes = [
  { value: 'network', label: 'Individual Network' },
  { value: 'network_group', label: 'Network Group' }
]

const selectedUserName = computed(() => {
  const user = users.value.find(u => u.id === filters.value.user_id)
  return user ? user.email : null
})

const selectedNetworkName = computed(() => {
  const network = networks.value.find(n => n.id === filters.value.network_id)
  return network ? network.name : null
})

// Grant Modal computed labels
const selectedGrantUserLabel = computed(() => {
  if (!grantForm.value.user_id) return 'Select a user'
  const user = users.value.find(u => u.id === grantForm.value.user_id)
  if (!user) return 'Select a user'
  if (user.first_name && user.last_name) {
    return `${user.email} - ${user.first_name} ${user.last_name}`
  }
  return user.email
})

const selectedGrantGroupLabel = computed(() => {
  if (!grantForm.value.group_id) return 'Select a group'
  const group = userGroups.value.find(g => g.id === grantForm.value.group_id)
  return group ? (group.group_name || group.name) : 'Select a group'
})

const selectedGrantNetworkLabel = computed(() => {
  if (!grantForm.value.network_id) return 'Select a network'
  if (grantForm.value.network_id === 'all') return 'All Networks'
  const network = networks.value.find(n => n.id === grantForm.value.network_id)
  if (!network) return 'Select a network'
  return network.type ? `${network.name} (${network.type})` : network.name
})

const selectedGrantNetworkGroupLabel = computed(() => {
  if (!grantForm.value.network_group_id) return 'Select a network group'
  const group = networkGroups.value.find(g => g.id === grantForm.value.network_group_id)
  return group ? group.group_name : 'Select a network group'
})

const selectedNetworkTargetTypeLabel = computed(() => {
  const type = networkTargetTypes.find(t => t.value === grantForm.value.network_target_type)
  return type ? type.label : 'Select target type'
})

const selectedGrantAccessTypeLabel = computed(() => {
  const type = accessTypes.find(t => t.value === grantForm.value.access_type)
  return type ? type.label : 'Select access type'
})

const selectedGrantTypeLabel = computed(() => {
  const type = grantTypes.find(t => t.value === grantForm.value.grant_type)
  return type ? type.label : 'Select grant type'
})

const filteredGrants = computed(() => {
  const filtered = grants.value.filter(grant => {
    if (filters.value.user_id && grant.user_id !== filters.value.user_id) return false
    if (filters.value.network_id && grant.network_id !== filters.value.network_id) return false
    if (filters.value.access_type && grant.access_type !== filters.value.access_type) return false
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      const userEmail = grant.user?.email?.toLowerCase() || ''
      const networkName = grant.network?.name?.toLowerCase() || ''
      if (!userEmail.includes(search) && !networkName.includes(search)) return false
    }
    return true
  })

  // Apply sorting
  return filtered.sort((a, b) => {
    let aVal, bVal

    switch (sortColumn.value) {
      case 'subject':
        aVal = a.grant_source === 'group' ? a.group_name : a.user_email
        bVal = b.grant_source === 'group' ? b.group_name : b.user_email
        break
      case 'object':
        aVal = a.grant_target === 'network_group' ? a.network_group : a.network_name
        bVal = b.grant_target === 'network_group' ? b.network_group : b.network_name
        break
      case 'access_type':
        aVal = a.access_type
        bVal = b.access_type
        break
      case 'priority':
        aVal = a.priority || 0
        bVal = b.priority || 0
        break
      default:
        return 0
    }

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
})

const sortBy = (column: string) => {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const formatAccessType = (type: string) => {
  const types = {
    'full': 'Full Access',
    'ssh_only': 'SSH Only',
    'web_only': 'Web Only',
    'rdp_only': 'RDP Only',
    'custom': 'Custom'
  }
  return types[type] || type
}

const getAccessTypeBadgeClass = (type: string) => {
  const classes = {
    'full': 'bg-secondary-50 text-secondary-700 ring-1 ring-inset ring-secondary-600/20 dark:bg-secondary-500/10 dark:text-secondary-400 dark:ring-secondary-500/20',
    'ssh_only': 'bg-info-50 text-info-700 ring-1 ring-inset ring-info-600/20 dark:bg-info-500/10 dark:text-info-400 dark:ring-info-500/20',
    'web_only': 'bg-success-50 text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-500/10 dark:text-success-400 dark:ring-success-500/20',
    'rdp_only': 'bg-warning-50 text-warning-700 ring-1 ring-inset ring-warning-600/20 dark:bg-warning-500/10 dark:text-warning-400 dark:ring-warning-500/20',
    'custom': 'bg-gray-50 text-gray-700 ring-1 ring-inset ring-gray-600/20 dark:bg-gray-500/10 dark:text-gray-400 dark:ring-gray-500/20'
  }
  return classes[type] || classes['custom']
}

const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString() + ' ' + date.toLocaleTimeString()
}

const fetchData = async () => {
  loading.value = true
  error.value = null
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')
    const [grantsData, usersData, networksData, groupsData, networkGroupsData] = await Promise.all([
      apiRequest(buildApiUrl('/api/v1/access-control')),
      apiRequest(buildApiUrl('/api/v1/users')),
      apiRequest(buildApiUrl('/api/v1/networks')),
      apiRequest(buildApiUrl('/api/v1/user-groups')),
      apiRequest(buildApiUrl('/api/v1/network-groups'))
    ])

    grants.value = grantsData.data || []
    users.value = usersData.users || []
    networks.value = networksData.networks || []
    userGroups.value = groupsData.data || []
    networkGroups.value = networkGroupsData.data || []
  } catch (err: any) {
    error.value = err.message || 'Failed to load access grants'
  } finally {
    loading.value = false
  }
}

const openGrantModal = () => {
  grantForm.value = {
    grant_type: 'user',
    user_id: '',
    group_id: '',
    network_id: '',
    access_type: 'full',
    expires_at: ''
  }
  showGrantModal.value = true
}

const closeGrantModal = () => {
  showGrantModal.value = false
  // Reset form to defaults
  grantForm.value = {
    grant_type: 'user',
    user_id: '',
    group_id: '',
    network_id: 'all',
    access_type: 'full',
    expires_at: ''
  }
}

const saveGrant = async () => {
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')

    // Build payload for unified access control API
    const payload: any = {
      access_type: grantForm.value.access_type,
      expires_at: grantForm.value.expires_at || null,
      priority: 1000
    }

    // Set subject (user, user_group, or all_users)
    if (grantForm.value.grant_type === 'user') {
      payload.user_id = grantForm.value.user_id
    } else {
      payload.user_group_id = grantForm.value.group_id
    }

    // Set object (network, network_group, or all_networks)
    if (grantForm.value.network_target_type === 'network') {
      if (grantForm.value.network_id === 'all') {
        payload.applies_to_all_networks = true
      } else {
        payload.network_id = grantForm.value.network_id
      }
    } else {
      payload.network_group_id = grantForm.value.network_group_id
    }

    await apiRequest(buildApiUrl('/api/v1/access-control'), {
      method: 'POST',
      body: JSON.stringify(payload)
    })

    closeGrantModal()
    await fetchData()
  } catch (err) {
    console.error('Failed to grant access:', err)
    alert('Failed to grant access')
  }
}

const revokeAccess = async (grant: any) => {
  const targetName = grant.grant_target === 'network_group' ? grant.network_group : grant.network_name
  const sourceName = grant.grant_source === 'user_group' ? grant.group_name : grant.user_email
  if (confirm(`Revoke access for ${sourceName} to ${targetName}?`)) {
    try {
      const { apiRequest, buildApiUrl } = await import('@/config/api')
      await apiRequest(buildApiUrl(`/api/v1/access-control/${grant.id}`), {
        method: 'DELETE'
      })
      await fetchData()
    } catch (err: any) {
      error.value = err.message || 'Failed to revoke access'
    }
  }
}

onMounted(() => {
  fetchData()
})
</script>
