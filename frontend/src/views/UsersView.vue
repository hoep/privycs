<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <UserGroupIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Users
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage user accounts, roles and permissions
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <button
              v-if="activeTab === 'users'"
              @click="showAddUserModal = true"
              type="button"
              class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors"
            >
              <PlusIcon class="h-5 w-5 mr-2" />
              Add user
            </button>
            <button
              v-if="activeTab === 'groups'"
              @click="showAddGroupModal = true"
              type="button"
              class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors"
            >
              <PlusIcon class="h-5 w-5 mr-2" />
              Create Group
            </button>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <button
              @click="activeTab = 'users'"
              :class="[
                activeTab === 'users'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === 'users' && 'bg-primary-50 dark:bg-primary-900/20'
              ]"
            >
              <UsersIcon class="h-4 w-4" />
              <span>Users</span>
            </button>
            <button
              @click="activeTab = 'ldap'"
              :class="[
                activeTab === 'ldap'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === 'ldap' && 'bg-primary-50 dark:bg-primary-900/20'
              ]"
            >
              <Square3Stack3DIcon class="h-4 w-4" />
              <span>AD/LDAP</span>
            </button>
            <button
              @click="activeTab = 'groups'"
              :class="[
                activeTab === 'groups'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === 'groups' && 'bg-primary-50 dark:bg-primary-900/20'
              ]"
            >
              <UserGroupIcon class="h-4 w-4" />
              <span>User Groups</span>
            </button>
            <button
              @click="activeTab = 'devices'; fetchDevices()"
              :class="[
                activeTab === 'devices'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === 'devices' && 'bg-primary-50 dark:bg-primary-900/20'
              ]"
            >
              <DevicePhoneMobileIcon class="h-4 w-4" />
              <span>Devices</span>
            </button>
          </nav>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Users Tab -->
      <div v-show="activeTab === 'users'">
      <!-- Enhanced Stats Overview Cards -->
      <div class="mt-8 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Total Users -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Users</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total_users || 0 }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <UserGroupIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">All registered users</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Active Users -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Users</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.active_users || 0 }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Enabled accounts</p>
          </div>
          <div class="h-1 bg-secondary-500"></div>
        </div>

        <!-- Online Now -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Online Now</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.online_users || 0 }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <SignalIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Currently active</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <!-- MFA Enabled -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">MFA Enabled</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.mfa_enabled_users || 0 }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ShieldCheckIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Multi-factor authentication</p>
          </div>
          <div class="h-1 bg-warning-500"></div>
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
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
            title="Table View"
          >
            <TableCellsIcon class="h-5 w-5" />
          </button>
          <button
            @click="viewMode = 'cards'"
            :class="[
              viewMode === 'cards'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
            title="Card View"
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
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
            {{ roleFilter ? roleFilter.charAt(0).toUpperCase() + roleFilter.slice(1) : 'All Roles' }}
            <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="roleFilter = ''; fetchUsers()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UsersIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                    All Roles
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="roleFilter = 'admin'; fetchUsers()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <ShieldCheckIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                    Admin
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="roleFilter = 'user'; fetchUsers()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UsersIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                    User
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="roleFilter = 'api'; fetchUsers()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <CommandLineIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                    API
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
      <div class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Users</h3>
              <p class="mt-1 text-sm text-text-secondary">{{ users.length }} user(s)</p>
            </div>
          </div>
        </div>

        <div class="overflow-x-auto" id="users-table-area">
          <table class="min-w-full divide-y divide-border">
                <thead class="bg-surface-secondary">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('name')" class="group inline-flex">
                      User
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'name' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'name' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('role')" class="group inline-flex">
                      Role
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'role' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'role' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Security</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('last_login_at')" class="group inline-flex">
                      Last Login
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'last_login_at' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'last_login_at' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Actions
                  </th>
                </tr>
              </thead>
                <tbody class="bg-surface divide-y divide-border">
                <tr v-for="(user, index) in users" :key="user.id" class="hover:bg-surface-hover transition-colors">
                  <td class="px-6 py-4 whitespace-nowrap">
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
                        <div class="text-sm font-medium text-text">{{ user.full_name || 'N/A' }}</div>
                        <div class="text-text-secondary text-xs">{{ user.email }}</div>
                        <div v-if="user.groups && user.groups.length > 0" class="flex flex-wrap gap-1 mt-1">
                          <span v-for="group in user.groups" :key="group.id" class="inline-flex items-center rounded-md bg-success-50 px-2 py-0.5 text-xs font-medium text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-500/10 dark:text-success-400 dark:ring-success-500/20">
                            {{ group.name }}
                          </span>
                        </div>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <Menu as="div" class="relative inline-block">
                      <MenuButton
                        class="inline-flex w-full justify-center items-center gap-x-2 rounded-lg bg-surface px-5 py-3.5 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-hover transition-colors min-w-[160px]"
                        :disabled="user.id === currentUserId"
                        :class="user.id === currentUserId ? 'opacity-50 cursor-not-allowed' : ''"
                      >
                        <component :is="getRoleIcon(user.role)" class="size-5 text-primary-600 dark:text-primary-400" />
                        {{ user.role.charAt(0).toUpperCase() + user.role.slice(1) }}
                        <ChevronUpDownIcon class="ml-auto size-5 text-text-tertiary" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-lg bg-surface border border-border shadow-lg" v-if="user.id !== currentUserId">
                          <div class="py-1.5">
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="updateUserRole(user.id, 'admin')"
                                :class="[active ? 'bg-primary-50 dark:bg-primary-900/20' : '', user.role === 'admin' ? 'font-semibold' : '', 'flex items-center px-5 py-3.5 text-sm w-full text-left text-text']"
                              >
                                <ShieldCheckIcon class="mr-3 size-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                                Admin
                                <CheckIcon v-if="user.role === 'admin'" class="ml-auto size-4 text-primary-600" />
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="updateUserRole(user.id, 'user')"
                                :class="[active ? 'bg-primary-50 dark:bg-primary-900/20' : '', user.role === 'user' ? 'font-semibold' : '', 'flex items-center px-5 py-3.5 text-sm w-full text-left text-text']"
                              >
                                <UsersIcon class="mr-3 size-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                                User
                                <CheckIcon v-if="user.role === 'user'" class="ml-auto size-4 text-primary-600" />
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button
                                @click="updateUserRole(user.id, 'api')"
                                :class="[active ? 'bg-primary-50 dark:bg-primary-900/20' : '', user.role === 'api' ? 'font-semibold' : '', 'flex items-center px-5 py-3.5 text-sm w-full text-left text-text']"
                              >
                                <CommandLineIcon class="mr-3 size-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                                API
                                <CheckIcon v-if="user.role === 'api'" class="ml-auto size-4 text-primary-600" />
                              </button>
                            </MenuItem>
                          </div>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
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
                  <td class="px-6 py-4 whitespace-nowrap">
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

                      <!-- LDAP Badge -->
                      <span v-if="(user as any).ldap_source" class="inline-flex items-center rounded-full bg-warning-500/10 px-2.5 py-0.5 text-xs font-medium text-warning-600 ring-1 ring-inset ring-warning-500/20">
                        LDAP
                      </span>

                      <!-- Password Only -->
                      <span v-if="!(user as any).oauth_providers?.length && !user.mfa_enabled && !user.passkeys_enabled && !(user as any).ldap_source" class="text-text-secondary text-xs">
                        Password
                      </span>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-text-secondary">{{ formatDate(user.last_login_at) }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm font-medium space-x-3">
                    <button
                      @click="editUser(user)"
                      class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                      title="Edit user"
                    >
                      <PencilIcon class="h-4 w-4" />
                    </button>
                    <button
                      @click="resetPassword(user.id)"
                      class="inline-flex items-center text-info-600 hover:text-info-900 dark:text-info-400 dark:hover:text-info-300 transition-colors"
                      title="Reset password"
                    >
                      <KeyIcon class="h-4 w-4" />
                    </button>
                    <button
                      v-if="user.id !== currentUserId"
                      @click="deleteUser(user.id)"
                      class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                      title="Delete user"
                    >
                      <TrashIcon class="h-4 w-4" />
                    </button>
                  </td>
                </tr>
                </tbody>
          </table>
        </div>

        <!-- Users Table Footer -->
        <div v-if="users.length > 0" class="px-6 py-4 border-t border-border flex items-center justify-between">
          <p class="text-sm text-text-secondary">Showing 1 to {{ users.length }} of {{ users.length }} user(s)</p>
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
                <Listbox :model-value="user.role" @update:model-value="(val) => updateUserRoleInline(user, val)">
                  <div class="relative inline-block">
                    <ListboxButton :class="[getRoleBadgeClass(user.role), 'inline-flex items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-medium ring-1 ring-inset cursor-pointer hover:opacity-80 transition-opacity']">
                      <component :is="getRoleIcon(user.role)" class="h-3.5 w-3.5" />
                      {{ user.role }}
                      <ChevronUpDownIcon class="h-3.5 w-3.5 opacity-50" />
                    </ListboxButton>
                    <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                      <ListboxOptions class="absolute z-[9999] mt-1 left-1/2 -translate-x-1/2 w-44 overflow-auto rounded-lg bg-surface border border-border py-1.5 shadow-lg">
                        <ListboxOption v-for="role in roleOptions" :key="role.value" :value="role.value" v-slot="{ active, selected }">
                          <div class="relative cursor-pointer select-none py-2.5 pl-10 pr-4 transition-colors"
                            :class="active ? 'bg-primary-50 dark:bg-primary-900/20' : ''">
                            <div class="flex items-center">
                              <component :is="role.icon" class="h-4 w-4 flex-shrink-0 text-primary-600 dark:text-primary-400" />
                              <span class="ml-2.5 block truncate text-sm" :class="selected ? 'font-semibold text-text' : 'font-normal text-text'">
                                {{ role.label }}
                              </span>
                            </div>
                            <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600">
                              <CheckIcon class="h-4 w-4" />
                            </span>
                          </div>
                        </ListboxOption>
                      </ListboxOptions>
                    </transition>
                  </div>
                </Listbox>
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
                <label class="block text-sm font-medium text-text mb-1.5">
                  Role
                </label>
                <Menu as="div" class="relative mt-1">
                  <MenuButton class="relative w-full cursor-pointer rounded-lg bg-surface py-3 pl-4 pr-10 text-left text-text ring-1 ring-inset ring-border hover:bg-surface-hover focus:outline-none focus:ring-2 focus:ring-primary-600 text-sm transition-colors">
                    <span class="flex items-center">
                      <component :is="getRoleIcon(editForm.role)" class="h-5 w-5 flex-shrink-0 text-primary-600 dark:text-primary-400" />
                      <span class="ml-3 block truncate capitalize">{{ editForm.role }}</span>
                    </span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                      <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                    </span>
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute z-[9999] mt-1 w-full overflow-auto rounded-lg bg-surface border border-border py-1.5 shadow-lg">
                      <MenuItem v-for="role in roleOptions" :key="role.value" v-slot="{ active }">
                        <button @click="editForm.role = role.value"
                          :class="[active ? 'bg-primary-50 dark:bg-primary-900/20' : '', editForm.role === role.value ? 'font-semibold' : '', 'flex items-center px-5 py-3.5 text-sm w-full text-left text-text']">
                          <component :is="role.icon" class="mr-3 h-5 w-5 flex-shrink-0 text-primary-600 dark:text-primary-400" />
                          {{ role.label }}
                          <CheckIcon v-if="editForm.role === role.value" class="ml-auto h-4 w-4 text-primary-600" />
                        </button>
                      </MenuItem>
                    </MenuItems>
                  </transition>
                </Menu>
              </div>

              <div>
                <label class="block text-sm font-medium text-text mb-2">
                  User Groups
                </label>
                <div class="space-y-2">
                  <div v-for="group in availableUserGroups" :key="group.id" class="flex items-center">
                    <input
                      :id="`group-${group.id}`"
                      type="checkbox"
                      :checked="editForm.groups?.includes(group.id)"
                      @change="toggleUserGroup(group.id)"
                      class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600"
                    />
                    <label :for="`group-${group.id}`" class="ml-2 text-sm text-text">
                      {{ group.group_name || group.name }}
                      <span v-if="group.description" class="text-text-secondary">- {{ group.description }}</span>
                    </label>
                  </div>
                  <div v-if="availableUserGroups.length === 0" class="text-sm text-text-secondary italic">
                    No user groups available
                  </div>
                </div>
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
      <!-- End Users Tab -->

      <!-- Groups Tab -->
      <div v-show="activeTab === 'groups'">
        <!-- Groups Stats -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
          <!-- Total Groups -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Groups</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ availableUserGroups.length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <UserGroupIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">All user groups</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Total Members -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Members</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalGroupMembers }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <UsersIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Users assigned to groups</p>
            </div>
            <div class="h-1 bg-secondary-500"></div>
          </div>

          <!-- Avg Members/Group -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Avg Members/Group</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ availableUserGroups.length > 0 ? (totalGroupMembers / availableUserGroups.length).toFixed(1) : '0' }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Average group size</p>
            </div>
            <div class="h-1 bg-success-500"></div>
          </div>
        </div>

        <!-- Groups Table -->
        <div class="bg-surface rounded-xl shadow-sm border border-border">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">User Groups</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ availableUserGroups.length }} group(s)</p>
              </div>
            </div>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortGroupsBy('name')" class="group inline-flex">
                      Group Name
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="groupsSortColumn === 'name' && groupsSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="groupsSortColumn === 'name' && groupsSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortGroupsBy('description')" class="group inline-flex">
                      Description
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="groupsSortColumn === 'description' && groupsSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="groupsSortColumn === 'description' && groupsSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortGroupsBy('member_count')" class="group inline-flex">
                      Members
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="groupsSortColumn === 'member_count' && groupsSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="groupsSortColumn === 'member_count' && groupsSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortGroupsBy('is_active')" class="group inline-flex">
                      Status
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="groupsSortColumn === 'is_active' && groupsSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="groupsSortColumn === 'is_active' && groupsSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="group in paginatedGroups" :key="group.id" class="hover:bg-surface-hover transition-colors">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-text">{{ group.group_name || group.name }}</div>
                  </td>
                  <td class="px-6 py-4">
                    <div class="text-sm text-text-secondary">{{ group.description || '-' }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-text">{{ group.member_count || 0 }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span :class="[
                      'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium',
                      group.is_active ? 'bg-primary-100 text-primary-800 dark:bg-primary-900/30 dark:text-primary-400' : 'bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-secondary'
                    ]">
                      {{ group.is_active ? 'Active' : 'Inactive' }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm font-medium space-x-3">
                    <button
                      @click="editGroup(group)"
                      class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                      title="Edit group"
                    >
                      <PencilIcon class="h-4 w-4" />
                    </button>
                    <button
                      @click="openManageMembersModal(group)"
                      class="inline-flex items-center text-success-600 hover:text-success-900 dark:text-success-400 dark:hover:text-success-300 transition-colors"
                      title="Manage members"
                    >
                      <UsersIcon class="h-5 w-5" />
                    </button>
                    <button
                      @click="confirmDeleteGroup(group)"
                      class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                      title="Delete group"
                    >
                      <TrashIcon class="h-4 w-4" />
                    </button>
                  </td>
                </tr>
                <tr v-if="paginatedGroups.length === 0">
                  <td colspan="5" class="px-6 py-12 text-center">
                    <div class="text-sm text-text-secondary">No user groups found</div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Groups Table Footer -->
          <div v-if="sortedGroups.length > 0" class="px-6 py-4 border-t border-border flex items-center justify-between">
            <p class="text-sm text-text-secondary">Showing {{ ((groupsPage - 1) * groupsPageSize) + 1 }} to {{ Math.min(groupsPage * groupsPageSize, sortedGroups.length) }} of {{ sortedGroups.length }} group(s)</p>
            <div v-if="groupsTotalPages > 1" class="flex items-center space-x-2">
              <button @click="groupsPage--" :disabled="groupsPage <= 1" class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Previous</button>
              <button @click="groupsPage++" :disabled="groupsPage >= groupsTotalPages" class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Next</button>
            </div>
          </div>
        </div>
      </div>
      <!-- End Groups Tab -->

      <!-- Devices Tab -->
      <div v-show="activeTab === 'devices'">
        <!-- Devices Stats -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
          <!-- Total Devices -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Devices</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ devices.length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <DevicePhoneMobileIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">All registered devices</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Compliant (Connected) -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Compliant</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ devices.filter(d => d.is_connected && d.user_id).length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Connected and assigned</p>
            </div>
            <div class="h-1 bg-secondary-500"></div>
          </div>

          <!-- Non-Compliant -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Non-Compliant</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ devices.filter(d => !d.is_connected).length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <XCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Offline devices</p>
            </div>
            <div class="h-1 bg-success-500"></div>
          </div>

          <!-- Pending (Unassigned) -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Pending</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ devices.filter(d => !d.user_id).length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <ExclamationTriangleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">No user assigned</p>
            </div>
            <div class="h-1 bg-warning-500"></div>
          </div>
        </div>

        <div class="mt-8">
          <div class="bg-surface rounded-xl shadow-sm border border-border">
            <div class="p-6 border-b border-border">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="text-lg font-semibold text-text">Devices</h3>
                  <p class="mt-1 text-sm text-text-secondary">{{ sortedDevices.length }} device(s) total</p>
                </div>
                <!-- Pagination Controls -->
                <div v-if="devicesTotalPages > 1" class="flex items-center space-x-1">
                  <button
                    @click="devicesCurrentPage = Math.max(1, devicesCurrentPage - 1)"
                    :disabled="devicesCurrentPage === 1"
                    class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
                  >
                    <ChevronLeftIcon class="h-5 w-5" />
                  </button>
                  <span class="text-sm text-text-secondary px-2">
                    {{ ((devicesCurrentPage - 1) * devicesPageSize) + 1 }}-{{ Math.min(devicesCurrentPage * devicesPageSize, sortedDevices.length) }} of {{ sortedDevices.length }}
                  </span>
                  <button
                    @click="devicesCurrentPage = Math.min(devicesTotalPages, devicesCurrentPage + 1)"
                    :disabled="devicesCurrentPage === devicesTotalPages"
                    class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
                  >
                    <ChevronRightIcon class="h-5 w-5" />
                  </button>
                </div>
              </div>
            </div>

          <!-- Loading -->
          <div v-if="devicesLoading" class="flex items-center justify-center py-16">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-500"></div>
            <span class="ml-3 text-text-secondary">Loading devices...</span>
          </div>

          <div v-else class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider w-48">
                    <button @click="sortDevicesBy('name')" class="group inline-flex">
                      Device
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="devicesSortColumn === 'name' && devicesSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="devicesSortColumn === 'name' && devicesSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortDevicesBy('protocol')" class="group inline-flex">
                      Protocol
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="devicesSortColumn === 'protocol' && devicesSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="devicesSortColumn === 'protocol' && devicesSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortDevicesBy('interface')" class="group inline-flex">
                      Interface
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="devicesSortColumn === 'interface' && devicesSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="devicesSortColumn === 'interface' && devicesSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider w-1/3">
                    <button @click="sortDevicesBy('user')" class="group inline-flex">
                      Assigned User
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="devicesSortColumn === 'user' && devicesSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="devicesSortColumn === 'user' && devicesSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortDevicesBy('status')" class="group inline-flex">
                      Status
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="devicesSortColumn === 'status' && devicesSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="devicesSortColumn === 'status' && devicesSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="device in paginatedDevices" :key="`${device.protocol}-${device.id}`" class="hover:bg-surface-secondary transition-colors">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center space-x-3">
                      <PeerAvatar :peer-type="device.peer_type || device.client_type || 'other'" size="md" />
                      <div>
                        <div class="text-sm font-medium text-text">{{ device.connection_name || device.identifier || '-' }}</div>
                        <div class="text-xs text-text-tertiary">{{ getDeviceVirtualIP(device) }}</div>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center" :title="device.protocol === 'wireguard' ? 'WireGuard' : device.protocol === 'openvpn' ? 'OpenVPN' : 'IPSec/IKEv2'">
                      <!-- WireGuard Official Logo (brand color: #88171A) -->
                      <svg v-if="device.protocol === 'wireguard'" class="h-5 w-5" viewBox="0 0 24 24" fill="#88171A">
                        <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                      </svg>
                      <!-- OpenVPN Official Logo (brand color: #EA7E20) -->
                      <svg v-else-if="device.protocol === 'openvpn'" class="h-5 w-5" viewBox="0 0 24 24" fill="#EA7E20">
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                      <!-- IPSec Icon -->
                      <StrongSwanIcon v-else class="h-5 w-5 text-info-500" />
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span class="text-sm text-text-secondary">{{ device.interface_name || '-' }}</span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <Menu as="div" class="relative inline-block text-left">
                      <MenuButton class="inline-flex w-full items-center gap-x-2 rounded-lg bg-surface px-5 py-3.5 text-sm text-text ring-1 ring-inset ring-border hover:bg-surface-hover min-w-[260px] transition-colors">
                        <UserIcon v-if="device.user_id && deviceUserName(device.user_id)" class="size-6 text-primary-600 dark:text-primary-400 flex-shrink-0" />
                        <span v-if="device.user_id && deviceUserName(device.user_id)" class="truncate max-w-[200px] font-medium">{{ deviceUserName(device.user_id) }}</span>
                        <span v-else class="text-text-tertiary italic">No user assigned</span>
                        <ChevronUpDownIcon class="ml-auto size-5 text-text-tertiary flex-shrink-0" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems class="absolute left-0 z-10 mt-1 w-80 origin-top-left rounded-lg bg-surface border border-border shadow-xl ring-1 ring-black/5 max-h-96 overflow-hidden">
                          <div class="px-3 py-2 border-b border-border">
                            <p class="text-xs font-semibold text-text-tertiary uppercase tracking-wider">Assign User</p>
                          </div>
                          <div class="max-h-80 overflow-y-auto py-1">
                            <MenuItem v-slot="{ active }">
                              <button @click="reassignDevice(device, '')" :class="[active ? 'bg-red-50 dark:bg-red-900/10' : '', 'flex items-center gap-3 px-5 py-3.5 text-sm w-full text-left']">
                                <span class="flex items-center justify-center size-9 rounded-full bg-red-100 dark:bg-red-900/30">
                                  <XCircleIcon class="size-4 text-red-500" aria-hidden="true" />
                                </span>
                                <span class="font-medium text-red-600 dark:text-red-400">Remove assignment</span>
                              </button>
                            </MenuItem>
                            <div class="mx-3 my-1 border-t border-border"></div>
                            <MenuItem v-for="u in users" :key="u.id" v-slot="{ active }">
                              <button @click="reassignDevice(device, u.id)" :class="[active ? 'bg-surface-tertiary' : '', device.user_id === u.id ? 'bg-primary-50 dark:bg-primary-900/20' : '', 'flex items-center gap-3 px-5 py-3.5 text-sm w-full text-left']">
                                <span :class="[device.user_id === u.id ? 'bg-primary-100 dark:bg-primary-900/40 ring-1 ring-primary-300 dark:ring-primary-700' : 'bg-surface-secondary', 'flex items-center justify-center size-8 rounded-full flex-shrink-0']">
                                  <span class="text-xs font-semibold" :class="device.user_id === u.id ? 'text-primary-700 dark:text-primary-300' : 'text-text-secondary'">{{ (u.first_name?.[0] || '').toUpperCase() }}{{ (u.last_name?.[0] || '').toUpperCase() }}</span>
                                </span>
                                <div class="min-w-0 flex-1">
                                  <div class="truncate font-medium text-text">{{ u.first_name }} {{ u.last_name }}</div>
                                  <div class="truncate text-xs text-text-tertiary">{{ u.email }}</div>
                                </div>
                                <CheckIcon v-if="device.user_id === u.id" class="size-4 text-primary-600 flex-shrink-0" />
                              </button>
                            </MenuItem>
                          </div>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span :class="[
                      'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium',
                      device.is_connected
                        ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
                        : 'bg-surface-secondary text-text-secondary'
                    ]">
                      {{ device.is_connected ? 'Connected' : 'Offline' }}
                    </span>
                  </td>
                </tr>
                <tr v-if="devices.length === 0 && !devicesLoading">
                  <td colspan="5" class="px-6 py-12 text-center">
                    <div class="text-sm text-text-secondary">No devices found</div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Bottom Pagination Info -->
          <div v-if="sortedDevices.length > 0" class="px-6 py-4 border-t border-border flex items-center justify-between">
            <p class="text-sm text-text-secondary">Showing {{ ((devicesCurrentPage - 1) * devicesPageSize) + 1 }} to {{ Math.min(devicesCurrentPage * devicesPageSize, sortedDevices.length) }} of {{ sortedDevices.length }} device(s)</p>
            <div v-if="devicesTotalPages > 1" class="flex items-center space-x-2">
              <button @click="devicesCurrentPage--" :disabled="devicesCurrentPage <= 1" class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Previous</button>
              <button @click="devicesCurrentPage++" :disabled="devicesCurrentPage >= devicesTotalPages" class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Next</button>
            </div>
          </div>
        </div>
      </div>
      </div>
      <!-- End Devices Tab -->

      <!-- AD/LDAP Tab -->
      <div v-show="activeTab === 'ldap'">
        <LDAPSyncSettings />

        <!-- LDAP Stats -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8 mt-8">
          <!-- Total LDAP Users -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total LDAP Users</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ ldapUsers.length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <Square3Stack3DIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Users from directory</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Active -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ ldapUsers.filter(u => (u.status || 'active') === 'active').length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Active LDAP accounts</p>
            </div>
            <div class="h-1 bg-secondary-500"></div>
          </div>

          <!-- Synced -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Synced</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ ldapUsers.filter(u => u.updated_at).length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <ArrowPathIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Successfully synced</p>
            </div>
            <div class="h-1 bg-success-500"></div>
          </div>
        </div>

        <!-- Synced Users Table -->
        <div class="mt-8">
          <div class="bg-surface rounded-xl shadow-sm border border-border">
            <div class="px-6 py-4 border-b border-border flex items-center justify-between">
              <div>
                <h3 class="text-base font-semibold text-text">Synced Users</h3>
                <p class="text-xs text-text-secondary mt-0.5">Users imported from LDAP / Active Directory</p>
              </div>
              <div class="flex items-center space-x-2">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300">
                  {{ ldapUsers.length }} synced
                </span>
                <button @click="fetchLdapUsers" class="p-1.5 rounded-lg text-text-secondary hover:text-text hover:bg-surface-hover transition-colors" title="Refresh">
                  <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loadingLdapUsers }" />
                </button>
              </div>
            </div>

            <div v-if="loadingLdapUsers" class="flex items-center justify-center py-12">
              <ArrowPathIcon class="h-6 w-6 animate-spin text-text-tertiary" />
            </div>

            <div v-else-if="ldapUsers.length === 0" class="px-6 py-12 text-center">
              <Square3Stack3DIcon class="mx-auto h-10 w-10 text-text-tertiary" />
              <p class="mt-3 text-sm text-text-secondary">No LDAP-synced users yet</p>
              <p class="mt-1 text-xs text-text-tertiary">Configure and run a sync to import users from your directory</p>
            </div>

            <div v-else class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead class="bg-surface-secondary">
                  <tr>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer hover:text-text" @click="toggleLdapSort('name')">
                      <div class="flex items-center space-x-1">
                        <span>Name</span>
                        <ChevronUpDownIcon v-if="ldapSortColumn !== 'name'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="ldapSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronDownIcon v-else class="h-3.5 w-3.5" />
                      </div>
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer hover:text-text" @click="toggleLdapSort('email')">
                      <div class="flex items-center space-x-1">
                        <span>Email</span>
                        <ChevronUpDownIcon v-if="ldapSortColumn !== 'email'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="ldapSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronDownIcon v-else class="h-3.5 w-3.5" />
                      </div>
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Role</th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">LDAP DN</th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer hover:text-text" @click="toggleLdapSort('updated_at')">
                      <div class="flex items-center space-x-1">
                        <span>Last Sync</span>
                        <ChevronUpDownIcon v-if="ldapSortColumn !== 'updated_at'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="ldapSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronDownIcon v-else class="h-3.5 w-3.5" />
                      </div>
                    </th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-border">
                  <tr v-for="u in paginatedLdapUsers" :key="u.id" class="hover:bg-surface-hover transition-colors">
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center space-x-3">
                        <UserAvatar :user="u" size="sm" />
                        <div>
                          <div class="text-sm font-medium text-text">{{ u.first_name }} {{ u.last_name }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">{{ u.email }}</td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span :class="[
                        u.role === 'admin' ? 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300' : 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300',
                        'inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium'
                      ]">{{ u.role }}</span>
                    </td>
                    <td class="px-6 py-4 text-xs text-text-tertiary font-mono max-w-xs truncate" :title="u.ldap_dn">{{ u.ldap_dn || '-' }}</td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span :class="[
                        u.status === 'active' ? 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-300' : 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-300',
                        'inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium'
                      ]">{{ u.status || 'active' }}</span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">{{ formatRelativeTime(u.updated_at) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- LDAP Table Footer -->
            <div v-if="sortedLdapUsers.length > 0" class="px-6 py-4 border-t border-border flex items-center justify-between">
              <p class="text-sm text-text-secondary">Showing {{ ((ldapPage - 1) * ldapPageSize) + 1 }} to {{ Math.min(ldapPage * ldapPageSize, sortedLdapUsers.length) }} of {{ sortedLdapUsers.length }} user(s)</p>
              <div v-if="ldapTotalPages > 1" class="flex items-center space-x-2">
                <button @click="ldapPage--" :disabled="ldapPage <= 1" class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Previous</button>
                <button @click="ldapPage++" :disabled="ldapPage >= ldapTotalPages" class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Next</button>
              </div>
            </div>
          </div>
        </div>
      </div>
      <!-- End AD/LDAP Tab -->
    </div>

    <!-- Add User Modal -->
    <div v-if="showAddUserModal" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
      <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0" style="overflow: visible;">
        <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity" aria-hidden="true" @click="showAddUserModal = false"></div>

        <!-- This element is to trick the browser into centering the modal contents. -->
        <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

        <div class="relative inline-block transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 sm:align-middle" style="overflow: visible;">
          <div>
            <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-success-500/10">
              <UserGroupIcon class="h-6 w-6 text-success-600" aria-hidden="true" />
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
                    passwordValidation.isValid ? 'ring-border' : 'ring-error-500'
                  ]"
                />
                <div v-if="addForm.password" class="mt-2 space-y-1">
                  <div class="flex items-center space-x-2">
                    <CheckCircleIcon v-if="passwordValidation.hasMinLength" class="h-4 w-4 text-success-500" />
                    <XCircleIcon v-else class="h-4 w-4 text-error-500" />
                    <span :class="passwordValidation.hasMinLength ? 'text-success-600' : 'text-error-600'" class="text-xs">At least 8 characters</span>
                  </div>
                  <div class="flex items-center space-x-2">
                    <CheckCircleIcon v-if="passwordValidation.hasUppercase" class="h-4 w-4 text-success-500" />
                    <XCircleIcon v-else class="h-4 w-4 text-error-500" />
                    <span :class="passwordValidation.hasUppercase ? 'text-success-600' : 'text-error-600'" class="text-xs">One uppercase letter</span>
                  </div>
                  <div class="flex items-center space-x-2">
                    <CheckCircleIcon v-if="passwordValidation.hasLowercase" class="h-4 w-4 text-success-500" />
                    <XCircleIcon v-else class="h-4 w-4 text-error-500" />
                    <span :class="passwordValidation.hasLowercase ? 'text-success-600' : 'text-error-600'" class="text-xs">One lowercase letter</span>
                  </div>
                  <div class="flex items-center space-x-2">
                    <CheckCircleIcon v-if="passwordValidation.hasNumber" class="h-4 w-4 text-success-500" />
                    <XCircleIcon v-else class="h-4 w-4 text-error-500" />
                    <span :class="passwordValidation.hasNumber ? 'text-success-600' : 'text-error-600'" class="text-xs">One number</span>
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
                    passwordsMatch ? 'ring-border' : 'ring-error-500'
                  ]"
                />
                <p v-if="addForm.passwordConfirm && !passwordsMatch" class="mt-1 text-xs text-error-600">Passwords do not match</p>
              </div>

              <div>
                <label class="block text-sm font-medium text-text mb-1.5">
                  Role
                </label>
                <Menu as="div" class="relative mt-1">
                  <MenuButton class="relative w-full cursor-pointer rounded-lg bg-surface py-3 pl-4 pr-10 text-left text-text ring-1 ring-inset ring-border hover:bg-surface-hover focus:outline-none focus:ring-2 focus:ring-primary-600 text-sm transition-colors">
                    <span class="flex items-center">
                      <component :is="getRoleIcon(addForm.role)" class="h-5 w-5 flex-shrink-0 text-primary-600 dark:text-primary-400" />
                      <span class="ml-3 block truncate capitalize">{{ addForm.role }}</span>
                    </span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                      <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                    </span>
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute z-[9999] mt-1 w-full overflow-auto rounded-lg bg-surface border border-border py-1.5 shadow-lg">
                      <MenuItem v-for="role in roleOptions" :key="role.value" v-slot="{ active }">
                        <button @click="addForm.role = role.value"
                          :class="[active ? 'bg-primary-50 dark:bg-primary-900/20' : '', addForm.role === role.value ? 'font-semibold' : '', 'flex items-center px-5 py-3.5 text-sm w-full text-left text-text']">
                          <component :is="role.icon" class="mr-3 h-5 w-5 flex-shrink-0 text-primary-600 dark:text-primary-400" />
                          {{ role.label }}
                          <CheckIcon v-if="addForm.role === role.value" class="ml-auto h-4 w-4 text-primary-600" />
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
                    : 'bg-surface-secondary text-text-tertiary cursor-not-allowed'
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

  <!-- Add/Edit Group Modal -->
  <TransitionRoot :show="showAddGroupModal || showEditGroupModal" as="template">
    <Dialog as="div" class="relative z-50" @close="closeGroupModal">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/75 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-visible rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
              <div>
                <div class="mt-3 text-center sm:mt-0 sm:text-left">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                    {{ showEditGroupModal ? 'Edit Group' : 'Create Group' }}
                  </DialogTitle>
                  <div class="mt-4 space-y-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">
                        Group Name *
                      </label>
                      <input
                        v-model="groupForm.name"
                        type="text"
                        class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500"
                        placeholder="Engineering, Admins, etc."
                      />
                    </div>

                    <div>
                      <label class="block text-sm font-medium text-text mb-1">
                        Description
                      </label>
                      <textarea
                        v-model="groupForm.description"
                        rows="3"
                        class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500"
                        placeholder="Optional description..."
                      ></textarea>
                    </div>

                    <div class="flex items-center">
                      <input
                        v-model="groupForm.is_active"
                        type="checkbox"
                        id="group_active"
                        class="h-4 w-4 rounded border-border text-success-600 focus:ring-success-600"
                      />
                      <label for="group_active" class="ml-2 text-sm text-text">Active</label>
                    </div>

                    <!-- Current Members Display (Edit Mode Only) -->
                    <div v-if="showEditGroupModal" class="mt-4">
                      <label class="block text-sm font-medium text-text mb-2">
                        Current Members ({{ currentGroupMembers.length }})
                      </label>
                      <div v-if="loadingGroupMembers" class="text-sm text-text-secondary italic">
                        Loading members...
                      </div>
                      <div v-else-if="currentGroupMembers.length === 0" class="text-sm text-text-secondary italic">
                        No members in this group
                      </div>
                      <div v-else class="max-h-40 overflow-y-auto border border-border rounded-md">
                        <ul class="divide-y divide-border">
                          <li v-for="member in currentGroupMembers" :key="member.user_id" class="px-3 py-2 hover:bg-surface-tertiary">
                            <div class="flex items-center justify-between">
                              <div class="flex-1 min-w-0">
                                <p class="text-sm font-medium text-text truncate">
                                  {{ member.full_name || member.email }}
                                </p>
                                <p v-if="member.full_name" class="text-xs text-text-secondary truncate">
                                  {{ member.email }}
                                </p>
                              </div>
                              <CheckCircleIcon class="h-5 w-5 text-success-500 flex-shrink-0" />
                            </div>
                          </li>
                        </ul>
                      </div>
                      <p class="mt-1 text-xs text-text-secondary">
                        To add or remove members, edit individual users and update their group assignments.
                      </p>
                    </div>
                  </div>
                </div>
              </div>
              <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                <button
                  @click="saveGroup"
                  :disabled="!groupForm.name"
                  type="button"
                  class="inline-flex w-full justify-center rounded-md bg-success-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-success-500 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  {{ showEditGroupModal ? 'Save Changes' : 'Create Group' }}
                </button>
                <button
                  @click="closeGroupModal"
                  type="button"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto"
                >
                  Cancel
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- Manage Members Modal - Tailwind Plus Style -->
  <TransitionRoot :show="showManageMembersModal" as="template">
    <Dialog as="div" class="relative z-50" @close="showManageMembersModal = false">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/75 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-3xl sm:p-6">
              <div>
                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <Square3Stack3DIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                      Manage Members - {{ selectedGroupForMembers?.group_name || selectedGroupForMembers?.name }}
                    </DialogTitle>
                    <p class="text-sm text-text-secondary mt-1">
                      Assign and remove users from this group
                    </p>
                  </div>
                </div>

                <!-- Two Column Layout: Available Users (Left) and Assigned Users (Right) -->
                <div class="mt-6 grid grid-cols-2 gap-6">
                  <!-- Available Users (LEFT) -->
                  <div>
                    <h4 class="text-sm font-medium text-text mb-3">
                      Available Users ({{ availableUsers.length }})
                    </h4>
                    <div class="border border-border rounded-lg max-h-96 overflow-y-auto">
                      <div v-if="availableUsers.length === 0" class="p-4 text-center text-sm text-text-secondary">
                        All users are assigned
                      </div>
                      <div
                        v-for="user in availableUsers"
                        :key="user.id"
                        class="p-3 border-b border-border last:border-b-0 hover:bg-surface-hover flex items-center justify-between"
                      >
                        <div class="flex items-center space-x-3">
                          <UserIcon class="h-5 w-5 text-text-secondary" />
                          <div>
                            <p class="text-sm font-medium text-text">{{ user.first_name }} {{ user.last_name }}</p>
                            <p class="text-xs text-text-secondary">{{ user.email }}</p>
                          </div>
                        </div>
                        <button
                          @click="addUserToGroup(user)"
                          class="p-1 text-success-600 hover:text-success-700 dark:text-success-400 dark:hover:text-success-300"
                          title="Add to group"
                        >
                          <PlusCircleIcon class="h-5 w-5" />
                        </button>
                      </div>
                    </div>
                  </div>

                  <!-- Assigned Users (RIGHT) -->
                  <div>
                    <h4 class="text-sm font-medium text-text mb-3">
                      Assigned Users ({{ assignedGroupUsers.length }})
                    </h4>
                    <div class="border border-border rounded-lg max-h-96 overflow-y-auto">
                      <div v-if="assignedGroupUsers.length === 0" class="p-4 text-center text-sm text-text-secondary">
                        No users assigned
                      </div>
                      <div
                        v-for="user in assignedGroupUsers"
                        :key="user.id"
                        class="p-3 border-b border-border last:border-b-0 hover:bg-surface-hover flex items-center justify-between"
                      >
                        <div class="flex items-center space-x-3">
                          <UserIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                          <div>
                            <p class="text-sm font-medium text-text">{{ user.first_name }} {{ user.last_name }}</p>
                            <p class="text-xs text-text-secondary">{{ user.email }}</p>
                          </div>
                        </div>
                        <button
                          @click="removeUserFromGroup(user)"
                          class="p-1 text-error-600 hover:text-error-700 dark:text-error-400 dark:hover:text-error-300"
                          title="Remove from group"
                        >
                          <MinusCircleIcon class="h-5 w-5" />
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
              <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                <button
                  @click="showManageMembersModal = false"
                  type="button"
                  class="inline-flex w-full justify-center rounded-md bg-success-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-success-500 sm:ml-3 sm:w-auto"
                >
                  Done
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- Delete Group Confirmation Modal -->
  <div v-if="showDeleteGroupModal" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
      <div class="fixed inset-0 bg-black/75 transition-opacity" aria-hidden="true" @click="cancelDeleteGroup"></div>

      <!-- This element is to trick the browser into centering the modal contents. -->
      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

      <div class="relative inline-block transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 sm:align-middle">
        <div class="sm:flex sm:items-start">
          <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
            <ExclamationTriangleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
          </div>
          <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
            <h3 class="text-base font-semibold leading-6 text-text" id="modal-title">
              Delete User Group
            </h3>
            <div class="mt-2">
              <p class="text-sm text-text-secondary">
                Are you sure you want to delete the group <span class="font-semibold text-text">"{{ groupToDelete?.name }}"</span>?
              </p>
              <p class="mt-2 text-sm text-text-secondary">
                This action cannot be undone. Group members will not be deleted and will remain in the system.
              </p>
            </div>
          </div>
        </div>
        <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
          <button
            type="button"
            @click="deleteGroup"
            class="inline-flex w-full justify-center rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 sm:ml-3 sm:w-auto"
          >
            Delete Group
          </button>
          <button
            type="button"
            @click="cancelDeleteGroup"
            class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>
  </div>

</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest, buildApiUrl } from '@/config/api'
import { listConnections, updateConnection } from '@/services/unifiedVpnApi'
import { useAuthStore } from '@/stores/auth'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import { Menu, MenuButton, MenuItem, MenuItems, TransitionRoot, Dialog, DialogPanel, DialogTitle, TransitionChild, Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import UserAvatar from '@/components/ui/UserAvatar.vue'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import LDAPSyncSettings from '@/views/settings/LDAPSyncSettings.vue'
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
  PencilIcon,
  KeyIcon,
  PlusIcon,
  UsersIcon,
  TrashIcon,
  EyeIcon,
  XCircleIcon,
  CheckIcon,
  ExclamationTriangleIcon,
  UserIcon,
  PlusCircleIcon,
  MinusCircleIcon,
  Square3Stack3DIcon,
  DevicePhoneMobileIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  CommandLineIcon,
  ArrowPathIcon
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
const { showConfirm } = useDialog()
const { showToast } = useToast()
const currentUserId = computed(() => authStore.user?.id)

const users = ref<User[]>([])
const stats = ref<UserStats>({} as UserStats)
const loading = ref(false)
const viewMode = ref<'table' | 'cards'>('table')
const searchQuery = ref('')
const roleFilter = ref('')
const sortColumn = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc' | null>(null)
// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const userPathToTab: Record<string, string> = { 'list': 'users', 'groups': 'groups', 'devices': 'devices', 'ldap': 'ldap' }
const userTabToPath: Record<string, string> = { 'users': 'list', 'groups': 'groups', 'devices': 'devices', 'ldap': 'ldap' }
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return userPathToTab[segment] || 'users'
}
const activeTab = ref(getTabFromPath())
watch(activeTab, (newTab) => {
  const pathSegment = userTabToPath[newTab] || newTab
  const targetPath = `/users/${pathSegment}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

// Groups sorting and pagination state
const groupsSortColumn = ref<string | null>(null)
const groupsSortOrder = ref<'asc' | 'desc' | null>(null)
const groupsPage = ref(1)
const groupsPageSize = 20
const showAddUserModal = ref(false)
const showEditModal = ref(false)
const showAddGroupModal = ref(false)
const showEditGroupModal = ref(false)
const showDeleteGroupModal = ref(false)
const showManageMembersModal = ref(false)
const groupToDelete = ref<{id: string, name: string} | null>(null)
const selectedGroupForMembers = ref<any>(null)
const assignedGroupUsers = ref<User[]>([])
const loadingGroupUsers = ref(false)
const editForm = ref({
  id: '',
  first_name: '',
  last_name: '',
  email: '',
  role: 'user',
  groups: [] as string[]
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
  { value: 'admin', label: 'Admin', icon: ShieldCheckIcon },
  { value: 'user', label: 'User', icon: UsersIcon },
  { value: 'api', label: 'API', icon: CommandLineIcon }
])

// User Groups
const availableUserGroups = ref<Array<{id: string, group_name: string, name?: string, description?: string, is_active?: boolean, member_count?: number, network_count?: number}>>([])

const groupForm = ref({
  id: '',
  name: '',
  description: '',
  is_active: true
})

const currentGroupMembers = ref<Array<{user_id: string, email: string, full_name: string}>>([])
const loadingGroupMembers = ref(false)

const toggleUserGroup = (groupId: string) => {
  if (!editForm.value.groups) {
    editForm.value.groups = []
  }
  const index = editForm.value.groups.indexOf(groupId)
  if (index > -1) {
    editForm.value.groups.splice(index, 1)
  } else {
    editForm.value.groups.push(groupId)
  }
}

// Available users for group member assignment
const availableUsers = computed(() => {
  const assignedIds = new Set(assignedGroupUsers.value.map(u => u.id))
  return users.value.filter(u => !assignedIds.has(u.id))
})

// Group stats
const totalGroupMembers = computed(() => {
  return availableUserGroups.value.reduce((sum, g) => sum + (g.member_count || 0), 0)
})

const activeGroupsCount = computed(() => {
  return availableUserGroups.value.filter(g => g.is_active).length
})

// Groups sorting function
const sortGroupsBy = (column: string) => {
  if (groupsSortColumn.value === column) {
    // Toggle sort order
    if (groupsSortOrder.value === 'asc') {
      groupsSortOrder.value = 'desc'
    } else if (groupsSortOrder.value === 'desc') {
      groupsSortColumn.value = null
      groupsSortOrder.value = null
    } else {
      groupsSortOrder.value = 'asc'
    }
  } else {
    groupsSortColumn.value = column
    groupsSortOrder.value = 'asc'
  }
}

// Sorted groups computed property
const sortedGroups = computed(() => {
  if (!groupsSortColumn.value || !groupsSortOrder.value) {
    return availableUserGroups.value
  }

  return [...availableUserGroups.value].sort((a, b) => {
    // Map 'name' to 'group_name' for API compatibility
    const column = groupsSortColumn.value === 'name' ? 'group_name' : groupsSortColumn.value
    const aVal = a[column as keyof typeof a]
    const bVal = b[column as keyof typeof b]

    // Handle null/undefined values
    if (aVal === null || aVal === undefined) return 1
    if (bVal === null || bVal === undefined) return -1

    // Compare values
    let result = 0
    if (typeof aVal === 'string' && typeof bVal === 'string') {
      result = aVal.localeCompare(bVal)
    } else if (typeof aVal === 'number' && typeof bVal === 'number') {
      result = aVal - bVal
    } else if (typeof aVal === 'boolean' && typeof bVal === 'boolean') {
      result = (aVal === bVal) ? 0 : aVal ? -1 : 1
    }

    return groupsSortOrder.value === 'asc' ? result : -result
  })
})

const groupsTotalPages = computed(() => Math.ceil(sortedGroups.value.length / groupsPageSize))

const paginatedGroups = computed(() => {
  const start = (groupsPage.value - 1) * groupsPageSize
  return sortedGroups.value.slice(start, start + groupsPageSize)
})

// Group CRUD
const editGroup = async (group: any) => {
  groupForm.value = {
    id: group.id,
    name: group.group_name || group.name,
    description: group.description || '',
    is_active: group.is_active
  }

  // Load current group members
  loadingGroupMembers.value = true
  currentGroupMembers.value = []

  try {
    const url = buildApiUrl(`/api/v1/user-groups/${group.id}/members`)
    const data = await apiRequest(url)
    if (data && data.success && Array.isArray(data.data)) {
      currentGroupMembers.value = data.data.map((member: any) => ({
        user_id: member.user_id,
        email: member.email || '',
        full_name: member.full_name || ''
      }))
    }
  } catch (error) {
    console.error('Failed to load group members:', error)
  } finally {
    loadingGroupMembers.value = false
  }

  showEditGroupModal.value = true
}

const confirmDeleteGroup = (group: any) => {
  groupToDelete.value = {
    id: group.id,
    name: group.group_name || group.name
  }
  showDeleteGroupModal.value = true
}

const deleteGroup = async () => {
  if (!groupToDelete.value) return

  try {
    await apiRequest(buildApiUrl(`/api/v1/user-groups/${groupToDelete.value.id}`), {
      method: 'DELETE'
    })
    showDeleteGroupModal.value = false
    groupToDelete.value = null
    await fetchUserGroups()
  } catch (error) {
    console.error('Failed to delete group:', error)
    showToast('Failed to delete group', 'error')
  }
}

const cancelDeleteGroup = () => {
  showDeleteGroupModal.value = false
  groupToDelete.value = null
}

const closeGroupModal = () => {
  showAddGroupModal.value = false
  showEditGroupModal.value = false
  currentGroupMembers.value = []
  groupForm.value = { id: '', name: '', description: '', is_active: true }
}

const saveGroup = async () => {
  // Client-side duplicate check before API call
  if (!groupForm.value.id) {
    const duplicate = availableUserGroups.value.find(
      (g: any) => g.group_name?.toLowerCase() === groupForm.value.name?.toLowerCase()
    )
    if (duplicate) {
      showToast('A user group with this name already exists', 'error')
      return
    }
  }

  try {
    if (groupForm.value.id) {
      // Update existing group
      await apiRequest(buildApiUrl(`/api/v1/user-groups/${groupForm.value.id}`), {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          group_name: groupForm.value.name,
          description: groupForm.value.description,
          is_active: groupForm.value.is_active
        })
      })
    } else {
      // Create new group
      await apiRequest(buildApiUrl('/api/v1/user-groups'), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          group_name: groupForm.value.name,
          description: groupForm.value.description,
          is_active: groupForm.value.is_active
        })
      })
    }
    closeGroupModal()
    await fetchUserGroups()
  } catch (error: any) {
    const msg = error?.message || ''
    if (msg.includes('409') || msg.includes('already exists')) {
      showToast('A user group with this name already exists', 'error')
    } else {
      showToast('Failed to save group', 'error')
    }
  }
}

// Manage Members Modal Functions
const openManageMembersModal = async (group: any) => {
  selectedGroupForMembers.value = group
  showManageMembersModal.value = true
  loadingGroupUsers.value = true
  try {
    const url = buildApiUrl(`/api/v1/user-groups/${group.id}/members`)
    const data = await apiRequest(url)
    assignedGroupUsers.value = data.data || []
  } catch (error) {
    console.error('Failed to load group members:', error)
    assignedGroupUsers.value = []
  } finally {
    loadingGroupUsers.value = false
  }
}

const triggerNetworkAccessSync = async () => {
  try {
    const syncUrl = buildApiUrl('/api/v1/network-access/sync')
    await apiRequest(syncUrl, { method: 'POST' })
  } catch {
    // Sync is best-effort; periodic sync will catch up
  }
}

const addUserToGroup = async (user: User) => {
  try {
    const url = buildApiUrl(`/api/v1/user-groups/${selectedGroupForMembers.value.id}/members`)
    await apiRequest(url, {
      method: 'POST',
      body: JSON.stringify({ user_id: user.id })
    })
    assignedGroupUsers.value.push(user)
    await fetchUserGroups()
    await triggerNetworkAccessSync()
  } catch (error) {
    console.error('Failed to add user to group:', error)
    showToast('Failed to add user to group', 'error')
  }
}

const removeUserFromGroup = async (user: any) => {
  try {
    const userId = user.user_id || user.id
    const url = buildApiUrl(`/api/v1/user-groups/${selectedGroupForMembers.value.id}/members/${userId}`)
    await apiRequest(url, { method: 'DELETE' })
    assignedGroupUsers.value = assignedGroupUsers.value.filter(u => u.id !== user.id)
    await fetchUserGroups()
    await triggerNetworkAccessSync()
  } catch (error) {
    console.error('Failed to remove user from group:', error)
    showToast('Failed to remove user from group', 'error')
  }
}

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
    users.value = (data.users || []).filter((u: any) => u.role !== 'system')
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

// Update user role inline from card dropdown
const updateUserRoleInline = async (user: any, newRole: string) => {
  if (user.role === newRole || user.id === currentUserId.value) return
  await updateUserRole(user.id, newRole)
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
  const confirmed = await showConfirm({
    title: 'Delete User',
    message: 'Are you sure you want to delete this user? This action cannot be undone.',
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  try {
    const data = await apiRequest(`/api/v1/users/${userId}`, {
      method: 'DELETE'
    })

    await fetchUsers()
    await fetchStats()
  } catch (error) {
    console.error('Failed to delete user:', error)
    showToast('Failed to delete user', 'error')
  }
}

// Edit user
const editUser = async (user: User) => {
  editForm.value = {
    id: user.id,
    first_name: user.first_name || '',
    last_name: user.last_name || '',
    email: user.email || '',
    role: user.role || 'user',
    groups: []
  }

  // Load user's current group memberships
  try {
    const userGroups: string[] = []
    for (const group of availableUserGroups.value) {
      try {
        const url = buildApiUrl(`/api/v1/user-groups/${group.id}/members`)
        const data = await apiRequest(url)
        if (data && data.success && Array.isArray(data.data)) {
          const isMember = data.data.some((member: any) => member.user_id === user.id)
          if (isMember) {
            userGroups.push(group.id)
          }
        }
      } catch (error) {
        console.error(`Failed to check membership for group ${group.id}:`, error)
      }
    }
    editForm.value.groups = userGroups
  } catch (error) {
    console.error('Failed to load user group memberships:', error)
  }

  showEditModal.value = true
}

// Save user edit
const saveUserEdit = async () => {
  try {
    // 1. Update user basic info
    const data = await apiRequest(`/api/v1/users/${editForm.value.id}`, {
      method: 'PUT',
      body: JSON.stringify({
        first_name: editForm.value.first_name,
        last_name: editForm.value.last_name,
        email: editForm.value.email,
        role: editForm.value.role
      })
    })

    // 2. Update group memberships
    // Get current memberships
    const currentGroups: string[] = []
    for (const group of availableUserGroups.value) {
      try {
        const url = buildApiUrl(`/api/v1/user-groups/${group.id}/members`)
        const memberData = await apiRequest(url)
        if (memberData && memberData.success && Array.isArray(memberData.data)) {
          const isMember = memberData.data.some((member: any) => member.user_id === editForm.value.id)
          if (isMember) {
            currentGroups.push(group.id)
          }
        }
      } catch (error) {
        console.error(`Failed to check membership for group ${group.id}:`, error)
      }
    }

    const newGroups = editForm.value.groups || []

    // Find groups to add and remove
    const groupsToAdd = newGroups.filter(id => !currentGroups.includes(id))
    const groupsToRemove = currentGroups.filter(id => !newGroups.includes(id))

    // Add user to new groups
    for (const groupId of groupsToAdd) {
      try {
        const url = buildApiUrl(`/api/v1/user-groups/${groupId}/members`)
        await apiRequest(url, {
          method: 'POST',
          body: JSON.stringify({
            user_id: editForm.value.id
          })
        })
        console.log(`Added user ${editForm.value.id} to group ${groupId}`)
      } catch (error) {
        console.error(`Failed to add user to group ${groupId}:`, error)
      }
    }

    // Remove user from old groups
    for (const groupId of groupsToRemove) {
      try {
        const url = buildApiUrl(`/api/v1/user-groups/${groupId}/members/${editForm.value.id}`)
        await apiRequest(url, {
          method: 'DELETE'
        })
        console.log(`Removed user ${editForm.value.id} from group ${groupId}`)
      } catch (error) {
        console.error(`Failed to remove user from group ${groupId}:`, error)
      }
    }

    showEditModal.value = false
    await fetchUsers()
    await fetchUserGroups() // Refresh groups to update member_count
  } catch (error) {
    console.error('Failed to update user:', error)
  }
}

// Save new user
const saveAddUser = async () => {
  try {
    // Validate passwords match and meet requirements
    if (!passwordsMatch.value) {
      showToast('Passwords do not match', 'error')
      return
    }

    if (!passwordValidation.value.isValid) {
      showToast('Password does not meet requirements', 'error')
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
    showToast('Failed to create user: Network error', 'error')
  }
}

// Reset password (placeholder)
const resetPassword = (userId: string) => {
  // TODO: Implement reset password functionality
  showToast('Password reset functionality is not yet implemented', 'warning')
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
    case 'user':
      return 'bg-primary-500/10 text-primary-600 ring-primary-500/20'
    case 'api':
      return 'bg-info-500/10 text-info-600 ring-info-500/20'
    default:
      return 'bg-text/5 text-text-secondary ring-text/10'
  }
}

onMounted(() => {
  fetchUsers()
  fetchStats()
  fetchUserGroups()
  fetchDevices()
})

// Fetch User Groups
const fetchUserGroups = async () => {
  try {
    const url = buildApiUrl('/api/v1/user-groups')
    const data = await apiRequest(url)
    if (data && data.success) {
      // Handle both null and array cases
      availableUserGroups.value = data.data || []
    } else {
      console.error('[ERROR] Invalid response format:', data)
      availableUserGroups.value = []
    }
  } catch (error) {
    console.error('[ERROR] Failed to fetch user groups:', error)
    availableUserGroups.value = []
  }
}

// ============================================================================
// Devices Tab
// ============================================================================

interface Device {
  id: number
  protocol: string
  interface_id: number
  interface_name: string
  agent_id: string
  connection_name: string
  identifier: string
  endpoint: string
  assigned_networks: string
  peer_networks: string[]
  peer_type: string
  client_type: string
  is_connected: boolean
  last_handshake: string | null
  transfer_rx: number
  transfer_tx: number
  created_at: string
  updated_at: string
  interface_role: string
  user_id: string | null
  virtual_ip: string | null
  virtual_address: string | null
}

const devices = ref<Device[]>([])
const devicesLoading = ref(false)
const devicesSortColumn = ref<string | null>(null)
const devicesSortOrder = ref<'asc' | 'desc' | null>(null)
const devicesCurrentPage = ref(1)
const devicesPageSize = 20

const getDeviceVirtualIP = (device: Device): string => {
  // Try virtual_ip first (IPSec), then virtual_address (OpenVPN)
  if (device.virtual_ip) return device.virtual_ip
  if (device.virtual_address) return device.virtual_address
  // For WireGuard, peer_networks contains the VPN address (e.g. 10.8.0.2/32)
  if (device.peer_networks) {
    const networks = Array.isArray(device.peer_networks) ? device.peer_networks : String(device.peer_networks).split(',').map((s: string) => s.trim())
    const filtered = networks.filter((n: string) => n && n !== '0.0.0.0/0' && n !== '::/0')
    return filtered.join(', ') || '-'
  }
  // Fallback to assigned_networks, filtering out catch-all routes
  if (device.assigned_networks) {
    const filtered = device.assigned_networks.split(',').map((s: string) => s.trim()).filter((n: string) => n && n !== '0.0.0.0/0' && n !== '::/0')
    return filtered.join(', ') || '-'
  }
  return '-'
}

const devicesTotalPages = computed(() => Math.ceil(sortedDevices.value.length / devicesPageSize))

const paginatedDevices = computed(() => {
  const start = (devicesCurrentPage.value - 1) * devicesPageSize
  return sortedDevices.value.slice(start, start + devicesPageSize)
})

const sortDevicesBy = (column: string) => {
  if (devicesSortColumn.value === column) {
    if (devicesSortOrder.value === 'asc') {
      devicesSortOrder.value = 'desc'
    } else if (devicesSortOrder.value === 'desc') {
      devicesSortColumn.value = null
      devicesSortOrder.value = null
    } else {
      devicesSortOrder.value = 'asc'
    }
  } else {
    devicesSortColumn.value = column
    devicesSortOrder.value = 'asc'
  }
}

const sortedDevices = computed(() => {
  const list = [...devices.value]
  if (!devicesSortColumn.value || !devicesSortOrder.value) {
    return list
  }
  return list.sort((a: Device, b: Device) => {
    let aVal: any, bVal: any
    switch (devicesSortColumn.value) {
      case 'name':
        aVal = (a.connection_name || a.identifier || '').toLowerCase()
        bVal = (b.connection_name || b.identifier || '').toLowerCase()
        break
      case 'protocol':
        aVal = (a.protocol || '').toLowerCase()
        bVal = (b.protocol || '').toLowerCase()
        break
      case 'interface':
        aVal = (a.interface_name || '').toLowerCase()
        bVal = (b.interface_name || '').toLowerCase()
        break
      case 'user': {
        const aUser = users.value.find(u => u.id === a.user_id)
        const bUser = users.value.find(u => u.id === b.user_id)
        aVal = aUser ? `${aUser.first_name} ${aUser.last_name}`.toLowerCase() : 'zzz'
        bVal = bUser ? `${bUser.first_name} ${bUser.last_name}`.toLowerCase() : 'zzz'
        break
      }
      case 'status':
        aVal = a.is_connected ? 0 : 1
        bVal = b.is_connected ? 0 : 1
        break
      default:
        return 0
    }
    const result = aVal < bVal ? -1 : aVal > bVal ? 1 : 0
    return devicesSortOrder.value === 'asc' ? result : -result
  })
})

const fetchDevices = async () => {
  devicesLoading.value = true
  try {
    const data = await listConnections({ page_size: 10000 })
    devices.value = data?.connections || data?.data || []
  } catch (error) {
    devices.value = []
  } finally {
    devicesLoading.value = false
  }
}

const reassignDevice = async (device: Device, newUserId: string) => {
  try {
    await updateConnection(device.protocol, device.id, {
      user_id: newUserId || null
    })
    // Update local state
    device.user_id = newUserId || null
    const userName = newUserId
      ? users.value.find(u => u.id === newUserId)?.email || newUserId
      : 'unassigned'
    showToast(`Device "${device.connection_name}" reassigned to ${userName}`, 'success')

    // Trigger network access policy sync
    await triggerNetworkAccessSync()
  } catch (error) {
    showToast('Failed to reassign device', 'error')
    // Revert by re-fetching
    await fetchDevices()
  }
}

const deviceUserName = (userId: string): string => {
  const user = users.value.find(u => u.id === userId)
  if (!user) return ''
  return `${user.first_name} ${user.last_name}`.trim() || user.email
}

// Helper functions for OAuth provider badges
const getOAuthProviderBadgeClass = (providerType: string) => {
  const classes = {
    'github': 'bg-surface-tertiary text-text-secondary ring-border',
    'google': 'bg-error-500/10 text-error-600 ring-error-500/20',
    'microsoft': 'bg-info-500/10 text-info-600 ring-primary-500/20',
    'authentik': 'bg-secondary-500/10 text-secondary-600 ring-secondary-500/20',
    'custom': 'bg-secondary-500/10 text-secondary-600 ring-secondary-500/20'
  }
  return classes[providerType] || 'bg-info-500/10 text-info-600 ring-primary-500/20'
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

// ============================================================================
// AD/LDAP Tab - Synced Users
// ============================================================================

const ldapUsers = ref<any[]>([])
const loadingLdapUsers = ref(false)
const ldapSortColumn = ref<string | null>(null)
const ldapSortOrder = ref<'asc' | 'desc'>('asc')
const ldapPage = ref(1)
const ldapPageSize = 20

const fetchLdapUsers = async () => {
  loadingLdapUsers.value = true
  try {
    const data = await apiRequest('/api/v1/users')
    const allUsers = data?.users || (Array.isArray(data) ? data : [])
    ldapUsers.value = allUsers.filter((u: any) => u.ldap_source === true)
  } catch {
    ldapUsers.value = []
  } finally {
    loadingLdapUsers.value = false
  }
}

const toggleLdapSort = (column: string) => {
  if (ldapSortColumn.value === column) {
    ldapSortOrder.value = ldapSortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    ldapSortColumn.value = column
    ldapSortOrder.value = 'asc'
  }
}

const sortedLdapUsers = computed(() => {
  if (!ldapSortColumn.value) return ldapUsers.value
  const col = ldapSortColumn.value
  const order = ldapSortOrder.value === 'asc' ? 1 : -1
  return [...ldapUsers.value].sort((a, b) => {
    let valA = ''
    let valB = ''
    if (col === 'name') {
      valA = `${a.first_name || ''} ${a.last_name || ''}`.toLowerCase()
      valB = `${b.first_name || ''} ${b.last_name || ''}`.toLowerCase()
    } else {
      valA = String(a[col] || '').toLowerCase()
      valB = String(b[col] || '').toLowerCase()
    }
    return valA < valB ? -order : valA > valB ? order : 0
  })
})

const ldapTotalPages = computed(() => Math.ceil(sortedLdapUsers.value.length / ldapPageSize))

const paginatedLdapUsers = computed(() => {
  const start = (ldapPage.value - 1) * ldapPageSize
  return sortedLdapUsers.value.slice(start, start + ldapPageSize)
})

const formatRelativeTime = (dateStr: string | null) => {
  if (!dateStr) return 'Never'
  try {
    const d = new Date(dateStr)
    const now = new Date()
    const diff = now.getTime() - d.getTime()
    const seconds = Math.floor(diff / 1000)
    if (seconds < 60) return 'Just now'
    const minutes = Math.floor(seconds / 60)
    if (minutes < 60) return `${minutes}m ago`
    const hours = Math.floor(minutes / 60)
    if (hours < 24) return `${hours}h ago`
    const days = Math.floor(hours / 24)
    if (days < 30) return `${days}d ago`
    return d.toLocaleDateString()
  } catch {
    return dateStr
  }
}

// Fetch LDAP users when switching to the ldap tab or on initial load
watch(activeTab, (newTab) => {
  if (newTab === 'ldap') {
    fetchLdapUsers()
  }
}, { immediate: true })

</script>
