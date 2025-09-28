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
                Configure SSL, system configuration (including database and network) and notifications
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Mobile Tab Selector -->
    <div class="border-b border-border bg-surface md:hidden">
      <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div class="py-4">
          <select 
            v-model="activeTab" 
            class="block w-full rounded-md bg-background px-3 py-2 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
          >
            <option v-for="tab in settingsTabs" :key="tab.id" :value="tab.id">
              {{ tab.name }}
            </option>
          </select>
        </div>
      </div>
    </div>

    <!-- Desktop Horizontal Tabs -->
    <div class="border-b border-border bg-surface hidden md:block">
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
        
        <!-- SSL Configuration -->
        <div v-if="activeTab === 'ssl'" class="py-10">
          <SSLConfiguration />
        </div>

        <!-- System Configuration with subsections -->
        <div v-if="activeTab === 'system'" class="py-10">
          <div class="space-y-12">
            
            <!-- General System Settings -->
            <div class="grid grid-cols-1 gap-x-8 gap-y-8 md:grid-cols-3">
              <div class="px-4 sm:px-0">
                <h2 class="text-base/7 font-semibold text-text">General Settings</h2>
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

            <!-- Database Configuration -->
            <div class="grid grid-cols-1 gap-x-8 gap-y-8 md:grid-cols-3">
              <div class="px-4 sm:px-0">
                <h2 class="text-base/7 font-semibold text-text">Database Configuration</h2>
                <p class="mt-1 text-sm/6 text-text-secondary">Configure PostgreSQL database connection settings.</p>
              </div>

              <form @submit.prevent="saveDatabaseSettings" class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
                <div class="px-4 py-6 sm:p-8">
                  <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                    
                    <div class="sm:col-span-3">
                      <label for="db_host" class="block text-sm/6 font-medium text-text">Database Host</label>
                      <div class="mt-2">
                        <input 
                          type="text" 
                          id="db_host" 
                          v-model="systemConfig.database.host"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>

                    <div class="sm:col-span-3">
                      <label for="db_port" class="block text-sm/6 font-medium text-text">Database Port</label>
                      <div class="mt-2">
                        <input 
                          type="number" 
                          id="db_port" 
                          v-model.number="systemConfig.database.port"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>

                    <div class="sm:col-span-3">
                      <label for="db_name" class="block text-sm/6 font-medium text-text">Database Name</label>
                      <div class="mt-2">
                        <input 
                          type="text" 
                          id="db_name" 
                          v-model="systemConfig.database.name"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>

                    <div class="sm:col-span-3">
                      <label for="db_username" class="block text-sm/6 font-medium text-text">Username</label>
                      <div class="mt-2">
                        <input 
                          type="text" 
                          id="db_username" 
                          v-model="systemConfig.database.username"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>

                    <div class="col-span-full">
                      <label for="db_password" class="block text-sm/6 font-medium text-text">Password</label>
                      <div class="mt-2">
                        <div class="flex gap-2">
                          <div class="relative flex-1">
                            <input 
                              :type="showDatabasePassword ? 'text' : 'password'" 
                              id="db_password" 
                              v-model="systemConfig.database.password"
                              class="block w-full rounded-md bg-background px-3 py-1.5 pr-10 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                              placeholder="Enter database password"
                            />
                            <button 
                              type="button"
                              @click="showDatabasePassword = !showDatabasePassword"
                              class="absolute inset-y-0 right-0 pr-3 flex items-center"
                            >
                              <EyeIcon v-if="!showDatabasePassword" class="h-5 w-5 text-text-tertiary hover:text-text-secondary" />
                              <EyeSlashIcon v-else class="h-5 w-5 text-text-tertiary hover:text-text-secondary" />
                            </button>
                          </div>
                          <button
                            type="button"
                            @click="generatePassword"
                            :disabled="generatingPassword"
                            class="px-4 py-1.5 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 rounded-md transition-colors duration-200 flex items-center gap-2 disabled:opacity-50"
                          >
                            <ArrowPathIcon :class="['h-4 w-4', generatingPassword ? 'animate-spin' : '']" />
                            Generate
                          </button>
                        </div>
                      </div>
                    </div>

                    <div class="sm:col-span-3">
                      <label for="db_ssl_mode" class="block text-sm/6 font-medium text-text">SSL Mode</label>
                      <div class="mt-2">
                        <select 
                          id="db_ssl_mode" 
                          v-model="systemConfig.database.ssl_mode"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                        >
                          <option value="disable">Disable</option>
                          <option value="require">Require</option>
                          <option value="verify-ca">Verify CA</option>
                          <option value="verify-full">Verify Full</option>
                        </select>
                      </div>
                    </div>

                    <div class="sm:col-span-3">
                      <label for="db_max_connections" class="block text-sm/6 font-medium text-text">Max Connections</label>
                      <div class="mt-2">
                        <input 
                          type="number" 
                          id="db_max_connections" 
                          v-model.number="systemConfig.database.max_connections"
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
                    {{ isSaving ? 'Saving...' : 'Save Database Settings' }}
                  </button>
                </div>
              </form>
            </div>

            <!-- Network Configuration -->
            <div class="grid grid-cols-1 gap-x-8 gap-y-8 md:grid-cols-3">
              <div class="px-4 sm:px-0">
                <h2 class="text-base/7 font-semibold text-text">Network Configuration</h2>
                <p class="mt-1 text-sm/6 text-text-secondary">Configure network ports, hosts, and API endpoints.</p>
              </div>

              <form @submit.prevent="saveNetworkSettings" class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
                <div class="px-4 py-6 sm:p-8">
                  <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                    
                    <!-- Gateway Configuration -->
                    <div class="col-span-full">
                      <h3 class="text-base/7 font-semibold text-text">Gateway Configuration</h3>
                      <p class="mt-1 text-sm/6 text-text-secondary">Configure gateway server settings.</p>
                    </div>

                    <div class="sm:col-span-3">
                      <label for="gateway_host" class="block text-sm/6 font-medium text-text">Gateway Host</label>
                      <div class="mt-2">
                        <input 
                          type="text" 
                          id="gateway_host" 
                          v-model="systemConfig.gateway.host"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>

                    <div class="sm:col-span-3">
                      <label for="gateway_port" class="block text-sm/6 font-medium text-text">Gateway Port</label>
                      <div class="mt-2">
                        <input 
                          type="number" 
                          id="gateway_port" 
                          v-model.number="systemConfig.gateway.port"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>

                    <!-- Frontend Configuration -->
                    <div class="col-span-full">
                      <h3 class="text-base/7 font-semibold text-text">Frontend Configuration</h3>
                      <p class="mt-1 text-sm/6 text-text-secondary">Configure frontend application settings.</p>
                    </div>

                    <div class="sm:col-span-3">
                      <label for="frontend_port" class="block text-sm/6 font-medium text-text">Frontend Port</label>
                      <div class="mt-2">
                        <input 
                          type="number" 
                          id="frontend_port" 
                          v-model.number="systemConfig.frontend.port"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>

                    <div class="sm:col-span-3">
                      <label for="frontend_host" class="block text-sm/6 font-medium text-text">Frontend Host</label>
                      <div class="mt-2">
                        <input 
                          type="text" 
                          id="frontend_host" 
                          v-model="systemConfig.frontend.host"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>

                    <div class="col-span-full">
                      <label for="api_base_url" class="block text-sm/6 font-medium text-text">API Base URL</label>
                      <div class="mt-2">
                        <input 
                          type="text" 
                          id="api_base_url" 
                          v-model="systemConfig.frontend.api_base_url"
                          class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        />
                      </div>
                    </div>

                    <div class="col-span-full">
                      <label for="websocket_url" class="block text-sm/6 font-medium text-text">WebSocket URL</label>
                      <div class="mt-2">
                        <input 
                          type="text" 
                          id="websocket_url" 
                          v-model="systemConfig.frontend.websocket_url"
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
                    {{ isSaving ? 'Saving...' : 'Save Network Settings' }}
                  </button>
                </div>
              </form>
            </div>

          </div>
        </div>



        <!-- OAuth Settings -->
        <div v-if="activeTab === 'oauth'" class="py-10">
          <div class="space-y-12">
            
            <!-- OAuth Providers List -->
            <div class="grid grid-cols-1 gap-x-8 gap-y-8 md:grid-cols-3">
              <div class="px-4 sm:px-0">
                <h2 class="text-base/7 font-semibold text-text">OAuth Providers</h2>
                <p class="mt-1 text-sm/6 text-text-secondary">Manage OAuth authentication providers for user login. Configure external services like Google, GitHub, or custom OAuth providers.</p>
              </div>

              <div class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
                <div class="px-4 py-6 sm:p-8">
                  
                  <!-- Add Provider Button -->
                  <div class="flex justify-between items-center mb-6">
                    <h3 class="text-lg font-medium text-text">Configured Providers</h3>
                    <button
                      @click="openAddProviderModal"
                      class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                    >
                      <PlusIcon class="h-4 w-4 mr-2" />
                      Add Provider
                    </button>
                  </div>

                  <!-- Loading State -->
                  <div v-if="oauthLoading" class="flex justify-center py-8">
                    <ArrowPathIcon class="h-8 w-8 animate-spin text-primary-600" />
                  </div>

                  <!-- Providers List -->
                  <div v-else-if="oauthProviders.length > 0" class="space-y-4">
                    <div
                      v-for="provider in oauthProviders"
                      :key="provider.id"
                      class="flex items-center justify-between p-4 border border-border rounded-lg hover:bg-background/50 transition-colors"
                    >
                      <div class="flex items-center space-x-4">
                        <div class="flex-shrink-0">
                          <div 
                            v-if="provider.icon_url"
                            class="w-10 h-10 rounded-full flex items-center justify-center"
                            :style="{ backgroundColor: provider.button_color || '#000000' }"
                          >
                            <img :src="provider.icon_url" :alt="provider.name" class="w-6 h-6" />
                          </div>
                          <div 
                            v-else
                            class="w-10 h-10 rounded-full flex items-center justify-center text-white text-sm font-medium"
                            :style="{ backgroundColor: provider.button_color || '#000000' }"
                          >
                            {{ provider.name.charAt(0).toUpperCase() }}
                          </div>
                        </div>
                        <div>
                          <h4 class="text-sm font-medium text-text">{{ provider.name }}</h4>
                          <p class="text-sm text-text-secondary">{{ provider.provider_type }}</p>
                          <p class="text-xs text-text-tertiary">{{ provider.button_text }}</p>
                        </div>
                      </div>
                      <div class="flex items-center space-x-4">
                        <!-- Enable/Disable Toggle -->
                        <label class="relative inline-flex items-center cursor-pointer">
                          <input
                            type="checkbox"
                            :checked="provider.enabled"
                            @change="toggleProvider(provider.id, $event.target.checked)"
                            class="sr-only peer"
                          />
                          <div class="w-11 h-6 bg-border peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-border after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
                        </label>
                        <!-- Actions -->
                        <div class="flex space-x-2">
                          <button
                            @click="testProvider(provider.id)"
                            :disabled="testingProvider === provider.id"
                            class="p-2 text-text-secondary hover:text-text hover:bg-background rounded-md transition-colors disabled:opacity-50"
                            title="Test Provider"
                          >
                            <PlayIcon v-if="testingProvider !== provider.id" class="h-4 w-4" />
                            <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
                          </button>
                          <button
                            @click="editProvider(provider)"
                            class="p-2 text-text-secondary hover:text-text hover:bg-background rounded-md transition-colors"
                            title="Edit Provider"
                          >
                            <PencilIcon class="h-4 w-4" />
                          </button>
                          <button
                            @click="deleteProvider(provider.id, provider.name)"
                            class="p-2 text-red-500 hover:text-red-700 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-md transition-colors"
                            title="Delete Provider"
                          >
                            <TrashIcon class="h-4 w-4" />
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Empty State -->
                  <div v-else class="text-center py-8">
                    <ShieldCheckIcon class="mx-auto h-12 w-12 text-text-tertiary" />
                    <h3 class="mt-2 text-sm font-medium text-text">No OAuth providers</h3>
                    <p class="mt-1 text-sm text-text-secondary">Get started by adding your first OAuth provider.</p>
                    <div class="mt-6">
                      <button
                        @click="openAddProviderModal"
                        class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                      >
                        <PlusIcon class="h-4 w-4 mr-2" />
                        Add Provider
                      </button>
                    </div>
                  </div>

                </div>
              </div>
            </div>

            <!-- OAuth Configuration Status -->
            <div v-if="oauthMessage" class="grid grid-cols-1 gap-x-8 gap-y-8 md:grid-cols-3">
              <div class="px-4 sm:px-0">
                <h2 class="text-base/7 font-semibold text-text">Status</h2>
                <p class="mt-1 text-sm/6 text-text-secondary">OAuth operation status and feedback.</p>
              </div>
              <div class="md:col-span-2">
                <div
                  :class="[
                    'p-4 rounded-md',
                    oauthMessageType === 'success'
                      ? 'bg-green-50 dark:bg-green-900/20 text-green-800 dark:text-green-200 border border-green-200 dark:border-green-800'
                      : 'bg-red-50 dark:bg-red-900/20 text-red-800 dark:text-red-200 border border-red-200 dark:border-red-800'
                  ]"
                >
                  {{ oauthMessage }}
                </div>
              </div>
            </div>

          </div>
        </div>

        <!-- Notifications Settings with integrated Email Settings -->
        <div v-if="activeTab === 'notifications'" class="py-10">
          <!-- Email Settings integrated here -->
          <div class="grid grid-cols-1 gap-x-8 gap-y-8 mb-10 md:grid-cols-3">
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
          
          <!-- Notification preferences -->
          <div class="grid grid-cols-1 gap-x-8 gap-y-8 md:grid-cols-3">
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

    <!-- OAuth Provider Modal -->
    <div v-if="showProviderModal" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
      <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
        <!-- Background overlay -->
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" aria-hidden="true" @click="showProviderModal = false"></div>

        <!-- Center modal -->
        <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

        <!-- Modal panel -->
        <div class="inline-block align-bottom bg-surface rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full sm:p-6">
          <div>
            <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-primary-100 dark:bg-primary-900">
              <ShieldCheckIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
            </div>
            <div class="mt-3 text-center sm:mt-5">
              <h3 class="text-lg leading-6 font-medium text-text" id="modal-title">
                {{ editingProvider ? 'Edit OAuth Provider' : 'Add OAuth Provider' }}
              </h3>
              <div class="mt-2">
                <p class="text-sm text-text-secondary">
                  Configure OAuth authentication provider for user login.
                </p>
              </div>
            </div>
          </div>

          <!-- Form -->
          <form @submit.prevent="saveProvider" class="mt-6 space-y-6">
            
            <!-- Provider Type -->
            <div>
              <label for="provider_type" class="block text-sm font-medium text-text">Provider Type</label>
              <select 
                id="provider_type" 
                v-model="providerForm.provider_type"
                @change="onProviderTypeChange"
                class="mt-1 block w-full pl-3 pr-10 py-2 text-base border border-border focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm rounded-md bg-background"
              >
                <option v-for="type in availableProviderTypes" :key="type.value" :value="type.value">
                  {{ type.label }}
                </option>
              </select>
            </div>

            <!-- Provider Name -->
            <div>
              <label for="name" class="block text-sm font-medium text-text">Provider Name *</label>
              <input 
                type="text" 
                id="name" 
                v-model="providerForm.name"
                required
                class="mt-1 focus:ring-primary-500 focus:border-primary-500 block w-full shadow-sm sm:text-sm border border-border rounded-md bg-background px-3 py-2" 
                placeholder="e.g., Google, GitHub, Company SSO"
              />
            </div>

            <!-- Client ID & Secret -->
            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div>
                <label for="client_id" class="block text-sm font-medium text-text">Client ID *</label>
                <input 
                  type="text" 
                  id="client_id" 
                  v-model="providerForm.client_id"
                  required
                  class="mt-1 focus:ring-primary-500 focus:border-primary-500 block w-full shadow-sm sm:text-sm border border-border rounded-md bg-background px-3 py-2" 
                  placeholder="OAuth client ID"
                />
              </div>
              <div>
                <label for="client_secret" class="block text-sm font-medium text-text">Client Secret *</label>
                <input 
                  type="password" 
                  id="client_secret" 
                  v-model="providerForm.client_secret"
                  required
                  class="mt-1 focus:ring-primary-500 focus:border-primary-500 block w-full shadow-sm sm:text-sm border border-border rounded-md bg-background px-3 py-2" 
                  placeholder="OAuth client secret"
                />
              </div>
            </div>

            <!-- Redirect URI Configuration -->
            <div class="bg-blue-50 dark:bg-blue-900/20 rounded-lg p-4 border border-blue-200 dark:border-blue-800">
              <h4 class="text-sm font-medium text-blue-900 dark:text-blue-200 mb-2">
                OAuth Configuration Instructions
              </h4>
              <p class="text-sm text-blue-700 dark:text-blue-300 mb-3">
                Configure this redirect URI in your OAuth provider settings:
              </p>
              <div class="bg-white dark:bg-gray-800 rounded border border-blue-300 dark:border-blue-700 p-2">
                <code class="text-sm text-gray-900 dark:text-gray-100 break-all">
                  {{ editingProvider?.id 
                    ? `https://app.privycs.com/api/v1/oauth/callback/${editingProvider.id}`
                    : 'https://app.privycs.com/api/v1/oauth/callback/{provider_id}' }}
                </code>
              </div>
              <p v-if="!editingProvider" class="text-xs text-blue-600 dark:text-blue-400 mt-2">
                The provider ID will be generated after creating this provider.
              </p>
            </div>

            <!-- URLs -->
            <div class="space-y-4">
              <div>
                <label for="auth_url" class="block text-sm font-medium text-text">Authorization URL *</label>
                <input 
                  type="url" 
                  id="auth_url" 
                  v-model="providerForm.auth_url"
                  required
                  class="mt-1 focus:ring-primary-500 focus:border-primary-500 block w-full shadow-sm sm:text-sm border border-border rounded-md bg-background px-3 py-2" 
                  placeholder="https://provider.com/oauth/authorize"
                />
              </div>
              <div>
                <label for="token_url" class="block text-sm font-medium text-text">Token URL *</label>
                <input 
                  type="url" 
                  id="token_url" 
                  v-model="providerForm.token_url"
                  required
                  class="mt-1 focus:ring-primary-500 focus:border-primary-500 block w-full shadow-sm sm:text-sm border border-border rounded-md bg-background px-3 py-2" 
                  placeholder="https://provider.com/oauth/token"
                />
              </div>
              <div>
                <label for="user_info_url" class="block text-sm font-medium text-text">User Info URL *</label>
                <input 
                  type="url" 
                  id="user_info_url" 
                  v-model="providerForm.user_info_url"
                  required
                  class="mt-1 focus:ring-primary-500 focus:border-primary-500 block w-full shadow-sm sm:text-sm border border-border rounded-md bg-background px-3 py-2" 
                  placeholder="https://api.provider.com/user"
                />
              </div>
            </div>

            <!-- Scopes -->
            <div>
              <label class="block text-sm font-medium text-text">OAuth Scopes</label>
              <div class="mt-1">
                <div class="flex items-center space-x-2 mb-2">
                  <input 
                    type="text" 
                    v-model="newScope"
                    @keyup.enter="addScope"
                    class="flex-1 focus:ring-primary-500 focus:border-primary-500 block shadow-sm sm:text-sm border border-border rounded-md bg-background px-3 py-2" 
                    placeholder="Add scope (e.g., email, profile)"
                  />
                  <button
                    type="button"
                    @click="addScope"
                    class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                  >
                    Add
                  </button>
                </div>
                <div class="flex flex-wrap gap-2">
                  <span 
                    v-for="(scope, index) in providerForm.scopes" 
                    :key="scope"
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-100 text-primary-800 dark:bg-primary-900 dark:text-primary-200"
                  >
                    {{ scope }}
                    <button
                      type="button"
                      @click="removeScope(index)"
                      class="flex-shrink-0 ml-1.5 h-4 w-4 rounded-full inline-flex items-center justify-center text-primary-400 hover:bg-primary-200 hover:text-primary-500 focus:outline-none focus:bg-primary-500 focus:text-white"
                    >
                      <span class="sr-only">Remove scope</span>
                      <svg class="h-2 w-2" stroke="currentColor" fill="none" viewBox="0 0 8 8">
                        <path stroke-linecap="round" stroke-width="1.5" d="m1 1 6 6m0-6-6 6" />
                      </svg>
                    </button>
                  </span>
                </div>
              </div>
            </div>

            <!-- Button Customization -->
            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div>
                <label for="button_text" class="block text-sm font-medium text-text">Button Text</label>
                <input 
                  type="text" 
                  id="button_text" 
                  v-model="providerForm.button_text"
                  class="mt-1 focus:ring-primary-500 focus:border-primary-500 block w-full shadow-sm sm:text-sm border border-border rounded-md bg-background px-3 py-2" 
                  placeholder="Sign in with Provider"
                />
              </div>
              <div>
                <label for="button_color" class="block text-sm font-medium text-text">Button Color</label>
                <input 
                  type="color" 
                  id="button_color" 
                  v-model="providerForm.button_color"
                  class="mt-1 h-10 w-full border border-border rounded-md cursor-pointer" 
                />
              </div>
            </div>

            <!-- Icon URL -->
            <div>
              <label for="icon_url" class="block text-sm font-medium text-text">Icon URL</label>
              <input 
                type="url" 
                id="icon_url" 
                v-model="providerForm.icon_url"
                class="mt-1 focus:ring-primary-500 focus:border-primary-500 block w-full shadow-sm sm:text-sm border border-border rounded-md bg-background px-3 py-2" 
                placeholder="https://provider.com/icon.png"
              />
            </div>

            <!-- Enable/Disable -->
            <div class="flex items-center">
              <input
                id="enabled"
                type="checkbox"
                v-model="providerForm.enabled"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded"
              />
              <label for="enabled" class="ml-2 block text-sm text-text">
                Enable this provider for user authentication
              </label>
            </div>

            <!-- Actions -->
            <div class="mt-5 sm:mt-6 sm:grid sm:grid-cols-2 sm:gap-3 sm:grid-flow-row-dense">
              <button
                type="submit"
                class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-primary-600 text-base font-medium text-white hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:col-start-2 sm:text-sm"
              >
                {{ editingProvider ? 'Update Provider' : 'Create Provider' }}
              </button>
              <button
                type="button"
                @click="showProviderModal = false"
                class="mt-3 w-full inline-flex justify-center rounded-md border border-border shadow-sm px-4 py-2 bg-background text-base font-medium text-text hover:bg-surface focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:mt-0 sm:col-start-1 sm:text-sm"
              >
                Cancel
              </button>
            </div>

          </form>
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
  EnvelopeIcon,
  CircleStackIcon,
  GlobeAltIcon,
  EyeIcon,
  EyeSlashIcon,
  InformationCircleIcon,
  ArrowPathIcon,
  PlusIcon,
  PlayIcon,
  PencilIcon,
  TrashIcon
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

const activeTab = ref('ssl')

// System configuration from privycs.json
const systemConfig = ref({
  environment: 'production',
  system_config: {
    hostname: '',
    domain: '',
    production_domain: ''
  },
  database: {
    host: 'localhost',
    port: 5432,
    name: 'privycs',
    username: 'privycs',
    password: '',
    ssl_mode: 'disable',
    max_connections: 25
  },
  gateway: {
    host: '0.0.0.0',
    port: 8090
  },
  frontend: {
    port: 3000,
    host: '0.0.0.0',
    api_base_url: '',
    websocket_url: ''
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

// Password visibility
const showDatabasePassword = ref(false)
const passwordValidation = ref(null)
const generatingPassword = ref(false)

// OAuth Management
const oauthProviders = ref([])
const oauthLoading = ref(false)
const oauthMessage = ref('')
const oauthMessageType = ref('')
const testingProvider = ref(null)
const showProviderModal = ref(false)
const showProviderSecrets = ref({})
const editingProvider = ref(null)

// OAuth Provider Form
const providerForm = reactive({
  id: null, // Provider ID for editing and redirect URI display
  name: '',
  provider_type: 'custom',
  client_id: '',
  client_secret: '',
  auth_url: '',
  token_url: '',
  user_info_url: '',
  scopes: [],
  button_text: '',
  button_color: '#000000',
  icon_url: '',
  display_order: 0,
  enabled: true
})

const availableProviderTypes = [
  { value: 'google', label: 'Google', auth_url: 'https://accounts.google.com/o/oauth2/auth', token_url: 'https://oauth2.googleapis.com/token', user_info_url: 'https://www.googleapis.com/oauth2/v2/userinfo', default_scopes: ['openid', 'email', 'profile'] },
  { value: 'github', label: 'GitHub', auth_url: 'https://github.com/login/oauth/authorize', token_url: 'https://github.com/login/oauth/access_token', user_info_url: 'https://api.github.com/user', default_scopes: ['user:email'] },
  { value: 'microsoft', label: 'Microsoft', auth_url: 'https://login.microsoftonline.com/common/oauth2/v2.0/authorize', token_url: 'https://login.microsoftonline.com/common/oauth2/v2.0/token', user_info_url: 'https://graph.microsoft.com/v1.0/me', default_scopes: ['openid', 'email', 'profile'] },
  { value: 'custom', label: 'Custom OAuth Provider', auth_url: '', token_url: '', user_info_url: '', default_scopes: [] }
]

const newScope = ref('')

const settingsTabs = [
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
    id: 'oauth',
    name: 'OAuth Settings',
    icon: ShieldCheckIcon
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
    
    const data = await response.json()
    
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

// Save database settings
const saveDatabaseSettings = async () => {
  isSaving.value = true
  try {
    const data = await apiRequest('/api/v1/config/privycs/database', {
      method: 'POST',
      body: JSON.stringify({
        database: systemConfig.value.database
      })
    })
    if (data.success) {
      showToast('Database settings saved', 'Database configuration has been saved successfully', 'success')
    } else {
      showToast('Save failed', data.message || 'Failed to save database settings', 'error')
    }
  } catch (error) {
    console.error('Database settings save error:', error)
    showToast('Save failed', 'Could not save database settings', 'error')
  } finally {
    isSaving.value = false
  }
}

// Save network settings
const saveNetworkSettings = async () => {
  isSaving.value = true
  try {
    const data = await apiRequest('/api/v1/config/privycs/network', {
      method: 'POST',
      body: JSON.stringify({
        gateway: systemConfig.value.gateway,
        frontend: systemConfig.value.frontend
      })
    })
    if (data.success) {
      showToast('Network settings saved', 'Network configuration has been saved successfully', 'success')
    } else {
      showToast('Save failed', data.message || 'Failed to save network settings', 'error')
    }
  } catch (error) {
    console.error('Network settings save error:', error)
    showToast('Save failed', 'Could not save network settings', 'error')
  } finally {
    isSaving.value = false
  }
}

// Generate secure password
const generatePassword = async () => {
  generatingPassword.value = true
  try {
    // Generate a secure password with mixed characters
    const charset = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*'
    let password = ''
    
    // Ensure at least one of each type
    const uppercase = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'
    const lowercase = 'abcdefghijklmnopqrstuvwxyz'
    const numbers = '0123456789'
    const special = '!@#$%^&*'
    
    password += uppercase[Math.floor(Math.random() * uppercase.length)]
    password += lowercase[Math.floor(Math.random() * lowercase.length)]
    password += numbers[Math.floor(Math.random() * numbers.length)]
    password += special[Math.floor(Math.random() * special.length)]
    
    // Fill remaining 12 characters
    for (let i = 4; i < 16; i++) {
      password += charset[Math.floor(Math.random() * charset.length)]
    }
    
    // Shuffle the password
    password = password.split('').sort(() => Math.random() - 0.5).join('')
    
    systemConfig.value.database.password = password
    showToast('Password generated', 'A secure password has been generated', 'success')
  } catch (error) {
    console.error('Password generation error:', error)
    showToast('Generation failed', 'Could not generate password', 'error')
  } finally {
    generatingPassword.value = false
  }
}

// OAuth Provider Management Functions
const loadOAuthProviders = async () => {
  oauthLoading.value = true
  try {
    const data = await apiRequest('/api/v1/oauth/providers/config')
    if (data.success) {
      oauthProviders.value = data.providers || []
    }
  } catch (error) {
    console.error('Failed to load OAuth providers:', error)
    showToast('Load failed', 'Could not load OAuth providers', 'error')
  } finally {
    oauthLoading.value = false
  }
}

const openAddProviderModal = () => {
  editingProvider.value = null
  resetProviderForm()
  showProviderModal.value = true
}

const editProvider = (provider) => {
  editingProvider.value = provider
  Object.assign(providerForm, {
    id: provider.id, // Include the provider ID for redirect URI display
    name: provider.name,
    provider_type: provider.provider_type,
    client_id: provider.client_id,
    client_secret: '', // Don't pre-fill secret for security
    auth_url: provider.auth_url,
    token_url: provider.token_url,
    user_info_url: provider.user_info_url,
    scopes: [...provider.scopes],
    button_text: provider.button_text,
    button_color: provider.button_color,
    icon_url: provider.icon_url,
    display_order: provider.display_order,
    enabled: provider.enabled
  })
  showProviderModal.value = true
}

const resetProviderForm = () => {
  Object.assign(providerForm, {
    id: null, // Reset provider ID
    name: '',
    provider_type: 'custom',
    client_id: '',
    client_secret: '',
    auth_url: '',
    token_url: '',
    user_info_url: '',
    scopes: [],
    button_text: '',
    button_color: '#000000',
    icon_url: '',
    display_order: 0,
    enabled: true
  })
}

const onProviderTypeChange = () => {
  const selectedType = availableProviderTypes.find(type => type.value === providerForm.provider_type)
  if (selectedType && selectedType.value !== 'custom') {
    providerForm.auth_url = selectedType.auth_url
    providerForm.token_url = selectedType.token_url
    providerForm.user_info_url = selectedType.user_info_url
    providerForm.scopes = [...selectedType.default_scopes]
    providerForm.button_text = `Sign in with ${selectedType.label}`
  }
}

const addScope = () => {
  if (newScope.value.trim() && !providerForm.scopes.includes(newScope.value.trim())) {
    providerForm.scopes.push(newScope.value.trim())
    newScope.value = ''
  }
}

const removeScope = (index) => {
  providerForm.scopes.splice(index, 1)
}

const saveProvider = async () => {
  try {
    // Validate required fields
    if (!providerForm.name || !providerForm.client_id || !providerForm.auth_url || !providerForm.token_url) {
      showToast('Validation error', 'Please fill in all required fields', 'error')
      return
    }

    const isEditing = editingProvider.value !== null
    const endpoint = isEditing 
      ? `/api/v1/oauth/providers/${editingProvider.value.id}`
      : '/api/v1/oauth/providers'
    const method = isEditing ? 'PUT' : 'POST'

    const data = await apiRequest(endpoint, {
      method,
      body: JSON.stringify(providerForm)
    })

    if (data.success) {
      showToast(
        isEditing ? 'Provider updated' : 'Provider created', 
        data.message || 'OAuth provider has been saved successfully', 
        'success'
      )
      showProviderModal.value = false
      loadOAuthProviders()
    } else {
      showToast('Save failed', data.message || 'Failed to save OAuth provider', 'error')
    }
  } catch (error) {
    console.error('Provider save error:', error)
    showToast('Save failed', 'Could not save OAuth provider', 'error')
  }
}

const toggleProvider = async (providerId, enabled) => {
  try {
    const data = await apiRequest(`/api/v1/oauth/providers/${providerId}`, {
      method: 'PUT',
      body: JSON.stringify({ enabled })
    })

    if (data.success) {
      showToast(
        enabled ? 'Provider enabled' : 'Provider disabled', 
        `OAuth provider has been ${enabled ? 'enabled' : 'disabled'}`, 
        'success'
      )
      loadOAuthProviders()
    } else {
      showToast('Update failed', data.message || 'Failed to update provider status', 'error')
    }
  } catch (error) {
    console.error('Provider toggle error:', error)
    showToast('Update failed', 'Could not update provider status', 'error')
  }
}

const testProvider = async (providerId) => {
  testingProvider.value = providerId
  oauthMessage.value = ''
  
  try {
    const data = await apiRequest(`/api/v1/oauth/providers/${providerId}/test`, {
      method: 'POST'
    })

    if (data.success) {
      oauthMessage.value = 'Provider configuration test passed successfully'
      oauthMessageType.value = 'success'
    } else {
      oauthMessage.value = data.error || 'Provider test failed'
      oauthMessageType.value = 'error'
    }
  } catch (error) {
    console.error('Provider test error:', error)
    oauthMessage.value = 'Could not test provider configuration'
    oauthMessageType.value = 'error'
  } finally {
    testingProvider.value = null
    setTimeout(() => {
      oauthMessage.value = ''
    }, 5000)
  }
}

const deleteProvider = async (providerId, providerName) => {
  if (!confirm(`Are you sure you want to delete the OAuth provider "${providerName}"? This action cannot be undone.`)) {
    return
  }

  try {
    const data = await apiRequest(`/api/v1/oauth/providers/${providerId}`, {
      method: 'DELETE'
    })

    if (data.success) {
      showToast('Provider deleted', 'OAuth provider has been deleted successfully', 'success')
      loadOAuthProviders()
    } else {
      showToast('Delete failed', data.message || 'Failed to delete OAuth provider', 'error')
    }
  } catch (error) {
    console.error('Provider delete error:', error)
    showToast('Delete failed', 'Could not delete OAuth provider', 'error')
  }
}

// Load configuration when component mounts
onMounted(async () => {
  loadConfiguration()
  await loadSmtpConfiguration()
  await loadOAuthProviders()
})
</script>

<style scoped>
/* Component styles inherit from Tailwind */
</style>