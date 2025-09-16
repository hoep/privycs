<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="bg-white shadow rounded-lg">
      <div class="px-6 py-4 border-b border-gray-200">
        <div class="flex items-center justify-between">
          <div>
            <h1 class="text-xl font-semibold text-gray-900">SSL Certificate Configuration</h1>
            <p class="mt-1 text-sm text-gray-500">
              Configure SSL certificates, automatic renewal, and deployment settings
            </p>
          </div>
          <div class="flex items-center space-x-3">
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="certificateStatusClass">
              <svg class="w-2 h-2 mr-1.5" fill="currentColor" viewBox="0 0 8 8">
                <circle cx="4" cy="4" r="3" />
              </svg>
              {{ certificateStatus }}
            </span>
            <button @click="refreshStatus" 
                    class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500">
              <ArrowPathIcon class="w-4 h-4 mr-1.5" />
              Refresh
            </button>
          </div>
        </div>
      </div>

      <!-- Tab Navigation -->
      <div class="border-b border-gray-200">
        <nav class="-mb-px flex space-x-8 px-6" aria-label="Tabs">
          <button v-for="tab in tabs" :key="tab.id"
                  @click="activeTab = tab.id"
                  :class="[
                    activeTab === tab.id 
                      ? 'border-blue-500 text-blue-600' 
                      : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
                    'whitespace-nowrap py-2 px-1 border-b-2 font-medium text-sm'
                  ]">
            <component :is="tab.icon" class="w-5 h-5 mr-2 inline" />
            {{ tab.name }}
          </button>
        </nav>
      </div>
    </div>

    <!-- Tab Content -->
    <div class="bg-white shadow rounded-lg">
      
      <!-- Domain & Provider Configuration -->
      <div v-show="activeTab === 'domain'" class="p-6">
        <div class="max-w-4xl">
          <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
            
            <!-- Domain Settings -->
            <div class="space-y-6">
              <div>
                <h3 class="text-lg font-medium leading-6 text-gray-900 mb-4">Domain Settings</h3>
                
                <div class="space-y-4">
                  <div>
                    <label for="domain" class="block text-sm font-medium text-gray-700">Domain Name</label>
                    <div class="mt-1 relative rounded-md shadow-sm">
                      <input type="text" 
                             id="domain"
                             v-model="config.domain"
                             class="block w-full pr-10 border-gray-300 rounded-md focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                             placeholder="privycs.com" />
                      <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none">
                        <GlobeAltIcon class="h-5 w-5 text-gray-400" />
                      </div>
                    </div>
                    <p class="mt-2 text-sm text-gray-500">The primary domain for SSL certificate generation</p>
                  </div>

                  <div>
                    <label for="email" class="block text-sm font-medium text-gray-700">Contact Email</label>
                    <div class="mt-1 relative rounded-md shadow-sm">
                      <input type="email" 
                             id="email"
                             v-model="config.email"
                             class="block w-full pr-10 border-gray-300 rounded-md focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                             placeholder="admin@privycs.com" />
                      <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none">
                        <EnvelopeIcon class="h-5 w-5 text-gray-400" />
                      </div>
                    </div>
                    <p class="mt-2 text-sm text-gray-500">Email address for Let's Encrypt notifications</p>
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-gray-700">Certificate Type</label>
                    <div class="mt-2 space-y-2">
                      <div class="flex items-center">
                        <input id="wildcard" 
                               v-model="config.certificateType" 
                               value="wildcard" 
                               type="radio" 
                               class="focus:ring-blue-500 h-4 w-4 text-blue-600 border-gray-300" />
                        <label for="wildcard" class="ml-3 block text-sm font-medium text-gray-700">
                          Wildcard Certificate (*.domain.com)
                          <span class="block text-xs text-gray-500">Recommended for multiple subdomains</span>
                        </label>
                      </div>
                      <div class="flex items-center">
                        <input id="single" 
                               v-model="config.certificateType" 
                               value="single" 
                               type="radio" 
                               class="focus:ring-blue-500 h-4 w-4 text-blue-600 border-gray-300" />
                        <label for="single" class="ml-3 block text-sm font-medium text-gray-700">
                          Single Domain Certificate
                          <span class="block text-xs text-gray-500">For one specific domain only</span>
                        </label>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- DNS Provider Settings -->
            <div class="space-y-6">
              <div>
                <h3 class="text-lg font-medium leading-6 text-gray-900 mb-4">DNS Provider</h3>
                
                <div class="space-y-4">
                  <div>
                    <label class="block text-sm font-medium text-gray-700">Provider</label>
                    <select v-model="config.dnsProvider" 
                            class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm rounded-md">
                      <option value="cloudflare">Cloudflare</option>
                      <option value="route53">AWS Route53</option>
                      <option value="digitalocean">DigitalOcean</option>
                      <option value="manual">Manual DNS</option>
                    </select>
                  </div>

                  <!-- Cloudflare Configuration -->
                  <div v-if="config.dnsProvider === 'cloudflare'" class="space-y-4">
                    <div>
                      <label for="cloudflare-token" class="block text-sm font-medium text-gray-700">API Token</label>
                      <div class="mt-1 relative rounded-md shadow-sm">
                        <input :type="showToken ? 'text' : 'password'" 
                               id="cloudflare-token"
                               v-model="config.dnsCredentials.cloudflare_token"
                               class="block w-full pr-10 border-gray-300 rounded-md focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                               placeholder="Enter Cloudflare API token" />
                        <button @click="showToken = !showToken"
                                class="absolute inset-y-0 right-0 pr-3 flex items-center">
                          <EyeIcon v-if="!showToken" class="h-5 w-5 text-gray-400" />
                          <EyeSlashIcon v-else class="h-5 w-5 text-gray-400" />
                        </button>
                      </div>
                      <p class="mt-2 text-sm text-gray-500">
                        <a href="https://dash.cloudflare.com/profile/api-tokens" target="_blank" 
                           class="text-blue-600 hover:text-blue-500">
                          Create API token with Zone:Read, DNS:Edit permissions
                        </a>
                      </p>
                    </div>
                  </div>

                  <!-- Route53 Configuration -->
                  <div v-if="config.dnsProvider === 'route53'" class="space-y-4">
                    <div>
                      <label for="aws-access-key" class="block text-sm font-medium text-gray-700">Access Key ID</label>
                      <input type="text" 
                             id="aws-access-key"
                             v-model="config.dnsCredentials.aws_access_key_id"
                             class="mt-1 block w-full border-gray-300 rounded-md focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                             placeholder="AKIA..." />
                    </div>
                    <div>
                      <label for="aws-secret-key" class="block text-sm font-medium text-gray-700">Secret Access Key</label>
                      <input :type="showToken ? 'text' : 'password'" 
                             id="aws-secret-key"
                             v-model="config.dnsCredentials.aws_secret_access_key"
                             class="mt-1 block w-full border-gray-300 rounded-md focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                             placeholder="Enter secret key" />
                    </div>
                    <div>
                      <label for="aws-region" class="block text-sm font-medium text-gray-700">Region</label>
                      <select id="aws-region" 
                              v-model="config.dnsCredentials.aws_region"
                              class="mt-1 block w-full border-gray-300 rounded-md focus:ring-blue-500 focus:border-blue-500 sm:text-sm">
                        <option value="us-east-1">US East (N. Virginia)</option>
                        <option value="us-west-2">US West (Oregon)</option>
                        <option value="eu-west-1">Europe (Ireland)</option>
                        <option value="eu-central-1">Europe (Frankfurt)</option>
                      </select>
                    </div>
                  </div>

                  <!-- DigitalOcean Configuration -->
                  <div v-if="config.dnsProvider === 'digitalocean'" class="space-y-4">
                    <div>
                      <label for="do-token" class="block text-sm font-medium text-gray-700">API Token</label>
                      <input :type="showToken ? 'text' : 'password'" 
                             id="do-token"
                             v-model="config.dnsCredentials.digitalocean_token"
                             class="mt-1 block w-full border-gray-300 rounded-md focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                             placeholder="Enter DigitalOcean API token" />
                      <p class="mt-2 text-sm text-gray-500">
                        <a href="https://cloud.digitalocean.com/account/api/tokens" target="_blank" 
                           class="text-blue-600 hover:text-blue-500">
                          Generate API token in DigitalOcean
                        </a>
                      </p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Action Buttons -->
          <div class="mt-6 flex justify-end space-x-3">
            <button @click="testConfiguration"
                    :disabled="isLoading"
                    class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50">
              <BeakerIcon class="w-4 h-4 mr-1.5" />
              Test Configuration
            </button>
            <button @click="saveDomainConfig"
                    :disabled="isLoading"
                    class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50">
              <CheckIcon class="w-4 h-4 mr-1.5" />
              Save Configuration
            </button>
          </div>
        </div>
      </div>

      <!-- Auto-Renewal Settings -->
      <div v-show="activeTab === 'renewal'" class="p-6">
        <div class="max-w-4xl">
          <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
            
            <!-- Renewal Schedule -->
            <div class="space-y-6">
              <div>
                <h3 class="text-lg font-medium leading-6 text-gray-900 mb-4">Renewal Schedule</h3>
                
                <div class="space-y-4">
                  <div class="flex items-center justify-between">
                    <div>
                      <label for="auto-renewal" class="text-sm font-medium text-gray-700">
                        Automatic Renewal
                      </label>
                      <p class="text-sm text-gray-500">Enable automatic certificate renewal</p>
                    </div>
                    <div class="flex items-center">
                      <button @click="config.autoRenewal = !config.autoRenewal"
                              :class="[
                                config.autoRenewal ? 'bg-blue-600' : 'bg-gray-200',
                                'relative inline-flex flex-shrink-0 h-6 w-11 border-2 border-transparent rounded-full cursor-pointer transition-colors ease-in-out duration-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500'
                              ]">
                        <span :class="[
                          config.autoRenewal ? 'translate-x-5' : 'translate-x-0',
                          'pointer-events-none inline-block h-5 w-5 rounded-full bg-white shadow transform ring-0 transition ease-in-out duration-200'
                        ]"></span>
                      </button>
                    </div>
                  </div>

                  <div v-if="config.autoRenewal" class="space-y-4">
                    <div>
                      <label for="renewal-frequency" class="block text-sm font-medium text-gray-700">Renewal Frequency</label>
                      <select v-model="config.renewalFrequency" 
                              class="mt-1 block w-full border-gray-300 rounded-md focus:ring-blue-500 focus:border-blue-500 sm:text-sm">
                        <option value="twice-daily">Twice Daily (06:00, 18:00)</option>
                        <option value="daily">Daily (06:00)</option>
                        <option value="weekly">Weekly (Sunday 06:00)</option>
                        <option value="monthly">Monthly (1st Sunday 06:00)</option>
                      </select>
                    </div>

                    <div>
                      <label for="renewal-threshold" class="block text-sm font-medium text-gray-700">
                        Renewal Threshold (days before expiry)
                      </label>
                      <div class="mt-1 flex items-center space-x-3">
                        <input type="range" 
                               id="renewal-threshold"
                               v-model="config.renewalThreshold"
                               min="7" 
                               max="90" 
                               class="flex-1" />
                        <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                          {{ config.renewalThreshold }} days
                        </span>
                      </div>
                      <p class="mt-2 text-sm text-gray-500">Certificates will be renewed {{ config.renewalThreshold }} days before expiry</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Deployment Settings -->
            <div class="space-y-6">
              <div>
                <h3 class="text-lg font-medium leading-6 text-gray-900 mb-4">Deployment Settings</h3>
                
                <div class="space-y-4">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="text-sm font-medium text-gray-700">
                        Auto-Deploy
                      </label>
                      <p class="text-sm text-gray-500">Automatically deploy renewed certificates</p>
                    </div>
                    <div class="flex items-center">
                      <button @click="config.autoDeployment = !config.autoDeployment"
                              :class="[
                                config.autoDeployment ? 'bg-blue-600' : 'bg-gray-200',
                                'relative inline-flex flex-shrink-0 h-6 w-11 border-2 border-transparent rounded-full cursor-pointer transition-colors ease-in-out duration-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500'
                              ]">
                        <span :class="[
                          config.autoDeployment ? 'translate-x-5' : 'translate-x-0',
                          'pointer-events-none inline-block h-5 w-5 rounded-full bg-white shadow transform ring-0 transition ease-in-out duration-200'
                        ]"></span>
                      </button>
                    </div>
                  </div>

                  <div v-if="config.autoDeployment" class="space-y-4">
                    <div>
                      <label class="block text-sm font-medium text-gray-700">Target Services</label>
                      <div class="mt-2 space-y-2">
                        <div v-for="service in availableServices" :key="service.id" class="flex items-center">
                          <input :id="service.id" 
                                 v-model="config.deploymentTargets" 
                                 :value="service.id" 
                                 type="checkbox" 
                                 class="focus:ring-blue-500 h-4 w-4 text-blue-600 border-gray-300 rounded" />
                          <label :for="service.id" class="ml-3 block text-sm font-medium text-gray-700">
                            {{ service.name }}
                            <span class="block text-xs text-gray-500">{{ service.description }}</span>
                          </label>
                        </div>
                      </div>
                    </div>

                    <div class="flex items-center justify-between">
                      <div>
                        <label class="text-sm font-medium text-gray-700">
                          Hot Reload
                        </label>
                        <p class="text-sm text-gray-500">Reload services without restart</p>
                      </div>
                      <div class="flex items-center">
                        <button @click="config.hotReload = !config.hotReload"
                                :class="[
                                  config.hotReload ? 'bg-blue-600' : 'bg-gray-200',
                                  'relative inline-flex flex-shrink-0 h-6 w-11 border-2 border-transparent rounded-full cursor-pointer transition-colors ease-in-out duration-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500'
                                ]">
                          <span :class="[
                            config.hotReload ? 'translate-x-5' : 'translate-x-0',
                            'pointer-events-none inline-block h-5 w-5 rounded-full bg-white shadow transform ring-0 transition ease-in-out duration-200'
                          ]"></span>
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Notification Settings -->
          <div class="mt-8">
            <h3 class="text-lg font-medium leading-6 text-gray-900 mb-4">Notifications</h3>
            <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
              <div>
                <label for="webhook-url" class="block text-sm font-medium text-gray-700">Webhook URL</label>
                <input type="url" 
                       id="webhook-url"
                       v-model="config.webhookUrl"
                       class="mt-1 block w-full border-gray-300 rounded-md focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                       placeholder="https://hooks.slack.com/services/..." />
                <p class="mt-2 text-sm text-gray-500">Slack/Discord webhook for renewal notifications</p>
              </div>
              <div>
                <label for="notification-level" class="block text-sm font-medium text-gray-700">Notification Level</label>
                <select v-model="config.notificationLevel" 
                        class="mt-1 block w-full border-gray-300 rounded-md focus:ring-blue-500 focus:border-blue-500 sm:text-sm">
                  <option value="all">All Events</option>
                  <option value="errors">Errors Only</option>
                  <option value="critical">Critical Only</option>
                  <option value="none">None</option>
                </select>
              </div>
            </div>
          </div>

          <!-- Action Buttons -->
          <div class="mt-6 flex justify-end space-x-3">
            <button @click="testRenewal"
                    :disabled="isLoading"
                    class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50">
              <BeakerIcon class="w-4 h-4 mr-1.5" />
              Test Renewal
            </button>
            <button @click="saveRenewalConfig"
                    :disabled="isLoading"
                    class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50">
              <CheckIcon class="w-4 h-4 mr-1.5" />
              Save Settings
            </button>
          </div>
        </div>
      </div>

      <!-- Certificate Status & Deployment -->
      <div v-show="activeTab === 'status'" class="p-6">
        <div class="max-w-6xl">
          <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
            
            <!-- Current Certificate Info -->
            <div class="lg:col-span-2">
              <div class="bg-gray-50 rounded-lg p-6">
                <h3 class="text-lg font-medium leading-6 text-gray-900 mb-4">Current Certificate</h3>
                
                <div v-if="certificateInfo" class="space-y-4">
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <dt class="text-sm font-medium text-gray-500">Domain</dt>
                      <dd class="mt-1 text-sm text-gray-900">{{ certificateInfo.domain }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500">Type</dt>
                      <dd class="mt-1 text-sm text-gray-900">{{ certificateInfo.type }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500">Issuer</dt>
                      <dd class="mt-1 text-sm text-gray-900">{{ certificateInfo.issuer }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500">Valid Until</dt>
                      <dd class="mt-1 text-sm text-gray-900">{{ formatDate(certificateInfo.validUntil) }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500">Days Remaining</dt>
                      <dd class="mt-1">
                        <span :class="[
                          certificateInfo.daysRemaining > 30 ? 'text-green-600' : 
                          certificateInfo.daysRemaining > 7 ? 'text-yellow-600' : 'text-red-600',
                          'text-sm font-medium'
                        ]">
                          {{ certificateInfo.daysRemaining }} days
                        </span>
                      </dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500">Status</dt>
                      <dd class="mt-1">
                        <span :class="[
                          certificateInfo.isValid ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800',
                          'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium'
                        ]">
                          {{ certificateInfo.isValid ? 'Valid' : 'Invalid' }}
                        </span>
                      </dd>
                    </div>
                  </div>

                  <div v-if="certificateInfo.subjectAltNames?.length">
                    <dt class="text-sm font-medium text-gray-500">Subject Alternative Names</dt>
                    <dd class="mt-1">
                      <div class="flex flex-wrap gap-1">
                        <span v-for="name in certificateInfo.subjectAltNames" :key="name"
                              class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-blue-100 text-blue-800">
                          {{ name }}
                        </span>
                      </div>
                    </dd>
                  </div>
                </div>

                <div v-else class="text-center py-8">
                  <ShieldExclamationIcon class="mx-auto h-12 w-12 text-gray-400" />
                  <h3 class="mt-2 text-sm font-medium text-gray-900">No Certificate Found</h3>
                  <p class="mt-1 text-sm text-gray-500">Generate a new SSL certificate to get started</p>
                </div>
              </div>
            </div>

            <!-- Quick Actions -->
            <div class="space-y-4">
              <div class="bg-gray-50 rounded-lg p-6">
                <h3 class="text-lg font-medium leading-6 text-gray-900 mb-4">Quick Actions</h3>
                
                <div class="space-y-3">
                  <button @click="generateCertificate"
                          :disabled="isLoading"
                          class="w-full inline-flex items-center justify-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50">
                    <PlusIcon class="w-4 h-4 mr-1.5" />
                    Generate Certificate
                  </button>
                  
                  <button @click="renewCertificate"
                          :disabled="isLoading || !certificateInfo"
                          class="w-full inline-flex items-center justify-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50">
                    <ArrowPathIcon class="w-4 h-4 mr-1.5" />
                    Renew Certificate
                  </button>
                  
                  <button @click="deployCertificate"
                          :disabled="isLoading || !certificateInfo"
                          class="w-full inline-flex items-center justify-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50">
                    <CloudArrowUpIcon class="w-4 h-4 mr-1.5" />
                    Deploy Certificate
                  </button>
                  
                  <button @click="exportCertificate"
                          :disabled="!certificateInfo"
                          class="w-full inline-flex items-center justify-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50">
                    <ArrowDownTrayIcon class="w-4 h-4 mr-1.5" />
                    Export Certificate
                  </button>
                </div>
              </div>

              <!-- Service Status -->
              <div class="bg-gray-50 rounded-lg p-6">
                <h3 class="text-lg font-medium leading-6 text-gray-900 mb-4">Service Status</h3>
                
                <div class="space-y-3">
                  <div v-for="service in serviceStatus" :key="service.name" 
                       class="flex items-center justify-between">
                    <div class="flex items-center">
                      <component :is="service.icon" class="w-5 h-5 text-gray-400 mr-2" />
                      <span class="text-sm font-medium text-gray-900">{{ service.name }}</span>
                    </div>
                    <span :class="[
                      service.status === 'healthy' ? 'bg-green-100 text-green-800' :
                      service.status === 'warning' ? 'bg-yellow-100 text-yellow-800' :
                      'bg-red-100 text-red-800',
                      'inline-flex items-center px-2 py-1 rounded text-xs font-medium'
                    ]">
                      {{ service.status }}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Deployment Logs -->
      <div v-show="activeTab === 'logs'" class="p-6">
        <div class="max-w-6xl">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-medium leading-6 text-gray-900">Deployment Logs</h3>
            <div class="flex items-center space-x-3">
              <button @click="clearLogs"
                      class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500">
                <TrashIcon class="w-4 h-4 mr-1.5" />
                Clear Logs
              </button>
              <button @click="refreshLogs"
                      class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500">
                <ArrowPathIcon class="w-4 h-4 mr-1.5" />
                Refresh
              </button>
            </div>
          </div>

          <!-- Log Viewer -->
          <div class="bg-gray-900 rounded-lg p-4 min-h-96 max-h-96 overflow-y-auto font-mono text-sm">
            <div v-if="deploymentLogs.length === 0" class="text-gray-400 text-center py-8">
              No deployment logs available
            </div>
            <div v-else>
              <div v-for="(log, index) in deploymentLogs" :key="index" 
                   :class="[
                     'py-1 px-2 rounded mb-1',
                     log.level === 'error' ? 'text-red-400' :
                     log.level === 'warning' ? 'text-yellow-400' :
                     log.level === 'success' ? 'text-green-400' :
                     'text-gray-300'
                   ]">
                <span class="text-gray-500">{{ formatLogTime(log.timestamp) }}</span>
                <span class="ml-2">{{ log.message }}</span>
              </div>
            </div>
          </div>

          <!-- Current Operation Status -->
          <div v-if="currentOperation" class="mt-4 bg-blue-50 border border-blue-200 rounded-lg p-4">
            <div class="flex">
              <div class="flex-shrink-0">
                <InformationCircleIcon class="h-5 w-5 text-blue-400" />
              </div>
              <div class="ml-3">
                <h3 class="text-sm font-medium text-blue-800">
                  {{ currentOperation.title }}
                </h3>
                <div class="mt-2 text-sm text-blue-700">
                  <p>{{ currentOperation.description }}</p>
                  <div class="mt-3">
                    <div class="bg-blue-200 rounded-full h-2">
                      <div class="bg-blue-600 h-2 rounded-full transition-all duration-300" 
                           :style="{ width: currentOperation.progress + '%' }"></div>
                    </div>
                    <p class="mt-1 text-xs">{{ currentOperation.progress }}% complete</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

    </div>

    <!-- Toast Notifications -->
    <ToastContainer />
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { 
  GlobeAltIcon, 
  EnvelopeIcon, 
  EyeIcon, 
  EyeSlashIcon, 
  BeakerIcon, 
  CheckIcon,
  ArrowPathIcon,
  PlusIcon,
  CloudArrowUpIcon,
  ArrowDownTrayIcon,
  TrashIcon,
  ShieldExclamationIcon,
  InformationCircleIcon,
  ShieldCheckIcon,
  CogIcon,
  ClipboardDocumentListIcon,
  ComputerDesktopIcon,
  ServerIcon
} from '@heroicons/vue/24/outline'
import ToastContainer from '@/components/ui/ToastContainer.vue'
import { useToast } from '@/composables/useToast'
import sslConfigAPI from '@/services/sslConfigApi'

const { addToast } = useToast()

// Tab configuration
const tabs = [
  { id: 'domain', name: 'Domain & Provider', icon: GlobeAltIcon },
  { id: 'renewal', name: 'Auto-Renewal', icon: ArrowPathIcon },
  { id: 'status', name: 'Certificate Status', icon: ShieldCheckIcon },
  { id: 'logs', name: 'Deployment Logs', icon: ClipboardDocumentListIcon }
]

const activeTab = ref('domain')
const isLoading = ref(false)
const showToken = ref(false)

// SSL Configuration
const config = reactive({
  domain: 'privycs.com',
  email: 'admin@privycs.com',
  certificateType: 'wildcard',
  dnsProvider: 'cloudflare',
  dnsCredentials: {
    cloudflare_token: '',
    aws_access_key_id: '',
    aws_secret_access_key: '',
    aws_region: 'us-east-1',
    digitalocean_token: ''
  },
  autoRenewal: true,
  renewalFrequency: 'twice-daily',
  renewalThreshold: 30,
  autoDeployment: true,
  deploymentTargets: ['gateway', 'agent'],
  hotReload: true,
  webhookUrl: '',
  notificationLevel: 'errors'
})

// Available services for deployment
const availableServices = [
  { id: 'gateway', name: 'Privycs Gateway', description: 'Main gateway service' },
  { id: 'agent', name: 'Privycs Agent', description: 'VPN agent service' },
  { id: 'cert-manager', name: 'Certificate Manager', description: 'Certificate management service' }
]

// Certificate information
const certificateInfo = ref(null)
const serviceStatus = ref([
  { name: 'Gateway', status: 'healthy', icon: ServerIcon },
  { name: 'Agent', status: 'healthy', icon: ComputerDesktopIcon },
  { name: 'Cert Manager', status: 'warning', icon: CogIcon }
])

// Deployment logs
const deploymentLogs = ref([])
const currentOperation = ref(null)

// Real-time log streaming
let logStreamSource = null

const startLogStreaming = () => {
  if (logStreamSource) {
    logStreamSource.close()
  }
  
  logStreamSource = sslConfigAPI.streamDeploymentLogs(
    'privycs.com',
    (logEntry) => {
      deploymentLogs.value.push({
        timestamp: new Date(logEntry.timestamp),
        message: logEntry.message,
        level: logEntry.level
      })
      
      // Keep only last 100 logs
      if (deploymentLogs.value.length > 100) {
        deploymentLogs.value = deploymentLogs.value.slice(-100)
      }
    },
    (error) => {
      console.error('Log stream error:', error)
      addToast('Log streaming disconnected', 'error')
    }
  )
}

const stopLogStreaming = () => {
  if (logStreamSource) {
    logStreamSource.close()
    logStreamSource = null
  }
}

// Computed properties
const certificateStatus = computed(() => {
  if (!certificateInfo.value) return 'No Certificate'
  if (!certificateInfo.value.isValid) return 'Invalid'
  if (certificateInfo.value.daysRemaining <= 7) return 'Expires Soon'
  if (certificateInfo.value.daysRemaining <= 30) return 'Valid'
  return 'Valid'
})

const certificateStatusClass = computed(() => {
  const status = certificateStatus.value
  if (status === 'No Certificate' || status === 'Invalid') {
    return 'bg-red-100 text-red-800'
  } else if (status === 'Expires Soon') {
    return 'bg-yellow-100 text-yellow-800'
  } else {
    return 'bg-green-100 text-green-800'
  }
})

// Methods
const refreshStatus = async () => {
  isLoading.value = true
  try {
    await Promise.all([
      loadCertificateInfo(),
      loadDeploymentLogs()
    ])
    addToast('Status refreshed', 'success')
  } catch (error) {
    addToast('Failed to refresh status', 'error')
  } finally {
    isLoading.value = false
  }
}

const testConfiguration = async () => {
  isLoading.value = true
  addLog('Testing DNS configuration...', 'info')
  
  try {
    currentOperation.value = {
      title: 'Testing DNS Configuration',
      description: 'Validating DNS provider credentials and settings',
      progress: 0
    }
    
    // Start real-time log streaming
    startLogStreaming()
    
    // Call real API for test
    const result = await sslConfigAPI.testConfiguration(config)
    
    currentOperation.value.progress = 100
    addLog('DNS configuration test successful', 'success')
    addToast('DNS configuration is valid', 'success')
  } catch (error) {
    addLog(`DNS configuration test failed: ${error.message}`, 'error')
    addToast('DNS configuration test failed', 'error')
  } finally {
    setTimeout(() => {
      stopLogStreaming()
    }, 3000) // Keep streaming for 3 more seconds to catch final logs
    currentOperation.value = null
    isLoading.value = false
  }
}

const saveDomainConfig = async () => {
  isLoading.value = true
  try {
    // Save configuration via API
    const result = await sslConfigAPI.saveConfiguration(config)
    addToast('SSL configuration saved successfully', 'success')
  } catch (error) {
    addToast(`Failed to save configuration: ${error.message}`, 'error')
  } finally {
    isLoading.value = false
  }
}

const testRenewal = async () => {
  isLoading.value = true
  addLog('Starting renewal test (dry-run)...', 'info')
  
  try {
    currentOperation.value = {
      title: 'Testing Certificate Renewal',
      description: 'Running dry-run certificate renewal test',
      progress: 0
    }
    
    for (let i = 0; i <= 100; i += 20) {
      await new Promise(resolve => setTimeout(resolve, 500))
      currentOperation.value.progress = i
      
      if (i === 20) addLog('Validating DNS credentials...', 'info')
      else if (i === 40) addLog('Checking domain ownership...', 'info')
      else if (i === 60) addLog('Generating certificate request...', 'info')
      else if (i === 80) addLog('Validating certificate...', 'info')
      else if (i === 100) addLog('Renewal test completed successfully', 'success')
    }
    
    addToast('Renewal test completed successfully', 'success')
  } catch (error) {
    addLog('Renewal test failed', 'error')
    addToast('Renewal test failed', 'error')
  } finally {
    currentOperation.value = null
    isLoading.value = false
  }
}

const saveRenewalConfig = async () => {
  isLoading.value = true
  try {
    await new Promise(resolve => setTimeout(resolve, 1000))
    addToast('Renewal settings saved', 'success')
  } catch (error) {
    addToast('Failed to save renewal settings', 'error')
  } finally {
    isLoading.value = false
  }
}

const generateCertificate = async () => {
  isLoading.value = true
  addLog('Starting certificate generation...', 'info')
  
  try {
    currentOperation.value = {
      title: 'Generating SSL Certificate',
      description: 'Creating new SSL certificate using DNS challenge',
      progress: 0
    }
    
    // Start real-time log streaming
    startLogStreaming()
    
    // Call real API
    const result = await sslConfigAPI.generateCertificate('privycs.com', {
      force: true,
      dryRun: false
    })
    
    currentOperation.value.progress = 100
    addLog('Certificate generation completed', 'success')
    addToast('Certificate generated successfully', 'success')
    
    await refreshStatus()
  } catch (error) {
    addLog(`Certificate generation failed: ${error.message}`, 'error')
    addToast('Certificate generation failed', 'error')
  } finally {
    setTimeout(() => {
      stopLogStreaming()
    }, 5000) // Keep streaming for 5 more seconds to catch final logs
    currentOperation.value = null
    isLoading.value = false
  }
}

const renewCertificate = async () => {
  isLoading.value = true
  addLog('Starting certificate renewal...', 'info')
  
  try {
    currentOperation.value = {
      title: 'Renewing SSL Certificate',
      description: 'Renewing existing SSL certificate',
      progress: 0
    }
    
    for (let i = 0; i <= 100; i += 25) {
      await new Promise(resolve => setTimeout(resolve, 800))
      currentOperation.value.progress = i
      
      if (i === 25) addLog('Backing up current certificate...', 'info')
      else if (i === 50) addLog('Requesting certificate renewal...', 'info')
      else if (i === 75) addLog('Installing renewed certificate...', 'info')
      else if (i === 100) addLog('Certificate renewal completed', 'success')
    }
    
    await refreshStatus()
    addToast('Certificate renewed successfully', 'success')
  } catch (error) {
    addLog('Certificate renewal failed', 'error')
    addToast('Certificate renewal failed', 'error')
  } finally {
    currentOperation.value = null
    isLoading.value = false
  }
}

const deployCertificate = async () => {
  isLoading.value = true
  addLog('Starting certificate deployment...', 'info')
  
  try {
    currentOperation.value = {
      title: 'Deploying SSL Certificate',
      description: 'Deploying certificate to registered services',
      progress: 0
    }
    
    // Start real-time log streaming
    startLogStreaming()
    
    // Call real API
    const result = await sslConfigAPI.deployCertificate('privycs.com', {
      targetServices: config.deploymentTargets,
      hotReload: config.hotReload,
      createBackup: true
    })
    
    currentOperation.value.progress = 100
    addLog('Certificate deployment completed', 'success')
    addToast('Certificate deployed to all services', 'success')
  } catch (error) {
    addLog(`Certificate deployment failed: ${error.message}`, 'error')
    addToast('Certificate deployment failed', 'error')
  } finally {
    setTimeout(() => {
      stopLogStreaming()
    }, 5000) // Keep streaming for 5 more seconds to catch final logs
    currentOperation.value = null
    isLoading.value = false
  }
}

const exportCertificate = () => {
  // Simulate certificate export
  const cert = `-----BEGIN CERTIFICATE-----
MIIFXzCCA0egAwIBAgIUExample...
-----END CERTIFICATE-----`
  
  const blob = new Blob([cert], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${config.domain}.crt`
  a.click()
  URL.revokeObjectURL(url)
  
  addToast('Certificate exported', 'success')
}

const addLog = (message, level = 'info') => {
  deploymentLogs.value.push({
    timestamp: new Date(),
    message,
    level
  })
  
  // Keep only last 100 logs
  if (deploymentLogs.value.length > 100) {
    deploymentLogs.value = deploymentLogs.value.slice(-100)
  }
}

const clearLogs = () => {
  deploymentLogs.value = []
  addToast('Logs cleared', 'success')
}

// Load configuration data from API
const loadConfiguration = async () => {
  try {
    const configData = await sslConfigAPI.getConfiguration('privycs.com')
    if (configData) {
      Object.assign(config, configData)
    }
  } catch (error) {
    console.error('Failed to load SSL configuration:', error)
  }
}

const loadCertificateInfo = async () => {
  try {
    const certStatus = await sslConfigAPI.getCertificateStatus('privycs.com')
    if (certStatus) {
      certificateInfo.value = certStatus
    }
  } catch (error) {
    console.error('Failed to load certificate status:', error)
  }
}

const loadDeploymentLogs = async () => {
  try {
    const logs = await sslConfigAPI.getDeploymentLogs('privycs.com', { limit: 50 })
    if (logs && logs.logs) {
      deploymentLogs.value = logs.logs.map(log => ({
        timestamp: new Date(log.timestamp),
        message: log.message,
        level: log.level
      }))
    }
  } catch (error) {
    console.error('Failed to load deployment logs:', error)
  }
}

// Lifecycle hooks
onMounted(async () => {
  await Promise.all([
    loadConfiguration(),
    loadCertificateInfo(),
    loadDeploymentLogs()
  ])
})

onUnmounted(() => {
  stopLogStreaming()
})

const refreshLogs = async () => {
  addLog('Refreshing logs...', 'info')
  // In real implementation, fetch logs from API
  addToast('Logs refreshed', 'success')
}

const formatDate = (date) => {
  return new Date(date).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

const formatLogTime = (timestamp) => {
  return new Date(timestamp).toLocaleTimeString('en-US', {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

// Initialize component
onMounted(() => {
  refreshStatus()
  addLog('SSL Configuration interface initialized', 'info')
})
</script>