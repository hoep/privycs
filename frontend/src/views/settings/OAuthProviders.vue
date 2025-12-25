<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <!-- Header -->
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white">OAuth Identity Providers</h2>
      <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
        Configure external OAuth providers for user authentication (Google, Microsoft, GitHub, etc.)
      </p>
    </div>

    <!-- Providers List -->
    <div class="space-y-6">
      <!-- Add Provider Button -->
      <div class="flex justify-end">
        <button
          @click="showCreateModal = true"
          type="button"
          class="inline-flex items-center gap-x-2 rounded-md bg-secondary-600 px-3.5 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-secondary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-secondary-600"
        >
          <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
          Add OAuth Provider
        </button>
      </div>

      <!-- Providers List -->
      <div v-if="providers.length > 0" class="divide-y divide-gray-200 dark:divide-gray-700">
        <div
          v-for="provider in providers"
          :key="provider.id"
          class="py-4 flex items-center justify-between hover:bg-gray-50 dark:hover:bg-gray-700/50 px-2 rounded-lg transition-colors"
        >
          <!-- Left Side: Icon + Info -->
          <div class="flex items-center space-x-4 flex-1 min-w-0">
            <!-- Provider Icon -->
            <div
              class="flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-lg p-2.5"
              :style="{
                backgroundColor: 'transparent',
                border: '1px solid rgba(229, 231, 235, 0.5)'
              }"
            >
              <!-- Custom/Uploaded Icon -->
              <img
                v-if="provider.icon_url && (provider.provider_type === 'custom' || provider.provider_type === 'authentik')"
                :src="provider.icon_url"
                :alt="provider.name"
                class="h-7 w-7 object-contain"
              />

              <!-- GitHub Icon -->
              <svg
                v-else-if="provider.provider_type === 'github'"
                class="h-7 w-7"
                fill="currentColor"
                viewBox="0 0 24 24"
              >
                <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
              </svg>

              <!-- Google Icon -->
              <svg
                v-else-if="provider.provider_type === 'google'"
                class="h-7 w-7"
                viewBox="0 0 24 24"
              >
                <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
                <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
                <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
                <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
              </svg>

              <!-- Apple Icon -->
              <svg
                v-else-if="provider.provider_type === 'apple'"
                class="h-7 w-7"
                fill="currentColor"
                viewBox="0 0 24 24"
              >
                <path d="M17.05 20.28c-.98.95-2.05.8-3.08.35-1.09-.46-2.09-.48-3.24 0-1.44.62-2.2.44-3.06-.35C2.79 15.25 3.51 7.59 9.05 7.31c1.35.07 2.29.74 3.08.8 1.18-.24 2.31-.93 3.57-.84 1.51.12 2.65.72 3.4 1.8-3.12 1.87-2.38 5.98.48 7.13-.57 1.5-1.31 2.99-2.54 4.09l.01-.01zM12.03 7.25c-.15-2.23 1.66-4.07 3.74-4.25.29 2.58-2.34 4.5-3.74 4.25z"/>
              </svg>

              <!-- Discord Icon -->
              <svg
                v-else-if="provider.provider_type === 'discord'"
                class="h-7 w-7"
                fill="currentColor"
                viewBox="0 0 24 24"
              >
                <path d="M20.317 4.37a19.791 19.791 0 0 0-4.885-1.515a.074.074 0 0 0-.079.037c-.21.375-.444.864-.608 1.25a18.27 18.27 0 0 0-5.487 0a12.64 12.64 0 0 0-.617-1.25a.077.077 0 0 0-.079-.037A19.736 19.736 0 0 0 3.677 4.37a.07.07 0 0 0-.032.027C.533 9.046-.32 13.58.099 18.057a.082.082 0 0 0 .031.057a19.9 19.9 0 0 0 5.993 3.03a.078.078 0 0 0 .084-.028a14.09 14.09 0 0 0 1.226-1.994a.076.076 0 0 0-.041-.106a13.107 13.107 0 0 1-1.872-.892a.077.077 0 0 1-.008-.128a10.2 10.2 0 0 0 .372-.292a.074.074 0 0 1 .077-.01c3.928 1.793 8.18 1.793 12.062 0a.074.074 0 0 1 .078.01c.12.098.246.198.373.292a.077.077 0 0 1-.006.127a12.299 12.299 0 0 1-1.873.892a.077.077 0 0 0-.041.107c.36.698.772 1.362 1.225 1.993a.076.076 0 0 0 .084.028a19.839 19.839 0 0 0 6.002-3.03a.077.077 0 0 0 .032-.054c.5-5.177-.838-9.674-3.549-13.66a.061.061 0 0 0-.031-.03zM8.02 15.33c-1.183 0-2.157-1.085-2.157-2.419c0-1.333.956-2.419 2.157-2.419c1.21 0 2.176 1.096 2.157 2.42c0 1.333-.956 2.418-2.157 2.418zm7.975 0c-1.183 0-2.157-1.085-2.157-2.419c0-1.333.955-2.419 2.157-2.419c1.21 0 2.176 1.096 2.157 2.42c0 1.333-.946 2.418-2.157 2.418z"/>
              </svg>

              <!-- GitLab Icon -->
              <svg
                v-else-if="provider.provider_type === 'gitlab'"
                class="h-7 w-7"
                viewBox="0 0 24 24"
              >
                <path fill="#E24329" d="M23.955 13.587l-1.342-4.135-2.664-8.189a.455.455 0 0 0-.867 0L16.418 9.45H7.582L4.918 1.263a.455.455 0 0 0-.867 0L1.387 9.452.045 13.587a.924.924 0 0 0 .331 1.023L12 23.054l11.624-8.443a.924.924 0 0 0 .331-1.024"/>
                <path fill="#FC6D26" d="M12 23.054l4.418-13.605H7.582z"/>
                <path fill="#FCA326" d="M12 23.054l-4.418-13.605H1.387z"/>
                <path fill="#FC6D26" d="M1.387 9.452l-1.342 4.135a.924.924 0 0 0 .331 1.023L12 23.054z"/>
              </svg>

              <!-- Generic fallback icon -->
              <svg
                v-else
                class="h-7 w-7"
                fill="currentColor"
                viewBox="0 0 20 20"
              >
                <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd"/>
              </svg>
            </div>

            <!-- Provider Info -->
            <div class="flex-1 min-w-0">
              <div class="flex items-center space-x-2">
                <h3 class="text-sm font-medium text-gray-900 dark:text-white truncate">
                  {{ provider.name }}
                </h3>
                <span
                  :class="[
                    'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset',
                    provider.enabled
                      ? 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/20'
                      : 'bg-gray-50 text-gray-600 ring-gray-500/10 dark:bg-gray-400/10 dark:text-gray-400 dark:ring-gray-400/20'
                  ]"
                >
                  {{ provider.enabled ? 'Enabled' : 'Disabled' }}
                </span>
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-1 capitalize">
                {{ provider.provider_type }} • Order: {{ provider.display_order }}
              </p>
            </div>
          </div>

          <!-- Right Side: Actions -->
          <div class="flex items-center space-x-2">
            <button
              @click="editProvider(provider)"
              class="inline-flex items-center px-3 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white"
              title="Edit provider"
            >
              <PencilIcon class="h-5 w-5" />
            </button>
            <button
              @click="confirmDeleteProvider(provider)"
              class="inline-flex items-center px-3 py-2 text-sm font-medium text-error-600 dark:text-error-400 hover:text-error-800 dark:hover:text-error-300"
              title="Delete provider"
            >
              <TrashIcon class="h-5 w-5" />
            </button>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="text-center py-12">
        <UserGroupIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No OAuth providers</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          Get started by adding your first OAuth provider.
        </p>
        <div class="mt-6">
          <button
            @click="showCreateModal = true"
            type="button"
            class="inline-flex items-center rounded-md bg-secondary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-secondary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-secondary-600"
          >
            <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" aria-hidden="true" />
            Add OAuth Provider
          </button>
        </div>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <TransitionRoot as="template" :show="showCreateModal || showEditModal">
      <Dialog class="relative z-50" @close="closeModal">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pt-5 pb-4 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
                <form @submit.prevent="saveProvider">
                  <div>
                    <div class="mt-3 text-center sm:mt-0 sm:text-left">
                      <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                        {{ isEditMode ? 'Edit OAuth Provider' : 'Add OAuth Provider' }}
                      </DialogTitle>

                      <div class="mt-6 space-y-6">
                        <!-- Provider Type -->
                        <div>
                          <label for="provider-type" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white mb-2">
                            Provider Type
                          </label>
                          <Menu as="div" class="relative w-full">
                            <MenuButton
                              :disabled="isEditMode"
                              :class="[
                                'inline-flex w-full justify-between items-center gap-x-1.5 rounded-md px-3 py-2 text-sm font-semibold shadow-sm ring-1 ring-inset',
                                isEditMode
                                  ? 'bg-gray-100 dark:bg-gray-800 text-gray-500 dark:text-gray-500 ring-gray-300 dark:ring-gray-700 cursor-not-allowed'
                                  : 'bg-white dark:bg-gray-700 text-gray-900 dark:text-white ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600'
                              ]"
                            >
                              <span class="flex items-center gap-x-2">
                                <span v-if="providerForm.provider_type" v-html="getProviderIconSVG(providerForm.provider_type)" class="flex-shrink-0"></span>
                                <GlobeAltIcon v-else class="h-5 w-5 flex-shrink-0 text-gray-400" />
                                {{ selectedProviderLabel }}
                              </span>
                              <ChevronDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                            </MenuButton>
                            <transition
                              enter-active-class="transition ease-out duration-100"
                              enter-from-class="transform opacity-0 scale-95"
                              enter-to-class="transform opacity-100 scale-100"
                              leave-active-class="transition ease-in duration-75"
                              leave-from-class="transform opacity-100 scale-100"
                              leave-to-class="transform opacity-0 scale-95"
                            >
                              <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left divide-y divide-gray-200 dark:divide-gray-700 rounded-md bg-white dark:bg-gray-800 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                                <div class="py-1">
                                  <MenuItem v-for="option in providerOptions" :key="option.value" v-slot="{ active }">
                                    <button
                                      @click="providerForm.provider_type = option.value"
                                      :class="[
                                        active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300',
                                        'flex items-center px-4 py-2 text-sm w-full text-left'
                                      ]"
                                    >
                                      <span
                                        v-html="getProviderIconSVG(option.value)"
                                        :class="[
                                          active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400',
                                          'mr-3 flex-shrink-0'
                                        ]"
                                      ></span>
                                      {{ option.label }}
                                    </button>
                                  </MenuItem>
                                </div>
                              </MenuItems>
                            </transition>
                          </Menu>
                        </div>

                        <!-- Provider Name -->
                        <div>
                          <label for="provider-name" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                            Provider Name
                          </label>
                          <input
                            id="provider-name"
                            v-model="providerForm.name"
                            type="text"
                            required
                            placeholder="e.g., Company Google SSO"
                            class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                          />
                        </div>

                        <!-- OAuth Credentials -->
                        <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
                          <div>
                            <label for="client-id" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Client ID
                            </label>
                            <input
                              id="client-id"
                              v-model="providerForm.client_id"
                              type="text"
                              required
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                            />
                          </div>

                          <div>
                            <label for="client-secret" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Client Secret
                            </label>
                            <div class="mt-2 relative">
                              <input
                                id="client-secret"
                                v-model="providerForm.client_secret"
                                :type="showClientSecret ? 'text' : 'password'"
                                :required="!isEditMode"
                                :placeholder="isEditMode ? 'Leave empty to keep current secret' : ''"
                                class="block w-full rounded-md border-0 py-1.5 pr-10 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                              />
                              <button
                                type="button"
                                @click="showClientSecret = !showClientSecret"
                                class="absolute inset-y-0 right-0 flex items-center pr-3"
                              >
                                <EyeIcon v-if="!showClientSecret" class="h-4 w-4 text-gray-400" />
                                <EyeSlashIcon v-else class="h-4 w-4 text-gray-400" />
                              </button>
                            </div>
                          </div>
                        </div>

                        <!-- Redirect URI Information (for ALL providers) -->
                        <div class="bg-info-50 dark:bg-info-900/20 rounded-lg p-4 border border-info-200 dark:border-info-800">
                          <h4 class="text-sm font-medium text-info-900 dark:text-info-200 mb-2">
                            OAuth Configuration Instructions
                          </h4>
                          <p class="text-sm text-info-700 dark:text-info-300 mb-3">
                            Configure this redirect URI in your OAuth provider settings:
                          </p>
                          <div class="bg-white dark:bg-gray-800 rounded border border-info-300 dark:border-info-700 p-2">
                            <code class="text-sm text-gray-900 dark:text-gray-100 break-all">
                              {{ isEditMode && providerForm.id
                                ? `${locationOrigin}/api/v1/oauth/callback/${providerForm.id}`
                                : `${locationOrigin}/api/v1/oauth/callback/{provider_id}` }}
                            </code>
                          </div>
                          <p v-if="!isEditMode" class="text-xs text-info-600 dark:text-info-400 mt-2">
                            The provider ID will be generated after creating this provider.
                          </p>
                        </div>

                        <!-- OAuth URLs (for custom providers) -->
                        <div v-if="providerForm.provider_type === 'custom'" class="space-y-4">
                          <div>
                            <label for="auth-url" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Authorization URL
                            </label>
                            <input
                              id="auth-url"
                              v-model="providerForm.auth_url"
                              type="url"
                              required
                              placeholder="https://example.com/oauth/authorize"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                          </div>

                          <div>
                            <label for="token-url" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Token URL
                            </label>
                            <input
                              id="token-url"
                              v-model="providerForm.token_url"
                              type="url"
                              required
                              placeholder="https://example.com/oauth/token"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                          </div>

                          <div>
                            <label for="user-info-url" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              User Info URL
                            </label>
                            <input
                              id="user-info-url"
                              v-model="providerForm.user_info_url"
                              type="url"
                              required
                              placeholder="https://example.com/api/user"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                          </div>

                          <div>
                            <label for="scopes" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              OAuth Scopes
                            </label>
                            <input
                              id="scopes"
                              v-model="scopesString"
                              type="text"
                              placeholder="openid email profile"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                              Space-separated list of OAuth scopes to request
                            </p>
                          </div>
                        </div>

                        <!-- UI Configuration -->
                        <div class="space-y-4">
                          <div>
                            <label for="button-text" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Button Text
                            </label>
                            <input
                              id="button-text"
                              v-model="providerForm.button_text"
                              type="text"
                              placeholder="Sign in with Provider"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                          </div>

                          <div class="space-y-4">
                            <div class="flex items-center justify-between">
                              <h4 class="text-sm font-medium text-gray-900 dark:text-white">Button Appearance</h4>
                              <button
                                v-if="providerForm.provider_type && providerForm.provider_type !== 'custom'"
                                @click="applyDefaultColors"
                                type="button"
                                class="inline-flex items-center px-3 py-1.5 border border-gray-300 dark:border-gray-600 shadow-sm text-xs font-medium rounded-md text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
                              >
                                <svg class="h-4 w-4 mr-1.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                                </svg>
                                Use Default Brand Colors
                              </button>
                            </div>

                            <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
                              <div>
                                <label for="button-color" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                                  Button Color
                                </label>
                                <input
                                  id="button-color"
                                  v-model="providerForm.button_color"
                                  type="color"
                                  class="mt-2 block w-full h-10 rounded-md border-0 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                                />
                              </div>

                              <div>
                                <label for="button-opacity" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                                  Button Opacity ({{ providerForm.button_opacity }}%)
                                </label>
                                <input
                                  id="button-opacity"
                                  v-model.number="providerForm.button_opacity"
                                  type="range"
                                  min="0"
                                  max="100"
                                  step="5"
                                  class="mt-2 block w-full h-10 rounded-md"
                                />
                                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Transparency: 0% = transparent, 100% = opaque</p>
                              </div>
                            </div>

                            <div class="grid grid-cols-1 gap-6 sm:grid-cols-2 mt-4">
                              <div>
                                <label for="button-text-color" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                                  Text Color (Light Mode)
                                </label>
                                <input
                                  id="button-text-color"
                                  v-model="providerForm.button_text_color"
                                  type="color"
                                  class="mt-2 block w-full h-10 rounded-md border-0 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                                />
                                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Text color for light theme</p>
                              </div>

                              <div>
                                <label for="button-text-color-dark" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                                  Text Color (Dark Mode)
                                </label>
                                <input
                                  id="button-text-color-dark"
                                  v-model="providerForm.button_text_color_dark"
                                  type="color"
                                  class="mt-2 block w-full h-10 rounded-md border-0 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                                />
                                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Text color for dark theme</p>
                              </div>
                            </div>
                          </div>

                          <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
                            <div>
                              <label for="icon-url" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                                Icon URL (Light Mode)
                              </label>
                              <input
                                id="icon-url"
                                v-model="providerForm.icon_url"
                                type="text"
                                placeholder="https://example.com/icon-light.svg"
                                class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                              />
                              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">URL to provider logo (recommended: SVG, 48x48px)</p>
                            </div>

                            <div>
                              <label for="icon-dark-url" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                                Icon URL (Dark Mode)
                              </label>
                              <input
                                id="icon-dark-url"
                                v-model="providerForm.icon_dark_url"
                                type="text"
                                placeholder="https://example.com/icon-dark.svg"
                                class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                              />
                              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Optional: Different icon for dark mode</p>
                            </div>
                          </div>

                          <div>
                            <label for="display-order" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Display Order
                            </label>
                            <input
                              id="display-order"
                              v-model.number="providerForm.display_order"
                              type="number"
                              min="0"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-secondary-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                            />
                          </div>
                        </div>

                        <!-- Settings -->
                        <fieldset>
                          <legend class="text-sm font-semibold leading-6 text-gray-900 dark:text-white">Settings</legend>
                          <div class="mt-4 space-y-4">
                            <div class="flex items-center">
                              <input
                                id="enabled"
                                v-model="providerForm.enabled"
                                type="checkbox"
                                class="h-4 w-4 rounded border-gray-300 text-secondary-600 focus:ring-secondary-600 dark:border-gray-600 dark:bg-gray-700"
                              />
                              <label for="enabled" class="ml-3 text-sm leading-6 text-gray-900 dark:text-white">
                                Enabled
                              </label>
                            </div>

                            <div class="flex items-center">
                              <input
                                id="allow-registration"
                                v-model="providerForm.allow_registration"
                                type="checkbox"
                                class="h-4 w-4 rounded border-gray-300 text-secondary-600 focus:ring-secondary-600 dark:border-gray-600 dark:bg-gray-700"
                              />
                              <label for="allow-registration" class="ml-3 text-sm leading-6 text-gray-900 dark:text-white">
                                Allow new user registration
                              </label>
                            </div>

                            <div class="flex items-center">
                              <input
                                id="auto-link"
                                v-model="providerForm.auto_link_accounts"
                                type="checkbox"
                                class="h-4 w-4 rounded border-gray-300 text-secondary-600 focus:ring-secondary-600 dark:border-gray-600 dark:bg-gray-700"
                              />
                              <label for="auto-link" class="ml-3 text-sm leading-6 text-gray-900 dark:text-white">
                                Auto-link accounts with same email
                              </label>
                            </div>

                            <div class="flex items-center">
                              <input
                                id="pkce-enabled"
                                v-model="providerForm.pkce_enabled"
                                type="checkbox"
                                class="h-4 w-4 rounded border-gray-300 text-secondary-600 focus:ring-secondary-600 dark:border-gray-600 dark:bg-gray-700"
                              />
                              <label for="pkce-enabled" class="ml-3 text-sm leading-6 text-gray-900 dark:text-white">
                                Use PKCE for enhanced security
                              </label>
                            </div>
                          </div>
                        </fieldset>
                      </div>
                    </div>
                  </div>

                  <!-- Modal Actions -->
                  <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                    <button
                      type="submit"
                      :disabled="isSaving"
                      class="inline-flex w-full justify-center rounded-md bg-secondary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-secondary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-secondary-600 sm:col-start-2 disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ArrowPathIcon v-if="isSaving" class="w-4 h-4 mr-2 animate-spin" />
                      {{ isSaving ? 'Saving...' : (isEditMode ? 'Update Provider' : 'Create Provider') }}
                    </button>
                    <button
                      type="button"
                      @click="closeModal"
                      class="mt-3 inline-flex w-full justify-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 sm:col-start-1 sm:mt-0 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:hover:bg-gray-600"
                    >
                      Cancel
                    </button>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Delete Confirmation Modal -->
    <TransitionRoot as="template" :show="showDeleteModal">
      <Dialog class="relative z-50" @close="showDeleteModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pt-5 pb-4 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-error-100 sm:mx-0 sm:h-10 sm:w-10 dark:bg-error-900/20">
                    <ExclamationTriangleIcon class="h-6 w-6 text-error-600 dark:text-error-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                      Delete OAuth Provider
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        Are you sure you want to delete "{{ providerToDelete?.name }}"? This action cannot be undone and may affect users who rely on this provider for authentication.
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    type="button"
                    @click="deleteProvider"
                    :disabled="isDeleting"
                    class="inline-flex w-full justify-center rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <ArrowPathIcon v-if="isDeleting" class="w-4 h-4 mr-2 animate-spin" />
                    {{ isDeleting ? 'Deleting...' : 'Delete' }}
                  </button>
                  <button
                    type="button"
                    @click="showDeleteModal = false"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 sm:mt-0 sm:w-auto dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:hover:bg-gray-600"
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
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import {
  PlusIcon,
  PencilIcon,
  TrashIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  UserGroupIcon,
  EyeIcon,
  EyeSlashIcon,
  ArrowPathIcon,
  ClockIcon,
  ChevronDownIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'

const { addToast } = useToast()

// Get window location origin for redirect URI display
const locationOrigin = computed(() => {
  if (typeof window !== 'undefined') {
    return window.location.origin
  }
  return ''
})

// State
const providers = ref([])
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showDeleteModal = ref(false)
const isEditMode = ref(false)
const isSaving = ref(false)
const isDeleting = ref(false)
const isTestingProvider = ref(false)
const showClientSecret = ref(false)
const providerToDelete = ref(null)

// Form data
const providerForm = reactive({
  id: '',
  name: '',
  provider_type: '',
  client_id: '',
  client_secret: '',
  auth_url: '',
  token_url: '',
  user_info_url: '',
  scopes: [],
  button_text: '',
  button_color: '#000000',
  button_opacity: 100,
  button_text_color: '#000000',
  button_text_color_dark: '#FFFFFF',
  icon_url: '',
  icon_dark_url: '',
  display_order: 0,
  enabled: true,
  allow_registration: true,
  auto_link_accounts: false,
  pkce_enabled: true,
  state_verification: true
})

// Computed for scopes
const scopesString = computed({
  get: () => Array.isArray(providerForm.scopes) ? providerForm.scopes.join(' ') : '',
  set: (value) => {
    providerForm.scopes = value.split(' ').filter(s => s.trim())
  }
})

// Provider options for dropdown with display names
const providerOptions = [
  { value: 'google', label: 'Google', color: '#4285F4' },
  { value: 'github', label: 'GitHub', color: '#24292e' },
  { value: 'gitlab', label: 'GitLab', color: '#FC6D26' },
  { value: 'discord', label: 'Discord', color: '#5865F2' },
  { value: 'custom', label: 'Custom OAuth 2.0', color: '#6366f1' }
]

// Get selected provider display name
const selectedProviderLabel = computed(() => {
  if (!providerForm.provider_type) return 'Select provider type'
  const provider = providerOptions.find(p => p.value === providerForm.provider_type)
  return provider ? provider.label : 'Select provider type'
})

// Get provider icon component (returns SVG markup as string for use in template)
const getProviderIconSVG = (providerType: string) => {
  const svgClass = 'h-5 w-5'

  switch (providerType) {
    case 'github':
      return `<svg class="${svgClass}" fill="currentColor" viewBox="0 0 24 24"><path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/></svg>`

    case 'google':
      return `<svg class="${svgClass}" viewBox="0 0 24 24"><path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/><path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/><path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/><path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/></svg>`

    case 'apple':
      return `<svg class="${svgClass}" fill="currentColor" viewBox="0 0 24 24"><path d="M17.05 20.28c-.98.95-2.05.8-3.08.35-1.09-.46-2.09-.48-3.24 0-1.44.62-2.2.44-3.06-.35C2.79 15.25 3.51 7.59 9.05 7.31c1.35.07 2.29.74 3.08.8 1.18-.24 2.31-.93 3.57-.84 1.51.12 2.65.72 3.4 1.8-3.12 1.87-2.38 5.98.48 7.13-.57 1.5-1.31 2.99-2.54 4.09l.01-.01zM12.03 7.25c-.15-2.23 1.66-4.07 3.74-4.25.29 2.58-2.34 4.5-3.74 4.25z"/></svg>`

    case 'discord':
      return `<svg class="${svgClass}" fill="currentColor" viewBox="0 0 24 24"><path d="M20.317 4.37a19.791 19.791 0 0 0-4.885-1.515a.074.074 0 0 0-.079.037c-.21.375-.444.864-.608 1.25a18.27 18.27 0 0 0-5.487 0a12.64 12.64 0 0 0-.617-1.25a.077.077 0 0 0-.079-.037A19.736 19.736 0 0 0 3.677 4.37a.07.07 0 0 0-.032.027C.533 9.046-.32 13.58.099 18.057a.082.082 0 0 0 .031.057a19.9 19.9 0 0 0 5.993 3.03a.078.078 0 0 0 .084-.028a14.09 14.09 0 0 0 1.226-1.994a.076.076 0 0 0-.041-.106a13.107 13.107 0 0 1-1.872-.892a.077.077 0 0 1-.008-.128a10.2 10.2 0 0 0 .372-.292a.074.074 0 0 1 .077-.01c3.928 1.793 8.18 1.793 12.062 0a.074.074 0 0 1 .078.01c.12.098.246.198.373.292a.077.077 0 0 1-.006.127a12.299 12.299 0 0 1-1.873.892a.077.077 0 0 0-.041.107c.36.698.772 1.362 1.225 1.993a.076.076 0 0 0 .084.028a19.839 19.839 0 0 0 6.002-3.03a.077.077 0 0 0 .032-.054c.5-5.177-.838-9.674-3.549-13.66a.061.061 0 0 0-.031-.03zM8.02 15.33c-1.183 0-2.157-1.085-2.157-2.419c0-1.333.956-2.419 2.157-2.419c1.21 0 2.176 1.096 2.157 2.42c0 1.333-.956 2.418-2.157 2.418zm7.975 0c-1.183 0-2.157-1.085-2.157-2.419c0-1.333.955-2.419 2.157-2.419c1.21 0 2.176 1.096 2.157 2.42c0 1.333-.946 2.418-2.157 2.418z"/></svg>`

    case 'gitlab':
      return `<svg class="${svgClass}" viewBox="0 0 24 24"><path fill="#E24329" d="M23.955 13.587l-1.342-4.135-2.664-8.189a.455.455 0 0 0-.867 0L16.418 9.45H7.582L4.918 1.263a.455.455 0 0 0-.867 0L1.387 9.452.045 13.587a.924.924 0 0 0 .331 1.023L12 23.054l11.624-8.443a.924.924 0 0 0 .331-1.024"/><path fill="#FC6D26" d="M12 23.054l4.418-13.605H7.582z"/><path fill="#FCA326" d="M12 23.054l-4.418-13.605H1.387z"/><path fill="#FC6D26" d="M1.387 9.452l-1.342 4.135a.924.924 0 0 0 .331 1.023L12 23.054z"/></svg>`

    default: // custom
      return `<svg class="${svgClass}" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM4.332 8.027a6.012 6.012 0 011.912-2.706C6.512 5.73 6.974 6 7.5 6A1.5 1.5 0 019 7.5V8a2 2 0 004 0 2 2 0 011.523-1.943A5.977 5.977 0 0116 10c0 .34-.028.675-.083 1H15a2 2 0 00-2 2v2.197A5.973 5.973 0 0110 16v-2a2 2 0 00-2-2 2 2 0 01-2-2 2 2 0 00-1.668-1.973z" clip-rule="evenodd"/></svg>`
  }
}

// Predefined provider configurations
const providerDefaults = {
  google: {
    name: 'Google',
    auth_url: 'https://accounts.google.com/o/oauth2/v2/auth',
    token_url: 'https://oauth2.googleapis.com/token',
    user_info_url: 'https://www.googleapis.com/oauth2/v2/userinfo',
    scopes: ['openid', 'email', 'profile'],
    button_text: 'Sign in with Google',
    button_color: '#4285F4',
    button_text_color: '#FFFFFF',
    button_text_color_dark: '#FFFFFF',
    icon_url: 'https://www.google.com/favicon.ico'
  },
  github: {
    name: 'GitHub',
    auth_url: 'https://github.com/login/oauth/authorize',
    token_url: 'https://github.com/login/oauth/access_token',
    user_info_url: 'https://api.github.com/user',
    scopes: ['user:email', 'read:user'],
    button_text: 'Sign in with GitHub',
    button_color: '#24292e',
    button_text_color: '#FFFFFF',
    button_text_color_dark: '#FFFFFF',
    icon_url: 'https://github.githubassets.com/favicons/favicon.png'
  },
  gitlab: {
    name: 'GitLab',
    auth_url: 'https://gitlab.com/oauth/authorize',
    token_url: 'https://gitlab.com/oauth/token',
    user_info_url: 'https://gitlab.com/api/v4/user',
    scopes: ['read_user', 'email'],
    button_text: 'Sign in with GitLab',
    button_color: '#FC6D26',
    button_text_color: '#FFFFFF',
    button_text_color_dark: '#FFFFFF',
    icon_url: 'https://about.gitlab.com/ico/favicon-32x32.png'
  },
  discord: {
    name: 'Discord',
    auth_url: 'https://discord.com/api/oauth2/authorize',
    token_url: 'https://discord.com/api/oauth2/token',
    user_info_url: 'https://discord.com/api/users/@me',
    scopes: ['identify', 'email'],
    button_text: 'Sign in with Discord',
    button_color: '#5865F2',
    button_text_color: '#FFFFFF',
    button_text_color_dark: '#FFFFFF',
    icon_url: 'https://discord.com/assets/2c21aeda16de354ba5334551a883b481.png'
  }
}

// Watch provider type to auto-fill defaults
watch(() => providerForm.provider_type, (newType) => {
  if (newType && providerDefaults[newType] && !isEditMode.value) {
    const defaults = providerDefaults[newType]
    Object.assign(providerForm, defaults)
  }
})

// Apply default brand colors for known providers
const applyDefaultColors = () => {
  if (!providerForm.provider_type || providerForm.provider_type === 'custom') {
    return
  }

  const defaults = providerDefaults[providerForm.provider_type]
  if (defaults) {
    providerForm.button_color = defaults.button_color
    providerForm.button_opacity = 100
    providerForm.button_text = defaults.button_text
    providerForm.button_text_color = defaults.button_text_color
    providerForm.button_text_color_dark = defaults.button_text_color_dark

    addToast({
      type: 'success',
      title: 'Applied',
      message: `Applied default ${defaults.name} brand colors`,
      duration: 3000
    })
  }
}

// Load providers
const loadProviders = async () => {
  try {
    const data = await apiRequest('/api/v1/oauth/providers/config')

    if (data.success) {
      providers.value = data.providers || []
    } else {
      throw new Error(data.message || 'Failed to load OAuth providers')
    }
  } catch (error) {
    console.error('Failed to load OAuth providers:', error)
    addToast({
      type: 'error',
      title: 'Error',
      message: 'Failed to load OAuth providers',
      duration: 5000
    })
  }
}

// Create provider
const createProvider = async () => {
  try {
    const data = await apiRequest('/api/v1/oauth/providers', {
      method: 'POST',
      body: JSON.stringify(providerForm)
    })


    if (data.success) {
      addToast({
        type: 'success',
        title: 'Success',
        message: 'OAuth provider created successfully',
        duration: 5000
      })

      await loadProviders()
      closeModal()
    } else {
      throw new Error(data.message || 'Failed to create OAuth provider')
    }
  } catch (error) {
    console.error('Failed to create OAuth provider:', error)
    addToast({
      type: 'error',
      title: 'Error',
      message: error.message || 'Failed to create OAuth provider',
      duration: 5000
    })
  }
}

// Update provider
const updateProvider = async () => {
  try {
    const data = await apiRequest(`/api/v1/oauth/providers/${providerForm.id}`, {
      method: 'PUT',
      body: JSON.stringify(providerForm)
    })


    if (data.success) {
      addToast({
        type: 'success',
        title: 'Success',
        message: 'OAuth provider updated successfully',
        duration: 5000
      })

      await loadProviders()
      closeModal()
    } else {
      throw new Error(data.message || 'Failed to update OAuth provider')
    }
  } catch (error) {
    console.error('Failed to update OAuth provider:', error)
    addToast({
      type: 'error',
      title: 'Error',
      message: error.message || 'Failed to update OAuth provider',
      duration: 5000
    })
  }
}

// Save provider (create or update)
const saveProvider = async () => {
  isSaving.value = true

  try {
    if (isEditMode.value) {
      await updateProvider()
    } else {
      await createProvider()
    }
  } finally {
    isSaving.value = false
  }
}

// Edit provider
const editProvider = (provider) => {
  isEditMode.value = true
  showEditModal.value = true

  // Copy provider data to form
  Object.assign(providerForm, {
    ...provider,
    client_secret: '' // Don't pre-fill secret for security
  })
}

// Delete provider
const confirmDeleteProvider = (provider) => {
  providerToDelete.value = provider
  showDeleteModal.value = true
}

const deleteProvider = async () => {
  if (!providerToDelete.value) return

  isDeleting.value = true

  try {
    const data = await apiRequest(`/api/v1/oauth/providers/${providerToDelete.value.id}`, {
      method: 'DELETE'
    })


    if (data.success) {
      addToast({
        type: 'success',
        title: 'Success',
        message: 'OAuth provider deleted successfully',
        duration: 5000
      })

      await loadProviders()
      showDeleteModal.value = false
      providerToDelete.value = null
    } else {
      throw new Error(data.message || 'Failed to delete OAuth provider')
    }
  } catch (error) {
    console.error('Failed to delete OAuth provider:', error)
    addToast({
      type: 'error',
      title: 'Error',
      message: error.message || 'Failed to delete OAuth provider',
      duration: 5000
    })
  } finally {
    isDeleting.value = false
  }
}

// Test provider
const testProvider = async (provider) => {
  isTestingProvider.value = true

  try {
    const data = await apiRequest(`/api/v1/oauth/providers/${provider.id}/test`, {
      method: 'POST'
    })


    if (data.success) {
      addToast({
        type: 'success',
        title: 'Test Successful',
        message: 'OAuth provider configuration is valid',
        duration: 5000
      })
    } else {
      addToast({
        type: 'error',
        title: 'Test Failed',
        message: data.error || 'Provider configuration test failed',
        duration: 5000
      })
    }
  } catch (error) {
    console.error('Failed to test OAuth provider:', error)
    addToast({
      type: 'error',
      title: 'Test Error',
      message: 'Failed to test OAuth provider configuration',
      duration: 5000
    })
  } finally {
    isTestingProvider.value = false
  }
}

// Close modal
const closeModal = () => {
  showCreateModal.value = false
  showEditModal.value = false
  isEditMode.value = false
  showClientSecret.value = false

  // Reset form
  Object.assign(providerForm, {
    id: '',
    name: '',
    provider_type: '',
    client_id: '',
    client_secret: '',
    auth_url: '',
    token_url: '',
    user_info_url: '',
    scopes: [],
    button_text: '',
    button_color: '#000000',
    button_opacity: 100,
    display_order: 0,
    enabled: true,
    allow_registration: true,
    auto_link_accounts: false,
    pkce_enabled: true,
    state_verification: true
  })
}

// Initialize
onMounted(() => {
  loadProviders()
})
</script>
