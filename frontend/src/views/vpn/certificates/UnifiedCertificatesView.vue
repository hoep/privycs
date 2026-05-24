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
                  <span class="text-proto-openvpn-500">{{ stats.openVPNCAs }} OpenVPN</span>
                  <span class="text-text-secondary">|</span>
                  <span class="text-info-500">{{ stats.ipsecCAs }} IPSec</span>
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

      <!-- Toolbar: Tab Toggle + Search + Filter Dropdowns -->
      <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div class="flex items-center space-x-2 flex-wrap gap-2">
          <!-- Tab Toggle (like view toggle in /vpn/interfaces) -->
          <nav class="flex space-x-1" aria-label="Tab toggle">
            <AppTooltip text="Certificate Authorities">
            <button
              @click="activeTab = 'cas'"
              :class="[
                activeTab === 'cas'
                  ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                  : 'text-text-secondary hover:text-text',
                'inline-flex items-center gap-x-1.5 rounded-md px-3 py-2 text-sm font-medium'
              ]"
             
            >
              <LockClosedIcon class="h-5 w-5" />
              <span>CAs</span>
              <span
                v-if="allCAs.length > 0"
                :class="[
                  activeTab === 'cas'
                    ? 'bg-primary-200 dark:bg-primary-800/50 text-primary-700 dark:text-primary-300'
                    : 'bg-surface-secondary text-text-secondary',
                  'py-0.5 px-1.5 rounded-full text-xs font-medium'
                ]"
              >{{ allCAs.length }}</span>
            </button>
            </AppTooltip>
            <AppTooltip text="Certificates">
            <button
              @click="activeTab = 'certificates'"
              :class="[
                activeTab === 'certificates'
                  ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                  : 'text-text-secondary hover:text-text',
                'inline-flex items-center gap-x-1.5 rounded-md px-3 py-2 text-sm font-medium'
              ]"
             
            >
              <DocumentIcon class="h-5 w-5" />
              <span>Certificates</span>
              <span
                v-if="allCertificates.length > 0"
                :class="[
                  activeTab === 'certificates'
                    ? 'bg-primary-200 dark:bg-primary-800/50 text-primary-700 dark:text-primary-300'
                    : 'bg-surface-secondary text-text-secondary',
                  'py-0.5 px-1.5 rounded-full text-xs font-medium'
                ]"
              >{{ allCertificates.length }}</span>
            </button>
            </AppTooltip>
          </nav>

          <!-- Search -->
          <div class="relative">
            <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-text-tertiary" />
            <input
              type="text"
              v-model="searchQuery"
              placeholder="Search certificates..."
              class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-background"
            />
          </div>

          <!-- Protocol Filter Dropdown -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ protocolLabel }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="selectedProtocol = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Protocols
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="selectedProtocol = 'openvpn'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <svg class="mr-3 h-5 w-5" viewBox="0 0 24 24" fill="#EA7E20">
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                      OpenVPN
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="selectedProtocol = 'ipsec'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <StrongSwanIcon :class="[active ? 'text-text' : 'text-info-500', 'mr-3 h-5 w-5']" />
                      IPSec
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading certificates...</p>
          </div>
        </div>
      </div>

      <!-- Certificate Authorities Tab -->
      <div v-else-if="activeTab === 'cas'" class="mt-8 pb-12">
        <div v-if="filteredCAs.length === 0">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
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
          </div>
        </div>

        <div v-else class="bg-surface rounded-xl shadow-sm border border-border overflow-hidden">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">Certificate Authorities</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ filteredCAs.length }} CA(s) total</p>
              </div>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th scope="col" class="w-12 px-3 py-3 text-center text-xs font-medium text-text-secondary uppercase tracking-wider">Protocol</th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortCABy('name')" class="group inline-flex items-center">
                      CA Name
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="caSortColumn === 'name' && caSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="caSortColumn === 'name' && caSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortCABy('common_name')" class="group inline-flex items-center">
                      Common Name
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="caSortColumn === 'common_name' && caSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="caSortColumn === 'common_name' && caSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortCABy('agent_id')" class="group inline-flex items-center">
                      Agent
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="caSortColumn === 'agent_id' && caSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="caSortColumn === 'agent_id' && caSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Key</th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortCABy('certificate_count')" class="group inline-flex items-center">
                      Certificates
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="caSortColumn === 'certificate_count' && caSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="caSortColumn === 'certificate_count' && caSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortCABy('expires_at')" class="group inline-flex items-center">
                      Expires
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="caSortColumn === 'expires_at' && caSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="caSortColumn === 'expires_at' && caSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="ca in paginatedCAs" :key="`${ca.protocol}-${ca.id}`" class="hover:bg-surface-hover transition-colors">
                  <td class="w-12 px-3 py-4 whitespace-nowrap text-center">
                    <svg v-if="ca.protocol === 'openvpn'" class="h-5 w-5 mx-auto" viewBox="0 0 24 24" fill="#EA7E20">
                      <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                    </svg>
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
                      <AppTooltip text="View Details">
                      <button
                        @click="openCADetail(ca)"
                        class="p-1.5 text-text-secondary hover:text-primary-600 dark:hover:text-primary-400 hover:bg-surface-hover rounded-md transition-colors"
                       
                      >
                        <EyeIcon class="h-5 w-5" />
                      </button>
                      </AppTooltip>
                      <AppTooltip text="Issue Certificate">
                      <button
                        @click="openIssueCertModal(ca)"
                        class="p-1.5 text-text-secondary hover:text-success-600 dark:hover:text-success-400 hover:bg-surface-hover rounded-md transition-colors"
                       
                      >
                        <DocumentPlusIcon class="h-5 w-5" />
                      </button>
                      </AppTooltip>
                      <AppTooltip text="Delete CA">
                      <button
                        @click="confirmDeleteCA(ca)"
                        class="p-1.5 text-text-secondary hover:text-error-600 dark:hover:text-error-400 hover:bg-surface-hover rounded-md transition-colors"
                       
                      >
                        <TrashIcon class="h-5 w-5" />
                      </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <!-- CA Footer -->
          <div class="px-6 py-4 border-t border-border flex items-center justify-between">
            <p class="text-sm text-text-secondary">
              Showing {{ filteredCAs.length > 0 ? (caPage - 1) * pageSize + 1 : 0 }} to {{ Math.min(caPage * pageSize, filteredCAs.length) }} of {{ filteredCAs.length }} CA(s)
            </p>
            <div v-if="caTotalPages > 1" class="flex items-center space-x-2">
              <button
                @click="caPage = Math.max(1, caPage - 1)"
                :disabled="caPage <= 1"
                class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Previous
              </button>
              <span class="text-sm text-text-secondary">Page {{ caPage }} of {{ caTotalPages }}</span>
              <button
                @click="caPage = Math.min(caTotalPages, caPage + 1)"
                :disabled="caPage >= caTotalPages"
                class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Next
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Certificates Tab -->
      <div v-else-if="activeTab === 'certificates'" class="mt-8 pb-12">
        <div v-if="filteredCertificates.length === 0">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <DocumentIcon class="mx-auto h-12 w-12 text-text-secondary" />
              <h3 class="mt-2 text-sm font-medium text-text">No Certificates</h3>
              <p class="mt-1 text-sm text-text-secondary">Issue certificates from a Certificate Authority.</p>
            </div>
          </div>
        </div>

        <div v-else class="bg-surface rounded-xl shadow-sm border border-border overflow-hidden">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">Certificates</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ filteredCertificates.length }} certificate(s) total</p>
              </div>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th scope="col" class="w-12 px-3 py-3 text-center text-xs font-medium text-text-secondary uppercase tracking-wider">Protocol</th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortCertBy('common_name')" class="group inline-flex items-center">
                      Common Name
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="certSortColumn === 'common_name' && certSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="certSortColumn === 'common_name' && certSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortCertBy('certificate_type')" class="group inline-flex items-center">
                      Type
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="certSortColumn === 'certificate_type' && certSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="certSortColumn === 'certificate_type' && certSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortCertBy('ca_name')" class="group inline-flex items-center">
                      CA
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="certSortColumn === 'ca_name' && certSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="certSortColumn === 'ca_name' && certSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Serial</th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortCertBy('status')" class="group inline-flex items-center">
                      Status
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="certSortColumn === 'status' && certSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="certSortColumn === 'status' && certSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortCertBy('expires_at')" class="group inline-flex items-center">
                      Expires
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="certSortColumn === 'expires_at' && certSortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="certSortColumn === 'expires_at' && certSortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="cert in paginatedCertificates" :key="`${cert.protocol}-${cert.id}`" class="hover:bg-surface-hover transition-colors">
                  <td class="w-12 px-3 py-4 whitespace-nowrap text-center">
                    <svg v-if="cert.protocol === 'openvpn'" class="h-5 w-5 mx-auto" viewBox="0 0 24 24" fill="#EA7E20">
                      <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                    </svg>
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
                    <template v-if="cert.serial_number">{{ cert.serial_number.slice(0, 12) }}...</template>
                    <span v-else class="text-text-tertiary">-</span>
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
                        v-if="!cert.revoked_at && cert.protocol === 'ipsec'"
                        @click="confirmRegenerateCert(cert)"
                        class="p-1.5 text-text-secondary hover:text-warning-600 dark:hover:text-warning-400 hover:bg-surface-hover rounded-md transition-colors"
                        title="Regenerate Certificate (revokes old, issues new with current extensions)"
                      >
                        <ArrowPathIcon class="h-5 w-5" />
                      </button>
                      <button
                        v-if="!cert.revoked_at"
                        @click="confirmRevokeCert(cert)"
                        class="p-1.5 text-text-secondary hover:text-error-600 dark:hover:text-error-400 hover:bg-surface-hover rounded-md transition-colors"
                        title="Revoke Certificate"
                      >
                        <NoSymbolIcon class="h-5 w-5" />
                      </button>
                      <button
                        v-if="cert.protocol === 'ipsec'"
                        @click="downloadCert(cert)"
                        class="p-1.5 text-text-secondary hover:text-primary-600 dark:hover:text-primary-400 hover:bg-surface-hover rounded-md transition-colors"
                        title="Download PEM Bundle"
                      >
                        <ArrowDownTrayIcon class="h-5 w-5" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <!-- Certificates Pagination -->
          <div v-if="certTotalPages > 1" class="px-6 py-4 border-t border-border flex items-center justify-between">
            <p class="text-sm text-text-secondary">
              Showing {{ (certPage - 1) * pageSize + 1 }} to {{ Math.min(certPage * pageSize, filteredCertificates.length) }} of {{ filteredCertificates.length }}
            </p>
            <div class="flex items-center space-x-2">
              <button
                @click="certPage = Math.max(1, certPage - 1)"
                :disabled="certPage <= 1"
                class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Previous
              </button>
              <span class="text-sm text-text-secondary">Page {{ certPage }} of {{ certTotalPages }}</span>
              <button
                @click="certPage = Math.min(certTotalPages, certPage + 1)"
                :disabled="certPage >= certTotalPages"
                class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Next
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- ================================================================== -->
    <!-- CREATE CA MODAL (Headless UI)                                      -->
    <!-- ================================================================== -->
    <TransitionRoot as="template" :show="showCreateCAModal">
      <Dialog as="div" class="relative z-50" @close="closeCreateCAModal">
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

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface shadow-xl transition-all w-full max-w-2xl flex flex-col border border-border">
                <!-- Header -->
                <div class="px-6 py-4 border-b border-border flex items-center justify-between flex-shrink-0">
                  <div class="flex items-center space-x-3">
                    <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                      <LockClosedIcon class="w-6 h-6 text-white" />
                    </div>
                    <div>
                      <DialogTitle as="h3" class="text-lg font-semibold text-text">
                        Create Certificate Authority
                      </DialogTitle>
                      <p class="text-sm text-text-secondary">Create a new CA for OpenVPN or IPSec</p>
                    </div>
                  </div>
                  <button
                    type="button"
                    class="rounded-md text-text-tertiary hover:text-text-secondary transition-colors"
                    @click="closeCreateCAModal"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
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
                            ? 'border-proto-openvpn-500 bg-proto-openvpn-50 dark:bg-proto-openvpn-900/20'
                            : 'border-border hover:border-proto-openvpn-300 dark:hover:border-proto-openvpn-700',
                          'relative flex items-center justify-center p-4 rounded-lg border-2 transition-colors'
                        ]"
                      >
                        <div class="text-center">
                          <div class="w-10 h-10 mx-auto mb-2 bg-proto-openvpn-100 dark:bg-proto-openvpn-900/30 rounded-lg flex items-center justify-center">
                            <KeyIcon class="h-6 w-6 text-proto-openvpn-600 dark:text-proto-openvpn-400" />
                          </div>
                          <span class="text-sm font-medium text-text">OpenVPN</span>
                        </div>
                      </button>
                      <button
                        type="button"
                        @click="caForm.protocol = 'ipsec'"
                        :class="[
                          caForm.protocol === 'ipsec'
                            ? 'border-info-500 bg-info-50 dark:bg-info-900/20'
                            : 'border-border hover:border-info-300 dark:hover:border-info-700',
                          'relative flex items-center justify-center p-4 rounded-lg border-2 transition-colors'
                        ]"
                      >
                        <div class="text-center">
                          <div class="w-10 h-10 mx-auto mb-2 bg-info-100 dark:bg-info-900/30 rounded-lg flex items-center justify-center">
                            <ShieldCheckIcon class="h-6 w-6 text-info-600 dark:text-info-400" />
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
                    <AppListbox
                      v-model="caForm.agent_id"
                      :options="availableAgents.map(a => ({ value: a, label: a }))"
                      placeholder="Select agent..."
                    />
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
                      <AppListbox
                        v-model="caForm.key_type"
                        :options="[
                          { value: 'rsa', label: 'RSA' },
                          { value: 'ecdsa', label: 'ECDSA' },
                        ]"
                        placeholder="Select key type..."
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Key Size</label>
                      <AppListbox
                        v-model="caForm.key_size"
                        :options="keySizeOptions"
                        placeholder="Select key size..."
                      />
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

                <div class="flex justify-end px-6 py-4 border-t border-border space-x-3 flex-shrink-0">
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

    <!-- ================================================================== -->
    <!-- ISSUE CERTIFICATE MODAL (Headless UI)                              -->
    <!-- ================================================================== -->
    <TransitionRoot as="template" :show="showIssueCertModal">
      <Dialog as="div" class="relative z-50" @close="closeIssueCertModal">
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

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface shadow-xl transition-all w-full max-w-lg flex flex-col border border-border">
                <div class="px-6 py-4 border-b border-border flex items-center justify-between flex-shrink-0">
                  <div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Issue Certificate
                    </DialogTitle>
                    <p class="text-sm text-text-secondary">
                      Issue from {{ selectedCAForCert?.name }}
                    </p>
                  </div>
                  <button
                    type="button"
                    class="rounded-md text-text-tertiary hover:text-text-secondary transition-colors"
                    @click="closeIssueCertModal"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <form @submit.prevent="submitIssueCert" class="p-6 space-y-6">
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
                            : 'border-border hover:border-primary-300 dark:hover:border-primary-700',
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
                            : 'border-border hover:border-primary-300 dark:hover:border-primary-700',
                          'relative flex items-center justify-center p-3 rounded-lg border-2 transition-colors'
                        ]"
                      >
                        <span class="text-sm font-medium text-text">Server</span>
                      </button>
                    </div>
                  </div>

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

                <div class="flex justify-end px-6 py-4 border-t border-border space-x-3 flex-shrink-0">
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

    <!-- ================================================================== -->
    <!-- CA DETAIL MODAL (OpenVPN + IPSec) - Headless UI                    -->
    <!-- ================================================================== -->
    <TransitionRoot as="template" :show="showCADetailModal">
      <Dialog as="div" class="relative z-50" @close="closeCADetailModal">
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

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface shadow-xl transition-all w-full max-w-4xl flex flex-col border border-border max-h-[85vh]">
                <!-- Header -->
                <div class="px-6 py-4 border-b border-border flex items-center justify-between flex-shrink-0">
                  <div class="flex items-center space-x-3">
                    <div :class="[
                      'w-10 h-10 rounded-lg flex items-center justify-center',
                      detailCA?.protocol === 'openvpn' ? 'bg-proto-openvpn-100 dark:bg-proto-openvpn-900/30' : 'bg-info-100 dark:bg-info-900/30'
                    ]">
                      <svg v-if="detailCA?.protocol === 'openvpn'" class="w-6 h-6" viewBox="0 0 24 24" fill="#EA7E20">
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                      <StrongSwanIcon v-else class="w-6 h-6 text-info-600 dark:text-info-400" />
                    </div>
                    <div>
                      <DialogTitle as="h3" class="text-lg font-semibold text-text">
                        {{ detailCA?.name || 'Certificate Authority' }}
                      </DialogTitle>
                      <p class="text-sm text-text-secondary">
                        {{ detailCA?.protocol === 'openvpn' ? 'OpenVPN' : 'IPSec/IKEv2' }} PKI
                      </p>
                    </div>
                  </div>
                  <button
                    type="button"
                    class="rounded-md text-text-tertiary hover:text-text-secondary transition-colors"
                    @click="closeCADetailModal"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <!-- Loading -->
                <div v-if="detailLoading" class="flex items-center justify-center py-16">
                  <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
                  <p class="ml-4 text-sm text-text-secondary">Loading CA details...</p>
                </div>

                <!-- Content -->
                <div v-else class="flex-1 overflow-y-auto">
                  <!-- Stats Row -->
                  <div class="grid grid-cols-3 gap-4 px-6 pt-5 pb-3">
                    <div class="bg-surface-secondary rounded-lg p-4 border border-border text-center">
                      <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Issued</p>
                      <p class="mt-1 text-2xl font-bold text-text tabular-nums">{{ detailStats.totalIssued }}</p>
                    </div>
                    <div class="bg-surface-secondary rounded-lg p-4 border border-border text-center">
                      <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active</p>
                      <p class="mt-1 text-2xl font-bold text-success-600 dark:text-success-400 tabular-nums">{{ detailStats.active }}</p>
                    </div>
                    <div class="bg-surface-secondary rounded-lg p-4 border border-border text-center">
                      <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Revoked</p>
                      <p class="mt-1 text-2xl font-bold text-error-600 dark:text-error-400 tabular-nums">{{ detailStats.revoked }}</p>
                    </div>
                  </div>

                  <!-- Tabs -->
                  <div class="border-b border-border px-6">
                    <nav class="flex -mb-px space-x-6">
                      <button
                        v-for="tab in detailTabs"
                        :key="tab.id"
                        @click="detailActiveTab = tab.id"
                        :class="[
                          detailActiveTab === tab.id
                            ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                            : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                          'py-3 border-b-2 font-medium text-sm transition-colors whitespace-nowrap'
                        ]"
                      >
                        {{ tab.name }}
                      </button>
                    </nav>
                  </div>

                  <!-- Tab Content -->
                  <div class="p-6">
                    <!-- Overview Tab -->
                    <div v-if="detailActiveTab === 'overview'" class="space-y-6">
                      <div>
                        <h4 class="text-sm font-semibold text-text mb-4">CA Information</h4>
                        <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-4">
                          <div>
                            <dt class="text-xs font-medium text-text-secondary uppercase tracking-wider">CA Name</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData?.name || '-' }}</dd>
                          </div>
                          <div>
                            <dt class="text-xs font-medium text-text-secondary uppercase tracking-wider">Common Name</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData?.common_name || detailCAData?.commonName || '-' }}</dd>
                          </div>
                          <div>
                            <dt class="text-xs font-medium text-text-secondary uppercase tracking-wider">Agent ID</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData?.agent_id || '-' }}</dd>
                          </div>
                          <div>
                            <dt class="text-xs font-medium text-text-secondary uppercase tracking-wider">Key</dt>
                            <dd class="mt-1 text-sm text-text">{{ (detailCAData?.key_type || 'RSA').toUpperCase() }} {{ detailCAData?.key_size || 4096 }} bit</dd>
                          </div>
                          <div>
                            <dt class="text-xs font-medium text-text-secondary uppercase tracking-wider">Digest</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData?.digest || detailCAData?.digest_algorithm || 'SHA256' }}</dd>
                          </div>
                          <div>
                            <dt class="text-xs font-medium text-text-secondary uppercase tracking-wider">Serial</dt>
                            <dd class="mt-1 text-sm font-mono text-text">{{ detailCAData?.ca_serial || detailCAData?.serial_number || '-' }}</dd>
                          </div>
                          <div>
                            <dt class="text-xs font-medium text-text-secondary uppercase tracking-wider">Validity</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData?.days_valid || detailCAData?.validity_days || '-' }} days</dd>
                          </div>
                          <div>
                            <dt class="text-xs font-medium text-text-secondary uppercase tracking-wider">Created</dt>
                            <dd class="mt-1 text-sm text-text">{{ formatDate(detailCAData?.created_at) }}</dd>
                          </div>
                          <div v-if="detailCAData?.organization">
                            <dt class="text-xs font-medium text-text-secondary uppercase tracking-wider">Organization</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData.organization }}</dd>
                          </div>
                          <div v-if="detailCAData?.country">
                            <dt class="text-xs font-medium text-text-secondary uppercase tracking-wider">Country</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData.country }}</dd>
                          </div>
                        </dl>
                      </div>

                      <!-- Certificate PEM Preview -->
                      <div v-if="detailCAData?.ca_cert || detailCACertPEM">
                        <h4 class="text-sm font-semibold text-text mb-3">CA Certificate</h4>
                        <div class="bg-surface-secondary rounded-lg p-4 border border-border">
                          <pre class="text-xs text-text-secondary overflow-x-auto font-mono leading-relaxed">{{ formatCertificate(detailCAData?.ca_cert || detailCACertPEM) }}</pre>
                        </div>
                      </div>
                    </div>

                    <!-- Certificates Tab -->
                    <div v-else-if="detailActiveTab === 'certificates'">
                      <div v-if="detailCerts.length === 0" class="text-center py-10">
                        <DocumentIcon class="mx-auto h-10 w-10 text-text-secondary" />
                        <p class="mt-2 text-sm text-text-secondary">No certificates issued by this CA yet.</p>
                      </div>
                      <div v-else class="overflow-hidden rounded-lg border border-border">
                        <table class="min-w-full divide-y divide-border">
                          <thead class="bg-surface-secondary">
                            <tr>
                              <th class="py-3 pl-4 pr-3 text-left text-xs font-medium text-text-secondary uppercase">Common Name</th>
                              <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase">Type</th>
                              <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase">Serial</th>
                              <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase">Expires</th>
                              <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase">Status</th>
                            </tr>
                          </thead>
                          <tbody class="divide-y divide-border">
                            <tr v-for="cert in detailCerts" :key="cert.id || cert.serial" class="hover:bg-surface-hover">
                              <td class="whitespace-nowrap py-3 pl-4 pr-3 text-sm font-medium text-text">
                                {{ cert.cn || cert.common_name }}
                              </td>
                              <td class="whitespace-nowrap px-3 py-3 text-sm text-text-secondary capitalize">
                                {{ cert.certificate_type || cert.type || 'client' }}
                              </td>
                              <td class="whitespace-nowrap px-3 py-3 text-sm font-mono text-text-secondary">
                                {{ (cert.serial || cert.serial_number || '-').toString().slice(0, 16) }}
                              </td>
                              <td class="whitespace-nowrap px-3 py-3 text-sm text-text-secondary">
                                {{ formatDate(cert.expires_at || cert.not_after) }}
                              </td>
                              <td class="whitespace-nowrap px-3 py-3 text-sm">
                                <span
                                  :class="[
                                    (cert.revoked || cert.revoked_at)
                                      ? 'bg-error-100 dark:bg-error-900/30 text-error-700 dark:text-error-300'
                                      : 'bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-300',
                                    'inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium'
                                  ]"
                                >
                                  {{ (cert.revoked || cert.revoked_at) ? 'Revoked' : 'Valid' }}
                                </span>
                              </td>
                            </tr>
                          </tbody>
                        </table>
                      </div>
                    </div>

                    <!-- CRL & Security Tab -->
                    <div v-else-if="detailActiveTab === 'security'" class="space-y-6">
                      <div>
                        <h4 class="text-sm font-semibold text-text mb-3">Certificate Revocation List (CRL)</h4>
                        <div v-if="detailCRL" class="bg-surface-secondary rounded-lg p-4 border border-border">
                          <pre class="text-xs text-text-secondary overflow-x-auto max-h-64 font-mono">{{ detailCRL }}</pre>
                        </div>
                        <div v-else class="text-center py-6 bg-surface-secondary rounded-lg border border-border">
                          <p class="text-sm text-text-secondary">No CRL data available.</p>
                        </div>
                      </div>

                      <!-- OpenVPN-specific: DH & TLS-Auth -->
                      <div v-if="detailCA?.protocol === 'openvpn'">
                        <h4 class="text-sm font-semibold text-text mb-3">Diffie-Hellman Parameters</h4>
                        <div class="bg-surface-secondary rounded-lg p-4 border border-border">
                          <p class="text-sm text-text-secondary">
                            Key Size: {{ detailCAData?.key_size || 4096 }} bit. DH parameters enhance Perfect Forward Secrecy (PFS).
                          </p>
                        </div>
                      </div>

                      <div v-if="detailCA?.protocol === 'openvpn'">
                        <h4 class="text-sm font-semibold text-text mb-3">TLS-Auth Key</h4>
                        <div class="bg-surface-secondary rounded-lg p-4 border border-border">
                          <p class="text-sm text-text-secondary">
                            TLS-Auth adds an additional HMAC layer to SSL/TLS handshake packets for extra security.
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Footer Actions -->
                <div class="flex items-center justify-between px-6 py-4 border-t border-border flex-shrink-0 bg-surface-secondary">
                  <div class="flex items-center space-x-2">
                    <button
                      @click="downloadCADetailCert"
                      class="btn btn-secondary text-sm"
                    >
                      <ArrowDownTrayIcon class="h-4 w-4 mr-1.5" />
                      Download CA Cert
                    </button>
                    <button
                      v-if="detailCA?.protocol === 'openvpn'"
                      @click="generateDetailDH"
                      class="btn btn-secondary text-sm"
                    >
                      <KeyIcon class="h-4 w-4 mr-1.5" />
                      Generate DH
                    </button>
                  </div>
                  <button
                    @click="closeCADetailModal"
                    class="btn btn-secondary text-sm"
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

    <!-- ================================================================== -->
    <!-- CONFIRM DELETE MODAL (Headless UI)                                  -->
    <!-- ================================================================== -->
    <TransitionRoot as="template" :show="showConfirmDialog">
      <Dialog as="div" class="relative z-[60]" @close="showConfirmDialog = false">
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

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface shadow-xl transition-all w-full max-w-md border border-border">
                <div class="p-6">
                  <div class="flex items-start space-x-4">
                    <div class="flex-shrink-0 w-10 h-10 bg-error-100 dark:bg-error-900/20 rounded-full flex items-center justify-center">
                      <ExclamationTriangleIcon class="h-5 w-5 text-error-600 dark:text-error-400" />
                    </div>
                    <div class="flex-1">
                      <DialogTitle as="h3" class="text-base font-semibold text-text">
                        {{ confirmConfig.title }}
                      </DialogTitle>
                      <p class="mt-2 text-sm text-text-secondary">
                        {{ confirmConfig.message }}
                      </p>
                    </div>
                  </div>
                </div>
                <div class="flex justify-end px-6 py-4 border-t border-border space-x-3 bg-surface-secondary">
                  <button
                    type="button"
                    @click="showConfirmDialog = false"
                    class="btn btn-secondary text-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="handleConfirmAction"
                    class="btn btn-danger text-sm"
                  >
                    {{ confirmConfig.confirmText || 'Delete' }}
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
import { useRoute, useRouter } from 'vue-router'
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
  ArrowPathIcon,
  MagnifyingGlassIcon,
  ShieldCheckIcon,
  KeyIcon,
  XMarkIcon,
  ExclamationTriangleIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'
import { ChevronDownIcon, ChevronUpIcon, ChevronUpDownIcon } from '@heroicons/vue/20/solid'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import { Menu, MenuButton, MenuItems, MenuItem, Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import AppListbox from '@/components/ui/AppListbox.vue'

// OpenVPN API
import {
  getOpenVPNCAs,
  createOpenVPNCA,
  getOpenVPNCA,
  getOpenVPNInterfaces,
  getOpenVPNClients,
  getOpenVPNCRL,
  generateOpenVPNDH,
  deleteOpenVPNCA,
  downloadOpenVPNClientConfig,
  revokeOpenVPNClientCert
} from '@/services/openvpnApi'

// IPSec API
import {
  getIPSecCAs,
  createIPSecCA,
  getIPSecCA,
  getIPSecCertificates,
  issueIPSecCertificate,
  getIPSecCACertificate,
  getIPSecCRL,
  deleteIPSecCA,
  downloadIPSecCertificate,
  revokeIPSecCertificate,
  regenerateIPSecCertificate
} from '@/services/ipsecApi'

import AppTooltip from '@/components/ui/AppTooltip.vue'
const { showToast } = useToast()

// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const certPathToTab = { 'cas': 'cas', 'list': 'certificates' }
const certTabToPath = { 'cas': 'cas', 'certificates': 'list' }
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return certPathToTab[segment] || 'cas'
}
const activeTab = ref(getTabFromPath())
watch(activeTab, (newTab) => {
  const pathSegment = certTabToPath[newTab] || newTab
  const targetPath = `/vpn/certificates/${pathSegment}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

// State
const loading = ref(true)
const selectedProtocol = ref('all')
const searchQuery = ref('')

// Sorting state (separate per tab)
const caSortColumn = ref(null)
const caSortOrder = ref(null)
const certSortColumn = ref(null)
const certSortOrder = ref(null)

// Pagination state
const caPage = ref(1)
const certPage = ref(1)
const pageSize = ref(10)

// Protocol label for dropdown
const protocolLabel = computed(() => {
  if (selectedProtocol.value === 'openvpn') return 'OpenVPN'
  if (selectedProtocol.value === 'ipsec') return 'IPSec'
  return 'All Protocols'
})

// 3-state sort toggle (asc -> desc -> clear)
const sortCABy = (column) => {
  if (caSortColumn.value === column) {
    if (caSortOrder.value === 'asc') caSortOrder.value = 'desc'
    else { caSortColumn.value = null; caSortOrder.value = null }
  } else {
    caSortColumn.value = column
    caSortOrder.value = 'asc'
  }
  caPage.value = 1
}

const sortCertBy = (column) => {
  if (certSortColumn.value === column) {
    if (certSortOrder.value === 'asc') certSortOrder.value = 'desc'
    else { certSortColumn.value = null; certSortOrder.value = null }
  } else {
    certSortColumn.value = column
    certSortOrder.value = 'asc'
  }
  certPage.value = 1
}

// Data
const openVPNCAs = ref([])
const ipsecCAs = ref([])
const openVPNCertificates = ref([])
const ipsecCertificates = ref([])
const availableAgents = ref([])

// Modals
const showCreateCAModal = ref(false)
const showIssueCertModal = ref(false)
const selectedCAForCert = ref(null)
const creatingCA = ref(false)
const issuingCert = ref(false)

// CA Detail Modal
const showCADetailModal = ref(false)
const detailCA = ref(null)
const detailCAData = ref(null)
const detailLoading = ref(false)
const detailActiveTab = ref('overview')
const detailCerts = ref([])
const detailCRL = ref(null)
const detailCACertPEM = ref(null)
const detailStats = ref({ totalIssued: 0, active: 0, revoked: 0 })

// Confirm Dialog
const showConfirmDialog = ref(false)
const confirmConfig = ref({ title: '', message: '', confirmText: 'Delete', onConfirm: null })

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

// v0.9.0.16: key_size options depend on key_type. RSA -> bit count,
// ECDSA -> NIST curve identifier. Computed so the AppListbox swaps
// options automatically when the user flips key_type.
const keySizeOptions = computed(() => {
  if (caForm.value.key_type === 'rsa') {
    return [
      { value: 2048, label: '2048 bit' },
      { value: 3072, label: '3072 bit' },
      { value: 4096, label: '4096 bit' },
    ]
  }
  return [
    { value: 256, label: 'P-256' },
    { value: 384, label: 'P-384' },
    { value: 521, label: 'P-521' },
  ]
})

const certForm = ref({
  common_name: '',
  certificate_type: 'client',
  validity_days: 365
})

// Detail tabs
const detailTabs = [
  { id: 'overview', name: 'Overview' },
  { id: 'certificates', name: 'Issued Certificates' },
  { id: 'security', name: 'CRL & Security' }
]

// Combined CAs
const allCAs = computed(() => {
  const openvpn = openVPNCAs.value.map(ca => ({ ...ca, protocol: 'openvpn' }))
  const ipsec = ipsecCAs.value.map(ca => ({ ...ca, protocol: 'ipsec' }))
  return [...openvpn, ...ipsec]
})

// Filtered CAs (with sorting)
const filteredCAs = computed(() => {
  let cas = allCAs.value
  if (selectedProtocol.value !== 'all') {
    cas = cas.filter(ca => ca.protocol === selectedProtocol.value)
  }
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    cas = cas.filter(ca =>
      ca.name?.toLowerCase().includes(query) ||
      ca.common_name?.toLowerCase().includes(query) ||
      ca.agent_id?.toLowerCase().includes(query)
    )
  }
  // Apply sorting
  if (caSortColumn.value && caSortOrder.value) {
    cas = [...cas].sort((a, b) => {
      let aVal = a[caSortColumn.value]
      let bVal = b[caSortColumn.value]
      // Handle certificate_count alias
      if (caSortColumn.value === 'certificate_count') {
        aVal = a.certificate_count || a.certificates_issued || 0
        bVal = b.certificate_count || b.certificates_issued || 0
      }
      // Handle expires alias
      if (caSortColumn.value === 'expires_at') {
        aVal = a.expires_at || a.not_after || ''
        bVal = b.expires_at || b.not_after || ''
      }
      if (aVal == null) aVal = ''
      if (bVal == null) bVal = ''
      if (typeof aVal === 'string') aVal = aVal.toLowerCase()
      if (typeof bVal === 'string') bVal = bVal.toLowerCase()
      if (aVal < bVal) return caSortOrder.value === 'asc' ? -1 : 1
      if (aVal > bVal) return caSortOrder.value === 'asc' ? 1 : -1
      return 0
    })
  }
  return cas
})

// Paginated CAs
const caTotalPages = computed(() => Math.max(1, Math.ceil(filteredCAs.value.length / pageSize.value)))
const paginatedCAs = computed(() => {
  const start = (caPage.value - 1) * pageSize.value
  return filteredCAs.value.slice(start, start + pageSize.value)
})

// All Certificates
const allCertificates = computed(() => {
  const openvpn = openVPNCertificates.value.map(cert => ({ ...cert, protocol: 'openvpn' }))
  const ipsec = ipsecCertificates.value.map(cert => ({ ...cert, protocol: 'ipsec' }))
  return [...openvpn, ...ipsec]
})

// Filtered Certificates (with sorting)
const filteredCertificates = computed(() => {
  let certs = allCertificates.value
  if (selectedProtocol.value !== 'all') {
    certs = certs.filter(cert => cert.protocol === selectedProtocol.value)
  }
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    certs = certs.filter(cert =>
      cert.common_name?.toLowerCase().includes(query) ||
      cert.ca_name?.toLowerCase().includes(query)
    )
  }
  // Apply sorting
  if (certSortColumn.value && certSortOrder.value) {
    certs = [...certs].sort((a, b) => {
      let aVal = a[certSortColumn.value]
      let bVal = b[certSortColumn.value]
      // Handle status sorting (revoked_at presence)
      if (certSortColumn.value === 'status') {
        aVal = a.revoked_at ? 'revoked' : 'active'
        bVal = b.revoked_at ? 'revoked' : 'active'
      }
      // Handle type alias
      if (certSortColumn.value === 'certificate_type') {
        aVal = a.certificate_type || a.type || 'client'
        bVal = b.certificate_type || b.type || 'client'
      }
      if (aVal == null) aVal = ''
      if (bVal == null) bVal = ''
      if (typeof aVal === 'string') aVal = aVal.toLowerCase()
      if (typeof bVal === 'string') bVal = bVal.toLowerCase()
      if (aVal < bVal) return certSortOrder.value === 'asc' ? -1 : 1
      if (aVal > bVal) return certSortOrder.value === 'asc' ? 1 : -1
      return 0
    })
  }
  return certs
})

// Paginated Certificates
const certTotalPages = computed(() => Math.max(1, Math.ceil(filteredCertificates.value.length / pageSize.value)))
const paginatedCertificates = computed(() => {
  const start = (certPage.value - 1) * pageSize.value
  return filteredCertificates.value.slice(start, start + pageSize.value)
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

const formatDate = (date) => {
  if (!date) return 'N/A'
  return new Date(date).toLocaleString()
}

const formatCertificate = (cert) => {
  if (!cert) return 'No certificate data'
  const lines = cert.split('\n')
  const filtered = lines.filter(line =>
    !line.includes('BEGIN CERTIFICATE') &&
    !line.includes('END CERTIFICATE')
  )
  return `-----BEGIN CERTIFICATE-----\n${filtered.slice(0, 8).join('\n')}\n... (truncated) ...\n-----END CERTIFICATE-----`
}

// Load Data
const loadData = async () => {
  loading.value = true
  try {
    // Phase 1: Load CAs and agents in parallel
    await Promise.all([
      loadOpenVPNCAs(),
      loadIPSecCAs(),
      loadAgents()
    ])
    // Phase 2: Load certificates (depends on CAs being loaded first)
    await Promise.all([
      loadOpenVPNCertificates(),
      loadIPSecCertificates()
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

const loadOpenVPNCertificates = async () => {
  try {
    const allClients = []
    for (const ca of openVPNCAs.value) {
      try {
        // Get interfaces for this CA, then get clients per interface
        const ifaceResponse = await getOpenVPNInterfaces()
        const allInterfaces = ifaceResponse.data?.interfaces || ifaceResponse.interfaces || []
        const caInterfaces = allInterfaces.filter(iface => iface.ca_id === ca.id)

        for (const iface of caInterfaces) {
          const clientsResponse = await getOpenVPNClients({ interface_id: iface.id })
          const clients = clientsResponse.data?.clients || clientsResponse.clients || []
          clients.forEach(client => {
            allClients.push({
              id: client.id,
              common_name: client.client_name || client.common_name,
              certificate_type: 'client',
              serial_number: client.certificate_serial || '',
              ca_name: ca.name,
              expires_at: client.certificate_expires_at,
              revoked_at: client.certificate_revoked ? client.certificate_revoked_at || true : null
            })
          })
        }
      } catch (err) {
        console.warn(`Failed to load OpenVPN certificates for CA ${ca.id}:`, err)
      }
    }
    openVPNCertificates.value = allClients
  } catch (error) {
    console.error('Failed to load OpenVPN certificates:', error)
  }
}

const loadIPSecCertificates = async () => {
  try {
    const allCerts = []
    for (const ca of ipsecCAs.value) {
      try {
        const response = await getIPSecCertificates(ca.id)
        const certs = response.certificates || response || []
        certs.forEach(cert => { cert.ca_name = ca.name })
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
      availableAgents.value = []
    }
  } catch (error) {
    console.error('Failed to load agents:', error)
    availableAgents.value = []
  }
}

// Create CA Modal
const openCreateCAModal = () => { showCreateCAModal.value = true }
const closeCreateCAModal = () => {
  showCreateCAModal.value = false
  caForm.value = {
    protocol: 'openvpn', agent_id: '', name: '', common_name: '',
    organization: '', country: '', key_type: 'rsa', key_size: 4096, validity_days: 3650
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

// Issue Certificate Modal
const openIssueCertModal = (ca) => {
  selectedCAForCert.value = ca
  showIssueCertModal.value = true
}

const closeIssueCertModal = () => {
  showIssueCertModal.value = false
  selectedCAForCert.value = null
  certForm.value = { common_name: '', certificate_type: 'client', validity_days: 365 }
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

// CA Detail Modal
const openCADetail = async (ca) => {
  detailCA.value = ca
  detailActiveTab.value = 'overview'
  detailCAData.value = null
  detailCerts.value = []
  detailCRL.value = null
  detailCACertPEM.value = null
  detailStats.value = { totalIssued: 0, active: 0, revoked: 0 }
  showCADetailModal.value = true
  detailLoading.value = true

  try {
    if (ca.protocol === 'openvpn') {
      await loadOpenVPNCADetail(ca.id)
    } else {
      await loadIPSecCADetail(ca.id)
    }
  } catch (error) {
    console.error('Failed to load CA detail:', error)
    showToast('Failed to load CA details', 'error')
  } finally {
    detailLoading.value = false
  }
}

const loadOpenVPNCADetail = async (caId) => {
  const response = await getOpenVPNCA(caId)
  detailCAData.value = response.data || response

  // Load certificates from interfaces using this CA
  try {
    const interfacesResponse = await getOpenVPNInterfaces()
    const allInterfaces = interfacesResponse.data?.interfaces || interfacesResponse.interfaces || []
    const caInterfaces = allInterfaces.filter(iface => iface.ca_id === parseInt(caId))

    const allClients = []
    for (const iface of caInterfaces) {
      const clientsResponse = await getOpenVPNClients({ interface_id: iface.id })
      const clients = clientsResponse.data?.clients || clientsResponse.clients || []
      allClients.push(...clients)
    }

    detailCerts.value = allClients.map(client => ({
      cn: client.client_name,
      serial: client.certificate_serial || 'N/A',
      issued_at: client.certificate_issued_at,
      expires_at: client.certificate_expires_at,
      revoked: client.certificate_revoked
    }))

    detailStats.value = {
      totalIssued: allClients.length,
      active: allClients.filter(c => !c.certificate_revoked).length,
      revoked: allClients.filter(c => c.certificate_revoked).length
    }
  } catch (error) {
    console.warn('Failed to load OpenVPN CA statistics:', error)
  }

  // Load CRL
  try {
    const crlResponse = await getOpenVPNCRL(caId)
    detailCRL.value = crlResponse?.crl_pem || crlResponse?.data?.crl_pem || null
  } catch (error) {
    if (!error.message?.includes('404') && error.status !== 404) {
      console.warn('Failed to load CRL:', error)
    }
  }
}

const loadIPSecCADetail = async (caId) => {
  const response = await getIPSecCA(caId)
  detailCAData.value = response.data || response

  // Load certificate PEM
  try {
    const certResponse = await getIPSecCACertificate(caId)
    detailCACertPEM.value = certResponse?.certificate || certResponse?.ca_cert || certResponse?.data?.certificate || null
  } catch (error) {
    console.warn('Failed to load IPSec CA certificate:', error)
  }

  // Load certificates
  try {
    const certsResponse = await getIPSecCertificates(caId)
    const certs = certsResponse.certificates || certsResponse || []
    detailCerts.value = certs

    detailStats.value = {
      totalIssued: certs.length,
      active: certs.filter(c => !c.revoked_at).length,
      revoked: certs.filter(c => c.revoked_at).length
    }
  } catch (error) {
    console.warn('Failed to load IPSec certificates:', error)
  }

  // Load CRL
  try {
    const crlResponse = await getIPSecCRL(caId)
    detailCRL.value = crlResponse?.crl_pem || crlResponse?.data?.crl_pem || null
  } catch (error) {
    if (!error.message?.includes('404') && error.status !== 404) {
      console.warn('Failed to load IPSec CRL:', error)
    }
  }
}

const closeCADetailModal = () => {
  showCADetailModal.value = false
  detailCA.value = null
  detailCAData.value = null
}

const downloadCADetailCert = () => {
  const certPEM = detailCAData.value?.ca_cert || detailCACertPEM.value
  if (!certPEM) {
    showToast('No CA certificate available for download', 'warning')
    return
  }
  const blob = new Blob([certPEM], { type: 'application/x-pem-file' })
  const url = window.URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${detailCA.value?.name || 'ca'}-certificate.crt`
  document.body.appendChild(a)
  a.click()
  window.URL.revokeObjectURL(url)
  document.body.removeChild(a)
  showToast('CA certificate downloaded', 'success')
}

const generateDetailDH = async () => {
  if (!detailCA.value || detailCA.value.protocol !== 'openvpn') return
  try {
    await generateOpenVPNDH(detailCA.value.id, detailCAData.value?.key_size || 2048)
    showToast('DH parameters generation started', 'success')
  } catch (error) {
    console.error('Failed to generate DH params:', error)
    showToast(error.message || 'Failed to generate DH parameters', 'error')
  }
}

// Delete CA
const confirmDeleteCA = (ca) => {
  confirmConfig.value = {
    title: `Delete ${ca.protocol === 'openvpn' ? 'OpenVPN' : 'IPSec'} CA`,
    message: `Are you sure you want to delete CA "${ca.name}"? This action cannot be undone and will invalidate all certificates issued by this CA.`,
    confirmText: 'Delete CA',
    onConfirm: async () => {
      try {
        if (ca.protocol === 'openvpn') {
          await deleteOpenVPNCA(ca.id)
        } else {
          await deleteIPSecCA(ca.id)
        }
        showToast(`CA "${ca.name}" deleted successfully`, 'success')
        await loadData()
      } catch (error) {
        console.error('Failed to delete CA:', error)
        showToast(error.message || 'Failed to delete CA', 'error')
      }
    }
  }
  showConfirmDialog.value = true
}

const handleConfirmAction = () => {
  showConfirmDialog.value = false
  if (confirmConfig.value.onConfirm) {
    confirmConfig.value.onConfirm()
  }
}

const confirmRevokeCert = (cert) => {
  const protocolLabel = cert.protocol === 'openvpn' ? 'OpenVPN' : 'IPSec'
  confirmConfig.value = {
    title: `Revoke ${protocolLabel} Certificate`,
    message: `Are you sure you want to revoke "${cert.common_name}"? This will permanently invalidate the certificate and disconnect any active VPN sessions using it. This action cannot be undone.`,
    confirmText: 'Revoke Certificate',
    onConfirm: async () => {
      try {
        if (cert.protocol === 'openvpn') {
          await revokeOpenVPNClientCert(cert.id)
        } else {
          await revokeIPSecCertificate(cert.id)
        }
        showToast(`Certificate "${cert.common_name}" has been revoked`, 'success')
        await loadData()
      } catch (error) {
        console.error('Failed to revoke certificate:', error)
        showToast(error.message || 'Failed to revoke certificate', 'error')
      }
    }
  }
  showConfirmDialog.value = true
}

// Regenerate an IPSec client certificate. This revokes the existing one and
// issues a fresh cert with the same CN / SANs / validity window but built by
// the current gateway code path, so it gets all extensions Windows IKEv2
// requires (Enhanced Key Usage: Client Authentication, CRL DP, KeyUsage).
// Users need to re-download the .sswan profile after regenerate to pick up
// the new cert on their device.
const confirmRegenerateCert = (cert) => {
  confirmConfig.value = {
    title: 'Regenerate IPSec Certificate',
    message: `Regenerate "${cert.common_name}"? The current certificate will be revoked and a fresh one issued with the same identity but current extensions. Any active VPN session using the old certificate will be disconnected, and the user must re-download their .sswan profile to connect again.`,
    confirmText: 'Regenerate Certificate',
    onConfirm: async () => {
      try {
        await regenerateIPSecCertificate(cert.id)
        showToast(`Certificate "${cert.common_name}" regenerated — user needs to re-download the profile`, 'success')
        await loadData()
      } catch (error) {
        console.error('Failed to regenerate certificate:', error)
        showToast(error.message || 'Failed to regenerate certificate', 'error')
      }
    }
  }
  showConfirmDialog.value = true
}

const downloadCert = async (cert) => {
  try {
    // Route download by protocol
    if (cert.protocol === 'openvpn') {
      await downloadOpenVPNClientConfig(cert.id)
      showToast(`Configuration for "${cert.common_name}" downloaded`, 'success')
      return
    }

    // IPSec: download PEM bundle
    const bundle = await downloadIPSecCertificate(cert.id)

    // Build PEM bundle content
    let content = ''
    if (bundle.certificate) {
      content += `# Client Certificate: ${bundle.common_name}\n`
      content += bundle.certificate + '\n'
    }
    if (bundle.private_key) {
      content += `# Private Key: ${bundle.common_name}\n`
      content += bundle.private_key + '\n'
    }
    if (bundle.ca_certificate) {
      content += `# CA Certificate: ${bundle.ca_name}\n`
      content += bundle.ca_certificate + '\n'
    }

    // Trigger browser download
    const blob = new Blob([content], { type: 'application/x-pem-file' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${cert.common_name || 'certificate'}.pem`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)

    showToast(`Certificate "${cert.common_name}" downloaded`, 'success')
  } catch (err) {
    console.error('Failed to download certificate:', err)
    showToast('Failed to download certificate: ' + (err.message || 'Unknown error'), 'error')
  }
}

// Reset pagination when filters change
watch([selectedProtocol, searchQuery], () => {
  caPage.value = 1
  certPage.value = 1
})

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
