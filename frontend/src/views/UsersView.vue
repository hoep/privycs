<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-purple-600 to-pink-600 rounded-lg flex items-center justify-center">
                <UserGroupIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Users
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage user accounts, roles and permissions
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="showAddUserModal = true"
              type="button"
              class="inline-flex items-center px-4 py-2 bg-purple-600 hover:bg-purple-700 text-white text-sm font-medium rounded-lg transition-colors"
            >
              <PlusIcon class="h-5 w-5 mr-2" />
              Add user
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Enhanced Stats Overview Cards -->
      <div class="mt-8 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
      <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
        <div class="flex items-start justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-indigo-500 to-indigo-600 text-white">
              <UserGroupIcon class="h-5 w-5" />
            </div>
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                Total
              </p>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                Users
              </p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-2xl font-bold text-gray-900 dark:text-white">
              {{ stats.total_users || 0 }}
            </p>
          </div>
        </div>
      </div>

      <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
        <div class="flex items-start justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-green-500 to-green-600 text-white">
              <CheckCircleIcon class="h-5 w-5" />
            </div>
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                Active
              </p>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                Users
              </p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-2xl font-bold text-gray-900 dark:text-white">
              {{ stats.active_users || 0 }}
            </p>
          </div>
        </div>
      </div>

      <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
        <div class="flex items-start justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-blue-500 to-blue-600 text-white">
              <SignalIcon class="h-5 w-5" />
            </div>
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                Online
              </p>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                Now
              </p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-2xl font-bold text-gray-900 dark:text-white">
              {{ stats.online_users || 0 }}
            </p>
          </div>
        </div>
      </div>

      <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
        <div class="flex items-start justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-amber-500 to-amber-600 text-white">
              <ShieldCheckIcon class="h-5 w-5" />
            </div>
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                MFA
              </p>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                Enabled
              </p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-2xl font-bold text-gray-900 dark:text-white">
              {{ stats.mfa_enabled_users || 0 }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- View Toggle and Filters -->
    <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between">
      <div class="flex items-center space-x-2">
        <nav class="flex space-x-1" aria-label="View toggle">
          <button
            @click="viewMode = 'table'"
            :class="[
              viewMode === 'table'
                ? 'bg-primary-100 text-primary-700'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
          >
            <TableCellsIcon class="h-5 w-5" />
          </button>
          <button
            @click="viewMode = 'cards'"
            :class="[
              viewMode === 'cards'
                ? 'bg-primary-100 text-primary-700'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
          >
            <Squares2X2Icon class="h-5 w-5" />
          </button>
        </nav>

        <div class="relative">
          <input
            type="text"
            v-model="searchQuery"
            @input="debouncedSearch"
            placeholder="Search users..."
            class="block w-full rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface"
          />
          <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
            <MagnifyingGlassIcon class="h-5 w-5 text-text-secondary" />
          </div>
        </div>

        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
            {{ roleFilter ? roleFilter.charAt(0).toUpperCase() + roleFilter.slice(1) : 'All Roles' }}
            <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-gray-200 dark:divide-gray-700 rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="roleFilter = ''; fetchUsers()" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UsersIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    All Roles
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="roleFilter = 'admin'; fetchUsers()" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <ShieldCheckIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    Admin
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="roleFilter = 'manager'; fetchUsers()" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UserGroupIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    Manager
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="roleFilter = 'user'; fetchUsers()" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UsersIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    User
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="roleFilter = 'viewer'; fetchUsers()" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <EyeIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    Viewer
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>
      </div>
    </div>

    <!-- Table View -->
    <div v-if="viewMode === 'table'" class="mt-8">
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
                <thead class="bg-gray-50 dark:bg-gray-900/50">
                <tr>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                    <button @click="sortBy('name')" class="group inline-flex">
                      User
                      <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                        <ChevronDownIcon v-if="sortColumn === 'name' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'name' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                    <button @click="sortBy('role')" class="group inline-flex">
                      Role
                      <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                        <ChevronDownIcon v-if="sortColumn === 'role' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'role' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Status</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Security</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                    <button @click="sortBy('last_login_at')" class="group inline-flex">
                      Last Login
                      <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                        <ChevronDownIcon v-if="sortColumn === 'last_login_at' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'last_login_at' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                    Actions
                  </th>
                </tr>
              </thead>
                <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                <tr v-for="(user, index) in users" :key="user.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                  <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm sm:pl-6">
                    <div class="flex items-center">
                      <div class="h-10 w-10 flex-shrink-0">
                        <UserAvatar
                          :first-name="user.first_name || ''"
                          :last-name="user.last_name || ''"
                          :avatar="user.avatar"
                          size="md"
                        />
                      </div>
                      <div class="ml-4">
                        <div class="font-medium text-text">{{ user.full_name || 'N/A' }}</div>
                        <div class="text-text-secondary">{{ user.email }}</div>
                      </div>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <Menu as="div" class="relative inline-block">
                      <MenuButton
                        class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700"
                        :disabled="user.id === currentUserId"
                        :class="user.id === currentUserId ? 'opacity-50 cursor-not-allowed' : ''"
                      >
                        {{ user.role.charAt(0).toUpperCase() + user.role.slice(1) }}
                        <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-gray-200 dark:divide-gray-700 rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700" v-if="user.id !== currentUserId">
                          <div class="py-1">
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="updateUserRole(user.id, 'admin')"
                                :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                              >
                                <ShieldCheckIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                                Admin
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="updateUserRole(user.id, 'manager')"
                                :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                              >
                                <UserGroupIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                                Manager
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="updateUserRole(user.id, 'user')"
                                :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                              >
                                <UsersIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                                User
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="updateUserRole(user.id, 'viewer')"
                                :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                              >
                                <EyeIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                                Viewer
                              </button>
                            </MenuItem>
                          </div>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <div class="flex items-center space-x-2">
                      <span v-if="user.is_online" class="inline-flex items-center rounded-full bg-success-500/10 px-2.5 py-0.5 text-xs font-medium text-success-600 ring-1 ring-inset ring-success-500/20">
                        Online
                      </span>
                      <button
                        @click="toggleUserActive(user.id)"
                        :disabled="user.id === currentUserId"
                        class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2"
                        :class="user.is_active ? 'bg-primary-600' : 'bg-surface-tertiary'"
                      >
                        <span
                          class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                          :class="user.is_active ? 'translate-x-5' : 'translate-x-0'"
                        />
                      </button>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <div class="flex items-center space-x-2 flex-wrap gap-1">
                      <!-- OAuth Provider Badges -->
                      <div v-if="(user as any).oauth_providers && (user as any).oauth_providers.length > 0" class="flex items-center space-x-1">
                        <span
                          v-for="provider in (user as any).oauth_providers"
                          :key="provider.provider_type"
                          class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset"
                          :class="getOAuthProviderBadgeClass(provider.provider_type)"
                          :title="`${provider.name} - linked ${provider.linked_at}`"
                        >
                          <img
                            v-if="provider.icon_url"
                            :src="provider.icon_url"
                            :alt="provider.name"
                            class="w-3 h-3 mr-1"
                          />
                          {{ getOAuthProviderDisplayName(provider.provider_type) }}
                        </span>
                      </div>

                      <!-- MFA Badge -->
                      <span v-if="user.mfa_enabled" class="inline-flex items-center rounded-full bg-primary-500/10 px-2.5 py-0.5 text-xs font-medium text-primary-600 ring-1 ring-inset ring-primary-500/20">
                        MFA
                      </span>

                      <!-- Passkey Badge -->
                      <span v-if="user.passkeys_enabled" class="inline-flex items-center rounded-full bg-secondary-500/10 px-2.5 py-0.5 text-xs font-medium text-secondary-600 ring-1 ring-inset ring-secondary-500/20">
                        Passkey
                      </span>

                      <!-- Password Only -->
                      <span v-if="!(user as any).oauth_providers?.length && !user.mfa_enabled && !user.passkeys_enabled" class="text-text-secondary text-xs">
                        Password
                      </span>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text-secondary">
                    {{ formatDate(user.last_login_at) }}
                  </td>
                  <td class="whitespace-nowrap py-4 pl-3 pr-4 text-right text-sm font-medium sm:pr-6" style="position: relative;">
                    <Menu as="div" class="relative inline-block">
                      <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface/10 px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border/20 hover:bg-surface/20">
                        <EllipsisVerticalIcon class="h-5 w-5" aria-hidden="true" />
                      </MenuButton>
                      <transition
                        enter-active-class="transition ease-out duration-100"
                        enter-from-class="transform opacity-0 scale-95"
                        enter-to-class="transform scale-100"
                        leave-active-class="transition ease-in duration-75"
                        leave-from-class="transform scale-100"
                        leave-to-class="transform opacity-0 scale-95"
                      >
                        <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border/20 rounded-md bg-surface ring-1 ring-border/20 focus:outline-none">
                          <div class="py-1">
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="editUser(user)"
                                :class="[active ? 'bg-surface-hover text-text' : 'text-text-secondary', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                              >
                                <PencilIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 h-5 w-5']" aria-hidden="true" />
                                Edit user
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="resetPassword(user.id)"
                                :class="[active ? 'bg-surface-hover text-text' : 'text-text-secondary', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                              >
                                <PowerIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 h-5 w-5']" aria-hidden="true" />
                                Reset password
                              </button>
                            </MenuItem>
                          </div>
                          <div class="py-1" v-if="user.id !== currentUserId">
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="deleteUser(user.id)"
                                :class="[active ? 'bg-surface-hover text-danger-600' : 'text-text-secondary', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                              >
                                <TrashIcon :class="[active ? 'text-danger-600' : 'text-text-tertiary', 'mr-3 h-5 w-5']" aria-hidden="true" />
                                Delete user
                              </button>
                            </MenuItem>
                          </div>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </td>
                </tr>
                </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Card View -->
    <div v-else-if="viewMode === 'cards'" class="mt-8">
      <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
        <li v-for="user in users" :key="user.id" class="col-span-1 flex flex-col divide-y divide-border/20 rounded-lg bg-surface/50 text-center shadow-sm ring-1 ring-border/10">
          <div class="flex flex-1 flex-col p-8">
            <UserAvatar
              :first-name="user.first_name || ''"
              :last-name="user.last_name || ''"
              :avatar="user.avatar"
              size="xl"
              class="mx-auto h-32 w-32 flex-shrink-0 rounded-full ring-2 ring-border/10"
            />
            <h3 class="mt-6 text-sm font-medium text-text">{{ user.full_name || user.email || 'N/A' }}</h3>
            <dl class="mt-1 flex grow flex-col justify-between">
              <dt class="sr-only">Email</dt>
              <dd class="text-sm text-text-secondary">{{ user.email }}</dd>
              <dt class="sr-only">Role</dt>
              <dd class="mt-3">
                <span :class="getRoleBadgeClass(user.role)" class="inline-flex items-center rounded-full px-2 py-1 text-xs font-medium ring-1 ring-inset">
                  {{ user.role }}
                </span>
              </dd>
              <dt class="sr-only">Status</dt>
              <dd class="mt-2 flex justify-center items-center gap-2">
                <span v-if="user.is_online" class="inline-flex items-center rounded-full bg-success-500/10 px-2 py-1 text-xs font-medium text-success-600 ring-1 ring-inset ring-success-500/20">
                  Online
                </span>
                <!-- OAuth Provider Badges -->
                <div v-if="(user as any).oauth_providers && (user as any).oauth_providers.length > 0" class="flex items-center justify-center space-x-1 flex-wrap gap-1">
                  <span
                    v-for="provider in (user as any).oauth_providers"
                    :key="provider.provider_type"
                    class="inline-flex items-center rounded-full px-2 py-1 text-xs font-medium ring-1 ring-inset"
                    :class="getOAuthProviderBadgeClass(provider.provider_type)"
                    :title="`${provider.name} - linked ${provider.linked_at}`"
                  >
                    <img
                      v-if="provider.icon_url"
                      :src="provider.icon_url"
                      :alt="provider.name"
                      class="w-3 h-3 mr-1"
                    />
                    {{ getOAuthProviderDisplayName(provider.provider_type) }}
                  </span>
                </div>
                <span v-if="user.mfa_enabled" class="inline-flex items-center rounded-full bg-primary-500/10 px-2 py-1 text-xs font-medium text-primary-600 ring-1 ring-inset ring-primary-500/20">
                  MFA
                </span>
                <span v-if="user.passkeys_enabled" class="inline-flex items-center rounded-full bg-secondary-500/10 px-2 py-1 text-xs font-medium text-secondary-600 ring-1 ring-inset ring-secondary-500/20">
                  Passkey
                </span>
              </dd>
            </dl>
          </div>
          <div>
            <div class="-mt-px flex divide-x divide-border/20">
              <div class="flex w-0 flex-1">
                <button
                  @click="editUser(user)"
                  class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-3 rounded-bl-lg border border-transparent py-4 text-sm font-semibold text-text hover:bg-surface-hover"
                >
                  <PencilIcon class="h-5 w-5 text-text-secondary" aria-hidden="true" />
                  Edit
                </button>
              </div>
              <div class="-ml-px flex w-0 flex-1">
                <button
                  @click="deleteUser(user.id)"
                  :disabled="user.id === currentUserId"
                  :class="[
                    'relative inline-flex w-0 flex-1 items-center justify-center gap-x-3 rounded-br-lg border border-transparent py-4 text-sm font-semibold',
                    user.id === currentUserId ? 'text-text-tertiary cursor-not-allowed' : 'text-text hover:bg-surface-hover'
                  ]"
                >
                  <TrashIcon class="h-5 w-5 text-text-secondary" aria-hidden="true" />
                  Delete
                </button>
              </div>
            </div>
          </div>
        </li>
      </ul>
    </div>

    <!-- Empty State -->
    <div v-if="users.length === 0 && !loading" class="text-center mt-12">
      <UsersIcon class="mx-auto h-12 w-12 text-text-secondary" />
      <h3 class="mt-2 text-sm font-semibold text-text">No users found</h3>
      <p class="mt-1 text-sm text-text-secondary">
        {{ searchQuery ? 'Try adjusting your search or filters.' : 'Get started by adding a new user.' }}
      </p>
      <div class="mt-6" v-if="!searchQuery">
        <button
          @click="showAddUserModal = true"
          type="button"
          class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
        >
          <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
          Add user
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center mt-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <!-- Edit User Modal -->
    <div v-if="showEditModal" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
      <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0" style="overflow: visible;">
        <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity" aria-hidden="true" @click="showEditModal = false"></div>

        <!-- This element is to trick the browser into centering the modal contents. -->
        <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

        <div class="relative inline-block transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 sm:align-middle" style="overflow: visible;">
          <div>
            <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-500/10">
              <PencilIcon class="h-6 w-6 text-primary-600" aria-hidden="true" />
            </div>
            <div class="mt-3 text-center sm:mt-5">
              <h3 class="text-base font-semibold leading-6 text-text" id="modal-title">Edit User Information</h3>
              <div class="mt-2">
                <p class="text-sm text-text-secondary">Update the user's profile information and role.</p>
              </div>
            </div>
          </div>

          <form class="mt-5 sm:mt-6">
            <div class="space-y-4">
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label for="first_name" class="block text-sm font-medium text-text">First name</label>
                  <div class="mt-1">
                    <input
                      v-model="editForm.first_name"
                      type="text"
                      name="first_name"
                      id="first_name"
                      class="block w-full rounded-md border-border bg-background px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm"
                      placeholder="John"
                    />
                  </div>
                </div>

                <div>
                  <label for="last_name" class="block text-sm font-medium text-text">Last name</label>
                  <div class="mt-1">
                    <input
                      v-model="editForm.last_name"
                      type="text"
                      name="last_name"
                      id="last_name"
                      class="block w-full rounded-md border-border bg-background px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm"
                      placeholder="Doe"
                    />
                  </div>
                </div>
              </div>

              <div>
                <label for="email" class="block text-sm font-medium text-text">Email address</label>
                <div class="mt-1">
                  <input
                    v-model="editForm.email"
                    type="email"
                    name="email"
                    id="email"
                    class="block w-full rounded-md border-border bg-background px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm"
                    placeholder="john.doe@example.com"
                  />
                </div>
              </div>

              <div>
                <label class="block text-sm font-medium text-text">
                  Role
                </label>
                <Menu as="div" class="relative mt-1">
                  <MenuButton class="relative w-full cursor-default rounded-md bg-surface py-1.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                    <span class="flex items-center">
                      <component :is="getRoleIcon(editForm.role)" class="h-5 w-5 flex-shrink-0 text-text-secondary" />
                      <span class="ml-3 block truncate capitalize">{{ editForm.role }}</span>
                    </span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                      <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                    </span>
                  </MenuButton>

                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                      <MenuItem v-slot="{ active }" v-for="role in roleOptions" :key="role.value">
                        <button
                          @click="editForm.role = role.value"
                          :class="[
                            active ? 'bg-primary-600 text-white' : 'text-text',
                            'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                          ]"
                        >
                          <div class="flex items-center">
                            <component :is="role.icon" :class="[active ? 'text-white' : 'text-text-secondary', 'h-5 w-5 flex-shrink-0']" />
                            <span :class="[editForm.role === role.value ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                              {{ role.label }}
                            </span>
                          </div>

                          <span v-if="editForm.role === role.value" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                            <CheckIcon class="h-5 w-5" />
                          </span>
                        </button>
                      </MenuItem>
                    </MenuItems>
                  </transition>
                </Menu>
              </div>
            </div>
          </form>

          <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
            <button
              type="button"
              @click="saveUserEdit"
              class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 sm:col-start-2"
            >
              Save changes
            </button>
            <button
              type="button"
              @click="showEditModal = false"
              class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-hover sm:col-start-1 sm:mt-0"
            >
              Cancel
            </button>
          </div>
        </div>
      </div>
    </div>
    </div>

    <!-- Add User Modal -->
    <div v-if="showAddUserModal" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
      <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0" style="overflow: visible;">
        <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity" aria-hidden="true" @click="showAddUserModal = false"></div>

        <!-- This element is to trick the browser into centering the modal contents. -->
        <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

        <div class="relative inline-block transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 sm:align-middle" style="overflow: visible;">
          <div>
            <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-green-500/10">
              <UserGroupIcon class="h-6 w-6 text-green-600" aria-hidden="true" />
            </div>
            <div class="mt-3 text-center sm:mt-5">
              <h3 class="text-lg font-semibold leading-6 text-text" id="modal-title">
                Add New User
              </h3>
              <div class="mt-2">
                <p class="text-sm text-text-secondary">
                  Create a new user account with the specified details.
                </p>
              </div>
            </div>
          </div>

          <form @submit.prevent="saveAddUser" class="mt-5 sm:mt-6">
            <div class="space-y-4">
              <div class="grid grid-cols-2 gap-3">
                <div>
                  <label for="add-first-name" class="block text-sm font-medium text-text">
                    First Name
                  </label>
                  <input
                    type="text"
                    id="add-first-name"
                    v-model="addForm.first_name"
                    required
                    class="mt-1 block w-full rounded-md border-0 py-1.5 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface"
                  />
                </div>
                <div>
                  <label for="add-last-name" class="block text-sm font-medium text-text">
                    Last Name
                  </label>
                  <input
                    type="text"
                    id="add-last-name"
                    v-model="addForm.last_name"
                    required
                    class="mt-1 block w-full rounded-md border-0 py-1.5 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface"
                  />
                </div>
              </div>

              <div>
                <label for="add-email" class="block text-sm font-medium text-text">
                  Email Address
                </label>
                <input
                  type="email"
                  id="add-email"
                  v-model="addForm.email"
                  required
                  class="mt-1 block w-full rounded-md border-0 py-1.5 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface"
                />
              </div>

              <div>
                <label for="add-password" class="block text-sm font-medium text-text">
                  Password
                </label>
                <input
                  type="password"
                  id="add-password"
                  v-model="addForm.password"
                  required
                  minlength="8"
                  :class="[
                    'mt-1 block w-full rounded-md border-0 py-1.5 text-text ring-1 ring-inset focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface',
                    passwordValidation.isValid ? 'ring-border' : 'ring-red-500'
                  ]"
                />
                <div v-if="addForm.password" class="mt-2 space-y-1">
                  <div class="flex items-center space-x-2">
                    <CheckCircleIcon v-if="passwordValidation.hasMinLength" class="h-4 w-4 text-green-500" />
                    <XCircleIcon v-else class="h-4 w-4 text-red-500" />
                    <span :class="passwordValidation.hasMinLength ? 'text-green-600' : 'text-red-600'" class="text-xs">At least 8 characters</span>
                  </div>
                  <div class="flex items-center space-x-2">
                    <CheckCircleIcon v-if="passwordValidation.hasUppercase" class="h-4 w-4 text-green-500" />
                    <XCircleIcon v-else class="h-4 w-4 text-red-500" />
                    <span :class="passwordValidation.hasUppercase ? 'text-green-600' : 'text-red-600'" class="text-xs">One uppercase letter</span>
                  </div>
                  <div class="flex items-center space-x-2">
                    <CheckCircleIcon v-if="passwordValidation.hasLowercase" class="h-4 w-4 text-green-500" />
                    <XCircleIcon v-else class="h-4 w-4 text-red-500" />
                    <span :class="passwordValidation.hasLowercase ? 'text-green-600' : 'text-red-600'" class="text-xs">One lowercase letter</span>
                  </div>
                  <div class="flex items-center space-x-2">
                    <CheckCircleIcon v-if="passwordValidation.hasNumber" class="h-4 w-4 text-green-500" />
                    <XCircleIcon v-else class="h-4 w-4 text-red-500" />
                    <span :class="passwordValidation.hasNumber ? 'text-green-600' : 'text-red-600'" class="text-xs">One number</span>
                  </div>
                </div>
              </div>

              <div>
                <label for="add-password-confirm" class="block text-sm font-medium text-text">
                  Confirm Password
                </label>
                <input
                  type="password"
                  id="add-password-confirm"
                  v-model="addForm.passwordConfirm"
                  required
                  :class="[
                    'mt-1 block w-full rounded-md border-0 py-1.5 text-text ring-1 ring-inset focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface',
                    passwordsMatch ? 'ring-border' : 'ring-red-500'
                  ]"
                />
                <p v-if="addForm.passwordConfirm && !passwordsMatch" class="mt-1 text-xs text-red-600">Passwords do not match</p>
              </div>

              <div>
                <label class="block text-sm font-medium text-text">
                  Role
                </label>
                <Menu as="div" class="relative mt-1">
                  <MenuButton class="relative w-full cursor-default rounded-md bg-surface py-1.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                    <span class="flex items-center">
                      <component :is="getRoleIcon(addForm.role)" class="h-5 w-5 flex-shrink-0 text-text-secondary" />
                      <span class="ml-3 block truncate capitalize">{{ addForm.role }}</span>
                    </span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                      <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                    </span>
                  </MenuButton>

                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                      <MenuItem v-slot="{ active }" v-for="role in roleOptions" :key="role.value">
                        <button
                          @click="addForm.role = role.value"
                          :class="[
                            active ? 'bg-primary-600 text-white' : 'text-text',
                            'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                          ]"
                        >
                          <div class="flex items-center">
                            <component :is="role.icon" :class="[active ? 'text-white' : 'text-text-secondary', 'h-5 w-5 flex-shrink-0']" />
                            <span :class="[addForm.role === role.value ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                              {{ role.label }}
                            </span>
                          </div>

                          <span v-if="addForm.role === role.value" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                            <CheckIcon class="h-5 w-5" />
                          </span>
                        </button>
                      </MenuItem>
                    </MenuItems>
                  </transition>
                </Menu>
              </div>
            </div>

            <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
              <button
                type="submit"
                :disabled="!passwordValidation.isValid || !passwordsMatch"
                :class="[
                  'inline-flex w-full justify-center rounded-md px-3 py-2 text-sm font-semibold shadow-sm focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 sm:col-start-2',
                  passwordValidation.isValid && passwordsMatch
                    ? 'bg-primary-600 text-white hover:bg-primary-500 focus-visible:outline-primary-600'
                    : 'bg-gray-300 text-gray-500 cursor-not-allowed'
                ]"
              >
                Create User
              </button>
              <button
                type="button"
                @click="showAddUserModal = false"
                class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-hover sm:col-start-1 sm:mt-0"
              >
                Cancel
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { apiRequest, buildApiUrl } from '@/config/api'
import { useAuthStore } from '@/stores/auth'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import UserAvatar from '@/components/ui/UserAvatar.vue'
import {
  UserGroupIcon,
  CheckCircleIcon,
  SignalIcon,
  ShieldCheckIcon,
  TableCellsIcon,
  Squares2X2Icon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  EllipsisVerticalIcon,
  PencilIcon,
  PowerIcon,
  PlusIcon,
  UsersIcon,
  TrashIcon,
  EyeIcon,
  XCircleIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'

interface User {
  id: string
  email: string
  first_name: string
  last_name: string
  full_name: string
  role: string
  is_active: boolean
  is_verified: boolean
  mfa_enabled: boolean
  passkeys_enabled: boolean
  created_at: string
  updated_at: string
  last_login_at: string | null
  login_count: number
  avatar: string
  mime_type: string
  is_online: boolean
  session_count: number
}

interface UserStats {
  total_users: number
  active_users: number
  online_users: number
  mfa_enabled_users: number
  passkey_users: number
  recent_signups: number
  unverified_users: number
  users_by_role: Record<string, number>
}

const authStore = useAuthStore()
const currentUserId = computed(() => authStore.user?.id)

const users = ref<User[]>([])
const stats = ref<UserStats>({} as UserStats)
const loading = ref(false)
const viewMode = ref<'table' | 'cards'>('table')
const searchQuery = ref('')
const roleFilter = ref('')
const sortColumn = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc' | null>(null)
const showAddUserModal = ref(false)
const showEditModal = ref(false)
const editForm = ref({
  id: '',
  first_name: '',
  last_name: '',
  email: '',
  role: 'user'
})

const addForm = ref({
  first_name: '',
  last_name: '',
  email: '',
  password: '',
  passwordConfirm: '',
  role: 'user'
})

// Role options for dropdown
const roleOptions = ref([
  { value: 'user', label: 'User', icon: UsersIcon },
  { value: 'manager', label: 'Manager', icon: UserGroupIcon },
  { value: 'admin', label: 'Admin', icon: ShieldCheckIcon },
  { value: 'viewer', label: 'Viewer', icon: EyeIcon }
])

// Password validation computed properties
const passwordValidation = computed(() => {
  const password = addForm.value.password
  return {
    hasMinLength: password.length >= 8,
    hasUppercase: /[A-Z]/.test(password),
    hasLowercase: /[a-z]/.test(password),
    hasNumber: /\d/.test(password),
    isValid: password.length >= 8 && /[A-Z]/.test(password) && /[a-z]/.test(password) && /\d/.test(password)
  }
})

const passwordsMatch = computed(() => {
  return !addForm.value.passwordConfirm || addForm.value.password === addForm.value.passwordConfirm
})

// Helper function to get role icon
const getRoleIcon = (role: string) => {
  const roleOption = roleOptions.value.find(r => r.value === role)
  return roleOption?.icon || UsersIcon
}

// Debounced search
let searchTimeout: ReturnType<typeof setTimeout>
const debouncedSearch = () => {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    fetchUsers()
  }, 300)
}

// Fetch users from API
const fetchUsers = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    if (searchQuery.value) params.append('search', searchQuery.value)
    if (roleFilter.value) params.append('role', roleFilter.value)
    if (sortColumn.value) params.append('sort', sortColumn.value)
    if (sortOrder.value) params.append('order', sortOrder.value)

    const data = await apiRequest(`/api/v1/users?${params.toString()}`)
    users.value = data.users || []
  } catch (error) {
    console.error('Failed to fetch users:', error)
  } finally {
    loading.value = false
  }
}

// Fetch user statistics
const fetchStats = async () => {
  try {
    const data = await apiRequest('/api/v1/users/stats')
    stats.value = data
  } catch (error) {
    console.error('Failed to fetch user stats:', error)
  }
}

// Sort table (3-state: asc → desc → none) - build fix 2024
const sortBy = (column: string) => {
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
  fetchUsers()
}

// Update user role
const updateUserRole = async (userId: string, newRole: string) => {
  try {
    const data = await apiRequest(`/api/v1/users/${userId}/role`, {
      method: 'PUT',
      body: JSON.stringify({ user_id: userId, role: newRole })
    })

    await fetchUsers()
    await fetchStats()
  } catch (error) {
    console.error('Failed to update user role:', error)
  }
}

// Toggle user active status
const toggleUserActive = async (userId: string) => {
  try {
    const data = await apiRequest(`/api/v1/users/${userId}/toggle-active`, {
      method: 'POST'
    })

    await fetchUsers()
    await fetchStats()
  } catch (error) {
    console.error('Failed to toggle user status:', error)
  }
}

// Delete user
const deleteUser = async (userId: string) => {
  if (!confirm('Are you sure you want to delete this user? This action cannot be undone.')) {
    return
  }

  try {
    const data = await apiRequest(`/api/v1/users/${userId}`, {
      method: 'DELETE'
    })

    await fetchUsers()
    await fetchStats()
  } catch (error) {
    console.error('Failed to delete user:', error)
  }
}

// Edit user
const editUser = (user: User) => {
  editForm.value = {
    id: user.id,
    first_name: user.first_name || '',
    last_name: user.last_name || '',
    email: user.email || '',
    role: user.role || 'user'
  }
  showEditModal.value = true
}

// Save user edit
const saveUserEdit = async () => {
  try {
    const data = await apiRequest(`/api/v1/users/${editForm.value.id}`, {
      method: 'PUT',
      body: JSON.stringify({
        first_name: editForm.value.first_name,
        last_name: editForm.value.last_name,
        email: editForm.value.email,
        role: editForm.value.role
      })
    })

    showEditModal.value = false
    await fetchUsers()
  } catch (error) {
    console.error('Failed to update user:', error)
  }
}

// Save new user
const saveAddUser = async () => {
  try {
    // Validate passwords match and meet requirements
    if (!passwordsMatch.value) {
      alert('Passwords do not match')
      return
    }

    if (!passwordValidation.value.isValid) {
      alert('Password does not meet requirements')
      return
    }

    const data = await apiRequest('/api/v1/users', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        first_name: addForm.value.first_name,
        last_name: addForm.value.last_name,
        email: addForm.value.email,
        password: addForm.value.password,
        role: addForm.value.role
      })
    })

    // Reset form
    addForm.value = {
      first_name: '',
      last_name: '',
      email: '',
      password: '',
      passwordConfirm: '',
      role: 'user'
    }

    showAddUserModal.value = false
    await fetchUsers()
    await fetchStats() // Refresh stats to show new user count
  } catch (error) {
    console.error('Failed to create user:', error)
    alert('Failed to create user: Network error')
  }
}

// Reset password (placeholder)
const resetPassword = (userId: string) => {
  // TODO: Implement reset password functionality
  alert('Password reset functionality is not yet implemented')
}

// Helper functions
const formatDate = (dateString: string | null) => {
  if (!dateString) return 'Never'
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffHours = Math.floor(diffMs / (1000 * 60 * 60))
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))

  if (diffHours < 1) return 'Just now'
  if (diffHours < 24) return `${diffHours} hours ago`
  if (diffDays === 1) return 'Yesterday'
  if (diffDays < 7) return `${diffDays} days ago`
  if (diffDays < 30) return `${Math.floor(diffDays / 7)} weeks ago`
  if (diffDays < 365) return `${Math.floor(diffDays / 30)} months ago`
  return date.toLocaleDateString()
}

const getRoleBadgeClass = (role: string) => {
  switch (role) {
    case 'admin':
      return 'bg-danger-500/10 text-danger-600 ring-danger-500/20'
    case 'manager':
      return 'bg-warning-500/10 text-warning-600 ring-warning-500/20'
    case 'user':
      return 'bg-primary-500/10 text-primary-600 ring-primary-500/20'
    case 'viewer':
      return 'bg-text/5 text-text-secondary ring-text/10'
    default:
      return 'bg-text/5 text-text-secondary ring-text/10'
  }
}

onMounted(() => {
  fetchUsers()
  fetchStats()
})

// Helper functions for OAuth provider badges
const getOAuthProviderBadgeClass = (providerType: string) => {
  const classes = {
    'github': 'bg-gray-500/10 text-gray-600 ring-gray-500/20',
    'google': 'bg-red-500/10 text-red-600 ring-red-500/20',
    'microsoft': 'bg-blue-500/10 text-blue-600 ring-blue-500/20',
    'authentik': 'bg-purple-500/10 text-purple-600 ring-purple-500/20',
    'custom': 'bg-indigo-500/10 text-indigo-600 ring-indigo-500/20'
  }
  return classes[providerType] || 'bg-blue-500/10 text-blue-600 ring-blue-500/20'
}

const getOAuthProviderDisplayName = (providerType: string) => {
  const names = {
    'github': 'GitHub',
    'google': 'Google',
    'microsoft': 'Microsoft',
    'authentik': 'Authentik',
    'custom': 'OAuth'
  }
  return names[providerType] || 'OAuth'
}

</script>
