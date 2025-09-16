<template>
  <div class="page-container">
    <div class="page-header">
      <h1 class="page-title">Settings</h1>
      <p class="page-subtitle">Configure your system preferences and account settings</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-4 gap-6">
      <!-- Settings Navigation -->
      <div class="lg:col-span-1">
        <div class="card">
          <div class="card-content">
            <nav class="space-y-1">
              <button
                v-for="tab in settingsTabs"
                :key="tab.id"
                @click="activeTab = tab.id"
                :class="[
                  'w-full flex items-center px-3 py-2 text-sm rounded-md transition-colors text-left',
                  activeTab === tab.id
                    ? 'bg-primary-100 text-primary-700 border border-primary-200'
                    : 'text-text-secondary hover:text-text hover:bg-surface-secondary'
                ]"
              >
                <component :is="tab.icon" class="h-5 w-5 mr-3" />
                {{ tab.name }}
              </button>
            </nav>
          </div>
        </div>
      </div>

      <!-- Settings Content -->
      <div class="lg:col-span-3">
        <!-- General Settings -->
        <div v-if="activeTab === 'general'" class="card">
          <div class="card-header">
            <h2 class="card-title">General Settings</h2>
          </div>
          <div class="card-content space-y-6">
            <div class="setting-group">
              <label class="setting-label">Theme</label>
              <div class="flex items-center space-x-4">
                <button
                  @click="toggleTheme"
                  :class="[
                    'flex items-center space-x-2 px-3 py-2 rounded-md border transition-colors',
                    isDark
                      ? 'border-primary-300 bg-primary-50 text-primary-700'
                      : 'border-border hover:bg-surface-secondary'
                  ]"
                >
                  <MoonIcon v-if="!isDark" class="h-4 w-4" />
                  <SunIcon v-else class="h-4 w-4" />
                  <span>{{ isDark ? 'Dark Mode' : 'Light Mode' }}</span>
                </button>
              </div>
            </div>

            <div class="setting-group">
              <label class="setting-label">Language</label>
              <select class="form-select">
                <option value="en">English</option>
                <option value="de">Deutsch</option>
                <option value="fr">Français</option>
              </select>
            </div>

            <div class="setting-group">
              <label class="setting-label">Timezone</label>
              <select class="form-select">
                <option value="UTC">UTC</option>
                <option value="Europe/Berlin">Europe/Berlin</option>
                <option value="America/New_York">America/New_York</option>
              </select>
            </div>
          </div>
        </div>

        <!-- Account Settings -->
        <div v-if="activeTab === 'account'" class="card">
          <div class="card-header">
            <h2 class="card-title">Account Settings</h2>
          </div>
          <div class="card-content space-y-6">
            <div class="setting-group">
              <label class="setting-label">Full Name</label>
              <input type="text" class="form-input" :value="user?.firstName + ' ' + user?.lastName" />
            </div>

            <div class="setting-group">
              <label class="setting-label">Email Address</label>
              <input type="email" class="form-input" :value="user?.email" />
            </div>

            <div class="setting-group">
              <label class="setting-label">Username</label>
              <input type="text" class="form-input" :value="user?.username" />
            </div>

            <div class="setting-group">
              <label class="setting-label">Change Password</label>
              <button class="btn btn-secondary">Change Password</button>
            </div>
          </div>
        </div>

        <!-- Security Settings -->
        <div v-if="activeTab === 'security'" class="card">
          <div class="card-header">
            <h2 class="card-title">Security Settings</h2>
          </div>
          <div class="card-content space-y-6">
            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Two-Factor Authentication</label>
                  <p class="text-sm text-text-muted">Add an extra layer of security to your account</p>
                </div>
                <button class="btn btn-primary">Enable 2FA</button>
              </div>
            </div>

            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Login Notifications</label>
                  <p class="text-sm text-text-muted">Get notified when your account is accessed</p>
                </div>
                <input type="checkbox" checked class="toggle" />
              </div>
            </div>

            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Session Timeout</label>
                  <p class="text-sm text-text-muted">Automatically log out after inactivity</p>
                </div>
                <select class="form-select w-32">
                  <option value="30">30 minutes</option>
                  <option value="60">1 hour</option>
                  <option value="240">4 hours</option>
                  <option value="never">Never</option>
                </select>
              </div>
            </div>
          </div>
        </div>

        <!-- SSL Configuration -->
        <div v-if="activeTab === 'ssl'">
          <SSLConfiguration />
        </div>

        <!-- Notification Settings -->
        <div v-if="activeTab === 'notifications'" class="card">
          <div class="card-header">
            <h2 class="card-title">Notification Settings</h2>
          </div>
          <div class="card-content space-y-6">
            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Email Notifications</label>
                  <p class="text-sm text-text-muted">Receive notifications via email</p>
                </div>
                <input type="checkbox" checked class="toggle" />
              </div>
            </div>

            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Security Alerts</label>
                  <p class="text-sm text-text-muted">Get notified about security events</p>
                </div>
                <input type="checkbox" checked class="toggle" />
              </div>
            </div>

            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Server Status Updates</label>
                  <p class="text-sm text-text-muted">Notifications about server status changes</p>
                </div>
                <input type="checkbox" class="toggle" />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import {
  Cog6ToothIcon,
  UserIcon,
  ShieldCheckIcon,
  BellIcon,
  MoonIcon,
  SunIcon,
  LockClosedIcon
} from '@heroicons/vue/24/outline'
import SSLConfiguration from './settings/SSLConfiguration.vue'

const authStore = useAuthStore()
const { isDark, toggleTheme } = useTheme()

const user = authStore.user
const activeTab = ref('general')

const settingsTabs = [
  {
    id: 'general',
    name: 'General',
    icon: Cog6ToothIcon
  },
  {
    id: 'account',
    name: 'Account',
    icon: UserIcon
  },
  {
    id: 'security',
    name: 'Security',
    icon: ShieldCheckIcon
  },
  {
    id: 'ssl',
    name: 'SSL Configuration',
    icon: LockClosedIcon
  },
  {
    id: 'notifications',
    name: 'Notifications',
    icon: BellIcon
  }
]
</script>

<style scoped>
.setting-group {
  @apply border-b border-border pb-6 last:border-b-0 last:pb-0;
}

.setting-label {
  @apply block text-sm font-medium text-text mb-1;
}

.form-input {
  @apply block w-full px-3 py-2 border border-border rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 bg-background text-text;
}

.form-select {
  @apply block px-3 py-2 border border-border rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 bg-background text-text;
}

.toggle {
  @apply form-checkbox h-5 w-5 text-primary-600 rounded border-border focus:ring-primary-500;
}
</style>