<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="border-b border-gray-200 dark:border-gray-700 pb-6">
      <h3 class="text-lg font-medium leading-6 text-gray-900 dark:text-white">
        Email Configuration
      </h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        Configure SMTP servers and email templates for system notifications and user communications
      </p>
    </div>

    <!-- SMTP Configurations -->
    <div class="space-y-6">
      <!-- Add SMTP Configuration Button -->
      <div class="flex justify-between items-center">
        <h4 class="text-base font-semibold text-gray-900 dark:text-white">SMTP Configurations</h4>
        <button
          @click="showCreateModal = true"
          type="button"
          class="inline-flex items-center gap-x-2 rounded-md bg-indigo-600 px-3.5 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600"
        >
          <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
          Add SMTP Server
        </button>
      </div>

      <!-- SMTP Configurations List -->
      <div v-if="smtpConfigs.length > 0" class="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="config in smtpConfigs"
          :key="config.id"
          class="relative group bg-white dark:bg-gray-800 overflow-hidden rounded-lg border border-gray-200 dark:border-gray-700 shadow-sm hover:shadow-md transition-shadow"
        >
          <!-- SMTP Card -->
          <div class="p-6">
            <!-- Header -->
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-3">
                <!-- Server Icon -->
                <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-indigo-500 text-white text-sm font-semibold">
                  <EnvelopeIcon class="h-5 w-5" />
                </div>
                
                <!-- Server Info -->
                <div>
                  <h3 class="text-sm font-medium text-gray-900 dark:text-white flex items-center gap-2">
                    {{ config.name }}
                    <span v-if="config.is_default" class="inline-flex items-center rounded-md bg-blue-50 px-2 py-1 text-xs font-medium text-blue-700 ring-1 ring-inset ring-blue-700/10 dark:bg-blue-400/10 dark:text-blue-400 dark:ring-blue-400/30">
                      Default
                    </span>
                  </h3>
                  <p class="text-xs text-gray-500 dark:text-gray-400">
                    {{ config.smtp_host }}:{{ config.smtp_port }}
                  </p>
                </div>
              </div>

              <!-- Status Badge -->
              <span 
                :class="[
                  'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset',
                  config.enabled 
                    ? (config.test_status === 'success' 
                        ? 'bg-green-50 text-green-700 ring-green-600/20 dark:bg-green-400/10 dark:text-green-400 dark:ring-green-400/20'
                        : config.test_status === 'failed'
                        ? 'bg-red-50 text-red-700 ring-red-600/20 dark:bg-red-400/10 dark:text-red-400 dark:ring-red-400/20'
                        : 'bg-yellow-50 text-yellow-700 ring-yellow-600/20 dark:bg-yellow-400/10 dark:text-yellow-400 dark:ring-yellow-400/20')
                    : 'bg-gray-50 text-gray-600 ring-gray-500/10 dark:bg-gray-400/10 dark:text-gray-400 dark:ring-gray-400/20'
                ]"
              >
                {{ config.enabled ? (config.test_status === 'success' ? 'Active' : config.test_status === 'failed' ? 'Failed' : 'Untested') : 'Disabled' }}
              </span>
            </div>

            <!-- Settings Summary -->
            <dl class="mt-4 space-y-1">
              <div class="flex justify-between text-xs">
                <dt class="text-gray-500 dark:text-gray-400">Security</dt>
                <dd class="font-mono text-gray-900 dark:text-white uppercase">
                  {{ config.security_type }}
                </dd>
              </div>
              <div class="flex justify-between text-xs">
                <dt class="text-gray-500 dark:text-gray-400">From</dt>
                <dd class="text-gray-900 dark:text-white truncate max-w-32">
                  {{ config.from_email }}
                </dd>
              </div>
              <div class="flex justify-between text-xs">
                <dt class="text-gray-500 dark:text-gray-400">Rate Limit</dt>
                <dd class="text-gray-900 dark:text-white">
                  {{ config.max_emails_per_hour }}/hour
                </dd>
              </div>
              <div v-if="config.test_mode" class="flex justify-between text-xs">
                <dt class="text-gray-500 dark:text-gray-400">Mode</dt>
                <dd class="text-orange-600 dark:text-orange-400 font-medium">
                  Test Mode
                </dd>
              </div>
            </dl>

            <!-- Actions -->
            <div class="mt-4 flex space-x-2">
              <button
                @click="testSMTPConfig(config)"
                :disabled="!config.enabled || isTestingSMTP"
                class="flex-1 inline-flex justify-center items-center px-3 py-2 text-xs font-medium rounded-md text-gray-700 bg-gray-50 hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed dark:bg-gray-700 dark:text-gray-300 dark:hover:bg-gray-600"
              >
                <ClockIcon v-if="isTestingSMTP" class="w-3 h-3 mr-1 animate-spin" />
                <CheckCircleIcon v-else class="w-3 h-3 mr-1" />
                Test
              </button>
              
              <button
                @click="editSMTPConfig(config)"
                class="flex-1 inline-flex justify-center items-center px-3 py-2 text-xs font-medium rounded-md text-indigo-700 bg-indigo-50 hover:bg-indigo-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 dark:bg-indigo-900/20 dark:text-indigo-400 dark:hover:bg-indigo-900/30"
              >
                <PencilIcon class="w-3 h-3 mr-1" />
                Edit
              </button>
              
              <button
                @click="confirmDeleteSMTPConfig(config)"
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
        <EnvelopeIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No SMTP configurations</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          Get started by adding your first SMTP server configuration.
        </p>
        <div class="mt-6">
          <button
            @click="showCreateModal = true"
            type="button"
            class="inline-flex items-center rounded-md bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600"
          >
            <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" aria-hidden="true" />
            Add SMTP Server
          </button>
        </div>
      </div>
    </div>

    <!-- Create/Edit SMTP Modal -->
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
                <form @submit.prevent="saveSMTPConfig">
                  <div>
                    <div class="mt-3 text-center sm:mt-0 sm:text-left">
                      <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                        {{ isEditMode ? 'Edit SMTP Configuration' : 'Add SMTP Server' }}
                      </DialogTitle>
                      
                      <div class="mt-6 space-y-6">
                        <!-- Configuration Name -->
                        <div>
                          <label for="config-name" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                            Configuration Name
                          </label>
                          <input
                            id="config-name"
                            v-model="smtpForm.name"
                            type="text"
                            required
                            placeholder="e.g., Primary SMTP, Gmail, SendGrid"
                            class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                          />
                        </div>

                        <!-- SMTP Server Settings -->
                        <div class="grid grid-cols-1 gap-6 sm:grid-cols-3">
                          <div class="sm:col-span-2">
                            <label for="smtp-host" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              SMTP Host
                            </label>
                            <input
                              id="smtp-host"
                              v-model="smtpForm.smtp_host"
                              type="text"
                              required
                              placeholder="smtp.gmail.com"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                          </div>
                          
                          <div>
                            <label for="smtp-port" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Port
                            </label>
                            <input
                              id="smtp-port"
                              v-model.number="smtpForm.smtp_port"
                              type="number"
                              min="1"
                              max="65535"
                              required
                              placeholder="587"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                          </div>
                        </div>

                        <!-- Security Type -->
                        <div>
                          <label for="security-type" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                            Security Type
                          </label>
                          <select
                            id="security-type"
                            v-model="smtpForm.security_type"
                            required
                            class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600"
                          >
                            <option value="starttls">STARTTLS (Recommended)</option>
                            <option value="ssl">SSL/TLS</option>
                            <option value="none">None (Unencrypted)</option>
                          </select>
                          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                            STARTTLS is recommended for most providers (Gmail: 587, Outlook: 587)
                          </p>
                        </div>

                        <!-- Authentication -->
                        <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
                          <div>
                            <label for="username" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Username / Email
                            </label>
                            <input
                              id="username"
                              v-model="smtpForm.username"
                              type="text"
                              placeholder="your@email.com"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                          </div>
                          
                          <div>
                            <label for="password" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Password / App Password
                            </label>
                            <div class="mt-2 relative">
                              <input
                                id="password"
                                v-model="smtpForm.password"
                                :type="showPassword ? 'text' : 'password'"
                                :placeholder="isEditMode ? 'Leave empty to keep current password' : 'App password recommended'"
                                class="block w-full rounded-md border-0 py-1.5 pr-10 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                              />
                              <button
                                type="button"
                                @click="showPassword = !showPassword"
                                class="absolute inset-y-0 right-0 flex items-center pr-3"
                              >
                                <EyeIcon v-if="!showPassword" class="h-4 w-4 text-gray-400" />
                                <EyeSlashIcon v-else class="h-4 w-4 text-gray-400" />
                              </button>
                            </div>
                          </div>
                        </div>

                        <!-- Sender Information -->
                        <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
                          <div>
                            <label for="from-email" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              From Email Address
                            </label>
                            <input
                              id="from-email"
                              v-model="smtpForm.from_email"
                              type="email"
                              required
                              placeholder="noreply@yourcompany.com"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                          </div>
                          
                          <div>
                            <label for="from-name" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              From Name
                            </label>
                            <input
                              id="from-name"
                              v-model="smtpForm.from_name"
                              type="text"
                              placeholder="Privycs"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                          </div>
                        </div>

                        <!-- Reply-To Email -->
                        <div>
                          <label for="reply-to" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                            Reply-To Email (Optional)
                          </label>
                          <input
                            id="reply-to"
                            v-model="smtpForm.reply_to_email"
                            type="email"
                            placeholder="support@yourcompany.com"
                            class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                          />
                        </div>

                        <!-- Rate Limiting -->
                        <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
                          <div>
                            <label for="emails-per-hour" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Max Emails per Hour
                            </label>
                            <input
                              id="emails-per-hour"
                              v-model.number="smtpForm.max_emails_per_hour"
                              type="number"
                              min="1"
                              placeholder="100"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                            />
                          </div>
                          
                          <div>
                            <label for="emails-per-day" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                              Max Emails per Day
                            </label>
                            <input
                              id="emails-per-day"
                              v-model.number="smtpForm.max_emails_per_day"
                              type="number"
                              min="1"
                              placeholder="1000"
                              class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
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
                                v-model="smtpForm.enabled"
                                type="checkbox"
                                class="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-600 dark:border-gray-600 dark:bg-gray-700"
                              />
                              <label for="enabled" class="ml-3 text-sm leading-6 text-gray-900 dark:text-white">
                                Enabled
                              </label>
                            </div>
                            
                            <div class="flex items-center">
                              <input
                                id="is-default"
                                v-model="smtpForm.is_default"
                                type="checkbox"
                                class="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-600 dark:border-gray-600 dark:bg-gray-700"
                              />
                              <label for="is-default" class="ml-3 text-sm leading-6 text-gray-900 dark:text-white">
                                Set as default SMTP configuration
                              </label>
                            </div>
                            
                            <div class="flex items-center">
                              <input
                                id="verify-ssl"
                                v-model="smtpForm.verify_ssl"
                                type="checkbox"
                                class="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-600 dark:border-gray-600 dark:bg-gray-700"
                              />
                              <label for="verify-ssl" class="ml-3 text-sm leading-6 text-gray-900 dark:text-white">
                                Verify SSL certificates (recommended)
                              </label>
                            </div>
                            
                            <div class="flex items-center">
                              <input
                                id="test-mode"
                                v-model="smtpForm.test_mode"
                                type="checkbox"
                                class="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-600 dark:border-gray-600 dark:bg-gray-700"
                              />
                              <label for="test-mode" class="ml-3 text-sm leading-6 text-gray-900 dark:text-white">
                                Test mode (log emails instead of sending)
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
                      {{ isSaving ? 'Saving...' : (isEditMode ? 'Update Configuration' : 'Create Configuration') }}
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
                      Delete SMTP Configuration
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        Are you sure you want to delete "{{ configToDelete?.name }}"? This action cannot be undone and may affect email delivery.
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    type="button"
                    @click="deleteSMTPConfig"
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

    <!-- Test Email Modal -->
    <TransitionRoot as="template" :show="showTestEmailModal">
      <Dialog class="relative z-50" @close="showTestEmailModal = false">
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
                <form @submit.prevent="sendTestEmail">
                  <div>
                    <div class="mt-3 text-center sm:mt-0 sm:text-left">
                      <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                        Send Test Email
                      </DialogTitle>
                      
                      <div class="mt-6 space-y-4">
                        <div>
                          <label for="test-email" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                            Test Email Address
                          </label>
                          <input
                            id="test-email"
                            v-model="testEmailForm.to_email"
                            type="email"
                            required
                            placeholder="test@example.com"
                            class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                          />
                        </div>
                        
                        <div>
                          <label for="test-subject" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                            Subject
                          </label>
                          <input
                            id="test-subject"
                            v-model="testEmailForm.subject"
                            type="text"
                            placeholder="Test Email from Privycs"
                            class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                          />
                        </div>
                        
                        <div>
                          <label for="test-message" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                            Message
                          </label>
                          <textarea
                            id="test-message"
                            v-model="testEmailForm.message"
                            rows="4"
                            placeholder="This is a test email sent from the Privycs email configuration."
                            class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 dark:bg-gray-700 dark:text-white dark:ring-gray-600 dark:placeholder:text-gray-500"
                          />
                        </div>
                      </div>
                    </div>
                  </div>
                  
                  <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                    <button
                      type="submit"
                      :disabled="isSendingTestEmail"
                      class="inline-flex w-full justify-center rounded-md bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600 sm:col-start-2 disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ArrowPathIcon v-if="isSendingTestEmail" class="w-4 h-4 mr-2 animate-spin" />
                      {{ isSendingTestEmail ? 'Sending...' : 'Send Test Email' }}
                    </button>
                    <button
                      type="button"
                      @click="showTestEmailModal = false"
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
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import {
  PlusIcon,
  PencilIcon,
  TrashIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  EnvelopeIcon,
  EyeIcon,
  EyeSlashIcon,
  ArrowPathIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'

const { addToast } = useToast()

// State
const smtpConfigs = ref([])
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showDeleteModal = ref(false)
const showTestEmailModal = ref(false)
const isEditMode = ref(false)
const isSaving = ref(false)
const isDeleting = ref(false)
const isTestingSMTP = ref(false)
const isSendingTestEmail = ref(false)
const showPassword = ref(false)
const configToDelete = ref(null)
const configToTest = ref(null)

// Form data
const smtpForm = reactive({
  id: '',
  name: '',
  smtp_host: '',
  smtp_port: 587,
  security_type: 'starttls',
  username: '',
  password: '',
  from_email: '',
  from_name: 'Privycs',
  reply_to_email: '',
  connection_timeout: 30,
  read_timeout: 60,
  max_connections: 10,
  max_emails_per_hour: 100,
  max_emails_per_day: 1000,
  enabled: true,
  is_default: false,
  verify_ssl: true,
  test_mode: false
})

const testEmailForm = reactive({
  to_email: '',
  subject: 'Test Email from Privycs',
  message: 'This is a test email sent from the Privycs email configuration. If you receive this message, your SMTP settings are working correctly.'
})

// Load SMTP configurations
const loadSMTPConfigs = async () => {
  try {
    const data = await apiRequest('/api/v1/email/smtp')
    
    if (data.success) {
      smtpConfigs.value = data.configurations || []
    } else {
      throw new Error(data.message || 'Failed to load SMTP configurations')
    }
  } catch (error) {
    console.error('Failed to load SMTP configurations:', error)
    addToast({
      type: 'error',
      title: 'Error',
      message: 'Failed to load SMTP configurations',
      duration: 5000
    })
  }
}

// Create SMTP configuration
const createSMTPConfig = async () => {
  try {
    const data = await apiRequest('/api/v1/email/smtp', {
      method: 'POST',
      body: JSON.stringify(smtpForm)
    })
    
    
    if (data.success) {
      addToast({
        type: 'success',
        title: 'Success',
        message: 'SMTP configuration created successfully',
        duration: 5000
      })
      
      await loadSMTPConfigs()
      closeModal()
    } else {
      throw new Error(data.message || 'Failed to create SMTP configuration')
    }
  } catch (error) {
    console.error('Failed to create SMTP configuration:', error)
    addToast({
      type: 'error',
      title: 'Error',
      message: error.message || 'Failed to create SMTP configuration',
      duration: 5000
    })
  }
}

// Update SMTP configuration
const updateSMTPConfig = async () => {
  try {
    const data = await apiRequest(`/api/v1/email/smtp/${smtpForm.id}`, {
      method: 'PUT',
      body: JSON.stringify(smtpForm)
    })
    
    
    if (data.success) {
      addToast({
        type: 'success',
        title: 'Success',
        message: 'SMTP configuration updated successfully',
        duration: 5000
      })
      
      await loadSMTPConfigs()
      closeModal()
    } else {
      throw new Error(data.message || 'Failed to update SMTP configuration')
    }
  } catch (error) {
    console.error('Failed to update SMTP configuration:', error)
    addToast({
      type: 'error',
      title: 'Error',
      message: error.message || 'Failed to update SMTP configuration',
      duration: 5000
    })
  }
}

// Save SMTP configuration (create or update)
const saveSMTPConfig = async () => {
  isSaving.value = true
  
  try {
    if (isEditMode.value) {
      await updateSMTPConfig()
    } else {
      await createSMTPConfig()
    }
  } finally {
    isSaving.value = false
  }
}

// Edit SMTP configuration
const editSMTPConfig = (config) => {
  isEditMode.value = true
  showEditModal.value = true
  
  // Copy config data to form
  Object.assign(smtpForm, {
    ...config,
    password: '' // Don't pre-fill password for security
  })
}

// Delete SMTP configuration
const confirmDeleteSMTPConfig = (config) => {
  configToDelete.value = config
  showDeleteModal.value = true
}

const deleteSMTPConfig = async () => {
  if (!configToDelete.value) return
  
  isDeleting.value = true
  
  try {
    const data = await apiRequest(`/api/v1/email/smtp/${configToDelete.value.id}`, {
      method: 'DELETE'
    })
    
    
    if (data.success) {
      addToast({
        type: 'success',
        title: 'Success',
        message: 'SMTP configuration deleted successfully',
        duration: 5000
      })
      
      await loadSMTPConfigs()
      showDeleteModal.value = false
      configToDelete.value = null
    } else {
      throw new Error(data.message || 'Failed to delete SMTP configuration')
    }
  } catch (error) {
    console.error('Failed to delete SMTP configuration:', error)
    addToast({
      type: 'error',
      title: 'Error',
      message: error.message || 'Failed to delete SMTP configuration',
      duration: 5000
    })
  } finally {
    isDeleting.value = false
  }
}

// Test SMTP configuration
const testSMTPConfig = async (config) => {
  isTestingSMTP.value = true
  
  try {
    const data = await apiRequest(`/api/v1/email/smtp/${config.id}/test`, {
      method: 'POST'
    })
    
    
    if (data.success) {
      addToast({
        type: 'success',
        title: 'Test Successful',
        message: 'SMTP configuration is working correctly',
        duration: 5000
      })
      
      // Show test email modal
      configToTest.value = config
      showTestEmailModal.value = true
    } else {
      addToast({
        type: 'error',
        title: 'Test Failed',
        message: data.error || 'SMTP configuration test failed',
        duration: 5000
      })
    }
    
    // Reload configs to update test status
    await loadSMTPConfigs()
  } catch (error) {
    console.error('Failed to test SMTP configuration:', error)
    addToast({
      type: 'error',
      title: 'Test Error',
      message: 'Failed to test SMTP configuration',
      duration: 5000
    })
  } finally {
    isTestingSMTP.value = false
  }
}

// Send test email
const sendTestEmail = async () => {
  if (!configToTest.value) return
  
  isSendingTestEmail.value = true
  
  try {
    const data = await apiRequest(`/api/v1/email/smtp/${configToTest.value.id}/send-test`, {
      method: 'POST',
      body: JSON.stringify(testEmailForm)
    })
    
    
    if (data.success) {
      addToast({
        type: 'success',
        title: 'Email Sent',
        message: `Test email sent successfully to ${testEmailForm.to_email}`,
        duration: 5000
      })
      
      showTestEmailModal.value = false
      configToTest.value = null
    } else {
      throw new Error(data.message || 'Failed to send test email')
    }
  } catch (error) {
    console.error('Failed to send test email:', error)
    addToast({
      type: 'error',
      title: 'Error',
      message: error.message || 'Failed to send test email',
      duration: 5000
    })
  } finally {
    isSendingTestEmail.value = false
  }
}

// Close modal
const closeModal = () => {
  showCreateModal.value = false
  showEditModal.value = false
  isEditMode.value = false
  showPassword.value = false
  
  // Reset form
  Object.assign(smtpForm, {
    id: '',
    name: '',
    smtp_host: '',
    smtp_port: 587,
    security_type: 'starttls',
    username: '',
    password: '',
    from_email: '',
    from_name: 'Privycs',
    reply_to_email: '',
    connection_timeout: 30,
    read_timeout: 60,
    max_connections: 10,
    max_emails_per_hour: 100,
    max_emails_per_day: 1000,
    enabled: true,
    is_default: false,
    verify_ssl: true,
    test_mode: false
  })
}

// Initialize
onMounted(() => {
  loadSMTPConfigs()
})
</script>