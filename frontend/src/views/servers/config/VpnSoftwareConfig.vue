<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="card p-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-text">VPN Software</h2>
          <p class="mt-2 text-sm text-text-secondary">
            Install and manage VPN software packages on this agent
          </p>
        </div>
        <button
          @click="refreshStatus"
          :disabled="loading"
          class="inline-flex items-center px-4 py-2 rounded-lg bg-primary-600 text-white hover:bg-primary-700 disabled:opacity-50"
        >
          <ArrowPathIcon :class="['h-5 w-5 mr-2', loading ? 'animate-spin' : '']" />
          Refresh Status
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading && !softwareStatus" class="card p-12 text-center">
      <ArrowPathIcon class="h-8 w-8 mx-auto text-primary-500 animate-spin" />
      <p class="mt-4 text-text-secondary">Checking installed software...</p>
    </div>

    <!-- Software Cards - Equal Height Grid -->
    <div v-else class="grid grid-cols-1 lg:grid-cols-3 gap-6 items-stretch">
      <!-- WireGuard -->
      <div class="card overflow-hidden border-t-4 border-t-proto-wireguard flex flex-col">
        <div class="p-6 border-b border-border bg-gradient-to-r from-proto-wireguard/5 to-transparent">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <!-- Official WireGuard Logo - Full Dragon -->
              <div class="w-12 h-12 rounded-xl bg-proto-wireguard flex items-center justify-center flex-shrink-0">
                <svg class="h-7 w-7" viewBox="0 0 24 24" fill="white">
                  <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                </svg>
              </div>
              <div class="min-w-0">
                <h3 class="text-lg font-semibold text-text">WireGuard</h3>
                <p class="text-sm text-text-secondary">Modern VPN Protocol</p>
              </div>
            </div>
            <StatusBadge :status="softwareStatus?.wireguard?.status || 'unknown'" />
          </div>
        </div>
        <div class="p-6 flex-1 flex flex-col">
          <!-- Version Info -->
          <div v-if="softwareStatus?.wireguard?.version" class="bg-proto-wireguard/5 rounded-lg p-3 mb-4">
            <span class="text-xs font-medium text-proto-wireguard uppercase tracking-wide">Version</span>
            <p class="mt-1 text-sm font-mono text-text">
              {{ formatVersion(softwareStatus?.wireguard?.version, 'wireguard') }}
            </p>
          </div>

          <div class="space-y-3 text-sm flex-1">
            <div class="flex justify-between items-center">
              <span class="text-text-secondary">Kernel Module</span>
              <StatusPill :active="softwareStatus?.wireguard?.kernel_module" activeText="Loaded" inactiveText="Not loaded" />
            </div>
            <div class="flex justify-between items-center">
              <span class="text-text-secondary">Tools</span>
              <StatusPill :active="softwareStatus?.wireguard?.tools" />
            </div>
          </div>

          <!-- Install Options or Service Controls -->
          <div class="pt-4 border-t border-border mt-4">
            <template v-if="!softwareStatus?.wireguard?.installed">
              <div class="space-y-3 mb-4">
                <AppSwitch
                  v-model="installOptions.wireguard.kernelModule"
                  label="Include kernel module"
                  :disabled="softwareStatus?.is_container"
                />
                <p v-if="softwareStatus?.is_container" class="text-xs text-text-tertiary -mt-1">
                  Container detected &mdash; the kernel module is provided by the host and cannot be installed here. Userspace tools only.
                </p>
                <AppSwitch
                  v-model="installOptions.wireguard.tools"
                  label="Include tools (wg, wg-quick)"
                />
              </div>
              <button
                @click="installSoftware('wireguard')"
                :disabled="installing.wireguard"
                class="w-full inline-flex items-center justify-center px-4 py-2 rounded-lg bg-proto-wireguard text-white hover:bg-[#a01d21] disabled:opacity-50 transition-colors"
              >
                <ArrowDownTrayIcon v-if="!installing.wireguard" class="h-5 w-5 mr-2" />
                <ArrowPathIcon v-else class="h-5 w-5 mr-2 animate-spin" />
                {{ installing.wireguard ? 'Installing...' : 'Install WireGuard' }}
              </button>
            </template>
            <template v-else>
              <div class="flex items-center justify-between mb-3">
                <span class="text-sm text-text">Service Status</span>
                <StatusBadge :status="softwareStatus?.wireguard?.service_running ? 'running' : 'stopped'" />
              </div>
              <p class="text-xs text-text-tertiary">WireGuard uses per-interface services (wg-quick@interface)</p>
            </template>

            <!-- Manual kernel-module install commands: shown only when module is missing and installable -->
            <div
              v-if="!softwareStatus?.wireguard?.kernel_module && !softwareStatus?.is_container"
              class="mt-4 pt-4 border-t border-border"
            >
              <p class="text-xs text-text-secondary mb-3">
                The kernel module is not loaded. Install it on this host:
              </p>
              <button
                type="button"
                @click="installSoftware('wireguard')"
                :disabled="installing.wireguard"
                class="w-full inline-flex items-center justify-center px-4 py-2 mb-3 rounded-lg bg-proto-wireguard text-white hover:opacity-90 disabled:opacity-50 transition-opacity"
              >
                <ArrowDownTrayIcon v-if="!installing.wireguard" class="h-5 w-5 mr-2" />
                <ArrowPathIcon v-else class="h-5 w-5 mr-2 animate-spin" />
                {{ installing.wireguard ? 'Installing…' : 'Install kernel module' }}
              </button>
              <button
                type="button"
                @click="showWgCmds = !showWgCmds"
                class="inline-flex items-center gap-1.5 text-xs font-medium text-proto-wireguard hover:opacity-80 transition-opacity focus:outline-none focus-visible:ring-2 focus-visible:ring-proto-wireguard rounded"
                :aria-expanded="showWgCmds"
                aria-controls="wg-manual-cmds"
              >
                <ChevronDownIcon
                  :class="['h-3.5 w-3.5 transition-transform duration-200', showWgCmds ? 'rotate-180' : '']"
                />
                {{ showWgCmds ? 'Hide manual install commands' : 'Show manual install commands' }}
              </button>

              <div v-if="showWgCmds" id="wg-manual-cmds" class="mt-3">
                <p class="text-xs text-text-secondary mb-2">
                  Run on the host as root, then reload this page.
                </p>
                <div class="relative">
                  <pre class="bg-surface rounded-lg border border-border overflow-x-auto text-xs font-mono whitespace-pre p-3 pr-12 text-text leading-relaxed">{{ kernelInstallCmds.wireguard }}</pre>
                  <button
                    type="button"
                    @click="copyCommands('wireguard')"
                    class="absolute top-2 right-2 p-1.5 rounded bg-surface border border-border text-text-secondary hover:text-proto-wireguard hover:border-proto-wireguard transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-proto-wireguard"
                    aria-label="Copy WireGuard install commands"
                    title="Copy to clipboard"
                  >
                    <ClipboardDocumentIcon class="h-4 w-4" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- AmneziaWG -->
      <div class="card overflow-hidden border-t-4 border-t-proto-amneziawg flex flex-col">
        <div class="p-6 border-b border-border bg-gradient-to-r from-proto-amneziawg/5 to-transparent">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <div class="w-12 h-12 rounded-xl bg-proto-amneziawg flex items-center justify-center flex-shrink-0">
                <AmneziaWGIcon size-class="h-7 w-7" alt="AmneziaWG" />
              </div>
              <div class="min-w-0">
                <h3 class="text-lg font-semibold text-text">AmneziaWG</h3>
                <p class="text-sm text-text-secondary">DPI-resistant WireGuard fork</p>
              </div>
            </div>
            <StatusBadge :status="softwareStatus?.amneziawg?.status || 'unknown'" />
          </div>
        </div>
        <div class="p-6 flex-1 flex flex-col">
          <!-- Version Info -->
          <div v-if="softwareStatus?.amneziawg?.version" class="bg-proto-amneziawg/5 rounded-lg p-3 mb-4">
            <span class="text-xs font-medium text-proto-amneziawg uppercase tracking-wide">Version</span>
            <p class="mt-1 text-sm font-mono text-text">
              {{ formatVersion(softwareStatus?.amneziawg?.version, 'amneziawg') }}
            </p>
          </div>

          <div class="space-y-3 text-sm flex-1">
            <div class="flex justify-between items-center">
              <span class="text-text-secondary">Kernel Module</span>
              <StatusPill :active="softwareStatus?.amneziawg?.kernel_module" activeText="Loaded" inactiveText="Not loaded" />
            </div>
            <div class="flex justify-between items-center">
              <span class="text-text-secondary">Tools</span>
              <StatusPill :active="softwareStatus?.amneziawg?.tools" />
            </div>
          </div>

          <!-- Install Options or Service Controls -->
          <div class="pt-4 border-t border-border mt-4">
            <template v-if="!softwareStatus?.amneziawg?.installed">
              <div class="space-y-3 mb-4">
                <AppSwitch
                  v-model="installOptions.amneziawg.kernelModule"
                  label="Include kernel module (DKMS)"
                  :disabled="softwareStatus?.is_container"
                />
                <p v-if="softwareStatus?.is_container" class="text-xs text-text-tertiary -mt-1">
                  Container detected &mdash; the kernel module is provided by the host and cannot be installed here. Userspace tools only.
                </p>
                <AppSwitch
                  v-model="installOptions.amneziawg.tools"
                  label="Include tools (awg, awg-quick)"
                />
              </div>
              <button
                @click="installSoftware('amneziawg')"
                :disabled="installing.amneziawg"
                class="w-full inline-flex items-center justify-center px-4 py-2 rounded-lg bg-proto-amneziawg text-white hover:bg-[#1bc4a4] disabled:opacity-50 transition-colors"
              >
                <ArrowDownTrayIcon v-if="!installing.amneziawg" class="h-5 w-5 mr-2" />
                <ArrowPathIcon v-else class="h-5 w-5 mr-2 animate-spin" />
                {{ installing.amneziawg ? 'Installing...' : 'Install AmneziaWG' }}
              </button>
            </template>
            <template v-else>
              <div class="flex items-center justify-between mb-3">
                <span class="text-sm text-text">Service Status</span>
                <StatusBadge :status="softwareStatus?.amneziawg?.service_running ? 'running' : 'stopped'" />
              </div>
              <p class="text-xs text-text-tertiary">AmneziaWG uses per-interface services (awg-quick@interface)</p>
            </template>

            <!-- Manual kernel-module install commands: shown only when module is missing and installable -->
            <div
              v-if="!softwareStatus?.amneziawg?.kernel_module && !softwareStatus?.is_container"
              class="mt-4 pt-4 border-t border-border"
            >
              <p class="text-xs text-text-secondary mb-3">
                The kernel module is not loaded. Install it on this host (DKMS build):
              </p>
              <button
                type="button"
                @click="installSoftware('amneziawg')"
                :disabled="installing.amneziawg"
                class="w-full inline-flex items-center justify-center px-4 py-2 mb-3 rounded-lg bg-proto-amneziawg text-white hover:opacity-90 disabled:opacity-50 transition-opacity"
              >
                <ArrowDownTrayIcon v-if="!installing.amneziawg" class="h-5 w-5 mr-2" />
                <ArrowPathIcon v-else class="h-5 w-5 mr-2 animate-spin" />
                {{ installing.amneziawg ? 'Installing…' : 'Install kernel module' }}
              </button>
              <button
                type="button"
                @click="showAwgCmds = !showAwgCmds"
                class="inline-flex items-center gap-1.5 text-xs font-medium text-proto-amneziawg hover:opacity-80 transition-opacity focus:outline-none focus-visible:ring-2 focus-visible:ring-proto-amneziawg rounded"
                :aria-expanded="showAwgCmds"
                aria-controls="awg-manual-cmds"
              >
                <ChevronDownIcon
                  :class="['h-3.5 w-3.5 transition-transform duration-200', showAwgCmds ? 'rotate-180' : '']"
                />
                {{ showAwgCmds ? 'Hide manual install commands' : 'Show manual install commands' }}
              </button>

              <div v-if="showAwgCmds" id="awg-manual-cmds" class="mt-3">
                <p class="text-xs text-text-secondary mb-2">
                  Run on the host as root, then reload this page.
                </p>
                <div class="relative">
                  <pre class="bg-surface rounded-lg border border-border overflow-x-auto text-xs font-mono whitespace-pre p-3 pr-12 text-text leading-relaxed">{{ kernelInstallCmds.amneziawg }}</pre>
                  <button
                    type="button"
                    @click="copyCommands('amneziawg')"
                    class="absolute top-2 right-2 p-1.5 rounded bg-surface border border-border text-text-secondary hover:text-proto-amneziawg hover:border-proto-amneziawg transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-proto-amneziawg"
                    aria-label="Copy AmneziaWG install commands"
                    title="Copy to clipboard"
                  >
                    <ClipboardDocumentIcon class="h-4 w-4" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- OpenVPN -->
      <div class="card overflow-hidden border-t-4 border-t-proto-openvpn flex flex-col">
        <div class="p-6 border-b border-border bg-gradient-to-r from-proto-openvpn/5 to-transparent">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <!-- Official OpenVPN Logo -->
              <div class="w-12 h-12 rounded-xl bg-proto-openvpn flex items-center justify-center flex-shrink-0">
                <svg class="w-7 h-7" viewBox="0 0 24 24" fill="white">
                  <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                </svg>
              </div>
              <div class="min-w-0">
                <h3 class="text-lg font-semibold text-text">OpenVPN</h3>
                <p class="text-sm text-text-secondary">SSL/TLS VPN</p>
              </div>
            </div>
            <StatusBadge :status="softwareStatus?.openvpn?.status || 'unknown'" />
          </div>
        </div>
        <div class="p-6 flex-1 flex flex-col">
          <!-- Version Info -->
          <div v-if="softwareStatus?.openvpn?.version" class="bg-proto-openvpn/5 rounded-lg p-3 mb-4">
            <span class="text-xs font-medium text-proto-openvpn uppercase tracking-wide">Version</span>
            <p class="mt-1 text-sm font-mono text-text">
              {{ formatVersion(softwareStatus?.openvpn?.version, 'openvpn') }}
            </p>
          </div>

          <div class="space-y-3 text-sm flex-1">
            <div class="flex justify-between items-center">
              <span class="text-text-secondary">OpenVPN Server</span>
              <StatusPill :active="softwareStatus?.openvpn?.server" />
            </div>
            <div class="flex justify-between items-center">
              <span class="text-text-secondary">Easy-RSA</span>
              <StatusPill :active="softwareStatus?.openvpn?.easyrsa" />
            </div>
          </div>

          <!-- Install Options or Service Controls -->
          <div class="pt-4 border-t border-border mt-4">
            <template v-if="!softwareStatus?.openvpn?.installed">
              <div class="space-y-3 mb-4">
                <AppSwitch v-model="installOptions.openvpn.server" label="OpenVPN server" />
                <AppSwitch v-model="installOptions.openvpn.easyrsa" label="Easy-RSA (certificate tools)" />
              </div>
              <button
                @click="installSoftware('openvpn')"
                :disabled="installing.openvpn"
                class="w-full inline-flex items-center justify-center px-4 py-2 rounded-lg bg-proto-openvpn text-white hover:bg-[#d06a10] disabled:opacity-50 transition-colors"
              >
                <ArrowDownTrayIcon v-if="!installing.openvpn" class="h-5 w-5 mr-2" />
                <ArrowPathIcon v-else class="h-5 w-5 mr-2 animate-spin" />
                {{ installing.openvpn ? 'Installing...' : 'Install OpenVPN' }}
              </button>
            </template>
            <template v-else>
              <div class="flex items-center justify-between mb-3">
                <span class="text-sm text-text">Service Status</span>
                <StatusBadge :status="softwareStatus?.openvpn?.service_running ? 'running' : 'stopped'" />
              </div>
              <div class="flex space-x-2">
                <button
                  v-if="!softwareStatus?.openvpn?.service_enabled"
                  @click="enableService('openvpn')"
                  :disabled="enabling.openvpn"
                  class="flex-1 px-3 py-2 rounded-lg bg-success-600 text-white hover:bg-success-700 text-sm disabled:opacity-50"
                >
                  Enable
                </button>
                <button
                  v-else
                  @click="disableService('openvpn')"
                  :disabled="enabling.openvpn"
                  class="flex-1 px-3 py-2 rounded-lg bg-warning-600 text-white hover:bg-warning-700 text-sm disabled:opacity-50"
                >
                  Disable
                </button>
              </div>
            </template>
          </div>
        </div>
      </div>

      <!-- strongSwan (IPSec/IKEv2) -->
      <div class="card overflow-hidden border-t-4 border-t-[#336791] flex flex-col">
        <div class="p-6 border-b border-border bg-gradient-to-r from-[#336791]/5 to-transparent">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <!-- Official strongSwan Swan Logo -->
              <div class="w-12 h-12 rounded-xl bg-[#336791] flex items-center justify-center flex-shrink-0">
                <svg class="h-8 w-8" viewBox="0 0 80 50" fill="white">
                  <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                </svg>
              </div>
              <div class="min-w-0">
                <h3 class="text-lg font-semibold text-text">strongSwan</h3>
                <p class="text-sm text-text-secondary">IPSec / IKEv2</p>
              </div>
            </div>
            <StatusBadge :status="softwareStatus?.strongswan?.status || 'unknown'" />
          </div>
        </div>
        <div class="p-6 flex-1 flex flex-col">
          <!-- Version Info -->
          <div v-if="softwareStatus?.strongswan?.version" class="bg-[#336791]/5 rounded-lg p-3 mb-4">
            <span class="text-xs font-medium text-[#336791] dark:text-[#5ba3d9] uppercase tracking-wide">Version</span>
            <p class="mt-1 text-sm font-mono text-text">
              {{ formatVersion(softwareStatus?.strongswan?.version, 'strongswan') }}
            </p>
          </div>

          <div class="space-y-3 text-sm flex-1">
            <div class="flex justify-between items-center">
              <span class="text-text-secondary">strongSwan Core</span>
              <StatusPill :active="softwareStatus?.strongswan?.core" />
            </div>
            <div class="flex justify-between items-center">
              <span class="text-text-secondary">swanctl</span>
              <StatusPill :active="softwareStatus?.strongswan?.swanctl" />
            </div>
            <div class="flex justify-between items-center">
              <span class="text-text-secondary">charon-systemd</span>
              <StatusPill :active="softwareStatus?.strongswan?.charon" />
            </div>
          </div>

          <!-- Install Options or Service Controls -->
          <div class="pt-4 border-t border-border mt-4">
            <template v-if="!softwareStatus?.strongswan?.installed">
              <div class="space-y-3 mb-4">
                <AppSwitch v-model="installOptions.strongswan.core" label="strongSwan core" />
                <AppSwitch v-model="installOptions.strongswan.swanctl" label="swanctl (modern CLI)" />
                <AppSwitch v-model="installOptions.strongswan.charon" label="charon-systemd (daemon)" />
              </div>
              <button
                @click="installSoftware('strongswan')"
                :disabled="installing.strongswan"
                class="w-full inline-flex items-center justify-center px-4 py-2 rounded-lg bg-[#336791] text-white hover:bg-[#2a5577] disabled:opacity-50 transition-colors"
              >
                <ArrowDownTrayIcon v-if="!installing.strongswan" class="h-5 w-5 mr-2" />
                <ArrowPathIcon v-else class="h-5 w-5 mr-2 animate-spin" />
                {{ installing.strongswan ? 'Installing...' : 'Install strongSwan' }}
              </button>
            </template>
            <template v-else>
              <div class="flex items-center justify-between mb-3">
                <span class="text-sm text-text">Service Status</span>
                <StatusBadge :status="softwareStatus?.strongswan?.service_running ? 'running' : 'stopped'" />
              </div>
              <div class="flex space-x-2">
                <button
                  v-if="!softwareStatus?.strongswan?.service_enabled"
                  @click="enableService('strongswan')"
                  :disabled="enabling.strongswan"
                  class="flex-1 px-3 py-2 rounded-lg bg-success-600 text-white hover:bg-success-700 text-sm disabled:opacity-50"
                >
                  Enable
                </button>
                <button
                  v-else
                  @click="disableService('strongswan')"
                  :disabled="enabling.strongswan"
                  class="flex-1 px-3 py-2 rounded-lg bg-warning-600 text-white hover:bg-warning-700 text-sm disabled:opacity-50"
                >
                  Disable
                </button>
              </div>
            </template>
          </div>
        </div>
      </div>
    </div>

    <!-- Installation Terminal Output -->
    <div v-if="terminalOutput" class="card overflow-hidden">
      <div class="px-6 py-4 border-b border-border flex items-center justify-between">
        <h3 class="text-lg font-semibold text-text">Installation Output</h3>
        <button @click="terminalOutput = ''" class="text-text-tertiary hover:text-text">
          <XMarkIcon class="h-5 w-5" />
        </button>
      </div>
      <div class="bg-text p-4 font-mono text-sm text-success-400 max-h-80 overflow-y-auto whitespace-pre-wrap">
        {{ terminalOutput }}
      </div>
    </div>

    <!-- Error Display -->
    <div v-if="error" class="card p-4 bg-error-50 dark:bg-error-900/30 border-error-200 dark:border-error-800">
      <div class="flex items-start space-x-3">
        <ExclamationCircleIcon class="h-6 w-6 text-error-600 flex-shrink-0" />
        <div>
          <h4 class="font-medium text-error-800 dark:text-error-200">Error</h4>
          <p class="text-sm text-error-700 dark:text-error-300">{{ error }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  ArrowPathIcon,
  ArrowDownTrayIcon,
  XMarkIcon,
  ExclamationCircleIcon,
  ChevronDownIcon,
  ClipboardDocumentIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import AmneziaWGIcon from '@/components/ui/AmneziaWGIcon.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'

// Status Badge Component
const StatusBadge = {
  props: ['status'],
  template: `
    <span :class="[
      'px-2.5 py-1 rounded-full text-xs font-medium whitespace-nowrap',
      status === 'installed' || status === 'running' ? 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400' :
      status === 'stopped' ? 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-400' :
      status === 'not_installed' ? 'bg-surface-tertiary text-text-secondary dark:bg-surface-tertiary dark:text-text-tertiary' :
      'bg-surface-tertiary text-text-tertiary dark:bg-surface-tertiary dark:text-text-tertiary'
    ]">
      {{ status === 'installed' ? 'Installed' :
         status === 'not_installed' ? 'Not Installed' :
         status === 'running' ? 'Running' :
         status === 'stopped' ? 'Stopped' :
         status.charAt(0).toUpperCase() + status.slice(1) }}
    </span>
  `
}

// Status Pill Component for component status
const StatusPill = {
  props: {
    active: Boolean,
    activeText: { type: String, default: 'Installed' },
    inactiveText: { type: String, default: 'Not installed' }
  },
  template: `
    <span :class="[
      'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium',
      active
        ? 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400'
        : 'bg-surface-tertiary text-text-secondary dark:bg-surface-tertiary dark:text-text-tertiary'
    ]">
      {{ active ? activeText : inactiveText }}
    </span>
  `
}

const props = defineProps({
  serverId: {
    type: String,
    required: true
  }
})

const { showToast } = useToast()

// ── Manual kernel-module install commands ──────────────────────────────────
const kernelInstallCmds = {
  wireguard: `# WireGuard is in-kernel on modern kernels; otherwise install the package:
sudo modprobe wireguard 2>/dev/null || {
  sudo apt-get update
  sudo apt-get install -y wireguard wireguard-tools
  sudo modprobe wireguard
}`,
  amneziawg: `# 1) Build prerequisites + kernel headers (proxmox-headers for -pve kernels, else linux-headers)
sudo apt-get update
sudo apt-get install -y build-essential dkms dwarves gnupg2 ca-certificates curl
[[ "$(uname -r)" == *-pve ]] && sudo apt-get install -y "proxmox-headers-$(uname -r)" || sudo apt-get install -y "linux-headers-$(uname -r)"
# 2) Amnezia PPA (signed keyring, key id 57290828)
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL "https://keyserver.ubuntu.com/pks/lookup?op=get&search=0x57290828" | sudo gpg --dearmor --yes -o /etc/apt/keyrings/amnezia.gpg
echo "deb [signed-by=/etc/apt/keyrings/amnezia.gpg] https://ppa.launchpadcontent.net/amnezia/ppa/ubuntu jammy main" | sudo tee /etc/apt/sources.list.d/amnezia.list
sudo apt-get update
# 3) Install AmneziaWG (DKMS builds the module against your kernel)
sudo apt-get install -y amneziawg-dkms amneziawg-tools
echo amneziawg | sudo tee /etc/modules-load.d/amneziawg.conf
sudo modprobe amneziawg`
}

// Toggle visibility for each card's manual-install section
const showWgCmds = ref(false)
const showAwgCmds = ref(false)

// Clipboard helper — supports HTTP (no isSecureContext) via execCommand fallback
const copyCommands = async (protocol) => {
  const text = kernelInstallCmds[protocol]
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      const textarea = document.createElement('textarea')
      textarea.value = text
      textarea.style.position = 'fixed'
      textarea.style.left = '-9999px'
      document.body.appendChild(textarea)
      textarea.select()
      document.execCommand('copy')
      document.body.removeChild(textarea)
    }
    showToast('Copied to clipboard', 'success')
  } catch {
    showToast('Failed to copy to clipboard', 'error')
  }
}
// ── end manual kernel-module install commands ──────────────────────────────

const loading = ref(false)
const error = ref('')
const terminalOutput = ref('')
const softwareStatus = ref(null)

const installing = ref({
  wireguard: false,
  amneziawg: false,
  openvpn: false,
  strongswan: false
})

const enabling = ref({
  wireguard: false,
  amneziawg: false,
  openvpn: false,
  strongswan: false
})

const installOptions = ref({
  wireguard: {
    kernelModule: true,
    tools: true
  },
  amneziawg: {
    kernelModule: true,
    tools: true
  },
  openvpn: {
    server: true,
    easyrsa: true
  },
  strongswan: {
    core: true,
    swanctl: true,
    charon: true
  }
})

// Format version string for better display
const formatVersion = (version, type) => {
  if (!version) return ''

  if (type === 'wireguard') {
    const match = version.match(/v[\d.]+/)
    return match ? match[0] : version.split(' ')[0]
  }

  if (type === 'amneziawg') {
    // awg --version output is similar to wg --version: "wireguard-tools v1.0.20210914 - https://..."
    // with a small AmneziaWG-specific prefix in some builds.
    const match = version.match(/v[\d.]+/)
    return match ? match[0] : version.split(' ')[0]
  }

  if (type === 'openvpn') {
    const match = version.match(/OpenVPN\s+([\d._a-zA-Z]+)/)
    return match ? match[1] : version.split(' ')[0]
  }

  if (type === 'strongswan') {
    const match = version.match(/U([\d.]+)/)
    return match ? `U${match[1]}` : version.split('\n')[0].split(' ').pop()
  }

  return version
}

const refreshStatus = async () => {
  loading.value = true
  error.value = ''

  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/vpn-software/status`, {
      method: 'GET'
    })
    softwareStatus.value = response
    // Containers (LXC/docker) share the host kernel — never offer to
    // install the kernel module there; force userspace-only defaults.
    if (response?.is_container) {
      installOptions.value.wireguard.kernelModule = false
      installOptions.value.amneziawg.kernelModule = false
    }
  } catch (err) {
    error.value = err.message || 'Failed to get software status'
    console.error('Failed to get VPN software status:', err)
  } finally {
    loading.value = false
  }
}

const installSoftware = async (software) => {
  installing.value[software] = true
  error.value = ''
  terminalOutput.value = `Installing ${software}...\n`

  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/vpn-software/install`, {
      method: 'POST',
      data: {
        software: software,
        options: installOptions.value[software]
      }
    })

    if (response.output) {
      terminalOutput.value += response.output
    }

    if (response.success) {
      showToast(`${software} installed successfully`, 'success')
      await refreshStatus()
    } else {
      error.value = response.error || `Failed to install ${software}`
    }
  } catch (err) {
    error.value = err.message || `Failed to install ${software}`
    console.error(`Failed to install ${software}:`, err)
  } finally {
    installing.value[software] = false
  }
}

const enableService = async (software) => {
  enabling.value[software] = true
  error.value = ''

  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/vpn-software/enable`, {
      method: 'POST',
      data: { software: software }
    })

    if (response.success) {
      showToast(`${software} service enabled`, 'success')
      await refreshStatus()
    } else {
      error.value = response.error || `Failed to enable ${software}`
    }
  } catch (err) {
    error.value = err.message || `Failed to enable ${software}`
  } finally {
    enabling.value[software] = false
  }
}

const disableService = async (software) => {
  enabling.value[software] = true
  error.value = ''

  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/vpn-software/disable`, {
      method: 'POST',
      data: { software: software }
    })

    if (response.success) {
      showToast(`${software} service disabled`, 'success')
      await refreshStatus()
    } else {
      error.value = response.error || `Failed to disable ${software}`
    }
  } catch (err) {
    error.value = err.message || `Failed to disable ${software}`
  } finally {
    enabling.value[software] = false
  }
}

onMounted(() => {
  refreshStatus()
})
</script>
