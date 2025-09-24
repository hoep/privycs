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

          <form @submit.prevent="saveProfile" class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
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
                      v-model="profileForm.firstName"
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
                      v-model="profileForm.lastName"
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
                      v-model="profileForm.email"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

                <!-- Note: Username and Job Title not available in current database schema -->

              </div>
            </div>
            <div class="flex items-center justify-end gap-x-6 border-t border-border bg-surface-secondary px-4 py-4 sm:px-8">
              <button type="button" class="text-sm/6 font-semibold text-text hover:text-text-secondary">Cancel</button>
              <button type="submit" :disabled="isSaving" class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-text hover:bg-primary-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 disabled:opacity-50">
                {{ isSaving ? 'Saving...' : 'Save Changes' }}
              </button>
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
                    <select v-model="sessionTimeout" @change="saveSessionTimeout" class="col-start-1 row-start-1 w-full appearance-none rounded-md bg-background py-1.5 pr-8 pl-3 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="5" selected>5 minutes</option>
                      <option value="15">15 minutes</option>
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
                  <button
                    @click="showTimezoneModal = true"
                    type="button"
                    class="inline-flex items-center rounded-md bg-background px-3 py-2 text-sm font-semibold text-text border border-border hover:bg-surface-secondary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500"
                  >
                    <span class="truncate max-w-48">{{ settings.timezone || 'UTC' }}</span>
                    <ChevronDownIcon class="ml-2 h-4 w-4 text-text-secondary" />
                  </button>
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

    <!-- Timezone Modal -->
    <TimezoneModal
      :is-open="showTimezoneModal"
      :current-timezone="settings.timezone"
      @close="showTimezoneModal = false"
      @select="onTimezoneSelect"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import { useAvatar } from '@/composables/useAvatar'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import UserAvatar from '@/components/ui/UserAvatar.vue'
import TimezoneModal from '@/components/ui/TimezoneModal.vue'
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
const { addToast } = useToast()

const user = authStore.user
const activeTab = ref('profile')

// Profile form data
const profileForm = ref({
  firstName: user?.firstName || '',
  lastName: user?.lastName || '',
  email: user?.email || ''
})

// Settings state
const settings = ref({
  theme: 'system',
  language: 'en',
  date_format: 'YYYY-MM-DD',
  time_format: '24h',
  timezone: 'UTC',
  week_start: 'monday',
  session_timeout: 5,
  two_factor_enabled: false,
  login_notifications: true,
  email_notifications: {
    security_alerts: true,
    server_status: false,
    vpn_changes: false,
    maintenance: true,
    frequency: 'immediate'
  },
  desktop_notifications: true,
  sound_enabled: false,
  sidebar_collapsed: false,
  dashboard_layout: 'default',
  table_density: 'normal',
  items_per_page: 20,
  default_vpn_protocol: 'wireguard',
  auto_connect: false,
  kill_switch: false,
  telemetry_enabled: false,
  analytics_enabled: false
})

const isLoading = ref(false)
const isSaving = ref(false)

// Timezone modal state
const showTimezoneModal = ref(false)

// Session timeout setting (sync with settings)
const sessionTimeout = computed({
  get: () => settings.value.session_timeout?.toString() || '5',
  set: (value) => {
    const numValue = value === 'never' ? null : parseInt(value)
    settings.value.session_timeout = numValue
    saveSettings({ session_timeout: numValue })
  }
})

// Load user settings from API
const loadSettings = async () => {
  isLoading.value = true
  try {
    const response = await apiRequest('/api/v1/user/settings')
    const data = await response.json()
    
    if (data.success && data.settings) {
      // Merge API settings with defaults
      Object.assign(settings.value, data.settings)
      
      // Sync session timeout with localStorage for inactivity detector
      if (settings.value.session_timeout !== null) {
        localStorage.setItem('session-timeout', settings.value.session_timeout.toString())
      } else {
        localStorage.setItem('session-timeout', 'never')
      }
      
      // Restart inactivity timer with loaded timeout
      if (window.restartInactivityTimer) {
        window.restartInactivityTimer()
      }
    }
  } catch (error) {
    console.error('Failed to load settings:', error)
    addToast({
      type: 'error',
      title: 'Settings Load Error',
      message: 'Failed to load user settings. Using defaults.',
      duration: 5000
    })
  } finally {
    isLoading.value = false
  }
}

// Save settings to API (partial update)
const saveSettings = async (updates) => {
  try {
    const response = await apiRequest('/api/v1/user/settings', {
      method: 'PATCH',
      body: JSON.stringify(updates)
    })
    
    const data = await response.json()
    if (data.success) {
      // Update localStorage for session timeout if changed
      if (updates.session_timeout !== undefined) {
        if (updates.session_timeout !== null) {
          localStorage.setItem('session-timeout', updates.session_timeout.toString())
        } else {
          localStorage.setItem('session-timeout', 'never')
        }
        
        // Restart inactivity timer
        if (window.restartInactivityTimer) {
          window.restartInactivityTimer()
        }
      }
      
      addToast({
        type: 'success',
        title: 'Settings Saved',
        message: 'Your preferences have been updated.',
        duration: 3000
      })
    }
  } catch (error) {
    console.error('Failed to save settings:', error)
    addToast({
      type: 'error',
      title: 'Save Error',
      message: 'Failed to save settings. Please try again.',
      duration: 5000
    })
  }
}

// Save all settings (full update)
const saveAllSettings = async () => {
  isSaving.value = true
  try {
    const response = await apiRequest('/api/v1/user/settings', {
      method: 'PUT',
      body: JSON.stringify(settings.value)
    })
    
    const data = await response.json()
    if (data.success) {
      addToast({
        type: 'success',
        title: 'Settings Saved',
        message: 'All preferences have been updated successfully.',
        duration: 3000
      })
    }
  } catch (error) {
    console.error('Failed to save all settings:', error)
    addToast({
      type: 'error',
      title: 'Save Error',
      message: 'Failed to save settings. Please try again.',
      duration: 5000
    })
  } finally {
    isSaving.value = false
  }
}

// Timezone selection
const onTimezoneSelect = (timezone) => {
  settings.value.timezone = timezone
  saveSettings({ timezone })
}

// Load profile information from backend
const loadProfile = async () => {
  try {
    const response = await apiRequest('/api/v1/user/profile')
    const data = await response.json()
    
    if (data.success && data.profile) {
      // Update form with actual backend data
      profileForm.value.firstName = data.profile.firstName || data.profile.first_name || ''
      profileForm.value.lastName = data.profile.lastName || data.profile.last_name || ''
      profileForm.value.email = data.profile.email || ''
      
      // Also update auth store with fresh data
      const updatedUser = {
        ...authStore.user,
        firstName: data.profile.firstName || data.profile.first_name,
        lastName: data.profile.lastName || data.profile.last_name,
        first_name: data.profile.firstName || data.profile.first_name,
        last_name: data.profile.lastName || data.profile.last_name,
        email: data.profile.email
      }
      authStore.updateUser(updatedUser)
    }
  } catch (error) {
    console.error('Failed to load profile:', error)
    addToast({
      type: 'warning',
      title: 'Profile Load Warning',
      message: 'Could not load latest profile data. Using cached data.',
      duration: 3000
    })
  }
}

// Save profile information
const saveProfile = async () => {
  isSaving.value = true
  try {
    const response = await apiRequest('/api/v1/user/profile', {
      method: 'PUT',
      body: JSON.stringify(profileForm.value)
    })
    
    const data = await response.json()
    if (data.success) {
      // Update auth store with new user data (both formats for compatibility)
      const updatedUser = {
        ...authStore.user,
        firstName: profileForm.value.firstName,
        lastName: profileForm.value.lastName, 
        first_name: profileForm.value.firstName,
        last_name: profileForm.value.lastName,
        email: profileForm.value.email
      }
      authStore.updateUser(updatedUser)
      
      addToast({
        type: 'success',
        title: 'Profile Updated',
        message: 'Your profile information has been saved successfully.',
        duration: 3000
      })
    } else {
      addToast({
        type: 'error',
        title: 'Save Failed',
        message: data.message || 'Failed to save profile information.',
        duration: 5000
      })
    }
  } catch (error) {
    console.error('Failed to save profile:', error)
    addToast({
      type: 'error',
      title: 'Save Error',
      message: 'Failed to save profile information. Please try again.',
      duration: 5000
    })
  } finally {
    isSaving.value = false
  }
}

// Load settings and profile on component mount
import { onMounted } from 'vue'
onMounted(() => {
  loadSettings()
  loadProfile()
})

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