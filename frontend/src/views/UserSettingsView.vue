<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-blue-600 to-indigo-600 rounded-lg flex items-center justify-center">
                <UserCircleIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  User Settings
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage your personal account preferences and settings
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Content with Side Navigation -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <div class="flex space-x-6">
        <!-- Side Navigation -->
        <div class="w-64 flex-shrink-0">
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-4 sticky top-6">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4 px-2">User Settings</h3>
            <nav class="space-y-1">
              <button
                v-for="tab in userTabs"
                :key="tab.id"
                @click="activeTab = tab.id"
                class="w-full flex items-center space-x-3 px-3 py-2 rounded-lg transition-colors text-left"
                :class="[
                  activeTab === tab.id
                    ? 'bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300'
                    : 'text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700/50'
                ]"
              >
                <component :is="tab.icon" class="h-5 w-5" />
                <span class="text-sm font-medium">{{ tab.name }}</span>
              </button>
            </nav>
          </div>
        </div>

        <!-- Content Area -->
        <div class="flex-1 min-w-0">

            <!-- Profile Settings -->
            <div v-if="activeTab === 'profile'" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
              <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
                <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Profile Information</h2>
                <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">Update your personal information and profile photo.</p>
              </div>

          <form @submit.prevent="saveProfile" class="px-6 py-6">
              <div class="grid grid-cols-1 gap-x-6 gap-y-6 sm:grid-cols-6">

                <!-- Avatar Section -->
                <div class="col-span-full">
                  <label class="block text-sm/6 font-medium text-gray-900 dark:text-white">Photo</label>
                  <div class="mt-2 flex items-center gap-x-3">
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
                        class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-700 disabled:opacity-50"
                      >
                        <span v-if="isUploading">Uploading...</span>
                        <span v-else>{{ avatarUrl ? 'Change' : 'Upload' }}</span>
                      </button>
                      <button
                        v-if="avatarUrl"
                        type="button"
                        @click="handleRemoveAvatar"
                        class="rounded-md bg-gray-50 dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 hover:bg-gray-100 dark:hover:bg-gray-600"
                      >
                        Remove
                      </button>
                    </div>
                  </div>
                  <p class="mt-1 text-xs text-gray-600 dark:text-gray-400">JPG, PNG, GIF or WebP. Max size 5MB.</p>
                </div>

                <!-- First Name -->
                <div class="sm:col-span-3">
                  <label for="first-name" class="block text-sm/6 font-medium text-gray-900 dark:text-white">First name</label>
                  <div class="mt-2">
                    <input
                      type="text"
                      name="first-name"
                      id="first-name"
                      autocomplete="given-name"
                      v-model="profileForm.firstName"
                      class="block w-full rounded-md bg-white dark:bg-gray-900 px-3 py-1.5 text-base text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 placeholder:text-gray-500 dark:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                    />
                  </div>
                </div>

                <!-- Last Name -->
                <div class="sm:col-span-3">
                  <label for="last-name" class="block text-sm/6 font-medium text-gray-900 dark:text-white">Last name</label>
                  <div class="mt-2">
                    <input
                      type="text"
                      name="last-name"
                      id="last-name"
                      autocomplete="family-name"
                      v-model="profileForm.lastName"
                      class="block w-full rounded-md bg-white dark:bg-gray-900 px-3 py-1.5 text-base text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 placeholder:text-gray-500 dark:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                    />
                  </div>
                </div>

                <!-- Email -->
                <div class="sm:col-span-4">
                  <label for="email" class="block text-sm/6 font-medium text-gray-900 dark:text-white">Email address</label>
                  <div class="mt-2">
                    <input
                      id="email"
                      name="email"
                      type="email"
                      autocomplete="email"
                      v-model="profileForm.email"
                      class="block w-full rounded-md bg-white dark:bg-gray-900 px-3 py-1.5 text-base text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 placeholder:text-gray-500 dark:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                    />
                  </div>
                </div>

                <!-- Note: Username and Job Title not available in current database schema -->

              </div>
            <div class="flex items-center justify-end gap-x-6 border-t border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-700 px-6 py-4">
              <button type="button" class="text-sm/6 font-semibold text-gray-900 dark:text-white hover:text-gray-600 dark:text-gray-400">Cancel</button>
              <button type="submit" :disabled="isSaving" class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white hover:bg-primary-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 disabled:opacity-50">
                {{ isSaving ? 'Saving...' : 'Save Changes' }}
              </button>
            </div>
          </form>
        </div>

        <!-- Security Settings -->
        <div v-if="activeTab === 'security'" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 mt-6">
          <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Security & Privacy</h2>
            <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">Configure security settings and privacy preferences for your account.</p>
          </div>

          <form @submit.prevent class="px-6 py-6">
              <div class="space-y-8">

                <!-- OAuth Notice -->
                <div v-if="(user as any)?.oauth_enabled" class="bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 rounded-lg p-4">
                  <div class="flex">
                    <div class="flex-shrink-0">
                      <svg class="h-5 w-5 text-blue-400" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                        <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a.75.75 0 000 1.5h.253a.25.25 0 01.244.304l-.459 2.066A1.75 1.75 0 0010.747 15H11a.75.75 0 000-1.5h-.253a.25.25 0 01-.244-.304l.459-2.066A1.75 1.75 0 009.253 9H9z" clip-rule="evenodd" />
                      </svg>
                    </div>
                    <div class="ml-3 flex-1 md:flex md:justify-between">
                      <p class="text-sm text-blue-700 dark:text-blue-300">
                        You are using OAuth authentication. Please configure your password and security settings in your OAuth provider.
                      </p>
                    </div>
                  </div>
                </div>

                <!-- Change Password (hidden for OAuth users) -->
                <div v-if="!(user as any)?.oauth_enabled">
                  <h3 class="text-sm/6 font-semibold text-gray-900 dark:text-white">Change Password</h3>
                  <div class="mt-4 space-y-4">
                    <!-- Current Password -->
                    <div>
                      <label for="current-password" class="block text-sm/6 font-medium text-gray-900 dark:text-white">Current password</label>
                      <div class="mt-2 relative">
                        <input
                          :type="showCurrentPassword ? 'text' : 'password'"
                          name="current-password"
                          id="current-password"
                          v-model="currentPassword"
                          class="block w-full rounded-md bg-white dark:bg-gray-900 px-3 py-1.5 pr-10 text-base text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 placeholder:text-gray-500 dark:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                          placeholder="Enter current password to enable changes"
                        />
                        <button
                          type="button"
                          @click="showCurrentPassword = !showCurrentPassword"
                          class="absolute inset-y-0 right-0 pr-3 flex items-center"
                        >
                          <EyeIcon v-if="!showCurrentPassword" class="h-5 w-5 text-gray-500 dark:text-gray-500 hover:text-gray-600 dark:text-gray-400" />
                          <EyeSlashIcon v-else class="h-5 w-5 text-gray-500 dark:text-gray-500 hover:text-gray-600 dark:text-gray-400" />
                        </button>
                      </div>
                      <p class="mt-1 text-xs text-gray-600 dark:text-gray-400">Required to authorize password changes</p>
                    </div>

                    <!-- New Password -->
                    <div>
                      <label for="new-password" class="block text-sm/6 font-medium text-gray-900 dark:text-white">New password</label>
                      <div class="mt-2 flex gap-2">
                        <div class="relative flex-1">
                          <input
                            :type="showNewPassword ? 'text' : 'password'"
                            name="new-password"
                            id="new-password"
                            v-model="newPassword"
                            :disabled="!currentPassword"
                            class="block w-full rounded-md bg-white dark:bg-gray-900 px-3 py-1.5 pr-10 text-base text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 placeholder:text-gray-500 dark:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6 disabled:opacity-50 disabled:cursor-not-allowed"
                            placeholder="Enter new password"
                          />
                          <button
                            type="button"
                            @click="showNewPassword = !showNewPassword"
                            class="absolute inset-y-0 right-0 pr-3 flex items-center"
                          >
                            <EyeIcon v-if="!showNewPassword" class="h-5 w-5 text-gray-500 dark:text-gray-500 hover:text-gray-600 dark:text-gray-400" />
                            <EyeSlashIcon v-else class="h-5 w-5 text-gray-500 dark:text-gray-500 hover:text-gray-600 dark:text-gray-400" />
                          </button>
                        </div>
                        <button
                          type="button"
                          @click="checkNewPasswordSecurity"
                          :disabled="!newPassword"
                          class="px-4 py-1.5 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 rounded-md transition-colors duration-200 flex items-center gap-2 disabled:opacity-50 disabled:cursor-not-allowed"
                        >
                          Check
                        </button>
                      </div>
                      <p class="mt-1 text-xs text-gray-600 dark:text-gray-400">Click "Check" to verify security against known breaches</p>
                    </div>

                    <!-- Confirm New Password -->
                    <div>
                      <label for="confirm-password" class="block text-sm/6 font-medium text-gray-900 dark:text-white">Confirm new password</label>
                      <div class="mt-2 flex gap-2">
                        <div class="relative flex-1">
                          <input
                            :type="showConfirmPassword ? 'text' : 'password'"
                            name="confirm-password"
                            id="confirm-password"
                            v-model="confirmPassword"
                            :disabled="!currentPassword"
                            :class="[
                              'block w-full rounded-md bg-white dark:bg-gray-900 px-3 py-1.5 pr-10 text-base text-gray-900 dark:text-white border placeholder:text-gray-500 dark:text-gray-500 focus:outline-none focus:ring-2 sm:text-sm/6 disabled:opacity-50 disabled:cursor-not-allowed',
                              passwordsMatch ? 'border-green-500 focus:ring-green-500 focus:border-green-500' :
                              (confirmPassword && newPassword && !passwordsMatch) ? 'border-red-500 focus:ring-red-500 focus:border-red-500' :
                              'border-gray-200 dark:border-gray-700 focus:ring-primary-500 focus:border-primary-500'
                            ]"
                            placeholder="Confirm new password"
                          />
                          <button
                            type="button"
                            @click="showConfirmPassword = !showConfirmPassword"
                            class="absolute inset-y-0 right-0 pr-3 flex items-center"
                          >
                            <EyeIcon v-if="!showConfirmPassword" class="h-5 w-5 text-gray-500 dark:text-gray-500 hover:text-gray-600 dark:text-gray-400" />
                            <EyeSlashIcon v-else class="h-5 w-5 text-gray-500 dark:text-gray-500 hover:text-gray-600 dark:text-gray-400" />
                          </button>
                        </div>
                        <div class="w-20 flex items-center justify-center">
                          <CheckIcon v-if="passwordsMatch && confirmPassword && newPassword" class="h-5 w-5 text-green-500" />
                          <ExclamationTriangleIcon v-else-if="confirmPassword && newPassword && !passwordsMatch" class="h-5 w-5 text-red-500" />
                        </div>
                      </div>
                      <p class="mt-1 text-xs" :class="passwordsMatch && confirmPassword && newPassword ? 'text-green-600' : (confirmPassword && newPassword && !passwordsMatch) ? 'text-red-600' : 'text-text-secondary'">
                        {{ passwordsMatch && confirmPassword && newPassword ? 'Passwords match' :
                           (confirmPassword && newPassword && !passwordsMatch) ? 'Passwords do not match' :
                           'Re-enter your new password' }}
                      </p>
                    </div>

                    <!-- Save Button -->
                    <div class="pt-4">
                      <button
                        type="button"
                        @click="changePassword"
                        :disabled="!canChangePassword"
                        class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 rounded-md transition-colors duration-200 disabled:opacity-50 disabled:cursor-not-allowed"
                      >
                        Change Password
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Two-Factor Authentication (hidden for OAuth users) -->
                <div v-if="!(user as any)?.oauth_enabled">
                  <h3 class="text-sm/6 font-semibold text-gray-900 dark:text-white">Two-Factor Authentication (TOTP)</h3>
                  <p class="mt-1 text-sm/6 text-gray-600 dark:text-gray-400">Add an extra layer of security using Google Authenticator or similar TOTP apps</p>

                  <!-- TOTP Status -->
                  <div v-if="!showTOTPSetup" class="mt-4 p-4 rounded-lg border" :class="totpStatus.enabled ? 'bg-green-50 border-green-200 dark:bg-green-900/20 dark:border-green-800' : 'bg-yellow-50 border-yellow-200 dark:bg-yellow-900/20 dark:border-yellow-800'">
                    <div class="flex">
                      <div class="flex-shrink-0">
                        <ShieldCheckIcon v-if="totpStatus.enabled" class="h-5 w-5 text-green-400" aria-hidden="true" />
                        <ExclamationTriangleIcon v-else class="h-5 w-5 text-yellow-400" aria-hidden="true" />
                      </div>
                      <div class="ml-3">
                        <h4 class="text-sm font-medium" :class="totpStatus.enabled ? 'text-green-800 dark:text-green-200' : 'text-yellow-800 dark:text-yellow-200'">
                          {{ totpStatus.enabled ? 'TOTP Enabled' : 'TOTP Not Enabled' }}
                        </h4>
                        <div class="mt-2 text-sm" :class="totpStatus.enabled ? 'text-green-700 dark:text-green-300' : 'text-yellow-700 dark:text-yellow-300'">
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
                            class="text-sm font-medium text-green-800 dark:text-green-200 hover:text-green-900 dark:hover:text-green-100"
                          >
                            Enable TOTP →
                          </button>
                          <template v-else>
                            <button
                              @click="showBackupCodes"
                              type="button"
                              class="text-sm font-medium text-green-800 dark:text-green-200 hover:text-green-900 dark:hover:text-green-100"
                            >
                              View Backup Codes
                            </button>
                            <button
                              @click="disableTOTP"
                              type="button"
                              class="text-sm font-medium text-red-600 hover:text-red-700 dark:text-red-400 dark:hover:text-red-300"
                            >
                              Disable TOTP
                            </button>
                          </template>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- TOTP Setup Wizard -->
                  <div v-if="showTOTPSetup" class="mt-4 p-6 bg-gray-50 dark:bg-gray-700 rounded-lg border border-gray-200 dark:border-gray-700">
                    <div class="mb-6">
                      <h4 class="text-base font-semibold text-gray-900 dark:text-white">Setup TOTP Authentication</h4>
                      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">Follow these steps to enable two-factor authentication</p>
                    </div>

                    <!-- Step 1: Generate QR Code -->
                    <div v-if="totpSetupStep === 1" class="space-y-4">
                      <div class="flex items-center space-x-2 text-sm text-gray-600 dark:text-gray-400">
                        <span class="flex items-center justify-center w-6 h-6 rounded-full bg-primary-600 text-white text-xs font-medium">1</span>
                        <span>Scan QR Code with your authenticator app</span>
                      </div>

                      <div v-if="totpSetupData" class="text-center">
                        <div class="mb-4 flex justify-center">
                          <img :src="totpSetupData.qr_code_url" alt="TOTP QR Code" class="w-48 h-48 border border-gray-200 dark:border-gray-700 rounded-lg" />
                        </div>
                        <p class="text-sm text-gray-600 dark:text-gray-400 mb-2">Can't scan? Enter this secret key manually in your authenticator app:</p>
                        <div class="bg-gray-50 dark:bg-gray-800 p-3 rounded-lg border">
                          <p class="text-xs text-gray-500 dark:text-gray-500 mb-1">Secret Key (Base32):</p>
                          <code class="text-sm font-mono text-gray-900 dark:text-white break-all select-all">{{ totpSetupData.manual_entry_key }}</code>
                        </div>
                        <p class="text-xs text-gray-500 dark:text-gray-500 mt-2">
                          Copy this secret key and paste it into your authenticator app (Google Authenticator, Authy, etc.)
                        </p>
                      </div>

                      <div v-if="!totpSetupData && !setupLoading" class="text-center">
                        <button
                          @click="generateTOTPSecret"
                          type="button"
                          class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 rounded-md"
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
                          class="px-4 py-2 text-sm font-medium text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:border-gray-600 rounded-md"
                        >
                          Cancel
                        </button>
                        <button
                          @click="totpSetupStep = 2"
                          type="button"
                          class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 rounded-md"
                        >
                          Next: Verify Code
                        </button>
                      </div>
                    </div>

                    <!-- Step 2: Verify TOTP Code -->
                    <div v-if="totpSetupStep === 2" class="space-y-4">
                      <div class="flex items-center space-x-2 text-sm text-gray-600 dark:text-gray-400">
                        <span class="flex items-center justify-center w-6 h-6 rounded-full bg-primary-600 text-white text-xs font-medium">2</span>
                        <span>Verify your authenticator app</span>
                      </div>

                      <div>
                        <label for="totp-verify-code" class="block text-sm font-medium text-gray-900 dark:text-white">
                          Enter the 6-digit code from your authenticator app
                        </label>
                        <div class="mt-2">
                          <input
                            type="text"
                            id="totp-verify-code"
                            v-model="totpVerificationCode"
                            maxlength="6"
                            placeholder="123456"
                            class="block w-full rounded-md bg-white dark:bg-gray-900 px-3 py-2 text-base text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 placeholder:text-gray-500 dark:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                          />
                        </div>
                      </div>

                      <div class="flex justify-between space-x-3">
                        <button
                          @click="totpSetupStep = 1"
                          type="button"
                          class="px-4 py-2 text-sm font-medium text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:border-gray-600 rounded-md"
                        >
                          Back
                        </button>
                        <div class="space-x-3">
                          <button
                            @click="cancelTOTPSetup"
                            type="button"
                            class="px-4 py-2 text-sm font-medium text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:border-gray-600 rounded-md"
                          >
                            Cancel
                          </button>
                          <button
                            @click="verifyTOTPSetup"
                            :disabled="!totpVerificationCode || totpVerificationCode.length !== 6 || verificationLoading"
                            type="button"
                            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 rounded-md disabled:opacity-50 disabled:cursor-not-allowed"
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
                      <div class="flex items-center space-x-2 text-sm text-green-600 dark:text-green-400">
                        <CheckIcon class="w-6 h-6 p-1 rounded-full bg-green-100 dark:bg-green-900" />
                        <span>TOTP authentication enabled successfully!</span>
                      </div>

                      <div v-if="totpSetupData && totpSetupData.backup_codes" class="p-4 bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 rounded-lg">
                        <h5 class="font-medium text-yellow-800 dark:text-yellow-200 mb-2">Important: Save Your Backup Codes</h5>
                        <p class="text-sm text-yellow-700 dark:text-yellow-300 mb-3">
                          Store these backup codes in a safe place. Each can only be used once if you lose access to your authenticator app.
                        </p>
                        <div class="grid grid-cols-2 gap-2 font-mono text-sm bg-white dark:bg-gray-800 p-3 rounded border">
                          <div v-for="code in totpSetupData.backup_codes" :key="code" class="text-gray-900 dark:text-white">
                            {{ code }}
                          </div>
                        </div>
                        <button
                          @click="downloadBackupCodes"
                          type="button"
                          class="mt-3 text-sm font-medium text-yellow-800 dark:text-yellow-200 hover:text-yellow-900 dark:hover:text-yellow-100"
                        >
                          Download Backup Codes
                        </button>
                      </div>

                      <div class="flex justify-end">
                        <button
                          @click="completeTOTPSetup"
                          type="button"
                          class="px-4 py-2 text-sm font-medium text-white bg-green-600 hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-green-500 focus:ring-offset-2 rounded-md"
                        >
                          Done
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Passkey Management (hidden for OAuth users) -->
                <div v-if="!(user as any)?.oauth_enabled">
                  <PasskeyManager />
                </div>

                <!-- Session Settings -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-gray-900 dark:text-white">Session Timeout</h3>
                    <p class="text-sm/6 text-gray-600 dark:text-gray-400">Automatically log out after inactivity</p>
                  </div>
                  <div class="grid grid-cols-1">
                    <select v-model="sessionTimeout" class="col-start-1 row-start-1 w-full appearance-none rounded-md bg-white dark:bg-gray-900 py-1.5 pr-8 pl-3 text-base text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="5" selected>5 minutes</option>
                      <option value="15">15 minutes</option>
                      <option value="30">30 minutes</option>
                      <option value="60">1 hour</option>
                      <option value="240">4 hours</option>
                      <option value="480">8 hours</option>
                      <option value="never">Never</option>
                    </select>
                    <ChevronDownIcon class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-gray-600 dark:text-gray-400 sm:size-4" aria-hidden="true" />
                  </div>
                </div>

              </div>
          </form>
        </div>

        <!-- Preferences -->
        <div v-if="activeTab === 'preferences'" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 mt-6">
          <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Display & Preferences</h2>
            <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">Configure display settings and user preferences for optimal experience.</p>
          </div>

          <form class="px-6 py-6">
              <div class="space-y-8">

                <!-- Theme -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-gray-900 dark:text-white">Theme</h3>
                    <p class="text-sm/6 text-gray-600 dark:text-gray-400">Choose your preferred color scheme</p>
                  </div>
                  <button
                    @click="toggleTheme"
                    type="button"
                    :class="[
                      'flex items-center space-x-2 rounded-md border px-3 py-2 text-sm font-semibold transition-colors',
                      isDark
                        ? 'border-primary-500 bg-primary-500/10 text-primary-400'
                        : 'border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900 text-gray-900 dark:text-white hover:bg-white/10'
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
                    <h3 class="text-sm/6 font-semibold text-gray-900 dark:text-white">Language</h3>
                    <p class="text-sm/6 text-gray-600 dark:text-gray-400">Select your preferred language</p>
                  </div>
                  <div class="grid grid-cols-1">
                    <select class="col-start-1 row-start-1 w-full appearance-none rounded-md bg-white dark:bg-gray-900 py-1.5 pr-8 pl-3 text-base text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="en">English</option>
                      <option value="de">Deutsch</option>
                      <option value="fr">Français</option>
                      <option value="es">Español</option>
                    </select>
                    <ChevronDownIcon class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-gray-600 dark:text-gray-400 sm:size-4" aria-hidden="true" />
                  </div>
                </div>

                <!-- Timezone -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-gray-900 dark:text-white">Timezone</h3>
                    <p class="text-sm/6 text-gray-600 dark:text-gray-400">Set your local timezone</p>
                  </div>
                  <button
                    @click="showTimezoneModal = true"
                    type="button"
                    class="inline-flex items-center rounded-md bg-white dark:bg-gray-900 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:bg-gray-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500"
                  >
                    <span class="truncate max-w-48">{{ settings.timezone || 'UTC' }}</span>
                    <ChevronDownIcon class="ml-2 h-4 w-4 text-gray-600 dark:text-gray-400" />
                  </button>
                </div>

                <!-- Date Format -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-gray-900 dark:text-white">Date Format</h3>
                    <p class="text-sm/6 text-gray-600 dark:text-gray-400">Choose date display format</p>
                  </div>
                  <div class="grid grid-cols-1">
                    <select class="col-start-1 row-start-1 w-full appearance-none rounded-md bg-white dark:bg-gray-900 py-1.5 pr-8 pl-3 text-base text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="MM/DD/YYYY">MM/DD/YYYY (US)</option>
                      <option value="DD/MM/YYYY">DD/MM/YYYY (EU)</option>
                      <option value="YYYY-MM-DD">YYYY-MM-DD (ISO)</option>
                    </select>
                    <ChevronDownIcon class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-gray-600 dark:text-gray-400 sm:size-4" aria-hidden="true" />
                  </div>
                </div>

              </div>
          </form>
        </div>

        <!-- Notifications -->
        <div v-if="activeTab === 'notifications'" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 mt-6">
          <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Notification Preferences</h2>
            <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">We'll always let you know about important changes, but you pick what else you want to hear about.</p>
          </div>

          <form class="px-6 py-6">
              <div class="space-y-10">

                <!-- Email Notifications -->
                <fieldset>
                  <legend class="text-sm/6 font-semibold text-gray-900 dark:text-white">By Email</legend>
                  <div class="mt-6 space-y-6">
                    <div class="flex gap-3">
                      <div class="flex h-6 shrink-0 items-center">
                        <div class="group grid size-4 grid-cols-1">
                          <input id="security-alerts" name="security-alerts" type="checkbox" checked class="col-start-1 row-start-1 appearance-none rounded-sm border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900 checked:border-primary-500 checked:bg-primary-600 indeterminate:border-primary-500 indeterminate:bg-primary-600 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 disabled:border-gray-200 dark:border-gray-700 disabled:bg-gray-50 dark:bg-gray-700 disabled:checked:bg-gray-50 dark:bg-gray-700 forced-colors:appearance-auto" />
                          <svg class="pointer-events-none col-start-1 row-start-1 size-3.5 self-center justify-self-center stroke-white group-has-disabled:stroke-gray-500" viewBox="0 0 14 14" fill="none">
                            <path class="opacity-0 group-has-checked:opacity-100" d="M3 8L6 11L11 3.5" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                          </svg>
                        </div>
                      </div>
                      <div class="text-sm/6">
                        <label for="security-alerts" class="font-medium text-gray-900 dark:text-white">Security Alerts</label>
                        <p class="text-gray-600 dark:text-gray-400">Important security events and login attempts</p>
                      </div>
                    </div>

                    <div class="flex gap-3">
                      <div class="flex h-6 shrink-0 items-center">
                        <div class="group grid size-4 grid-cols-1">
                          <input id="server-status" name="server-status" type="checkbox" class="col-start-1 row-start-1 appearance-none rounded-sm border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900 checked:border-primary-500 checked:bg-primary-600 indeterminate:border-primary-500 indeterminate:bg-primary-600 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 disabled:border-gray-200 dark:border-gray-700 disabled:bg-gray-50 dark:bg-gray-700 disabled:checked:bg-gray-50 dark:bg-gray-700 forced-colors:appearance-auto" />
                          <svg class="pointer-events-none col-start-1 row-start-1 size-3.5 self-center justify-self-center stroke-white group-has-disabled:stroke-gray-500" viewBox="0 0 14 14" fill="none">
                            <path class="opacity-0 group-has-checked:opacity-100" d="M3 8L6 11L11 3.5" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                          </svg>
                        </div>
                      </div>
                      <div class="text-sm/6">
                        <label for="server-status" class="font-medium text-gray-900 dark:text-white">Server Status Updates</label>
                        <p class="text-gray-600 dark:text-gray-400">Notifications when servers go online/offline</p>
                      </div>
                    </div>

                    <div class="flex gap-3">
                      <div class="flex h-6 shrink-0 items-center">
                        <div class="group grid size-4 grid-cols-1">
                          <input id="vpn-changes" name="vpn-changes" type="checkbox" class="col-start-1 row-start-1 appearance-none rounded-sm border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900 checked:border-primary-500 checked:bg-primary-600 indeterminate:border-primary-500 indeterminate:bg-primary-600 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 disabled:border-gray-200 dark:border-gray-700 disabled:bg-gray-50 dark:bg-gray-700 disabled:checked:bg-gray-50 dark:bg-gray-700 forced-colors:appearance-auto" />
                          <svg class="pointer-events-none col-start-1 row-start-1 size-3.5 self-center justify-self-center stroke-white group-has-disabled:stroke-gray-500" viewBox="0 0 14 14" fill="none">
                            <path class="opacity-0 group-has-checked:opacity-100" d="M3 8L6 11L11 3.5" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                          </svg>
                        </div>
                      </div>
                      <div class="text-sm/6">
                        <label for="vpn-changes" class="font-medium text-gray-900 dark:text-white">VPN Connection Changes</label>
                        <p class="text-gray-600 dark:text-gray-400">Get notified about VPN peer connections/disconnections</p>
                      </div>
                    </div>

                    <div class="flex gap-3">
                      <div class="flex h-6 shrink-0 items-center">
                        <div class="group grid size-4 grid-cols-1">
                          <input id="maintenance" name="maintenance" type="checkbox" checked class="col-start-1 row-start-1 appearance-none rounded-sm border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900 checked:border-primary-500 checked:bg-primary-600 indeterminate:border-primary-500 indeterminate:bg-primary-600 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 disabled:border-gray-200 dark:border-gray-700 disabled:bg-gray-50 dark:bg-gray-700 disabled:checked:bg-gray-50 dark:bg-gray-700 forced-colors:appearance-auto" />
                          <svg class="pointer-events-none col-start-1 row-start-1 size-3.5 self-center justify-self-center stroke-white group-has-disabled:stroke-gray-500" viewBox="0 0 14 14" fill="none">
                            <path class="opacity-0 group-has-checked:opacity-100" d="M3 8L6 11L11 3.5" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                          </svg>
                        </div>
                      </div>
                      <div class="text-sm/6">
                        <label for="maintenance" class="font-medium text-gray-900 dark:text-white">System Maintenance</label>
                        <p class="text-gray-600 dark:text-gray-400">Scheduled maintenance and system updates</p>
                      </div>
                    </div>
                  </div>
                </fieldset>

                <!-- Email Frequency -->
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-sm/6 font-semibold text-gray-900 dark:text-white">Email Frequency</h3>
                    <p class="text-sm/6 text-gray-600 dark:text-gray-400">How often you receive email notifications</p>
                  </div>
                  <div class="grid grid-cols-1">
                    <select class="col-start-1 row-start-1 w-full appearance-none rounded-md bg-white dark:bg-gray-900 py-1.5 pr-8 pl-3 text-base text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6">
                      <option value="immediate">Immediate</option>
                      <option value="hourly">Hourly Digest</option>
                      <option value="daily">Daily Digest</option>
                      <option value="weekly">Weekly Digest</option>
                    </select>
                    <ChevronDownIcon class="pointer-events-none col-start-1 row-start-1 mr-2 size-5 self-center justify-self-end text-gray-600 dark:text-gray-400 sm:size-4" aria-hidden="true" />
                  </div>
                </div>

              </div>
          </form>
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
          <div class="fixed inset-0 bg-gray-900/50 transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pt-5 pb-4 text-left shadow-xl ring-1 ring-gray-200 dark:ring-gray-700 transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mx-auto flex size-12 items-center justify-center rounded-full" :class="passwordCheckResult?.secure ? 'bg-green-500/10' : 'bg-red-500/10'">
                    <CheckIcon v-if="passwordCheckResult?.secure" class="size-6 text-green-400" aria-hidden="true" />
                    <ExclamationTriangleIcon v-else class="size-6 text-red-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="h3" class="text-base font-semibold text-gray-900 dark:text-white">
                      {{ passwordCheckResult?.secure ? 'Password Secure' : 'Password Compromised' }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-600 dark:text-gray-400">
                        {{ passwordCheckResult?.message || 'Checking password security...' }}
                      </p>
                      <div v-if="!passwordCheckResult?.secure && passwordCheckResult?.breachCount" class="mt-3 p-3 bg-red-50 dark:bg-red-900/20 rounded-md">
                        <p class="text-sm text-red-700 dark:text-red-300">
                          This password has been found {{ passwordCheckResult.breachCount.toLocaleString() }} times in data breaches.
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                  <button
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 sm:col-start-2"
                    @click="showPasswordModal = false"
                  >
                    Got it
                  </button>
                  <button
                    type="button"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-gray-50 dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-gray-200 dark:ring-gray-700 hover:bg-gray-100 dark:bg-gray-600 sm:col-start-1 sm:mt-0"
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
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import { useAvatar } from '@/composables/useAvatar'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import UserAvatar from '@/components/ui/UserAvatar.vue'
import TimezoneModal from '@/components/ui/TimezoneModal.vue'
import PasskeyManager from '@/components/auth/PasskeyManager.vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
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
  ExclamationTriangleIcon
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
  if (!confirm('Are you sure you want to disable two-factor authentication? This will reduce your account security.')) {
    return
  }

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
      alert(`Your backup codes:\n\n${codes}\n\nSave these codes in a secure location.`)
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
  }
]

// Initialize component
onMounted(async () => {
  await Promise.all([
    loadSettings(),
    loadProfile(),
    loadTOTPStatus()
  ])
})
</script>
