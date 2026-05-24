<template>
  <div>
    <!-- ===== AUTO-BACKUP SCHEDULE ===== -->
    <div class="card mb-8">
      <div class="px-6 py-5 border-b border-border">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <ClockIcon class="w-5 h-5 text-white" />
            </div>
            <div>
              <h2 class="text-lg font-semibold text-text">Automatic Backups</h2>
              <p class="text-sm text-text-secondary">Schedule daily backups with retention policy</p>
            </div>
          </div>
          <button @click="schedule.enabled = !schedule.enabled; saveSchedule()" type="button"
            :class="[schedule.enabled ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
            <span :class="[schedule.enabled ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
          </button>
        </div>
      </div>
      <div v-if="schedule.enabled" class="p-6 space-y-4">
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <!-- Schedule Time -->
          <div>
            <label class="block text-sm font-medium text-text mb-1">Daily at</label>
            <div class="flex items-center gap-1">
              <AppListbox
                v-model="schedule.schedule_hour"
                @update:model-value="saveSchedule"
                :options="hourOptions"
                placeholder="HH"
                button-class="min-w-[5rem]"
              />
              <span class="text-text font-semibold">:</span>
              <AppListbox
                v-model="schedule.schedule_minute"
                @update:model-value="saveSchedule"
                :options="[
                  { value: 0, label: '00' },
                  { value: 15, label: '15' },
                  { value: 30, label: '30' },
                  { value: 45, label: '45' },
                ]"
                placeholder="MM"
                button-class="min-w-[5rem]"
              />
            </div>
          </div>
          <!-- Retention (per type) -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Retention Policy</label>
            <div class="space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary">Database</span>
                <Menu as="div" class="relative">
                  <MenuButton class="inline-flex items-center gap-x-1.5 rounded-lg bg-surface px-3 py-1.5 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover transition-colors">
                    {{ schedule.retention_db }} days
                    <ChevronDownIcon class="h-3.5 w-3.5 text-text-tertiary" />
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute right-0 z-10 mt-1 w-28 rounded-lg bg-surface border border-border shadow-lg">
                      <div class="py-1">
                        <MenuItem v-for="d in retentionOptions" :key="d" v-slot="{ active }">
                          <button @click="schedule.retention_db = String(d); saveSchedule()" :class="[active ? 'bg-surface-hover' : '', 'px-3 py-2 text-xs w-full text-left text-text']">{{ d }} days</button>
                        </MenuItem>
                      </div>
                    </MenuItems>
                  </transition>
                </Menu>
              </div>
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary">Gateway Config</span>
                <Menu as="div" class="relative">
                  <MenuButton class="inline-flex items-center gap-x-1.5 rounded-lg bg-surface px-3 py-1.5 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover transition-colors">
                    {{ schedule.retention_gateway }} days
                    <ChevronDownIcon class="h-3.5 w-3.5 text-text-tertiary" />
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute right-0 z-10 mt-1 w-28 rounded-lg bg-surface border border-border shadow-lg">
                      <div class="py-1">
                        <MenuItem v-for="d in retentionOptions" :key="d" v-slot="{ active }">
                          <button @click="schedule.retention_gateway = String(d); saveSchedule()" :class="[active ? 'bg-surface-hover' : '', 'px-3 py-2 text-xs w-full text-left text-text']">{{ d }} days</button>
                        </MenuItem>
                      </div>
                    </MenuItems>
                  </transition>
                </Menu>
              </div>
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary">Agent Config</span>
                <Menu as="div" class="relative">
                  <MenuButton class="inline-flex items-center gap-x-1.5 rounded-lg bg-surface px-3 py-1.5 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover transition-colors">
                    {{ schedule.retention_agents }} days
                    <ChevronDownIcon class="h-3.5 w-3.5 text-text-tertiary" />
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute right-0 z-10 mt-1 w-28 rounded-lg bg-surface border border-border shadow-lg">
                      <div class="py-1">
                        <MenuItem v-for="d in retentionOptions" :key="d" v-slot="{ active }">
                          <button @click="schedule.retention_agents = String(d); saveSchedule()" :class="[active ? 'bg-surface-hover' : '', 'px-3 py-2 text-xs w-full text-left text-text']">{{ d }} days</button>
                        </MenuItem>
                      </div>
                    </MenuItems>
                  </transition>
                </Menu>
              </div>
            </div>
          </div>
          <!-- Last Run -->
          <div>
            <label class="block text-sm font-medium text-text mb-1">Last backup</label>
            <p class="text-sm text-text-secondary py-2">
              <span v-if="schedule.last_run" :class="schedule.last_status === 'success' ? 'text-success-600' : 'text-warning-600'">
                {{ schedule.last_status === 'success' ? 'OK' : schedule.last_status }} -- {{ formatBackupTime(schedule.last_run) }}
              </span>
              <span v-else class="text-text-tertiary">Never</span>
            </p>
          </div>
        </div>
        <!-- Include Toggles -->
        <div class="flex flex-wrap gap-4">
          <label class="flex items-center gap-2 cursor-pointer">
            <input type="checkbox" v-model="schedule.include_db" @change="saveSchedule"
              class="rounded border-border text-primary-600 focus:ring-primary-500" />
            <span class="text-sm text-text">Database</span>
          </label>
          <label class="flex items-center gap-2 cursor-pointer">
            <input type="checkbox" v-model="schedule.include_gateway" @change="saveSchedule"
              class="rounded border-border text-primary-600 focus:ring-primary-500" />
            <span class="text-sm text-text">Gateway Config</span>
          </label>
          <label class="flex items-center gap-2 cursor-pointer">
            <input type="checkbox" v-model="schedule.include_agents" @change="saveSchedule"
              class="rounded border-border text-primary-600 focus:ring-primary-500" />
            <span class="text-sm text-text">Agent Configs</span>
          </label>
        </div>
        <!-- Actions -->
        <div class="flex gap-3">
          <button @click="saveSchedule" :disabled="savingSchedule"
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50">
            {{ savingSchedule ? 'Saving...' : 'Save Settings' }}
          </button>
          <button @click="runBackupNow" :disabled="runningNow"
            class="px-4 py-2 text-sm font-medium text-text border border-border rounded-lg hover:bg-surface-hover disabled:opacity-50">
            {{ runningNow ? 'Running...' : 'Run Backup Now' }}
          </button>
          <button @click="runRetentionNow" :disabled="cleaningUp"
            class="px-4 py-2 text-sm font-medium text-text border border-border rounded-lg hover:bg-surface-hover disabled:opacity-50">
            {{ cleaningUp ? 'Cleaning...' : 'Run Retention Cleanup' }}
          </button>
        </div>
        <p v-if="schedule.last_error" class="text-xs text-warning-600">{{ schedule.last_error }}</p>
      </div>
    </div>

    <!-- ===== REMOTE BACKUP STORAGE ===== -->
    <div class="card mb-8">
      <div class="px-6 py-5 border-b border-border">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-success-600 rounded-lg flex items-center justify-center">
              <CloudArrowUpIcon class="w-5 h-5 text-white" />
            </div>
            <div>
              <h2 class="text-lg font-semibold text-text">Remote Backup Storage</h2>
              <p class="text-sm text-text-secondary">Mount SMB, NFS, or SFTP shares for off-site backups</p>
            </div>
          </div>
          <button @click="mount.enabled = !mount.enabled; saveMount()" type="button"
            :class="[mount.enabled ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
            <span :class="[mount.enabled ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
          </button>
        </div>
      </div>
      <div v-if="mount.enabled" class="p-6 space-y-4">
        <!-- Row 1: Protocol, Server, Share -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <!-- Protocol dropdown (HeadlessUI Menu) -->
          <div>
            <label class="block text-sm font-medium text-text-secondary mb-1">Protocol</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex w-full justify-between items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ mountTypeLabel }}
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-full origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="t in mountTypes" :key="t.value" v-slot="{ active }">
                      <button @click="mount.type = t.value"
                        :class="[active ? 'bg-surface-hover' : '', mount.type === t.value ? 'text-primary-600 font-medium' : 'text-text', 'flex items-center px-3 py-2 text-sm w-full text-left']">
                        {{ t.label }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
          </div>
          <!-- Server -->
          <div>
            <label class="block text-sm font-medium text-text-secondary mb-1">Server</label>
            <input v-model="mount.server" type="text" placeholder="192.168.1.100 or nas.local"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 placeholder:text-text-tertiary" />
          </div>
          <!-- Share / Path -->
          <div>
            <label class="block text-sm font-medium text-text-secondary mb-1">{{ mount.type === 'nfs' ? 'Export Path' : 'Share Name' }}</label>
            <input v-model="mount.share" type="text" :placeholder="mount.type === 'nfs' ? '/volume1/backups' : 'backups'"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 placeholder:text-text-tertiary" />
          </div>
        </div>

        <!-- Row 2: Credentials (SMB or SFTP only) -->
        <div v-if="mount.type === 'smb' || mount.type === 'sftp'" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-text-secondary mb-1">Username</label>
            <input v-model="mount.username" type="text" placeholder="backup-user"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 placeholder:text-text-tertiary" />
          </div>
          <div v-if="mount.type === 'smb'">
            <label class="block text-sm font-medium text-text-secondary mb-1">Password</label>
            <div class="relative">
              <input v-model="mount.password" :type="showMountPassword ? 'text' : 'password'"
                :placeholder="mount.has_password ? '(encrypted, enter new to change)' : 'Enter password'"
                class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 placeholder:text-text-tertiary pr-10" />
              <button @click="showMountPassword = !showMountPassword" type="button"
                class="absolute inset-y-0 right-0 px-3 flex items-center text-text-tertiary hover:text-text">
                <span class="text-xs">{{ showMountPassword ? 'Hide' : 'Show' }}</span>
              </button>
            </div>
          </div>
          <div v-if="mount.type === 'sftp'" class="sm:col-span-2">
            <label class="block text-sm font-medium text-text-secondary mb-1">SSH Private Key</label>
            <textarea v-model="mount.ssh_key" rows="4"
              :placeholder="mount.has_ssh_key ? '(encrypted, paste new to change)' : 'Paste SSH private key (PEM format)'"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text font-mono ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 placeholder:text-text-tertiary" />
          </div>
        </div>

        <!-- Row 3: Mount point + Options -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-text-secondary mb-1">Local Mount Point</label>
            <input v-model="mount.mount_point" type="text" placeholder="/mnt/privycs-backup"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 placeholder:text-text-tertiary" />
          </div>
          <div>
            <label class="block text-sm font-medium text-text-secondary mb-1">Mount Options <span class="text-text-tertiary font-normal">(optional)</span></label>
            <input v-model="mount.options" type="text" placeholder="vers=3.0,sec=ntlmssp"
              class="w-full rounded-md bg-surface px-3 py-2 text-sm text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 placeholder:text-text-tertiary" />
          </div>
        </div>

        <!-- Status indicator -->
        <div v-if="mount.status || mount.mounted" class="flex items-center gap-2 px-3 py-2 rounded-md"
          :class="mount.mounted ? 'bg-success-50 dark:bg-success-900/20' : mount.status === 'error' ? 'bg-error-50 dark:bg-error-900/20' : 'bg-surface-secondary'">
          <span class="h-2.5 w-2.5 rounded-full flex-shrink-0"
            :class="mount.mounted ? 'bg-success-500' : mount.status === 'error' ? 'bg-error-500' : 'bg-text-tertiary'" />
          <span class="text-sm" :class="mount.mounted ? 'text-success-700 dark:text-success-300' : mount.status === 'error' ? 'text-error-700 dark:text-error-300' : 'text-text-secondary'">
            <template v-if="mount.mounted">
              Mounted at {{ mount.mount_point }}
              <span v-if="mount.free_space" class="ml-1 text-text-tertiary">({{ mount.free_space }} free)</span>
            </template>
            <template v-else-if="mount.status === 'error'">
              Error: {{ mount.last_error }}
            </template>
            <template v-else>
              Not mounted
            </template>
          </span>
        </div>

        <!-- Backup destination setting -->
        <div v-if="mount.mounted" class="flex items-center justify-between px-3 py-2.5 rounded-md bg-surface-secondary border border-border">
          <div>
            <p class="text-sm font-medium text-text">New backups destination</p>
            <p class="text-xs text-text-tertiary">Where new scheduled DB and gateway backups are stored</p>
          </div>
          <Menu as="div" class="relative">
            <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-1.5 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
              {{ backupDestination === 'remote' ? 'Remote' : 'Local' }}
              <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-1 w-44 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="setBackupDestination('remote')"
                      :class="[active ? 'bg-surface-hover' : '', backupDestination === 'remote' ? 'text-primary-600 font-medium' : 'text-text', 'flex items-center px-3 py-2 text-sm w-full text-left']">
                      Remote ({{ mount.mount_point }})
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="setBackupDestination('local')"
                      :class="[active ? 'bg-surface-hover' : '', backupDestination === 'local' ? 'text-primary-600 font-medium' : 'text-text', 'flex items-center px-3 py-2 text-sm w-full text-left']">
                      Local (/var/backups/privycs)
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>

        <!-- Action buttons -->
        <div class="flex flex-wrap gap-3">
          <button @click="saveMount" :disabled="savingMount"
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50">
            {{ savingMount ? 'Saving...' : 'Save Settings' }}
          </button>
          <button @click="testMount" :disabled="testingMount || !mount.server"
            class="px-4 py-2 text-sm font-medium text-text border border-border rounded-lg hover:bg-surface-hover disabled:opacity-50">
            {{ testingMount ? 'Testing...' : 'Test Connection' }}
          </button>
          <button v-if="!mount.mounted" @click="doMount" :disabled="mountingStorage || !mount.server"
            class="px-4 py-2 text-sm font-medium text-success-700 dark:text-success-300 border border-success-300 dark:border-success-700 rounded-lg hover:bg-success-50 dark:hover:bg-success-900/20 disabled:opacity-50">
            {{ mountingStorage ? 'Mounting...' : 'Mount' }}
          </button>
          <button v-else @click="doUnmount" :disabled="mountingStorage"
            class="px-4 py-2 text-sm font-medium text-error-700 dark:text-error-300 border border-error-300 dark:border-error-700 rounded-lg hover:bg-error-50 dark:hover:bg-error-900/20 disabled:opacity-50">
            {{ mountingStorage ? 'Unmounting...' : 'Unmount' }}
          </button>
          <button v-if="mount.mounted" @click="migrateBackups('copy')" :disabled="migratingBackups"
            class="px-4 py-2 text-sm font-medium text-text border border-border rounded-lg hover:bg-surface-hover disabled:opacity-50">
            {{ migratingBackups ? 'Copying...' : 'Copy to Remote' }}
          </button>
          <button v-if="mount.mounted" @click="migrateBackups('move')" :disabled="migratingBackups"
            class="px-4 py-2 text-sm font-medium text-warning-700 dark:text-warning-300 border border-warning-300 dark:border-warning-700 rounded-lg hover:bg-warning-50 dark:hover:bg-warning-900/20 disabled:opacity-50">
            {{ migratingBackups ? 'Moving...' : 'Move to Remote' }}
          </button>
        </div>

        <!-- Test/mount result message -->
        <p v-if="mountMessage" class="text-sm" :class="mountMessageSuccess ? 'text-success-600 dark:text-success-400' : 'text-error-600 dark:text-error-400'">
          {{ mountMessage }}
        </p>
      </div>
    </div>

    <!-- ===== DATABASE BACKUPS SECTION ===== -->
    <div class="flex items-center justify-between mb-6">
      <div>
        <h3 class="text-lg font-semibold text-text">Database Backups</h3>
        <p class="text-sm text-text-secondary mt-1">
          Create, download, and restore database backups
          <span v-if="backupLocation" class="ml-2 text-text-tertiary">
            ({{ backupLocation }})
          </span>
        </p>
      </div>
      <div class="flex items-center space-x-3">
        <button
          @click="refreshBackups"
          :disabled="loading"
          class="inline-flex items-center px-3 py-1.5 bg-surface border border-border rounded-lg text-xs font-medium text-text-secondary hover:bg-surface-tertiary transition-colors disabled:opacity-50"
        >
          <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', loading && 'animate-spin']" />
          Refresh
        </button>
        <button
          @click="createBackup"
          :disabled="creatingBackup"
          class="inline-flex items-center px-4 py-1.5 bg-primary-600 border border-primary-600 rounded-lg text-xs font-medium text-white hover:bg-primary-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <PlusIcon v-if="!creatingBackup" class="h-3.5 w-3.5 mr-1.5" />
          <div v-else class="h-3.5 w-3.5 mr-1.5 animate-spin rounded-full border-2 border-white border-t-transparent" />
          {{ creatingBackup ? 'Creating...' : 'Create Backup' }}
        </button>
      </div>
    </div>

    <!-- Running Operation Banner -->
    <div
      v-if="runningOperation"
      class="mb-6 p-4 rounded-lg border"
      :class="runningOperation.status === 'running'
        ? 'bg-info-50 dark:bg-info-900/20 border-info-200 dark:border-info-800'
        : runningOperation.status === 'completed'
          ? 'bg-success-50 dark:bg-success-900/20 border-success-200 dark:border-success-800'
          : 'bg-error-50 dark:bg-error-900/20 border-error-200 dark:border-error-800'"
    >
      <div class="flex items-center space-x-3">
        <div v-if="runningOperation.status === 'running'" class="h-5 w-5 animate-spin rounded-full border-2 border-info-600 border-t-transparent" />
        <CheckCircleIcon v-else-if="runningOperation.status === 'completed'" class="h-5 w-5 text-success-600" />
        <ExclamationCircleIcon v-else class="h-5 w-5 text-error-600" />
        <div class="flex-1">
          <p class="text-sm font-medium" :class="runningOperation.status === 'running' ? 'text-info-800 dark:text-info-200' : runningOperation.status === 'completed' ? 'text-success-800 dark:text-success-200' : 'text-error-800 dark:text-error-200'">
            {{ getOperationLabel(runningOperation.operation) }}
            <span v-if="runningOperation.status === 'running'">...</span>
          </p>
          <p v-if="runningOperation.message" class="text-xs text-text-secondary mt-0.5">{{ runningOperation.message }}</p>
          <p v-if="runningOperation.error" class="text-xs text-error-600 mt-0.5">{{ runningOperation.error }}</p>
        </div>
        <button
          v-if="runningOperation.status !== 'running'"
          @click="dismissOperation"
          class="text-text-tertiary hover:text-text-secondary transition-colors"
        >
          <XMarkIcon class="h-4 w-4" />
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading && !backups.length" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="!backups.length" class="text-center py-12 bg-surface rounded-lg border border-border">
      <ArchiveBoxIcon class="h-12 w-12 mx-auto text-text-tertiary mb-3" />
      <p class="text-sm text-text-secondary">No database backups found</p>
      <p class="text-xs text-text-tertiary mt-1">Create your first backup to get started</p>
    </div>

    <!-- DB Backups Table Card -->
    <div v-else class="bg-surface rounded-xl shadow-sm border border-border">
      <div class="px-6 py-4 border-b border-border flex items-center justify-between">
        <div>
          <h3 class="text-base font-semibold text-text">Backups</h3>
          <p class="text-xs text-text-secondary">{{ backups.length }} backup(s)</p>
        </div>
        <div v-if="backups.length > dbPerPage" class="flex items-center gap-2 text-sm text-text-secondary">
          <span>{{ (dbPage - 1) * dbPerPage + 1 }}-{{ Math.min(dbPage * dbPerPage, sortedDbBackups.length) }} of {{ sortedDbBackups.length }}</span>
          <button @click="dbPage--" :disabled="dbPage <= 1" class="p-1 rounded hover:bg-surface-hover disabled:opacity-30"><ChevronLeftIcon class="h-4 w-4" /></button>
          <button @click="dbPage++" :disabled="dbPage >= dbTotalPages" class="p-1 rounded hover:bg-surface-hover disabled:opacity-30"><ChevronRightIcon class="h-4 w-4" /></button>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="toggleSort('db', 'name')" class="group inline-flex items-center">
                  Name
                  <span class="ml-1.5 text-text-tertiary"><ChevronDownIcon v-if="dbSort.col === 'name' && dbSort.dir === 'desc'" class="h-4 w-4" /><ChevronUpIcon v-else-if="dbSort.col === 'name' && dbSort.dir === 'asc'" class="h-4 w-4" /><ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" /></span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="toggleSort('db', 'size')" class="group inline-flex items-center">
                  Size
                  <span class="ml-1.5 text-text-tertiary"><ChevronDownIcon v-if="dbSort.col === 'size' && dbSort.dir === 'desc'" class="h-4 w-4" /><ChevronUpIcon v-else-if="dbSort.col === 'size' && dbSort.dir === 'asc'" class="h-4 w-4" /><ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" /></span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Storage</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="toggleSort('db', 'created_at')" class="group inline-flex items-center">
                  Created
                  <span class="ml-1.5 text-text-tertiary"><ChevronDownIcon v-if="dbSort.col === 'created_at' && dbSort.dir === 'desc'" class="h-4 w-4" /><ChevronUpIcon v-else-if="dbSort.col === 'created_at' && dbSort.dir === 'asc'" class="h-4 w-4" /><ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" /></span>
                </button>
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="backup in paginatedDbBackups" :key="backup.name" class="hover:bg-surface-hover transition-colors">
              <td class="px-6 py-4">
                <div class="flex items-center space-x-2">
                  <DocumentIcon class="h-4 w-4 text-text-tertiary flex-shrink-0" />
                  <span class="text-sm font-medium text-text truncate max-w-xs" :title="backup.name">{{ backup.name }}</span>
                </div>
              </td>
              <td class="px-6 py-4 text-sm text-text-secondary whitespace-nowrap">{{ backup.size_human }}</td>
              <td class="px-6 py-4">
                <span v-if="backup.location" class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                  :class="backup.location === 'remote' ? 'bg-success-50 dark:bg-success-900/20 text-success-700 dark:text-success-300 border border-success-200 dark:border-success-800' : 'bg-surface-secondary text-text-secondary border border-border'">
                  {{ backup.location === 'remote' ? 'Remote' : 'Local' }}
                </span>
              </td>
              <td class="px-6 py-4 text-sm text-text-secondary whitespace-nowrap">{{ formatDate(backup.created_at) }}</td>
              <td class="px-6 py-4 text-right">
                <div class="flex items-center justify-end space-x-1">
                  <button @click="downloadBackup(backup.name)" :disabled="downloadingFiles[backup.name]" title="Download"
                    class="p-1.5 rounded-md text-text-secondary hover:text-text hover:bg-surface-hover transition-colors disabled:opacity-50">
                    <div v-if="downloadingFiles[backup.name]" class="h-4 w-4 animate-spin rounded-full border-2 border-primary-600 border-t-transparent" />
                    <ArrowDownTrayIcon v-else class="h-4 w-4" />
                  </button>
                  <button @click="confirmRestore(backup.name)" title="Restore database from this backup"
                    class="p-1.5 rounded-md text-warning-600 hover:text-warning-700 hover:bg-warning-50 dark:hover:bg-warning-900/20 transition-colors">
                    <ArrowUturnLeftIcon class="h-4 w-4" />
                  </button>
                  <button @click="confirmDelete(backup.name)" title="Delete this backup"
                    class="p-1.5 rounded-md text-error-500 hover:text-error-700 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors">
                    <TrashIcon class="h-4 w-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="px-6 py-4 border-t border-border">
          <div class="flex items-center justify-between">
            <span class="text-sm text-text-secondary">
              Showing {{ (dbPage - 1) * dbPerPage + 1 }} to {{ Math.min(dbPage * dbPerPage, sortedDbBackups.length) }} of {{ sortedDbBackups.length }} item(s)
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Restore File Upload -->
    <div class="mt-6 p-4 bg-surface rounded-lg border border-dashed border-border">
      <div class="flex items-center justify-between">
        <div>
          <h4 class="text-sm font-medium text-text">Restore from file</h4>
          <p class="text-xs text-text-tertiary mt-0.5">Upload a .sql or .sql.gz backup file to restore</p>
        </div>
        <label class="inline-flex items-center px-3 py-1.5 bg-surface border border-border rounded-lg text-xs font-medium text-text-secondary hover:bg-surface-tertiary transition-colors cursor-pointer">
          <ArrowUpTrayIcon class="h-3.5 w-3.5 mr-1.5" />
          Upload & Restore
          <input type="file" accept=".sql,.sql.gz" class="hidden" @change="handleFileUpload" />
        </label>
      </div>
    </div>

    <!-- ===== GATEWAY CONFIG BACKUPS SECTION ===== -->
    <div class="mt-10 pt-8 border-t border-border">
      <div class="flex items-center justify-between mb-6">
        <div>
          <h3 class="text-lg font-semibold text-text">Gateway Config Backups</h3>
          <p class="text-sm text-text-secondary mt-1">
            Back up NGINX, SSL certificates, PKI keys, DNS, firewall, and security configs
          </p>
        </div>
        <div class="flex items-center space-x-3">
          <button
            @click="refreshGatewayBackups"
            :disabled="gatewayLoading"
            class="inline-flex items-center px-3 py-1.5 bg-surface border border-border rounded-lg text-xs font-medium text-text-secondary hover:bg-surface-tertiary transition-colors disabled:opacity-50"
          >
            <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', gatewayLoading && 'animate-spin']" />
            Refresh
          </button>
          <button
            @click="createGatewayBackup"
            :disabled="creatingGatewayBackup"
            class="inline-flex items-center px-4 py-1.5 bg-secondary-600 border border-secondary-600 rounded-lg text-xs font-medium text-white hover:bg-secondary-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <ShieldCheckIcon v-if="!creatingGatewayBackup" class="h-3.5 w-3.5 mr-1.5" />
            <div v-else class="h-3.5 w-3.5 mr-1.5 animate-spin rounded-full border-2 border-white border-t-transparent" />
            {{ creatingGatewayBackup ? 'Creating...' : 'Create Gateway Backup' }}
          </button>
        </div>
      </div>

      <!-- Gateway Running Operation Banner -->
      <div
        v-if="gatewayRunningOperation"
        class="mb-6 p-4 rounded-lg border"
        :class="gatewayRunningOperation.status === 'running'
          ? 'bg-info-50 dark:bg-info-900/20 border-info-200 dark:border-info-800'
          : gatewayRunningOperation.status === 'completed'
            ? 'bg-success-50 dark:bg-success-900/20 border-success-200 dark:border-success-800'
            : 'bg-error-50 dark:bg-error-900/20 border-error-200 dark:border-error-800'"
      >
        <div class="flex items-center space-x-3">
          <div v-if="gatewayRunningOperation.status === 'running'" class="h-5 w-5 animate-spin rounded-full border-2 border-info-600 border-t-transparent" />
          <CheckCircleIcon v-else-if="gatewayRunningOperation.status === 'completed'" class="h-5 w-5 text-success-600" />
          <ExclamationCircleIcon v-else class="h-5 w-5 text-error-600" />
          <div class="flex-1">
            <p class="text-sm font-medium" :class="gatewayRunningOperation.status === 'running' ? 'text-info-800 dark:text-info-200' : gatewayRunningOperation.status === 'completed' ? 'text-success-800 dark:text-success-200' : 'text-error-800 dark:text-error-200'">
              {{ getOperationLabel(gatewayRunningOperation.operation) }}
              <span v-if="gatewayRunningOperation.status === 'running'">...</span>
            </p>
            <p v-if="gatewayRunningOperation.message" class="text-xs text-text-secondary mt-0.5">{{ gatewayRunningOperation.message }}</p>
            <p v-if="gatewayRunningOperation.error" class="text-xs text-error-600 mt-0.5">{{ gatewayRunningOperation.error }}</p>
          </div>
          <button
            v-if="gatewayRunningOperation.status !== 'running'"
            @click="dismissGatewayOperation"
            class="text-text-tertiary hover:text-text-secondary transition-colors"
          >
            <XMarkIcon class="h-4 w-4" />
          </button>
        </div>
      </div>

      <!-- Gateway Backup Info Banner -->
      <div class="mb-6 p-3 bg-secondary-50 dark:bg-secondary-900/10 rounded-lg border border-secondary-200 dark:border-secondary-800">
        <p class="text-xs text-secondary-700 dark:text-secondary-300">
          Gateway backups include: NGINX configs, Let's Encrypt SSL certs, JWT keys, signing certificates, Web PKI, DKIM key, CoreDNS, dnsmasq, iptables, CrowdSec, Suricata, PostgreSQL config, and systemd services.
        </p>
      </div>

      <!-- Gateway Loading State -->
      <div v-if="gatewayLoading && !gatewayBackups.length" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-secondary-600"></div>
      </div>

      <!-- Gateway Empty State -->
      <div v-else-if="!gatewayBackups.length" class="text-center py-12 bg-surface rounded-lg border border-border">
        <ShieldCheckIcon class="h-12 w-12 mx-auto text-text-tertiary mb-3" />
        <p class="text-sm text-text-secondary">No gateway config backups found</p>
        <p class="text-xs text-text-tertiary mt-1">Create your first gateway backup to protect server configurations</p>
      </div>

      <!-- Gateway Backups Table Card -->
      <div v-else class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="px-6 py-4 border-b border-border flex items-center justify-between">
          <div>
            <h3 class="text-base font-semibold text-text">Backups</h3>
            <p class="text-xs text-text-secondary">{{ gatewayBackups.length }} backup(s)</p>
          </div>
          <div v-if="gatewayBackups.length > gwPerPage" class="flex items-center gap-2 text-sm text-text-secondary">
            <span>{{ (gwPage - 1) * gwPerPage + 1 }}-{{ Math.min(gwPage * gwPerPage, sortedGwBackups.length) }} of {{ sortedGwBackups.length }}</span>
            <button @click="gwPage--" :disabled="gwPage <= 1" class="p-1 rounded hover:bg-surface-hover disabled:opacity-30"><ChevronLeftIcon class="h-4 w-4" /></button>
            <button @click="gwPage++" :disabled="gwPage >= gwTotalPages" class="p-1 rounded hover:bg-surface-hover disabled:opacity-30"><ChevronRightIcon class="h-4 w-4" /></button>
          </div>
        </div>
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('gw', 'name')" class="group inline-flex items-center">
                    Name
                    <span class="ml-1.5 text-text-tertiary"><ChevronDownIcon v-if="gwSort.col === 'name' && gwSort.dir === 'desc'" class="h-4 w-4" /><ChevronUpIcon v-else-if="gwSort.col === 'name' && gwSort.dir === 'asc'" class="h-4 w-4" /><ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" /></span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('gw', 'size')" class="group inline-flex items-center">
                    Size
                    <span class="ml-1.5 text-text-tertiary"><ChevronDownIcon v-if="gwSort.col === 'size' && gwSort.dir === 'desc'" class="h-4 w-4" /><ChevronUpIcon v-else-if="gwSort.col === 'size' && gwSort.dir === 'asc'" class="h-4 w-4" /><ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" /></span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Storage</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('gw', 'created_at')" class="group inline-flex items-center">
                    Created
                    <span class="ml-1.5 text-text-tertiary"><ChevronDownIcon v-if="gwSort.col === 'created_at' && gwSort.dir === 'desc'" class="h-4 w-4" /><ChevronUpIcon v-else-if="gwSort.col === 'created_at' && gwSort.dir === 'asc'" class="h-4 w-4" /><ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" /></span>
                  </button>
                </th>
                <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-for="backup in paginatedGwBackups" :key="backup.name" class="hover:bg-surface-hover transition-colors">
                <td class="px-6 py-4">
                  <div class="flex items-center space-x-2">
                    <ShieldCheckIcon class="h-4 w-4 text-secondary-500 flex-shrink-0" />
                    <span class="text-sm font-medium text-text truncate max-w-xs" :title="backup.name">{{ backup.name }}</span>
                  </div>
                </td>
                <td class="px-6 py-4 text-sm text-text-secondary whitespace-nowrap">{{ backup.size_human }}</td>
                <td class="px-6 py-4">
                  <span v-if="backup.location" class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                    :class="backup.location === 'remote' ? 'bg-success-50 dark:bg-success-900/20 text-success-700 dark:text-success-300 border border-success-200 dark:border-success-800' : 'bg-surface-secondary text-text-secondary border border-border'">
                    {{ backup.location === 'remote' ? 'Remote' : 'Local' }}
                  </span>
                </td>
                <td class="px-6 py-4 text-sm text-text-secondary whitespace-nowrap">{{ formatDate(backup.created_at) }}</td>
                <td class="px-6 py-4 text-right">
                  <div class="flex items-center justify-end space-x-1">
                    <button @click="downloadGatewayBackup(backup.name)" :disabled="downloadingFiles[backup.name]" title="Download"
                      class="p-1.5 rounded-md text-text-secondary hover:text-text hover:bg-surface-hover transition-colors disabled:opacity-50">
                      <div v-if="downloadingFiles[backup.name]" class="h-4 w-4 animate-spin rounded-full border-2 border-secondary-600 border-t-transparent" />
                      <ArrowDownTrayIcon v-else class="h-4 w-4" />
                    </button>
                    <button @click="confirmGatewayDelete(backup.name)" title="Delete this backup"
                      class="p-1.5 rounded-md text-error-500 hover:text-error-700 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors">
                      <TrashIcon class="h-4 w-4" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="px-6 py-4 border-t border-border">
            <div class="flex items-center justify-between">
              <span class="text-sm text-text-secondary">
                Showing {{ (gwPage - 1) * gwPerPage + 1 }} to {{ Math.min(gwPage * gwPerPage, sortedGwBackups.length) }} of {{ sortedGwBackups.length }} item(s)
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- ===== AGENT CONFIG BACKUPS SECTION ===== -->
    <div class="mt-10 pt-8 border-t border-border">
      <div class="flex items-center justify-between mb-6">
        <div>
          <h3 class="text-lg font-semibold text-text">Agent Config Backups</h3>
          <p class="text-sm text-text-secondary mt-1">
            Back up VPN and system configuration files from the agent server
          </p>
        </div>
        <div class="flex items-center space-x-3">
          <button
            @click="refreshAgentBackups"
            :disabled="agentLoading"
            class="inline-flex items-center px-3 py-1.5 bg-surface border border-border rounded-lg text-xs font-medium text-text-secondary hover:bg-surface-tertiary transition-colors disabled:opacity-50"
          >
            <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', agentLoading && 'animate-spin']" />
            Refresh
          </button>
          <button
            @click="createAgentBackup"
            :disabled="creatingAgentBackup"
            class="inline-flex items-center px-4 py-1.5 bg-success-600 border border-success-600 rounded-lg text-xs font-medium text-white hover:bg-success-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <ServerStackIcon v-if="!creatingAgentBackup" class="h-3.5 w-3.5 mr-1.5" />
            <div v-else class="h-3.5 w-3.5 mr-1.5 animate-spin rounded-full border-2 border-white border-t-transparent" />
            {{ creatingAgentBackup ? 'Creating...' : 'Create Agent Backup' }}
          </button>
        </div>
      </div>

      <!-- Agent Running Operation Banner -->
      <div
        v-if="agentRunningOperation"
        class="mb-6 p-4 rounded-lg border"
        :class="agentRunningOperation.status === 'running'
          ? 'bg-info-50 dark:bg-info-900/20 border-info-200 dark:border-info-800'
          : agentRunningOperation.status === 'completed'
            ? 'bg-success-50 dark:bg-success-900/20 border-success-200 dark:border-success-800'
            : 'bg-error-50 dark:bg-error-900/20 border-error-200 dark:border-error-800'"
      >
        <div class="flex items-center space-x-3">
          <div v-if="agentRunningOperation.status === 'running'" class="h-5 w-5 animate-spin rounded-full border-2 border-info-600 border-t-transparent" />
          <CheckCircleIcon v-else-if="agentRunningOperation.status === 'completed'" class="h-5 w-5 text-success-600" />
          <ExclamationCircleIcon v-else class="h-5 w-5 text-error-600" />
          <div class="flex-1">
            <p class="text-sm font-medium" :class="agentRunningOperation.status === 'running' ? 'text-info-800 dark:text-info-200' : agentRunningOperation.status === 'completed' ? 'text-success-800 dark:text-success-200' : 'text-error-800 dark:text-error-200'">
              {{ getOperationLabel(agentRunningOperation.operation) }}
              <span v-if="agentRunningOperation.status === 'running'">...</span>
            </p>
            <p v-if="agentRunningOperation.message" class="text-xs text-text-secondary mt-0.5">{{ agentRunningOperation.message }}</p>
            <p v-if="agentRunningOperation.error" class="text-xs text-error-600 mt-0.5">{{ agentRunningOperation.error }}</p>
          </div>
          <button
            v-if="agentRunningOperation.status !== 'running'"
            @click="dismissAgentOperation"
            class="text-text-tertiary hover:text-text-secondary transition-colors"
          >
            <XMarkIcon class="h-4 w-4" />
          </button>
        </div>
      </div>

      <!-- Agent Backup Info Banner -->
      <div class="mb-6 p-3 bg-info-50 dark:bg-info-900/10 rounded-lg border border-info-200 dark:border-info-800">
        <p class="text-xs text-info-700 dark:text-info-300">
          Agent backups include: WireGuard, IPSec/StrongSwan, OpenVPN configs, iptables rules, sysctl settings, DNS configs, and runtime state.
        </p>
      </div>

      <!-- Agent Loading State -->
      <div v-if="agentLoading && !agentBackups.length" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-success-600"></div>
      </div>

      <!-- Agent Empty State -->
      <div v-else-if="!agentBackups.length" class="text-center py-12 bg-surface rounded-lg border border-border">
        <ServerStackIcon class="h-12 w-12 mx-auto text-text-tertiary mb-3" />
        <p class="text-sm text-text-secondary">No agent config backups found</p>
        <p class="text-xs text-text-tertiary mt-1">Create your first agent backup to protect VPN configurations</p>
      </div>

      <!-- Agent Backups Table Card -->
      <div v-else class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="px-6 py-4 border-b border-border flex items-center justify-between">
          <div>
            <h3 class="text-base font-semibold text-text">Backups</h3>
            <p class="text-xs text-text-secondary">{{ agentBackups.length }} backup(s)</p>
          </div>
          <div v-if="agentBackups.length > agPerPage" class="flex items-center gap-2 text-sm text-text-secondary">
            <span>{{ (agPage - 1) * agPerPage + 1 }}-{{ Math.min(agPage * agPerPage, sortedAgBackups.length) }} of {{ sortedAgBackups.length }}</span>
            <button @click="agPage--" :disabled="agPage <= 1" class="p-1 rounded hover:bg-surface-hover disabled:opacity-30"><ChevronLeftIcon class="h-4 w-4" /></button>
            <button @click="agPage++" :disabled="agPage >= agTotalPages" class="p-1 rounded hover:bg-surface-hover disabled:opacity-30"><ChevronRightIcon class="h-4 w-4" /></button>
          </div>
        </div>
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('ag', 'name')" class="group inline-flex items-center">
                    Name
                    <span class="ml-1.5 text-text-tertiary"><ChevronDownIcon v-if="agSort.col === 'name' && agSort.dir === 'desc'" class="h-4 w-4" /><ChevronUpIcon v-else-if="agSort.col === 'name' && agSort.dir === 'asc'" class="h-4 w-4" /><ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" /></span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('ag', 'agent_id')" class="group inline-flex items-center">
                    Agent
                    <span class="ml-1.5 text-text-tertiary"><ChevronDownIcon v-if="agSort.col === 'agent_id' && agSort.dir === 'desc'" class="h-4 w-4" /><ChevronUpIcon v-else-if="agSort.col === 'agent_id' && agSort.dir === 'asc'" class="h-4 w-4" /><ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" /></span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('ag', 'size')" class="group inline-flex items-center">
                    Size
                    <span class="ml-1.5 text-text-tertiary"><ChevronDownIcon v-if="agSort.col === 'size' && agSort.dir === 'desc'" class="h-4 w-4" /><ChevronUpIcon v-else-if="agSort.col === 'size' && agSort.dir === 'asc'" class="h-4 w-4" /><ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" /></span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Storage</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('ag', 'created_at')" class="group inline-flex items-center">
                    Created
                    <span class="ml-1.5 text-text-tertiary"><ChevronDownIcon v-if="agSort.col === 'created_at' && agSort.dir === 'desc'" class="h-4 w-4" /><ChevronUpIcon v-else-if="agSort.col === 'created_at' && agSort.dir === 'asc'" class="h-4 w-4" /><ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" /></span>
                  </button>
                </th>
                <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-for="backup in paginatedAgBackups" :key="backup.name" class="hover:bg-surface-hover transition-colors">
                <td class="px-6 py-4">
                  <div class="flex items-center space-x-2">
                    <ServerStackIcon class="h-4 w-4 text-success-500 flex-shrink-0" />
                    <span class="text-sm font-medium text-text truncate max-w-xs" :title="backup.name">{{ backup.name }}</span>
                  </div>
                </td>
                <td class="px-6 py-4">
                  <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-success-50 dark:bg-success-900/20 text-success-700 dark:text-success-300 border border-success-200 dark:border-success-800">
                    {{ backup.agent_id || 'unknown' }}
                  </span>
                </td>
                <td class="px-6 py-4 text-sm text-text-secondary whitespace-nowrap">{{ backup.size_human }}</td>
                <td class="px-6 py-4">
                  <div class="flex flex-col gap-1">
                    <span class="inline-flex items-center w-fit px-2 py-0.5 rounded-full text-xs font-medium bg-info-50 dark:bg-info-900/20 text-info-700 dark:text-info-300 border border-info-200 dark:border-info-800">
                      On Agent
                    </span>
                    <span v-if="remoteAgentBackups[backup.name]" class="inline-flex items-center w-fit px-2 py-0.5 rounded-full text-xs font-medium bg-success-50 dark:bg-success-900/20 text-success-700 dark:text-success-300 border border-success-200 dark:border-success-800">
                      Remote
                    </span>
                  </div>
                </td>
                <td class="px-6 py-4 text-sm text-text-secondary whitespace-nowrap">{{ formatDate(backup.created_at) }}</td>
                <td class="px-6 py-4 text-right">
                  <div class="flex items-center justify-end space-x-1">
                    <button @click="downloadAgentBackup(backup.name, backup.agent_id)" :disabled="downloadingFiles[backup.name]" title="Download from agent"
                      class="p-1.5 rounded-md text-text-secondary hover:text-text hover:bg-surface-hover transition-colors disabled:opacity-50">
                      <div v-if="downloadingFiles[backup.name]" class="h-4 w-4 animate-spin rounded-full border-2 border-success-600 border-t-transparent" />
                      <ArrowDownTrayIcon v-else class="h-4 w-4" />
                    </button>
                    <button @click="confirmAgentRestore(backup.name, backup.agent_id)" title="Restore config on agent"
                      class="p-1.5 rounded-md text-warning-600 hover:text-warning-700 hover:bg-warning-50 dark:hover:bg-warning-900/20 transition-colors">
                      <ArrowUturnLeftIcon class="h-4 w-4" />
                    </button>
                    <button @click="confirmAgentDelete(backup.name, backup.agent_id)" title="Delete from agent"
                      class="p-1.5 rounded-md text-error-500 hover:text-error-700 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors">
                      <TrashIcon class="h-4 w-4" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="px-6 py-4 border-t border-border">
            <div class="flex items-center justify-between">
              <span class="text-sm text-text-secondary">
                Showing {{ (agPage - 1) * agPerPage + 1 }} to {{ Math.min(agPage * agPerPage, sortedAgBackups.length) }} of {{ sortedAgBackups.length }} item(s)
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Confirmation Modal -->
    <div
      v-if="confirmModal.show"
      class="fixed inset-0 bg-overlay flex items-center justify-center z-50"
      @click.self="confirmModal.show = false"
    >
      <div class="bg-surface rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
        <h3 class="text-lg font-semibold text-text mb-2">{{ confirmModal.title }}</h3>
        <p class="text-sm text-text-secondary mb-6">{{ confirmModal.message }}</p>
        <div class="flex justify-end space-x-3">
          <button
            @click="confirmModal.show = false"
            class="px-4 py-2 bg-surface border border-border rounded-lg text-sm font-medium text-text-secondary hover:bg-surface-tertiary transition-colors"
          >
            Cancel
          </button>
          <button
            @click="confirmModal.action(); confirmModal.show = false"
            :class="confirmModal.destructive
              ? 'px-4 py-2 bg-error-600 border border-error-600 rounded-lg text-sm font-medium text-white hover:bg-error-700 transition-colors'
              : 'px-4 py-2 bg-warning-600 border border-warning-600 rounded-lg text-sm font-medium text-white hover:bg-warning-700 transition-colors'"
          >
            {{ confirmModal.confirmText }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api'
import {
  ArrowPathIcon,
  PlusIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  ArrowUturnLeftIcon,
  TrashIcon,
  ArchiveBoxIcon,
  DocumentIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  ServerStackIcon,
  ShieldCheckIcon,
  XMarkIcon,
  ClockIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronUpDownIcon,
  CloudArrowUpIcon,
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import AppListbox from '@/components/ui/AppListbox.vue'

const { showToast } = useToast()

// v0.9.0.16: hour options 0-23 for backup schedule.
const hourOptions = Array.from({ length: 24 }, (_, i) => ({
  value: i,
  label: String(i).padStart(2, '0'),
}))

// ===== AUTO-BACKUP SCHEDULE STATE =====
const retentionOptions = [1, 3, 7, 14, 30, 60, 90, 180, 365]

const schedule = reactive({
  enabled: false, schedule_hour: 3, schedule_minute: 0,
  retention_db: '30', retention_gateway: '30', retention_agents: '30',
  include_db: true, include_gateway: true, include_agents: true,
  last_run: null, last_status: null, last_error: null,
})
const runningNow = ref(false)
const cleaningUp = ref(false)
const savingSchedule = ref(false)

async function loadSchedule() {
  try {
    const data = await apiRequest('/api/v1/backup/schedule')
    if (data.config) {
      Object.assign(schedule, data.config)
      // Determine current backup destination
      backupDestination.value = (data.config.location && data.config.location !== '/var/backups/privycs') ? 'remote' : 'local'
    }
  } catch { /* ignore */ }
}

async function saveSchedule() {
  savingSchedule.value = true
  try {
    await apiRequest('/api/v1/backup/schedule', { method: 'PUT', data: schedule })
  } catch (e) { console.error('Failed to save schedule:', e) }
  finally { savingSchedule.value = false }
}

async function runBackupNow() {
  runningNow.value = true
  try {
    await apiRequest('/api/v1/backup/schedule/run-now', { method: 'POST' })
    // Poll for completion and auto-refresh
    const pollInterval = setInterval(async () => {
      await loadSchedule()
      if (schedule.last_status) {
        clearInterval(pollInterval)
        runningNow.value = false
        refreshBackups()
        refreshGatewayBackups()
        refreshAgentBackups()
      }
    }, 5000)
    // Timeout after 5 minutes
    setTimeout(() => { clearInterval(pollInterval); runningNow.value = false }, 300000)
  } catch { runningNow.value = false }
}

async function runRetentionNow() {
  cleaningUp.value = true
  try {
    await apiRequest('/api/v1/backup/schedule/retention-now', { method: 'POST' })
    setTimeout(() => {
      refreshBackups()
      refreshGatewayBackups()
      refreshAgentBackups()
      cleaningUp.value = false
    }, 3000)
  } catch { cleaningUp.value = false }
}

function formatBackupTime(t) {
  if (!t) return 'Never'
  const d = new Date(t)
  return d.toLocaleString()
}

// ===== TABLE SORT & PAGINATION =====
const dbSort = reactive({ col: 'created_at', dir: 'desc' })
const gwSort = reactive({ col: 'created_at', dir: 'desc' })
const agSort = reactive({ col: 'created_at', dir: 'desc' })
const dbPage = ref(1)
const gwPage = ref(1)
const agPage = ref(1)
const dbPerPage = 20
const gwPerPage = 20
const agPerPage = 20

function toggleSort(table, col) {
  const s = table === 'db' ? dbSort : table === 'gw' ? gwSort : agSort
  const page = table === 'db' ? dbPage : table === 'gw' ? gwPage : agPage
  if (s.col === col) {
    if (s.dir === 'asc') s.dir = 'desc'
    else if (s.dir === 'desc') { s.col = null; s.dir = null }
  } else {
    s.col = col; s.dir = 'asc'
  }
  page.value = 1
}

function sortItems(items, sort) {
  if (!sort.col) return [...items]
  return [...items].sort((a, b) => {
    let va = a[sort.col], vb = b[sort.col]
    if (sort.col === 'created_at') {
      va = new Date(va || 0).getTime(); vb = new Date(vb || 0).getTime()
    } else if (sort.col === 'size') {
      va = va || 0; vb = vb || 0
    } else {
      va = String(va || '').toLowerCase(); vb = String(vb || '').toLowerCase()
    }
    if (va < vb) return sort.dir === 'asc' ? -1 : 1
    if (va > vb) return sort.dir === 'asc' ? 1 : -1
    return 0
  })
}

const sortedDbBackups = computed(() => sortItems(backups.value, dbSort))
const sortedGwBackups = computed(() => sortItems(gatewayBackups.value, gwSort))
const sortedAgBackups = computed(() => sortItems(agentBackups.value, agSort))

const dbTotalPages = computed(() => Math.ceil(sortedDbBackups.value.length / dbPerPage))
const gwTotalPages = computed(() => Math.ceil(sortedGwBackups.value.length / gwPerPage))
const agTotalPages = computed(() => Math.ceil(sortedAgBackups.value.length / agPerPage))

const paginatedDbBackups = computed(() => sortedDbBackups.value.slice((dbPage.value - 1) * dbPerPage, dbPage.value * dbPerPage))
const paginatedGwBackups = computed(() => sortedGwBackups.value.slice((gwPage.value - 1) * gwPerPage, gwPage.value * gwPerPage))
const paginatedAgBackups = computed(() => sortedAgBackups.value.slice((agPage.value - 1) * agPerPage, agPage.value * agPerPage))

// ===== REMOTE MOUNT STATE =====
const mountTypes = [
  { value: 'smb', label: 'SMB/CIFS' },
  { value: 'nfs', label: 'NFS' },
  { value: 'sftp', label: 'SFTP (sshfs)' },
]

const mount = reactive({
  enabled: false, type: 'smb', server: '', share: '',
  username: '', password: '', ssh_key: '',
  mount_point: '/mnt/privycs-backup', options: '',
  status: null, last_error: null, free_space: null,
  has_password: false, has_ssh_key: false, mounted: false,
})

const savingMount = ref(false)
const testingMount = ref(false)
const mountingStorage = ref(false)
const migratingBackups = ref(false)
const remoteAgentBackups = reactive({})
const backupDestination = ref('remote') // 'local' or 'remote'
const showMountPassword = ref(false)
const mountMessage = ref('')
const mountMessageSuccess = ref(false)

const mountTypeLabel = computed(() =>
  mountTypes.find(t => t.value === mount.type)?.label || 'Select Protocol'
)

async function loadMount() {
  try {
    const data = await apiRequest('/api/v1/backup/mount')
    if (data.config) {
      mount.enabled = data.config.enabled || false
      mount.type = data.config.type || 'smb'
      mount.server = data.config.server || ''
      mount.share = data.config.share || ''
      mount.username = data.config.username || ''
      mount.options = data.config.options || ''
      mount.mount_point = data.config.mount_point || '/mnt/privycs-backup'
      mount.status = data.config.status || null
      mount.last_error = data.config.last_error || null
      mount.free_space = data.config.free_space || null
      mount.has_password = data.config.has_password || false
      mount.has_ssh_key = data.config.has_ssh_key || false
      mount.mounted = data.config.mounted || false
      // Don't overwrite password/ssh_key fields -- they come back masked
    }
  } catch { /* ignore */ }
}

async function saveMount() {
  savingMount.value = true
  mountMessage.value = ''
  try {
    const payload = {
      enabled: mount.enabled,
      type: mount.type,
      server: mount.server,
      share: mount.share,
      username: mount.username,
      options: mount.options,
      mount_point: mount.mount_point,
    }
    // Only send password/key if user entered a new one
    if (mount.password) payload.password = mount.password
    if (mount.ssh_key) payload.ssh_key = mount.ssh_key

    await apiRequest('/api/v1/backup/mount', { method: 'PUT', data: payload })
    mountMessage.value = 'Settings saved'
    mountMessageSuccess.value = true
    setTimeout(() => { mountMessage.value = '' }, 3000)
  } catch (e) {
    mountMessage.value = 'Failed to save: ' + (e.message || e)
    mountMessageSuccess.value = false
  } finally { savingMount.value = false }
}

async function testMount() {
  testingMount.value = true
  mountMessage.value = ''
  try {
    const data = await apiRequest('/api/v1/backup/mount/test', { method: 'POST' })
    mountMessage.value = data.message || (data.success ? 'Test passed' : 'Test failed')
    mountMessageSuccess.value = data.success
  } catch (e) {
    mountMessage.value = 'Test failed: ' + (e.message || e)
    mountMessageSuccess.value = false
  } finally { testingMount.value = false }
}

async function doMount() {
  mountingStorage.value = true
  mountMessage.value = ''
  try {
    const data = await apiRequest('/api/v1/backup/mount/mount', { method: 'POST' })
    mountMessage.value = data.message || (data.success ? 'Mounted' : 'Mount failed')
    mountMessageSuccess.value = data.success
    if (data.success) {
      mount.mounted = true
      mount.status = 'mounted'
      mount.free_space = data.free_space
      mount.last_error = null
    }
  } catch (e) {
    mountMessage.value = 'Mount failed: ' + (e.message || e)
    mountMessageSuccess.value = false
  } finally { mountingStorage.value = false }
}

async function doUnmount() {
  mountingStorage.value = true
  mountMessage.value = ''
  try {
    const data = await apiRequest('/api/v1/backup/mount/unmount', { method: 'POST' })
    mountMessage.value = data.message || 'Unmounted'
    mountMessageSuccess.value = data.success
    if (data.success) {
      mount.mounted = false
      mount.status = 'unmounted'
      mount.free_space = null
    }
  } catch (e) {
    mountMessage.value = 'Unmount failed: ' + (e.message || e)
    mountMessageSuccess.value = false
  } finally { mountingStorage.value = false }
}

async function setBackupDestination(dest) {
  const location = dest === 'remote' ? mount.mount_point : '/var/backups/privycs'
  try {
    await apiRequest('/api/v1/backup/schedule', {
      method: 'PUT',
      data: { backup_location: location }
    })
    backupDestination.value = dest
  } catch (e) {
    console.error('Failed to set backup destination:', e)
  }
}

async function loadRemoteFiles() {
  try {
    const data = await apiRequest('/api/v1/backup/mount/remote-files')
    if (data.files) {
      Object.keys(remoteAgentBackups).forEach(k => delete remoteAgentBackups[k])
      Object.assign(remoteAgentBackups, data.files)
    }
  } catch { /* ignore */ }
}

async function migrateBackups(mode = 'copy') {
  migratingBackups.value = true
  mountMessage.value = ''
  try {
    const data = await apiRequest('/api/v1/backup/mount/migrate', { method: 'POST', data: { mode } })
    mountMessage.value = data.message || 'Migration complete'
    mountMessageSuccess.value = data.success
    if (data.success) {
      // Refresh all backup lists to show updated locations
      refreshBackups()
      refreshGatewayBackups()
      loadRemoteFiles()
    }
  } catch (e) {
    mountMessage.value = 'Migration failed: ' + (e.message || e)
    mountMessageSuccess.value = false
  } finally { migratingBackups.value = false }
}

// ===== DATABASE BACKUP STATE =====
const backups = ref([])
const backupLocation = ref('')
const loading = ref(false)
const creatingBackup = ref(false)
const runningOperation = ref(null)
let pollTimer = null

// ===== GATEWAY BACKUP STATE =====
const gatewayBackups = ref([])
const gatewayLoading = ref(false)
const creatingGatewayBackup = ref(false)
const gatewayRunningOperation = ref(null)

// ===== AGENT BACKUP STATE =====
const agentBackups = ref([])
const agentLoading = ref(false)
const creatingAgentBackup = ref(false)
const agentRunningOperation = ref(null)

// ===== SHARED STATE =====
const downloadingFiles = reactive({})

const confirmModal = ref({
  show: false,
  title: '',
  message: '',
  confirmText: '',
  destructive: false,
  action: () => {},
})

function formatDate(dateStr) {
  const date = new Date(dateStr)
  return date.toLocaleString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function getOperationLabel(operation) {
  switch (operation) {
    case 'backup_create': return 'Creating Database Backup'
    case 'backup_restore': return 'Restoring Database'
    case 'gateway_backup_create': return 'Creating Gateway Config Backup'
    case 'agent_backup_create': return 'Creating Agent Config Backup'
    case 'agent_backup_restore': return 'Restoring Agent Configs'
    default: return 'Operation'
  }
}

function dismissOperation() {
  runningOperation.value = null
}

function dismissAgentOperation() {
  agentRunningOperation.value = null
}

// ===== DATABASE BACKUP FUNCTIONS =====

async function refreshBackups() {
  loading.value = true
  try {
    const response = await apiRequest('/api/v1/backup/list')
    if (response.success) {
      backups.value = response.data || []
      backupLocation.value = response.backup_location || ''
    }
  } catch (error) {
    console.error('Failed to load backups:', error)
  } finally {
    loading.value = false
  }
}

async function createBackup() {
  creatingBackup.value = true
  // Show progress banner immediately
  runningOperation.value = {
    operation: 'backup_create',
    status: 'running',
    message: 'Sending backup command...',
  }
  try {
    const response = await apiRequest('/api/v1/backup/create', { method: 'POST' })
    if (response.success) {
      runningOperation.value.message = 'Backup in progress...'
      startPolling()
    } else {
      runningOperation.value = {
        operation: 'backup_create',
        status: 'failed',
        error: response.message || 'Failed to start backup',
      }
    }
  } catch (error) {
    console.error('Failed to create backup:', error)
    runningOperation.value = {
      operation: 'backup_create',
      status: 'failed',
      error: error.message || 'Failed to create backup',
    }
  } finally {
    creatingBackup.value = false
  }
}

async function downloadBackup(name) {
  downloadingFiles[name] = true
  try {
    const blob = await apiRequest(`/api/v1/backup/download/${encodeURIComponent(name)}`, {
      responseType: 'blob',
    })

    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = name
    link.click()
    URL.revokeObjectURL(link.href)
  } catch (error) {
    console.error('Failed to download backup:', error)
  } finally {
    delete downloadingFiles[name]
  }
}

function confirmRestore(name) {
  confirmModal.value = {
    show: true,
    title: 'Restore Database',
    message: `This will restore the database from "${name}". All current data will be replaced. This action cannot be undone. Are you sure?`,
    confirmText: 'Restore',
    destructive: false,
    action: () => restoreFromExisting(name),
  }
}

function confirmDelete(name) {
  confirmModal.value = {
    show: true,
    title: 'Delete Backup',
    message: `Are you sure you want to delete "${name}"? This cannot be undone.`,
    confirmText: 'Delete',
    destructive: true,
    action: () => deleteBackup(name),
  }
}

async function restoreFromExisting(name) {
  runningOperation.value = {
    operation: 'backup_restore',
    status: 'running',
    message: `Restoring from ${name}...`,
  }
  try {
    const token = localStorage.getItem('auth-token')

    const downloadResponse = await fetch(`/api/v1/backup/download/${encodeURIComponent(name)}`, {
      headers: { Authorization: `Bearer ${token}` },
    })

    if (!downloadResponse.ok) throw new Error('Failed to fetch backup for restore')

    const blob = await downloadResponse.blob()
    const formData = new FormData()
    formData.append('backup', blob, name)

    const restoreResponse = await fetch(`/api/v1/backup/restore`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${token}` },
      body: formData,
    })

    const result = await restoreResponse.json()
    if (result.success) {
      startPolling()
    } else {
      runningOperation.value = {
        operation: 'backup_restore',
        status: 'failed',
        error: result.message || 'Restore failed',
      }
    }
  } catch (error) {
    console.error('Failed to restore backup:', error)
    runningOperation.value = {
      operation: 'backup_restore',
      status: 'failed',
      error: error.message || 'Failed to restore backup',
    }
  }
}

async function handleFileUpload(event) {
  const file = event.target.files[0]
  if (!file) return

  if (!file.name.endsWith('.sql') && !file.name.endsWith('.sql.gz')) {
    // v0.9.0.15 Headless-UI sweep: native alert() -> Toast notification.
    // Validation message, not a decision -- Toast fits better than a modal.
    showToast('Please select a .sql or .sql.gz backup file', 'error')
    return
  }

  confirmModal.value = {
    show: true,
    title: 'Restore from Upload',
    message: `This will restore the database from "${file.name}". All current data will be replaced. This action cannot be undone. Are you sure?`,
    confirmText: 'Restore',
    destructive: false,
    action: async () => {
      runningOperation.value = {
        operation: 'backup_restore',
        status: 'running',
        message: `Uploading and restoring ${file.name}...`,
      }
      try {
        const token = localStorage.getItem('auth-token')
        const formData = new FormData()
        formData.append('backup', file)

        const response = await fetch(`/api/v1/backup/restore`, {
          method: 'POST',
          headers: { Authorization: `Bearer ${token}` },
          body: formData,
        })

        const result = await response.json()
        if (result.success) {
          startPolling()
        } else {
          runningOperation.value = {
            operation: 'backup_restore',
            status: 'failed',
            error: result.message || 'Restore failed',
          }
        }
      } catch (error) {
        console.error('Failed to upload and restore:', error)
        runningOperation.value = {
          operation: 'backup_restore',
          status: 'failed',
          error: error.message || 'Upload failed',
        }
      }
    },
  }

  event.target.value = ''
}

async function deleteBackup(name) {
  try {
    await apiRequest(`/api/v1/backup/${encodeURIComponent(name)}`, { method: 'DELETE' })
    await refreshBackups()
  } catch (error) {
    console.error('Failed to delete backup:', error)
  }
}

// ===== GATEWAY BACKUP FUNCTIONS =====

function dismissGatewayOperation() {
  gatewayRunningOperation.value = null
}

async function refreshGatewayBackups() {
  gatewayLoading.value = true
  try {
    const response = await apiRequest('/api/v1/backup/gateway/list')
    if (response.success) {
      gatewayBackups.value = response.data || []
    }
  } catch (error) {
    console.error('Failed to load gateway backups:', error)
  } finally {
    gatewayLoading.value = false
  }
}

async function createGatewayBackup() {
  creatingGatewayBackup.value = true
  gatewayRunningOperation.value = {
    operation: 'gateway_backup_create',
    status: 'running',
    message: 'Creating gateway config backup...',
  }
  try {
    const response = await apiRequest('/api/v1/backup/gateway/create', { method: 'POST' })
    if (response.success) {
      gatewayRunningOperation.value.message = 'Archiving gateway configs...'
      startPolling()
    } else {
      gatewayRunningOperation.value = {
        operation: 'gateway_backup_create',
        status: 'failed',
        error: response.message || 'Failed to start gateway backup',
      }
    }
  } catch (error) {
    console.error('Failed to create gateway backup:', error)
    gatewayRunningOperation.value = {
      operation: 'gateway_backup_create',
      status: 'failed',
      error: error.message || 'Failed to create gateway backup',
    }
  } finally {
    creatingGatewayBackup.value = false
  }
}

async function downloadGatewayBackup(name) {
  downloadingFiles[name] = true
  try {
    const blob = await apiRequest(`/api/v1/backup/gateway/download/${encodeURIComponent(name)}`, {
      responseType: 'blob',
    })

    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = name
    link.click()
    URL.revokeObjectURL(link.href)
  } catch (error) {
    console.error('Failed to download gateway backup:', error)
  } finally {
    delete downloadingFiles[name]
  }
}

function confirmGatewayDelete(name) {
  confirmModal.value = {
    show: true,
    title: 'Delete Gateway Backup',
    message: `Are you sure you want to delete "${name}"? This cannot be undone.`,
    confirmText: 'Delete',
    destructive: true,
    action: () => deleteGatewayBackup(name),
  }
}

async function deleteGatewayBackup(name) {
  try {
    await apiRequest(`/api/v1/backup/gateway/${encodeURIComponent(name)}`, { method: 'DELETE' })
    await refreshGatewayBackups()
  } catch (error) {
    console.error('Failed to delete gateway backup:', error)
  }
}

// ===== AGENT BACKUP FUNCTIONS =====

async function refreshAgentBackups() {
  agentLoading.value = true
  try {
    // Use ?wait=true so the backend waits until all agents have reported (up to 10s)
    const response = await apiRequest('/api/v1/backup/agent/list?wait=true')
    if (response.success) {
      agentBackups.value = response.data || []
    }
  } catch (error) {
    console.error('Failed to load agent backups:', error)
  } finally {
    agentLoading.value = false
  }
}

async function createAgentBackup() {
  creatingAgentBackup.value = true
  // Show progress banner immediately
  agentRunningOperation.value = {
    operation: 'agent_backup_create',
    status: 'running',
    message: 'Sending backup command to agent...',
  }
  try {
    const response = await apiRequest('/api/v1/backup/agent/create', { method: 'POST' })
    if (response.success) {
      agentRunningOperation.value.message = 'Agent collecting config files...'
      startPolling()
    } else {
      agentRunningOperation.value = {
        operation: 'agent_backup_create',
        status: 'failed',
        error: response.message || 'Failed to start agent backup',
      }
    }
  } catch (error) {
    console.error('Failed to create agent backup:', error)
    agentRunningOperation.value = {
      operation: 'agent_backup_create',
      status: 'failed',
      error: error.message || 'Failed to create agent backup',
    }
  } finally {
    creatingAgentBackup.value = false
  }
}

async function downloadAgentBackup(name, agentId) {
  downloadingFiles[name] = true
  try {
    const params = agentId ? { agent_id: agentId } : {}
    const blob = await apiRequest(`/api/v1/backup/agent/download/${encodeURIComponent(name)}`, {
      responseType: 'blob',
      params,
    })

    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = name
    link.click()
    URL.revokeObjectURL(link.href)
  } catch (error) {
    console.error('Failed to download agent backup:', error)
  } finally {
    delete downloadingFiles[name]
  }
}

function confirmAgentRestore(name, agentId) {
  confirmModal.value = {
    show: true,
    title: 'Restore Agent Configs',
    message: `This will restore all VPN and system configurations from "${name}". Affected services (WireGuard, StrongSwan, OpenVPN, iptables) will be restarted. Are you sure?`,
    confirmText: 'Restore',
    destructive: false,
    action: () => restoreAgentBackup(name, agentId),
  }
}

function confirmAgentDelete(name, agentId) {
  confirmModal.value = {
    show: true,
    title: 'Delete Agent Backup',
    message: `Are you sure you want to delete "${name}"? This cannot be undone.`,
    confirmText: 'Delete',
    destructive: true,
    action: () => deleteAgentBackup(name, agentId),
  }
}

async function restoreAgentBackup(name, agentId) {
  agentRunningOperation.value = {
    operation: 'agent_backup_restore',
    status: 'running',
    message: `Restoring configs from ${name}...`,
  }
  try {
    const restoreData = { filename: name }
    if (agentId) restoreData.agent_id = agentId
    const response = await apiRequest('/api/v1/backup/agent/restore', {
      method: 'POST',
      data: restoreData,
    })
    if (response.success) {
      startPolling()
    } else {
      agentRunningOperation.value = {
        operation: 'agent_backup_restore',
        status: 'failed',
        error: response.message || 'Restore failed',
      }
    }
  } catch (error) {
    console.error('Failed to restore agent backup:', error)
    agentRunningOperation.value = {
      operation: 'agent_backup_restore',
      status: 'failed',
      error: error.message || 'Failed to restore agent backup',
    }
  }
}

async function deleteAgentBackup(name, agentId) {
  try {
    const params = agentId ? { agent_id: agentId } : {}
    await apiRequest(`/api/v1/backup/agent/${encodeURIComponent(name)}`, { method: 'DELETE', params })
    await refreshAgentBackups()
  } catch (error) {
    console.error('Failed to delete agent backup:', error)
  }
}

// ===== OPERATION POLLING (shared for both DB and agent operations) =====

async function pollOperations() {
  try {
    const response = await apiRequest('/api/v1/maintenance/db/operations')
    // The endpoint returns { operations: { key: {...}, ... } } - a map, not an array
    const ops = response.operations || response.data || {}

    // Check for DB backup/restore operations
    const dbOp = ops['backup_create'] || ops['backup_restore']
    if (dbOp) {
      runningOperation.value = dbOp
      if (dbOp.status !== 'running') {
        await refreshBackups()
      }
    }

    // Check for gateway backup operations
    const gatewayOp = ops['gateway_backup_create']
    if (gatewayOp) {
      gatewayRunningOperation.value = gatewayOp
      if (gatewayOp.status !== 'running') {
        await refreshGatewayBackups()
      }
    }

    // Check for agent backup/restore operations
    const agentOp = ops['agent_backup_create'] || ops['agent_backup_restore']
    if (agentOp) {
      agentRunningOperation.value = agentOp
      if (agentOp.status !== 'running') {
        await refreshAgentBackups()
      }
    }

    // Stop polling when no operations are running
    const hasRunning = Object.values(ops).some(
      (op) => op.status === 'running' && (
        op.operation === 'backup_create' || op.operation === 'backup_restore' ||
        op.operation === 'gateway_backup_create' ||
        op.operation === 'agent_backup_create' || op.operation === 'agent_backup_restore'
      )
    )
    if (!hasRunning) {
      stopPolling()
    }
  } catch (error) {
    // Silently ignore poll errors
  }
}

function startPolling() {
  if (pollTimer) clearInterval(pollTimer)
  pollTimer = setInterval(pollOperations, 2000)
  pollOperations()
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

onMounted(() => {
  loadSchedule()
  loadMount()
  loadRemoteFiles()
  refreshBackups()
  refreshGatewayBackups()
  refreshAgentBackups()
})

onUnmounted(() => {
  stopPolling()
})
</script>
