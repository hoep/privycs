<template>
  <div class="min-h-screen bg-background">
    <!-- Header -->
    <div class="border-b border-border bg-surface">
      <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div class="py-6">
          <div class="md:flex md:items-center md:justify-between">
            <div class="min-w-0 flex-1">
              <h1 class="text-2xl font-bold leading-7 text-text sm:truncate sm:text-3xl">
                Settings
              </h1>
              <p class="mt-1 text-sm text-text-secondary">
                Configure your account, email, security, and system settings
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
            v-for="tab in settingsTabs"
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
        
        <!-- General Settings -->
        <div v-if="activeTab === 'general'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">General Settings</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure basic application preferences and display settings.</p>
          </div>

          <div class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                
                <!-- Theme Toggle -->
                <div class="col-span-full">
                  <label class="block text-sm/6 font-medium text-text mb-4">Theme</label>
                  <div class="flex items-center space-x-4">
                    <button
                      @click="toggleTheme"
                      :class="[
                        'flex items-center space-x-2 px-4 py-2 rounded-md border transition-colors',
                        isDark
                          ? 'border-primary-300 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                          : 'border-border hover:bg-surface-secondary'
                      ]"
                    >
                      <MoonIcon v-if="!isDark" class="h-4 w-4" />
                      <SunIcon v-else class="h-4 w-4" />
                      <span>{{ isDark ? 'Dark Mode' : 'Light Mode' }}</span>
                    </button>
                  </div>
                </div>

                <!-- Language -->
                <div class="sm:col-span-3">
                  <label for="language" class="block text-sm/6 font-medium text-text">Language</label>
                  <div class="mt-2">
                    <select 
                      id="language" 
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                    >
                      <option value="en">English</option>
                      <option value="de">Deutsch</option>
                      <option value="fr">Français</option>
                    </select>
                  </div>
                </div>

                <!-- Timezone -->
                <div class="sm:col-span-3">
                  <label for="timezone" class="block text-sm/6 font-medium text-text">Timezone</label>
                  <div class="mt-2">
                    <select 
                      id="timezone" 
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                    >
                      <option value="UTC">UTC</option>
                      <option value="Europe/Berlin">Europe/Berlin</option>
                      <option value="America/New_York">America/New_York</option>
                    </select>
                  </div>
                </div>

              </div>
            </div>
          </div>
        </div>

        <!-- Account Settings -->
        <div v-if="activeTab === 'account'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">Account Settings</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">Manage your account information and security settings.</p>
          </div>

          <div class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                
                <!-- Full Name -->
                <div class="col-span-full">
                  <label for="fullname" class="block text-sm/6 font-medium text-text">Full Name</label>
                  <div class="mt-2">
                    <input 
                      type="text" 
                      id="fullname" 
                      :value="user?.firstName + ' ' + user?.lastName"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

                <!-- Email -->
                <div class="col-span-full">
                  <label for="email" class="block text-sm/6 font-medium text-text">Email Address</label>
                  <div class="mt-2">
                    <input 
                      type="email" 
                      id="email" 
                      :value="user?.email"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

                <!-- Username -->
                <div class="col-span-full">
                  <label for="username" class="block text-sm/6 font-medium text-text">Username</label>
                  <div class="mt-2">
                    <input 
                      type="text" 
                      id="username" 
                      :value="user?.username"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

                <!-- Change Password -->
                <div class="col-span-full">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="block text-sm/6 font-medium text-text">Change Password</label>
                      <p class="mt-1 text-sm/6 text-text-secondary">Update your account password</p>
                    </div>
                    <button class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700">Change Password</button>
                  </div>
                </div>

              </div>
            </div>
          </div>
        </div>

        <!-- Email Settings -->
        <div v-if="activeTab === 'email'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">Email Settings</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure SMTP settings for system notifications and email delivery.</p>
          </div>

          <div class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                
                <!-- Enable Email -->
                <div class="col-span-full">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="block text-sm/6 font-medium text-text">Enable Email Notifications</label>
                      <p class="mt-1 text-sm/6 text-text-secondary">Send system notifications via email</p>
                    </div>
                    <label class="relative inline-flex items-center cursor-pointer">
                      <input
                        type="checkbox"
                        v-model="smtpConfig.enabled"
                        class="sr-only peer"
                      />
                      <div class="w-11 h-6 bg-border peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-border after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
                    </label>
                  </div>
                </div>

                <div v-if="smtpConfig.enabled" class="col-span-full space-y-6">
                  <!-- SMTP Server -->
                  <div>
                    <label class="block text-sm/6 font-medium text-text mb-4">SMTP Server</label>
                    <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                      <div class="md:col-span-2">
                        <input
                          type="text"
                          v-model="smtpConfig.host"
                          placeholder="smtp.gmail.com"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                        />
                        <p class="text-xs text-text-secondary mt-1">SMTP server hostname</p>
                      </div>
                      <div>
                        <input
                          type="number"
                          v-model="smtpConfig.port"
                          placeholder="587"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                        />
                        <p class="text-xs text-text-secondary mt-1">Port (587, 465, 25)</p>
                      </div>
                    </div>
                  </div>

                  <!-- Authentication -->
                  <div>
                    <label class="block text-sm/6 font-medium text-text mb-4">Authentication</label>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div>
                        <input
                          type="text"
                          v-model="smtpConfig.username"
                          placeholder="your-email@gmail.com"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                        />
                        <p class="text-xs text-text-secondary mt-1">Username/Email</p>
                      </div>
                      <div>
                        <input
                          type="password"
                          v-model="smtpConfig.password"
                          placeholder="••••••••••••••••"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                        />
                        <p class="text-xs text-text-secondary mt-1">Password/App Password</p>
                      </div>
                    </div>
                  </div>

                  <!-- Encryption -->
                  <div>
                    <label class="block text-sm/6 font-medium text-text mb-2">Encryption</label>
                    <select v-model="smtpConfig.encryption" class="block w-40 rounded-md bg-background px-3 py-1.5 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="TLS">TLS</option>
                      <option value="SSL">SSL</option>
                      <option value="NONE">None</option>
                    </select>
                    <p class="text-xs text-text-secondary mt-1">Connection encryption method</p>
                  </div>

                  <!-- From Address -->
                  <div>
                    <label class="block text-sm/6 font-medium text-text mb-4">From Address</label>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div>
                        <input
                          type="email"
                          v-model="smtpConfig.fromEmail"
                          placeholder="noreply@privycs.com"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                        />
                        <p class="text-xs text-text-secondary mt-1">From email address</p>
                      </div>
                      <div>
                        <input
                          type="text"
                          v-model="smtpConfig.fromName"
                          placeholder="Privycs System"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                        />
                        <p class="text-xs text-text-secondary mt-1">From display name</p>
                      </div>
                    </div>
                  </div>

                  <!-- Status Message -->
                  <div v-if="smtpMessage">
                    <div
                      :class="[
                        'p-4 rounded-md',
                        smtpMessageType === 'success'
                          ? 'bg-green-50 dark:bg-green-900/20 text-green-800 dark:text-green-200 border border-green-200 dark:border-green-800'
                          : 'bg-red-50 dark:bg-red-900/20 text-red-800 dark:text-red-200 border border-red-200 dark:border-red-800'
                      ]"
                    >
                      {{ smtpMessage }}
                    </div>
                  </div>

                  <!-- Action Buttons -->
                  <div>
                    <div class="flex space-x-3">
                      <button
                        @click="testSmtpConfiguration"
                        :disabled="smtpTestLoading || !smtpConfig.host || !smtpConfig.username"
                        class="rounded-md bg-gray-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-gray-700 disabled:opacity-50"
                      >
                        <svg
                          v-if="smtpTestLoading"
                          class="animate-spin -ml-1 mr-2 h-4 w-4 inline"
                          xmlns="http://www.w3.org/2000/svg"
                          fill="none"
                          viewBox="0 0 24 24"
                        >
                          <circle
                            class="opacity-25"
                            cx="12"
                            cy="12"
                            r="10"
                            stroke="currentColor"
                            stroke-width="4"
                          ></circle>
                          <path
                            class="opacity-75"
                            fill="currentColor"
                            d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                          ></path>
                        </svg>
                        {{ smtpTestLoading ? 'Testing...' : 'Test Configuration' }}
                      </button>
                      <button
                        @click="saveSmtpConfiguration"
                        :disabled="smtpLoading"
                        class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 disabled:opacity-50"
                      >
                        <svg
                          v-if="smtpLoading"
                          class="animate-spin -ml-1 mr-2 h-4 w-4 inline"
                          xmlns="http://www.w3.org/2000/svg"
                          fill="none"
                          viewBox="0 0 24 24"
                        >
                          <circle
                            class="opacity-25"
                            cx="12"
                            cy="12"
                            r="10"
                            stroke="currentColor"
                            stroke-width="4"
                          ></circle>
                          <path
                            class="opacity-75"
                            fill="currentColor"
                            d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                          ></path>
                        </svg>
                        {{ smtpLoading ? 'Saving...' : 'Save Configuration' }}
                      </button>
                    </div>
                  </div>
                </div>

              </div>
            </div>
          </div>
        </div>

        <!-- SSL Configuration -->
        <div v-if="activeTab === 'ssl'" class="py-10">
          <SSLConfiguration />
        </div>

        <!-- System Configuration -->
        <div v-if="activeTab === 'system'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">System Configuration</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure basic system settings and preferences from privycs.json configuration file.</p>
          </div>

          <form @submit.prevent="saveSystemSettings" class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                
                <!-- Environment -->
                <div class="sm:col-span-3">
                  <label for="environment" class="block text-sm/6 font-medium text-text">Environment</label>
                  <div class="mt-2">
                    <select 
                      id="environment" 
                      name="environment" 
                      v-model="systemConfig.environment"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                    >
                      <option value="development">Development</option>
                      <option value="staging">Staging</option>
                      <option value="production">Production</option>
                    </select>
                  </div>
                </div>

                <!-- Hostname -->
                <div class="sm:col-span-3">
                  <label for="hostname" class="block text-sm/6 font-medium text-text">Hostname</label>
                  <div class="mt-2">
                    <input 
                      type="text" 
                      name="hostname" 
                      id="hostname" 
                      v-model="systemConfig.system_config.hostname"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

                <!-- Domain -->
                <div class="sm:col-span-3">
                  <label for="domain" class="block text-sm/6 font-medium text-text">Domain</label>
                  <div class="mt-2">
                    <input 
                      type="text" 
                      name="domain" 
                      id="domain" 
                      v-model="systemConfig.system_config.domain"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

                <!-- Production Domain -->
                <div class="sm:col-span-3">
                  <label for="production_domain" class="block text-sm/6 font-medium text-text">Production Domain</label>
                  <div class="mt-2">
                    <input 
                      type="text" 
                      name="production_domain" 
                      id="production_domain" 
                      v-model="systemConfig.system_config.production_domain"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                    />
                  </div>
                </div>

              </div>
            </div>
            <div class="flex items-center justify-end gap-x-6 border-t border-border px-4 py-4 sm:px-8">
              <button 
                type="submit" 
                :disabled="isSaving"
                class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 disabled:opacity-50"
              >
                {{ isSaving ? 'Saving...' : 'Save System Settings' }}
              </button>
            </div>
          </form>
        </div>

        <!-- Security Configuration -->
        <div v-if="activeTab === 'security'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">Security Configuration</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure security settings and policies.</p>
          </div>

          <div class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                
                <!-- Two-Factor Authentication -->
                <div class="col-span-full">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="block text-sm/6 font-medium text-text">Two-Factor Authentication</label>
                      <p class="mt-1 text-sm/6 text-text-secondary">Add an extra layer of security to your account</p>
                    </div>
                    <button class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700">Enable 2FA</button>
                  </div>
                </div>

                <!-- Login Notifications -->
                <div class="col-span-full">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="block text-sm/6 font-medium text-text">Login Notifications</label>
                      <p class="mt-1 text-sm/6 text-text-secondary">Get notified when your account is accessed</p>
                    </div>
                    <input type="checkbox" checked class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500" />
                  </div>
                </div>

                <!-- Session Timeout -->
                <div class="col-span-full">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="block text-sm/6 font-medium text-text">Session Timeout</label>
                      <p class="mt-1 text-sm/6 text-text-secondary">Automatically log out after inactivity</p>
                    </div>
                    <select class="block w-32 rounded-md bg-background px-3 py-1.5 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="30">30 minutes</option>
                      <option value="60">1 hour</option>
                      <option value="240">4 hours</option>
                      <option value="never">Never</option>
                    </select>
                  </div>
                </div>

              </div>
            </div>
          </div>
        </div>

        <!-- Notifications Settings -->
        <div v-if="activeTab === 'notifications'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">Notification Settings</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure how and when you receive notifications.</p>
          </div>

          <div class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                
                <!-- Email Notifications -->
                <div class="col-span-full">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="block text-sm/6 font-medium text-text">Email Notifications</label>
                      <p class="mt-1 text-sm/6 text-text-secondary">Receive notifications via email</p>
                    </div>
                    <input type="checkbox" checked class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500" />
                  </div>
                </div>

                <!-- Security Alerts -->
                <div class="col-span-full">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="block text-sm/6 font-medium text-text">Security Alerts</label>
                      <p class="mt-1 text-sm/6 text-text-secondary">Get notified about security events</p>
                    </div>
                    <input type="checkbox" checked class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500" />
                  </div>
                </div>

                <!-- Server Status Updates -->
                <div class="col-span-full">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="block text-sm/6 font-medium text-text">Server Status Updates</label>
                      <p class="mt-1 text-sm/6 text-text-secondary">Notifications about server status changes</p>
                    </div>
                    <input type="checkbox" class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500" />
                  </div>
                </div>

              </div>
            </div>
          </div>
        </div>

      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import {
  Cog6ToothIcon,
  UserIcon,
  ShieldCheckIcon,
  BellIcon,
  MoonIcon,
  SunIcon,
  LockClosedIcon,
  EnvelopeIcon
} from '@heroicons/vue/24/outline'
import SSLConfiguration from './settings/SSLConfiguration.vue'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import { apiRequest, buildApiUrl } from '@/config/api'
import axios from 'axios'

const { showToast } = useToast()
const authStore = useAuthStore()
const { isDark, toggleTheme } = useTheme()
const user = authStore.user

const activeTab = ref('security')

// System configuration from privycs.json
const systemConfig = ref({
  environment: 'production',
  system_config: {
    hostname: '',
    domain: '',
    production_domain: ''
  }
})

// SMTP Configuration
const smtpConfig = reactive({
  enabled: false,
  host: '',
  port: 587,
  username: '',
  password: '',
  encryption: 'TLS',
  fromEmail: '',
  fromName: ''
})

const smtpLoading = ref(false)
const smtpTestLoading = ref(false)
const smtpMessage = ref('')
const smtpMessageType = ref('')

// Loading state
const isLoading = ref(false)
const isSaving = ref(false)

const settingsTabs = [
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
    id: 'system',
    name: 'System Configuration',
    icon: Cog6ToothIcon
  },
  {
    id: 'notifications',
    name: 'Notifications',
    icon: BellIcon
  }
]

// Load SMTP configuration
const loadSmtpConfiguration = async () => {
  try {
    const data = await apiRequest('/api/v1/email/config')
    if (data.success && data.config) {
      Object.assign(smtpConfig, data.config)
    }
  } catch (error) {
    console.error('Failed to load SMTP configuration:', error)
  }
}

const saveSmtpConfiguration = async () => {
  smtpLoading.value = true
  smtpMessage.value = ''
  
  try {
    const data = await apiRequest('/api/v1/email/config', {
      method: 'POST',
      body: JSON.stringify(smtpConfig)
    })
    if (data.success) {
      smtpMessage.value = 'SMTP configuration saved successfully'
      smtpMessageType.value = 'success'
    } else {
      throw new Error(data.message || 'Failed to save configuration')
    }
  } catch (error) {
    smtpMessage.value = error.message || 'Failed to save SMTP configuration'
    smtpMessageType.value = 'error'
  } finally {
    smtpLoading.value = false
    setTimeout(() => {
      smtpMessage.value = ''
    }, 5000)
  }
}

const testSmtpConfiguration = async () => {
  smtpTestLoading.value = true
  smtpMessage.value = ''
  
  try {
    const response = await fetch(buildApiUrl('/api/v1/email/test'), {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${localStorage.getItem('auth-token')}`
      },
      body: JSON.stringify(smtpConfig)
    })
    
    const data = data
    
    if (response.ok && data.success) {
      smtpMessage.value = 'Test email sent successfully! Check your inbox.'
      smtpMessageType.value = 'success'
    } else {
      // Extract the actual error message from the backend response
      const errorMessage = data.error || data.message || `HTTP ${response.status}: ${response.statusText}`
      smtpMessage.value = errorMessage
      smtpMessageType.value = 'error'
    }
  } catch (error) {
    smtpMessage.value = error.message || 'SMTP test failed'
    smtpMessageType.value = 'error'
  } finally {
    smtpTestLoading.value = false
    setTimeout(() => {
      smtpMessage.value = ''
    }, 5000)
  }
}

// Load configuration from privycs.json
const loadConfiguration = async () => {
  isLoading.value = true
  try {
    const data = await apiRequest('/api/v1/config/privycs')
    if (data.success) {
      Object.assign(systemConfig.value, data.config)
    }
  } catch (error) {
    console.warn('Could not load privycs.json configuration:', error)
  } finally {
    isLoading.value = false
  }
}

// Save system settings
const saveSystemSettings = async () => {
  isSaving.value = true
  try {
    const data = await apiRequest('/api/v1/config/privycs/system', {
      method: 'POST',
      body: JSON.stringify({
        environment: systemConfig.value.environment,
        system_config: systemConfig.value.system_config
      })
    })
    if (data.success) {
      showToast('System settings saved', 'System configuration has been saved successfully', 'success')
    } else {
      showToast('Save failed', data.message || 'Failed to save system settings', 'error')
    }
  } catch (error) {
    console.error('System settings save error:', error)
    showToast('Save failed', 'Could not save system settings', 'error')
  } finally {
    isSaving.value = false
  }
}

// Load configuration when component mounts
onMounted(async () => {
  loadConfiguration()
  await loadSmtpConfiguration()
})
</script>

<style scoped>
/* Component styles inherit from Tailwind */
</style>