<template>
  <div class="min-h-screen bg-background">
    <!-- Header -->
    <div class="border-b border-border bg-surface">
      <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div class="py-6">
          <div class="md:flex md:items-center md:justify-between">
            <div class="min-w-0 flex-1">
              <h1 class="text-2xl font-bold leading-7 text-text sm:truncate sm:text-3xl">
                Server Settings
              </h1>
              <p class="mt-1 text-sm text-text-secondary">
                Configure server infrastructure, SSL certificates, and system settings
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
            v-for="tab in serverSettingsTabs"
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

                <!-- Subheading for Logging -->
                <div class="col-span-full">
                  <h3 class="text-base/7 font-semibold text-text">Logging Configuration</h3>
                  <p class="mt-1 text-sm/6 text-text-secondary">Configure system logging behavior and output format.</p>
                </div>

                <!-- Log Level -->
                <div class="sm:col-span-3">
                  <label for="log_level" class="block text-sm/6 font-medium text-text">Log Level</label>
                  <div class="mt-2">
                    <select 
                      id="log_level" 
                      name="log_level" 
                      v-model="systemConfig.logging.level"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                    >
                      <option value="debug">Debug</option>
                      <option value="info">Info</option>
                      <option value="warning">Warning</option>
                      <option value="error">Error</option>
                    </select>
                  </div>
                </div>

                <!-- Log Format -->
                <div class="sm:col-span-3">
                  <label for="log_format" class="block text-sm/6 font-medium text-text">Log Format</label>
                  <div class="mt-2">
                    <select 
                      id="log_format" 
                      name="log_format" 
                      v-model="systemConfig.logging.format"
                      class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                    >
                      <option value="json">JSON</option>
                      <option value="text">Text</option>
                    </select>
                  </div>
                </div>

                <!-- Enable Debug -->
                <div class="sm:col-span-6">
                  <div class="flex items-start">
                    <div class="flex h-6 items-center">
                      <input 
                        id="enable_debug" 
                        name="enable_debug" 
                        type="checkbox" 
                        v-model="systemConfig.logging.enable_debug"
                        class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600" 
                      />
                    </div>
                    <div class="ml-3">
                      <label for="enable_debug" class="text-sm font-medium text-text">Enable Debug Mode</label>
                      <p class="text-sm text-text-secondary">Enables verbose debug logging for troubleshooting</p>
                    </div>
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

        <!-- Network Configuration -->
        <div v-if="activeTab === 'network'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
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

        <!-- Security Configuration -->
        <div v-if="activeTab === 'security'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
          <div class="px-4 sm:px-0">
            <h2 class="text-base/7 font-semibold text-text">Security Configuration</h2>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure security settings and policies.</p>
          </div>

          <form @submit.prevent="saveSecuritySettings" class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
            <div class="px-4 py-6 sm:p-8">
              <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                
                <!-- JWT Secret -->
                <div class="col-span-full">
                  <div class="flex items-center gap-2 mb-2">
                    <label for="jwt_secret" class="block text-sm/6 font-medium text-text">JWT Secret</label>
                    <div class="relative group">
                      <InformationCircleIcon class="h-4 w-4 text-text-tertiary hover:text-text-secondary cursor-help" />
                      <div class="absolute left-1/2 transform -translate-x-1/2 bottom-full mb-2 w-80 px-3 py-2 text-xs text-white bg-gray-900 rounded-lg opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none z-10">
                        <div class="space-y-1">
                          <div class="font-semibold">JWT Secret Requirements:</div>
                          <div>• Minimum 32 characters (recommended: 64+)</div>
                          <div>• High entropy (cryptographically secure)</div>
                          <div>• No common words (secret, jwt, password, etc.)</div>
                          <div>• Use generated secrets for maximum security</div>
                        </div>
                        <div class="absolute top-full left-1/2 transform -translate-x-1/2 w-0 h-0 border-l-4 border-r-4 border-t-4 border-transparent border-t-gray-900"></div>
                      </div>
                    </div>
                  </div>
                  <div class="mt-2 flex gap-2">
                    <div class="relative flex-1">
                      <input 
                        :type="showJwtSecret ? 'text' : 'password'" 
                        id="jwt_secret" 
                        v-model="systemConfig.security.jwt_secret"
                        class="block w-full rounded-md bg-background px-3 py-1.5 pr-10 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6" 
                        placeholder="Enter secure JWT secret (min 32 characters)"
                      />
                      <button 
                        type="button"
                        @click="showJwtSecret = !showJwtSecret"
                        class="absolute inset-y-0 right-0 pr-3 flex items-center"
                      >
                        <EyeIcon v-if="!showJwtSecret" class="h-5 w-5 text-text-tertiary hover:text-text-secondary" />
                        <EyeSlashIcon v-else class="h-5 w-5 text-text-tertiary hover:text-text-secondary" />
                      </button>
                    </div>
                    <button
                      type="button"
                      @click="generateSecureJwtSecret"
                      class="px-4 py-1.5 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 rounded-md transition-colors duration-200 flex items-center gap-2"
                    >
                      <ArrowPathIcon class="h-4 w-4" />
                      Generate
                    </button>
                  </div>
                  <p class="mt-1 text-xs text-text-secondary">Secret key for JWT token generation. Change with caution.</p>
                </div>

                <!-- CSRF Protection -->
                <div class="sm:col-span-6">
                  <div class="flex items-start">
                    <div class="flex h-6 items-center">
                      <input 
                        id="csrf_enabled" 
                        type="checkbox" 
                        v-model="systemConfig.security.csrf_enabled"
                        class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600" 
                      />
                    </div>
                    <div class="ml-3">
                      <label for="csrf_enabled" class="text-sm font-medium text-text">Enable CSRF Protection</label>
                      <p class="text-sm text-text-secondary">Protects against cross-site request forgery attacks</p>
                    </div>
                  </div>
                </div>

                <!-- Rate Limiting -->
                <div class="col-span-full">
                  <h3 class="text-base/7 font-semibold text-text">Rate Limiting</h3>
                  <p class="mt-1 text-sm/6 text-text-secondary">Configure API rate limiting settings.</p>
                </div>

                <div class="sm:col-span-6">
                  <div class="flex items-start">
                    <div class="flex h-6 items-center">
                      <input 
                        id="rate_limiting_enabled" 
                        type="checkbox" 
                        v-model="systemConfig.security.rate_limiting.enabled"
                        class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600" 
                      />
                    </div>
                    <div class="ml-3">
                      <label for="rate_limiting_enabled" class="text-sm font-medium text-text">Enable Rate Limiting</label>
                      <p class="text-sm text-text-secondary">Limits the number of API requests per minute</p>
                    </div>
                  </div>
                </div>

                <div v-if="systemConfig.security.rate_limiting.enabled" class="sm:col-span-3">
                  <label for="requests_per_minute" class="block text-sm/6 font-medium text-text">Requests Per Minute</label>
                  <div class="mt-2">
                    <input 
                      type="number" 
                      id="requests_per_minute" 
                      v-model.number="systemConfig.security.rate_limiting.requests_per_minute"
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
                {{ isSaving ? 'Saving...' : 'Save Security Settings' }}
              </button>
            </div>
          </form>
        </div>

        <!-- Database Configuration -->
        <div v-if="activeTab === 'database'" class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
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
                  <div class="mt-2 space-y-3">
                    <div class="flex gap-2">
                      <div class="relative flex-1">
                        <input 
                          :type="showDatabasePassword ? 'text' : 'password'" 
                          id="db_password" 
                          v-model="systemConfig.database.password"
                          @input="validatePassword"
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
                    
                    <!-- Password Strength Indicator -->
                    <div v-if="passwordValidation && systemConfig.database.password" class="space-y-2">
                      <div class="flex items-center space-x-2">
                        <div class="flex-1 bg-gray-200 rounded-full h-2">
                          <div 
                            :class="[
                              'h-2 rounded-full transition-all duration-300',
                              passwordValidation.strength === 'weak' ? 'bg-red-500 w-1/4' :
                              passwordValidation.strength === 'fair' ? 'bg-yellow-500 w-2/4' :
                              passwordValidation.strength === 'good' ? 'bg-blue-500 w-3/4' :
                              passwordValidation.strength === 'strong' ? 'bg-green-500 w-full' : 'w-0'
                            ]"
                          ></div>
                        </div>
                        <span 
                          :class="[
                            'text-xs font-medium',
                            passwordValidation.strength === 'weak' ? 'text-red-600' :
                            passwordValidation.strength === 'fair' ? 'text-yellow-600' :
                            passwordValidation.strength === 'good' ? 'text-blue-600' :
                            passwordValidation.strength === 'strong' ? 'text-green-600' : 'text-gray-500'
                          ]"
                        >
                          {{ passwordValidation.strength.toUpperCase() }} ({{ passwordValidation.score }}/100)
                        </span>
                      </div>
                      
                      <!-- Validation Errors -->
                      <div v-if="passwordValidation.errors.length > 0" class="space-y-1">
                        <div v-for="error in passwordValidation.errors" :key="error" class="flex items-start space-x-2">
                          <div class="w-1 h-1 rounded-full bg-red-500 mt-2 flex-shrink-0"></div>
                          <span class="text-xs text-red-600">{{ error }}</span>
                        </div>
                      </div>
                      
                      <!-- Requirements Checklist -->
                      <div class="grid grid-cols-2 gap-2 text-xs">
                        <div class="flex items-center space-x-2">
                          <div :class="['w-2 h-2 rounded-full', systemConfig.database.password.length >= (passwordValidation.requirements?.min_length || 12) ? 'bg-green-500' : 'bg-gray-300']"></div>
                          <span :class="systemConfig.database.password.length >= (passwordValidation.requirements?.min_length || 12) ? 'text-green-600' : 'text-gray-500'">
                            {{ passwordValidation.requirements?.min_length || 12 }}+ characters
                          </span>
                        </div>
                        <div class="flex items-center space-x-2">
                          <div :class="['w-2 h-2 rounded-full', /[A-Z]/.test(systemConfig.database.password) ? 'bg-green-500' : 'bg-gray-300']"></div>
                          <span :class="/[A-Z]/.test(systemConfig.database.password) ? 'text-green-600' : 'text-gray-500'">
                            Uppercase letter
                          </span>
                        </div>
                        <div class="flex items-center space-x-2">
                          <div :class="['w-2 h-2 rounded-full', /[a-z]/.test(systemConfig.database.password) ? 'bg-green-500' : 'bg-gray-300']"></div>
                          <span :class="/[a-z]/.test(systemConfig.database.password) ? 'text-green-600' : 'text-gray-500'">
                            Lowercase letter
                          </span>
                        </div>
                        <div class="flex items-center space-x-2">
                          <div :class="['w-2 h-2 rounded-full', /[0-9]/.test(systemConfig.database.password) ? 'bg-green-500' : 'bg-gray-300']"></div>
                          <span :class="/[0-9]/.test(systemConfig.database.password) ? 'text-green-600' : 'text-gray-500'">
                            Number
                          </span>
                        </div>
                        <div class="flex items-center space-x-2">
                          <div :class="['w-2 h-2 rounded-full', /[!@#$%^&*()_+\-=\[\]{}|;:,.<>?]/.test(systemConfig.database.password) ? 'bg-green-500' : 'bg-gray-300']"></div>
                          <span :class="/[!@#$%^&*()_+\-=\[\]{}|;:,.<>?]/.test(systemConfig.database.password) ? 'text-green-600' : 'text-gray-500'">
                            Special character
                          </span>
                        </div>
                      </div>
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

      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  LockClosedIcon,
  Cog6ToothIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  CircleStackIcon,
  EyeIcon,
  EyeSlashIcon,
  InformationCircleIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import SSLConfiguration from './settings/SSLConfiguration.vue'
import { useToast } from '@/composables/useToast'
import { getAPIConfigAsync, apiRequest } from '@/config/api'
import { useAuthStore } from '@/stores/auth'
import axios from 'axios'

const { showToast } = useToast()
const authStore = useAuthStore()

const activeTab = ref('ssl')

// Password visibility and validation
const showJwtSecret = ref(false)
const showDatabasePassword = ref(false)
const passwordValidation = ref(null)
const generatingPassword = ref(false)

// System configuration from privycs.json
const systemConfig = ref({
  environment: 'production',
  system_config: {
    hostname: '',
    domain: '',
    production_domain: '',
    subdomains: {
      app: 'app',
      gateway: 'gateway'
    }
  },
  database: {
    host: 'localhost',
    port: 5432,
    name: 'privycs',
    username: 'privycs',
    password: '',
    ssl_mode: 'disable',
    max_connections: 25,
    connection_timeout: '30s'
  },
  agent: {
    server_id: '',
    location: '',
    api_port: 8080,
    metrics_port: 8081,
    monitoring_enabled: true,
    wireguard_monitor_interval: '10s',
    metrics_collection_interval: '2s',
    gateway_url: ''
  },
  gateway: {
    host: '0.0.0.0',
    port: 8090,
    websocket_enabled: true,
    tls_enabled: false,
    cert_file: '',
    key_file: '',
    cors_origins: []
  },
  frontend: {
    port: 3000,
    host: '0.0.0.0',
    api_base_url: '',
    latency_api_url: '',
    websocket_url: ''
  },
  logging: {
    level: 'info',
    format: 'json',
    enable_debug: false
  },
  security: {
    jwt_secret: '',
    csrf_enabled: true,
    rate_limiting: {
      enabled: true,
      requests_per_minute: 100
    }
  }
})

// Loading state
const isLoading = ref(false)
const isSaving = ref(false)

const serverSettingsTabs = [
  {
    id: 'ssl',
    name: 'SSL/TLS Configuration',
    icon: LockClosedIcon
  },
  {
    id: 'system',
    name: 'System Configuration',
    icon: Cog6ToothIcon
  },
  {
    id: 'network',
    name: 'Network Configuration',
    icon: GlobeAltIcon
  },
  {
    id: 'security',
    name: 'Security Configuration',
    icon: ShieldCheckIcon
  },
  {
    id: 'database',
    name: 'Database Configuration',
    icon: CircleStackIcon
  }
]

// Load configuration from privycs.json
const loadConfiguration = async () => {
  isLoading.value = true
  try {
    const response = await apiRequest('/api/v1/config/privycs')
    const data = await response.json()
    if (data.success) {
      // Deep merge loaded config with defaults
      Object.assign(systemConfig.value, data.config)
    }
  } catch (error) {
    // Handle authentication errors
    if (error.status === 401 || error.isAuthError) {
      console.log('Authentication failed - user will be redirected to login')
      showToast('Session Expired', 'Please log in again to access settings', 'warning')
      // The apiRequest function will handle the redirect
      return
    }
    
    console.warn('Could not load privycs.json configuration:', error)
    showToast('Configuration Load Failed', 'Could not load server configuration. Using defaults.', 'warning')
    // Fail silently - use defaults
  } finally {
    isLoading.value = false
  }
}

// Save system settings
const saveSystemSettings = async () => {
  isSaving.value = true
  try {
    const response = await apiRequest('/api/v1/config/privycs/system', {
      method: 'POST',
      body: JSON.stringify({
        environment: systemConfig.value.environment,
        system_config: systemConfig.value.system_config,
        logging: systemConfig.value.logging
      })
    })
    const data = await response.json()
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

// Save network settings
const saveNetworkSettings = async () => {
  isSaving.value = true
  try {
    const response = await apiRequest('/api/v1/config/privycs/network', {
      method: 'POST',
      body: JSON.stringify({
        gateway: systemConfig.value.gateway,
        frontend: systemConfig.value.frontend,
        agent: systemConfig.value.agent
      })
    })
    const data = await response.json()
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

// Save security settings with JWT secret rotation
const saveSecuritySettings = async () => {
  isSaving.value = true
  try {
    // Check if JWT secret has changed
    const originalConfig = await loadOriginalConfig()
    const jwtSecretChanged = originalConfig && originalConfig.security.jwt_secret !== systemConfig.value.security.jwt_secret

    if (jwtSecretChanged) {
      // Show warning about JWT secret rotation
      const confirmed = confirm(
        'WARNING: Changing the JWT secret will log out all users immediately. ' +
        'All active sessions will be invalidated. Do you want to continue?'
      )
      
      if (!confirmed) {
        isSaving.value = false
        return
      }

      // Use dedicated JWT secret rotation endpoint
      const jwtResponse = await apiRequest('/api/v1/security/rotate/jwt-secret', {
        method: 'POST',
        body: JSON.stringify({
          new_secret: systemConfig.value.security.jwt_secret
        })
      })
      
      const jwtData = await jwtResponse.json()
      if (!jwtData.success) {
        showToast('JWT rotation failed', jwtData.message || 'Failed to rotate JWT secret', 'error')
        if (jwtData.errors) {
          // Show validation errors
          const errorMessages = jwtData.errors.map(err => err.message).join(', ')
          showToast('Validation errors', errorMessages, 'error')
        }
        isSaving.value = false
        return
      }

      showToast('JWT Secret Rotated', 'All sessions invalidated. You will be redirected to login.', 'success')
      
      // Don't try to save other settings when JWT was rotated - session is invalidated
      // Give the user a moment to see the success message before redirect
      setTimeout(() => {
        // Clear auth state and redirect to login (silent - no API call since token is already invalidated)
        authStore.silentLogout()
      }, 2000)
      
      isSaving.value = false
      return
    }

    // Save other security settings (only if JWT secret was NOT rotated)
    const securityConfig = { ...systemConfig.value.security }
    
    const response = await apiRequest('/api/v1/config/privycs/security', {
      method: 'POST',
      body: JSON.stringify({
        security: securityConfig
      })
    })
    
    const data = await response.json()
    if (data.success) {
      showToast('Security settings saved', 'Security configuration has been saved successfully', 'success')
    } else {
      showToast('Save failed', data.message || 'Failed to save security settings', 'error')
    }
  } catch (error) {
    console.error('Security settings save error:', error)
    
    // Handle authentication errors
    if (error.status === 401 || error.isAuthError) {
      showToast('Session Expired', 'Please log in again to save settings', 'warning')
      // The apiRequest function will handle the redirect
      return
    }
    
    showToast('Save failed', 'Could not save security settings', 'error')
  } finally {
    isSaving.value = false
  }
}

// Save database settings with password rotation
const saveDatabaseSettings = async () => {
  isSaving.value = true
  try {
    // Check if database password has changed
    const originalConfig = await loadOriginalConfig()
    const passwordChanged = originalConfig && originalConfig.database.password !== systemConfig.value.database.password

    if (passwordChanged) {
      // Show warning about database password rotation
      const confirmed = confirm(
        'WARNING: Changing the database password will temporarily affect database connectivity. ' +
        'The system will attempt to update the connection pool automatically. Do you want to continue?'
      )
      
      if (!confirmed) {
        isSaving.value = false
        return
      }

      // Use dedicated database password rotation endpoint
      const dbResponse = await apiRequest('/api/v1/security/rotate/database-password', {
        method: 'POST',
        body: JSON.stringify({
          username: systemConfig.value.database.username,
          new_password: systemConfig.value.database.password
        })
      })
      
      const dbData = await dbResponse.json()
      if (!dbData.success) {
        showToast('Database password rotation failed', dbData.message || 'Failed to rotate database password', 'error')
        if (dbData.errors) {
          // Show validation errors
          const errorMessages = dbData.errors.map(err => err.message).join(', ')
          showToast('Validation errors', errorMessages, 'error')
        }
        isSaving.value = false
        return
      }

      showToast('Database password rotated', 'Database password updated with zero downtime', 'success')
    }

    // Only save other database settings if password was not changed
    // Password rotation already updates the configuration file
    if (!passwordChanged) {
      const response = await apiRequest('/api/v1/config/privycs/database', {
        method: 'POST',
        body: JSON.stringify({
          database: systemConfig.value.database
        })
      })
      
      const data = await response.json()
      if (data.success) {
        showToast('Database settings saved', 'Database configuration has been saved successfully', 'success')
      } else {
        showToast('Save failed', data.message || 'Failed to save database settings', 'error')
      }
    }
    // If password was changed, rotation API already handled everything
  } catch (error) {
    console.error('Database settings save error:', error)
    showToast('Save failed', 'Could not save database settings', 'error')
  } finally {
    isSaving.value = false
  }
}

// Generate secure JWT secret
const generateSecureJwtSecret = () => {
  // Generate cryptographically secure random bytes
  const array = new Uint8Array(64) // 64 bytes = 512 bits
  crypto.getRandomValues(array)
  
  // Convert to base64 and make URL-safe
  const base64 = btoa(String.fromCharCode.apply(null, array))
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=+$/, '') // Remove padding
  
  // Take first 64 characters for consistent length
  const secureSecret = base64.substring(0, 64)
  
  // Update the JWT secret field
  systemConfig.value.security.jwt_secret = secureSecret
  
  // Show the secret by default when generated
  showJwtSecret.value = true
  
  // Show success message
  showToast('JWT Secret Generated', 'New secure JWT secret generated with high entropy', 'success')
}

// Password validation function
const validatePassword = async () => {
  if (!systemConfig.value.database.password) {
    passwordValidation.value = null
    return
  }

  try {
    const response = await apiRequest('/api/v1/security/validate-password', {
      method: 'POST',
      body: JSON.stringify({
        password: systemConfig.value.database.password
      })
    })

    if (response.ok) {
      const data = await response.json()
      passwordValidation.value = data
    } else {
      // Fallback to client-side validation if API fails
      passwordValidation.value = clientSidePasswordValidation(systemConfig.value.database.password)
    }
  } catch (error) {
    console.warn('Password validation API failed, using fallback:', error)
    // Fallback to client-side validation
    passwordValidation.value = clientSidePasswordValidation(systemConfig.value.database.password)
  }
}

// Client-side password validation fallback
const clientSidePasswordValidation = (password) => {
  const result = {
    valid: true,
    score: 0,
    strength: 'weak',
    errors: [],
    suggestions: [],
    requirements: {
      min_length: 12,
      require_uppercase: true,
      require_lowercase: true,
      require_numbers: true,
      require_symbols: true,
      max_length: 128
    }
  }

  // Length check
  if (password.length < 12) {
    result.valid = false
    result.errors.push('Password must be at least 12 characters long')
  } else {
    result.score += 20
  }

  // Character requirements
  const hasUpper = /[A-Z]/.test(password)
  const hasLower = /[a-z]/.test(password)
  const hasNumber = /[0-9]/.test(password)
  const hasSymbol = /[!@#$%^&*()_+\-=\[\]{}|;:,.<>?]/.test(password)

  if (!hasUpper) {
    result.valid = false
    result.errors.push('Password must contain at least one uppercase letter')
  } else {
    result.score += 15
  }

  if (!hasLower) {
    result.valid = false
    result.errors.push('Password must contain at least one lowercase letter')
  } else {
    result.score += 15
  }

  if (!hasNumber) {
    result.valid = false
    result.errors.push('Password must contain at least one number')
  } else {
    result.score += 15
  }

  if (!hasSymbol) {
    result.valid = false
    result.errors.push('Password must contain at least one special character')
  } else {
    result.score += 15
  }

  // Additional scoring
  if (password.length >= 16) result.score += 10
  if (password.length >= 20) result.score += 10

  // Determine strength
  if (result.score >= 80) result.strength = 'strong'
  else if (result.score >= 60) result.strength = 'good'
  else if (result.score >= 40) result.strength = 'fair'
  else result.strength = 'weak'

  return result
}

// Generate secure password
const generatePassword = async () => {
  generatingPassword.value = true

  try {
    const response = await apiRequest('/api/v1/security/generate-password', {
      method: 'POST',
      body: JSON.stringify({
        length: 16
      })
    })

    if (response.ok) {
      const data = await response.json()
      systemConfig.value.database.password = data.password
      passwordValidation.value = data.validation
      
      // Show the password
      showDatabasePassword.value = true
      
      showToast('Password Generated', `Secure password generated (Strength: ${data.validation.strength.toUpperCase()})`, 'success')
    } else {
      // Fallback to client-side generation
      const password = generateClientSidePassword()
      systemConfig.value.database.password = password
      showDatabasePassword.value = true
      
      // Validate the generated password
      await validatePassword()
      
      showToast('Password Generated', 'Secure password generated (fallback method)', 'success')
    }
  } catch (error) {
    console.warn('Password generation API failed, using fallback:', error)
    
    // Client-side fallback
    const password = generateClientSidePassword()
    systemConfig.value.database.password = password
    showDatabasePassword.value = true
    
    // Validate the generated password
    await validatePassword()
    
    showToast('Password Generated', 'Secure password generated (fallback method)', 'success')
  } finally {
    generatingPassword.value = false
  }
}

// Client-side password generation fallback
const generateClientSidePassword = () => {
  const lowercase = 'abcdefghijklmnopqrstuvwxyz'
  const uppercase = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'
  const numbers = '0123456789'
  const symbols = '!@#$%^&*()_+-=[]{}|;:,.<>?'
  const allChars = lowercase + uppercase + numbers + symbols
  
  let password = ''
  
  // Ensure at least one from each category
  password += lowercase[Math.floor(Math.random() * lowercase.length)]
  password += uppercase[Math.floor(Math.random() * uppercase.length)]
  password += numbers[Math.floor(Math.random() * numbers.length)]
  password += symbols[Math.floor(Math.random() * symbols.length)]
  
  // Fill the rest randomly
  for (let i = 4; i < 16; i++) {
    password += allChars[Math.floor(Math.random() * allChars.length)]
  }
  
  // Shuffle the password
  return password.split('').sort(() => Math.random() - 0.5).join('')
}

// Load original configuration for comparison
const loadOriginalConfig = async () => {
  try {
    const response = await apiRequest('/api/v1/config/privycs')
    const data = await response.json()
    return data.success ? data.config : null
  } catch (error) {
    // Handle authentication errors
    if (error.status === 401 || error.isAuthError) {
      console.log('Authentication failed while loading original config')
      return null
    }
    
    console.warn('Could not load original configuration for comparison:', error)
    return null
  }
}

// Load configuration when component mounts
onMounted(() => {
  loadConfiguration()
})
</script>

<style scoped>
/* Component styles inherit from Tailwind */
</style>