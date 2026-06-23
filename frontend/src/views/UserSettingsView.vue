<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ USER SETTINGS ]</span>
            <h1>User Settings</h1>
            <p class="sub">Manage your personal account preferences and settings</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Content with Side Navigation (console settings-kit shell) -->
    <div class="set-scope set-wrap" style="padding-bottom:32px">
      <!-- Side Navigation -->
      <aside class="set-nav">
        <nav class="set-list">
          <button
            v-for="tab in userTabs"
            :key="tab.id"
            @click="activeTab = tab.id"
            class="set-it"
            :class="{ on: activeTab === tab.id }"
            style="width:100%;background:none;text-align:left;cursor:pointer;font-family:inherit"
          >
            <span class="si"><component :is="tab.icon" /></span>
            {{ tab.name }}
          </button>
        </nav>
      </aside>

      <!-- Content Area -->
      <div class="min-w-0">

            <!-- Profile Settings -->
            <div v-if="activeTab === 'profile'" class="set-pane">
              <div class="pane-h">
                <div class="l">
                  <span class="pk">[ ACCOUNT ]</span>
                  <h2>Profile Information</h2>
                  <p>Update your personal information and profile photo.</p>
                </div>
              </div>

              <form @submit.prevent="saveProfile">
                <div class="scard">
                  <div class="scard-h">
                    <span class="ci"><UserCircleIcon class="h-5 w-5" /></span>
                    <div><b>Personal Details</b><div class="sub">Your name, email and profile photo</div></div>
                  </div>
                  <div class="scard-b">
                    <!-- Avatar Section -->
                    <div style="margin-bottom:20px">
                      <label class="fl">Photo</label>
                      <div class="flex items-center gap-x-3">
                        <UserAvatar
                          :first-name="user?.firstName"
                          :last-name="user?.lastName"
                          :avatar="user?.avatar || null"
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
                            class="btn btn-primary btn-sm"
                          >
                            <span v-if="isUploading">Uploading...</span>
                            <span v-else>{{ avatarUrl ? 'Change' : 'Upload' }}</span>
                          </button>
                          <button
                            v-if="avatarUrl"
                            type="button"
                            @click="handleRemoveAvatar"
                            class="btn btn-ghost btn-sm"
                          >
                            Remove
                          </button>
                        </div>
                      </div>
                      <p class="fh">JPG, PNG, GIF or WebP. Max size 5MB.</p>
                    </div>

                    <div class="sgrid2">
                      <!-- First Name -->
                      <div>
                        <label for="first-name" class="fl">First name</label>
                        <input
                          type="text"
                          name="first-name"
                          id="first-name"
                          autocomplete="given-name"
                          v-model="profileForm.firstName"
                          class="inp"
                        />
                      </div>

                      <!-- Last Name -->
                      <div>
                        <label for="last-name" class="fl">Last name</label>
                        <input
                          type="text"
                          name="last-name"
                          id="last-name"
                          autocomplete="family-name"
                          v-model="profileForm.lastName"
                          class="inp"
                        />
                      </div>

                      <!-- Email -->
                      <div>
                        <label for="email" class="fl">Email address</label>
                        <input
                          id="email"
                          name="email"
                          type="email"
                          autocomplete="email"
                          v-model="profileForm.email"
                          class="inp"
                        />
                      </div>
                    </div>

                    <!-- Note: Username and Job Title not available in current database schema -->

                    <div class="btnbar" style="justify-content:flex-end">
                      <button type="submit" :disabled="isSaving" class="btn btn-primary btn-sm">
                        {{ isSaving ? 'Saving...' : 'Save Settings' }}
                      </button>
                    </div>
                  </div>
                </div>
              </form>
            </div>

        <!-- Security Settings -->
        <div v-if="activeTab === 'security'" class="set-pane">
          <div class="pane-h">
            <div class="l">
              <span class="pk">[ SECURITY ]</span>
              <h2>Security &amp; Privacy</h2>
              <p>Configure security settings and privacy preferences for your account.</p>
            </div>
          </div>

          <form @submit.prevent>
                <!-- OAuth Notice -->
                <div v-if="(user as any)?.oauth_enabled" class="scard" style="margin-bottom:18px">
                  <div class="scard-b">
                    <div class="flex">
                      <div class="flex-shrink-0">
                        <svg class="h-5 w-5 text-info-400" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                          <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a.75.75 0 000 1.5h.253a.25.25 0 01.244.304l-.459 2.066A1.75 1.75 0 0010.747 15H11a.75.75 0 000-1.5h-.253a.25.25 0 01-.244-.304l.459-2.066A1.75 1.75 0 009.253 9H9z" clip-rule="evenodd" />
                        </svg>
                      </div>
                      <div class="ml-3 flex-1 md:flex md:justify-between">
                        <p class="txt">
                          You are using OAuth authentication. Please configure your password and security settings in your OAuth provider.
                        </p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Change Password (hidden for OAuth users) -->
                <div v-if="!(user as any)?.oauth_enabled" class="scard">
                  <div class="scard-h">
                    <span class="ci"><KeyIcon class="h-5 w-5" /></span>
                    <div><b>Change Password</b><div class="sub">Update your account password</div></div>
                  </div>
                  <div class="scard-b">
                    <div class="space-y-4">
                    <!-- Current Password -->
                    <div>
                      <label for="current-password" class="fl">Current password</label>
                      <div class="relative">
                        <input
                          :type="showCurrentPassword ? 'text' : 'password'"
                          name="current-password"
                          id="current-password"
                          v-model="currentPassword"
                          class="inp"
                          style="padding-right:40px"
                          placeholder="Enter current password to enable changes"
                        />
                        <button
                          type="button"
                          @click="showCurrentPassword = !showCurrentPassword"
                          class="absolute inset-y-0 right-0 pr-3 flex items-center"
                        >
                          <EyeIcon v-if="!showCurrentPassword" class="h-5 w-5 text-text-tertiary hover:text-text-secondary" />
                          <EyeSlashIcon v-else class="h-5 w-5 text-text-tertiary hover:text-text-secondary" />
                        </button>
                      </div>
                      <p class="fh">Required to authorize password changes</p>
                    </div>

                    <!-- New Password -->
                    <div>
                      <label for="new-password" class="fl">New password</label>
                      <div class="flex gap-2">
                        <div class="relative flex-1">
                          <input
                            :type="showNewPassword ? 'text' : 'password'"
                            name="new-password"
                            id="new-password"
                            v-model="newPassword"
                            :disabled="!currentPassword"
                            class="inp disabled:opacity-50 disabled:cursor-not-allowed"
                            style="padding-right:40px"
                            placeholder="Enter new password"
                          />
                          <button
                            type="button"
                            @click="showNewPassword = !showNewPassword"
                            class="absolute inset-y-0 right-0 pr-3 flex items-center"
                          >
                            <EyeIcon v-if="!showNewPassword" class="h-5 w-5 text-text-tertiary hover:text-text-secondary" />
                            <EyeSlashIcon v-else class="h-5 w-5 text-text-tertiary hover:text-text-secondary" />
                          </button>
                        </div>
                        <button
                          type="button"
                          @click="checkNewPasswordSecurity"
                          :disabled="!newPassword"
                          class="btn btn-primary btn-sm"
                        >
                          Check
                        </button>
                      </div>
                      <p class="fh">Click "Check" to verify security against known breaches</p>
                    </div>

                    <!-- Confirm New Password -->
                    <div>
                      <label for="confirm-password" class="fl">Confirm new password</label>
                      <div class="flex gap-2">
                        <div class="relative flex-1">
                          <input
                            :type="showConfirmPassword ? 'text' : 'password'"
                            name="confirm-password"
                            id="confirm-password"
                            v-model="confirmPassword"
                            :disabled="!currentPassword"
                            :class="[
                              'inp disabled:opacity-50 disabled:cursor-not-allowed',
                              passwordsMatch ? 'border-success-500 focus:ring-primary-500 focus:border-success-500' :
                              (confirmPassword && newPassword && !passwordsMatch) ? 'border-error-500 focus:ring-error-500 focus:border-error-500' :
                              ''
                            ]"
                            style="padding-right:40px"
                            placeholder="Confirm new password"
                          />
                          <button
                            type="button"
                            @click="showConfirmPassword = !showConfirmPassword"
                            class="absolute inset-y-0 right-0 pr-3 flex items-center"
                          >
                            <EyeIcon v-if="!showConfirmPassword" class="h-5 w-5 text-text-tertiary hover:text-text-secondary" />
                            <EyeSlashIcon v-else class="h-5 w-5 text-text-tertiary hover:text-text-secondary" />
                          </button>
                        </div>
                        <div class="w-20 flex items-center justify-center">
                          <CheckIcon v-if="passwordsMatch && confirmPassword && newPassword" class="h-5 w-5 text-success-500" />
                          <ExclamationTriangleIcon v-else-if="confirmPassword && newPassword && !passwordsMatch" class="h-5 w-5 text-error-500" />
                        </div>
                      </div>
                      <p class="mt-1 text-xs" :class="passwordsMatch && confirmPassword && newPassword ? 'text-success-600' : (confirmPassword && newPassword && !passwordsMatch) ? 'text-error-600' : 'text-text-secondary'">
                        {{ passwordsMatch && confirmPassword && newPassword ? 'Passwords match' :
                           (confirmPassword && newPassword && !passwordsMatch) ? 'Passwords do not match' :
                           'Re-enter your new password' }}
                      </p>
                    </div>

                    <!-- Save Button -->
                    <div class="btnbar">
                      <button
                        type="button"
                        @click="changePassword"
                        :disabled="!canChangePassword"
                        class="btn btn-primary btn-sm"
                      >
                        Change Password
                      </button>
                    </div>
                    </div>
                  </div>
                </div>

                <!-- Two-Factor Authentication (hidden for OAuth users) -->
                <div v-if="!(user as any)?.oauth_enabled" class="scard">
                  <div class="scard-h">
                    <span class="ci"><ShieldCheckIcon class="h-5 w-5" /></span>
                    <div><b>Two-Factor Authentication (TOTP)</b><div class="sub">Add an extra layer of security using Google Authenticator or similar TOTP apps</div></div>
                    <span class="st" :class="totpStatus.enabled ? 'active' : 'warn'" style="margin-left:auto">{{ totpStatus.enabled ? 'Enabled' : 'Disabled' }}</span>
                  </div>
                  <div class="scard-b">

                  <!-- TOTP Status -->
                  <div v-if="!showTOTPSetup" class="mt-4 p-4 rounded-lg border" :class="totpStatus.enabled ? 'bg-success-50 border-success-200 dark:bg-success-900/20 dark:border-success-800' : 'bg-warning-50 border-warning-200 dark:bg-warning-900/20 dark:border-warning-800'">
                    <div class="flex">
                      <div class="flex-shrink-0">
                        <ShieldCheckIcon v-if="totpStatus.enabled" class="h-5 w-5 text-success-400" aria-hidden="true" />
                        <ExclamationTriangleIcon v-else class="h-5 w-5 text-warning-400" aria-hidden="true" />
                      </div>
                      <div class="ml-3">
                        <h4 class="text-sm font-medium" :class="totpStatus.enabled ? 'text-primary-800 dark:text-primary-200' : 'text-primary-800 dark:text-primary-200'">
                          {{ totpStatus.enabled ? 'TOTP Enabled' : 'TOTP Not Enabled' }}
                        </h4>
                        <div class="mt-2 text-sm" :class="totpStatus.enabled ? 'text-success-700 dark:text-success-300' : 'text-warning-700 dark:text-warning-300'">
                          <p v-if="totpStatus.enabled">
                            Two-factor authentication is active. Your account is secured with TOTP.
                            {{ totpStatus.hasBackupCodes ? 'Backup codes are available.' : 'Consider generating backup codes.' }}
                          </p>
                          <p v-else>
                            Your account is not protected by two-factor authentication. Enable TOTP for enhanced security.
                          </p>
                        </div>
                        <div class="mt-3 space-x-3">
                          <button
                            v-if="!totpStatus.enabled"
                            @click="startTOTPSetup"
                            type="button"
                            class="text-sm font-medium text-primary-800 dark:text-primary-200 hover:text-success-900 dark:hover:text-success-100"
                          >
                            Enable TOTP →
                          </button>
                          <template v-else>
                            <button
                              @click="showBackupCodes"
                              type="button"
                              class="text-sm font-medium text-primary-800 dark:text-primary-200 hover:text-success-900 dark:hover:text-success-100"
                            >
                              View Backup Codes
                            </button>
                            <button
                              @click="disableTOTP"
                              type="button"
                              class="text-sm font-medium text-error-600 hover:text-error-700 dark:text-error-400 dark:hover:text-error-300"
                            >
                              Disable TOTP
                            </button>
                          </template>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- TOTP Setup Wizard -->
                  <div v-if="showTOTPSetup" class="mt-4 p-6 bg-surface-secondary rounded-lg border border-border">
                    <div class="mb-6">
                      <h4 class="ttl">Setup TOTP Authentication</h4>
                      <p class="txt" style="margin-top:4px">Follow these steps to enable two-factor authentication</p>
                    </div>

                    <!-- Step 1: Generate QR Code -->
                    <div v-if="totpSetupStep === 1" class="space-y-4">
                      <div class="flex items-center space-x-2 text-sm text-text-secondary">
                        <span class="flex items-center justify-center w-6 h-6 rounded-full bg-primary-600 text-white text-xs font-medium">1</span>
                        <span>Scan QR Code with your authenticator app</span>
                      </div>

                      <div v-if="totpSetupData" class="text-center">
                        <div class="mb-4 flex justify-center">
                          <img :src="totpSetupData.qr_code_url" alt="TOTP QR Code" class="w-48 h-48 border border-border rounded-lg" />
                        </div>
                        <p class="text-sm text-text-secondary mb-2">Can't scan? Enter this secret key manually in your authenticator app:</p>
                        <div class="bg-surface-secondary p-3 rounded-lg border">
                          <p class="text-xs text-text-tertiary mb-1">Secret Key (Base32):</p>
                          <code class="text-sm font-mono text-text break-all select-all">{{ totpSetupData.manual_entry_key }}</code>
                        </div>
                        <p class="text-xs text-text-tertiary mt-2">
                          Copy this secret key and paste it into your authenticator app (Google Authenticator, Authy, etc.)
                        </p>
                      </div>

                      <div v-if="!totpSetupData && !setupLoading" class="text-center">
                        <button
                          @click="generateTOTPSecret"
                          type="button"
                          class="btn btn-primary btn-sm"
                        >
                          Generate QR Code
                        </button>
                      </div>

                      <div v-if="setupLoading" class="flex justify-center">
                        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
                      </div>

                      <div v-if="totpSetupData" class="flex justify-end space-x-3">
                        <button
                          @click="cancelTOTPSetup"
                          type="button"
                          class="btn btn-ghost btn-sm"
                        >
                          Cancel
                        </button>
                        <button
                          @click="totpSetupStep = 2"
                          type="button"
                          class="btn btn-primary btn-sm"
                        >
                          Next: Verify Code
                        </button>
                      </div>
                    </div>

                    <!-- Step 2: Verify TOTP Code -->
                    <div v-if="totpSetupStep === 2" class="space-y-4">
                      <div class="flex items-center space-x-2 text-sm text-text-secondary">
                        <span class="flex items-center justify-center w-6 h-6 rounded-full bg-primary-600 text-white text-xs font-medium">2</span>
                        <span>Verify your authenticator app</span>
                      </div>

                      <div>
                        <label for="totp-verify-code" class="fl">
                          Enter the 6-digit code from your authenticator app
                        </label>
                        <input
                          type="text"
                          id="totp-verify-code"
                          v-model="totpVerificationCode"
                          maxlength="6"
                          placeholder="123456"
                          class="inp mono"
                        />
                      </div>

                      <div class="flex justify-between space-x-3">
                        <button
                          @click="totpSetupStep = 1"
                          type="button"
                          class="btn btn-ghost btn-sm"
                        >
                          Back
                        </button>
                        <div class="space-x-3">
                          <button
                            @click="cancelTOTPSetup"
                            type="button"
                            class="btn btn-ghost btn-sm"
                          >
                            Cancel
                          </button>
                          <button
                            @click="verifyTOTPSetup"
                            :disabled="!totpVerificationCode || totpVerificationCode.length !== 6 || verificationLoading"
                            type="button"
                            class="btn btn-primary btn-sm"
                          >
                            <span v-if="!verificationLoading">Complete Setup</span>
                            <span v-else class="flex items-center">
                              <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                              </svg>
                              Verifying...
                            </span>
                          </button>
                        </div>
                      </div>
                    </div>

                    <!-- Step 3: Success & Backup Codes -->
                    <div v-if="totpSetupStep === 3" class="space-y-4">
                      <div class="flex items-center space-x-2 text-sm text-primary-600 dark:text-primary-400">
                        <CheckIcon class="w-6 h-6 p-1 rounded-full bg-success-100 dark:bg-success-900" />
                        <span>TOTP authentication enabled successfully!</span>
                      </div>

                      <div v-if="totpSetupData && totpSetupData.backup_codes" class="p-4 bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800 rounded-lg">
                        <h5 class="font-medium text-primary-800 dark:text-primary-200 mb-2">Important: Save Your Backup Codes</h5>
                        <p class="text-sm text-warning-700 dark:text-warning-300 mb-3">
                          Store these backup codes in a safe place. Each can only be used once if you lose access to your authenticator app.
                        </p>
                        <div class="grid grid-cols-2 gap-2 font-mono text-sm bg-surface p-3 rounded border">
                          <div v-for="code in totpSetupData.backup_codes" :key="code" class="text-text">
                            {{ code }}
                          </div>
                        </div>
                        <button
                          @click="downloadBackupCodes"
                          type="button"
                          class="mt-3 text-sm font-medium text-primary-800 dark:text-primary-200 hover:text-warning-900 dark:hover:text-warning-100"
                        >
                          Download Backup Codes
                        </button>
                      </div>

                      <div class="flex justify-end">
                        <button
                          @click="completeTOTPSetup"
                          type="button"
                          class="btn btn-primary btn-sm"
                        >
                          Done
                        </button>
                      </div>
                    </div>
                  </div>
                  </div>
                </div>

                <!-- Passkey Management (hidden for OAuth users) -->
                <div v-if="!(user as any)?.oauth_enabled" class="scard">
                  <div class="scard-b">
                    <PasskeyManager />
                  </div>
                </div>

                <!-- Session Settings -->
                <div class="scard">
                  <div class="scard-h">
                    <span class="ci"><Cog6ToothIcon class="h-5 w-5" /></span>
                    <div><b>Session Timeout</b><div class="sub">Automatically log out after inactivity</div></div>
                  </div>
                  <div class="scard-b">
                    <div class="setrow">
                      <div>
                        <div class="t">Session Timeout</div>
                        <div class="d">Automatically log out after inactivity</div>
                      </div>
                      <AppListbox
                        v-model="sessionTimeout"
                        :options="sessionTimeoutOptions"
                        buttonClass="w-48"
                      />
                    </div>
                  </div>
                </div>
          </form>
        </div>

        <!-- Preferences -->
        <div v-if="activeTab === 'preferences'" class="set-pane">
          <div class="pane-h">
            <div class="l">
              <span class="pk">[ PREFERENCES ]</span>
              <h2>Display &amp; Preferences</h2>
              <p>Configure display settings and user preferences for optimal experience.</p>
            </div>
          </div>

          <form @submit.prevent>
              <div class="scard">
                <div class="scard-h">
                  <span class="ci"><Cog6ToothIcon class="h-5 w-5" /></span>
                  <div><b>General</b><div class="sub">Theme, language, timezone and date format</div></div>
                </div>
                <div class="scard-b">

                <!-- Theme -->
                <div class="setrow">
                  <div>
                    <div class="t">Theme</div>
                    <div class="d">Choose your preferred color scheme</div>
                  </div>
                  <button
                    @click="toggleTheme"
                    type="button"
                    :class="[
                      'flex items-center space-x-2 rounded-md border px-3 py-2 text-sm font-semibold transition-colors',
                      isDark
                        ? 'border-primary-500 bg-primary-500/10 text-primary-400'
                        : 'border-border bg-surface text-text hover:bg-white/10'
                    ]"
                  >
                    <MoonIcon v-if="!isDark" class="h-4 w-4" />
                    <SunIcon v-else class="h-4 w-4" />
                    <span>{{ isDark ? 'Dark Mode' : 'Light Mode' }}</span>
                  </button>
                </div>

                <!-- Language -->
                <div class="setrow">
                  <div>
                    <div class="t">Language</div>
                    <div class="d">Select your preferred language</div>
                  </div>
                  <Menu as="div" class="relative inline-block">
                    <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                      {{ currentLanguageLabel }}
                      <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
                    </MenuButton>
                    <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                      <MenuItems class="absolute right-0 z-10 mt-2 w-48 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                        <div class="py-1">
                          <MenuItem v-for="lang in languageOptions" :key="lang.value" v-slot="{ active }">
                            <button
                              @click="settings.language = lang.value"
                              :class="[
                                active ? 'bg-surface-secondary text-text' : 'text-text-secondary',
                                settings.language === lang.value ? 'bg-primary-50 dark:bg-primary-900/20' : '',
                                'flex items-center px-4 py-2 text-sm w-full text-left'
                              ]"
                            >
                              <span class="mr-3">{{ lang.flag }}</span>
                              <span class="flex-1">{{ lang.label }}</span>
                              <CheckIcon v-if="settings.language === lang.value" class="h-4 w-4 text-primary-600" />
                            </button>
                          </MenuItem>
                        </div>
                      </MenuItems>
                    </transition>
                  </Menu>
                </div>

                <!-- Timezone -->
                <div class="setrow">
                  <div>
                    <div class="t">Timezone</div>
                    <div class="d">Set your local timezone</div>
                  </div>
                  <button
                    @click="showTimezoneModal = true"
                    type="button"
                    class="inline-flex items-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text border border-border hover:bg-surface-secondary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500"
                  >
                    <span class="truncate max-w-48">{{ settings.timezone || 'UTC' }}</span>
                    <ChevronDownIcon class="ml-2 h-4 w-4 text-text-secondary" />
                  </button>
                </div>

                <!-- Date Format -->
                <div class="setrow">
                  <div>
                    <div class="t">Date Format</div>
                    <div class="d">Choose date display format</div>
                  </div>
                  <Menu as="div" class="relative inline-block">
                    <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                      <CalendarIcon class="mr-2 h-4 w-4 text-text-tertiary" />
                      {{ currentDateFormatLabel }}
                      <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
                    </MenuButton>
                    <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                      <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                        <div class="py-1">
                          <MenuItem v-for="format in dateFormatOptions" :key="format.value" v-slot="{ active }">
                            <button
                              @click="settings.date_format = format.value"
                              :class="[
                                active ? 'bg-surface-secondary text-text' : 'text-text-secondary',
                                settings.date_format === format.value ? 'bg-primary-50 dark:bg-primary-900/20' : '',
                                'flex items-center px-4 py-2 text-sm w-full text-left'
                              ]"
                            >
                              <CalendarIcon :class="[active ? 'text-text' : 'text-text-tertiary', 'mr-3 h-5 w-5']" />
                              <span class="flex-1">{{ format.label }}</span>
                              <CheckIcon v-if="settings.date_format === format.value" class="h-4 w-4 text-primary-600" />
                            </button>
                          </MenuItem>
                        </div>
                      </MenuItems>
                    </transition>
                  </Menu>
                </div>
                </div>
              </div>

              <!-- Colour Theme -->
              <div class="scard">
                <div class="scard-h">
                  <span class="ci"><SwatchIcon class="h-5 w-5" /></span>
                  <div><b>Colour Theme</b><div class="sub">Choose a colour palette for charts, UI accents, and semantic colors throughout the application</div></div>
                </div>
                <div class="scard-b">
                  <ChartThemeSelector />
                </div>
              </div>

              <!-- UI Appearance -->
              <div class="scard">
                <div class="scard-h">
                  <span class="ci"><SwatchIcon class="h-5 w-5" /></span>
                  <div><b>UI Appearance</b><div class="sub">Customize the background colors for sidebar, cards, and other UI elements. Choose separate themes for light and dark mode.</div></div>
                </div>
                <div class="scard-b">

                  <!-- Mode Selection -->
                  <div class="mb-6">
                    <label class="block text-sm font-medium text-text-secondary mb-3">Display Mode</label>
                    <div class="flex gap-3">
                      <button
                        type="button"
                        @click="setUIMode('dark')"
                        class="flex-1 flex items-center justify-center gap-2 px-4 py-3 rounded-lg border-2 transition-all"
                        :class="[
                          uiMode === 'dark'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                            : 'border-border hover:border-border-hover text-text-secondary'
                        ]"
                      >
                        <MoonIcon class="w-5 h-5" />
                        <span class="font-medium">Dark</span>
                      </button>
                      <button
                        type="button"
                        @click="setUIMode('light')"
                        class="flex-1 flex items-center justify-center gap-2 px-4 py-3 rounded-lg border-2 transition-all"
                        :class="[
                          uiMode === 'light'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                            : 'border-border hover:border-border-hover text-text-secondary'
                        ]"
                      >
                        <SunIcon class="w-5 h-5" />
                        <span class="font-medium">Light</span>
                      </button>
                      <button
                        type="button"
                        @click="setUIMode('system')"
                        class="flex-1 flex items-center justify-center gap-2 px-4 py-3 rounded-lg border-2 transition-all"
                        :class="[
                          uiMode === 'system'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                            : 'border-border hover:border-border-hover text-text-secondary'
                        ]"
                      >
                        <ComputerDesktopIcon class="w-5 h-5" />
                        <span class="font-medium">System</span>
                      </button>
                    </div>
                    <p v-if="uiMode === 'system'" class="mt-2 text-xs text-text-tertiary">
                      Currently using {{ uiEffectiveMode === 'dark' ? 'dark' : 'light' }} mode based on your system preferences
                    </p>
                  </div>

                  <!-- Dark Theme Selection -->
                  <div class="mb-6">
                    <div class="flex items-center justify-between mb-3">
                      <label class="block text-sm font-medium text-text-secondary">
                        Dark Mode Theme
                        <span v-if="uiMode === 'dark' || (uiMode === 'system' && uiEffectiveMode === 'dark')" class="ml-2 text-xs text-primary-600 dark:text-primary-400">(Active)</span>
                      </label>
                      <button
                        type="button"
                        @click="openCreateUIThemeModal"
                        class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-lg transition-colors"
                      >
                        <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
                        </svg>
                        Create Theme
                      </button>
                    </div>
                    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
                      <button
                        v-for="theme in darkThemes"
                        :key="theme.id"
                        type="button"
                        @click="setDarkTheme(theme.id)"
                        class="group relative p-3 rounded-lg border-2 transition-all duration-200"
                        :class="[
                          theme.id === darkThemeId
                            ? 'border-primary-500 dark:border-primary-400 ring-2 ring-primary-500/20'
                            : 'border-border hover:border-border-hover'
                        ]"
                      >
                        <!-- Theme Preview -->
                        <div
                          class="w-full h-12 rounded-md mb-2 overflow-hidden flex"
                          :style="{ backgroundColor: theme.colors.content }"
                        >
                          <div
                            class="w-1/4 h-full"
                            :style="{ backgroundColor: theme.colors.sidebar }"
                          ></div>
                          <div class="flex-1 p-1">
                            <div
                              class="w-full h-4 rounded-sm"
                              :style="{ backgroundColor: theme.colors.card }"
                            ></div>
                            <div
                              class="w-2/3 h-3 mt-1 rounded-sm"
                              :style="{ backgroundColor: theme.colors.statCard }"
                            ></div>
                          </div>
                        </div>

                        <!-- Theme Name -->
                        <p class="text-xs font-medium text-center text-text-secondary truncate">
                          {{ theme.name }}
                        </p>

                        <!-- Active Indicator -->
                        <div
                          v-if="theme.id === darkThemeId"
                          class="absolute -top-1.5 -right-1.5 w-5 h-5 bg-primary-500 rounded-full flex items-center justify-center shadow-sm"
                        >
                          <CheckIcon class="w-3 h-3 text-white" />
                        </div>

                        <!-- Edit Button for User Themes -->
                        <button
                          v-if="theme.isUserCreated"
                          type="button"
                          @click.stop="handleEditUITheme(theme)"
                          class="absolute -top-1.5 left-4 w-5 h-5 bg-info-500 hover:bg-primary-600 rounded-full flex items-center justify-center shadow-sm transition-colors"
                          title="Edit theme"
                        >
                          <svg class="w-3 h-3 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                          </svg>
                        </button>

                        <!-- Delete Button for User Themes -->
                        <button
                          v-if="theme.isUserCreated"
                          type="button"
                          @click.stop="handleDeleteUITheme(theme.id, theme.name)"
                          class="absolute -top-1.5 -left-1.5 w-5 h-5 bg-danger-500 hover:bg-danger-600 rounded-full flex items-center justify-center shadow-sm transition-colors"
                          title="Delete theme"
                        >
                          <svg class="w-3 h-3 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                          </svg>
                        </button>
                      </button>
                    </div>
                  </div>

                  <!-- Light Theme Selection -->
                  <div>
                    <label class="block text-sm font-medium text-text-secondary mb-3">
                      Light Mode Theme
                      <span v-if="uiMode === 'light' || (uiMode === 'system' && uiEffectiveMode === 'light')" class="ml-2 text-xs text-primary-600 dark:text-primary-400">(Active)</span>
                    </label>
                    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
                      <button
                        v-for="theme in lightThemes"
                        :key="theme.id"
                        type="button"
                        @click="setLightTheme(theme.id)"
                        class="group relative p-3 rounded-lg border-2 transition-all duration-200"
                        :class="[
                          theme.id === lightThemeId
                            ? 'border-primary-500 dark:border-primary-400 ring-2 ring-primary-500/20'
                            : 'border-border hover:border-border-hover'
                        ]"
                      >
                        <!-- Theme Preview -->
                        <div
                          class="w-full h-12 rounded-md mb-2 overflow-hidden flex border border-border"
                          :style="{ backgroundColor: theme.colors.content }"
                        >
                          <div
                            class="w-1/4 h-full"
                            :style="{ backgroundColor: theme.colors.sidebar }"
                          ></div>
                          <div class="flex-1 p-1">
                            <div
                              class="w-full h-4 rounded-sm"
                              :style="{ backgroundColor: theme.colors.card }"
                            ></div>
                            <div
                              class="w-2/3 h-3 mt-1 rounded-sm"
                              :style="{ backgroundColor: theme.colors.statCard }"
                            ></div>
                          </div>
                        </div>

                        <!-- Theme Name -->
                        <p class="text-xs font-medium text-center text-text-secondary truncate">
                          {{ theme.name }}
                        </p>

                        <!-- Active Indicator -->
                        <div
                          v-if="theme.id === lightThemeId"
                          class="absolute -top-1.5 -right-1.5 w-5 h-5 bg-primary-500 rounded-full flex items-center justify-center shadow-sm"
                        >
                          <CheckIcon class="w-3 h-3 text-white" />
                        </div>

                        <!-- Edit Button for User Themes -->
                        <button
                          v-if="theme.isUserCreated"
                          type="button"
                          @click.stop="handleEditUITheme(theme)"
                          class="absolute -top-1.5 left-4 w-5 h-5 bg-info-500 hover:bg-primary-600 rounded-full flex items-center justify-center shadow-sm transition-colors"
                          title="Edit theme"
                        >
                          <svg class="w-3 h-3 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                          </svg>
                        </button>

                        <!-- Delete Button for User Themes -->
                        <button
                          v-if="theme.isUserCreated"
                          type="button"
                          @click.stop="handleDeleteUITheme(theme.id, theme.name)"
                          class="absolute -top-1.5 -left-1.5 w-5 h-5 bg-danger-500 hover:bg-danger-600 rounded-full flex items-center justify-center shadow-sm transition-colors"
                          title="Delete theme"
                        >
                          <svg class="w-3 h-3 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                          </svg>
                        </button>
                      </button>
                    </div>
                  </div>

                </div>
              </div>

              <!-- Typography Section -->
              <div class="scard">
                <div class="scard-h">
                  <span class="ci"><LanguageIcon class="h-5 w-5" /></span>
                  <div><b>Typography</b><div class="sub">Interface and code fonts</div></div>
                </div>
                <div class="scard-b">

                  <!-- Sans-Serif Font Selection -->
                  <div class="mb-6">
                    <label class="block text-sm font-medium text-text-secondary mb-3">
                      Interface Font (Sans-Serif)
                    </label>
                    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3">
                      <button
                        v-for="font in FONT_OPTIONS.sans"
                        :key="font.id"
                        type="button"
                        @click="setFontSans(font.id)"
                        class="group relative p-3 rounded-lg border-2 transition-all duration-200 text-left"
                        :class="[
                          font.id === fontSansId
                            ? 'border-primary-500 dark:border-primary-400 ring-2 ring-primary-500/20'
                            : 'border-border hover:border-border-hover'
                        ]"
                      >
                        <p
                          class="text-sm font-medium text-text truncate"
                          :style="{ fontFamily: font.value }"
                        >
                          {{ font.name }}
                        </p>
                        <p class="text-xs text-text-tertiary mt-1 truncate">
                          {{ font.description }}
                        </p>
                        <!-- Active Indicator -->
                        <div
                          v-if="font.id === fontSansId"
                          class="absolute -top-1.5 -right-1.5 w-5 h-5 bg-primary-500 rounded-full flex items-center justify-center shadow-sm"
                        >
                          <CheckIcon class="w-3 h-3 text-white" />
                        </div>
                      </button>
                    </div>
                  </div>

                  <!-- Monospace Font Selection -->
                  <div>
                    <label class="block text-sm font-medium text-text-secondary mb-3">
                      Code Font (Monospace)
                    </label>
                    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3">
                      <button
                        v-for="font in FONT_OPTIONS.mono"
                        :key="font.id"
                        type="button"
                        @click="setFontMono(font.id)"
                        class="group relative p-3 rounded-lg border-2 transition-all duration-200 text-left"
                        :class="[
                          font.id === fontMonoId
                            ? 'border-primary-500 dark:border-primary-400 ring-2 ring-primary-500/20'
                            : 'border-border hover:border-border-hover'
                        ]"
                      >
                        <p
                          class="text-sm font-medium text-text truncate"
                          :style="{ fontFamily: font.value }"
                        >
                          {{ font.name }}
                        </p>
                        <p class="text-xs text-text-tertiary mt-1 truncate">
                          {{ font.description }}
                        </p>
                        <!-- Active Indicator -->
                        <div
                          v-if="font.id === fontMonoId"
                          class="absolute -top-1.5 -right-1.5 w-5 h-5 bg-primary-500 rounded-full flex items-center justify-center shadow-sm"
                        >
                          <CheckIcon class="w-3 h-3 text-white" />
                        </div>
                      </button>
                    </div>
                  </div>

                  <!-- Reset Fonts Button -->
                  <div class="btnbar" style="justify-content:flex-end">
                    <button
                      type="button"
                      @click="handleResetFonts"
                      class="btn btn-ghost btn-sm"
                    >
                      Reset to default fonts
                    </button>
                  </div>
                </div>
              </div>
          </form>
        </div>

        <!-- Notifications -->
        <div v-if="activeTab === 'notifications'" class="set-pane">
          <div class="pane-h">
            <div class="l">
              <span class="pk">[ NOTIFICATIONS ]</span>
              <h2>Notifications</h2>
              <p>Configure how and when you receive alerts across channels.</p>
            </div>
            <button type="button" class="btn btn-primary btn-sm" style="margin-left:auto;align-self:flex-start" :disabled="isSendingTest" @click="sendAllChannelsTest">
              {{ isSendingTest ? 'Sending…' : 'Send test notification' }}
            </button>
          </div>
          <!-- Pushover Configuration -->
          <div class="scard">
            <div class="scard-h">
              <span class="ci"><DevicePhoneMobileIcon class="h-5 w-5" /></span>
              <div><b>Pushover Notifications</b><div class="sub">Receive instant push notifications on your mobile devices</div></div>
              <div style="margin-left:auto">
                <AppSwitch v-model="pushoverConfig.enabled" size="md" @update:modelValue="savePushoverConfig()" />
              </div>
            </div>

            <div class="scard-b">
              <div class="space-y-6">
                <!-- API Credentials -->
                <div class="sgrid2">
                  <div>
                    <label for="pushover-user-key" class="fl">User Key</label>
                    <p class="fh" style="margin-top:0;margin-bottom:8px">Your Pushover user key from pushover.net</p>
                    <div class="relative">
                      <input
                        :type="showPushoverUserKey ? 'text' : 'password'"
                        id="pushover-user-key"
                        v-model="pushoverConfig.user_key"
                        placeholder="u1234567890abcdefghijklmnopqrs"
                        class="inp mono"
                        style="padding-right:40px"
                      />
                      <button
                        type="button"
                        @click="togglePushoverUserKeyVisibility"
                        :disabled="pushoverKeysLoading"
                        class="absolute inset-y-0 right-0 flex items-center pr-3 text-text-tertiary hover:text-text-secondary disabled:opacity-50"
                      >
                        <svg v-if="pushoverKeysLoading" class="animate-spin h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        <EyeIcon v-else-if="!showPushoverUserKey" class="h-5 w-5" />
                        <EyeSlashIcon v-else class="h-5 w-5" />
                      </button>
                    </div>
                  </div>
                  <div>
                    <label for="pushover-api-token" class="fl">API Token</label>
                    <p class="fh" style="margin-top:0;margin-bottom:8px">Application API token (optional, uses system default)</p>
                    <div class="relative">
                      <input
                        :type="showPushoverApiToken ? 'text' : 'password'"
                        id="pushover-api-token"
                        v-model="pushoverConfig.api_token"
                        placeholder="a1234567890abcdefghijklmnopqrs"
                        class="inp mono"
                        style="padding-right:40px"
                      />
                      <button
                        type="button"
                        @click="togglePushoverApiTokenVisibility"
                        :disabled="pushoverKeysLoading"
                        class="absolute inset-y-0 right-0 flex items-center pr-3 text-text-tertiary hover:text-text-secondary disabled:opacity-50"
                      >
                        <svg v-if="pushoverKeysLoading" class="animate-spin h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        <EyeIcon v-else-if="!showPushoverApiToken" class="h-5 w-5" />
                        <EyeSlashIcon v-else class="h-5 w-5" />
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Device and Sound Settings -->
                <div class="sgrid3">
                  <div>
                    <label for="pushover-device" class="fl">Device</label>
                    <p class="fh" style="margin-top:0;margin-bottom:8px">Target device (leave empty for all)</p>
                    <input
                      type="text"
                      id="pushover-device"
                      v-model="pushoverConfig.device"
                      placeholder="All devices"
                      class="inp"
                    />
                  </div>
                  <div>
                    <label class="fl">Priority</label>
                    <p class="fh" style="margin-top:0;margin-bottom:8px">Default notification priority</p>
                    <AppListbox
                      v-model="pushoverConfig.priority"
                      :options="pushoverPriorities.map(p => ({ value: p.value, label: p.name }))"
                      placeholder="Normal"
                    />
                  </div>
                  <div>
                    <label class="fl">Sound</label>
                    <p class="fh" style="margin-top:0;margin-bottom:8px">Notification sound</p>
                    <AppListbox
                      v-model="pushoverConfig.sound"
                      :options="pushoverSounds.map(s => ({ value: s.id, label: s.name }))"
                      placeholder="Pushover (default)"
                    />
                  </div>
                </div>

                <!-- Notification Types -->
                <div>
                  <h3 class="ttl" style="margin-bottom:14px">Push Notification Events</h3>
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    <AppSwitch v-model="pushoverConfig.notifications.security_alerts" label="Security Alerts" />
                    <AppSwitch v-model="pushoverConfig.notifications.server_status" label="Server Status" />
                    <AppSwitch v-model="pushoverConfig.notifications.vpn_changes" label="VPN Changes" />
                    <AppSwitch v-model="pushoverConfig.notifications.maintenance" label="Maintenance" />
                    <AppSwitch v-model="pushoverConfig.notifications.health_alerts" label="Health Alerts" />
                    <AppSwitch v-model="pushoverConfig.notifications.certificate_expiry" label="Certificate Expiry" />
                  </div>
                </div>

                <!-- Verification Status -->
                <div v-if="pushoverConfig.verified_at" class="flex items-center p-3 bg-primary-50 dark:bg-primary-900/20 rounded-lg border border-primary-200 dark:border-primary-800">
                  <CheckCircleIcon class="h-5 w-5 text-success-500 mr-2" />
                  <span class="text-sm text-success-700 dark:text-success-300">
                    Credentials verified {{ formatDate(pushoverConfig.verified_at) }}
                  </span>
                </div>

                <!-- Action Buttons -->
                <div class="btnbar" style="border-top:1px solid var(--line);padding-top:16px">
                  <div class="flex space-x-3">
                    <button
                      type="button"
                      @click="validatePushoverCredentials"
                      :disabled="pushoverValidating"
                      class="btn btn-ghost btn-sm"
                    >
                      <span v-if="pushoverValidating" class="flex items-center">
                        <svg class="animate-spin -ml-1 mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        Validating...
                      </span>
                      <span v-else>Validate Credentials</span>
                    </button>
                    <button
                      type="button"
                      @click="sendTestNotification"
                      :disabled="pushoverTesting || !pushoverConfig.enabled || !pushoverConfig.user_key"
                      class="btn btn-ghost btn-sm"
                    >
                      <span v-if="pushoverTesting" class="flex items-center">
                        <svg class="animate-spin -ml-1 mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        Sending...
                      </span>
                      <span v-else>Send Test Notification</span>
                    </button>
                  </div>
                  <button
                    type="button"
                    @click="savePushoverConfig"
                    :disabled="pushoverSaving"
                    class="btn btn-primary btn-sm"
                  >
                    <span v-if="pushoverSaving" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Saving...
                    </span>
                    <span v-else>Save Configuration</span>
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Telegram + Webhook Notifications -->
          <TelegramWebhookSettings />

          <!-- Email Notifications -->
          <div class="scard">
            <div class="scard-h">
              <span class="ci"><EnvelopeIcon class="h-5 w-5" /></span>
              <div><b>Email Notifications</b><div class="sub">Configure which events trigger email notifications</div></div>
            </div>

            <form @submit.prevent="saveEmailSettings">
              <div class="scard-b">
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <AppSwitch v-model="settings.email_notifications.security_alerts" label="Security Alerts" />
                  <AppSwitch v-model="settings.email_notifications.server_status" label="Server Status" />
                  <AppSwitch v-model="settings.email_notifications.vpn_changes" label="VPN Changes" />
                  <AppSwitch v-model="settings.email_notifications.maintenance" label="Maintenance" />
                </div>

                <div class="setrow" style="margin-top:6px">
                  <div>
                    <div class="t">Email Frequency</div>
                    <div class="d">How often you receive email digests</div>
                  </div>
                  <AppListbox
                    v-model="settings.email_notifications.frequency"
                    :options="emailFrequencyOptions.map(f => ({ value: f.value, label: f.name }))"
                    placeholder="Immediate"
                    buttonClass="w-44"
                  />
                </div>

                <!-- Save Button -->
                <div class="btnbar" style="justify-content:flex-end">
                  <button
                    type="submit"
                    :disabled="emailSettingsSaving"
                    class="btn btn-primary btn-sm"
                  >
                    <span v-if="emailSettingsSaving" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Saving...
                    </span>
                    <span v-else>Save Email Settings</span>
                  </button>
                </div>
              </div>
            </form>
          </div>

          <!-- Notification Thresholds -->
          <NotificationThresholds />
        </div>

        <!-- API Keys Tab -->
        <div v-if="activeTab === 'api-keys'" class="set-pane">
          <div class="pane-h">
            <div class="l">
              <span class="pk">[ API ]</span>
              <h2>API Keys</h2>
              <p>Manage API keys for programmatic access to the Privycs API.</p>
            </div>
            <button @click="showCreateKeyModal = true" class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4 mr-2" />
              Create Key
            </button>
          </div>

          <div class="scard">
            <div class="scard-h">
              <span class="ci"><KeyIcon class="h-5 w-5" /></span>
              <div><b>API Keys</b><div class="sub">Programmatic access credentials</div></div>
            </div>

            <!-- Key List -->
            <div v-if="apiKeysLoading" class="flex items-center justify-center py-12">
              <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-500 border-r-transparent"></div>
            </div>

            <div v-else-if="apiKeys.length === 0" class="scard-b text-center" style="padding-top:40px;padding-bottom:40px">
              <KeyIcon class="mx-auto h-12 w-12 text-text-tertiary" />
              <h3 class="ttl" style="margin-top:14px">No API keys</h3>
              <p class="txt" style="margin-top:6px">Create an API key to authenticate programmatic requests.</p>
            </div>

            <div v-else class="scard-b">
              <div v-for="key in apiKeys" :key="key.id" class="prow">
                <div class="pi"><KeyIcon class="h-5 w-5" /></div>
                <div class="pm">
                  <div class="flex items-center gap-3">
                    <b>{{ key.name }}</b>
                    <span class="mono">{{ key.prefix }}...</span>
                    <span v-if="key.revoked_at" class="st warn">Revoked</span>
                  </div>
                  <div class="flex items-center gap-4 mt-1 txt-xs">
                    <span>Scopes: {{ (key.scopes || []).join(', ') || 'none' }}</span>
                    <span>Requests: {{ key.request_count || 0 }}</span>
                    <span v-if="key.last_used_at">Last used: {{ formatRelativeTime(key.last_used_at) }}</span>
                    <span v-if="key.expires_at">Expires: {{ formatKeyDate(key.expires_at) }}</span>
                  </div>
                </div>
                <button v-if="!key.revoked_at" @click="revokeApiKey(key)" title="Revoke this key" class="btn btn-ghost btn-sm">
                  <TrashIcon class="h-4 w-4" />
                </button>
              </div>
            </div>
          </div>

          <!-- Newly created key display -->
          <div v-if="newlyCreatedKey" class="scard" style="border-color:var(--line-teal)">
            <div class="scard-b">
              <div class="flex items-center gap-2 mb-3">
                <CheckCircleIcon class="h-5 w-5 text-success-500" />
                <span class="ttl">API Key Created</span>
              </div>
              <p class="txt-xs" style="margin-bottom:12px">Copy this key now. It will not be shown again.</p>
              <div class="flex items-center gap-2">
                <code class="inp mono flex-1 select-all">{{ newlyCreatedKey }}</code>
                <button @click="copyKeyToClipboard" class="btn btn-primary btn-sm">
                  Copy
                </button>
              </div>
            </div>
          </div>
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
    <!-- Create API Key Modal -->
    <TransitionRoot as="template" :show="showCreateKeyModal">
      <Dialog class="relative z-50" @close="showCreateKeyModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="" leave="ease-in duration-200" leave-from="" leave-to="opacity-0">
          <div class="fixed inset-0 bg-overlay transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="set-scope relative transform rounded-xl bg-surface shadow-xl transition-all sm:w-full sm:max-w-lg border border-border">
                <div class="px-6 py-5 border-b border-border">
                  <DialogTitle as="div">
                    <span class="kick">[ CREATE API KEY ]</span>
                    <div class="ttl" style="margin-top:6px">Create API Key</div>
                  </DialogTitle>
                  <p class="txt" style="margin-top:6px">API keys provide programmatic access to the Privycs API.</p>
                </div>
                <div class="px-6 py-5 space-y-4">
                  <div>
                    <label class="fl">Name</label>
                    <input v-model="newKeyName" type="text" placeholder="e.g. CI/CD Pipeline, Monitoring Script"
                      class="inp" />
                  </div>
                  <AppCheckboxGroup
                    v-model="newKeyScopes"
                    label="Scopes"
                    layout="inline"
                    :options="['read', 'write', 'admin']"
                  />
                  <div>
                    <label class="fl">Expires in (days)</label>
                    <NumberInput v-model="newKeyExpiry" :min="1" :max="365" class="w-32" />
                  </div>
                </div>
                <div class="px-6 py-4 border-t border-border btnbar" style="justify-content:flex-end">
                  <button @click="showCreateKeyModal = false" class="btn btn-ghost btn-sm">
                    Cancel
                  </button>
                  <button @click="createApiKey" :disabled="!newKeyName.trim()" class="btn btn-primary btn-sm">
                    Create Key
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Password Security Check Modal -->
    <TransitionRoot as="template" :show="showPasswordModal">
      <Dialog class="relative z-50" @close="showPasswordModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to=""
          leave="ease-in duration-200"
          leave-from=""
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to=" translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from=" translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="set-scope relative transform overflow-hidden rounded-lg bg-surface px-4 pt-5 pb-4 text-left shadow-xl ring-1 ring-border transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mx-auto flex size-12 items-center justify-center rounded-full" :class="passwordCheckResult?.secure ? 'bg-success-500/10' : 'bg-error-500/10'">
                    <CheckIcon v-if="passwordCheckResult?.secure" class="size-6 text-success-400" aria-hidden="true" />
                    <ExclamationTriangleIcon v-else class="size-6 text-error-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="div">
                      <span class="kick" :class="{ danger: !passwordCheckResult?.secure }">[ PASSWORD CHECK ]</span>
                      <div class="ttl" style="margin-top:6px">
                        {{ passwordCheckResult?.secure ? 'Password Secure' : 'Password Compromised' }}
                      </div>
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="txt">
                        {{ passwordCheckResult?.message || 'Checking password security...' }}
                      </p>
                      <div v-if="!passwordCheckResult?.secure && passwordCheckResult?.breachCount" class="mt-3 p-3 bg-primary-50 dark:bg-primary-900/20 rounded-md">
                        <p class="text-sm text-primary-700 dark:text-primary-300">
                          This password has been found {{ passwordCheckResult.breachCount.toLocaleString() }} times in data breaches.
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                  <button
                    type="button"
                    class="btn btn-primary btn-sm sm:col-start-2"
                    style="width:100%;justify-content:center"
                    @click="showPasswordModal = false"
                  >
                    Got it
                  </button>
                  <button
                    type="button"
                    class="mt-3 btn btn-ghost btn-sm sm:col-start-1 sm:mt-0"
                    style="width:100%;justify-content:center"
                    @click="showPasswordModal = false"
                  >
                    Close
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Create UI Theme Modal -->
    <TransitionRoot as="template" :show="showCreateUIThemeModal">
      <Dialog class="relative z-50" @close="showCreateUIThemeModal = false">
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
              <DialogPanel class="set-scope relative transform overflow-hidden rounded-lg px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6" style="background-color: var(--ui-modal);">
                <div>
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30">
                    <SwatchIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="div">
                      <span class="kick">[ NEW UI THEME ]</span>
                      <div class="ttl" style="margin-top:6px">Create Custom UI Theme</div>
                    </DialogTitle>
                    <p class="txt" style="margin-top:6px">
                      Customize the background colors for your interface
                    </p>
                  </div>

                  <div class="mt-6 space-y-4">
                    <!-- Theme Name -->
                    <div>
                      <label for="ui-theme-name" class="fl">
                        Theme Name
                      </label>
                      <input
                        type="text"
                        id="ui-theme-name"
                        v-model="newUIThemeName"
                        placeholder="My Custom Theme"
                        class="inp"
                      />
                    </div>

                    <!-- Theme Mode -->
                    <div>
                      <label class="fl">
                        Theme Mode
                      </label>
                      <div class="flex gap-3">
                        <button
                          type="button"
                          @click="newUIThemeMode = 'dark'"
                          class="flex-1 flex items-center justify-center gap-2 px-3 py-2 rounded-lg border-2 transition-all text-sm"
                          :class="[
                            newUIThemeMode === 'dark'
                              ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                              : 'border-border text-text-secondary'
                          ]"
                        >
                          <MoonIcon class="w-4 h-4" />
                          Dark
                        </button>
                        <button
                          type="button"
                          @click="newUIThemeMode = 'light'"
                          class="flex-1 flex items-center justify-center gap-2 px-3 py-2 rounded-lg border-2 transition-all text-sm"
                          :class="[
                            newUIThemeMode === 'light'
                              ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                              : 'border-border text-text-secondary'
                          ]"
                        >
                          <SunIcon class="w-4 h-4" />
                          Light
                        </button>
                      </div>
                    </div>

                    <!-- Color Pickers -->
                    <div>
                      <label class="fl">
                        Colors
                      </label>
                      <div class="grid grid-cols-3 gap-3">
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Sidebar</label>
                          <AppColorPicker v-model="newUIThemeColors.sidebar" />
                        </div>
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Content</label>
                          <AppColorPicker v-model="newUIThemeColors.content" />
                        </div>
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Header</label>
                          <AppColorPicker v-model="newUIThemeColors.header" />
                        </div>
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Card</label>
                          <AppColorPicker v-model="newUIThemeColors.card" />
                        </div>
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Stat Card</label>
                          <AppColorPicker v-model="newUIThemeColors.statCard" />
                        </div>
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Subcard</label>
                          <AppColorPicker v-model="newUIThemeColors.subcard" />
                        </div>
                      </div>
                    </div>

                    <!-- Preview -->
                    <div>
                      <label class="fl">
                        Preview
                      </label>
                      <div
                        class="w-full h-20 rounded-lg overflow-hidden flex border border-border"
                        :style="{ backgroundColor: newUIThemeColors.content }"
                      >
                        <div
                          class="w-1/4 h-full"
                          :style="{ backgroundColor: newUIThemeColors.sidebar }"
                        ></div>
                        <div class="flex-1 p-2">
                          <div
                            class="w-full h-4 rounded-sm mb-2"
                            :style="{ backgroundColor: newUIThemeColors.header }"
                          ></div>
                          <div class="flex gap-2">
                            <div
                              class="flex-1 h-8 rounded-sm"
                              :style="{ backgroundColor: newUIThemeColors.card }"
                            ></div>
                            <div
                              class="w-1/3 h-8 rounded-sm"
                              :style="{ backgroundColor: newUIThemeColors.statCard }"
                            ></div>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <div class="mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                  <button
                    type="button"
                    class="btn btn-primary btn-sm sm:col-start-2"
                    style="width:100%;justify-content:center"
                    @click="handleCreateUITheme"
                  >
                    Create Theme
                  </button>
                  <button
                    type="button"
                    class="mt-3 btn btn-ghost btn-sm sm:col-start-1 sm:mt-0"
                    style="width:100%;justify-content:center"
                    @click="showCreateUIThemeModal = false"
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

    <!-- Delete UI Theme Confirmation Modal -->
    <TransitionRoot as="template" :show="showDeleteUIThemeModal">
      <Dialog class="relative z-50" @close="showDeleteUIThemeModal = false">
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
              <DialogPanel class="set-scope relative transform overflow-hidden rounded-xl px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-md sm:p-6 bg-surface border border-border">
                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-danger-100 dark:bg-danger-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ExclamationTriangleIcon class="h-6 w-6 text-danger-600 dark:text-danger-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle as="div">
                      <span class="kick danger">[ DELETE THEME ]</span>
                      <div class="ttl" style="margin-top:6px">Delete Theme</div>
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="txt">
                        Are you sure you want to delete the theme "<span class="font-medium text-text">{{ themeToDelete?.name }}</span>"? This action cannot be undone.
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
                  <button
                    type="button"
                    class="btn btn-danger btn-sm sm:w-auto"
                    style="width:100%;justify-content:center"
                    @click="confirmDeleteUITheme"
                  >
                    Delete
                  </button>
                  <button
                    type="button"
                    class="mt-3 btn btn-ghost btn-sm sm:mt-0 sm:w-auto"
                    style="width:100%;justify-content:center"
                    @click="showDeleteUIThemeModal = false"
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

    <!-- Edit UI Theme Modal -->
    <TransitionRoot as="template" :show="showEditUIThemeModal">
      <Dialog class="relative z-50" @close="showEditUIThemeModal = false">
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
              <DialogPanel class="set-scope relative transform overflow-hidden rounded-xl px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 bg-surface border border-border">
                <div>
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30">
                    <SwatchIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="div">
                      <span class="kick">[ EDIT THEME ]</span>
                      <div class="ttl" style="margin-top:6px">Edit Theme</div>
                    </DialogTitle>
                    <p class="txt" style="margin-top:6px">
                      Modify your custom theme colors
                    </p>
                  </div>

                  <div class="mt-6 space-y-4">
                    <!-- Theme Name -->
                    <div>
                      <label for="edit-ui-theme-name" class="fl">
                        Theme Name
                      </label>
                      <input
                        type="text"
                        id="edit-ui-theme-name"
                        v-model="editUIThemeName"
                        placeholder="My Custom Theme"
                        class="inp"
                      />
                    </div>

                    <!-- Theme Mode (Read-only) -->
                    <div>
                      <label class="fl">
                        Theme Mode
                      </label>
                      <div class="flex items-center gap-2 px-3 py-2 rounded-lg bg-surface-secondary border border-border">
                        <MoonIcon v-if="editUIThemeMode === 'dark'" class="w-4 h-4 text-text-secondary" />
                        <SunIcon v-else class="w-4 h-4 text-text-secondary" />
                        <span class="txt">{{ editUIThemeMode === 'dark' ? 'Dark' : 'Light' }}</span>
                        <span class="txt-xs ml-auto">(cannot be changed)</span>
                      </div>
                    </div>

                    <!-- Color Pickers -->
                    <div>
                      <label class="fl">
                        Colors
                      </label>
                      <div class="grid grid-cols-3 gap-3">
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Sidebar</label>
                          <AppColorPicker v-model="editUIThemeColors.sidebar" />
                        </div>
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Content</label>
                          <AppColorPicker v-model="editUIThemeColors.content" />
                        </div>
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Header</label>
                          <AppColorPicker v-model="editUIThemeColors.header" />
                        </div>
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Card</label>
                          <AppColorPicker v-model="editUIThemeColors.card" />
                        </div>
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Stat Card</label>
                          <AppColorPicker v-model="editUIThemeColors.statCard" />
                        </div>
                        <div>
                          <label class="txt-xs" style="display:block;margin-bottom:4px">Subcard</label>
                          <AppColorPicker v-model="editUIThemeColors.subcard" />
                        </div>
                      </div>
                    </div>

                    <!-- Preview -->
                    <div>
                      <label class="fl">
                        Preview
                      </label>
                      <div
                        class="w-full h-20 rounded-lg overflow-hidden flex border border-border"
                        :style="{ backgroundColor: editUIThemeColors.content }"
                      >
                        <div
                          class="w-1/4 h-full"
                          :style="{ backgroundColor: editUIThemeColors.sidebar }"
                        ></div>
                        <div class="flex-1 p-2">
                          <div
                            class="w-full h-4 rounded-sm mb-2"
                            :style="{ backgroundColor: editUIThemeColors.header }"
                          ></div>
                          <div class="flex gap-2">
                            <div
                              class="flex-1 h-8 rounded-sm"
                              :style="{ backgroundColor: editUIThemeColors.card }"
                            ></div>
                            <div
                              class="w-1/3 h-8 rounded-sm"
                              :style="{ backgroundColor: editUIThemeColors.statCard }"
                            ></div>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <div class="mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                  <button
                    type="button"
                    class="btn btn-primary btn-sm sm:col-start-2"
                    style="width:100%;justify-content:center"
                    @click="confirmEditUITheme"
                  >
                    Save Changes
                  </button>
                  <button
                    type="button"
                    class="mt-3 btn btn-ghost btn-sm sm:col-start-1 sm:mt-0"
                    style="width:100%;justify-content:center"
                    @click="showEditUIThemeModal = false"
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
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import { useAvatar } from '@/composables/useAvatar'
import { useToast } from '@/composables/useToast'
import { useDialog } from '@/composables/useDialog'
import { apiRequest } from '@/config/api'
import UserAvatar from '@/components/ui/UserAvatar.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import TimezoneModal from '@/components/ui/TimezoneModal.vue'
import AppCheckboxGroup from '@/components/ui/AppCheckboxGroup.vue'
import AppColorPicker from '@/components/ui/AppColorPicker.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import PasskeyManager from '@/components/auth/PasskeyManager.vue'
import NotificationThresholds from '@/components/settings/NotificationThresholds.vue'
import ChartThemeSelector from '@/components/analytics/ChartThemeSelector.vue'
import TelegramWebhookSettings from '@/components/notifications/TelegramWebhookSettings.vue'
import { useUITheme } from '@/composables/useUITheme'
import { SwatchIcon, ComputerDesktopIcon } from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  UserIcon,
  UserCircleIcon,
  ShieldCheckIcon,
  BellIcon,
  MoonIcon,
  SunIcon,
  Cog6ToothIcon,
  EyeIcon,
  EyeSlashIcon,
  CheckIcon,
  ExclamationTriangleIcon,
  DevicePhoneMobileIcon,
  CheckCircleIcon,
  EnvelopeIcon,
  GlobeAltIcon,
  CalendarIcon,
  LanguageIcon,
  KeyIcon,
  PlusIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import { ChevronDownIcon } from '@heroicons/vue/16/solid'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { isDark, toggleTheme } = useTheme()
const { uploadAvatar, removeAvatar, getAvatarUrl, isUploading } = useAvatar()
const { addToast } = useToast()
const { showConfirm, showAlert } = useDialog()

// UI Theme composable
const {
  activeMode: uiMode,
  effectiveMode: uiEffectiveMode,
  darkThemeId,
  lightThemeId,
  darkThemes,
  lightThemes,
  setMode: setUIMode,
  setDarkTheme,
  setLightTheme,
  createUITheme,
  updateUITheme,
  deleteUITheme,
  isUserUITheme,
  UI_THEMES,
  // Font management
  fontSansId,
  fontMonoId,
  setFontSans,
  setFontMono,
  resetFonts,
  FONT_OPTIONS
} = useUITheme()

// UI Theme creation state
const showCreateUIThemeModal = ref(false)
const newUIThemeName = ref('')
const newUIThemeMode = ref('dark')
const newUIThemeColors = ref({
  sidebar: '#1f2937',
  sidebarHover: '#374151',
  sidebarActive: '#4b5563',
  content: '#111827',
  header: '#1f2937',
  card: '#1f2937',
  cardHover: '#374151',
  statCard: '#374151',
  subcard: '#111827'
})

// UI Theme deletion state
const showDeleteUIThemeModal = ref(false)
const themeToDelete = ref<{ id: string; name: string } | null>(null)

// UI Theme editing state
const showEditUIThemeModal = ref(false)
const editUIThemeId = ref('')
const editUIThemeName = ref('')
const editUIThemeMode = ref('dark')
const editUIThemeColors = ref({
  sidebar: '#1f2937',
  content: '#111827',
  header: '#1f2937',
  card: '#1f2937',
  statCard: '#374151',
  subcard: '#111827'
})

// Update default colors when mode changes
watch(newUIThemeMode, (mode) => {
  if (mode === 'dark') {
    newUIThemeColors.value = {
      sidebar: '#1f2937',
      sidebarHover: '#374151',
      sidebarActive: '#4b5563',
      content: '#111827',
      header: '#1f2937',
      card: '#1f2937',
      cardHover: '#374151',
      statCard: '#374151',
      subcard: '#111827'
    }
  } else {
    newUIThemeColors.value = {
      sidebar: '#f3f4f6',
      sidebarHover: '#e5e7eb',
      sidebarActive: '#d1d5db',
      content: '#ffffff',
      header: '#ffffff',
      card: '#ffffff',
      cardHover: '#f9fafb',
      statCard: '#f9fafb',
      subcard: '#f3f4f6'
    }
  }
})

function openCreateUIThemeModal() {
  newUIThemeName.value = ''
  newUIThemeMode.value = 'dark'
  newUIThemeColors.value = {
    sidebar: '#1f2937',
    sidebarHover: '#374151',
    sidebarActive: '#4b5563',
    content: '#111827',
    header: '#1f2937',
    card: '#1f2937',
    cardHover: '#374151',
    statCard: '#374151',
    subcard: '#111827'
  }
  showCreateUIThemeModal.value = true
}

function handleCreateUITheme() {
  if (!newUIThemeName.value.trim()) {
    addToast({
      type: 'error',
      title: 'Error',
      message: 'Please enter a theme name'
    })
    return
  }

  createUITheme(newUIThemeName.value.trim(), newUIThemeMode.value, newUIThemeColors.value)
  showCreateUIThemeModal.value = false
  addToast({
    type: 'success',
    title: 'Theme Created',
    message: `UI theme "${newUIThemeName.value}" has been created and activated.`
  })
}

function handleDeleteUITheme(themeId: string, themeName: string) {
  themeToDelete.value = { id: themeId, name: themeName }
  showDeleteUIThemeModal.value = true
}

function confirmDeleteUITheme() {
  if (themeToDelete.value) {
    const themeName = themeToDelete.value.name
    deleteUITheme(themeToDelete.value.id)
    showDeleteUIThemeModal.value = false
    themeToDelete.value = null
    addToast({
      type: 'success',
      title: 'Theme Deleted',
      message: `UI theme "${themeName}" has been deleted.`
    })
  }
}

function handleEditUITheme(theme: any) {
  editUIThemeId.value = theme.id
  editUIThemeName.value = theme.name
  editUIThemeMode.value = theme.mode
  editUIThemeColors.value = {
    sidebar: theme.colors.sidebar || '#1f2937',
    content: theme.colors.content || '#111827',
    header: theme.colors.header || '#1f2937',
    card: theme.colors.card || '#1f2937',
    statCard: theme.colors.statCard || '#374151',
    subcard: theme.colors.subcard || '#111827'
  }
  showEditUIThemeModal.value = true
}

function confirmEditUITheme() {
  if (!editUIThemeName.value.trim()) {
    addToast({
      type: 'error',
      title: 'Error',
      message: 'Please enter a theme name'
    })
    return
  }

  updateUITheme(editUIThemeId.value, {
    name: editUIThemeName.value.trim(),
    colors: editUIThemeColors.value
  })

  showEditUIThemeModal.value = false
  addToast({
    type: 'success',
    title: 'Theme Updated',
    message: `UI theme "${editUIThemeName.value}" has been updated.`
  })
}

function handleResetFonts() {
  resetFonts()
  addToast({
    type: 'success',
    title: 'Fonts Reset',
    message: 'Fonts have been reset to defaults (Inter & Fira Code).'
  })
}

const user = authStore.user

// Valid tab IDs for validation
const validTabs = ['profile', 'security', 'preferences', 'notifications']

// Initialize activeTab from route param
const getInitialTab = () => {
  const tabFromUrl = route.params.tab as string
  if (validTabs.includes(tabFromUrl)) {
    return tabFromUrl
  }
  return 'profile'
}
const activeTab = ref(getInitialTab())

// ===== API KEYS STATE =====
const apiKeys = ref([])
const apiKeysLoading = ref(false)
const showCreateKeyModal = ref(false)
const newlyCreatedKey = ref('')
const newKeyName = ref('')
const newKeyScopes = ref(['read'])
const newKeyExpiry = ref(90)

async function loadApiKeys() {
  apiKeysLoading.value = true
  try {
    const data = await apiRequest('/api/v1/auth/api-keys')
    apiKeys.value = data?.keys || []
  } catch { apiKeys.value = [] }
  finally { apiKeysLoading.value = false }
}

async function createApiKey() {
  if (!newKeyName.value.trim()) return
  try {
    const data = await apiRequest('/api/v1/auth/api-keys', {
      method: 'POST',
      data: {
        name: newKeyName.value.trim(),
        scopes: newKeyScopes.value,
        expires_in_days: newKeyExpiry.value,
      }
    })
    if (data?.key) {
      newlyCreatedKey.value = data.key
      addToast({ type: 'success', message: 'API key created successfully' })
      showCreateKeyModal.value = false
      newKeyName.value = ''
      loadApiKeys()
    }
  } catch (e) {
    addToast({ type: 'error', message: 'Failed to create API key' })
  }
}

async function revokeApiKey(key) {
  const ok = await showConfirm('Revoke API Key', `Revoke "${key.name}" (${key.prefix}...)? This cannot be undone. Any applications using this key will lose access.`)
  if (!ok) return
  try {
    await apiRequest(`/api/v1/auth/api-keys/${key.id}`, { method: 'DELETE' })
    addToast({ type: 'success', message: 'API key revoked' })
    loadApiKeys()
  } catch {
    addToast({ type: 'error', message: 'Failed to revoke key' })
  }
}

function copyKeyToClipboard() {
  if (navigator.clipboard) {
    navigator.clipboard.writeText(newlyCreatedKey.value)
  } else {
    const ta = document.createElement('textarea')
    ta.value = newlyCreatedKey.value
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
  }
  addToast({ type: 'success', message: 'Copied to clipboard' })
}

function formatRelativeTime(ts) {
  if (!ts) return ''
  const diff = Math.floor((Date.now() - new Date(ts).getTime()) / 1000)
  if (diff < 60) return `${diff}s ago`
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`
  return `${Math.floor(diff / 86400)}d ago`
}

function formatKeyDate(ts) {
  if (!ts) return ''
  return new Date(ts).toLocaleDateString()
}

// Sync activeTab to URL path
watch(activeTab, (newTab) => {
  if (newTab !== route.params.tab) {
    router.replace(`/user-settings/${newTab}`)
  }
  // Load API keys when tab is activated
  if (newTab === 'api-keys') loadApiKeys()
}, { immediate: false })

// Watch for URL changes (e.g., browser back/forward)
watch(() => route.params.tab, (newTab) => {
  if (newTab && validTabs.includes(newTab as string) && newTab !== activeTab.value) {
    activeTab.value = newTab as string
  }
})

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

// Language options
const languageOptions = [
  { value: 'en', label: 'English', flag: '🇺🇸' },
  { value: 'de', label: 'Deutsch', flag: '🇩🇪' },
  { value: 'fr', label: 'Français', flag: '🇫🇷' },
  { value: 'es', label: 'Español', flag: '🇪🇸' }
]

// Date format options
const dateFormatOptions = [
  { value: 'MM/DD/YYYY', label: 'MM/DD/YYYY (US)' },
  { value: 'DD/MM/YYYY', label: 'DD/MM/YYYY (EU)' },
  { value: 'YYYY-MM-DD', label: 'YYYY-MM-DD (ISO)' }
]

// Get current language label
const currentLanguageLabel = computed(() => {
  const lang = languageOptions.find(l => l.value === settings.value.language)
  return lang ? `${lang.flag} ${lang.label}` : 'English'
})

// Get current date format label
const currentDateFormatLabel = computed(() => {
  const format = dateFormatOptions.find(f => f.value === settings.value.date_format)
  return format ? format.label : 'YYYY-MM-DD (ISO)'
})

// Timezone modal state
const showTimezoneModal = ref(false)

// Password change state
const currentPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const showCurrentPassword = ref(false)
const showNewPassword = ref(false)
const showConfirmPassword = ref(false)
const showPasswordModal = ref(false)
const passwordCheckResult = ref(null)
const isChangingPassword = ref(false)

// Pushover configuration state
const pushoverConfig = ref({
  enabled: false,
  user_key: '',
  api_token: '',
  device: '',
  priority: 0,
  sound: 'pushover',
  verified_at: null,
  notifications: {
    security_alerts: true,
    server_status: true,
    vpn_changes: false,
    maintenance: true,
    health_alerts: true,
    certificate_expiry: true
  }
})
const pushoverSaving = ref(false)
const pushoverValidating = ref(false)
const pushoverTesting = ref(false)
const emailSettingsSaving = ref(false)
const showPushoverUserKey = ref(false)
const showPushoverApiToken = ref(false)
const pushoverKeysFetched = ref(false)
const pushoverKeysLoading = ref(false)
const pushoverSounds = ref([
  { id: 'pushover', name: 'Pushover (default)' },
  { id: 'bike', name: 'Bike' },
  { id: 'bugle', name: 'Bugle' },
  { id: 'cashregister', name: 'Cash Register' },
  { id: 'classical', name: 'Classical' },
  { id: 'cosmic', name: 'Cosmic' },
  { id: 'falling', name: 'Falling' },
  { id: 'gamelan', name: 'Gamelan' },
  { id: 'incoming', name: 'Incoming' },
  { id: 'intermission', name: 'Intermission' },
  { id: 'magic', name: 'Magic' },
  { id: 'mechanical', name: 'Mechanical' },
  { id: 'pianobar', name: 'Piano Bar' },
  { id: 'siren', name: 'Siren' },
  { id: 'spacealarm', name: 'Space Alarm' },
  { id: 'tugboat', name: 'Tugboat' },
  { id: 'alien', name: 'Alien Alarm' },
  { id: 'climb', name: 'Climb' },
  { id: 'persistent', name: 'Persistent' },
  { id: 'echo', name: 'Echo' },
  { id: 'updown', name: 'Up Down' },
  { id: 'vibrate', name: 'Vibrate Only' },
  { id: 'none', name: 'None (Silent)' }
])
const pushoverPriorities = ref([
  { value: -2, name: 'Lowest (No sound)' },
  { value: -1, name: 'Low (Quiet)' },
  { value: 0, name: 'Normal' },
  { value: 1, name: 'High' },
  { value: 2, name: 'Emergency' }
])
const emailFrequencyOptions = ref([
  { value: 'immediate', name: 'Immediate' },
  { value: 'hourly', name: 'Hourly Digest' },
  { value: 'daily', name: 'Daily Digest' },
  { value: 'weekly', name: 'Weekly Digest' }
])

// Password validation computed properties
const passwordsMatch = computed(() => {
  if (!newPassword.value || !confirmPassword.value) return false
  return newPassword.value === confirmPassword.value
})

const canChangePassword = computed(() => {
  return currentPassword.value &&
         newPassword.value &&
         confirmPassword.value &&
         passwordsMatch.value &&
         !isChangingPassword.value
})

// Session timeout setting (sync with settings)
const sessionTimeout = computed({
  get: () => settings.value.session_timeout?.toString() || '5',
  set: (value) => {
    const numValue = value === 'never' ? null : parseInt(value)
    settings.value.session_timeout = numValue
    // Auto-save when changed and mark as custom (user manually changed it)
    saveSettings({
      session_timeout: numValue,
      session_timeout_is_custom: true
    })
  }
})

// Session timeout options for AppListbox
const sessionTimeoutOptions = [
  { value: '5', label: '5 minutes' },
  { value: '15', label: '15 minutes' },
  { value: '30', label: '30 minutes' },
  { value: '60', label: '1 hour' },
  { value: '240', label: '4 hours' },
  { value: '480', label: '8 hours' },
  { value: 'never', label: 'Never' }
]

// Load user settings from API
const loadSettings = async () => {
  isLoading.value = true
  try {
    const data = await apiRequest('/api/v1/user/settings')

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
    const data = await apiRequest('/api/v1/user/settings', {
      method: 'PATCH',
      body: JSON.stringify(updates)
    })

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
    const data = await apiRequest('/api/v1/user/settings', {
      method: 'PUT',
      body: JSON.stringify(settings.value)
    })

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

// HaveIBeenPwned check for new password
const checkNewPasswordSecurity = async () => {
  if (!newPassword.value) {
    addToast({
      type: 'warning',
      title: 'Password Check',
      message: 'Please enter a new password to check.',
      duration: 5000
    })
    return
  }

  showPasswordModal.value = true
  passwordCheckResult.value = null

  try {
    // SHA-1 hash the password (HaveIBeenPwned uses SHA-1)
    const encoder = new TextEncoder()
    const data = encoder.encode(newPassword.value)
    const hashBuffer = await crypto.subtle.digest('SHA-1', data)
    const hashArray = new Uint8Array(hashBuffer)
    const hashHex = Array.from(hashArray).map(byte => byte.toString(16).padStart(2, '0')).join('').toUpperCase()

    // Use k-anonymity: send only first 5 characters of hash
    const prefix = hashHex.substring(0, 5)
    const suffix = hashHex.substring(5)

    // Call HaveIBeenPwned API
    const response = await fetch(`https://api.pwnedpasswords.com/range/${prefix}`)
    const text = await response.text()

    // Check if our password hash suffix appears in the results
    const lines = text.split('\n')
    let breachCount = 0

    for (const line of lines) {
      const [hashSuffix, count] = line.trim().split(':')
      if (hashSuffix === suffix) {
        breachCount = parseInt(count)
        break
      }
    }

    passwordCheckResult.value = {
      secure: breachCount === 0,
      breachCount,
      message: breachCount === 0
        ? 'Great! This password has not been found in any known data breaches.'
        : `Warning! This password has been compromised in data breaches.`
    }
  } catch (error) {
    console.error('Password security check failed:', error)
    passwordCheckResult.value = {
      secure: false,
      message: 'Failed to check password security. Please try again.',
      error: true
    }
  }
}

// Change password function
const changePassword = async () => {
  if (!canChangePassword.value) {
    addToast({
      type: 'error',
      title: 'Password Change Error',
      message: 'Please fill all fields correctly before changing password.',
      duration: 5000
    })
    return
  }

  isChangingPassword.value = true

  try {
    const data = await apiRequest('/api/v1/user/change-password', {
      method: 'POST',
      body: JSON.stringify({
        current_password: currentPassword.value,
        new_password: newPassword.value
      })
    })


    if (data.success) {
      // Clear all password fields
      currentPassword.value = ''
      newPassword.value = ''
      confirmPassword.value = ''

      addToast({
        type: 'success',
        title: 'Password Changed',
        message: 'Your password has been successfully updated.',
        duration: 5000
      })
    } else {
      addToast({
        type: 'error',
        title: 'Password Change Failed',
        message: data.message || 'Failed to change password. Please check your current password.',
        duration: 5000
      })
    }
  } catch (error) {
    console.error('Password change error:', error)
    addToast({
      type: 'error',
      title: 'Password Change Error',
      message: 'Failed to change password. Please try again.',
      duration: 5000
    })
  } finally {
    isChangingPassword.value = false
  }
}

// Pushover functions
const loadPushoverConfig = async () => {
  try {
    const data = await apiRequest('/api/v1/user/notifications/pushover')
    if (data.success && data.config) {
      Object.assign(pushoverConfig.value, data.config)
    }
  } catch (error) {
    console.error('Failed to load Pushover config:', error)
  }
}

const fetchPushoverDecryptedKeys = async () => {
  if (pushoverKeysFetched.value || pushoverKeysLoading.value) return

  pushoverKeysLoading.value = true
  try {
    const data = await apiRequest('/api/v1/user/notifications/pushover/keys')
    if (data.success) {
      if (data.user_key) {
        pushoverConfig.value.user_key = data.user_key
      }
      if (data.api_token) {
        pushoverConfig.value.api_token = data.api_token
      }
      pushoverKeysFetched.value = true
    }
  } catch (error) {
    console.error('Failed to fetch decrypted keys:', error)
  } finally {
    pushoverKeysLoading.value = false
  }
}

const togglePushoverUserKeyVisibility = async () => {
  if (!showPushoverUserKey.value && !pushoverKeysFetched.value && pushoverConfig.value.user_key === '********') {
    await fetchPushoverDecryptedKeys()
  }
  showPushoverUserKey.value = !showPushoverUserKey.value
}

const togglePushoverApiTokenVisibility = async () => {
  if (!showPushoverApiToken.value && !pushoverKeysFetched.value && pushoverConfig.value.api_token === '********') {
    await fetchPushoverDecryptedKeys()
  }
  showPushoverApiToken.value = !showPushoverApiToken.value
}

const savePushoverConfig = async () => {
  pushoverSaving.value = true
  try {
    const data = await apiRequest('/api/v1/user/notifications/pushover', {
      method: 'PUT',
      body: JSON.stringify(pushoverConfig.value)
    })

    if (data.success) {
      addToast({
        type: 'success',
        title: 'Pushover Configuration Saved',
        message: 'Your Pushover settings have been updated.',
        duration: 3000
      })
    } else {
      throw new Error(data.error || 'Failed to save configuration')
    }
  } catch (error) {
    console.error('Failed to save Pushover config:', error)
    addToast({
      type: 'error',
      title: 'Save Failed',
      message: error.message || 'Failed to save Pushover configuration.',
      duration: 5000
    })
  } finally {
    pushoverSaving.value = false
  }
}

const isSendingTest = ref(false)
// Send a test notification through the real pipeline to the current user's own
// enabled channels (email + pushover + telegram + webhook).
const sendAllChannelsTest = async () => {
  isSendingTest.value = true
  try {
    const data = await apiRequest('/api/v1/user/notifications/test', { method: 'POST', body: '{}' })
    if (data.success) {
      const n = data.channels_sent || 0
      addToast({
        type: 'success',
        title: 'Test notification sent',
        message: `Dispatched to ${n} channel${n === 1 ? '' : 's'}. Check your inbox / device.`,
        duration: 4000
      })
    } else {
      throw new Error(data.error || 'No enabled notification channels')
    }
  } catch (error) {
    addToast({
      type: 'error',
      title: 'Test failed',
      message: error.message || 'Failed to send test notification.',
      duration: 5000
    })
  } finally {
    isSendingTest.value = false
  }
}

// Save email notification settings
const saveEmailSettings = async () => {
  emailSettingsSaving.value = true
  try {
    const data = await apiRequest('/api/v1/user/notifications/email', {
      method: 'PUT',
      body: JSON.stringify(settings.value.email_notifications)
    })

    if (data.success) {
      addToast({
        type: 'success',
        title: 'Email Settings Saved',
        message: 'Your email notification preferences have been updated.',
        duration: 3000
      })
    } else {
      throw new Error(data.error || 'Failed to save email settings')
    }
  } catch (error) {
    console.error('Failed to save email settings:', error)
    addToast({
      type: 'error',
      title: 'Save Failed',
      message: error.message || 'Failed to save email notification settings.',
      duration: 5000
    })
  } finally {
    emailSettingsSaving.value = false
  }
}

const validatePushoverCredentials = async () => {
  pushoverValidating.value = true
  try {
    const data = await apiRequest('/api/v1/user/notifications/pushover/validate', {
      method: 'POST',
      body: JSON.stringify({
        user_key: pushoverConfig.value.user_key,
        api_token: pushoverConfig.value.api_token
      })
    })

    if (data.success && data.valid) {
      pushoverConfig.value.verified_at = new Date().toISOString()
      addToast({
        type: 'success',
        title: 'Credentials Valid',
        message: 'Your Pushover credentials have been verified.',
        duration: 3000
      })
    } else {
      addToast({
        type: 'error',
        title: 'Validation Failed',
        message: data.errors?.join(', ') || 'Invalid credentials.',
        duration: 5000
      })
    }
  } catch (error) {
    console.error('Pushover validation error:', error)
    addToast({
      type: 'error',
      title: 'Validation Error',
      message: error.message || 'Failed to validate credentials.',
      duration: 5000
    })
  } finally {
    pushoverValidating.value = false
  }
}

const sendTestNotification = async () => {
  pushoverTesting.value = true
  try {
    const data = await apiRequest('/api/v1/user/notifications/pushover/test', {
      method: 'POST'
    })

    if (data.success) {
      addToast({
        type: 'success',
        title: 'Test Notification Sent',
        message: 'Check your device for the test notification.',
        duration: 5000
      })
    } else {
      throw new Error(data.error || 'Failed to send test notification')
    }
  } catch (error) {
    console.error('Test notification error:', error)
    addToast({
      type: 'error',
      title: 'Test Failed',
      message: error.message || 'Failed to send test notification.',
      duration: 5000
    })
  } finally {
    pushoverTesting.value = false
  }
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  return date.toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// Timezone selection
const onTimezoneSelect = (timezone) => {
  settings.value.timezone = timezone
  saveSettings({ timezone })
}

// TOTP state
const totpStatus = ref({
  enabled: false,
  hasBackupCodes: false
})
const showTOTPSetup = ref(false)
const totpSetupStep = ref(1)
const totpSetupData = ref(null)
const totpVerificationCode = ref('')
const setupLoading = ref(false)
const verificationLoading = ref(false)

// TOTP functions
const loadTOTPStatus = async () => {
  try {
    const data = await apiRequest('/api/v1/user/mfa/totp/status')

    if (data.success) {
      totpStatus.value = {
        enabled: data.totp_enabled || false,
        hasBackupCodes: data.has_backup_codes || false
      }
    }
  } catch (error) {
    console.error('Failed to load TOTP status:', error)
  }
}

const startTOTPSetup = () => {
  showTOTPSetup.value = true
  totpSetupStep.value = 1
  totpSetupData.value = null
  totpVerificationCode.value = ''
}

const generateTOTPSecret = async () => {
  setupLoading.value = true
  try {
    const data = await apiRequest('/api/v1/user/mfa/totp/setup', {
      method: 'POST',
      body: JSON.stringify({
        email: user?.email || profileForm.value.email
      })
    })


    if (data.success) {
      totpSetupData.value = data
      addToast({
        type: 'success',
        title: 'TOTP QR Code Generated',
        message: 'Scan the QR code with your authenticator app.',
        duration: 5000
      })
    } else {
      throw new Error(data.message || 'Failed to generate TOTP secret')
    }
  } catch (error) {
    console.error('TOTP setup error:', error)
    addToast({
      type: 'error',
      title: 'TOTP Setup Error',
      message: error.message || 'Failed to generate TOTP secret. Please try again.',
      duration: 5000
    })
  } finally {
    setupLoading.value = false
  }
}

const verifyTOTPSetup = async () => {
  if (!totpVerificationCode.value || totpVerificationCode.value.length !== 6) {
    addToast({
      type: 'error',
      title: 'Invalid Code',
      message: 'Please enter a valid 6-digit TOTP code.',
      duration: 5000
    })
    return
  }

  verificationLoading.value = true
  try {
    const data = await apiRequest('/api/v1/user/mfa/totp/verify', {
      method: 'POST',
      body: JSON.stringify({
        code: totpVerificationCode.value
      })
    })


    if (data.success) {
      totpSetupStep.value = 3
      await loadTOTPStatus()
      addToast({
        type: 'success',
        title: 'TOTP Enabled',
        message: 'Two-factor authentication has been successfully enabled.',
        duration: 5000
      })
    } else {
      throw new Error(data.message || 'TOTP verification failed')
    }
  } catch (error) {
    console.error('TOTP verification error:', error)
    addToast({
      type: 'error',
      title: 'Verification Failed',
      message: error.message || 'Invalid TOTP code. Please try again.',
      duration: 5000
    })
  } finally {
    verificationLoading.value = false
  }
}

const completeTOTPSetup = () => {
  showTOTPSetup.value = false
  totpSetupStep.value = 1
  totpSetupData.value = null
  totpVerificationCode.value = ''
}

const cancelTOTPSetup = () => {
  showTOTPSetup.value = false
  totpSetupStep.value = 1
  totpSetupData.value = null
  totpVerificationCode.value = ''
}

const disableTOTP = async () => {
  const confirmed = await showConfirm({
    title: 'Disable Two-Factor Authentication',
    message: 'Are you sure you want to disable two-factor authentication? This will reduce your account security.',
    danger: true
  })
  if (!confirmed) return

  try {
    const data = await apiRequest('/api/v1/user/mfa/totp/disable', {
      method: 'POST'
    })


    if (data.success) {
      await loadTOTPStatus()
      addToast({
        type: 'success',
        title: 'TOTP Disabled',
        message: 'Two-factor authentication has been disabled.',
        duration: 5000
      })
    } else {
      throw new Error(data.message || 'Failed to disable TOTP')
    }
  } catch (error) {
    console.error('TOTP disable error:', error)
    addToast({
      type: 'error',
      title: 'Disable TOTP Error',
      message: error.message || 'Failed to disable TOTP. Please try again.',
      duration: 5000
    })
  }
}

const showBackupCodes = async () => {
  try {
    const data = await apiRequest('/api/v1/user/mfa/backup-codes')

    if (data.success && data.backup_codes) {
      // Show backup codes in a modal or dedicated view
      const codes = data.backup_codes.join('\n')
      await showAlert({
        title: 'Backup Codes',
        message: `Your backup codes:\n\n${codes}\n\nSave these codes in a secure location.`,
        type: 'info'
      })
    } else {
      throw new Error(data.message || 'No backup codes available')
    }
  } catch (error) {
    console.error('Backup codes error:', error)
    addToast({
      type: 'error',
      title: 'Backup Codes Error',
      message: error.message || 'Failed to retrieve backup codes.',
      duration: 5000
    })
  }
}

const downloadBackupCodes = () => {
  if (totpSetupData.value && totpSetupData.value.backup_codes) {
    const codes = totpSetupData.value.backup_codes.join('\n')
    const blob = new Blob([`Privycs Backup Codes\nGenerated: ${new Date().toISOString()}\n\n${codes}\n\nImportant: Store these codes securely. Each code can only be used once.`],
      { type: 'text/plain' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `privycs-backup-codes-${new Date().toISOString().split('T')[0]}.txt`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)

    addToast({
      type: 'success',
      title: 'Backup Codes Downloaded',
      message: 'Your backup codes have been downloaded. Store them securely.',
      duration: 5000
    })
  }
}


// Load profile information from backend
const loadProfile = async () => {
  try {
    const data = await apiRequest('/api/v1/user/profile')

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
    const data = await apiRequest('/api/v1/user/profile', {
      method: 'PUT',
      body: JSON.stringify(profileForm.value)
    })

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
  },
  {
    id: 'api-keys',
    name: 'API Keys',
    icon: KeyIcon
  }
]

// Initialize component
onMounted(async () => {
  await Promise.all([
    loadSettings(),
    loadProfile(),
    loadTOTPStatus(),
    loadPushoverConfig()
  ])
})
</script>
