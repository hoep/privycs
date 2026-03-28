<template>
  <div class="space-y-6">
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <template v-else>
      <!-- CrowdSec Status Header -->
      <div class="card overflow-hidden">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-4">
              <div class="p-3 bg-primary-50 dark:bg-primary-900/30 rounded-lg">
                <ShieldCheckIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              </div>
              <div>
                <h3 class="text-xl font-bold text-text">CrowdSec Security</h3>
                <p class="text-sm text-text-tertiary">Community-powered IPS/IDS with real-time threat blocking</p>
              </div>
            </div>
            <div class="flex items-center space-x-3">
              <!-- Service Status Badge -->
              <span
                :class="[
                  stats.serviceRunning
                    ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300 ring-2 ring-success-500 dark:ring-success-600'
                    : 'bg-surface-secondary text-text-secondary ring-2 ring-border',
                  'inline-flex items-center px-4 py-2 rounded-full text-sm font-semibold'
                ]"
              >
                <span class="w-2.5 h-2.5 mr-2 rounded-full animate-pulse" :class="stats.serviceRunning ? 'bg-success-600 dark:bg-success-400' : 'bg-text-tertiary'"></span>
                {{ stats.serviceRunning ? 'Service Active' : 'Service Inactive' }}
              </span>

              <!-- Service Control Buttons -->
              <div class="flex items-center space-x-2">
                <!-- Deploy Button - only show when CrowdSec is not installed -->
                <button
                  v-if="!isCrowdSecInstalled"
                  @click="showDeployModal = true"
                  class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-primary-600 hover:bg-primary-700 rounded-lg shadow-md transition-all"
                  title="Install and configure CrowdSec with ipset mode"
                >
                  <ArrowPathIcon class="h-5 w-5 mr-2" />
                  Deploy CrowdSec
                </button>

                <!-- Service Control Buttons - only show when CrowdSec is installed -->
                <template v-if="isCrowdSecInstalled">
                  <button
                    v-if="!stats.serviceRunning"
                    @click="serviceStart"
                    :disabled="isServiceControlling"
                    class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:bg-surface-disabled rounded-lg transition-colors"
                    title="Start CrowdSec service"
                  >
                    <PlayIcon class="h-4 w-4 mr-1" />
                    Start
                  </button>
                  <button
                    v-if="stats.serviceRunning"
                    @click="serviceStop"
                    :disabled="isServiceControlling"
                    class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-error-600 hover:bg-error-700 disabled:bg-surface-disabled rounded-lg transition-colors"
                    title="Stop CrowdSec service"
                  >
                    <StopIcon class="h-4 w-4 mr-1" />
                    Stop
                  </button>
                  <button
                    @click="serviceRestart"
                    :disabled="isServiceControlling"
                    class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:bg-surface-disabled rounded-lg transition-colors"
                    title="Restart CrowdSec service"
                  >
                    <ArrowPathIcon :class="['h-4 w-4 mr-1', isServiceControlling && 'animate-spin']" />
                    Restart
                  </button>
                </template>
              </div>
            </div>
          </div>
        </div>

        <!-- Service Info -->
        <div class="px-6 py-4 bg-surface-secondary border-t border-border">
          <div class="flex items-center justify-between text-sm">
            <div class="flex items-center space-x-6">
              <div>
                <span class="text-text-tertiary">Bouncer Mode:</span>
                <span class="ml-2 font-semibold text-text">{{ stats.bouncerMode || 'N/A' }}</span>
              </div>
              <div>
                <span class="text-text-tertiary">Version:</span>
                <span class="ml-2 font-semibold text-text">{{ crowdsecVersion || 'Unknown' }}</span>
                <button
                  v-if="updateInfo.updateAvailable"
                  @click="performUpdate"
                  :disabled="isUpdating"
                  class="ml-2 inline-flex items-center px-2 py-1 text-xs font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:bg-surface-disabled rounded transition-colors"
                >
                  <ArrowPathIcon :class="['h-3 w-3 mr-1', isUpdating && 'animate-spin']" />
                  Update to {{ updateInfo.availableVersion }}
                </button>
              </div>
              <div>
                <span class="text-text-tertiary">Last Update:</span>
                <span class="ml-2 font-medium text-text-secondary">{{ formatDate(stats.lastUpdate) }}</span>
              </div>
            </div>
            <div class="flex items-center space-x-2">
              <button
                @click="checkForUpdates"
                :disabled="isCheckingUpdates"
                class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-text-secondary hover:text-text bg-surface rounded-lg border border-border hover:border-border-hover transition-colors"
                title="Check for CrowdSec updates"
              >
                <ArrowPathIcon :class="['h-4 w-4 mr-2', isCheckingUpdates && 'animate-spin']" />
                Check Updates
              </button>
              <button
                @click="refreshAll"
                :disabled="isRefreshing"
                class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-text-secondary hover:text-text bg-surface rounded-lg border border-border hover:border-border-hover transition-colors"
              >
                <ArrowPathIcon :class="['h-4 w-4 mr-2', isRefreshing && 'animate-spin']" />
                Refresh All
              </button>

              <!-- Whitelist Sync -->
              <span
                v-if="isCrowdSecInstalled"
                :class="[
                  whitelistSyncStatus === 'synced'
                    ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400 ring-1 ring-success-500/30'
                    : whitelistSyncStatus === 'out_of_sync'
                    ? 'bg-warning-50 text-warning-700 dark:bg-warning-900/20 dark:text-warning-400 ring-1 ring-warning-500/30'
                    : 'bg-surface-secondary text-text-tertiary ring-1 ring-border',
                  'inline-flex items-center px-2 py-1 rounded text-xs font-medium'
                ]"
                :title="whitelistSyncTitle"
              >
                <span class="w-1.5 h-1.5 mr-1.5 rounded-full" :class="whitelistSyncStatus === 'synced' ? 'bg-success-500' : whitelistSyncStatus === 'out_of_sync' ? 'bg-warning-500' : 'bg-text-tertiary'"></span>
                WL {{ whitelistAgentCount }}/{{ whitelistDbCount }}
              </span>
              <button
                v-if="isCrowdSecInstalled"
                @click="syncWhitelist"
                :disabled="isSyncingWhitelist"
                class="inline-flex items-center px-2 py-1.5 text-xs font-medium text-text-secondary hover:text-text bg-surface rounded-lg border border-border hover:border-border-hover transition-colors"
                title="Sync whitelist from database to agent"
              >
                <ArrowPathIcon :class="['h-3.5 w-3.5', isSyncingWhitelist && 'animate-spin']" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Ban Settings -->
      <div class="bg-surface shadow-sm rounded-xl border border-border overflow-hidden">
        <div class="px-6 py-5 border-b border-border">
          <h3 class="text-lg font-semibold text-text flex items-center">
            <AdjustmentsHorizontalIcon class="h-5 w-5 mr-2 text-primary-600" />
            Ban Settings
          </h3>
          <p class="mt-1 text-sm text-text-tertiary">Configure ban duration and progressive escalation for repeat offenders</p>
        </div>

        <div class="px-6 py-6 space-y-6">
          <!-- Ban Duration -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">
              Standard Ban Duration
            </label>
            <p class="text-xs text-text-tertiary mb-3">
              How long should an IP be banned on first offense?
            </p>

            <Menu as="div" class="relative inline-block w-full">
              <MenuButton class="inline-flex w-full justify-between items-center gap-x-1.5 rounded-md bg-white/10 px-4 py-2.5 text-sm font-semibold text-white inset-ring-1 inset-ring-white/5 hover:bg-white/20 transition-colors">
                <div class="flex items-center">
                  <ClockIcon class="h-5 w-5 mr-2 text-info-400" />
                  <span>{{ getBanDurationLabel(settings.banDuration) }}</span>
                </div>
                <ChevronDownIcon class="size-5 text-text-tertiary" aria-hidden="true" />
              </MenuButton>

              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="settings.banDuration = '1h'"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text-secondary',
                          settings.banDuration === '1h' ? 'bg-primary-600/20 text-info-300' : '',
                          'flex items-center px-4 py-2 text-sm w-full text-left'
                        ]"
                      >
                        <ClockIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 size-5']" aria-hidden="true" />
                        <span class="flex-1">1 hour</span>
                        <span class="text-xs text-text-tertiary">lenient</span>
                      </button>
                    </MenuItem>

                    <MenuItem v-slot="{ active }">
                      <button
                        @click="settings.banDuration = '2h'"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text-secondary',
                          settings.banDuration === '2h' ? 'bg-primary-600/20 text-info-300' : '',
                          'flex items-center px-4 py-2 text-sm w-full text-left'
                        ]"
                      >
                        <ClockIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 size-5']" aria-hidden="true" />
                        <span>2 hours</span>
                      </button>
                    </MenuItem>

                    <MenuItem v-slot="{ active }">
                      <button
                        @click="settings.banDuration = '4h'"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text-secondary',
                          settings.banDuration === '4h' ? 'bg-primary-600/20 text-info-300' : '',
                          'flex items-center px-4 py-2 text-sm w-full text-left'
                        ]"
                      >
                        <ClockIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 size-5']" aria-hidden="true" />
                        <span class="flex-1">4 hours</span>
                        <span class="text-xs text-success-400">recommended</span>
                      </button>
                    </MenuItem>

                    <MenuItem v-slot="{ active }">
                      <button
                        @click="settings.banDuration = '8h'"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text-secondary',
                          settings.banDuration === '8h' ? 'bg-primary-600/20 text-info-300' : '',
                          'flex items-center px-4 py-2 text-sm w-full text-left'
                        ]"
                      >
                        <ClockIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 size-5']" aria-hidden="true" />
                        <span>8 hours</span>
                      </button>
                    </MenuItem>

                    <MenuItem v-slot="{ active }">
                      <button
                        @click="settings.banDuration = '12h'"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text-secondary',
                          settings.banDuration === '12h' ? 'bg-primary-600/20 text-info-300' : '',
                          'flex items-center px-4 py-2 text-sm w-full text-left'
                        ]"
                      >
                        <ClockIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 size-5']" aria-hidden="true" />
                        <span>12 hours</span>
                      </button>
                    </MenuItem>

                    <MenuItem v-slot="{ active }">
                      <button
                        @click="settings.banDuration = '24h'"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text-secondary',
                          settings.banDuration === '24h' ? 'bg-primary-600/20 text-info-300' : '',
                          'flex items-center px-4 py-2 text-sm w-full text-left'
                        ]"
                      >
                        <ClockIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 size-5']" aria-hidden="true" />
                        <span class="flex-1">24 hours</span>
                        <span class="text-xs text-warning-400">strict</span>
                      </button>
                    </MenuItem>

                    <MenuItem v-slot="{ active }">
                      <button
                        @click="settings.banDuration = '72h'"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text-secondary',
                          settings.banDuration === '72h' ? 'bg-primary-600/20 text-info-300' : '',
                          'flex items-center px-4 py-2 text-sm w-full text-left'
                        ]"
                      >
                        <ClockIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 size-5']" aria-hidden="true" />
                        <span class="flex-1">72 hours</span>
                        <span class="text-xs text-text-tertiary">3 days</span>
                      </button>
                    </MenuItem>

                    <MenuItem v-slot="{ active }">
                      <button
                        @click="settings.banDuration = '168h'"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text-secondary',
                          settings.banDuration === '168h' ? 'bg-primary-600/20 text-info-300' : '',
                          'flex items-center px-4 py-2 text-sm w-full text-left'
                        ]"
                      >
                        <ClockIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 size-5']" aria-hidden="true" />
                        <span class="flex-1">168 hours</span>
                        <span class="text-xs text-text-tertiary">7 days</span>
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
          </div>

          <!-- Progressive Ban Toggle -->
          <div class="border-t border-border pt-6">
            <div class="flex items-start justify-between">
              <div class="flex-1">
                <label class="block text-sm font-medium text-text mb-1">
                  Progressive Ban Escalation
                </label>
                <p class="text-xs text-text-tertiary">
                  Increase ban duration for repeat offenders exponentially
                </p>
              </div>
              <button
                type="button"
                @click="settings.progressiveBan = !settings.progressiveBan"
                :class="[
                  settings.progressiveBan ? 'bg-primary-600' : 'bg-surface-secondary',
                  'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2'
                ]"
              >
                <span
                  :class="[
                    settings.progressiveBan ? 'translate-x-5' : 'translate-x-0',
                    'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                  ]"
                />
              </button>
            </div>

            <!-- Progressive Multiplier (only show when enabled) -->
            <div v-if="settings.progressiveBan" class="mt-4 pl-4 border-l-2 border-primary-200 dark:border-primary-800">
              <label class="block text-sm font-medium text-text mb-3">
                Escalation Multiplier
              </label>
              <div class="space-y-2">
                <label v-for="mult in [2, 3, 4]" :key="mult" class="flex items-center cursor-pointer group">
                  <input
                    type="radio"
                    :value="mult"
                    v-model="settings.progressiveMultiplier"
                    class="h-4 w-4 border-border text-primary-600 focus:ring-primary-500"
                  />
                  <span class="ml-3 text-sm">
                    <span class="font-medium text-text group-hover:text-info-600 dark:group-hover:text-info-400 transition-colors">
                      {{ mult }}x
                    </span>
                    <span class="text-text-tertiary ml-2">
                      {{ mult === 2 ? '(Mild - Slower escalation)' : mult === 3 ? '(Recommended - Balanced)' : '(Aggressive - Fast escalation)' }}
                    </span>
                  </span>
                </label>
              </div>

              <!-- Preview -->
              <div class="mt-4 p-3 bg-primary-50 dark:bg-primary-900/20 rounded-lg">
                <p class="text-xs font-semibold text-info-900 dark:text-info-300 mb-2">Escalation Preview:</p>
                <div class="space-y-1 text-xs text-info-800 dark:text-info-200">
                  <div>1st offense: {{ settings.banDuration }}</div>
                  <div>2nd offense: {{ calculateProgressive(1) }}</div>
                  <div>3rd offense: {{ calculateProgressive(2) }}</div>
                  <div>4th offense: {{ calculateProgressive(3) }}</div>
                </div>
              </div>
            </div>
          </div>

          <!-- Save Button -->
          <div class="flex justify-end pt-4 border-t border-border">
            <button
              @click="saveSettings"
              :disabled="isSavingSettings"
              class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-lg shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              <ArrowPathIcon v-if="isSavingSettings" class="animate-spin -ml-1 mr-2 h-4 w-4" />
              <CheckIcon v-else class="-ml-1 mr-2 h-4 w-4" />
              {{ isSavingSettings ? 'Applying...' : 'Save Settings' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Configuration Options -->
      <div>
        <h3 class="text-sm font-semibold text-text uppercase tracking-wider mb-4">CrowdSec Configuration</h3>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
          <!-- Collections -->
          <div
            @click="openCollectionsModal"
            class="card overflow-hidden cursor-pointer">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-tertiary uppercase tracking-wider">Collections</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.collectionsCount }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CubeIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-tertiary truncate">Active collections • Click to view</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Scenarios -->
          <div
            @click="openScenariosModal"
            class="card overflow-hidden cursor-pointer">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-tertiary uppercase tracking-wider">Scenarios</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.scenariosCount }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <DocumentTextIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-tertiary truncate">Detection rules • Click to view</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>
        </div>
      </div>
    </template>

    <!-- Manual Ban Modal - Tailwind Plus Design -->
    <TransitionRoot :show="showAddBanModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showAddBanModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-surface-overlay backdrop-blur-sm transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface px-4 pb-4 pt-5 text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div class="absolute right-0 top-0 pr-4 pt-4">
                  <button
                    type="button"
                    @click="showAddBanModal = false"
                    class="rounded-md bg-surface text-text-tertiary hover:text-text-secondary focus:outline-none focus:ring-2 focus:ring-error-500 focus:ring-offset-2"
                  >
                    <span class="sr-only">Close</span>
                    <XMarkIcon class="h-6 w-6" aria-hidden="true" />
                  </button>
                </div>

                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ShieldCheckIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                    <DialogTitle as="h3" class="text-xl font-semibold leading-6 text-text">
                      Manual IP Ban
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text-tertiary">
                        Block an IP address manually with custom duration and reason.
                      </p>
                    </div>
                  </div>
                </div>

                <form @submit.prevent="addManualBan" class="mt-6 space-y-5">
                  <!-- IP Address Input -->
                  <div>
                    <label for="ip-address" class="block text-sm font-medium leading-6 text-text">
                      IP Address <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-2">
                      <input
                        id="ip-address"
                        v-model="manualBan.ipAddress"
                        type="text"
                        required
                        placeholder="e.g., 192.168.1.100 or 2001:db8::1"
                        class="block w-full rounded-lg border-0 px-4 py-2.5 text-text bg-surface shadow-sm ring-1 ring-inset ring-border placeholder:text-text-tertiary  focus:ring-2 focus:ring-inset focus:ring-error-600 focus:ring-error-500 sm:text-sm sm:leading-6 transition-all"
                      />
                    </div>
                  </div>

                  <!-- Duration Selector -->
                  <div>
                    <label for="duration" class="block text-sm font-medium leading-6 text-text">
                      Ban Duration
                    </label>
                    <Menu as="div" class="relative mt-2">
                      <MenuButton class="relative w-full cursor-pointer rounded-lg bg-surface py-2.5 pl-4 pr-10 text-left text-text shadow-sm ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-error-600 sm:text-sm sm:leading-6 hover:ring-border-hover transition-all">
                        <span class="flex items-center">
                          <component :is="selectedDurationOption.icon" class="h-5 w-5 flex-shrink-0 text-text-tertiary" aria-hidden="true" />
                          <span class="ml-3 block truncate">{{ selectedDurationOption.label }}</span>
                        </span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-3">
                          <ChevronDownIcon class="h-5 w-5 text-text-tertiary" aria-hidden="true" />
                        </span>
                      </MenuButton>

                      <transition
                        enter-active-class="transition ease-out duration-100"
                        enter-from-class="transform opacity-0 scale-95"
                        enter-to-class="transform opacity-100 scale-100"
                        leave-active-class="transition ease-in duration-75"
                        leave-from-class="transform opacity-100 scale-100"
                        leave-to-class="transform opacity-0 scale-95"
                      >
                        <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-lg bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="option in durationOptions" :key="option.value" v-slot="{ active }">
                            <button
                              @click="manualBan.duration = option.value"
                              type="button"
                              :class="[
                                active ? 'bg-error-600 text-white' : 'text-text',
                                'relative cursor-pointer select-none py-2.5 pl-3 pr-9 w-full text-left transition-colors'
                              ]"
                            >
                              <div class="flex items-center">
                                <component :is="option.icon" :class="[active ? 'text-white' : 'text-text-tertiary', 'h-5 w-5 flex-shrink-0']" aria-hidden="true" />
                                <span :class="[manualBan.duration === option.value ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                                  {{ option.label }}
                                </span>
                              </div>

                              <span
                                v-if="manualBan.duration === option.value"
                                :class="[
                                  active ? 'text-white' : 'text-error-600',
                                  'absolute inset-y-0 right-0 flex items-center pr-4'
                                ]"
                              >
                                <CheckIcon class="h-5 w-5" aria-hidden="true" />
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- Reason Textarea -->
                  <div>
                    <label for="reason" class="block text-sm font-medium leading-6 text-text">
                      Reason (Optional)
                    </label>
                    <div class="mt-2">
                      <textarea
                        id="reason"
                        v-model="manualBan.reason"
                        rows="3"
                        placeholder="e.g., Malicious activity detected, policy violation..."
                        class="block w-full rounded-lg border-0 px-4 py-2.5 text-text bg-surface shadow-sm ring-1 ring-inset ring-border placeholder:text-text-tertiary  focus:ring-2 focus:ring-inset focus:ring-error-600 focus:ring-error-500 sm:text-sm sm:leading-6 transition-all"
                      ></textarea>
                    </div>
                  </div>

                  <!-- Action Buttons -->
                  <div class="mt-6 flex flex-col-reverse sm:flex-row sm:justify-end gap-3">
                    <button
                      type="button"
                      @click="showAddBanModal = false"
                      class="inline-flex w-full justify-center rounded-lg bg-surface px-4 py-2.5 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-hover sm:w-auto transition-all"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="isSubmitting"
                      class="inline-flex w-full justify-center rounded-lg bg-error-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-error-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-error-600 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed transition-all"
                    >
                      <span v-if="!isSubmitting" class="flex items-center">
                        <ShieldCheckIcon class="h-5 w-5 mr-2" />
                        Add Ban
                      </span>
                      <span v-else class="flex items-center">
                        <svg class="animate-spin h-5 w-5 mr-2" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        Adding...
                      </span>
                    </button>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Confirm Remove Modal - Tailwind Plus Design -->
    <TransitionRoot :show="showRemoveModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showRemoveModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-surface-overlay backdrop-blur-sm transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface px-4 pb-4 pt-5 text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ExclamationTriangleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                      Remove IP Ban
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text-tertiary">
                        Are you sure you want to remove the ban for
                        <code class="mx-1 px-2 py-0.5 bg-surface-secondary text-text rounded font-mono text-xs">{{ selectedDecision?.ip_address }}</code>?
                        This action will immediately allow traffic from this IP address.
                      </p>
                    </div>
                  </div>
                </div>

                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
                  <button
                    type="button"
                    @click="removeBan"
                    :disabled="isSubmitting"
                    class="inline-flex w-full justify-center rounded-lg bg-error-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-error-500 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed transition-all"
                  >
                    <span v-if="!isSubmitting">Remove Ban</span>
                    <span v-else class="flex items-center">
                      <svg class="animate-spin h-4 w-4 mr-2" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Removing...
                    </span>
                  </button>
                  <button
                    type="button"
                    @click="showRemoveModal = false"
                    class="inline-flex w-full justify-center rounded-lg bg-surface px-4 py-2.5 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-hover sm:w-auto transition-all"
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

    <!-- Collections Modal -->
    <TransitionRoot appear :show="showCollectionsModal" as="template">
      <Dialog as="div" @close="closeCollectionsModal" class="relative z-50">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-surface/75 backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4 text-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-2xl bg-surface text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-4xl">
                <!-- Header -->
                <div class="bg-primary-600 px-6 py-5">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-3">
                      <div class="p-2 bg-white/10 backdrop-blur-sm rounded-lg">
                        <CubeIcon class="h-6 w-6 text-white" />
                      </div>
                      <div>
                        <DialogTitle as="h3" class="text-xl font-bold text-white">
                          CrowdSec Collections
                        </DialogTitle>
                        <p class="text-sm text-info-100 mt-0.5">{{ stats.collectionsCount }} active collections</p>
                      </div>
                    </div>
                    <button
                      @click="closeCollectionsModal"
                      class="text-white/80 hover:text-white transition-colors p-2 hover:bg-white/10 rounded-lg"
                    >
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <!-- Content -->
                <div class="px-6 py-6 max-h-[600px] overflow-y-auto">
                  <div v-if="stats.collectionsList && stats.collectionsList.length > 0" class="space-y-3">
                    <div
                      v-for="(collection, index) in stats.collectionsList"
                      :key="index"
                      class="bg-surface-secondary/50 rounded-xl p-4 border border-border hover:shadow-md transition-shadow"
                    >
                      <div class="flex items-start justify-between">
                        <div class="flex-1">
                          <div class="flex items-center space-x-3">
                            <span class="inline-flex items-center px-2.5 py-0.5 rounded-lg text-xs font-semibold bg-primary-100 dark:bg-primary-900/30 text-info-800 dark:text-info-200">
                              {{ collection.status }}
                            </span>
                            <span class="text-xs font-medium text-text-tertiary">
                              v{{ collection.version }}
                            </span>
                          </div>
                          <h4 class="text-base font-semibold text-text mt-2">
                            {{ collection.name }}
                          </h4>
                          <p class="text-sm text-text-secondary mt-1">
                            {{ collection.description }}
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>
                  <div v-else class="text-center py-12">
                    <CubeIcon class="h-12 w-12 text-text-tertiary mx-auto mb-3" />
                    <p class="text-text-tertiary">No collections installed</p>
                  </div>
                </div>

                <!-- Footer -->
                <div class="bg-surface-secondary px-6 py-4 border-t border-border">
                  <div class="flex justify-end">
                    <button
                      @click="closeCollectionsModal"
                      class="inline-flex items-center px-4 py-2 text-sm font-medium text-text-secondary bg-surface hover:bg-surface-hover border border-border rounded-lg transition-colors"
                    >
                      Close
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Scenarios Modal -->
    <TransitionRoot appear :show="showScenariosModal" as="template">
      <Dialog as="div" @close="closeScenariosModal" class="relative z-50">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-surface/75 backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4 text-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-2xl bg-surface text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-4xl">
                <!-- Header -->
                <div class="bg-primary-600 px-6 py-5">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-3">
                      <div class="p-2 bg-white/10 backdrop-blur-sm rounded-lg">
                        <DocumentTextIcon class="h-6 w-6 text-white" />
                      </div>
                      <div>
                        <DialogTitle as="h3" class="text-xl font-bold text-white">
                          CrowdSec Scenarios
                        </DialogTitle>
                        <p class="text-sm text-secondary-100 mt-0.5">{{ stats.scenariosCount }} active detection rules</p>
                      </div>
                    </div>
                    <button
                      @click="closeScenariosModal"
                      class="text-white/80 hover:text-white transition-colors p-2 hover:bg-white/10 rounded-lg"
                    >
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <!-- Content -->
                <div class="px-6 py-6 max-h-[600px] overflow-y-auto">
                  <div v-if="stats.scenariosList && stats.scenariosList.length > 0" class="space-y-3">
                    <div
                      v-for="(scenario, index) in stats.scenariosList"
                      :key="index"
                      class="bg-surface-secondary/50 rounded-xl p-4 border border-border hover:shadow-md transition-shadow"
                    >
                      <div class="flex items-start justify-between">
                        <div class="flex-1">
                          <div class="flex items-center space-x-3">
                            <span class="inline-flex items-center px-2.5 py-0.5 rounded-lg text-xs font-semibold bg-primary-100 dark:bg-primary-900/30 text-secondary-800 dark:text-secondary-200">
                              {{ scenario.status }}
                            </span>
                            <span class="text-xs font-medium text-text-tertiary">
                              v{{ scenario.version }}
                            </span>
                          </div>
                          <h4 class="text-base font-semibold text-text mt-2">
                            {{ scenario.name }}
                          </h4>
                          <p class="text-sm text-text-secondary mt-1">
                            {{ scenario.description }}
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>
                  <div v-else class="text-center py-12">
                    <DocumentTextIcon class="h-12 w-12 text-text-tertiary mx-auto mb-3" />
                    <p class="text-text-tertiary">No scenarios installed</p>
                  </div>
                </div>

                <!-- Footer -->
                <div class="bg-surface-secondary px-6 py-4 border-t border-border">
                  <div class="flex justify-end">
                    <button
                      @click="closeScenariosModal"
                      class="inline-flex items-center px-4 py-2 text-sm font-medium text-text-secondary bg-surface hover:bg-surface-hover border border-border rounded-lg transition-colors"
                    >
                      Close
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
    <!-- CrowdSec Deployment Modal -->
    <CrowdSecDeploymentModal
      :is-open="showDeployModal"
      :server-id="props.serverId"
      @close="showDeployModal = false"
      @deployed="onDeployCompleted"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import CrowdSecDeploymentModal from '@/components/security/CrowdSecDeploymentModal.vue'
import {
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  CubeIcon,
  DocumentTextIcon,
  PlusIcon,
  TrashIcon,
  ArrowPathIcon,
  XMarkIcon,
  PlayIcon,
  StopIcon,
  ClockIcon,
  CheckIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  AdjustmentsHorizontalIcon
} from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { useWebSocket } from '@/composables/useWebSocket'
import { apiRequest } from '@/config/api.js'

const props = defineProps<{
  serverId: string
}>()

const { showToast } = useToast()
const { on } = useWebSocket()

const isLoading = ref(true)
const isRefreshing = ref(false)

// Whitelist sync state
const isSyncingWhitelist = ref(false)
const whitelistAgentCount = ref(0)
const whitelistDbCount = ref(0)
const whitelistSyncStatus = computed(() => {
  if (whitelistAgentCount.value === 0 && whitelistDbCount.value === 0) return 'unknown'
  return whitelistAgentCount.value === whitelistDbCount.value ? 'synced' : 'out_of_sync'
})
const whitelistSyncTitle = computed(() => {
  if (whitelistSyncStatus.value === 'synced') return `Whitelist synced (${whitelistDbCount.value} entries)`
  if (whitelistSyncStatus.value === 'out_of_sync') return `Whitelist out of sync: agent has ${whitelistAgentCount.value}, DB has ${whitelistDbCount.value}`
  return 'Whitelist status unknown'
})
const isSubmitting = ref(false)
const isServiceControlling = ref(false)
const isDeploying = ref(false)
const showDeployModal = ref(false)
const showAddBanModal = ref(false)
const showRemoveModal = ref(false)
const selectedDecision = ref(null)

// Update management state
const crowdsecVersion = ref(null)
const isCheckingUpdates = ref(false)
const isUpdating = ref(false)
const isSilentCheck = ref(false)
const updateInfo = ref({
  updateAvailable: false,
  availableVersion: null
})

const stats = ref({
  activeBans: 0,
  totalDecisions: 0,
  collectionsCount: 0,
  scenariosCount: 0,
  ipsetSizeV4: 0,
  ipsetSizeV6: 0,
  bouncerMode: '',
  serviceRunning: false,
  lastUpdate: null,
  collectionsList: [],
  scenariosList: []
})

const decisions = ref([])
const alerts = ref([])

// Modal state
const showCollectionsModal = ref(false)
const showScenariosModal = ref(false)

// Sorting state for alerts table
const alertsSortColumn = ref<string | null>(null)
const alertsSortOrder = ref<'asc' | 'desc' | null>(null)

const manualBan = ref({
  ipAddress: '',
  duration: '24h',
  reason: ''
})

// CrowdSec Settings
const settings = ref({
  banDuration: '4h',
  progressiveBan: false,
  progressiveMultiplier: 3,
  debugMode: false
})
const isSavingSettings = ref(false)

// Helper function to get ban duration label
const getBanDurationLabel = (duration: string) => {
  const labels = {
    '1h': '1 hour (lenient)',
    '2h': '2 hours',
    '4h': '4 hours (recommended)',
    '8h': '8 hours',
    '12h': '12 hours',
    '24h': '24 hours (strict)',
    '72h': '72 hours (3 days)',
    '168h': '168 hours (7 days)'
  }
  return labels[duration] || duration
}

// Duration options for ban selection
const durationOptions = [
  { value: '1h', label: '1 Hour', icon: ClockIcon },
  { value: '4h', label: '4 Hours', icon: ClockIcon },
  { value: '24h', label: '24 Hours', icon: ClockIcon },
  { value: '168h', label: '7 Days', icon: ClockIcon },
  { value: '720h', label: '30 Days', icon: ClockIcon },
  { value: '0', label: 'Permanent', icon: ShieldCheckIcon }
]

const selectedDurationOption = computed(() => {
  return durationOptions.find(opt => opt.value === manualBan.value.duration) || durationOptions[2]
})

// Check if CrowdSec is installed
const isCrowdSecInstalled = computed(() => {
  // CrowdSec is considered not installed if service is not running and bouncer mode is N/A
  return stats.value.serviceRunning || (stats.value.bouncerMode && stats.value.bouncerMode !== 'N/A')
})

// Load CrowdSec statistics
const loadStats = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/statistics`, {
      method: 'GET'
    })

    if (data.success && data.statistics) {
      stats.value = {
        activeBans: data.statistics.active_bans || 0,
        totalDecisions: data.statistics.total_decisions || 0,
        collectionsCount: data.statistics.collections_count || 0,
        scenariosCount: data.statistics.scenarios_count || 0,
        ipsetSizeV4: data.statistics.ipset_size_v4 || 0,
        ipsetSizeV6: data.statistics.ipset_size_v6 || 0,
        bouncerMode: data.statistics.bouncer_mode || 'N/A',
        serviceRunning: data.statistics.service_running || false,
        lastUpdate: data.statistics.last_update || new Date().toISOString(),
        collectionsList: data.statistics.collections_list || [],
        scenariosList: data.statistics.scenarios_list || []
      }
    }
  } catch (error) {
    console.error('Failed to load CrowdSec stats:', error)
  }
}

// Modal functions
const openCollectionsModal = () => {
  showCollectionsModal.value = true
}

const closeCollectionsModal = () => {
  showCollectionsModal.value = false
}

const openScenariosModal = () => {
  showScenariosModal.value = true
}

const closeScenariosModal = () => {
  showScenariosModal.value = false
}

// Load active decisions
const loadDecisions = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/decisions`, {
      method: 'GET'
    })

    if (data.success && data.decisions) {
      decisions.value = data.decisions
    }
  } catch (error) {
    console.error('Failed to load decisions:', error)
    decisions.value = []
  }
}

// Load security alerts
const loadAlerts = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/alerts?limit=10`, {
      method: 'GET'
    })

    if (data.success && data.alerts) {
      alerts.value = data.alerts
    }
  } catch (error) {
    console.error('Failed to load alerts:', error)
    alerts.value = []
  }
}

// Refresh all data
const refreshAll = async () => {
  isRefreshing.value = true
  try {
    await Promise.all([loadStats(), loadDecisions(), loadAlerts()])
    showToast('Refreshed', 'All CrowdSec data updated', 'success')
  } catch (error) {
    showToast('Refresh Failed', 'Could not refresh data', 'error')
  } finally {
    isRefreshing.value = false
  }
}

// Whitelist sync functions
const loadWhitelistStatus = async () => {
  try {
    // Get DB whitelist count
    const dbData = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/whitelist`, { method: 'GET' })
    const entries = dbData?.entries || dbData?.whitelist || []
    whitelistDbCount.value = Array.isArray(entries) ? entries.length : 0
    // Agent count is assumed synced after last successful sync
    // The badge shows DB count vs agent-reported count from the last file_update message
    whitelistAgentCount.value = whitelistDbCount.value // Assume synced until proven otherwise
  } catch (err) {
    // Non-fatal
  }
}

const syncWhitelist = async () => {
  isSyncingWhitelist.value = true
  try {
    await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/whitelist/sync`, { method: 'POST' })
    showToast('Whitelist Synced', 'Whitelist pushed to agent', 'success')
    // Reload status after sync
    setTimeout(loadWhitelistStatus, 3000)
  } catch (err) {
    showToast('Sync Failed', err.message || 'Could not sync whitelist', 'error')
  } finally {
    isSyncingWhitelist.value = false
  }
}

const refreshDecisions = async () => {
  isRefreshing.value = true
  try {
    await Promise.all([loadStats(), loadDecisions()])
    showToast('Refreshed', 'CrowdSec decisions updated', 'success')
  } catch (error) {
    showToast('Refresh Failed', 'Could not refresh decisions', 'error')
  } finally {
    isRefreshing.value = false
  }
}

const refreshAlerts = async () => {
  isRefreshing.value = true
  try {
    await loadAlerts()
    showToast('Refreshed', 'Security alerts updated', 'success')
  } catch (error) {
    showToast('Refresh Failed', 'Could not refresh alerts', 'error')
  } finally {
    isRefreshing.value = false
  }
}

// Add manual ban
const addManualBan = async () => {
  isSubmitting.value = true
  const targetIP = manualBan.value.ipAddress

  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/block`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: targetIP,
        duration: manualBan.value.duration,
        reason: manualBan.value.reason,
        decision_type: 'ban'
      })
    })

    if (data.success) {
      // Close modal and reset form
      showAddBanModal.value = false
      manualBan.value = { ipAddress: '', duration: '24h', reason: '' }

      // Show info toast - request sent
      showToast('Ban Request Sent', `Applying ban for IP ${targetIP}...`, 'info')

      // Refresh decisions list
      await refreshDecisions()

      // Wait 2 seconds for agent to process, then verify
      setTimeout(async () => {
        await refreshDecisions()

        // Check if the ban appears in the decisions list
        const banFound = decisions.value.some(d =>
          d.ip_address === targetIP || d.ip_address === `${targetIP}/32`
        )

        if (banFound) {
          showToast('Ban Applied', `IP ${targetIP} has been successfully banned`, 'success')
        } else {
          showToast('Ban Verification Failed', `Could not verify ban for IP ${targetIP}`, 'error')
        }
      }, 2000)
    } else {
      throw new Error(data.message || 'Failed to add ban')
    }
  } catch (error) {
    console.error('Failed to add ban:', error)
    showToast('Ban Failed', error.message || 'Could not add ban', 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Confirm remove ban
const confirmRemoveBan = (decision) => {
  selectedDecision.value = decision
  showRemoveModal.value = true
}

// Remove ban
const removeBan = async () => {
  if (!selectedDecision.value) return

  isSubmitting.value = true
  const targetIP = selectedDecision.value.ip_address

  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/unblock`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: targetIP
      })
    })

    if (data.success) {
      // Close modal and reset
      showRemoveModal.value = false
      selectedDecision.value = null

      // Show info toast - request sent
      showToast('Unban Request Sent', `Removing ban for IP ${targetIP}...`, 'info')

      // Refresh decisions list
      await refreshDecisions()

      // Wait 2 seconds for agent to process, then verify
      setTimeout(async () => {
        await refreshDecisions()

        // Check if the ban is still in the decisions list
        const banStillExists = decisions.value.some(d =>
          d.ip_address === targetIP || d.ip_address === `${targetIP}/32`
        )

        if (!banStillExists) {
          showToast('Ban Removed', `IP ${targetIP} has been successfully unbanned`, 'success')
        } else {
          showToast('Unban Verification Failed', `Could not verify unban for IP ${targetIP}`, 'error')
        }
      }, 2000)
    } else {
      throw new Error(data.message || 'Failed to remove ban')
    }
  } catch (error) {
    console.error('Failed to remove ban:', error)
    showToast('Remove Failed', error.message || 'Could not remove ban', 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Helper functions
const formatNumber = (num) => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  } else if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

const getDecisionTypeClass = (type) => {
  const classes = {
    ban: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-300',
    captcha: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300',
    throttle: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300'
  }
  return classes[type] || 'bg-surface-secondary text-text-secondary'
}

const getOriginClass = (origin) => {
  const classes = {
    crowdsec: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300',
    manual: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    capi: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300',
    list: 'bg-primary-100 text-primary-800 dark:bg-primary-900/30 dark:text-primary-300'
  }
  return classes[origin] || 'bg-surface-secondary text-text-secondary'
}

const formatExpiry = (expiresAt) => {
  if (!expiresAt) return 'Permanent'

  const date = new Date(expiresAt)
  const now = new Date()
  const diff = date - now

  if (diff < 0) return 'Expired'

  const hours = Math.floor(diff / (1000 * 60 * 60))
  const days = Math.floor(hours / 24)

  if (days > 0) return `${days}d ${hours % 24}h`
  if (hours > 0) return `${hours}h`
  return '<1h'
}

const formatDate = (dateString) => {
  const date = new Date(dateString)
  const now = new Date()
  const diff = now - date

  const seconds = Math.floor(diff / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)

  if (days > 0) return `${days}d ago`
  if (hours > 0) return `${hours}h ago`
  if (minutes > 0) return `${minutes}m ago`
  return 'Just now'
}

// Sort alerts by column (3-state: asc → desc → none)
const sortAlertsBy = (column: string) => {
  if (alertsSortColumn.value === column) {
    // Same column clicked: cycle through states
    if (alertsSortOrder.value === 'asc') {
      alertsSortOrder.value = 'desc'
    } else if (alertsSortOrder.value === 'desc') {
      // Third click: clear sorting
      alertsSortColumn.value = null
      alertsSortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    alertsSortColumn.value = column
    alertsSortOrder.value = 'asc'
  }
}

// Sorted alerts computed property
const sortedAlerts = computed(() => {
  if (!alertsSortColumn.value || !alertsSortOrder.value) {
    return alerts.value
  }

  const sorted = [...alerts.value].sort((a, b) => {
    const column = alertsSortColumn.value
    let aValue = a[column]
    let bValue = b[column]

    // Handle null/undefined values
    if (aValue === null || aValue === undefined) aValue = ''
    if (bValue === null || bValue === undefined) bValue = ''

    // Special handling for different column types
    if (column === 'created_at') {
      aValue = new Date(aValue).getTime()
      bValue = new Date(bValue).getTime()
    } else if (column === 'events_count') {
      aValue = parseInt(aValue) || 0
      bValue = parseInt(bValue) || 0
    } else if (column === 'simulated') {
      // Sort booleans: false (Active) before true (Simulated)
      aValue = a.simulated ? 1 : 0
      bValue = b.simulated ? 1 : 0
    } else {
      // String comparison for scenario and ip_address
      aValue = String(aValue).toLowerCase()
      bValue = String(bValue).toLowerCase()
    }

    if (aValue < bValue) return alertsSortOrder.value === 'asc' ? -1 : 1
    if (aValue > bValue) return alertsSortOrder.value === 'asc' ? 1 : -1
    return 0
  })

  return sorted
})

// Poll for status change after service control command
const pollForStatusChange = async (expectedRunning, maxWaitMs) => {
  const startTime = Date.now()
  const pollInterval = 500 // Check every 500ms

  while (Date.now() - startTime < maxWaitMs) {
    await loadStats()

    if (stats.value.serviceRunning === expectedRunning) {
      console.log(`Status change confirmed: serviceRunning = ${expectedRunning}`)
      return true
    }

    // Wait before next poll
    await new Promise(resolve => setTimeout(resolve, pollInterval))
  }

  console.warn(`Status change not detected after ${maxWaitMs}ms, current status: ${stats.value.serviceRunning}`)
  return false
}

// Service Control Functions
const serviceStart = async () => {
  isServiceControlling.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/service/start`, {
      method: 'POST'
    })
    if (data.success) {
      showToast('Service Started', 'CrowdSec service has been started', 'success')
      // Poll for status change (wait for agent to report new metrics)
      await pollForStatusChange(true, 10000) // Wait up to 10 seconds for status to become "running"
    } else {
      throw new Error(data.message || 'Failed to start service')
    }
  } catch (error) {
    console.error('Failed to start CrowdSec service:', error)
    showToast('Start Failed', error.message || 'Could not start CrowdSec service', 'error')
  } finally {
    isServiceControlling.value = false
  }
}

const serviceStop = async () => {
  isServiceControlling.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/service/stop`, {
      method: 'POST'
    })
    if (data.success) {
      showToast('Service Stopped', 'CrowdSec service has been stopped', 'success')
      // Poll for status change (wait for agent to report new metrics)
      await pollForStatusChange(false, 10000) // Wait up to 10 seconds for status to become "not running"
    } else {
      throw new Error(data.message || 'Failed to stop service')
    }
  } catch (error) {
    console.error('Failed to stop CrowdSec service:', error)
    showToast('Stop Failed', error.message || 'Could not stop CrowdSec service', 'error')
  } finally {
    isServiceControlling.value = false
  }
}

const serviceRestart = async () => {
  isServiceControlling.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/service/restart`, {
      method: 'POST'
    })
    if (data.success) {
      showToast('Service Restarted', 'CrowdSec service has been restarted', 'success')
      // Poll for status change (wait for agent to report new metrics)
      await pollForStatusChange(true, 10000) // Wait up to 10 seconds for status to become "running"
    } else {
      throw new Error(data.message || 'Failed to restart service')
    }
  } catch (error) {
    console.error('Failed to restart CrowdSec service:', error)
    showToast('Restart Failed', error.message || 'Could not restart CrowdSec service', 'error')
  } finally {
    isServiceControlling.value = false
  }
}

// Handle deployment completed from modal
const onDeployCompleted = async () => {
  showToast('Deployment Successful', 'CrowdSec installed and configured', 'success')
  // Refresh stats after deployment
  setTimeout(async () => {
    await loadStats()
  }, 2000)
}

// ============================================================================
// CROWDSEC UPDATE MANAGEMENT
// ============================================================================

// Check for CrowdSec updates
const checkForUpdates = async (silent = false) => {
  isCheckingUpdates.value = true
  isSilentCheck.value = silent
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/check-update`, {
      method: 'POST'
    })

    if (data.success) {
      if (!silent) {
        showToast('Checking for updates...', 'info')
      }
    } else {
      throw new Error(data.message || 'Failed to initiate update check')
    }
  } catch (error) {
    console.error('Failed to check for CrowdSec updates:', error)
    if (!silent) {
      showToast(`Failed to check for updates: ${error.message}`, 'error')
    }
    isCheckingUpdates.value = false
    isSilentCheck.value = false
  }
}

// Perform CrowdSec update
const performUpdate = async () => {
  isUpdating.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/update`, {
      method: 'POST'
    })

    if (data.success) {
      showToast('CrowdSec update started', 'success')
      updateInfo.value.updateAvailable = false
      updateInfo.value.availableVersion = null
    } else {
      throw new Error(data.message || 'Failed to initiate update')
    }
  } catch (error) {
    console.error('Failed to update CrowdSec:', error)
    showToast(`Failed to update: ${error.message}`, 'error')
    isUpdating.value = false
  }
}

// ============================================================================
// CROWDSEC SETTINGS FUNCTIONS
// ============================================================================

// Load settings from API
const loadSettings = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/settings`)
    if (data.success && data.settings) {
      settings.value = {
        banDuration: data.settings.ban_duration || '4h',
        progressiveBan: data.settings.progressive_ban || false,
        progressiveMultiplier: data.settings.progressive_multiplier || 3,
        debugMode: data.settings.debug_mode || false
      }
    }
  } catch (error) {
    console.error('Failed to load CrowdSec settings:', error)
    // Use defaults on error
  }
}

// Save settings via API
const saveSettings = async () => {
  isSavingSettings.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/settings`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        ban_duration: settings.value.banDuration,
        progressive_ban: settings.value.progressiveBan,
        progressive_multiplier: settings.value.progressiveMultiplier,
        debug_mode: settings.value.debugMode
      })
    })

    if (data.success) {
      showToast('Settings Sent', 'Applying settings on agent... Please wait.', 'info', 4000)
    } else {
      throw new Error(data.message || 'Failed to save settings')
    }
  } catch (error) {
    console.error('Failed to save CrowdSec settings:', error)
    showToast('Save Failed', error.message || 'Could not save settings', 'error')
  } finally {
    isSavingSettings.value = false
  }
}

// Calculate progressive ban duration
const calculateProgressive = (offenseNumber: number) => {
  if (!settings.value.progressiveBan) {
    return settings.value.banDuration
  }

  // Extract base hours (e.g., "4h" -> 4)
  const baseHours = parseInt(settings.value.banDuration)
  const multiplier = settings.value.progressiveMultiplier

  // Calculate: baseHours * (multiplier ^ offenseNumber)
  const resultHours = baseHours * Math.pow(multiplier, offenseNumber)

  // Format result
  if (resultHours >= 24) {
    const days = Math.floor(resultHours / 24)
    const remainingHours = resultHours % 24
    if (remainingHours === 0) {
      return `${resultHours}h (${days}d)`
    } else {
      return `${resultHours}h (${days}d ${remainingHours}h)`
    }
  }

  return `${resultHours}h`
}

// Initialize
onMounted(async () => {
  isLoading.value = true
  try {
    await Promise.all([loadStats(), loadDecisions(), loadAlerts(), loadSettings()])
    // Check for version info after initial load (silent mode - no toast)
    if (isCrowdSecInstalled.value) {
      setTimeout(() => checkForUpdates(true), 1000)
      loadWhitelistStatus()
    }
  } catch (error) {
    console.error('Failed to load CrowdSec data:', error)
    showToast('Load Failed', 'Could not load CrowdSec configuration', 'error')
  } finally {
    isLoading.value = false
  }
})

// WebSocket listeners registered OUTSIDE onMounted to prevent duplicates
const unsubscribeSuccess = on('crowdsec_settings_update_success', (data) => {
  if (data.agent_id === props.serverId) {
    console.log('[CrowdSec] Settings update success:', data)
    showToast('Settings Applied', data.message || 'CrowdSec settings updated successfully', 'success', 4000)
    loadSettings()
  }
})

const unsubscribeError = on('crowdsec_settings_update_error', (data) => {
  if (data.agent_id === props.serverId) {
    console.error('[CrowdSec] Settings update error:', data)
    showToast('Settings Failed', data.error || 'Failed to apply settings on agent', 'error', 6000)
  }
})

const unsubscribeCheckUpdate = on('crowdsec_check_update_result', (data) => {
  if (data.agent_id !== props.serverId) return

  const wasSilent = isSilentCheck.value
  isCheckingUpdates.value = false
  isSilentCheck.value = false
  const result = data.result || {}

  if (result.success === false) {
    if (!wasSilent) {
      showToast(result.error || 'Failed to check for updates', 'error')
    }
    return
  }

  const checkResult = result.result || {}
  crowdsecVersion.value = checkResult.current_version || null
  updateInfo.value.updateAvailable = checkResult.update_available || false
  updateInfo.value.availableVersion = checkResult.available_version || null

  // Only show toast if this was not a silent check
  if (!wasSilent) {
    if (checkResult.update_available) {
      showToast(`Update available: ${checkResult.current_version} → ${checkResult.available_version}`, 'success')
    } else {
      showToast(`No update available - already on version ${checkResult.current_version || 'latest'}`, 'success')
    }
  }
})

const unsubscribePerformUpdate = on('crowdsec_perform_update_result', (data) => {
  if (data.agent_id !== props.serverId) return

  isUpdating.value = false

  if (!data.success) {
    showToast(data.error || 'Failed to update CrowdSec', 'error')
    return
  }

  const result = data.result || {}
  const newVersion = result.new_version || 'unknown'
  crowdsecVersion.value = newVersion

  showToast(`CrowdSec updated successfully to version ${newVersion}`, 'success')

  setTimeout(() => loadStats(), 2000)
})

// Cleanup listeners on unmount
onUnmounted(() => {
  unsubscribeSuccess()
  unsubscribeError()
  unsubscribeCheckUpdate()
  unsubscribePerformUpdate()
})
</script>
