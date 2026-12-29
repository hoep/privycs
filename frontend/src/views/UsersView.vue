<template>
  <div class="min-h-screen">
    <!-- Page header (Console .phead) -->
    <div>
      <div class="phead">
        <div>
          <span class="k">[ ACCESS · USERS ]</span>
          <h1>Users</h1>
          <p class="sub">Manage user accounts, roles and permissions</p>
        </div>
        <div class="phact" style="align-items:center">
            <span class="dx-live"><span class="pdot"></span> Live</span>
            <button
              v-if="activeTab === 'users'"
              @click="showAddUserModal = true"
              type="button"
              class="btn btn-primary btn-sm"
            >
              <PlusIcon />
              Add user
            </button>
            <button
              v-if="activeTab === 'groups'"
              @click="showAddGroupModal = true"
              type="button"
              class="btn btn-primary btn-sm"
            >
              <PlusIcon />
              Create Group
            </button>
          </div>
        </div>

        <!-- Tabs (Console .tabs) -->
      <nav class="tabs">
            <button
              @click="activeTab = 'users'"
              class="tab" :class="{ active: activeTab === 'users' }"
            >
              <UsersIcon />
              <span>Users</span>
              <span class="c">{{ stats.total_users || users.length }}</span>
            </button>
            <button
              @click="activeTab = 'ldap'"
              class="tab" :class="{ active: activeTab === 'ldap' }"
            >
              <Square3Stack3DIcon />
              <span>AD/LDAP</span>
            </button>
            <button
              @click="activeTab = 'groups'"
              class="tab" :class="{ active: activeTab === 'groups' }"
            >
              <UserGroupIcon />
              <span>User Groups</span>
              <span class="c">{{ availableUserGroups.length }}</span>
            </button>
            <button
              @click="activeTab = 'devices'; fetchDevices()"
              class="tab" :class="{ active: activeTab === 'devices' }"
            >
              <DevicePhoneMobileIcon />
              <span>Devices</span>
              <span class="c">{{ devices.length }}</span>
            </button>
      </nav>
    </div>

    <!-- Content -->
    <div class="pb-8">
      <!-- Users Tab -->
      <div v-show="activeTab === 'users'">
      <!-- Enhanced Stats Overview Cards -->
      <div class="dx-kpis">
        <!-- Total Users -->
        <div class="dx-kpi">
          <div class="top">
            <span class="l">Total Users</span>
            <span class="mk"><UserGroupIcon /></span>
          </div>
          <div class="v">{{ filteredUserStats.total }}</div>
          <div class="d">All registered users</div>
        </div>

        <!-- Active Users -->
        <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--secondary-fg,#7c5cff),transparent)">
          <div class="top">
            <span class="l">Active Users</span>
            <span class="mk"><CheckCircleIcon /></span>
          </div>
          <div class="v">{{ filteredUserStats.active }}</div>
          <div class="d">Enabled accounts</div>
        </div>

        <!-- Online Now -->
        <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--ok-fg),transparent)">
          <div class="top">
            <span class="l">Online Now</span>
            <span class="mk"><SignalIcon /></span>
          </div>
          <div class="v">{{ filteredUserStats.online }}</div>
          <div class="d">Currently active</div>
        </div>

        <!-- MFA Enabled -->
        <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--warn-fg),transparent)">
          <div class="top">
            <span class="l">MFA Enabled</span>
            <span class="mk" style="background:rgba(245,158,11,.12);color:var(--warn-fg)"><ShieldCheckIcon /></span>
          </div>
          <div class="v">{{ filteredUserStats.mfa }}</div>
          <div class="d">Multi-factor authentication</div>
        </div>
      </div>

      <!-- View Toggle and Filters -->
    <div class="dx-tools">
        <div class="dx-vtog">
          <AppTooltip text="Table View">
          <button
            @click="viewMode = 'table'"
            :class="viewMode === 'table' ? 'on' : ''"
          >
            <TableCellsIcon />
          </button>
          </AppTooltip>
          <AppTooltip text="Card View">
          <button
            @click="viewMode = 'cards'"
            :class="viewMode === 'cards' ? 'on' : ''"
          >
            <Squares2X2Icon />
          </button>
          </AppTooltip>
        </div>

        <div class="dx-search">
          <MagnifyingGlassIcon />
          <input
            type="text"
            v-model="searchQuery"
            @input="debouncedSearch"
            placeholder="Search users..."
          />
        </div>

        <Menu as="div" class="relative inline-block">
          <MenuButton class="dx-rolesel">
            {{ roleFilter ? wordTitle(roleFilter) : 'All Roles' }}
            <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
          </MenuButton>
          <Teleport to="body"><transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems v-float-menu="'right'" class="w-56 origin-top-right dx-menu">
              <MenuItem v-slot="{ active }">
                <button @click="roleFilter = ''; fetchUsers()" :class="{ active }">
                  <UsersIcon aria-hidden="true" />
                  All Roles
                </button>
              </MenuItem>
              <MenuItem v-slot="{ active }">
                <button @click="roleFilter = 'admin'; fetchUsers()" :class="{ active }">
                  <ShieldCheckIcon aria-hidden="true" />
                  Admin
                </button>
              </MenuItem>
              <MenuItem v-slot="{ active }">
                <button @click="roleFilter = 'user'; fetchUsers()" :class="{ active }">
                  <UsersIcon aria-hidden="true" />
                  User
                </button>
              </MenuItem>
              <MenuItem v-slot="{ active }">
                <button @click="roleFilter = 'api'; fetchUsers()" :class="{ active }">
                  <CommandLineIcon aria-hidden="true" />
                  API
                </button>
              </MenuItem>
            </MenuItems>
          </transition></Teleport>
        </Menu>
    </div>

    <!-- Table View -->
    <div v-if="viewMode === 'table'" class="panel" style="margin-top:18px">
        <div class="ph">
            <div>
              <h3>Users</h3>
              <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ users.length }} user(s)</div>
            </div>
            <div class="flex items-center" style="gap:12px">
              <template v-if="users.length > usersPageSize">
                <button @click="usersPage = Math.max(1, usersPage - 1)" :disabled="usersPage === 1" class="btn btn-ghost btn-sm" :class="{ 'opacity-40 cursor-not-allowed': usersPage === 1 }"><ChevronLeftIcon class="h-4 w-4" /></button>
                <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">{{ ((usersPage - 1) * usersPageSize) + 1 }}-{{ Math.min(usersPage * usersPageSize, users.length) }} of {{ users.length }}</span>
                <button @click="usersPage = Math.min(usersTotalPages, usersPage + 1)" :disabled="usersPage === usersTotalPages" class="btn btn-ghost btn-sm" :class="{ 'opacity-40 cursor-not-allowed': usersPage === usersTotalPages }"><ChevronRightIcon class="h-4 w-4" /></button>
              </template>
            </div>
        </div>

        <div class="overflow-x-auto" id="users-table-area">
          <table class="tbl">
                <thead>
                <tr>
                  <th>
                    <button @click="sortBy('name')" class="group inline-flex">
                      User
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'name' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'name' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortBy('role')" class="group inline-flex">
                      Role
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'role' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'role' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>Status</th>
                  <th>Security</th>
                  <th>
                    <button @click="sortBy('last_login_at')" class="group inline-flex">
                      Last Login
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'last_login_at' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'last_login_at' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th style="text-align:right">
                    Actions
                  </th>
                </tr>
              </thead>
                <tbody>
                <tr v-for="(user, index) in paginatedUsers" :key="user.id">
                  <td>
                    <div class="uent">
                      <div class="av">
                        <UserAvatar
                          :first-name="user.first_name || ''"
                          :last-name="user.last_name || ''"
                          :avatar="user.avatar"
                          size="md"
                        />
                      </div>
                      <div class="um">
                        <b>{{ user.full_name || 'N/A' }}</b>
                        <small>{{ user.email }}</small>
                        <div v-if="user.groups && user.groups.length > 0" class="flex flex-wrap gap-1 mt-1">
                          <span v-for="group in user.groups" :key="group.id" class="inline-flex items-center rounded-md bg-success-50 px-2 py-0.5 text-xs font-medium text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-500/10 dark:text-success-400 dark:ring-success-500/20">
                            {{ group.name }}
                          </span>
                        </div>
                      </div>
                    </div>
                  </td>
                  <td>
                    <Menu as="div" class="relative inline-block">
                      <MenuButton
                        class="rolepill"
                        :class="[user.role === 'admin' ? 'admin' : '', user.id === currentUserId ? 'opacity-50 cursor-not-allowed' : '']"
                        :disabled="user.id === currentUserId"
                      >
                        <component :is="getRoleIcon(user.role)" class="ri" />
                        {{ user.role === 'api' ? 'Api' : wordTitle(user.role) }}
                        <ChevronDownIcon class="cv" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right dx-menu" v-if="user.id !== currentUserId">
                          <MenuItem v-slot="{ active }">
                            <button
                              @click="updateUserRole(user.id, 'admin')"
                              :class="{ active }"
                            >
                              <ShieldCheckIcon aria-hidden="true" />
                              Admin
                              <CheckIcon v-if="user.role === 'admin'" class="ml-auto" />
                            </button>
                          </MenuItem>
                          <MenuItem v-slot="{ active }">
                            <button
                              @click="updateUserRole(user.id, 'user')"
                              :class="{ active }"
                            >
                              <UsersIcon aria-hidden="true" />
                              User
                              <CheckIcon v-if="user.role === 'user'" class="ml-auto" />
                            </button>
                          </MenuItem>
                          <MenuItem v-slot="{ active }">
                            <button
                              @click="updateUserRole(user.id, 'api')"
                              :class="{ active }"
                            >
                              <CommandLineIcon aria-hidden="true" />
                              API
                              <CheckIcon v-if="user.role === 'api'" class="ml-auto" />
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </td>
                  <td>
                    <div class="statuscell">
                      <span v-if="user.is_online" class="online">Online</span>
                      <button
                        @click="toggleUserActive(user.id)"
                        :disabled="user.id === currentUserId"
                        class="tog"
                        :class="user.is_active ? '' : 'off'"
                      ></button>
                    </div>
                  </td>
                  <td>
                    <div class="secbadges">
                      <!-- OAuth Provider Badges -->
                      <span
                        v-for="provider in (user as any).oauth_providers"
                        :key="provider.provider_type"
                        class="sb"
                        :class="provider.provider_type === 'google' ? 'google' : provider.provider_type === 'github' ? 'github' : 'oauth'"
                        :title="`${provider.name} - linked ${provider.linked_at}`"
                      >
                        <span v-if="provider.icon_url" class="pm"><img :src="provider.icon_url" :alt="provider.name" /></span>
                        {{ getOAuthProviderDisplayName(provider.provider_type) }}
                      </span>

                      <!-- MFA Badge -->
                      <span v-if="user.mfa_enabled" class="sb mfa">MFA</span>

                      <!-- Passkey Badge -->
                      <span v-if="user.passkeys_enabled" class="sb passkey">Passkey</span>

                      <!-- LDAP Badge -->
                      <span v-if="(user as any).ldap_source" class="sb ldap">LDAP</span>

                      <!-- Password Only -->
                      <span v-if="!(user as any).oauth_providers?.length && !user.mfa_enabled && !user.passkeys_enabled && !(user as any).ldap_source" class="sb pw">Password</span>
                    </div>
                  </td>
                  <td>
                    <div class="lastlogin">{{ formatDate(user.last_login_at) }}</div>
                  </td>
                  <td>
                    <div class="uacts">
                    <AppTooltip text="Edit user">
                    <button @click="editUser(user)" title="Edit">
                      <PencilIcon />
                    </button>
                    </AppTooltip>
                    <!-- An LDAP user's password lives in the directory; the server refuses a reset. -->
                    <AppTooltip v-if="!user.ldap_source" text="Reset password">
                    <button @click="resetPassword(user.id)" title="Reset key">
                      <KeyIcon />
                    </button>
                    </AppTooltip>
                    <button
                      v-if="user.id !== currentUserId && user.id !== 'system'"
                      @click="deleteUser(user.id)"
                      class="del"
                      title="Delete user"
                    >
                      <TrashIcon />
                    </button>
                    </div>
                  </td>
                </tr>
                </tbody>
          </table>
        </div>

        <!-- Users Table Footer -->
        <div v-if="users.length > 0" class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
          <span class="mono" style="font-size:11px;color:var(--fg-4)">Showing {{ ((usersPage-1)*usersPageSize)+1 }} to {{ Math.min(usersPage*usersPageSize, users.length) }} of {{ users.length }} user(s)</span>
        </div>
    </div>

    <!-- Card View -->
    <div v-else-if="viewMode === 'cards'" class="dx-cards" style="margin-top:18px">
        <div v-for="user in paginatedUsers" :key="user.id" class="ucard">
          <div class="uh">
            <div class="av">
              <UserAvatar
                :first-name="user.first_name || ''"
                :last-name="user.last_name || ''"
                :avatar="user.avatar"
                size="md"
              />
            </div>
            <div>
              <b>{{ user.full_name || user.email || 'N/A' }}</b>
              <small>{{ user.email }}</small>
            </div>
          </div>

          <div class="urow">
            <span>Role</span>
            <span class="vv">
              <Listbox :model-value="user.role" @update:model-value="(val) => updateUserRoleInline(user, val)">
                <div class="relative inline-block">
                  <ListboxButton class="rolepill" :class="user.role === 'admin' ? 'admin' : ''" style="min-width:0;padding:4px 9px">
                    <component :is="getRoleIcon(user.role)" class="ri" />
                    {{ user.role === 'api' ? 'Api' : wordTitle(user.role) }}
                    <ChevronUpDownIcon class="cv" />
                  </ListboxButton>
                  <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                    <ListboxOptions class="absolute z-[9999] mt-1 right-0 w-44 overflow-auto dx-menu">
                      <ListboxOption v-for="role in roleOptions" :key="role.value" :value="role.value" v-slot="{ active, selected }">
                        <button :class="{ active }">
                          <component :is="role.icon" />
                          <span class="truncate" :class="selected ? 'font-semibold' : 'font-normal'">
                            {{ role.label }}
                          </span>
                          <CheckIcon v-if="selected" class="ml-auto" />
                        </button>
                      </ListboxOption>
                    </ListboxOptions>
                  </transition>
                </div>
              </Listbox>
            </span>
          </div>

          <div class="urow">
            <span>Status</span>
            <span class="vv" :style="{ color: user.is_active ? 'var(--ok-fg)' : 'var(--fg-4)' }">{{ user.is_active ? 'Enabled' : 'Disabled' }}</span>
          </div>

          <div class="urow" style="border-bottom:0">
            <span>Security</span>
          </div>
          <div style="margin-top:-4px" class="flex justify-end">
            <div class="secbadges">
              <span v-if="user.is_online" class="sb mfa">Online</span>
              <span
                v-for="provider in (user as any).oauth_providers"
                :key="provider.provider_type"
                class="sb"
                :class="provider.provider_type === 'google' ? 'google' : provider.provider_type === 'github' ? 'github' : 'oauth'"
                :title="`${provider.name} - linked ${provider.linked_at}`"
              >
                <span v-if="provider.icon_url" class="pm"><img :src="provider.icon_url" :alt="provider.name" /></span>
                {{ getOAuthProviderDisplayName(provider.provider_type) }}
              </span>
              <span v-if="user.mfa_enabled" class="sb mfa">MFA</span>
              <span v-if="user.passkeys_enabled" class="sb passkey">Passkey</span>
              <span v-if="(user as any).ldap_source" class="sb ldap">LDAP</span>
              <span v-if="!(user as any).oauth_providers?.length && !user.mfa_enabled && !user.passkeys_enabled && !(user as any).ldap_source" class="sb pw">Password</span>
            </div>
          </div>

          <div class="ufoot">
            <div class="uacts" style="justify-content:flex-start;flex:1">
              <button @click="editUser(user)" title="Edit"><PencilIcon /></button>
              <button
                v-if="user.id !== 'system'"
                @click="deleteUser(user.id)"
                :disabled="user.id === currentUserId"
                class="del"
                title="Delete"
              ><TrashIcon /></button>
            </div>
          </div>
        </div>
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
    <TransitionRoot as="template" :show="showEditModal">
      <Dialog as="div" class="relative z-50" @close="showEditModal = false">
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
              <DialogPanel class="dlg dlg--md">
                <div class="dlg-head">
                  <span class="gi"><PencilIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> USER <span class="br">]</span></span>
                    <DialogTitle as="h3">Edit User</DialogTitle>
                    <p class="sub">Update profile information and role</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showEditModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <form>
                  <div class="dlg-body">
                    <div class="f2">
                      <div>
                        <label class="flabel" for="first_name">First name</label>
                        <input
                          v-model="editForm.first_name"
                          type="text"
                          name="first_name"
                          id="first_name"
                          class="inp"
                          placeholder="John"
                        />
                      </div>

                      <div>
                        <label class="flabel" for="last_name">Last name</label>
                        <input
                          v-model="editForm.last_name"
                          type="text"
                          name="last_name"
                          id="last_name"
                          class="inp"
                          placeholder="Doe"
                        />
                      </div>
                    </div>

                    <div style="margin-top:18px">
                      <label class="flabel" for="email">Email address</label>
                      <input
                        v-model="editForm.email"
                        type="email"
                        name="email"
                        id="email"
                        class="inp"
                        placeholder="john.doe@example.com"
                      />
                    </div>

                    <div style="margin-top:18px">
                      <label class="flabel">Role</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span style="display:flex;align-items:center;gap:10px;overflow:hidden">
                            <component :is="getRoleIcon(editForm.role)" class="h-5 w-5 flex-shrink-0 text-primary-600 dark:text-primary-400" />
                            <span class="truncate capitalize">{{ editForm.role }}</span>
                          </span>
                          <ChevronUpDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-for="role in roleOptions" :key="role.value" v-slot="{ active }">
                              <button
                                type="button"
                                @click="editForm.role = role.value"
                                :class="['selopt', active ? 'selopt-active' : '', editForm.role === role.value ? 'selopt-sel' : '']"
                              >
                                <span style="display:flex;align-items:center;gap:8px;overflow:hidden">
                                  <component :is="role.icon" class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                                  <span class="truncate">{{ role.label }}</span>
                                </span>
                                <CheckIcon v-if="editForm.role === role.value" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <div style="margin-top:18px">
                      <AppCheckboxGroup
                        v-model="editForm.groups"
                        label="User Groups"
                        :options="availableUserGroups.map(g => ({
                          value: g.id,
                          label: g.group_name || g.name,
                          description: g.description,
                        }))"
                      />
                      <div v-if="availableUserGroups.length === 0" class="fhint">
                        No user groups available
                      </div>
                    </div>
                  </div>

                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button
                        type="button"
                        @click="showEditModal = false"
                        class="btn btn-ghost"
                      >
                        Cancel
                      </button>
                      <button
                        type="button"
                        @click="saveUserEdit"
                        class="btn btn-primary"
                      >
                        Save changes
                      </button>
                    </div>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
    </div>
      <!-- End Users Tab -->

      <!-- Groups Tab -->
      <div v-show="activeTab === 'groups'">
        <!-- Groups Stats -->
        <div class="dx-kpis" style="grid-template-columns:repeat(3,1fr)">
          <!-- Total Groups -->
          <div class="dx-kpi">
            <div class="top">
              <span class="l">Total Groups</span>
              <span class="mk"><UserGroupIcon /></span>
            </div>
            <div class="v">{{ availableUserGroups.length }}</div>
            <div class="d">All user groups</div>
          </div>

          <!-- Total Members -->
          <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--secondary-fg,#7c5cff),transparent)">
            <div class="top">
              <span class="l">Total Members</span>
              <span class="mk"><UsersIcon /></span>
            </div>
            <div class="v">{{ totalGroupMembers }}</div>
            <div class="d">Users assigned to groups</div>
          </div>

          <!-- Avg Members/Group -->
          <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--ok-fg),transparent)">
            <div class="top">
              <span class="l">Avg Members/Group</span>
              <span class="mk"><CheckCircleIcon /></span>
            </div>
            <div class="v">{{ availableUserGroups.length > 0 ? (totalGroupMembers / availableUserGroups.length).toFixed(1) : '0' }}</div>
            <div class="d">Average group size</div>
          </div>
        </div>

        <!-- Groups Table -->
        <div class="panel" style="margin:0">
          <div class="ph">
              <div>
                <h3>User Groups</h3>
                <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ availableUserGroups.length }} group(s)</div>
              </div>
          </div>

          <div class="overflow-x-auto">
            <table class="tbl">
              <thead>
                <tr>
                  <th>
                    <button @click="sortGroupsBy('name')" class="group inline-flex">
                      Group Name
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="groupsSortColumn === 'name' && groupsSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="groupsSortColumn === 'name' && groupsSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortGroupsBy('description')" class="group inline-flex">
                      Description
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="groupsSortColumn === 'description' && groupsSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="groupsSortColumn === 'description' && groupsSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortGroupsBy('member_count')" class="group inline-flex">
                      Members
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="groupsSortColumn === 'member_count' && groupsSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="groupsSortColumn === 'member_count' && groupsSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortGroupsBy('is_active')" class="group inline-flex">
                      Status
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="groupsSortColumn === 'is_active' && groupsSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="groupsSortColumn === 'is_active' && groupsSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th style="text-align:right">Actions</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="group in paginatedGroups" :key="group.id">
                  <td>
                    <b style="font-size:14px;font-weight:600;color:var(--fg)">{{ group.group_name || group.name }}</b>
                  </td>
                  <td>
                    <div class="lastlogin">{{ group.description || '-' }}</div>
                  </td>
                  <td>
                    <div style="font-family:var(--mono);font-weight:600;color:var(--fg)">{{ group.member_count || 0 }}</div>
                  </td>
                  <td>
                    <span class="statustag" :style="group.is_active ? '' : 'color:var(--fg-3);background:var(--surface-3);border-color:var(--line)'">
                      {{ group.is_active ? 'Active' : 'Inactive' }}
                    </span>
                  </td>
                  <td>
                    <div class="uacts">
                    <AppTooltip text="Edit group">
                    <button @click="editGroup(group)" title="Edit">
                      <PencilIcon />
                    </button>
                    </AppTooltip>
                    <AppTooltip text="Manage members">
                    <button @click="openManageMembersModal(group)" title="Members">
                      <UsersIcon />
                    </button>
                    </AppTooltip>
                    <AppTooltip text="Delete group">
                    <button @click="confirmDeleteGroup(group)" class="del" title="Delete">
                      <TrashIcon />
                    </button>
                    </AppTooltip>
                    </div>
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
          <div v-if="sortedGroups.length > 0" class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0;justify-content:space-between">
            <span class="mono" style="font-size:11px;color:var(--fg-4)">Showing {{ ((groupsPage - 1) * groupsPageSize) + 1 }} to {{ Math.min(groupsPage * groupsPageSize, sortedGroups.length) }} of {{ sortedGroups.length }} group(s)</span>
            <div v-if="groupsTotalPages > 1" class="pager">
              <button @click="groupsPage--" :disabled="groupsPage <= 1"><ChevronLeftIcon /> Previous</button>
              <button @click="groupsPage++" :disabled="groupsPage >= groupsTotalPages">Next <ChevronRightIcon /></button>
            </div>
          </div>
        </div>
      </div>
      <!-- End Groups Tab -->

      <!-- Devices Tab -->
      <div v-show="activeTab === 'devices'">
        <!-- Devices Stats -->
        <div class="dx-kpis">
          <!-- Total Devices -->
          <button type="button" class="dx-kpi is-clickable" v-bind="deviceCard('')">
            <div class="top">
              <span class="l">Total Devices</span>
              <span class="mk"><DevicePhoneMobileIcon /></span>
            </div>
            <div class="v">{{ devices.length }}</div>
            <div class="d">All registered devices</div>
          </button>

          <!-- Compliant (Connected) -->
          <!-- Not clickable: connected AND assigned is a compound condition, no single filter value owns it. -->
          <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--secondary-fg,#7c5cff),transparent)">
            <div class="top">
              <span class="l">Compliant</span>
              <span class="mk"><CheckCircleIcon /></span>
            </div>
            <div class="v">{{ devices.filter(d => d.is_connected && d.user_id).length }}</div>
            <div class="d">Connected and assigned</div>
          </div>

          <!-- Non-Compliant -->
          <button
            type="button"
            class="dx-kpi is-clickable"
            style="--acc:linear-gradient(90deg,var(--ok-fg),transparent)"
            v-bind="deviceCard('offline')"
          >
            <div class="top">
              <span class="l">Non-Compliant</span>
              <span class="mk"><XCircleIcon /></span>
            </div>
            <div class="v">{{ devices.filter(d => !d.is_connected).length }}</div>
            <div class="d">Offline devices</div>
          </button>

          <!-- Pending (Unassigned) -->
          <button
            type="button"
            class="dx-kpi is-clickable"
            style="--acc:linear-gradient(90deg,var(--warn-fg),transparent)"
            v-bind="deviceCard('unassigned')"
          >
            <div class="top">
              <span class="l">Pending</span>
              <span class="mk" style="background:rgba(245,158,11,.12);color:var(--warn-fg)"><ExclamationTriangleIcon /></span>
            </div>
            <div class="v">{{ devices.filter(d => !d.user_id).length }}</div>
            <div class="d">No user assigned</div>
          </button>
        </div>

        <!-- Filters (same shape as the list tab: free search + dropdowns) -->
        <div class="dx-tools">
          <div class="dx-search">
            <MagnifyingGlassIcon />
            <input type="text" v-model="deviceSearch" placeholder="Search devices..." />
          </div>

          <Menu as="div" class="relative inline-block">
            <MenuButton class="dx-rolesel">
              {{ deviceInterfaceFilter || 'All Interfaces' }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right dx-menu">
                <MenuItem v-slot="{ active }">
                  <button @click="deviceInterfaceFilter = ''" :class="{ active }">
                    <GlobeAltIcon aria-hidden="true" />
                    All Interfaces
                  </button>
                </MenuItem>
                <MenuItem v-for="iface in deviceInterfaceOptions" :key="iface" v-slot="{ active }">
                  <button @click="deviceInterfaceFilter = iface" :class="{ active }">
                    <GlobeAltIcon aria-hidden="true" />
                    {{ iface }}
                  </button>
                </MenuItem>
              </MenuItems>
            </transition>
          </Menu>

          <Menu as="div" class="relative inline-block">
            <MenuButton class="dx-rolesel">
              {{ deviceUserFilter === DEVICE_UNASSIGNED
                  ? 'Unassigned'
                  : (deviceUserOptions.find(u => u.id === deviceUserFilter)?.name || 'All Users') }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right dx-menu">
                <MenuItem v-slot="{ active }">
                  <button @click="deviceUserFilter = ''" :class="{ active }">
                    <UsersIcon aria-hidden="true" />
                    All Users
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="deviceUserFilter = DEVICE_UNASSIGNED" :class="{ active }">
                    <ExclamationTriangleIcon aria-hidden="true" />
                    Unassigned
                  </button>
                </MenuItem>
                <MenuItem v-for="u in deviceUserOptions" :key="u.id" v-slot="{ active }">
                  <button @click="deviceUserFilter = u.id" :class="{ active }">
                    <UserIcon aria-hidden="true" />
                    {{ u.name }}
                  </button>
                </MenuItem>
              </MenuItems>
            </transition>
          </Menu>

          <Menu as="div" class="relative inline-block">
            <MenuButton class="dx-rolesel">
              {{ deviceStatusFilter ? wordTitle(deviceStatusFilter) : 'All Statuses' }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right dx-menu">
                <MenuItem v-slot="{ active }">
                  <button @click="deviceStatusFilter = ''" :class="{ active }">
                    <Squares2X2Icon aria-hidden="true" />
                    All Statuses
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="deviceStatusFilter = 'connected'" :class="{ active }">
                    <CheckIcon aria-hidden="true" />
                    Connected
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="deviceStatusFilter = 'offline'" :class="{ active }">
                    <XMarkIcon aria-hidden="true" />
                    Offline
                  </button>
                </MenuItem>
              </MenuItems>
            </transition>
          </Menu>

          <button v-if="deviceFiltersActive" type="button" class="dx-rolesel" @click="clearDeviceFilters">
            <XMarkIcon aria-hidden="true" />
            Clear
          </button>
        </div>

        <div style="margin-top:18px">
          <div class="panel dropdown-safe" style="margin:0">
            <div class="ph">
                <div>
                  <h3>Devices</h3>
                  <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ sortedDevices.length }} device(s) total</div>
                </div>
                <!-- Pagination Controls -->
                <div v-if="devicesTotalPages > 1" class="pager">
                  <span class="pinfo">{{ ((devicesCurrentPage - 1) * devicesPageSize) + 1 }}-{{ Math.min(devicesCurrentPage * devicesPageSize, sortedDevices.length) }} of {{ sortedDevices.length }}</span>
                  <button
                    @click="devicesCurrentPage = Math.max(1, devicesCurrentPage - 1)"
                    :disabled="devicesCurrentPage === 1"
                  >
                    <ChevronLeftIcon />
                  </button>
                  <button
                    @click="devicesCurrentPage = Math.min(devicesTotalPages, devicesCurrentPage + 1)"
                    :disabled="devicesCurrentPage === devicesTotalPages"
                  >
                    Next <ChevronRightIcon />
                  </button>
                </div>
            </div>

          <!-- Loading -->
          <div v-if="devicesLoading" class="flex items-center justify-center py-16">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-500"></div>
            <span class="ml-3 text-text-secondary">Loading devices...</span>
          </div>

          <div v-else class="overflow-x-auto">
            <table class="tbl">
              <thead>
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
              <tbody>
                <tr v-for="device in paginatedDevices" :key="`${device.protocol}-${device.id}`">
                  <td>
                    <div class="dev-ent">
                      <span class="dev-ic"><PeerAvatar :peer-type="device.peer_type || device.client_type || 'other'" size="md" /></span>
                      <div class="dev-m">
                        <b>{{ device.connection_name || device.identifier || '-' }}</b>
                        <small>{{ getDeviceVirtualIP(device) }}</small>
                      </div>
                    </div>
                  </td>
                  <td>
                    <div class="flex items-center" :title="device.protocol === 'wireguard' ? 'WireGuard' : device.protocol === 'openvpn' ? 'OpenVPN' : 'IPSec/IKEv2'">
                      <!-- WireGuard Official Logo (brand color: rgb(var(--color-proto-wireguard))) -->
                      <svg v-if="device.protocol === 'wireguard'" class="h-5 w-5 fill-proto-wireguard" viewBox="0 0 24 24" >
                        <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                      </svg>
                      <!-- OpenVPN Official Logo (brand color: rgb(var(--color-proto-openvpn))) -->
                      <svg v-else-if="device.protocol === 'openvpn'" class="h-5 w-5 fill-proto-openvpn" viewBox="0 0 24 24" >
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                      <!-- IPSec Icon -->
                      <StrongSwanIcon v-else class="h-5 w-5 text-proto-ipsec" />
                    </div>
                  </td>
                  <td>
                    <span class="lastlogin">{{ device.interface_name || '-' }}</span>
                  </td>
                  <td>
                    <Menu as="div" class="relative inline-block text-left">
                      <MenuButton class="inline-flex w-full items-center gap-x-2 rounded-lg bg-surface px-5 py-3.5 text-sm text-text ring-1 ring-inset ring-border hover:bg-surface-hover min-w-[260px] transition-colors">
                        <UserIcon v-if="device.user_id && deviceUserName(device.user_id)" class="size-6 text-primary-600 dark:text-primary-400 flex-shrink-0" />
                        <span v-if="device.user_id && deviceUserName(device.user_id)" class="truncate max-w-[200px] font-medium">{{ deviceUserName(device.user_id) }}</span>
                        <span v-else class="text-text-tertiary italic">No user assigned</span>
                        <ChevronUpDownIcon class="ml-auto size-5 text-text-tertiary flex-shrink-0" aria-hidden="true" />
                      </MenuButton>
                      <Teleport to="body"><transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems v-float-menu="'left'" class="w-80 origin-top-left max-h-96 overflow-auto dx-menu">
                          <div class="px-3 py-2">
                            <p class="text-xs font-semibold text-text-tertiary uppercase tracking-wider">Assign User</p>
                          </div>
                          <div class="max-h-80 overflow-y-auto">
                            <MenuItem v-slot="{ active }">
                              <button @click="reassignDevice(device, '')" :class="{ active }">
                                <XCircleIcon aria-hidden="true" />
                                <span class="font-medium">Remove assignment</span>
                              </button>
                            </MenuItem>
                            <MenuItem v-for="u in sortedUsersForAssign" :key="u.id" v-slot="{ active }">
                              <button @click="reassignDevice(device, u.id)" :class="{ active }">
                                <span class="flex items-center justify-center size-8 rounded-full flex-shrink-0 bg-surface-secondary">
                                  <span class="text-xs font-semibold text-text-secondary">{{ (u.first_name?.[0] || '').toUpperCase() }}{{ (u.last_name?.[0] || '').toUpperCase() }}</span>
                                </span>
                                <div class="min-w-0 flex-1">
                                  <div class="truncate font-medium">{{ u.first_name }} {{ u.last_name }}</div>
                                  <div class="truncate text-xs text-text-tertiary">{{ u.email }}</div>
                                </div>
                                <CheckIcon v-if="device.user_id === u.id" class="ml-auto flex-shrink-0" />
                              </button>
                            </MenuItem>
                          </div>
                        </MenuItems>
                      </transition></Teleport>
                    </Menu>
                  </td>
                  <td>
                    <span class="statustag" :style="device.is_connected ? '' : 'color:var(--fg-3);background:var(--surface-3);border-color:var(--line)'">
                      {{ device.is_connected ? 'Connected' : 'Offline' }}
                    </span>
                  </td>
                </tr>
                <tr v-if="sortedDevices.length === 0 && !devicesLoading">
                  <td colspan="5" class="px-6 py-12 text-center">
                    <div class="text-sm text-text-secondary">
                      {{ deviceFiltersActive ? 'No devices match the current filters' : 'No devices found' }}
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Bottom Pagination Info -->
          <div v-if="sortedDevices.length > 0" class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0;justify-content:space-between">
            <span class="mono" style="font-size:11px;color:var(--fg-4)">Showing {{ ((devicesCurrentPage - 1) * devicesPageSize) + 1 }} to {{ Math.min(devicesCurrentPage * devicesPageSize, sortedDevices.length) }} of {{ sortedDevices.length }} device(s)</span>
            <div v-if="devicesTotalPages > 1" class="pager">
              <button @click="devicesCurrentPage--" :disabled="devicesCurrentPage <= 1"><ChevronLeftIcon /> Previous</button>
              <button @click="devicesCurrentPage++" :disabled="devicesCurrentPage >= devicesTotalPages">Next <ChevronRightIcon /></button>
            </div>
          </div>
        </div>
      </div>
      </div>
      <!-- End Devices Tab -->

      <!-- AD/LDAP Tab -->
      <div v-show="activeTab === 'ldap'">
        <LDAPSyncSettings @synced="fetchLdapUsers" />

        <!-- LDAP Stats -->
        <div class="dx-kpis" style="grid-template-columns:repeat(3,1fr);margin-top:22px">
          <!-- Total LDAP Users -->
          <div class="dx-kpi">
            <div class="top">
              <span class="l">Total LDAP Users</span>
              <span class="mk"><Square3Stack3DIcon /></span>
            </div>
            <div class="v">{{ ldapUsers.length }}</div>
            <div class="d">Users from directory</div>
          </div>

          <!-- Active -->
          <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--secondary-fg,#7c5cff),transparent)">
            <div class="top">
              <span class="l">Active</span>
              <span class="mk"><CheckCircleIcon /></span>
            </div>
            <div class="v">{{ ldapUsers.filter(u => u.is_active !== false).length }}</div>
            <div class="d">Active LDAP accounts</div>
          </div>

          <!-- Synced -->
          <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--ok-fg),transparent)">
            <div class="top">
              <span class="l">Synced</span>
              <span class="mk"><ArrowPathIcon /></span>
            </div>
            <div class="v">{{ ldapUsers.filter(u => u.updated_at).length }}</div>
            <div class="d">Successfully synced</div>
          </div>
        </div>

        <!-- Synced Users Table -->
        <div style="margin-top:18px">
          <div class="panel" style="margin:0">
            <div class="ph">
              <div>
                <h3>Synced Users</h3>
                <div style="font-size:12px;color:var(--fg-3);margin-top:3px">Users imported from LDAP / Active Directory</div>
              </div>
              <span class="more" style="display:inline-flex;align-items:center;gap:8px">
                <span class="online">{{ ldapUsers.length }} synced</span>
                <AppTooltip text="Refresh">
                <button @click="fetchLdapUsers" class="p-1.5 rounded-lg text-text-secondary hover:text-text hover:bg-surface-hover transition-colors">
                  <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loadingLdapUsers }" />
                </button>
                </AppTooltip>
              </span>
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
              <table class="tbl">
                <thead>
                  <tr>
                    <th class="cursor-pointer hover:text-text" @click="toggleLdapSort('name')">
                      <div class="flex items-center space-x-1">
                        <span>Name</span>
                        <ChevronUpDownIcon v-if="ldapSortColumn !== 'name'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="ldapSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronDownIcon v-else class="h-3.5 w-3.5" />
                      </div>
                    </th>
                    <th class="cursor-pointer hover:text-text" @click="toggleLdapSort('email')">
                      <div class="flex items-center space-x-1">
                        <span>Email</span>
                        <ChevronUpDownIcon v-if="ldapSortColumn !== 'email'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="ldapSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronDownIcon v-else class="h-3.5 w-3.5" />
                      </div>
                    </th>
                    <th>Role</th>
                    <th>LDAP DN</th>
                    <th>Status</th>
                    <th class="cursor-pointer hover:text-text" @click="toggleLdapSort('updated_at')">
                      <div class="flex items-center space-x-1">
                        <span>Last Sync</span>
                        <ChevronUpDownIcon v-if="ldapSortColumn !== 'updated_at'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="ldapSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronDownIcon v-else class="h-3.5 w-3.5" />
                      </div>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="u in paginatedLdapUsers" :key="u.id">
                    <td>
                      <div class="uent">
                        <div class="av" style="width:34px;height:34px;font-size:12px"><UserAvatar :first-name="u.first_name || ''" :last-name="u.last_name || ''" :avatar="u.avatar" size="sm" /></div>
                        <b style="font-size:13.5px;font-weight:600">{{ u.first_name }} {{ u.last_name }}</b>
                      </div>
                    </td>
                    <td class="lastlogin">{{ u.email }}</td>
                    <td>
                      <span class="rolelc" :class="u.role === 'admin' ? 'admin' : ''">{{ u.role }}</span>
                    </td>
                    <td><span class="ldap-dn" :title="u.ldap_dn">{{ u.ldap_dn || '-' }}</span></td>
                    <td>
                      <span class="statustag" :style="u.is_active !== false ? '' : 'color:var(--danger-fg);background:rgba(238,66,61,.12);border-color:rgba(238,66,61,.3)'">{{ u.is_active !== false ? 'active' : 'inactive' }}</span>
                    </td>
                    <td class="lastlogin">{{ formatRelativeTime(u.updated_at) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- LDAP Table Footer -->
            <div v-if="sortedLdapUsers.length > 0" class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0;justify-content:space-between">
              <span class="mono" style="font-size:11px;color:var(--fg-4)">Showing {{ ((ldapPage - 1) * ldapPageSize) + 1 }} to {{ Math.min(ldapPage * ldapPageSize, sortedLdapUsers.length) }} of {{ sortedLdapUsers.length }} user(s)</span>
              <div v-if="ldapTotalPages > 1" class="pager">
                <button @click="ldapPage--" :disabled="ldapPage <= 1"><ChevronLeftIcon /> Previous</button>
                <button @click="ldapPage++" :disabled="ldapPage >= ldapTotalPages">Next <ChevronRightIcon /></button>
              </div>
            </div>
          </div>
        </div>
      </div>
      <!-- End AD/LDAP Tab -->
    </div>

    <!-- Add User Modal -->
    <TransitionRoot as="template" :show="showAddUserModal">
      <Dialog as="div" class="relative z-50" @close="showAddUserModal = false">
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
              <DialogPanel class="dlg dlg--md">
                <div class="dlg-head">
                  <span class="gi"><PlusIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> USER <span class="br">]</span></span>
                    <DialogTitle as="h3">Create User</DialogTitle>
                    <p class="sub">Create a new user account</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showAddUserModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <form @submit.prevent="saveAddUser">
                  <div class="dlg-body">
                    <div class="f2">
                      <div>
                        <label class="flabel" for="add-first-name">First Name</label>
                        <input
                          type="text"
                          id="add-first-name"
                          v-model="addForm.first_name"
                          required
                          class="inp"
                        />
                      </div>
                      <div>
                        <label class="flabel" for="add-last-name">Last Name</label>
                        <input
                          type="text"
                          id="add-last-name"
                          v-model="addForm.last_name"
                          required
                          class="inp"
                        />
                      </div>
                    </div>

                    <div style="margin-top:18px">
                      <label class="flabel" for="add-email">Email Address</label>
                      <input
                        type="email"
                        id="add-email"
                        v-model="addForm.email"
                        required
                        class="inp"
                      />
                    </div>

                    <div style="margin-top:18px">
                      <label class="flabel" for="add-password">Password</label>
                      <input
                        type="password"
                        id="add-password"
                        v-model="addForm.password"
                        required
                        minlength="8"
                        :class="['inp', passwordValidation.isValid ? '' : 'inp-err']"
                      />
                      <div v-if="addForm.password" class="mt-2 space-y-1">
                        <div class="flex items-center space-x-2">
                          <CheckCircleIcon v-if="passwordValidation.hasMinLength" class="h-4 w-4 text-success-500" />
                          <XCircleIcon v-else class="h-4 w-4 text-error-500" />
                          <span :class="passwordValidation.hasMinLength ? 'text-success-600' : 'text-error-600'" class="text-xs">At least 12 characters</span>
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
                        <div class="flex items-center space-x-2">
                          <CheckCircleIcon v-if="passwordValidation.hasSymbol" class="h-4 w-4 text-success-500" />
                          <XCircleIcon v-else class="h-4 w-4 text-error-500" />
                          <span :class="passwordValidation.hasSymbol ? 'text-success-600' : 'text-error-600'" class="text-xs">One symbol</span>
                        </div>
                      </div>
                    </div>

                    <div style="margin-top:18px">
                      <label class="flabel" for="add-password-confirm">Confirm Password</label>
                      <input
                        type="password"
                        id="add-password-confirm"
                        v-model="addForm.passwordConfirm"
                        required
                        :class="['inp', passwordsMatch ? '' : 'inp-err']"
                      />
                      <p v-if="addForm.passwordConfirm && !passwordsMatch" class="fhint fhint-err">Passwords do not match</p>
                    </div>

                    <div style="margin-top:18px">
                      <label class="flabel">Role</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span style="display:flex;align-items:center;gap:10px;overflow:hidden">
                            <component :is="getRoleIcon(addForm.role)" class="h-5 w-5 flex-shrink-0 text-primary-600 dark:text-primary-400" />
                            <span class="truncate capitalize">{{ addForm.role }}</span>
                          </span>
                          <ChevronUpDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-for="role in roleOptions" :key="role.value" v-slot="{ active }">
                              <button
                                type="button"
                                @click="addForm.role = role.value"
                                :class="['selopt', active ? 'selopt-active' : '', addForm.role === role.value ? 'selopt-sel' : '']"
                              >
                                <span style="display:flex;align-items:center;gap:8px;overflow:hidden">
                                  <component :is="role.icon" class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                                  <span class="truncate">{{ role.label }}</span>
                                </span>
                                <CheckIcon v-if="addForm.role === role.value" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button
                        type="button"
                        @click="showAddUserModal = false"
                        class="btn btn-ghost"
                      >
                        Cancel
                      </button>
                      <button
                        type="submit"
                        :disabled="!passwordValidation.isValid || !passwordsMatch"
                        class="btn btn-primary"
                        :class="(passwordValidation.isValid && passwordsMatch) ? '' : 'btn-disabled'"
                      >
                        Create User
                      </button>
                    </div>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>

  <!-- Set Password Modal (administrator action) -->
  <TransitionRoot :show="showPasswordModal" as="template">
    <Dialog as="div" class="relative z-50" @close="showPasswordModal = false">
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
            <DialogPanel class="dlg dlg--md">
              <div class="dlg-head">
                <span class="gi"><KeyIcon aria-hidden="true" /></span>
                <div>
                  <span class="k"><span class="br">[</span> PASSWORD <span class="br">]</span></span>
                  <DialogTitle as="h3">Set Password</DialogTitle>
                  <p class="sub">For {{ passwordForm.userName }}</p>
                </div>
              </div>

              <form @submit.prevent="submitPassword">
                <div class="dlg-body">
                  <p class="text-sm mb-4" style="color:var(--fg-3)">
                    The user will be signed out of all existing sessions. Any account
                    lockout and any pending password-reset link are cleared.
                  </p>

                  <div class="mb-4">
                    <label class="flabel" for="set-password">New password</label>
                    <input
                      type="password"
                      id="set-password"
                      v-model="passwordForm.password"
                      autocomplete="new-password"
                      :class="['inp', (!passwordForm.password || adminPasswordValidation.isValid) ? '' : 'inp-err']"
                    />
                    <div v-if="passwordForm.password" class="mt-2 space-y-1">
                      <div class="flex items-center gap-2">
                        <CheckCircleIcon v-if="adminPasswordValidation.hasMinLength" class="h-4 w-4 text-success-500" />
                        <span :class="adminPasswordValidation.hasMinLength ? 'text-success-600' : 'text-error-600'" class="text-xs">At least 12 characters</span>
                      </div>
                      <div class="flex items-center gap-2">
                        <CheckCircleIcon v-if="adminPasswordValidation.hasUppercase" class="h-4 w-4 text-success-500" />
                        <span :class="adminPasswordValidation.hasUppercase ? 'text-success-600' : 'text-error-600'" class="text-xs">One uppercase letter</span>
                      </div>
                      <div class="flex items-center gap-2">
                        <CheckCircleIcon v-if="adminPasswordValidation.hasLowercase" class="h-4 w-4 text-success-500" />
                        <span :class="adminPasswordValidation.hasLowercase ? 'text-success-600' : 'text-error-600'" class="text-xs">One lowercase letter</span>
                      </div>
                      <div class="flex items-center gap-2">
                        <CheckCircleIcon v-if="adminPasswordValidation.hasNumber" class="h-4 w-4 text-success-500" />
                        <span :class="adminPasswordValidation.hasNumber ? 'text-success-600' : 'text-error-600'" class="text-xs">One number</span>
                      </div>
                      <div class="flex items-center gap-2">
                        <CheckCircleIcon v-if="adminPasswordValidation.hasSymbol" class="h-4 w-4 text-success-500" />
                        <span :class="adminPasswordValidation.hasSymbol ? 'text-success-600' : 'text-error-600'" class="text-xs">One symbol</span>
                      </div>
                    </div>
                  </div>

                  <div class="mb-2">
                    <label class="flabel" for="set-password-confirm">Confirm password</label>
                    <input
                      type="password"
                      id="set-password-confirm"
                      v-model="passwordForm.passwordConfirm"
                      autocomplete="new-password"
                      :class="['inp', adminPasswordsMatch ? '' : 'inp-err']"
                    />
                    <p v-if="!adminPasswordsMatch" class="text-xs text-error-600 mt-1">The passwords do not match</p>
                  </div>

                  <p v-if="passwordError" class="text-sm text-error-600 mt-3">{{ passwordError }}</p>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="showPasswordModal = false" class="btn btn-ghost">
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="!adminPasswordValidation.isValid || !adminPasswordsMatch || passwordSaving"
                      class="btn btn-primary"
                      :class="(adminPasswordValidation.isValid && adminPasswordsMatch && !passwordSaving) ? '' : 'btn-disabled'"
                    >
                      {{ passwordSaving ? 'Saving...' : 'Set Password' }}
                    </button>
                  </div>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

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
                <span class="gi"><UserGroupIcon aria-hidden="true" /></span>
                <div>
                  <span class="k"><span class="br">[</span> USER GROUP <span class="br">]</span></span>
                  <DialogTitle as="h3">{{ showEditGroupModal ? 'Edit Group' : 'Create Group' }}</DialogTitle>
                  <p class="sub">{{ showEditGroupModal ? 'Update group details and members' : 'Create a new user group' }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeGroupModal">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>
              <div class="dlg-body">
                <div>
                  <label class="flabel">Group Name <span class="req">*</span></label>
                  <input
                    v-model="groupForm.name"
                    type="text"
                    class="inp"
                    placeholder="Engineering, Admins, etc."
                  />
                </div>

                <div style="margin-top:18px">
                  <label class="flabel">Description</label>
                  <textarea
                    v-model="groupForm.description"
                    rows="3"
                    class="inp"
                    placeholder="Optional description..."
                  ></textarea>
                </div>

                <div style="margin-top:18px">
                  <AppSwitch v-model="groupForm.is_active" label="Active" />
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
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button
                    @click="closeGroupModal"
                    type="button"
                    class="btn btn-ghost"
                  >
                    Cancel
                  </button>
                  <button
                    @click="saveGroup"
                    :disabled="!groupForm.name"
                    type="button"
                    class="btn btn-primary"
                    :class="groupForm.name ? '' : 'btn-disabled'"
                  >
                    {{ showEditGroupModal ? 'Save Changes' : 'Create Group' }}
                  </button>
                </div>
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
            <DialogPanel class="dlg dlg--lg">
              <div class="dlg-head">
                <span class="gi"><UsersIcon aria-hidden="true" /></span>
                <div>
                  <span class="k"><span class="br">[</span> USER GROUP <span class="br">]</span></span>
                  <DialogTitle as="h3">Manage Members</DialogTitle>
                  <p class="sub">{{ selectedGroupForMembers?.group_name || selectedGroupForMembers?.name }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="showManageMembersModal = false">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>
              <div class="dlg-body">
                <!-- Two Column Layout: Available Users (Left) and Assigned Users (Right) -->
                <div class="grid grid-cols-2 gap-6">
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
                        <AppTooltip text="Add to group">
                        <button
                          @click="addUserToGroup(user)"
                          class="p-1 text-success-600 hover:text-success-700 dark:text-success-400 dark:hover:text-success-300"

                        >
                          <PlusCircleIcon class="h-5 w-5" />
                        </button>
                        </AppTooltip>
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
                        <AppTooltip text="Remove from group">
                        <button
                          @click="removeUserFromGroup(user)"
                          class="p-1 text-error-600 hover:text-error-700 dark:text-error-400 dark:hover:text-error-300"

                        >
                          <MinusCircleIcon class="h-5 w-5" />
                        </button>
                        </AppTooltip>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button
                    @click="showManageMembersModal = false"
                    type="button"
                    class="btn btn-primary"
                  >
                    Done
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- Delete Group Confirmation Modal -->
  <TransitionRoot as="template" :show="showDeleteGroupModal">
    <Dialog as="div" class="relative z-50" @close="cancelDeleteGroup">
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
                <span class="gi"><ExclamationTriangleIcon aria-hidden="true" /></span>
                <div>
                  <span class="k"><span class="br">[</span> DELETE GROUP <span class="br">]</span></span>
                  <DialogTitle as="h3">Delete User Group</DialogTitle>
                  <p class="sub">
                    Are you sure you want to delete the group <b>"{{ groupToDelete?.name }}"</b>?
                    This action cannot be undone. Group members will not be deleted and will remain in the system.
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="cancelDeleteGroup">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button
                    type="button"
                    @click="cancelDeleteGroup"
                    class="btn btn-ghost"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="deleteGroup"
                    class="btn btn-danger"
                  >
                    Delete Group
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

</template>

<style scoped>
/* ===== Users page-specific design (ported from console mockup) ===== */
/* toolbar */
.dx-tools{display:flex;align-items:center;gap:12px;margin-bottom:18px;margin-top:18px;flex-wrap:wrap}
.dx-vtog{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.dx-vtog :deep(button){width:42px;height:42px;background:transparent;border:0;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.2s}
.dx-vtog :deep(button) svg{width:18px;height:18px}
.dx-vtog :deep(button.on){background:rgba(0,205,171,.12);color:var(--teal)}
.dx-search{position:relative;flex:1;min-width:200px;max-width:360px}
.dx-search svg{position:absolute;left:14px;top:50%;transform:translateY(-50%);width:16px;height:16px;color:var(--fg-4)}
.dx-search input{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 14px 11px 40px;outline:none}
:global(body.light) .dx-search input{background:#fff}
.dx-search input:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.15)}
.dx-rolesel{display:inline-flex;align-items:center;gap:9px;font-size:14px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 15px;cursor:pointer;transition:.2s}
:global(body.light) .dx-rolesel{background:#fff}
.dx-rolesel:hover{border-color:var(--line-teal)}
.dx-rolesel svg{width:14px;height:14px;color:var(--fg-4)}

/* user rows */
.av{width:40px;height:40px;border-radius:50%;flex:none;display:flex;align-items:center;justify-content:center;font-family:var(--sans);font-weight:700;font-size:15px;color:#04231d;background:linear-gradient(135deg,var(--teal),var(--teal-deep));overflow:hidden}
.av :deep(img){width:100%;height:100%;object-fit:cover}
.uent{display:flex;align-items:center;gap:14px}
.uent .um b{font-size:14px;font-weight:600;color:var(--fg);display:block;line-height:1.3}
.uent .um small{font-family:var(--mono);font-size:11.5px;color:var(--fg-4)}
.rolepill{display:inline-flex;align-items:center;gap:8px;font-size:13px;font-weight:500;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:9px;padding:7px 12px;cursor:pointer;transition:.2s;min-width:118px}
:global(body.light) .rolepill{background:#fff}
.rolepill:hover{border-color:var(--line-teal)}
.rolepill :deep(svg.ri){width:15px;height:15px;color:var(--fg-3)}
.rolepill.admin :deep(svg.ri){color:var(--teal)}
.rolepill :deep(svg.cv){width:13px;height:13px;color:var(--fg-4);margin-left:auto}
.statuscell{display:flex;align-items:center;gap:9px}
.secbadges{display:flex;flex-wrap:nowrap;gap:6px;align-items:center}
.sb{display:inline-flex;align-items:center;gap:5px;font-family:var(--mono);font-size:10.5px;font-weight:600;padding:3px 8px;border-radius:7px;border:1px solid;white-space:nowrap;flex:none}
.sb.pw{color:var(--fg-3);background:rgba(255,255,255,.04);border-color:var(--line)}
:global(body.light) .sb.pw{background:rgba(12,44,42,.04)}
.sb.ldap{color:var(--warn-fg);background:rgba(245,158,11,.12);border-color:rgba(245,158,11,.3)}
.sb.oauth{color:#e0524d;background:rgba(224,82,77,.12);border-color:rgba(224,82,77,.3)}
.sb.google{color:#e0524d;background:rgba(224,82,77,.12);border-color:rgba(224,82,77,.3)}
.sb.github{color:var(--fg-2);background:rgba(255,255,255,.05);border-color:var(--line-2)}
.sb.mfa{color:var(--teal);background:rgba(0,205,171,.12);border-color:var(--line-teal)}
.sb.passkey{color:var(--teal);background:rgba(0,205,171,.1);border-color:var(--line-teal)}
.sb .pm{width:11px;height:11px;display:flex}
.sb .pm img{width:11px;height:11px}
.lastlogin{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.uacts{display:flex;align-items:center;gap:3px;justify-content:flex-end}
.uacts :deep(button){width:30px;height:30px;border-radius:8px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.uacts :deep(button) svg{width:15px;height:15px}
.uacts :deep(button:hover){background:rgba(0,205,171,.1);color:var(--teal)}
.uacts :deep(button.del:hover){background:rgba(238,66,61,.12);color:var(--danger-fg)}

/* card view */
.dx-cards{display:grid;grid-template-columns:repeat(auto-fill,minmax(280px,1fr));gap:16px;grid-auto-rows:1fr}
.ucard{display:flex;flex-direction:column;border:1px solid var(--line);border-radius:18px;background:var(--card);padding:22px;transition:.3s}
:global(body.light) .ucard{background:#fff}
.ucard:hover{border-color:var(--line-teal);transform:translateY(-2px);box-shadow:0 16px 40px -24px rgba(0,205,171,.35)}
.ucard .uh{display:flex;align-items:center;gap:13px;margin-bottom:16px}
.ucard .uh .av{width:48px;height:48px;font-size:17px}
.ucard .uh b{font-size:15px;font-weight:600;display:block}
.ucard .uh small{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.ucard .urow{display:flex;align-items:center;justify-content:space-between;padding:8px 0;border-top:1px solid var(--line);font-size:12.5px;color:var(--fg-3)}
.ucard .urow .vv{color:var(--fg);font-family:var(--mono);font-size:12px}
.ucard .ufoot{margin-top:auto;padding-top:14px;display:flex;gap:8px}

/* LDAP synced-users + shared bits */
.ldap-dn{font-family:var(--mono);font-size:11.5px;color:var(--fg-4);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:240px;display:inline-block}
.statustag{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--ok-fg);background:rgba(34,197,94,.12);border:1px solid rgba(34,197,94,.3);border-radius:7px;padding:3px 9px}
.rolelc{font-family:var(--mono);font-size:12px;color:var(--fg-2)}
.rolelc.admin{color:var(--teal);font-weight:600}

/* devices */
.dev-ent{display:flex;align-items:center;gap:14px}
.dev-ic{width:38px;height:38px;border-radius:11px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none;overflow:hidden}
.dev-ic svg{width:19px;height:19px}
.dev-m b{font-size:14px;font-weight:600;color:var(--fg);display:block}
.dev-m small{font-family:var(--mono);font-size:11px;color:var(--fg-4);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:260px;display:block}
.pager{display:flex;align-items:center;gap:10px}
.pager :deep(button){display:inline-flex;align-items:center;gap:6px;font-family:var(--sans);font-size:13px;font-weight:500;color:var(--fg-2);background:transparent;border:1px solid var(--line-2);border-radius:9px;padding:8px 14px;cursor:pointer;transition:.2s}
.pager :deep(button:hover){border-color:var(--line-teal);color:var(--teal)}
.pager :deep(button:disabled){opacity:.45;cursor:not-allowed}
.pager :deep(button) svg{width:14px;height:14px}
.pager .pinfo{font-family:var(--mono);font-size:12px;color:var(--fg-3)}

@media(max-width:680px){.dx-search{max-width:none}}

/* ===== buttons (mockup admin-kit: inline, auto-width — overrides console-kit full-width .btn on this page) ===== */
.btn{width:auto;justify-content:center;gap:8px;font-family:var(--sans);font-weight:600;font-size:13.5px;border:0;cursor:pointer;border-radius:11px;padding:10px 17px;transition:.2s;white-space:nowrap}
.btn :deep(svg),.btn svg{width:16px;height:16px;margin:0}
.btn-sm{padding:7px 13px;font-size:12.5px;border-radius:9px}
.btn-primary{background:var(--teal);color:#04231d;box-shadow:0 10px 24px -10px rgba(0,205,171,.6)}
.btn-primary:hover{background:var(--teal-2);transform:translateY(-1px)}
.btn-ghost{background:transparent;color:var(--fg);border:1px solid var(--line-2)}
.btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}
.btn-danger{background:rgba(238,66,61,.12);color:var(--danger-fg);border:1px solid rgba(238,66,61,.3)}
.btn-danger:hover{background:rgba(238,66,61,.2)}

/* ===== Headless-UI dropdown panels — console look ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button),.dx-menu :deep(a){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s;text-decoration:none}
.dx-menu :deep(button:hover),.dx-menu :deep(a:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}

/* ===== tab icon alignment + count badge ===== */
.tab{display:inline-flex;align-items:center;gap:7px}
.tab svg{width:15px;height:15px;flex:none}
.tab .c{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);margin-left:1px}
.tab.active .c{color:var(--teal)}

/* card-view security badges may wrap (the table row keeps them on one line) */
.ucard .secbadges{flex-wrap:wrap}

/* let dropdowns escape the card (devices assign-user menu was clipped by .panel overflow:hidden) */
.panel.dropdown-safe{overflow:visible}
</style>

<script setup lang="ts">
import { originalMessage, tr, wordTitle } from '@/i18n'
import { showDate } from '@/utils/dateTime'
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest, buildApiUrl } from '@/config/api'
import { fetchAllUsers } from '@/utils/fetchAllUsers'
import { apiErrorText } from '@/utils/apiErrorText'
import { listConnections, updateConnection } from '@/services/unifiedVpnApi'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppCheckboxGroup from '@/components/ui/AppCheckboxGroup.vue'
import { useAuthStore } from '@/stores/auth'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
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
  ArrowPathIcon,
  XMarkIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'

import AppTooltip from '@/components/ui/AppTooltip.vue'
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
// Alphabetical (case-insensitive) user list for the device-assignment dropdown.
// The main users table keeps its own ordering — only the dropdown is sorted.
const sortedUsersForAssign = computed(() =>
  // The built-in 'system' account IS offered here, on the owner's explicit request.
  // Be aware of what it means: 'system' holds the broad site/network grants that
  // infrastructure (s2s) peers rely on -- peer.user_id = 'system' is what lifts a peer
  // out of the PRIVYCS-ACCESS default-deny ACL. Assigning a client device to it
  // therefore hands that device the system's network reach. It is an admin-only action
  // and an admin can already grant the same reach by other means, so this is a
  // deliberate shortcut, not a privilege boundary being crossed.
  [...(users.value ?? [])].sort((a, b) => {
    const an = `${a.first_name || ''} ${a.last_name || ''}`.trim() || a.email || ''
    const bn = `${b.first_name || ''} ${b.last_name || ''}`.trim() || b.email || ''
    return String(an).localeCompare(String(bn), undefined, { sensitivity: 'base', numeric: true })
  })
)
const stats = ref<UserStats>({} as UserStats)
// KPI cards count the SAME array the rows render (users.value, which the
// server returns already filtered by role/search), so changing a filter
// updates the cards too. fetchUsers loads every page, so these are exact.
const filteredUserStats = computed(() => {
  const list = users.value ?? []
  return {
    total: list.length,
    active: list.filter(u => u.is_active).length,
    online: list.filter(u => u.is_online).length,
    mfa: list.filter(u => u.mfa_enabled).length,
  }
})
const loading = ref(false)
const viewMode = ref<'table' | 'cards'>('table')
const searchQuery = ref('')
const roleFilter = ref('')
const sortColumn = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc' | null>(null)
const usersPage = ref(1)
const usersPageSize = ref(20)
const usersTotalPages = computed(() => Math.max(1, Math.ceil(users.value.length / usersPageSize.value)))
const paginatedUsers = computed(() => {
  const start = (usersPage.value - 1) * usersPageSize.value
  return users.value.slice(start, start + usersPageSize.value)
})
watch(() => users.value.length, () => {
  if ((usersPage.value - 1) * usersPageSize.value >= users.value.length) usersPage.value = 1
})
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
const showPasswordModal = ref(false)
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
  { value: 'admin', label: tr('Admin'), icon: ShieldCheckIcon },
  { value: 'user', label: tr('User'), icon: UsersIcon },
  { value: 'api', label: tr('API'), icon: CommandLineIcon }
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
  // Member rows carry the membership id in id and the user in user_id.
  const assignedIds = new Set(assignedGroupUsers.value.map((u: any) => u.user_id ?? u.id))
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
    showToast(tr('Failed to delete group'), 'error')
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
      showToast(tr('A user group with this name already exists'), 'error')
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
    const msg = originalMessage(error)
    if (error?.status === 409 || msg.includes('already exists')) {
      showToast(tr('A user group with this name already exists'), 'error')
    } else {
      showToast(tr('Failed to save group'), 'error')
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
    showToast(tr('Failed to add user to group'), 'error')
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
    showToast(tr('Failed to remove user from group'), 'error')
  }
}

// Password validation computed properties
// Mirrors the SERVER policy in cmd/gateway/password_validator.go. Until
// 0.9.5.87 this asked for eight characters and no symbol while the server
// enforced twelve with one -- and CreateUser did not check at all, so the form
// was the only gate and curl walked past it. Showing weaker rules than the
// server enforces means the button enables for a password the request then
// rejects.
const passwordValidation = computed(() => {
  const password = addForm.value.password
  const checks = {
    hasMinLength: password.length >= 12,
    hasUppercase: /[A-Z]/.test(password),
    hasLowercase: /[a-z]/.test(password),
    hasNumber: /\d/.test(password),
    hasSymbol: /[^A-Za-z0-9]/.test(password)
  }
  return { ...checks, isValid: Object.values(checks).every(Boolean) }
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
    usersPage.value = 1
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

    // Show the built-in 'system' account too: it owns site-to-site peers, so the
    // devices view must resolve device.user_id === 'system' to a name, and admins
    // should see it. It is guarded against deletion (frontend + backend).
    users.value = await fetchAllUsers(params)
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
  usersPage.value = 1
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
    showToast(tr('Failed to change the role: {0}', [apiErrorText(error)]), 'error')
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
    showToast(tr('Failed to change the user status: {0}', [apiErrorText(error)]), 'error')
  }
}

// Delete user
const deleteUser = async (userId: string) => {
  const confirmed = await showConfirm({
    title: tr('Delete User'),
    message: tr('Are you sure you want to delete this user and all their VPN devices? This action cannot be undone.'),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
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
    showToast(tr('Failed to delete user: {0}', [apiErrorText(error)]), 'error')
    await fetchUsers()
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
      } catch (error) {
        console.error(`Failed to remove user from group ${groupId}:`, error)
      }
    }

    showEditModal.value = false
    await fetchUsers()
    await fetchUserGroups() // Refresh groups to update member_count
  } catch (error) {
    console.error('Failed to update user:', error)
    showToast(tr('Failed to save the user: {0}', [apiErrorText(error)]), 'error')
  }
}

// Save new user
const saveAddUser = async () => {
  try {
    // Validate passwords match and meet requirements
    if (!passwordsMatch.value) {
      showToast(tr('Passwords do not match'), 'error')
      return
    }

    if (!passwordValidation.value.isValid) {
      showToast(tr('Password does not meet requirements'), 'error')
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
    showToast(tr('Failed to create user: {0}', [apiErrorText(error) || tr('network error')]), 'error')
  }
}

// Set a user's password (administrator action).
//
// Every other password path in the product is self-service and needs the current
// password or a mail round-trip, so before this existed a locked-out account
// could not be helped at all.
const passwordForm = ref({ userId: '', userName: '', password: '', passwordConfirm: '' })
const passwordSaving = ref(false)
const passwordError = ref('')

// These mirror the SERVER's policy (cmd/gateway/password_validator.go): 12
// characters, upper, lower, digit, symbol. Note this is stricter than the
// create-user form above, which still asks for 8 and no symbol -- the two were
// never reconciled, and showing the weaker set here would let the dialog accept
// what the endpoint then rejects.
const adminPasswordValidation = computed(() => {
  const p = passwordForm.value.password
  const checks = {
    hasMinLength: p.length >= 12,
    hasUppercase: /[A-Z]/.test(p),
    hasLowercase: /[a-z]/.test(p),
    hasNumber: /\d/.test(p),
    hasSymbol: /[^A-Za-z0-9]/.test(p)
  }
  return { ...checks, isValid: Object.values(checks).every(Boolean) }
})

const adminPasswordsMatch = computed(() =>
  !passwordForm.value.passwordConfirm ||
  passwordForm.value.password === passwordForm.value.passwordConfirm
)

const resetPassword = (userId: string) => {
  const user = users.value.find((u: any) => u.id === userId)
  passwordForm.value = {
    userId,
    userName: user ? (`${user.first_name || ''} ${user.last_name || ''}`.trim() || user.email || userId) : userId,
    password: '',
    passwordConfirm: ''
  }
  passwordError.value = ''
  showPasswordModal.value = true
}

const submitPassword = async () => {
  if (!adminPasswordValidation.value.isValid || !adminPasswordsMatch.value) return
  passwordSaving.value = true
  passwordError.value = ''
  try {
    await apiRequest(`/api/v1/users/${passwordForm.value.userId}/password`, {
      method: 'PUT',
      body: JSON.stringify({ password: passwordForm.value.password })
    })
    showPasswordModal.value = false
    // Cleared immediately rather than left in reactive state after the dialog
    // closes -- there is no reason for the plaintext to outlive the request.
    passwordForm.value = { userId: '', userName: '', password: '', passwordConfirm: '' }
    showToast(tr('Password updated. The user has been signed out of existing sessions.'), 'success')
  } catch (error: any) {
    // The server names the requirement that failed; surfacing it beats a
    // generic failure the operator cannot act on.
    passwordError.value = error?.message || tr('Failed to set the password')
  } finally {
    passwordSaving.value = false
  }
}

// Helper functions
const formatDate = (dateString: string | null) => {
  if (!dateString) return tr('Never')
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffHours = Math.floor(diffMs / (1000 * 60 * 60))
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))

  if (diffHours < 1) return tr('Just now')
  if (diffHours < 24) return tr('{0} hours ago', [diffHours])
  if (diffDays === 1) return tr('Yesterday')
  if (diffDays < 7) return tr('{0} days ago', [diffDays])
  if (diffDays < 30) return tr('{0} weeks ago', [Math.floor(diffDays / 7)])
  if (diffDays < 365) return tr('{0} months ago', [Math.floor(diffDays / 30)])
  return showDate(date)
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

// Auto-refresh so device connect/disconnect state does not go stale until reload.
const USERS_REFRESH_INTERVAL = 30000
let usersRefreshId = null

onMounted(() => {
  fetchUsers()
  fetchStats()
  fetchUserGroups()
  fetchDevices()

  usersRefreshId = setInterval(() => {
    fetchDevices()
    fetchStats()
  }, USERS_REFRESH_INTERVAL)
})

onUnmounted(() => {
  if (usersRefreshId) {
    clearInterval(usersRefreshId)
    usersRefreshId = null
  }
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

// The devices tab had no filter ref of its own -- the list is fetched whole via
// listConnections({ page_size: 10000 }) and rendered as-is -- so the stat cards get
// one. Each card owns one value; '' is the "show all" sentinel the Total card holds.
const deviceFilter = ref('')

// Toolbar filters, mirroring the list tab (free search + dropdowns). They AND with
// deviceFilter, so clicking a stat card narrows whatever the dropdowns already selected.
const DEVICE_UNASSIGNED = '__unassigned__'
const deviceSearch = ref('')
const deviceInterfaceFilter = ref('')
const deviceUserFilter = ref('')
const deviceStatusFilter = ref('')

// Options come from the devices actually loaded, not from the full interface/user
// inventory: a dropdown entry that can never match a row is noise.
const deviceInterfaceOptions = computed(() => {
  const seen = new Set<string>()
  for (const d of devices.value ?? []) {
    if (d.interface_name) seen.add(d.interface_name)
  }
  return [...seen].sort((a, b) => a.localeCompare(b, undefined, { sensitivity: 'base', numeric: true }))
})

// Deliberately includes the built-in 'system' account: infrastructure peers already
// belong to it, so its devices must be filterable. This is a FILTER list, independent
// of sortedUsersForAssign, which governs manual assignment.
const deviceUserOptions = computed(() => {
  const seen = new Map<string, string>()
  for (const d of devices.value ?? []) {
    if (d.user_id) seen.set(d.user_id, deviceUserName(d.user_id) || d.user_id)
  }
  return [...seen.entries()]
    .map(([id, name]) => ({ id, name }))
    .sort((a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: 'base', numeric: true }))
})

const deviceFiltersActive = computed(() =>
  !!(deviceSearch.value.trim() || deviceInterfaceFilter.value || deviceUserFilter.value ||
     deviceStatusFilter.value || deviceFilter.value)
)

const clearDeviceFilters = () => {
  deviceSearch.value = ''
  deviceInterfaceFilter.value = ''
  deviceUserFilter.value = ''
  deviceStatusFilter.value = ''
  deviceFilter.value = ''
}

const filteredDevices = computed(() => {
  const q = deviceSearch.value.trim().toLowerCase()
  return (devices.value ?? []).filter((d: Device) => {
    // Stat-card filter: one value at a time, '' is the show-all sentinel.
    if (deviceFilter.value === 'offline' && d.is_connected) return false
    if (deviceFilter.value === 'unassigned' && d.user_id) return false

    if (deviceInterfaceFilter.value && d.interface_name !== deviceInterfaceFilter.value) return false

    if (deviceUserFilter.value === DEVICE_UNASSIGNED && d.user_id) return false
    if (deviceUserFilter.value && deviceUserFilter.value !== DEVICE_UNASSIGNED &&
        d.user_id !== deviceUserFilter.value) return false

    if (deviceStatusFilter.value === 'connected' && !d.is_connected) return false
    if (deviceStatusFilter.value === 'offline' && d.is_connected) return false

    if (q) {
      const hay = [
        d.connection_name, d.identifier, d.interface_name,
        d.user_id ? deviceUserName(d.user_id) : '',
      ].filter(Boolean).join(' ').toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

// A shorter list can leave a held page number past the end.
watch([deviceSearch, deviceInterfaceFilter, deviceUserFilter, deviceStatusFilter], () => {
  devicesCurrentPage.value = 1
})

// Pagination rewind: the filtered list is shorter, so a held page number can land
// past the end.
const { statCard: deviceCard } = useStatCardFilter(deviceFilter, {
  onChange: () => { devicesCurrentPage.value = 1 }
})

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
  const list = [...filteredDevices.value]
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
    showToast(tr('Device "{0}" reassigned to {1}', [device.connection_name, userName]), 'success')

    // Trigger network access policy sync
    await triggerNetworkAccessSync()
  } catch (error) {
    showToast(tr('Failed to reassign device'), 'error')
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
    'google': tr('Google'),
    'microsoft': tr('Microsoft'),
    'authentik': tr('Authentik'),
    'custom': tr('OAuth')
  }
  return names[providerType] || tr('OAuth')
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
    const allUsers = await fetchAllUsers()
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
  if (!dateStr) return tr('Never')
  try {
    const d = new Date(dateStr)
    const now = new Date()
    const diff = now.getTime() - d.getTime()
    const seconds = Math.floor(diff / 1000)
    if (seconds < 60) return tr('Just now')
    const minutes = Math.floor(seconds / 60)
    if (minutes < 60) return tr('{0}m ago', [minutes])
    const hours = Math.floor(minutes / 60)
    if (hours < 24) return tr('{0}h ago', [hours])
    const days = Math.floor(hours / 24)
    if (days < 30) return tr('{0}d ago', [days])
    return showDate(d)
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
