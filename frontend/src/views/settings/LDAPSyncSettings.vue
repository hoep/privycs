<template>
  <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-text">LDAP / Active Directory Sync</h2>
      <p class="mt-2 text-sm text-text-secondary">Synchronize users from an LDAP or Active Directory server</p>
    </div>

    <!-- Status Messages -->
    <div v-if="message" :class="[
      'mb-6 rounded-lg px-4 py-3 text-sm',
      messageType === 'success' ? 'bg-success-50 text-success-800 dark:bg-success-900/20 dark:text-success-300' :
      messageType === 'error' ? 'bg-error-50 text-error-800 dark:bg-error-900/20 dark:text-error-300' :
      'bg-warning-50 text-warning-800 dark:bg-warning-900/20 dark:text-warning-300'
    ]">
      {{ message }}
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <ArrowPathIcon class="h-8 w-8 animate-spin text-text-tertiary" />
    </div>

    <div v-else class="space-y-8">

      <!-- Settings Toggle -->
      <button @click="showSettings = !showSettings"
        class="w-full flex items-center justify-between px-5 py-3 bg-surface rounded-lg border border-border hover:bg-surface-hover transition-colors">
        <div class="flex items-center gap-3">
          <div class="p-1.5 rounded-lg bg-primary-600">
            <ServerStackIcon class="h-4 w-4 text-white" />
          </div>
          <span class="text-sm font-semibold text-text">Configuration</span>
          <span v-if="config.enabled" class="text-xs px-2 py-0.5 rounded-full bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-300">Enabled</span>
          <span v-else class="text-xs px-2 py-0.5 rounded-full bg-surface-secondary text-text-tertiary">Disabled</span>
        </div>
        <ChevronDownIcon :class="['h-5 w-5 text-text-tertiary transition-transform', showSettings ? 'rotate-180' : '']" />
      </button>

      <!-- Sync Status Summary (visible when collapsed) -->
      <div v-if="!showSettings && syncStatus.last_sync_at" class="flex items-center gap-4 px-4 py-2.5 rounded-lg bg-surface border border-border text-sm">
        <div class="flex items-center gap-2">
          <CheckCircleIcon v-if="!syncStatus.last_sync_error" class="h-4 w-4 text-success-500" />
          <ExclamationCircleIcon v-else class="h-4 w-4 text-error-500" />
          <span class="text-text-secondary">Last sync: {{ formatDate(syncStatus.last_sync_at) }}</span>
        </div>
        <span v-if="syncStatus.last_sync_result" class="text-text-tertiary">{{ syncStatus.last_sync_result }}</span>
      </div>

      <div v-show="showSettings" class="space-y-8">

      <!-- Card 1: Connection Settings -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <ServerStackIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Connection Settings</h3>
              <p class="text-sm text-text-secondary">LDAP server connection configuration</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-5">
          <!-- Enable toggle -->
          <div class="flex items-center justify-between">
            <div>
              <label class="block text-sm font-medium text-text">Enable LDAP Sync</label>
              <p class="mt-1 text-sm text-text-secondary">Activate synchronization with your directory server</p>
            </div>
            <button @click="config.enabled = !config.enabled" type="button"
              :class="[config.enabled ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
              <span :class="[config.enabled ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
            </button>
          </div>

          <!-- Server URL -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Server URL</label>
            <input v-model="config.server_url" type="text"
              placeholder="ldaps://dc.example.com:636"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
            <p class="mt-1 text-xs text-text-tertiary">Use ldaps:// for secure connections or ldap:// with StartTLS</p>
          </div>

          <!-- Bind DN -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Bind DN</label>
            <input v-model="config.bind_dn" type="text"
              placeholder="CN=svc-privycs,OU=Service Accounts,DC=example,DC=com"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
            <p class="mt-1 text-xs text-text-tertiary">Distinguished name of the service account used for binding</p>
          </div>

          <!-- Bind Password -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Bind Password</label>
            <div class="relative">
              <input v-model="config.bind_password" :type="showPassword ? 'text' : 'password'"
                :placeholder="config.has_password ? '(encrypted, enter new to change)' : 'Enter bind password'"
                class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 pr-16" />
              <button @click="showPassword = !showPassword" type="button"
                class="absolute inset-y-0 right-0 px-3 flex items-center text-text-tertiary hover:text-text">
                <span class="text-xs">{{ showPassword ? 'Hide' : 'Show' }}</span>
              </button>
            </div>
          </div>

          <!-- Use TLS toggle -->
          <div class="flex items-center justify-between">
            <div>
              <label class="block text-sm font-medium text-text">Use TLS</label>
              <p class="mt-1 text-sm text-text-secondary">Enable TLS encryption for the connection</p>
            </div>
            <button @click="config.use_tls = !config.use_tls" type="button"
              :class="[config.use_tls ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
              <span :class="[config.use_tls ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
            </button>
          </div>

          <!-- Skip TLS Verify toggle -->
          <div class="flex items-center justify-between">
            <div>
              <label class="block text-sm font-medium text-text">Skip TLS Verify</label>
              <p class="mt-1 text-sm text-text-secondary">Skip certificate verification (not recommended for production)</p>
            </div>
            <button @click="config.skip_tls_verify = !config.skip_tls_verify" type="button"
              :class="[config.skip_tls_verify ? 'bg-warning-500' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
              <span :class="[config.skip_tls_verify ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
            </button>
          </div>

        </div>
      </section>

      <!-- Card 2: Search Configuration -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <MagnifyingGlassIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Search Configuration</h3>
              <p class="text-sm text-text-secondary">Define how users are discovered in the directory</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-5">
          <!-- Base DN -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Base DN</label>
            <input v-model="config.base_dn" type="text"
              placeholder="OU=Users,DC=example,DC=com"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
            <p class="mt-1 text-xs text-text-tertiary">The base distinguished name to search for users</p>
          </div>

          <!-- Search Filter -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Search Filter</label>
            <input v-model="config.search_filter" type="text"
              placeholder="(objectClass=user)"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
            <p class="mt-1 text-xs text-text-tertiary">LDAP search filter to match user objects</p>
          </div>

          <!-- Username Attribute -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Username Attribute</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.username_attr || 'Select' }}
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-56 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="attr in usernameAttrs" :key="attr" v-slot="{ active }">
                      <button @click="config.username_attr = attr"
                        :class="[active ? 'bg-surface-hover' : '', config.username_attr === attr ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ attr }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">LDAP attribute used as the username</p>
          </div>

          <!-- Email Attribute -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Email Attribute</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.email_attr || 'Select' }}
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-56 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="attr in emailAttrs" :key="attr" v-slot="{ active }">
                      <button @click="config.email_attr = attr"
                        :class="[active ? 'bg-surface-hover' : '', config.email_attr === attr ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ attr }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">LDAP attribute containing the user email address</p>
          </div>

          <!-- First Name Attribute -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">First Name Attribute</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.firstname_attr || 'Select' }}
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-56 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="attr in firstnameAttrs" :key="attr" v-slot="{ active }">
                      <button @click="config.firstname_attr = attr"
                        :class="[active ? 'bg-surface-hover' : '', config.firstname_attr === attr ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ attr }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">LDAP attribute for the user first name</p>
          </div>

          <!-- Last Name Attribute -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Last Name Attribute</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.lastname_attr || 'Select' }}
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-56 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="attr in lastnameAttrs" :key="attr" v-slot="{ active }">
                      <button @click="config.lastname_attr = attr"
                        :class="[active ? 'bg-surface-hover' : '', config.lastname_attr === attr ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ attr }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">LDAP attribute for the user last name</p>
          </div>
        </div>
      </section>

      <!-- Card 3: Group Filter & Role Mapping -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <UserGroupIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Group Filter & Role Mapping</h3>
              <p class="text-sm text-text-secondary">Restrict sync to group members and map roles</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-5">
          <!-- Enable Group Filter toggle -->
          <div class="flex items-center justify-between">
            <div>
              <label class="block text-sm font-medium text-text">Enable Group Filter</label>
              <p class="mt-1 text-sm text-text-secondary">Only sync users who are members of a specific group</p>
            </div>
            <button @click="config.group_filter_enabled = !config.group_filter_enabled" type="button"
              :class="[config.group_filter_enabled ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
              <span :class="[config.group_filter_enabled ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
            </button>
          </div>

          <!-- Group DN -->
          <div v-if="config.group_filter_enabled">
            <label class="block text-sm font-medium text-text mb-2">Group DN</label>
            <input v-model="config.group_dn" type="text"
              placeholder="CN=VPN-Users,OU=Groups,DC=example,DC=com"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
            <p class="mt-1 text-xs text-text-tertiary">Distinguished name of the group to filter users by</p>
          </div>

          <!-- Admin Group DN -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Admin Group DN</label>
            <input v-model="config.admin_group_dn" type="text"
              placeholder="CN=VPN-Admins,OU=Groups,DC=example,DC=com"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
            <p class="mt-1 text-xs text-text-tertiary">Members of this group will be assigned the admin role</p>
          </div>

          <!-- Default Role -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Default Role</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.default_role || 'Select' }}
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-56 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="role in roles" :key="role" v-slot="{ active }">
                      <button @click="config.default_role = role"
                        :class="[active ? 'bg-surface-hover' : '', config.default_role === role ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ role }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Role assigned to synced users who are not in the admin group</p>
          </div>
        </div>
      </section>

      <!-- Card 4: Sync Schedule & Status -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <ClockIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Sync Schedule & Status</h3>
              <p class="text-sm text-text-secondary">Configure automatic synchronization and view status</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-5">
          <!-- Enable Auto-Sync toggle -->
          <div class="flex items-center justify-between">
            <div>
              <label class="block text-sm font-medium text-text">Enable Auto-Sync</label>
              <p class="mt-1 text-sm text-text-secondary">Automatically synchronize users on a schedule</p>
            </div>
            <button @click="config.auto_sync_enabled = !config.auto_sync_enabled" type="button"
              :class="[config.auto_sync_enabled ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
              <span :class="[config.auto_sync_enabled ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
            </button>
          </div>

          <!-- Sync Interval -->
          <div v-if="config.auto_sync_enabled">
            <label class="block text-sm font-medium text-text mb-2">Sync Interval</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                Every {{ config.sync_interval_hours }} {{ config.sync_interval_hours === 1 ? 'hour' : 'hours' }}
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-56 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="interval in syncIntervals" :key="interval" v-slot="{ active }">
                      <button @click="config.sync_interval_hours = interval"
                        :class="[active ? 'bg-surface-hover' : '', config.sync_interval_hours === interval ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        Every {{ interval }} {{ interval === 1 ? 'hour' : 'hours' }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">How often to synchronize users from the directory</p>
          </div>

          <!-- Sync Status -->
          <div class="pt-3 border-t border-border space-y-3">
            <h4 class="text-sm font-medium text-text">Sync Status</h4>

            <!-- Running indicator -->
            <div v-if="syncStatus.sync_running" class="flex items-center space-x-2 text-primary-600 dark:text-primary-400">
              <ArrowPathIcon class="h-5 w-5 animate-spin" />
              <span class="text-sm font-medium">Sync in progress...</span>
            </div>

            <!-- Last sync time -->
            <div class="text-sm text-text-secondary">
              <span class="font-medium text-text">Last sync:</span>
              {{ syncStatus.last_sync_at ? formatDate(syncStatus.last_sync_at) : 'Never' }}
            </div>

            <!-- Last sync result -->
            <div v-if="syncStatus.last_sync_result" class="flex items-center space-x-2"
              :class="!syncStatus.last_sync_error ? 'text-success-600 dark:text-success-400' : 'text-error-600 dark:text-error-400'">
              <CheckCircleIcon v-if="!syncStatus.last_sync_error" class="h-5 w-5" />
              <ExclamationCircleIcon v-else class="h-5 w-5" />
              <span class="text-sm font-medium">{{ syncStatus.last_sync_result }}</span>
            </div>

            <!-- Error message -->
            <div v-if="syncStatus.last_sync_error" class="rounded-md bg-error-50 dark:bg-error-900/20 px-3 py-2">
              <p class="text-sm text-error-800 dark:text-error-300">{{ syncStatus.last_sync_error }}</p>
            </div>
          </div>
        </div>
      </section>

      <!-- Action Buttons -->
      <div class="flex items-center justify-end space-x-4 pt-4">
        <button @click="triggerSync" :disabled="syncing || syncStatus.sync_running"
          class="inline-flex items-center px-4 py-2 border border-border rounded-lg shadow-sm text-sm font-medium text-text bg-surface hover:bg-surface-hover disabled:opacity-50 disabled:cursor-not-allowed">
          <ArrowPathIcon v-if="syncing || syncStatus.sync_running" class="h-4 w-4 mr-2 animate-spin" />
          <UserGroupIcon v-else class="h-4 w-4 mr-2" />
          <span v-if="syncing || syncStatus.sync_running">Syncing...</span>
          <span v-else>Sync Now</span>
        </button>
        <button @click="testConnection" :disabled="testingConnection"
          class="inline-flex items-center px-4 py-2 border border-border rounded-lg shadow-sm text-sm font-medium text-text bg-surface hover:bg-surface-hover disabled:opacity-50 disabled:cursor-not-allowed">
          <ArrowPathIcon v-if="testingConnection" class="h-4 w-4 mr-2 animate-spin" />
          <ServerStackIcon v-else class="h-4 w-4 mr-2" />
          <span v-if="testingConnection">Testing...</span>
          <span v-else>Test Connection</span>
        </button>
        <button @click="saveConfig" :disabled="saving"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed">
          <span v-if="saving">Saving...</span>
          <span v-else>Save Settings</span>
        </button>
      </div>
      </div><!-- end showSettings -->
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  ServerStackIcon,
  MagnifyingGlassIcon,
  UserGroupIcon,
  ClockIcon,
  ChevronDownIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'

const loading = ref(true)
const saving = ref(false)
const showSettings = ref(false)
const syncing = ref(false)
const testingConnection = ref(false)
const showPassword = ref(false)
const message = ref('')
const messageType = ref('success')
const testResult = ref(null)

const config = reactive({
  enabled: false,
  server_url: '',
  bind_dn: '',
  bind_password: '',
  has_password: false,
  base_dn: '',
  search_filter: '(objectClass=user)',
  username_attr: 'sAMAccountName',
  email_attr: 'mail',
  firstname_attr: 'givenName',
  lastname_attr: 'sn',
  group_filter_enabled: false,
  group_dn: '',
  admin_group_dn: '',
  default_role: 'user',
  sync_interval_hours: 6,
  auto_sync_enabled: true,
  use_tls: true,
  skip_tls_verify: false,
})

const syncStatus = reactive({
  last_sync_at: null,
  last_sync_result: '',
  last_sync_error: '',
  sync_running: false,
})

const usernameAttrs = ['sAMAccountName', 'uid', 'cn', 'userPrincipalName']
const emailAttrs = ['mail', 'email', 'userPrincipalName']
const firstnameAttrs = ['givenName', 'cn', 'displayName']
const lastnameAttrs = ['sn', 'surname']
const syncIntervals = [1, 3, 6, 12, 24]
const roles = ['user', 'admin']

function formatDate(dateStr) {
  if (!dateStr) return 'Never'
  try {
    const d = new Date(dateStr)
    return d.toLocaleString()
  } catch {
    return dateStr
  }
}

function showMessage(text, type = 'success', duration = 5000) {
  message.value = text
  messageType.value = type
  if (duration > 0) {
    setTimeout(() => { message.value = '' }, duration)
  }
}

async function loadConfig() {
  loading.value = true
  try {
    const response = await apiRequest('/api/v1/settings/ldap')
    const data = response?.data || response?.config || response
    if (data) {
      Object.keys(config).forEach(key => {
        if (key in data && data[key] !== null && data[key] !== undefined) {
          config[key] = data[key]
        }
      })
    }
  } catch (error) {
    showMessage(error.message || 'Failed to load settings', 'error')
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  saving.value = true
  try {
    const payload = {
      enabled: config.enabled,
      server_url: config.server_url,
      bind_dn: config.bind_dn,
      base_dn: config.base_dn,
      search_filter: config.search_filter,
      username_attr: config.username_attr,
      email_attr: config.email_attr,
      firstname_attr: config.firstname_attr,
      lastname_attr: config.lastname_attr,
      group_filter_enabled: config.group_filter_enabled,
      group_dn: config.group_dn,
      admin_group_dn: config.admin_group_dn,
      default_role: config.default_role,
      sync_interval_hours: config.sync_interval_hours,
      auto_sync_enabled: config.auto_sync_enabled,
      use_tls: config.use_tls,
      skip_tls_verify: config.skip_tls_verify,
    }
    // Only send password if user entered a new one
    if (config.bind_password) {
      payload.bind_password = config.bind_password
    }
    const response = await apiRequest('/api/v1/settings/ldap', {
      method: 'PUT',
      data: payload
    })
    if (response.success) {
      showMessage('LDAP settings saved successfully')
      // Clear password field after save
      config.bind_password = ''
      config.has_password = true
    } else {
      showMessage(response.message || 'Failed to save settings', 'error')
    }
  } catch (error) {
    showMessage(error.message || 'Failed to save settings', 'error')
  } finally {
    saving.value = false
  }
}

async function testConnection() {
  testingConnection.value = true
  testResult.value = null
  try {
    // Save config first so the backend uses current values
    await saveConfig()
    const response = await apiRequest('/api/v1/settings/ldap/test', {
      method: 'POST',
    })
    testResult.value = {
      success: response.success,
      message: response.message || (response.success ? 'Connection successful' : 'Connection failed')
    }
  } catch (error) {
    testResult.value = {
      success: false,
      message: error.message || 'Connection test failed'
    }
  } finally {
    testingConnection.value = false
  }
}

async function triggerSync() {
  syncing.value = true
  try {
    const response = await apiRequest('/api/v1/settings/ldap/sync', {
      method: 'POST'
    })
    if (response.success) {
      showMessage('LDAP sync triggered successfully')
      // Reload status after a short delay
      setTimeout(() => loadStatus(), 2000)
    } else {
      showMessage(response.message || 'Failed to trigger sync', 'error')
    }
  } catch (error) {
    showMessage(error.message || 'Failed to trigger sync', 'error')
  } finally {
    syncing.value = false
  }
}

async function loadStatus() {
  try {
    const response = await apiRequest('/api/v1/settings/ldap/status')
    const data = response?.data || response?.status || response
    if (data) {
      Object.keys(syncStatus).forEach(key => {
        if (key in data) {
          syncStatus[key] = data[key]
        }
      })
    }
  } catch {
    // Silently ignore status polling errors
  }
}

let statusInterval = null

onMounted(() => {
  loadConfig()
  loadStatus()
  statusInterval = setInterval(loadStatus, 10000)
})

onUnmounted(() => {
  if (statusInterval) clearInterval(statusInterval)
})
</script>
