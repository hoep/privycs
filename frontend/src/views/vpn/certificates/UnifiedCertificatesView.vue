<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn"
              class="p-2 hover:bg-surface-hover rounded-lg transition-colors"
            >
              <ArrowLeftIcon class="h-5 w-5 text-text-secondary" />
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <ShieldCheckIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  VPN Certificates
                </h1>
                <p class="text-sm text-text-secondary">
                  Unified PKI Management for OpenVPN and IPSec
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="openCreateCAModal"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" />
              Create CA
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <!-- Total CAs -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Certificate Authorities</p>
                <p class="mt-3 text-3xl font-bold text-text tabular-nums leading-tight">{{ stats.totalCAs }}</p>
                <div class="mt-2 flex items-center space-x-2 text-xs">
                  <span class="text-orange-500">{{ stats.openVPNCAs }} OpenVPN</span>
                  <span class="text-text-secondary">|</span>
                  <span class="text-blue-500">{{ stats.ipsecCAs }} IPSec</span>
                </div>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <LockClosedIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Certificates Issued -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Certificates Issued</p>
                <p class="mt-3 text-3xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ stats.totalIssued }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <CheckCircleIcon class="h-6 w-6 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <!-- Active Certificates -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active</p>
                <p class="mt-3 text-3xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ stats.totalActive }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ShieldCheckIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Revoked -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Revoked</p>
                <p class="mt-3 text-3xl font-bold text-error-600 dark:text-error-400 tabular-nums leading-tight">{{ stats.totalRevoked }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                  <XCircleIcon class="h-6 w-6 text-error-600 dark:text-error-400" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-error-500"></div>
        </div>
      </div>

      <!-- Tabs -->
      <div class="card overflow-hidden">
        <div class="border-b border-border">
          <nav class="flex -mb-px" aria-label="Tabs">
            <button
              v-for="tab in tabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              :class="[
                activeTab === tab.id
                  ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                  : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                'whitespace-nowrap py-4 px-6 border-b-2 font-medium text-sm transition-colors'
              ]"
            >
              {{ tab.name }}
              <span
                v-if="tab.count > 0"
                :class="[
                  activeTab === tab.id
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-600 dark:text-primary-400'
                    : 'bg-surface-secondary text-text-secondary',
                  'ml-2 py-0.5 px-2 rounded-full text-xs font-medium'
                ]"
              >
                {{ tab.count }}
              </span>
            </button>
          </nav>
        </div>

        <!-- Filter Bar -->
        <div class="px-6 py-4 bg-surface-secondary border-b border-border flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <!-- Protocol Filter -->
            <div class="flex items-center space-x-2">
              <span class="text-sm text-text-secondary">Protocol:</span>
              <div class="flex rounded-lg border border-border overflow-hidden">
                <button
                  v-for="filter in protocolFilters"
                  :key="filter.value"
                  @click="selectedProtocol = filter.value"
                  :class="[
                    selectedProtocol === filter.value
                      ? 'bg-primary-600 text-white'
                      : 'bg-surface text-text-secondary hover:bg-surface-hover',
                    'px-3 py-1.5 text-sm font-medium transition-colors'
                  ]"
                >
                  {{ filter.label }}
                </button>
              </div>
            </div>
          </div>

          <!-- Search -->
          <div class="relative">
            <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-text-secondary" />
            <input
              v-model="searchQuery"
              type="text"
              placeholder="Search..."
              class="input pl-9 py-1.5 text-sm w-64"
            />
          </div>
        </div>

        <!-- Tab Content -->
        <div class="p-6">
          <!-- Loading State -->
          <div v-if="loading" class="flex items-center justify-center py-12">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="ml-4 text-sm text-text-secondary">Loading certificates...</p>
          </div>

          <!-- Certificate Authorities Tab -->
          <div v-else-if="activeTab === 'cas'">
            <div v-if="filteredCAs.length === 0" class="text-center py-12">
              <LockClosedIcon class="mx-auto h-12 w-12 text-text-secondary" />
              <h3 class="mt-2 text-sm font-medium text-text">No Certificate Authorities</h3>
              <p class="mt-1 text-sm text-text-secondary">Get started by creating a new CA.</p>
              <div class="mt-6">
                <button
                  @click="openCreateCAModal"
                  class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
                >
                  <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
                  Create CA
                </button>
              </div>
            </div>

            <div v-else class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead>
                  <tr>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Protocol</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">CA Name</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Common Name</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Agent</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Key</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Certificates</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Expires</th>
                    <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-border">
                  <tr v-for="ca in filteredCAs" :key="`${ca.protocol}-${ca.id}`" class="hover:bg-surface-hover">
                    <td class="w-12 px-3 py-4 whitespace-nowrap text-center">
                      <!-- WireGuard Icon (red) - not used for CAs currently -->
                      <!-- OpenVPN Icon (orange: #EA7E20) -->
                      <svg v-if="ca.protocol === 'openvpn'" class="h-5 w-5 mx-auto" viewBox="0 0 24 24" fill="#EA7E20">
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                      <!-- IPSec/strongSwan Icon (blue: info color) -->
                      <StrongSwanIcon v-else class="h-5 w-5 mx-auto text-info-500" />
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap">
                      <button
                        @click="openCADetail(ca)"
                        class="text-sm font-medium text-primary-600 dark:text-primary-400 hover:underline"
                      >
                        {{ ca.name }}
                      </button>
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-sm text-text">
                      {{ ca.common_name || ca.commonName || '-' }}
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-sm text-text-secondary">
                      {{ ca.agent_id }}
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-sm text-text-secondary">
                      {{ ca.key_type?.toUpperCase() || 'RSA' }} {{ ca.key_size || 4096 }}
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-sm text-text">
                      {{ ca.certificate_count || ca.certificates_issued || 0 }}
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-sm">
                      <span :class="getExpiryClass(ca.expires_at || ca.not_after)">
                        {{ formatExpiry(ca.expires_at || ca.not_after) }}
                      </span>
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-right">
                      <div class="flex items-center justify-end space-x-2">
                        <button
                          @click="openCADetail(ca)"
                          class="p-1.5 text-text-secondary hover:text-primary-600 dark:hover:text-primary-400 hover:bg-surface-hover rounded-md transition-colors"
                          title="View Details"
                        >
                          <EyeIcon class="h-5 w-5" />
                        </button>
                        <button
                          @click="openIssueCertModal(ca)"
                          class="p-1.5 text-text-secondary hover:text-success-600 dark:hover:text-success-400 hover:bg-surface-hover rounded-md transition-colors"
                          title="Issue Certificate"
                        >
                          <DocumentPlusIcon class="h-5 w-5" />
                        </button>
                        <button
                          @click="confirmDeleteCA(ca)"
                          class="p-1.5 text-text-secondary hover:text-error-600 dark:hover:text-error-400 hover:bg-surface-hover rounded-md transition-colors"
                          title="Delete CA"
                        >
                          <TrashIcon class="h-5 w-5" />
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Certificates Tab -->
          <div v-else-if="activeTab === 'certificates'">
            <div v-if="filteredCertificates.length === 0" class="text-center py-12">
              <DocumentIcon class="mx-auto h-12 w-12 text-text-secondary" />
              <h3 class="mt-2 text-sm font-medium text-text">No Certificates</h3>
              <p class="mt-1 text-sm text-text-secondary">Issue certificates from a Certificate Authority.</p>
            </div>

            <div v-else class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead>
                  <tr>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Protocol</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Common Name</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Type</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">CA</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Serial</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
                    <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Expires</th>
                    <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-border">
                  <tr v-for="cert in filteredCertificates" :key="`${cert.protocol}-${cert.id}`" class="hover:bg-surface-hover">
                    <td class="w-12 px-3 py-4 whitespace-nowrap text-center">
                      <!-- OpenVPN Icon (orange: #EA7E20) -->
                      <svg v-if="cert.protocol === 'openvpn'" class="h-5 w-5 mx-auto" viewBox="0 0 24 24" fill="#EA7E20">
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                      <!-- IPSec/strongSwan Icon (blue: info color) -->
                      <StrongSwanIcon v-else class="h-5 w-5 mx-auto text-info-500" />
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-sm font-medium text-text">
                      {{ cert.common_name }}
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-sm text-text-secondary capitalize">
                      {{ cert.certificate_type || cert.type || 'client' }}
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-sm text-text-secondary">
                      {{ cert.ca_name || '-' }}
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-sm text-text-secondary font-mono">
                      {{ cert.serial_number?.slice(0, 12) || '-' }}...
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap">
                      <span
                        :class="[
                          cert.revoked_at
                            ? 'bg-error-100 dark:bg-error-900/30 text-error-700 dark:text-error-300'
                            : 'bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-300',
                          'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium'
                        ]"
                      >
                        {{ cert.revoked_at ? 'Revoked' : 'Active' }}
                      </span>
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-sm">
                      <span :class="getExpiryClass(cert.expires_at)">
                        {{ formatExpiry(cert.expires_at) }}
                      </span>
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-right">
                      <div class="flex items-center justify-end space-x-2">
                        <button
                          v-if="!cert.revoked_at"
                          @click="confirmRevokeCert(cert)"
                          class="p-1.5 text-text-secondary hover:text-error-600 dark:hover:text-error-400 hover:bg-surface-hover rounded-md transition-colors"
                          title="Revoke Certificate"
                        >
                          <NoSymbolIcon class="h-5 w-5" />
                        </button>
                        <button
                          @click="downloadCert(cert)"
                          class="p-1.5 text-text-secondary hover:text-primary-600 dark:hover:text-primary-400 hover:bg-surface-hover rounded-md transition-colors"
                          title="Download"
                        >
                          <ArrowDownTrayIcon class="h-5 w-5" />
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Create CA Modal -->
    <TransitionRoot as="template" :show="showCreateCAModal">
      <Dialog class="relative z-50" @close="closeCreateCAModal">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black/50 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl border border-border">
                <div class="px-6 py-4 border-b border-border">
                  <DialogTitle as="h3" class="text-lg font-semibold text-text">
                    Create Certificate Authority
                  </DialogTitle>
                  <p class="mt-1 text-sm text-text-secondary">Create a new CA for OpenVPN or IPSec certificates</p>
                </div>

                <form @submit.prevent="submitCreateCA" class="p-6 space-y-6 max-h-[70vh] overflow-y-auto">
                  <!-- Protocol Selection -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Protocol <span class="text-error-500">*</span>
                    </label>
                    <div class="grid grid-cols-2 gap-4">
                      <button
                        type="button"
                        @click="caForm.protocol = 'openvpn'"
                        :class="[
                          caForm.protocol === 'openvpn'
                            ? 'border-orange-500 bg-orange-50 dark:bg-orange-900/20'
                            : 'border-border hover:border-orange-300',
                          'relative flex items-center justify-center p-4 rounded-lg border-2 transition-colors'
                        ]"
                      >
                        <div class="text-center">
                          <div class="w-10 h-10 mx-auto mb-2 bg-orange-100 dark:bg-orange-900/30 rounded-lg flex items-center justify-center">
                            <KeyIcon class="h-6 w-6 text-orange-600 dark:text-orange-400" />
                          </div>
                          <span class="text-sm font-medium text-text">OpenVPN</span>
                        </div>
                      </button>
                      <button
                        type="button"
                        @click="caForm.protocol = 'ipsec'"
                        :class="[
                          caForm.protocol === 'ipsec'
                            ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/20'
                            : 'border-border hover:border-blue-300',
                          'relative flex items-center justify-center p-4 rounded-lg border-2 transition-colors'
                        ]"
                      >
                        <div class="text-center">
                          <div class="w-10 h-10 mx-auto mb-2 bg-blue-100 dark:bg-blue-900/30 rounded-lg flex items-center justify-center">
                            <ShieldCheckIcon class="h-6 w-6 text-blue-600 dark:text-blue-400" />
                          </div>
                          <span class="text-sm font-medium text-text">IPSec/IKEv2</span>
                        </div>
                      </button>
                    </div>
                  </div>

                  <!-- Agent Selection -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Agent <span class="text-error-500">*</span>
                    </label>
                    <select v-model="caForm.agent_id" class="input" required>
                      <option value="">Select agent...</option>
                      <option v-for="agent in availableAgents" :key="agent" :value="agent">
                        {{ agent }}
                      </option>
                    </select>
                  </div>

                  <!-- CA Name -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      CA Name <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="caForm.name"
                      type="text"
                      required
                      :placeholder="caForm.protocol === 'openvpn' ? 'Privycs OpenVPN CA' : 'Privycs IPSec CA'"
                      class="input"
                    />
                  </div>

                  <!-- Common Name -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Common Name <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="caForm.common_name"
                      type="text"
                      required
                      placeholder="ca.vpn.example.com"
                      class="input"
                    />
                  </div>

                  <!-- Organization Details -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Organization</label>
                      <input
                        v-model="caForm.organization"
                        type="text"
                        placeholder="Your Company"
                        class="input"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Country</label>
                      <input
                        v-model="caForm.country"
                        type="text"
                        maxlength="2"
                        placeholder="US"
                        class="input"
                      />
                      <p class="mt-1 text-xs text-text-secondary">2-letter code</p>
                    </div>
                  </div>

                  <!-- Key Settings -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Key Type</label>
                      <select v-model="caForm.key_type" class="input">
                        <option value="rsa">RSA</option>
                        <option value="ecdsa">ECDSA</option>
                      </select>
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Key Size</label>
                      <select v-model="caForm.key_size" class="input">
                        <option v-if="caForm.key_type === 'rsa'" :value="2048">2048 bit</option>
                        <option v-if="caForm.key_type === 'rsa'" :value="3072">3072 bit</option>
                        <option v-if="caForm.key_type === 'rsa'" :value="4096">4096 bit</option>
                        <option v-if="caForm.key_type === 'ecdsa'" :value="256">P-256</option>
                        <option v-if="caForm.key_type === 'ecdsa'" :value="384">P-384</option>
                        <option v-if="caForm.key_type === 'ecdsa'" :value="521">P-521</option>
                      </select>
                    </div>
                  </div>

                  <!-- Validity -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">Validity (days)</label>
                    <input
                      v-model.number="caForm.validity_days"
                      type="number"
                      min="1"
                      max="7300"
                      class="input"
                    />
                    <p class="mt-1 text-xs text-text-secondary">Default: 3650 days (10 years)</p>
                  </div>
                </form>

                <div class="flex justify-end px-6 py-4 border-t border-border space-x-3">
                  <button type="button" @click="closeCreateCAModal" class="btn btn-secondary">
                    Cancel
                  </button>
                  <button
                    @click="submitCreateCA"
                    :disabled="creatingCA || !caForm.protocol || !caForm.agent_id || !caForm.name || !caForm.common_name"
                    class="btn btn-primary disabled:opacity-50"
                  >
                    {{ creatingCA ? 'Creating...' : 'Create CA' }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Issue Certificate Modal -->
    <TransitionRoot as="template" :show="showIssueCertModal">
      <Dialog class="relative z-50" @close="closeIssueCertModal">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black/50 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg border border-border">
                <div class="px-6 py-4 border-b border-border">
                  <DialogTitle as="h3" class="text-lg font-semibold text-text">
                    Issue Certificate
                  </DialogTitle>
                  <p class="mt-1 text-sm text-text-secondary">
                    Issue a new certificate from {{ selectedCAForCert?.name }}
                  </p>
                </div>

                <form @submit.prevent="submitIssueCert" class="p-6 space-y-6">
                  <!-- Common Name -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Common Name <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="certForm.common_name"
                      type="text"
                      required
                      placeholder="user@example.com or server.vpn.local"
                      class="input"
                    />
                  </div>

                  <!-- Certificate Type -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Certificate Type <span class="text-error-500">*</span>
                    </label>
                    <div class="grid grid-cols-2 gap-4">
                      <button
                        type="button"
                        @click="certForm.certificate_type = 'client'"
                        :class="[
                          certForm.certificate_type === 'client'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-border hover:border-primary-300',
                          'relative flex items-center justify-center p-3 rounded-lg border-2 transition-colors'
                        ]"
                      >
                        <span class="text-sm font-medium text-text">Client</span>
                      </button>
                      <button
                        type="button"
                        @click="certForm.certificate_type = 'server'"
                        :class="[
                          certForm.certificate_type === 'server'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-border hover:border-primary-300',
                          'relative flex items-center justify-center p-3 rounded-lg border-2 transition-colors'
                        ]"
                      >
                        <span class="text-sm font-medium text-text">Server</span>
                      </button>
                    </div>
                  </div>

                  <!-- Validity -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">Validity (days)</label>
                    <input
                      v-model.number="certForm.validity_days"
                      type="number"
                      min="1"
                      max="3650"
                      class="input"
                    />
                    <p class="mt-1 text-xs text-text-secondary">Default: 365 days (1 year)</p>
                  </div>
                </form>

                <div class="flex justify-end px-6 py-4 border-t border-border space-x-3">
                  <button type="button" @click="closeIssueCertModal" class="btn btn-secondary">
                    Cancel
                  </button>
                  <button
                    @click="submitIssueCert"
                    :disabled="issuingCert || !certForm.common_name"
                    class="btn btn-primary disabled:opacity-50"
                  >
                    {{ issuingCert ? 'Issuing...' : 'Issue Certificate' }}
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

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import {
  ArrowLeftIcon,
  PlusIcon,
  LockClosedIcon,
  CheckCircleIcon,
  XCircleIcon,
  EyeIcon,
  TrashIcon,
  DocumentPlusIcon,
  DocumentIcon,
  NoSymbolIcon,
  ArrowDownTrayIcon,
  MagnifyingGlassIcon,
  ShieldCheckIcon,
  KeyIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'

// OpenVPN API
import { getOpenVPNCAs, createOpenVPNCA } from '@/services/openvpnApi'

// IPSec API
import { getIPSecCAs, createIPSecCA, getIPSecCertificates, issueIPSecCertificate } from '@/services/ipsecApi'

const { showToast } = useToast()

// State
const loading = ref(true)
const activeTab = ref('cas')
const selectedProtocol = ref('all')
const searchQuery = ref('')

// Data
const openVPNCAs = ref([])
const ipsecCAs = ref([])
const ipsecCertificates = ref([])
const availableAgents = ref([])

// Modals
const showCreateCAModal = ref(false)
const showIssueCertModal = ref(false)
const selectedCAForCert = ref(null)
const creatingCA = ref(false)
const issuingCert = ref(false)

// Forms
const caForm = ref({
  protocol: 'openvpn',
  agent_id: '',
  name: '',
  common_name: '',
  organization: '',
  country: '',
  key_type: 'rsa',
  key_size: 4096,
  validity_days: 3650
})

const certForm = ref({
  common_name: '',
  certificate_type: 'client',
  validity_days: 365
})

// Tabs
const tabs = computed(() => [
  { id: 'cas', name: 'Certificate Authorities', count: allCAs.value.length },
  { id: 'certificates', name: 'Certificates', count: allCertificates.value.length }
])

// Protocol filters
const protocolFilters = [
  { value: 'all', label: 'All' },
  { value: 'openvpn', label: 'OpenVPN' },
  { value: 'ipsec', label: 'IPSec' }
]

// Combined CAs
const allCAs = computed(() => {
  const openvpn = openVPNCAs.value.map(ca => ({ ...ca, protocol: 'openvpn' }))
  const ipsec = ipsecCAs.value.map(ca => ({ ...ca, protocol: 'ipsec' }))
  return [...openvpn, ...ipsec]
})

// Filtered CAs
const filteredCAs = computed(() => {
  let cas = allCAs.value

  // Protocol filter
  if (selectedProtocol.value !== 'all') {
    cas = cas.filter(ca => ca.protocol === selectedProtocol.value)
  }

  // Search filter
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    cas = cas.filter(ca =>
      ca.name?.toLowerCase().includes(query) ||
      ca.common_name?.toLowerCase().includes(query) ||
      ca.agent_id?.toLowerCase().includes(query)
    )
  }

  return cas
})

// All Certificates
const allCertificates = computed(() => {
  // IPSec certificates (OpenVPN doesn't have separate certificate listing yet)
  return ipsecCertificates.value.map(cert => ({ ...cert, protocol: 'ipsec' }))
})

// Filtered Certificates
const filteredCertificates = computed(() => {
  let certs = allCertificates.value

  // Protocol filter
  if (selectedProtocol.value !== 'all') {
    certs = certs.filter(cert => cert.protocol === selectedProtocol.value)
  }

  // Search filter
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    certs = certs.filter(cert =>
      cert.common_name?.toLowerCase().includes(query) ||
      cert.ca_name?.toLowerCase().includes(query)
    )
  }

  return certs
})

// Stats
const stats = computed(() => ({
  totalCAs: allCAs.value.length,
  openVPNCAs: openVPNCAs.value.length,
  ipsecCAs: ipsecCAs.value.length,
  totalIssued: allCAs.value.reduce((sum, ca) =>
    sum + (ca.certificate_count || ca.certificates_issued || 0), 0),
  totalActive: allCertificates.value.filter(c => !c.revoked_at).length,
  totalRevoked: allCertificates.value.filter(c => c.revoked_at).length
}))

// Helpers
const formatExpiry = (date) => {
  if (!date) return '-'
  const d = new Date(date)
  const now = new Date()
  const daysUntil = Math.ceil((d - now) / (1000 * 60 * 60 * 24))

  if (daysUntil < 0) return 'Expired'
  if (daysUntil < 30) return `${daysUntil} days`
  if (daysUntil < 365) return `${Math.floor(daysUntil / 30)} months`
  return `${Math.floor(daysUntil / 365)} years`
}

const getExpiryClass = (date) => {
  if (!date) return 'text-text-secondary'
  const d = new Date(date)
  const now = new Date()
  const daysUntil = Math.ceil((d - now) / (1000 * 60 * 60 * 24))

  if (daysUntil < 0) return 'text-error-600 dark:text-error-400'
  if (daysUntil < 30) return 'text-warning-600 dark:text-warning-400'
  return 'text-text-secondary'
}

// Load Data
const loadData = async () => {
  loading.value = true
  try {
    await Promise.all([
      loadOpenVPNCAs(),
      loadIPSecCAs(),
      loadIPSecCertificates(),
      loadAgents()
    ])
  } finally {
    loading.value = false
  }
}

const loadOpenVPNCAs = async () => {
  try {
    const response = await getOpenVPNCAs()
    openVPNCAs.value = response.cas || response || []
  } catch (error) {
    console.error('Failed to load OpenVPN CAs:', error)
  }
}

const loadIPSecCAs = async () => {
  try {
    const response = await getIPSecCAs()
    ipsecCAs.value = response.cas || response || []
  } catch (error) {
    console.error('Failed to load IPSec CAs:', error)
  }
}

const loadIPSecCertificates = async () => {
  try {
    // Load certificates for each IPSec CA
    const allCerts = []
    for (const ca of ipsecCAs.value) {
      try {
        const response = await getIPSecCertificates(ca.id)
        const certs = response.certificates || response || []
        certs.forEach(cert => {
          cert.ca_name = ca.name
        })
        allCerts.push(...certs)
      } catch (err) {
        console.warn(`Failed to load certificates for CA ${ca.id}:`, err)
      }
    }
    ipsecCertificates.value = allCerts
  } catch (error) {
    console.error('Failed to load IPSec certificates:', error)
  }
}

const loadAgents = async () => {
  try {
    const response = await apiRequest('/api/v1/agents')
    const agents = response.agents || response || []
    availableAgents.value = agents.map(a => a.id || a.agent_id).filter(Boolean)

    if (availableAgents.value.length === 0) {
      availableAgents.value = ['agent-privycs-dev']
    }
  } catch (error) {
    console.error('Failed to load agents:', error)
    availableAgents.value = ['agent-privycs-dev']
  }
}

// Modal handlers
const openCreateCAModal = () => {
  showCreateCAModal.value = true
}

const closeCreateCAModal = () => {
  showCreateCAModal.value = false
  caForm.value = {
    protocol: 'openvpn',
    agent_id: '',
    name: '',
    common_name: '',
    organization: '',
    country: '',
    key_type: 'rsa',
    key_size: 4096,
    validity_days: 3650
  }
}

const submitCreateCA = async () => {
  creatingCA.value = true
  try {
    const data = {
      agent_id: caForm.value.agent_id,
      name: caForm.value.name,
      common_name: caForm.value.common_name,
      organization: caForm.value.organization || undefined,
      country: caForm.value.country || undefined,
      key_type: caForm.value.key_type,
      key_size: caForm.value.key_size,
      validity_days: caForm.value.validity_days
    }

    if (caForm.value.protocol === 'openvpn') {
      await createOpenVPNCA(data)
    } else {
      await createIPSecCA(data)
    }

    showToast(`CA "${data.name}" created successfully`, 'success')
    closeCreateCAModal()
    await loadData()
  } catch (error) {
    console.error('Failed to create CA:', error)
    showToast(error.message || 'Failed to create CA', 'error')
  } finally {
    creatingCA.value = false
  }
}

const openIssueCertModal = (ca) => {
  selectedCAForCert.value = ca
  showIssueCertModal.value = true
}

const closeIssueCertModal = () => {
  showIssueCertModal.value = false
  selectedCAForCert.value = null
  certForm.value = {
    common_name: '',
    certificate_type: 'client',
    validity_days: 365
  }
}

const submitIssueCert = async () => {
  if (!selectedCAForCert.value) return

  issuingCert.value = true
  try {
    const data = {
      common_name: certForm.value.common_name,
      certificate_type: certForm.value.certificate_type,
      validity_days: certForm.value.validity_days
    }

    if (selectedCAForCert.value.protocol === 'ipsec') {
      await issueIPSecCertificate(selectedCAForCert.value.id, data)
    } else {
      // OpenVPN certificate issuance would go here
      showToast('OpenVPN certificate issuance not yet implemented', 'warning')
      closeIssueCertModal()
      return
    }

    showToast(`Certificate for "${data.common_name}" issued successfully`, 'success')
    closeIssueCertModal()
    await loadData()
  } catch (error) {
    console.error('Failed to issue certificate:', error)
    showToast(error.message || 'Failed to issue certificate', 'error')
  } finally {
    issuingCert.value = false
  }
}

const openCADetail = (ca) => {
  if (ca.protocol === 'openvpn') {
    // Navigate to OpenVPN CA detail
    window.location.href = `/vpn/openvpn/pki/cas/${ca.id}`
  } else {
    // For IPSec, show inline details or navigate
    showToast('IPSec CA detail view coming soon', 'info')
  }
}

const confirmDeleteCA = (ca) => {
  showToast('Delete CA functionality coming soon', 'info')
}

const confirmRevokeCert = (cert) => {
  showToast('Revoke certificate functionality coming soon', 'info')
}

const downloadCert = (cert) => {
  showToast('Download certificate functionality coming soon', 'info')
}

// Watch for key type changes to adjust key size
watch(() => caForm.value.key_type, (newType) => {
  if (newType === 'rsa') {
    caForm.value.key_size = 4096
  } else {
    caForm.value.key_size = 384
  }
})

onMounted(() => {
  loadData()
})
</script>
