<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="border-b border-gray-200 dark:border-gray-700 pb-6">
      <h3 class="text-lg font-medium leading-6 text-gray-900 dark:text-white">
        OAuth Identity Providers
      </h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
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
          class="inline-flex items-center gap-x-2 rounded-md bg-indigo-600 px-3.5 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600"
        >
          <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
          Add OAuth Provider
        </button>
      </div>

      <!-- Providers Grid -->
      <div v-if="providers.length > 0" class="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="provider in providers"
          :key="provider.id"
          class="relative group bg-white dark:bg-gray-800 overflow-hidden rounded-lg border border-gray-200 dark:border-gray-700 shadow-sm hover:shadow-md transition-shadow"
        >
          <!-- Provider Card -->
          <div class="p-6">
            <!-- Header -->
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-3">
                <!-- Provider Icon -->
                <div 
                  class="flex h-10 w-10 items-center justify-center rounded-lg text-white text-sm font-semibold"
                  :style="{ backgroundColor: provider.button_color }"
                >
                  <img 
                    v-if="provider.icon_url" 
                    :src="provider.icon_url" 
                    :alt="provider.name"
                    class="h-6 w-6 rounded"
                  >
                  <span v-else>{{ provider.name.charAt(0) }}</span>
                </div>
                
                <!-- Provider Info -->
                <div>
                  <h3 class="text-sm font-medium text-gray-900 dark:text-white">
                    {{ provider.name }}
                  </h3>
                  <p class="text-xs text-gray-500 dark:text-gray-400 capitalize">
                    {{ provider.provider_type }}
                  </p>
                </div>
              </div>

              <!-- Status Badge -->
              <span 
                :class="[
                  'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset',
                  provider.enabled 
                    ? 'bg-green-50 text-green-700 ring-green-600/20 dark:bg-green-400/10 dark:text-green-400 dark:ring-green-400/20'
                    : 'bg-gray-50 text-gray-600 ring-gray-500/10 dark:bg-gray-400/10 dark:text-gray-400 dark:ring-gray-400/20'
                ]"
              >
                {{ provider.enabled ? 'Enabled' : 'Disabled' }}
              </span>
            </div>

            <!-- Redirect URI -->
            <div class="mt-4 p-2 bg-blue-50 dark:bg-blue-900/20 rounded-lg border border-blue-200 dark:border-blue-800">
              <div class="text-xs font-medium text-blue-900 dark:text-blue-200 mb-1">
                Redirect URI
              </div>
              <div class="bg-white dark:bg-gray-800 rounded border border-blue-300 dark:border-blue-700 p-1">
                <code class="text-xs text-gray-900 dark:text-gray-100 break-all">
                  https://app.privycs.com/api/v1/oauth/callback/{{ provider.id }}
                </code>
              </div>
            </div>

            <!-- Settings Summary -->
            <dl class="mt-4 space-y-1">
              <div class="flex justify-between text-xs">
                <dt class="text-gray-500 dark:text-gray-400">Client ID</dt>
                <dd class="font-mono text-gray-900 dark:text-white truncate max-w-32">
                  {{ provider.client_id }}
                </dd>
              </div>
              <div class="flex justify-between text-xs">
                <dt class="text-gray-500 dark:text-gray-400">Registration</dt>
                <dd class="text-gray-900 dark:text-white">
                  {{ provider.allow_registration ? 'Allowed' : 'Disabled' }}
                </dd>
              </div>
              <div class="flex justify-between text-xs">
                <dt class="text-gray-500 dark:text-gray-400">Display Order</dt>
                <dd class="text-gray-900 dark:text-white">
                  {{ provider.display_order }}
                </dd>
              </div>
            </dl>

            <!-- Actions -->
            <div class="mt-4 flex space-x-2">
              <button
                @click="testProvider(provider)"
                :disabled="!provider.enabled || isTestingProvider"
                class="flex-1 inline-flex justify-center items-center px-3 py-2 text-xs font-medium rounded-md text-gray-700 bg-gray-50 hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed dark:bg-gray-700 dark:text-gray-300 dark:hover:bg-gray-600"
              >
                <ClockIcon v-if="isTestingProvider" class="w-3 h-3 mr-1 animate-spin" />
                <CheckCircleIcon v-else class="w-3 h-3 mr-1" />
                Test
              </button>
              
              <button
                @click="editProvider(provider)"
                class="flex-1 inline-flex justify-center items-center px-3 py-2 text-xs font-medium rounded-md text-indigo-700 bg-indigo-50 hover:bg-indigo-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 dark:bg-indigo-900/20 dark:text-indigo-400 dark:hover:bg-indigo-900/30"
              >
                <PencilIcon class="w-3 h-3 mr-1" />
                Edit
              </button>
              
              <button
                @click="confirmDeleteProvider(provider)"
                class="inline-flex justify-center items-center px-3 py-2 text-xs font-medium rounded-md text-red-700 bg-red-50 hover:bg-red-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 dark:bg-red-900/20 dark:text-red-400 dark:hover:bg-red-900/30"
              >
                <TrashIcon class="w-3 h-3" />
              </button>
            </div>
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
            class="inline-flex items-center rounded-md bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600"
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
                          <label for="provider-type" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                            Provider Type
                          </label>
                          <select
                            id="provider-type"
                            v-model="providerForm.provider_type"
                            :disabled="isEditMode"
                            required
                            class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                          >
                            <option value="">Select provider type</option>
                            <option value="google">Google</option>
                            <option value="microsoft">Microsoft</option>
                            <option value="github">GitHub</option>
                            <option value="gitlab">GitLab</option>
                            <option value="discord">Discord</option>
                            <option value="custom">Custom OAuth 2.0</option>
                          </select>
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
                            class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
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
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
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
                                class="block w-full rounded-md border-0 py-1.5 pr-10 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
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
                        <div class="bg-blue-50 dark:bg-blue-900/20 rounded-lg p-4 border border-blue-200 dark:border-blue-800">
                          <h4 class="text-sm font-medium text-blue-900 dark:text-blue-200 mb-2">
                            OAuth Configuration Instructions
                          </h4>
                          <p class="text-sm text-blue-700 dark:text-blue-300 mb-3">
                            Configure this redirect URI in your OAuth provider settings:
                          </p>
                          <div class="bg-white dark:bg-gray-800 rounded border border-blue-300 dark:border-blue-700 p-2">
                            <code class="text-sm text-gray-900 dark:text-gray-100 break-all">
                              {{ isEditMode && providerForm.id 
                                ? `https://app.privycs.com/api/v1/oauth/callback/${providerForm.id}`
                                : 'https://app.privycs.com/api/v1/oauth/callback/{provider_id}' }}
                            </code>
                          </div>
                          <p v-if="!isEditMode" class="text-xs text-blue-600 dark:text-blue-400 mt-2">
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
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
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
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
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
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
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
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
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
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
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
                                class="mt-2 block w-full h-10 rounded-md border-0 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                              />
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
                                class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                              />
                            </div>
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
                                class="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-600 dark:border-gray-600 dark:bg-gray-700"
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
                                class="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-600 dark:border-gray-600 dark:bg-gray-700"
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
                                class="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-600 dark:border-gray-600 dark:bg-gray-700"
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
                                class="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-600 dark:border-gray-600 dark:bg-gray-700"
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
                      class="inline-flex w-full justify-center rounded-md bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600 sm:col-start-2 disabled:opacity-50 disabled:cursor-not-allowed"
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
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-red-100 sm:mx-0 sm:h-10 sm:w-10 dark:bg-red-900/20">
                    <ExclamationTriangleIcon class="h-6 w-6 text-red-600 dark:text-red-400" aria-hidden="true" />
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
                    class="inline-flex w-full justify-center rounded-md bg-red-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-red-500 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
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
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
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
  ClockIcon
} from '@heroicons/vue/24/outline'

const { addToast } = useToast()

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

// Predefined provider configurations
const providerDefaults = {
  google: {
    name: 'Google',
    auth_url: 'https://accounts.google.com/o/oauth2/v2/auth',
    token_url: 'https://oauth2.googleapis.com/token',
    user_info_url: 'https://www.googleapis.com/oauth2/v2/userinfo',
    scopes: ['openid', 'email', 'profile'],
    button_text: 'Sign in with Google',
    button_color: '#4285F4'
  },
  microsoft: {
    name: 'Microsoft',
    auth_url: 'https://login.microsoftonline.com/common/oauth2/v2.0/authorize',
    token_url: 'https://login.microsoftonline.com/common/oauth2/v2.0/token',
    user_info_url: 'https://graph.microsoft.com/v1.0/me',
    scopes: ['openid', 'email', 'profile'],
    button_text: 'Sign in with Microsoft',
    button_color: '#0078D4'
  },
  github: {
    name: 'GitHub',
    auth_url: 'https://github.com/login/oauth/authorize',
    token_url: 'https://github.com/login/oauth/access_token',
    user_info_url: 'https://api.github.com/user',
    scopes: ['user:email', 'read:user'],
    button_text: 'Sign in with GitHub',
    button_color: '#24292e'
  },
  gitlab: {
    name: 'GitLab',
    auth_url: 'https://gitlab.com/oauth/authorize',
    token_url: 'https://gitlab.com/oauth/token',
    user_info_url: 'https://gitlab.com/api/v4/user',
    scopes: ['read_user', 'email'],
    button_text: 'Sign in with GitLab',
    button_color: '#FC6D26'
  },
  discord: {
    name: 'Discord',
    auth_url: 'https://discord.com/api/oauth2/authorize',
    token_url: 'https://discord.com/api/oauth2/token',
    user_info_url: 'https://discord.com/api/users/@me',
    scopes: ['identify', 'email'],
    button_text: 'Sign in with Discord',
    button_color: '#5865F2'
  }
}

// Watch provider type to auto-fill defaults
watch(() => providerForm.provider_type, (newType) => {
  if (newType && providerDefaults[newType] && !isEditMode.value) {
    const defaults = providerDefaults[newType]
    Object.assign(providerForm, defaults)
  }
})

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