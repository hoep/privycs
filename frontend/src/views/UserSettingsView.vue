<template>
  <div class="min-h-screen bg-background">
    <!-- Header -->
    <div class="border-b border-border bg-surface">
      <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div class="py-6">
          <div class="md:flex md:items-center md:justify-between">
            <div class="min-w-0 flex-1">
              <h1 class="text-2xl font-bold leading-7 text-text sm:truncate sm:text-3xl">
                User Settings
              </h1>
              <p class="mt-1 text-sm text-text-secondary">
                Manage your personal account preferences and settings
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Horizontal Tabs -->
    <div class="border-b border-border bg-surface">
      <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <nav class="-mb-px flex space-x-8" aria-label="Tabs">
          <button
            v-for="tab in userTabs"
            :key="tab.id"
            @click="activeTab = tab.id"
            :class="[
              'group inline-flex items-center border-b-2 py-4 px-1 text-sm font-medium whitespace-nowrap',
              activeTab === tab.id
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:text-text hover:border-border-secondary'
            ]"
          >
            <component 
              :is="tab.icon" 
              :class="[
                'mr-2 h-5 w-5',
                activeTab === tab.id
                  ? 'text-primary-500 dark:text-primary-400'
                  : 'text-text-tertiary group-hover:text-text-secondary'
              ]" 
            />
            {{ tab.name }}
          </button>
        </nav>
      </div>
    </div>

    <!-- Content -->
    <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-8">
      <div class="divide-y divide-border">
        
        <!-- Profile Settings -->
        <div v-if="activeTab === 'profile'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">Profile Information</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">This information will be displayed publicly so be careful what you share.</p>
          </div>

          <form class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                
                <!-- Avatar Section -->
                <div class="col-span-full">
                  <label class="block text-sm/6 font-medium text-text">Photo</label>
                  <div class="mt-2 flex items-center gap-x-3">
                    <UserAvatar 
                      :first-name="user?.firstName" 
                      :last-name="user?.lastName" 
                      size="md"
                    />
                    <div class="flex gap-x-2">
                      <input 
                        ref="fileInput" 
                        type="file" 
                        accept="image/*" 
                        @change="handleFileSelect" 
                        class="hidden"
                      />
                      <button 
                        type="button" 
                        @click="$refs.fileInput.click()"
                        :disabled="isUploading"
                        class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-700 disabled:opacity-50"
                      >
                        <span v-if="isUploading">Uploading...</span>
                        <span v-else>{{ avatarUrl ? 'Change' : 'Upload' }}</span>
                      </button>
                      <button 
                        v-if="avatarUrl"
                        type="button" 
                        @click="handleRemoveAvatar"
                        class="rounded-md bg-surface-secondary px-3 py-2 text-sm font-semibold text-text border border-border hover:bg-surface-tertiary"
                      >
                        Remove
                      </button>
                    </div>
                  </div>
                  <p class="mt-1 text-xs text-text-secondary">JPG, PNG, GIF or WebP. Max size 5MB.</p>
                </div>

                <!-- First Name -->
                <div class="sm:col-span-3">
                  <label for="first-name" class="block text-sm/6 font-medium text-text">First name</label>
                  <div class="mt-2">
                    <input 
                      type="text" 
                      name="first-name" 
                      id="first-name" 
                      autocomplete="given-name" 
                      :value="user?.firstName"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

                <!-- Last Name -->
                <div class="sm:col-span-3">
                  <label for="last-name" class="block text-sm/6 font-medium text-text">Last name</label>
                  <div class="mt-2">
                    <input 
                      type="text" 
                      name="last-name" 
                      id="last-name" 
                      autocomplete="family-name" 
                      :value="user?.lastName"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

                <!-- Email -->
                <div class="sm:col-span-4">
                  <label for="email" class="block text-sm/6 font-medium text-text">Email address</label>
                  <div class="mt-2">
                    <input 
                      id="email" 
                      name="email" 
                      type="email" 
                      autocomplete="email" 
                      :value="user?.email"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

                <!-- Username -->
                <div class="sm:col-span-4">
                  <label for="username" class="block text-sm/6 font-medium text-text">Username</label>
                  <div class="mt-2">
                    <input 
                      type="text" 
                      name="username" 
                      id="username" 
                      :value="user?.username"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

                <!-- Job Title -->
                <div class="col-span-full">
                  <label for="job-title" class="block text-sm/6 font-medium text-text">Job Title</label>
                  <div class="mt-2">
                    <input 
                      type="text" 
                      name="job-title" 
                      id="job-title" 
                      placeholder="e.g. System Administrator"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

              </div>
            </div>
            <div class="flex items-center justify-end gap-x-6 border-t border-border bg-surface-secondary px-4 py-4 sm:px-8">
              <button type="button" class="text-sm/6 font-semibold text-text hover:text-text-secondary">Cancel</button>
              <button type="submit" class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-text hover:bg-primary-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500">Save Changes</button>
            </div>
          </form>
        </div>

        <!-- Security Settings -->
        <div v-if="activeTab === 'security'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">Security & Privacy</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure security settings and privacy preferences for your account.</p>
          </div>

          <form class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="max-w-2xl space-y-8">
                
                <!-- Change Password -->
                <div>
                  <h3 class="text-sm/6 font-semibold text-text">Change Password</h3>
                  <div class="mt-4 space-y-4">
                    <div>
                      <label for="current-password" class="block text-sm/6 font-medium text-text">Current password</label>
                      <div class="mt-2">
                        <input 
                          type="password" 
                          name="current-password" 
                          id="current-password"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>
                    <div>
                      <label for="new-password" class="block text-sm/6 font-medium text-text">New password</label>
                      <div class="mt-2">
                        <input 
                          type="password" 
                          name="new-password" 
                          id="new-password"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>
                    <div>
                      <label for="confirm-password" class="block text-sm/6 font-medium text-text">Confirm new password</label>
                      <div class="mt-2">
                        <input 
                          type="password" 
                          name="confirm-password" 
                          id="confirm-password"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Two-Factor Authentication -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-text">Two-Factor Authentication</h3>
                    <p class="text-sm/6 text-text-secondary">Add an extra layer of security to your account</p>
                  </div>
                  <button type="button" class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-text hover:bg-primary-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500">Enable 2FA</button>
                </div>

                <!-- Session Settings -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-text">Session Timeout</h3>
                    <p class="text-sm/6 text-text-secondary">Automatically log out after inactivity</p>
                  </div>
                  <div class="grid grid-cols-1">
                    <select class="col-start-1 row-start-1 w-full appearance-none rounded-md bg-background py-1.5 pr-8 pl-3 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="30">30 minutes</option>
                      <option value="60">1 hour</option>
                      <option value="240">4 hours</option>
                      <option value="480">8 hours</option>
                      <option value="never">Never</option>
                    </select>
                    <ChevronDownIcon class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-text-secondary sm:size-4" aria-hidden="true" />
                  </div>
                </div>

              </div>
            </div>
            <div class="flex items-center justify-end gap-x-6 border-t border-border bg-surface-secondary px-4 py-4 sm:px-8">
              <button type="button" class="text-sm/6 font-semibold text-text hover:text-text-secondary">Cancel</button>
              <button type="submit" class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-text hover:bg-primary-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500">Update Security Settings</button>
            </div>
          </form>
        </div>

        <!-- Preferences -->
        <div v-if="activeTab === 'preferences'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">Display & Preferences</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure display settings and user preferences for optimal experience.</p>
          </div>

          <form class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="max-w-2xl space-y-8">
                
                <!-- Theme -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-text">Theme</h3>
                    <p class="text-sm/6 text-text-secondary">Choose your preferred color scheme</p>
                  </div>
                  <button
                    @click="toggleTheme"
                    type="button"
                    :class="[
                      'flex items-center space-x-2 rounded-md border px-3 py-2 text-sm font-semibold transition-colors',
                      isDark
                        ? 'border-primary-500 bg-primary-500/10 text-primary-400'
                        : 'border-border bg-background text-text hover:bg-white/10'
                    ]"
                  >
                    <MoonIcon v-if="!isDark" class="h-4 w-4" />
                    <SunIcon v-else class="h-4 w-4" />
                    <span>{{ isDark ? 'Dark Mode' : 'Light Mode' }}</span>
                  </button>
                </div>

                <!-- Language -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-text">Language</h3>
                    <p class="text-sm/6 text-text-secondary">Select your preferred language</p>
                  </div>
                  <div class="grid grid-cols-1">
                    <select class="col-start-1 row-start-1 w-full appearance-none rounded-md bg-background py-1.5 pr-8 pl-3 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="en">English</option>
                      <option value="de">Deutsch</option>
                      <option value="fr">Français</option>
                      <option value="es">Español</option>
                    </select>
                    <ChevronDownIcon class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-text-secondary sm:size-4" aria-hidden="true" />
                  </div>
                </div>

                <!-- Timezone -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-text">Timezone</h3>
                    <p class="text-sm/6 text-text-secondary">Set your local timezone</p>
                  </div>
                  <div class="grid grid-cols-1">
                    <select class="col-start-1 row-start-1 w-full appearance-none rounded-md bg-background py-1.5 pr-8 pl-3 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="UTC">UTC</option>
                      <option value="Europe/Berlin">Europe/Berlin (CET)</option>
                      <option value="Europe/London">Europe/London (GMT)</option>
                      <option value="America/New_York">America/New_York (EST)</option>
                      <option value="America/Los_Angeles">America/Los_Angeles (PST)</option>
                      <option value="Asia/Tokyo">Asia/Tokyo (JST)</option>
                    </select>
                    <ChevronDownIcon class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-text-secondary sm:size-4" aria-hidden="true" />
                  </div>
                </div>

                <!-- Date Format -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-text">Date Format</h3>
                    <p class="text-sm/6 text-text-secondary">Choose date display format</p>
                  </div>
                  <div class="grid grid-cols-1">
                    <select class="col-start-1 row-start-1 w-full appearance-none rounded-md bg-background py-1.5 pr-8 pl-3 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="MM/DD/YYYY">MM/DD/YYYY (US)</option>
                      <option value="DD/MM/YYYY">DD/MM/YYYY (EU)</option>
                      <option value="YYYY-MM-DD">YYYY-MM-DD (ISO)</option>
                    </select>
                    <ChevronDownIcon class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-text-secondary sm:size-4" aria-hidden="true" />
                  </div>
                </div>

              </div>
            </div>
            <div class="flex items-center justify-end gap-x-6 border-t border-border bg-surface-secondary px-4 py-4 sm:px-8">
              <button type="button" class="text-sm/6 font-semibold text-text hover:text-text-secondary">Cancel</button>
              <button type="submit" class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-text hover:bg-primary-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500">Save Preferences</button>
            </div>
          </form>
        </div>

        <!-- Notifications -->
        <div v-if="activeTab === 'notifications'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">Notification Preferences</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">We'll always let you know about important changes, but you pick what else you want to hear about.</p>
          </div>

          <form class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="max-w-2xl space-y-10">
                
                <!-- Email Notifications -->
                <fieldset>
                  <legend class="text-sm/6 font-semibold text-text">By Email</legend>
                  <div class="mt-6 space-y-6">
                    <div class="flex gap-3">
                      <div class="flex h-6 shrink-0 items-center">
                        <div class="group grid size-4 grid-cols-1">
                          <input id="security-alerts" name="security-alerts" type="checkbox" checked class="col-start-1 row-start-1 appearance-none rounded-sm border border-border bg-background checked:border-primary-500 checked:bg-primary-600 indeterminate:border-primary-500 indeterminate:bg-primary-600 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 disabled:border-border disabled:bg-surface-secondary disabled:checked:bg-surface-secondary forced-colors:appearance-auto" />
                          <svg class="pointer-events-none col-start-1 row-start-1 size-3.5 self-center justify-self-center stroke-white group-has-disabled:stroke-text-tertiary" viewBox="0 0 14 14" fill="none">
                            <path class="opacity-0 group-has-checked:opacity-100" d="M3 8L6 11L11 3.5" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                          </svg>
                        </div>
                      </div>
                      <div class="text-sm/6">
                        <label for="security-alerts" class="font-medium text-text">Security Alerts</label>
                        <p class="text-text-secondary">Important security events and login attempts</p>
                      </div>
                    </div>
                    
                    <div class="flex gap-3">
                      <div class="flex h-6 shrink-0 items-center">
                        <div class="group grid size-4 grid-cols-1">
                          <input id="server-status" name="server-status" type="checkbox" class="col-start-1 row-start-1 appearance-none rounded-sm border border-border bg-background checked:border-primary-500 checked:bg-primary-600 indeterminate:border-primary-500 indeterminate:bg-primary-600 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 disabled:border-border disabled:bg-surface-secondary disabled:checked:bg-surface-secondary forced-colors:appearance-auto" />
                          <svg class="pointer-events-none col-start-1 row-start-1 size-3.5 self-center justify-self-center stroke-white group-has-disabled:stroke-text-tertiary" viewBox="0 0 14 14" fill="none">
                            <path class="opacity-0 group-has-checked:opacity-100" d="M3 8L6 11L11 3.5" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                          </svg>
                        </div>
                      </div>
                      <div class="text-sm/6">
                        <label for="server-status" class="font-medium text-text">Server Status Updates</label>
                        <p class="text-text-secondary">Notifications when servers go online/offline</p>
                      </div>
                    </div>

                    <div class="flex gap-3">
                      <div class="flex h-6 shrink-0 items-center">
                        <div class="group grid size-4 grid-cols-1">
                          <input id="vpn-changes" name="vpn-changes" type="checkbox" class="col-start-1 row-start-1 appearance-none rounded-sm border border-border bg-background checked:border-primary-500 checked:bg-primary-600 indeterminate:border-primary-500 indeterminate:bg-primary-600 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 disabled:border-border disabled:bg-surface-secondary disabled:checked:bg-surface-secondary forced-colors:appearance-auto" />
                          <svg class="pointer-events-none col-start-1 row-start-1 size-3.5 self-center justify-self-center stroke-white group-has-disabled:stroke-text-tertiary" viewBox="0 0 14 14" fill="none">
                            <path class="opacity-0 group-has-checked:opacity-100" d="M3 8L6 11L11 3.5" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                          </svg>
                        </div>
                      </div>
                      <div class="text-sm/6">
                        <label for="vpn-changes" class="font-medium text-text">VPN Connection Changes</label>
                        <p class="text-text-secondary">Get notified about VPN peer connections/disconnections</p>
                      </div>
                    </div>

                    <div class="flex gap-3">
                      <div class="flex h-6 shrink-0 items-center">
                        <div class="group grid size-4 grid-cols-1">
                          <input id="maintenance" name="maintenance" type="checkbox" checked class="col-start-1 row-start-1 appearance-none rounded-sm border border-border bg-background checked:border-primary-500 checked:bg-primary-600 indeterminate:border-primary-500 indeterminate:bg-primary-600 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 disabled:border-border disabled:bg-surface-secondary disabled:checked:bg-surface-secondary forced-colors:appearance-auto" />
                          <svg class="pointer-events-none col-start-1 row-start-1 size-3.5 self-center justify-self-center stroke-white group-has-disabled:stroke-text-tertiary" viewBox="0 0 14 14" fill="none">
                            <path class="opacity-0 group-has-checked:opacity-100" d="M3 8L6 11L11 3.5" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                          </svg>
                        </div>
                      </div>
                      <div class="text-sm/6">
                        <label for="maintenance" class="font-medium text-text">System Maintenance</label>
                        <p class="text-text-secondary">Scheduled maintenance and system updates</p>
                      </div>
                    </div>
                  </div>
                </fieldset>

                <!-- Email Frequency -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-text">Email Frequency</h3>
                    <p class="text-sm/6 text-text-secondary">How often you receive email notifications</p>
                  </div>
                  <div class="grid grid-cols-1">
                    <select class="col-start-1 row-start-1 w-full appearance-none rounded-md bg-background py-1.5 pr-8 pl-3 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="immediate">Immediate</option>
                      <option value="hourly">Hourly Digest</option>
                      <option value="daily">Daily Digest</option>
                      <option value="weekly">Weekly Digest</option>
                    </select>
                    <ChevronDownIcon class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-text-secondary sm:size-4" aria-hidden="true" />
                  </div>
                </div>

              </div>
            </div>
            <div class="flex items-center justify-end gap-x-6 border-t border-border bg-surface-secondary px-4 py-4 sm:px-8">
              <button type="button" class="text-sm/6 font-semibold text-text hover:text-text-secondary">Cancel</button>
              <button type="submit" class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-text hover:bg-primary-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500">Save Notification Settings</button>
            </div>
          </form>
        </div>

      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import { useAvatar } from '@/composables/useAvatar'
import UserAvatar from '@/components/ui/UserAvatar.vue'
import {
  UserIcon,
  ShieldCheckIcon,
  BellIcon,
  MoonIcon,
  SunIcon,
  Cog6ToothIcon
} from '@heroicons/vue/24/outline'
import { ChevronDownIcon } from '@heroicons/vue/16/solid'

const authStore = useAuthStore()
const { isDark, toggleTheme } = useTheme()
const { uploadAvatar, removeAvatar, getAvatarUrl, isUploading } = useAvatar()

const user = authStore.user
const activeTab = ref('profile')

const userInitials = computed(() => {
  if (!user) return 'U'
  const firstName = user.firstName || ''
  const lastName = user.lastName || ''
  return (firstName.charAt(0) + lastName.charAt(0)).toUpperCase()
})

const avatarUrl = computed(() => getAvatarUrl())

// Avatar upload handler
const handleFileSelect = async (event) => {
  const file = event.target.files[0]
  if (file) {
    await uploadAvatar(file)
    // Clear the input so the same file can be selected again
    event.target.value = ''
  }
}

// Avatar removal handler  
const handleRemoveAvatar = async () => {
  await removeAvatar()
}

const userTabs = [
  {
    id: 'profile',
    name: 'Profile',
    icon: UserIcon
  },
  {
    id: 'security',
    name: 'Security',
    icon: ShieldCheckIcon
  },
  {
    id: 'preferences',
    name: 'Preferences',
    icon: Cog6ToothIcon
  },
  {
    id: 'notifications',
    name: 'Notifications',
    icon: BellIcon
  }
]
</script>