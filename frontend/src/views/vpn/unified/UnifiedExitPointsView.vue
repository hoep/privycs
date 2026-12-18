<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ VPN EXIT POINTS ]</span>
            <h1>VPN Exit Points</h1>
            <p class="sub">Overlay exit servers across WireGuard, OpenVPN, and IPSec providers</p>
          </div>
          <div class="flex items-center space-x-3">
            <span class="dx-live"><span class="pdot"></span> Live</span>

            <!-- Add Exit Point Dropdown -->
            <Menu as="div" class="relative inline-block text-left">
              <MenuButton class="btn btn-primary btn-sm">
                <PlusIcon class="h-4 w-4" aria-hidden="true" />
                Add Exit Point
                <ChevronDownIcon class="h-4 w-4" />
              </MenuButton>
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddWireGuardExit"
                        :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                      >
                        <svg class="mr-3 h-5 w-5 fill-proto-wireguard" viewBox="0 0 24 24" >
                          <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                        </svg>
                        <div>
                          <div class="font-medium">WireGuard</div>
                          <div class="text-xs text-text-secondary">Add an exit from a .conf</div>
                        </div>
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddOpenVPNExit"
                        :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                      >
                        <svg class="mr-3 h-5 w-5 fill-proto-openvpn" viewBox="0 0 24 24" >
                          <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                        </svg>
                        <div>
                          <div class="font-medium">OpenVPN</div>
                          <div class="text-xs text-text-secondary">Add an exit from an .ovpn</div>
                        </div>
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddIPSecExit"
                        :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                      >
                        <StrongSwanIcon :class="[active ? 'text-text' : 'text-proto-ipsec', 'mr-3 h-5 w-5']" />
                        <div>
                          <div class="font-medium">IPSec</div>
                          <div class="text-xs text-text-secondary">Add an exit from a .sswan</div>
                        </div>
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openBulkImport()"
                        :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                      >
                        <ArrowUpTrayIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        <div>
                          <div class="font-medium">Bulk Import</div>
                          <div class="text-xs text-text-secondary">Many exits from a ZIP</div>
                        </div>
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
          </div>
        </div>
      </div>
    </div>

    <div class="pb-8">
      <!-- KPI STRIP -->
      <div class="if-kpis" style="grid-template-columns:repeat(6,1fr)">
        <!-- Total Exits -->
        <button type="button" class="if-kpi is-clickable" v-bind="statCard(null)">
          <div class="top">
            <span class="l">Total Exits</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <GlobeAltIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ sortedExits.length }}</div>
          <div class="d">All exit points</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </button>

        <!-- Healthy -->
        <!-- Not clickable: the ring shows a percentage of the whole, not a value any single filter selects. -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Healthy</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <CheckCircleIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="dx-ring" style="margin:8px auto 4px">
            <svg viewBox="0 0 62 62">
              <circle class="t" cx="31" cy="31" r="26" />
              <circle
                class="p"
                :class="{ amber: healthPercent < 70, red: healthPercent < 40 }"
                cx="31" cy="31" r="26"
                stroke-dasharray="163"
                :stroke-dashoffset="163 - 163 * (healthPercent / 100)"
              />
            </svg>
            <span class="c">{{ Math.round(healthPercent) }}%</span>
          </div>
          <div style="text-align:center;font-family:var(--mono);font-size:13px;font-weight:600;color:var(--fg)">{{ healthyCount }}/{{ totalExits }}</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--ok-fg),transparent)"></div>
        </div>

        <!-- Countries -->
        <!-- Not clickable: a cardinality of distinct countries, not a value any single filter selects. -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Countries</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <MapPinIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ countriesCount }}</div>
          <div class="d">Geographic coverage</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </div>

        <!-- WireGuard Exits -->
        <button type="button" class="if-kpi is-clickable" v-bind="statCard('wireguard')">
          <div class="top">
            <span class="l">WireGuard</span>
            <div class="mk" style="background:rgba(136,23,26,.14)">
              <ProtocolLogo protocol="wireguard" size="md" />
            </div>
          </div>
          <div class="v">{{ wireguardCount }}</div>
          <div class="d">WireGuard exits</div>
          <div class="accent" style="background:linear-gradient(90deg,#88171A,transparent)"></div>
        </button>

        <!-- OpenVPN Exits -->
        <button type="button" class="if-kpi is-clickable" v-bind="statCard('openvpn')">
          <div class="top">
            <span class="l">OpenVPN</span>
            <div class="mk" style="background:rgba(234,126,32,.14)">
              <ProtocolLogo protocol="openvpn" size="md" />
            </div>
          </div>
          <div class="v">{{ openvpnCount }}</div>
          <div class="d">OpenVPN exits</div>
          <div class="accent" style="background:linear-gradient(90deg,#EA7E20,transparent)"></div>
        </button>

        <!-- IPSec Exits -->
        <button type="button" class="if-kpi is-clickable" v-bind="statCard('ipsec')">
          <div class="top">
            <span class="l">IPSec</span>
            <div class="mk" style="background:rgba(37,99,235,.14)">
              <ProtocolLogo protocol="ipsec" size="md" />
            </div>
          </div>
          <div class="v">{{ ipsecCount }}</div>
          <div class="d">IPSec/IKEv2 exits</div>
          <div class="accent" style="background:linear-gradient(90deg,#2563EB,transparent)"></div>
        </button>
      </div>

      <!-- TOOLBAR -->
      <div class="if-tools">
        <!-- View Toggle (FIRST) -->
        <div class="if-vtog">
          <AppTooltip text="Table View">
            <button
              @click="viewMode = 'table'"
              :class="viewMode === 'table' ? 'on' : ''"
            >
              <TableCellsIcon />
            </button>
          </AppTooltip>
          <AppTooltip text="Card View">
            <button
              @click="viewMode = 'cards'"
              :class="viewMode === 'cards' ? 'on' : ''"
            >
              <Squares2X2Icon />
            </button>
          </AppTooltip>
          <AppTooltip text="Geo View">
            <button
              @click="viewMode = 'geo'"
              :class="viewMode === 'geo' ? 'on' : ''"
            >
              <GlobeAltIcon />
            </button>
          </AppTooltip>
          <AppTooltip text="History">
            <button
              @click="viewMode = 'history'; loadHistory()"
              :class="viewMode === 'history' ? 'on' : ''"
            >
              <ClockIcon />
            </button>
          </AppTooltip>
        </div>

        <!-- Search -->
        <div class="if-search">
          <MagnifyingGlassIcon />
          <input
            type="text"
            v-model="filters.search"
            placeholder="Search exit points..."
          />
        </div>

        <!-- Interface Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="if-sel">
            {{ interfaceLabel }}
            <ChevronDownIcon aria-hidden="true" />
          </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg max-h-64 overflow-y-auto">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.interface_name = null" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerStackIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Interfaces
                    </button>
                  </MenuItem>
                  <MenuItem v-for="iface in uniqueInterfaceNames" :key="iface" v-slot="{ active }">
                    <button @click="filters.interface_name = iface" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 size-5']" />
                      {{ iface }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

        <!-- Protocol Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="if-sel">
            {{ protocolLabel }}
            <ChevronDownIcon aria-hidden="true" />
          </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = null" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Protocols
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = 'wireguard'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <svg class="mr-3 h-5 w-5 fill-proto-wireguard" viewBox="0 0 24 24" >
                        <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                      </svg>
                      WireGuard
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = 'openvpn'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <svg class="mr-3 h-5 w-5 fill-proto-openvpn" viewBox="0 0 24 24" >
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                      OpenVPN
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = 'ipsec'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <StrongSwanIcon :class="[active ? 'text-[var(--teal)]' : 'text-proto-ipsec', 'mr-3 size-5']" />
                      IPSec
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

        <!-- Health Status Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="if-sel">
            {{ healthLabel }}
            <ChevronDownIcon aria-hidden="true" />
          </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.health_status = null" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <SignalIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.health_status = 'online'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="['mr-3 size-5 text-success-500']" />
                      Online
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.health_status = 'degraded'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ExclamationCircleIcon :class="['mr-3 size-5 text-warning-500']" />
                      Degraded
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.health_status = 'offline'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <XCircleIcon :class="['mr-3 size-5 text-text-tertiary']" />
                      Offline
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
      </div>

      <!-- Loading State - Only show for table/cards, not geo (geo has own loading) -->
      <div v-if="loading && viewMode !== 'geo'" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading exit points...</p>
          </div>
        </div>
      </div>

      <!-- Error State - Only show for table/cards, not geo or history (they have own states) -->
      <div v-else-if="error && viewMode !== 'geo' && viewMode !== 'history'" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <p class="text-sm text-error-600 dark:text-error-400">{{ error }}</p>
            <button
              @click="fetchExitPoints"
              class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
            >
              <ArrowPathIcon class="h-4 w-4" />
              Retry
            </button>
          </div>
        </div>
      </div>

      <!-- Table View -->
      <div v-else-if="viewMode === 'table' && sortedExits.length > 0" class="if-table panel" style="margin:0">
        <div class="ph">
          <span class="hl"><span class="gi"><GlobeAltIcon /></span> Exit Points</span>
          <div class="flex items-center" style="gap:12px">
            <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ totalItems }} total</span>
            <template v-if="totalPages > 1">
              <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ currentPage }} / {{ totalPages }}</span>
              <AppTooltip text="Previous page">
                <button
                  @click="currentPage = Math.max(1, currentPage - 1)"
                  :disabled="currentPage <= 1"
                  class="btn btn-ghost btn-sm"
                  :class="{ 'opacity-40 cursor-not-allowed': currentPage <= 1 }"
                >
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
              </AppTooltip>
              <AppTooltip text="Next page">
                <button
                  @click="currentPage = Math.min(totalPages, currentPage + 1)"
                  :disabled="currentPage >= totalPages"
                  class="btn btn-ghost btn-sm"
                  :class="{ 'opacity-40 cursor-not-allowed': currentPage >= totalPages }"
                >
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </AppTooltip>
            </template>
          </div>
        </div>
          <div v-if="selectedExits.length > 0" class="flex items-center justify-between" style="padding:10px 18px;border-bottom:1px solid var(--line);background:rgba(0,205,171,0.06)">
            <span style="font-size:13px;color:var(--fg)">{{ selectedExits.length }} selected</span>
            <div class="flex items-center" style="gap:10px">
              <button class="btn btn-ghost btn-sm" @click="clearExitSelection">Clear</button>
              <button class="btn btn-sm btn-danger inline-flex items-center" :disabled="deleting" @click="requestDeleteExits(selectedExits)">
                <TrashIcon class="h-4 w-4" style="margin-right:6px" />Delete selected
              </button>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="tbl">
              <thead>
                <tr>
                  <th style="width:36px">
                    <AppCheckbox
                      :model-value="pageAllSelected"
                      :indeterminate="pageSomeSelected"
                      size="sm"
                      @update:model-value="toggleSelectAllOnPage"
                    />
                  </th>
                  <th>
                    <button @click="sortBy('exit_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Exit Point
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="sortColumn === 'exit_name' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'exit_name' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortBy('protocol')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Protocol
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="sortColumn === 'protocol' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'protocol' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortBy('interface_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Provider
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortBy('country_code')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Location
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="sortColumn === 'country_code' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'country_code' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>Endpoint</th>
                  <th>
                    <button @click="sortBy('latency_ms')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Latency
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="sortColumn === 'latency_ms' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'latency_ms' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortBy('health_status')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Status
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="sortColumn === 'health_status' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'health_status' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th style="text-align:right">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="exit in paginatedExits" :key="`${exit.protocol}-${exit.id}`" class="hover:bg-surface-secondary transition-colors" :class="{ 'bg-[rgba(0,205,171,0.06)]': isExitSelected(exit) }">
                  <td style="width:36px" @click.stop>
                    <AppCheckbox :model-value="isExitSelected(exit)" size="sm" @update:model-value="toggleExitSelection(exit)" />
                  </td>
                  <td>
                    <div class="if-name">
                      <span class="pround" style="width:34px;height:34px" :style="{ background: exit.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : exit.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)' }">
                        <ProtocolLogo v-if="exit.protocol === 'wireguard' || exit.protocol === 'openvpn'" :protocol="exit.protocol" size="md" />
                        <StrongSwanIcon v-else style="width:18px;height:18px" class="text-proto-ipsec" />
                      </span>
                      <div class="if-nmeta">
                        <b class="flex items-center gap-1.5">
                          {{ exit.exit_name }}
                          <span v-if="exit.dns_only" class="inline-flex items-center rounded px-1.5 py-0.5 text-[10px] font-medium bg-info-100 text-info-700 dark:bg-info-900/30 dark:text-info-300">DNS</span>
                        </b>
                        <span class="ip">{{ exit.id }}</span>
                      </div>
                    </div>
                  </td>
                  <td>
                    <div class="flex items-center" :title="getProtocolDisplayName(exit.protocol)">
                      <!-- Brand logos routed through the shared ProtocolLogo
                           component so WireGuard and OpenVPN always render
                           the same mark everywhere in the app. IPSec keeps
                           the StrongSwan-specific icon the rest of this
                           view uses. -->
                      <ProtocolLogo v-if="exit.protocol === 'wireguard' || exit.protocol === 'openvpn'" :protocol="exit.protocol" size="md" />
                      <StrongSwanIcon v-else class="h-5 w-5 text-proto-ipsec" />
                    </div>
                  </td>
                  <td>
                    <div v-if="exit.interface_name" class="ip">
                      {{ exit.interface_name }}
                    </div>
                    <div v-else style="color:var(--fg-4)">Not assigned</div>
                  </td>
                  <td>
                    <div v-if="exit.country_code" class="flex items-center space-x-2">
                      <div
                        class="cursor-pointer"
                        @mouseenter="showTooltip($event, exit)"
                        @mouseleave="hideTooltip"
                      >
                        <FlagIcon
                          :country-code="exit.country_code"
                          :country-name="getCountryName(exit.country_code)"
                          :show-tooltip="false"
                          size="md"
                        />
                      </div>
                      <span style="color:var(--fg)">{{ exit.city || getCountryName(exit.country_code) }}</span>
                      <AppTooltip v-if="exit.geo_country_code" :text="`Geolocation databases place this exit in ${getCountryName(exit.geo_country_code)}; geo routing treats it as ${exit.geo_country_code}`">
                        <span class="geo-mismatch" data-test="geo-mismatch">Geo: {{ exit.geo_country_code }}</span>
                      </AppTooltip>
                    </div>
                    <span v-else style="color:var(--fg-4)">-</span>
                  </td>
                  <td class="ip">
                    {{ formatEndpoint(exit.endpoint) }}
                  </td>
                  <td>
                    <!-- Only show latency if exit is connected/healthy -->
                    <template v-if="exit.latency_ms && (exit.is_connected || exit.health_status === 'healthy')">
                      <span :class="getLatencyClass(exit.latency_ms)">
                        {{ exit.latency_ms }}ms
                      </span>
                      <div v-if="formatLatencyUpdated(exit.updated_at)" style="font-size:11px;color:var(--fg-4)">
                        {{ formatLatencyUpdated(exit.updated_at) }}
                      </div>
                    </template>
                    <span v-else style="color:var(--fg-3)">-</span>
                  </td>
                  <td>
                    <span class="pill" :class="getExitPillClass(exit)">
                      <span class="pdot"></span>
                      {{ getExitStatusIndicator(exit).label }}
                    </span>
                    <span v-if="catalogBadge(exit)" class="pill ml-1" :class="catalogBadge(exit).cls" :title="catalogBadge(exit).note">
                      <span class="pdot"></span>
                      {{ catalogBadge(exit).label }}
                    </span>
                  </td>
                  <td>
                    <div class="if-acts">
                      <AppTooltip text="Edit exit point">
                        <button type="button" @click="handleExitPointClick(exit)">
                          <PencilIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Delete exit point">
                        <button type="button" class="exit-del" @click="requestDeleteExits([exit])">
                          <TrashIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Pagination -->
          <div v-if="totalPages > 1" class="flex items-center justify-between" style="padding:14px 18px;border-top:1px solid var(--line)">
            <p style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
              Page {{ currentPage }} of {{ totalPages }}
            </p>
            <div class="flex items-center" style="gap:10px">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage <= 1"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': currentPage <= 1 }"
              >
                Previous
              </button>
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage >= totalPages"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': currentPage >= totalPages }"
              >
                Next
              </button>
            </div>
          </div>
      </div>

      <!-- Card View -->
      <div v-else-if="viewMode === 'cards' && sortedExits.length > 0">
        <!-- Card View Header with Pagination -->
        <div class="flex items-center justify-between mb-6">
          <div>
            <span class="ekg">[ EXIT POINTS ]</span>
            <p style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">{{ sortedExits.length }} exit point(s) total</p>
          </div>
          <div v-if="totalPages > 1" class="flex items-center" style="gap:10px">
            <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">{{ currentPage }} / {{ totalPages }}</span>
            <AppTooltip text="Previous page">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage <= 1"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': currentPage <= 1 }"
              >
                <ChevronLeftIcon class="h-5 w-5" />
              </button>
            </AppTooltip>
            <AppTooltip text="Next page">
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage >= totalPages"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': currentPage >= totalPages }"
              >
                <ChevronRightIcon class="h-5 w-5" />
              </button>
            </AppTooltip>
          </div>
        </div>

        <div class="if-cards">
          <div
            v-for="exit in paginatedExits"
            :key="`card-${exit.protocol}-${exit.id}`"
            class="if-card"
          >
            <div class="flex flex-1 flex-col w-full items-center">
              <!-- Protocol roundel -->
              <div class="if-ring" :style="{ background: exit.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : exit.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)' }">
                <ProtocolLogo v-if="exit.protocol === 'wireguard' || exit.protocol === 'openvpn'" :protocol="exit.protocol" size="lg" />
                <StrongSwanIcon v-else class="text-proto-ipsec" />
              </div>

              <!-- Exit Name -->
              <div class="nm flex items-center justify-center gap-1.5">
                {{ exit.exit_name }}
                <span v-if="exit.dns_only" class="inline-flex items-center rounded px-1.5 py-0.5 text-[10px] font-medium bg-info-100 text-info-700 dark:bg-info-900/30 dark:text-info-300">DNS</span>
              </div>

              <!-- Provider Interface -->
              <div class="agent">
                <GlobeAltIcon class="h-3 w-3" />
                {{ exit.interface_name || 'Not assigned' }}
              </div>

              <!-- ID -->
              <div class="agent" style="margin-top:6px">{{ exit.id }}</div>

              <!-- Protocol Tag -->
              <span class="ptag" :style="{
                color: exit.protocol === 'wireguard' ? '#88171A' : exit.protocol === 'openvpn' ? '#EA7E20' : '#2563EB',
                background: exit.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : exit.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)'
              }">
                {{ getProtocolDisplayName(exit.protocol) }}
              </span>

              <!-- Status -->
              <div class="stat">
                <span class="pill" :class="getExitPillClass(exit)">
                  <span class="pdot"></span>
                  {{ getExitStatusIndicator(exit).label }}
                </span>
                <span v-if="catalogBadge(exit)" class="pill ml-1" :class="catalogBadge(exit).cls" :title="catalogBadge(exit).note">
                  <span class="pdot"></span>
                  {{ catalogBadge(exit).label }}
                </span>
              </div>

              <!-- Location with Flag -->
              <div
                v-if="exit.country_code"
                class="flex items-center justify-center space-x-2 cursor-pointer rounded-md px-2 py-1 transition-colors hover:bg-surface-tertiary"
                style="margin-top:12px;font-size:12px;color:var(--fg-3);font-family:var(--mono)"
                @mouseenter="showTooltip($event, exit)"
                @mouseleave="hideTooltip"
              >
                <FlagIcon
                  :country-code="exit.country_code"
                  :country-name="getCountryName(exit.country_code)"
                  :show-tooltip="false"
                  size="md"
                />
                <span>{{ exit.city || getCountryName(exit.country_code) }}</span>
                <AppTooltip v-if="exit.geo_country_code" :text="`Geolocation databases place this exit in ${getCountryName(exit.geo_country_code)}; geo routing treats it as ${exit.geo_country_code}`">
                  <span class="geo-mismatch" data-test="geo-mismatch">Geo: {{ exit.geo_country_code }}</span>
                </AppTooltip>
              </div>
              <div v-else style="margin-top:12px;font-size:11px;color:var(--fg-4);font-family:var(--mono)">No location</div>

              <!-- Latency -->
              <div v-if="exit.latency_ms && (exit.is_connected || exit.health_status === 'healthy')" style="margin-top:10px">
                <span :class="getLatencyClass(exit.latency_ms)">{{ exit.latency_ms }}ms latency</span>
              </div>
            </div>

            <!-- Card Actions -->
            <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
              <AppTooltip text="Edit Exit Point">
                <button type="button" @click="handleExitPointClick(exit)">
                  <PencilIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
            </div>
          </div>
        </div>

        <!-- Pagination for Cards -->
        <div v-if="totalPages > 1" class="mt-6 flex items-center justify-center" style="gap:10px">
          <button
            @click="currentPage = Math.max(1, currentPage - 1)"
            :disabled="currentPage <= 1"
            class="btn btn-ghost btn-sm"
            :class="{ 'opacity-40 cursor-not-allowed': currentPage <= 1 }"
          >
            Previous
          </button>
          <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">Page {{ currentPage }} of {{ totalPages }}</span>
          <button
            @click="currentPage = Math.min(totalPages, currentPage + 1)"
            :disabled="currentPage >= totalPages"
            class="btn btn-ghost btn-sm"
            :class="{ 'opacity-40 cursor-not-allowed': currentPage >= totalPages }"
          >
            Next
          </button>
        </div>
      </div>

      <!-- Geo View - Full height container (always render when geo mode, has own loading/error) -->
      <div v-if="viewMode === 'geo'" class="mt-8 pb-12" style="min-height: 70vh;">
        <UnifiedGeoGraph
          mode="exits"
          :exits="sortedExits"
          title="Exit Points Geographic Distribution"
          subtitle="Geographic distribution of VPN exit points - Click on markers to edit"
          @exit-click="handleExitPointClick"
        />
      </div>

      <!-- History View -->
      <div v-if="viewMode === 'history'" class="mt-8 pb-12">
        <!-- History Filters -->
        <div class="mb-6 flex flex-col sm:flex-row sm:items-center gap-4">
          <!-- Active Filter Badge -->
          <div v-if="historyFilters.eventType" class="flex items-center gap-2">
            <span class="inline-flex items-center gap-x-1.5 rounded-full px-3 py-1.5 text-sm font-medium bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300">
              <span>Filtered: {{ historyEventTypeLabels[historyFilters.eventType] }}</span>
              <button @click="filterByEventType(historyFilters.eventType)" class="hover:text-[var(--teal)] hover:text-[var(--teal)]">
                <XMarkIcon class="h-4 w-4" />
              </button>
            </span>
          </div>

          <!-- Event Type Filter - Headless UI Dropdown -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="if-sel">
              {{ historyFilters.eventType ? historyEventTypeLabels[historyFilters.eventType] : 'All Events' }}
              <ChevronDownIcon aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="historyFilters.eventType = ''; loadHistory()" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ClockIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Events
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="historyFilters.eventType = 'health_change'; loadHistory()" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <HeartIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Health Changes
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="historyFilters.eventType = 'client_assignment'; loadHistory()" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <UserGroupIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Client Assignments
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="historyFilters.eventType = 'client_reroute'; loadHistory()" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ArrowPathRoundedSquareIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Client Reroutes
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Time Range Filter - Button Group -->
          <div class="flex rounded-lg bg-surface-tertiary p-1">
            <button
              v-for="range in historyTimeRanges"
              :key="range.value"
              @click="historyFilters.hours = range.value; loadHistory()"
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md transition-all duration-200',
                historyFilters.hours === range.value
                  ? 'bg-surface text-text shadow-sm'
                  : 'text-text-secondary hover:text-text'
              ]"
            >
              {{ range.label }}
            </button>
          </div>

          <!-- Spacer -->
          <div class="flex-1"></div>

          <!-- Refresh Button -->
          <button
            @click="loadHistory()"
            :disabled="historyLoading"
            class="btn btn-ghost btn-sm"
            :class="{ 'opacity-50 cursor-not-allowed': historyLoading }"
          >
            <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': historyLoading }" />
            Refresh
          </button>

          <!-- Export Button -->
          <button
            @click="exportHistoryToCSV"
            :disabled="historyData.length === 0"
            class="btn btn-ghost btn-sm"
            :class="{ 'opacity-50 cursor-not-allowed': historyData.length === 0 }"
          >
            <ArrowDownTrayIcon class="h-4 w-4" />
            Export CSV
          </button>
        </div>

        <!-- Stats Cards - Clickable to filter table -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
          <!-- Health Changes Card -->
          <AppTooltip text="Exit-Point Status Changes (healthy/unhealthy/offline)">
          <button
            @click="filterByEventType('health_change')"
            class="if-kpi text-left cursor-pointer"
            :style="historyFilters.eventType === 'health_change' ? 'border-color:var(--line-teal)' : ''"
          >
            <div class="top">
              <span class="l">Health Changes</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <HeartIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ historyStats.healthChanges }}</div>
            <div class="d">Click to filter</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--ok-fg),transparent)"></div>
          </button>
          </AppTooltip>

          <!-- Client Reroutes Card -->
          <AppTooltip text="Clients rerouted to different exit (when old exit became unhealthy)">
          <button
            @click="filterByEventType('client_reroute')"
            class="if-kpi text-left cursor-pointer"
            :style="historyFilters.eventType === 'client_reroute' ? 'border-color:var(--line-teal)' : ''"
          >
            <div class="top">
              <span class="l">Client Reroutes</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <ArrowPathRoundedSquareIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ historyStats.reroutes }}</div>
            <div class="d">Click to filter</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </button>
          </AppTooltip>

          <!-- Client Assignments Card -->
          <AppTooltip text="First-time client assignments to an exit point">
          <button
            @click="filterByEventType('client_assignment')"
            class="if-kpi text-left cursor-pointer"
            :style="historyFilters.eventType === 'client_assignment' ? 'border-color:var(--line-teal)' : ''"
          >
            <div class="top">
              <span class="l">Initial Assignments</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <UserGroupIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ historyStats.assignments }}</div>
            <div class="d">Click to filter</div>
            <div class="accent" style="background:linear-gradient(90deg,#6366F1,transparent)"></div>
          </button>
          </AppTooltip>
        </div>

        <!-- Loading State -->
        <div v-if="historyLoading" class="card p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
          <p class="mt-2 text-sm text-text-secondary">Loading history...</p>
        </div>

        <!-- Error State -->
        <div v-else-if="historyError" class="card p-12 text-center">
          <p class="text-sm text-error-600 dark:text-error-400">{{ historyError }}</p>
          <button
            @click="loadHistory()"
            class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-500"
          >
            <ArrowPathIcon class="h-4 w-4" />
            Retry
          </button>
        </div>

        <!-- History Table -->
        <div v-else-if="sortedHistoryData.length > 0" class="if-table panel" style="margin:0">
          <div class="ph">
            <span class="hl"><span class="gi"><ClockIcon /></span> History Entries</span>
            <div class="flex items-center" style="gap:12px">
              <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ historyTotalCount }} total entries</span>
              <template v-if="historyTotalPages > 1">
                <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ historyCurrentPage }} / {{ historyTotalPages }}</span>
                <button
                  @click="historyPreviousPage"
                  :disabled="historyCurrentPage <= 1"
                  class="btn btn-ghost btn-sm"
                  :class="{ 'opacity-40 cursor-not-allowed': historyCurrentPage <= 1 }"
                >
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                <button
                  @click="historyNextPage"
                  :disabled="historyCurrentPage >= historyTotalPages"
                  class="btn btn-ghost btn-sm"
                  :class="{ 'opacity-40 cursor-not-allowed': historyCurrentPage >= historyTotalPages }"
                >
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </template>
            </div>
          </div>

          <div class="overflow-x-auto">
            <table class="tbl">
              <thead>
                <tr>
                  <th>
                    <button @click="sortHistoryBy('created_at')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Timestamp
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="historySortColumn === 'created_at' && historySortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="historySortColumn === 'created_at' && historySortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortHistoryBy('event_type')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Event
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="historySortColumn === 'event_type' && historySortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="historySortColumn === 'event_type' && historySortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>Exit Point</th>
                  <th>Summary</th>
                  <th>
                    <button @click="sortHistoryBy('latency_ms')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Latency
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="historySortColumn === 'latency_ms' && historySortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="historySortColumn === 'latency_ms' && historySortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="entry in sortedHistoryData" :key="entry.id" class="hover:bg-surface-secondary transition-colors">
                  <td>
                    <div class="flex flex-col">
                      <span style="color:var(--fg);font-weight:500">{{ formatHistoryDate(entry.created_at) }}</span>
                      <span class="ip">{{ formatHistoryTime(entry.created_at) }}</span>
                    </div>
                  </td>
                  <td>
                    <span :class="[
                      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ring-1 ring-inset',
                      getHealthChangeBadgeClass(entry)
                    ]">
                      {{ formatHealthChangeLabel(entry) }}
                    </span>
                  </td>
                  <td>
                    <div class="flex items-center space-x-2">
                      <FlagIcon v-if="entry.exit_country" :country-code="entry.exit_country" size="lg" :show-tooltip="true" />
                      <div class="flex flex-col">
                        <span style="color:var(--fg);font-weight:500">{{ entry.exit_peer_name || entry.peer_name || '-' }}</span>
                        <span v-if="entry.exit_endpoint" class="ip">{{ entry.exit_endpoint }}</span>
                      </div>
                    </div>
                  </td>
                  <td>
                    <!-- Status transition for health changes -->
                    <div v-if="entry.event_type === 'health_change' && (entry.old_status || entry.new_status)" class="flex items-center gap-2">
                      <span style="color:var(--fg-3)">{{ entry.old_status || 'unknown' }}</span>
                      <ArrowsRightLeftIcon class="h-4 w-4" style="color:var(--fg-4)" />
                      <span :class="[
                        'font-medium',
                        entry.new_status === 'healthy' || entry.new_status === 'connected' ? 'text-success-600 dark:text-success-400' :
                        entry.new_status === 'degraded' ? 'text-warning-600 dark:text-warning-400' :
                        entry.new_status === 'unhealthy' ? 'text-warning-600 dark:text-warning-400' :
                        entry.new_status === 'offline' ? 'text-error-600 dark:text-error-400' :
                        'text-text-secondary'
                      ]">{{ entry.new_status || 'unknown' }}</span>
                    </div>
                    <!-- Trigger for other events -->
                    <span v-else-if="entry.trigger_reason" :class="[
                      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ring-1 ring-inset',
                      getTriggerBadgeClass(entry.trigger_reason)
                    ]">
                      {{ formatTrigger(entry.trigger_reason) }}
                    </span>
                    <span v-else style="color:var(--fg-4)">-</span>
                  </td>
                  <td>
                    <div v-if="entry.latency_ms && entry.latency_ms > 0" class="flex items-center gap-1.5">
                      <span :class="getLatencyClass(entry.latency_ms)" class="font-mono">
                        {{ entry.latency_ms.toFixed(1) }} ms
                      </span>
                      <div class="w-16 h-1.5 bg-surface-tertiary rounded-full overflow-hidden">
                        <div
                          :class="getLatencyBarClass(entry.latency_ms)"
                          class="h-full rounded-full transition-all"
                          :style="{ width: Math.min(100, (entry.latency_ms / 300) * 100) + '%' }"
                        ></div>
                      </div>
                    </div>
                    <span v-else style="color:var(--fg-4)">-</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Empty State -->
        <div v-else class="card p-12 text-center">
          <ClockIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No events</h3>
          <p class="mt-1 text-sm text-text-secondary">Health changes and routing events will appear here.</p>
        </div>
      </div>

      <!-- Empty State - Only for table/cards (not geo or history which have their own empty states) -->
      <div v-else-if="viewMode !== 'geo' && viewMode !== 'history' && sortedExits.length === 0" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <GlobeAltIcon class="mx-auto h-12 w-12 text-text-tertiary" />
            <h3 class="mt-2 text-sm font-semibold text-text">No exit points found</h3>
            <p class="mt-1 text-sm text-text-secondary">No VPN exit points match your current filters.</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Geolocation Tooltip with Map -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />

    <!-- WireGuard Exit Point Edit Modal — shared with /vpn/wireguard/peers/exitpoints
         so the unified view and the protocol-specific view present an
         identical surface (fields, validations, payload). The peer object
         is loaded fresh from /api/v1/peers in openWgEditModal so the modal
         has every field it expects (peer_type, user_id, allowed_ips,
         server/peer networks, dns_only, etc.). -->
    <WireGuardPeerEditModal
      :open="showWgEditModal"
      :peer="editingWgPeer"
      :interface-role="editingWgInterfaceRole"
      @close="closeWgEditModal"
      @updated="handleWgPeerUpdated"
    />

    <!-- OpenVPN Exit Point Edit Modal -->
    <AddExitModal
      v-if="showOvpnEditModal && editingOvpnProvider"
      :provider="editingOvpnProvider"
      :exit="editingOvpnExit"
      @close="showOvpnEditModal = false; editingOvpnExit = null; editingOvpnProvider = null"
      @updated="handleOvpnExitUpdated"
    />

    <!-- Add Exit Point Modals -->
    <AddWireGuardExitModal
      v-if="showAddWgModal"
      :open="showAddWgModal"
      :interfaces="wgInterfaces"
      @close="showAddWgModal = false"
      @created="handleExitCreated"
    />

    <AddExitModal
      v-if="showAddOvpnModal"
      @close="showAddOvpnModal = false"
      @created="handleExitCreated"
    />

    <AddIPSecExitModal
      v-if="showAddIPSecModal"
      :open="showAddIPSecModal"
      @close="showAddIPSecModal = false"
      @created="handleExitCreated"
    />


    <!-- Bulk ZIP import dialog -->
    <BulkImportExitsModal
      v-if="showBulkImport"
      :open="showBulkImport"
      :interfaces="bulkProviderInterfaces"
      @close="showBulkImport = false"
      @imported="handleExitCreated"
    />

    <!-- Delete confirmation. The delete itself is agent-first (namespace +
         routing torn down on the agent before the DB row is removed). -->
    <ConfirmationModal
      :is-open="showDeleteConfirm"
      title="Delete exit point"
      :message="deleteConfirmMessage"
      :confirm-text="deleting ? 'Deleting…' : 'Delete'"
      cancel-text="Cancel"
      variant="danger"
      @confirm="confirmDeleteExits"
      @cancel="showDeleteConfirm = false"
    />
  </div>
</template>

<script setup>
import { ref, reactive, toRef, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import UnifiedGeoGraph from '@/components/unified/UnifiedGeoGraph.vue'
import AddExitModal from '@/components/openvpn-overlay/AddExitModal.vue'
import { useToast } from '@/composables/useToast'
import {
  GlobeAltIcon,
  ArrowPathIcon,
  MagnifyingGlassIcon,
  SignalIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  MapPinIcon,
  TableCellsIcon,
  Squares2X2Icon,
  MapIcon,
  XMarkIcon,
  PencilIcon,
  TrashIcon,
  UsersIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ClockIcon,
  ArrowsRightLeftIcon,
  BoltIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  HeartIcon,
  ArrowPathRoundedSquareIcon,
  UserGroupIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  PlusIcon,
  ServerStackIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import AddWireGuardExitModal from '@/components/peers/AddWireGuardExitModal.vue'
import WireGuardPeerEditModal from '@/components/peers/WireGuardPeerEditModal.vue'
import AddIPSecExitModal from '@/components/ipsec/AddIPSecExitModal.vue'
import BulkImportExitsModal from '@/components/unified/BulkImportExitsModal.vue'
import { formatDistanceToNow, parseISO, format } from 'date-fns'
import unifiedVpnApi from '@/services/unifiedVpnApi'
import { apiRequest } from '@/config/api'
import { getInterfaces } from '@/services/interfacesApi'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'
import * as overlayApi from '@/services/overlayApi'
import { deleteIPSecOverlayExit } from '@/services/ipsecApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'

// Router and Toast
const router = useRouter()
const { showToast } = useToast()

// Edit modal state for WireGuard.
// editingWgPeer holds the FULL peer record fetched from /api/v1/peers so the
// shared WireGuardPeerEditModal sees the same field shape PeersView gives it.
// editingWgInterfaceRole is forwarded to the modal so role-aware sections
// (overlay_clients vs overlay_providers vs routing) render correctly.
const showWgEditModal = ref(false)
const editingWgPeer = ref(null)
const editingWgInterfaceRole = ref('')

// Edit modal state for OpenVPN
const showOvpnEditModal = ref(false)
const editingOvpnExit = ref(null)
const editingOvpnProvider = ref(null)

// Add exit point modal state
const showAddWgModal = ref(false)
const showAddOvpnModal = ref(false)
const showAddIPSecModal = ref(false)
const showBulkImport = ref(false)
const bulkProviderInterfaces = ref([])
const wgInterfaces = ref([])
const wgUsers = ref([])

async function openAddWireGuardExit() {
  try {
    const [ifaceData, userData] = await Promise.all([
      getInterfaces(),
      apiRequest('/api/v1/users')
    ])
    const ifaces = Array.isArray(ifaceData) ? ifaceData : (ifaceData.interfaces || [])
    wgInterfaces.value = ifaces.filter(i => i.interface_role === 'overlay_providers')
    wgUsers.value = userData.users || []
  } catch (error) {
    console.error('Failed to load WireGuard data:', error)
  }
  showAddWgModal.value = true
}

function openAddOpenVPNExit() {
  showAddOvpnModal.value = true
}

function openAddIPSecExit() {
  showAddIPSecModal.value = true
}

async function openBulkImport() {
  try {
    // Unified source -> provider interfaces across ALL protocols (WG/OpenVPN/IPSec),
    // each carrying `protocol` and `agent_id` (the WG-only /api/v1/interfaces lacks both).
    const ifaceData = await unifiedVpnApi.listInterfaces()
    const ifaces = Array.isArray(ifaceData) ? ifaceData : (ifaceData.interfaces || ifaceData.data || [])
    bulkProviderInterfaces.value = ifaces.filter(i => i.interface_role === 'overlay_providers')
  } catch (error) {
    console.error('Failed to load provider interfaces for bulk import:', error)
    bulkProviderInterfaces.value = []
  }
  showBulkImport.value = true
}

function handleExitCreated() {
  showAddWgModal.value = false
  showAddOvpnModal.value = false
  showAddIPSecModal.value = false
  fetchExitPoints()
}

// Country name mapping
const countryNames = {
  AT: 'Austria', AU: 'Australia', BE: 'Belgium', BR: 'Brazil', CA: 'Canada',
  CH: 'Switzerland', CZ: 'Czech Republic', DE: 'Germany', DK: 'Denmark',
  ES: 'Spain', FI: 'Finland', FR: 'France', GB: 'United Kingdom', GR: 'Greece',
  HK: 'Hong Kong', HU: 'Hungary', IE: 'Ireland', IL: 'Israel', IN: 'India',
  IT: 'Italy', JP: 'Japan', KR: 'South Korea', MX: 'Mexico', NL: 'Netherlands',
  NO: 'Norway', NZ: 'New Zealand', PL: 'Poland', PT: 'Portugal', RO: 'Romania',
  RU: 'Russia', SE: 'Sweden', SG: 'Singapore', TR: 'Turkey', TW: 'Taiwan',
  UA: 'Ukraine', US: 'United States', ZA: 'South Africa'
}

// State
const loading = ref(false)
const error = ref(null)
const exits = ref([])
const currentPage = ref(1)
const pageSize = ref(20)
const totalItems = ref(0)
const viewMode = ref('table')
const stats = ref({
  healthy_exits: 0,
  countries_count: 0,
  wireguard_count: 0,
  openvpn_count: 0,
  ipsec_count: 0
})

// History state
const historyLoading = ref(false)
const historyError = ref('')
const historyData = ref([])
const historyTotalCount = ref(0)
const historyCurrentPage = ref(1)
const historyPageSize = ref(50)
const historyStatsFromApi = ref(null)
const historyFilters = ref({
  eventType: '',
  hours: '24'
})
const historySortColumn = ref('created_at')
const historySortOrder = ref('desc')

const historyTimeRanges = [
  { label: '1h', value: '1' },
  { label: '24h', value: '24' },
  { label: '7d', value: '168' },
  { label: '30d', value: '720' }
]

const historyEventTypeLabels = {
  'health_change': 'Health Changes',
  'client_assignment': 'Client Assignments',
  'client_reroute': 'Client Reroutes'
}

// Tooltip state for geolocation hover
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

// Stats stabilization - only update if stable for 3 seconds
const pendingStats = ref(null)
const statsStabilizeTimer = ref(null)
const STATS_STABILIZE_DELAY = 3000 // 3 seconds

// Sorting
const sortColumn = ref('exit_name')
const sortOrder = ref('asc')

// Filters
const filters = reactive({
  interface_name: null,
  protocol: null,
  health_status: null,
  search: ''
})

// The protocol KPI cards drive the same filters.protocol as the toolbar dropdown.
// No onChange: the filters.protocol watcher below already rewinds the page and
// refetches.
const { statCard } = useStatCardFilter(toRef(filters, 'protocol'), { allValue: null })

// Computed - use atomic stats from backend to prevent flapping
// Stat cards derive from the fully-filtered display list (sortedExits) so they
// update live with the protocol / health / interface / search filters. page_size
// is 1000 (all exits loaded), so these client-side counts are accurate. (The
// backend atomic `stats` is filter-independent and only used to seed the initial
// non-flapping totals; the cards must track the current filter.)
// Overlay exits carry their live state in health_status / network_namespace, NOT
// in is_connected (the agent does not maintain is_connected for overlay-provider
// peers, so it stays false even while the exit is up & handshaking -- e.g. all of
// agent-privycs-us's exits). Count "healthy" by health_status so those exits are
// not dropped from the donut/card.
const healthyCount = computed(() =>
  sortedExits.value.filter(e => e.health_status === 'healthy').length
)
const countriesCount = computed(() =>
  new Set(sortedExits.value.map(e => e.country_code).filter(Boolean)).size
)
const wireguardCount = computed(() => sortedExits.value.filter(e => e.protocol === 'wireguard').length)
const openvpnCount = computed(() => sortedExits.value.filter(e => e.protocol === 'openvpn').length)
const ipsecCount = computed(() => sortedExits.value.filter(e => e.protocol === 'ipsec').length)
// Donut + "Healthy" card reflect the filtered set.
const totalExits = computed(() => sortedExits.value.length)
const healthPercent = computed(() => {
  const total = totalExits.value
  return total > 0 ? Math.min(100, (healthyCount.value / total) * 100) : 0
})

// Unique interface names from loaded exits for the interface filter dropdown
const uniqueInterfaceNames = computed(() => {
  const names = new Set()
  exits.value.forEach(e => { if (e.interface_name) names.add(e.interface_name) })
  return [...names].sort((a, b) => String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true }))
})

const interfaceLabel = computed(() => {
  return filters.interface_name || 'All Interfaces'
})

const protocolLabel = computed(() => {
  if (!filters.protocol) return 'All Protocols'
  if (filters.protocol === 'wireguard') return 'WireGuard'
  if (filters.protocol === 'openvpn') return 'OpenVPN'
  if (filters.protocol === 'ipsec') return 'IPSec'
  return 'All Protocols'
})

const healthLabel = computed(() => {
  if (!filters.health_status) return 'All Status'
  const labels = { online: 'Online', degraded: 'Degraded', offline: 'Offline' }
  return labels[filters.health_status] || filters.health_status
})

// Sorted exits (with client-side interface filter)
const sortedExits = computed(() => {
  let data = exits.value
  if (filters.interface_name) {
    data = data.filter(e => e.interface_name === filters.interface_name)
  }

  if (!sortColumn.value || !sortOrder.value) {
    return data
  }

  return [...data].sort((a, b) => {
    let aVal = a[sortColumn.value]
    let bVal = b[sortColumn.value]

    if (aVal == null) aVal = ''
    if (bVal == null) bVal = ''

    if (typeof aVal === 'boolean') aVal = aVal ? 1 : 0
    if (typeof bVal === 'boolean') bVal = bVal ? 1 : 0

    if (typeof aVal === 'string') aVal = aVal.toLowerCase()
    if (typeof bVal === 'string') bVal = bVal.toLowerCase()

    if (aVal < bVal) return sortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return sortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

// Paginated exits
const totalPages = computed(() => Math.ceil(sortedExits.value.length / pageSize.value))
const paginatedExits = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return sortedExits.value.slice(start, end)
})

// Methods
const sortBy = (column) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const getCountryName = (code) => {
  return countryNames[code?.toUpperCase()] || code
}

const getLatencyClass = (latency) => {
  if (latency < 50) return 'text-success-600 dark:text-success-400 text-sm font-medium'
  if (latency < 150) return 'text-warning-600 dark:text-warning-400 text-sm font-medium'
  return 'text-error-600 dark:text-error-400 text-sm font-medium'
}

// Get consistent exit status indicator (fixes latency/status inconsistency)
const getExitStatusIndicator = (exit) => {
  // Priority: is_connected > health_status > default
  if (exit.is_connected) {
    return {
      label: 'Online',
      dotClass: 'bg-success-500 animate-pulse',
      textClass: 'text-success-600 dark:text-success-400'
    }
  }

  if (exit.health_status === 'healthy') {
    return {
      label: 'Healthy',
      dotClass: 'bg-success-500',
      textClass: 'text-success-600 dark:text-success-400'
    }
  }

  if (exit.health_status === 'unhealthy' || exit.health_status === 'degraded') {
    return {
      label: exit.health_status === 'degraded' ? 'Degraded' : 'Unhealthy',
      dotClass: 'bg-warning-500',
      textClass: 'text-warning-600 dark:text-warning-400'
    }
  }

  // Default: Offline
  return {
    label: 'Offline',
    dotClass: 'bg-border-secondary',
    textClass: 'text-text-secondary'
  }
}

// Get exit status badge classes (for card view - matches connections view pattern)
const getExitStatusBadge = (exit) => {
  if (exit.is_connected) {
    return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-900/30 dark:text-success-400 dark:ring-success-500/30'
  }
  if (exit.health_status === 'healthy') {
    return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-900/30 dark:text-success-400 dark:ring-success-500/30'
  }
  if (exit.health_status === 'unhealthy' || exit.health_status === 'degraded') {
    return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/30 dark:text-warning-400 dark:ring-warning-500/30'
  }
  return 'bg-surface-secondary text-text-secondary ring-border/10 dark:bg-surface-secondary/30 dark:text-text-tertiary dark:ring-border-secondary/30'
}

// Map exit status to a console .pill modifier class (on/warn/off)
// Provider server catalog results (only exits of interfaces with a catalog
// selected have one). Keyed by agent + exit name; 'ok' shows no badge unless
// the provider published a status message for the server.
const catalogStatus = ref({})
const CATALOG_BADGES = {
  endpoint_updated: { label: 'Address updated', cls: 'on' },
  endpoint_changed: { label: 'Address changed', cls: 'warn' },
  server_inactive: { label: 'Server deactivated', cls: 'warn' },
  server_gone: { label: 'Server removed', cls: 'off' },
  identity_mismatch: { label: 'Wrong exit server', cls: 'warn' },
  exit_ip_listed: { label: 'Exit IP blocklisted', cls: 'warn' },
  key_unregistered: { label: 'Key not in any account', cls: 'warn' },
  address_mismatch: { label: 'Wrong tunnel address', cls: 'warn' },
  address_updated: { label: 'Address corrected', cls: 'on' }
}
const NOTICE_BADGE = { label: 'Provider notice', cls: 'warn' }
const loadCatalogStatus = async () => {
  try {
    const res = await apiRequest('/api/v1/overlay/providers/catalog-status')
    const map = {}
    for (const s of res?.exits || []) map[`${s.agent_id}|${s.exit_name}`] = s
    catalogStatus.value = map
  } catch (e) {
    // Optional information: the list stays usable without it.
  }
}
const catalogBadge = (exit) => {
  if (exit.protocol && exit.protocol !== 'wireguard') return null
  const s = catalogStatus.value[`${exit.agent_id}|${exit.exit_name}`]
  if (!s) return null
  // A current server can still carry a provider status message (maintenance).
  const b = CATALOG_BADGES[s.catalog_status] ||
    ((s.catalog_note || '').includes('provider notice:') ? NOTICE_BADGE : null)
  return b ? { ...b, note: s.catalog_note } : null
}

const getExitPillClass = (exit) => {
  if (exit.is_connected) return 'on'
  if (exit.health_status === 'healthy') return 'on'
  if (exit.health_status === 'unhealthy' || exit.health_status === 'degraded') return 'warn'
  return 'off'
}

// Get protocol display name
const getProtocolDisplayName = (protocol) => {
  switch (protocol) {
    case 'wireguard':
      return 'WireGuard'
    case 'openvpn':
      return 'OpenVPN'
    case 'ipsec':
      return 'IPSec'
    default:
      return protocol || 'Unknown'
  }
}

// Format endpoint - abbreviate IPv6
const formatEndpoint = (endpoint) => {
  if (!endpoint) return '-'

  let ip = endpoint
  let port = ''

  // Check for IPv6 with port [ip]:port
  const ipv6Match = endpoint.match(/^\[([^\]]+)\]:(\d+)$/)
  if (ipv6Match) {
    ip = ipv6Match[1]
    port = ipv6Match[2]
  } else {
    // Check for IPv4 with port ip:port
    const parts = endpoint.split(':')
    if (parts.length === 2 && !endpoint.includes('::')) {
      ip = parts[0]
      port = parts[1]
    }
  }

  // Abbreviate IPv6 addresses
  if (ip.includes(':')) {
    const segments = ip.split(':')
    if (segments.length > 4) {
      ip = `${segments[0]}:${segments[1]}::${segments[segments.length - 2]}:${segments[segments.length - 1]}`
    }
  }

  return port ? `${ip}:${port}` : ip
}

// Country code to approximate coordinates mapping (for map display)
const countryCoordinates = {
  US: [-95.7, 37.1], GB: [-1.5, 53.0], DE: [10.4, 51.2], FR: [2.2, 46.2],
  NL: [5.3, 52.1], CH: [8.2, 46.8], SE: [15.0, 62.0], NO: [8.5, 61.0],
  CA: [-106.3, 56.1], AU: [133.8, -25.3], JP: [138.3, 36.2], SG: [103.8, 1.4],
  HK: [114.2, 22.3], BR: [-51.9, -14.2], MX: [-102.6, 23.6], IN: [78.9, 20.6],
  KR: [127.8, 35.9], ES: [-3.7, 40.5], IT: [12.6, 41.9], PL: [19.1, 51.9],
  AT: [14.6, 47.5], BE: [4.5, 50.5], FI: [25.7, 61.9], DK: [9.5, 56.3],
  IE: [-7.7, 53.4], PT: [-8.2, 39.4], CZ: [15.5, 49.8], RO: [24.9, 45.9],
  HU: [19.5, 47.2], GR: [22.0, 39.1], TW: [121.0, 23.7], NZ: [174.9, -41.3],
  ZA: [22.9, -30.6], AR: [-63.6, -38.4], CL: [-71.5, -35.7], CO: [-74.3, 4.6],
  TR: [32.9, 39.1], RU: [37.6, 55.8], UA: [31.2, 48.4], IL: [34.9, 31.0]
}

// Geolocation tooltip handlers
const showTooltip = (event, exit) => {
  if (!exit.country_code) return

  // Get coordinates from country code for map display
  const coords = countryCoordinates[exit.country_code?.toUpperCase()]
  const longitude = coords ? coords[0] : null
  const latitude = coords ? coords[1] : null

  // Build geo data from exit properties
  tooltipGeoData.value = {
    ip: exit.endpoint || '',
    country_code: exit.country_code,
    country: getCountryName(exit.country_code),
    city: exit.city || '',
    region: '',
    organization: exit.interface_name || '',
    latitude: latitude,
    longitude: longitude
  }
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

// Handle click on exit point row or geo node — route to the right edit
// affordance for the protocol. WireGuard and OpenVPN have inline edit
// modals; IPSec connections live behind their own dedicated page (separate
// API surface, different field shape, no dns_only column on the unified
// view) so we navigate the user there with a highlight query param the
// IPSec page uses to scroll-to and ring the row.
const handleExitPointClick = (item) => {
  if (item.protocol === 'wireguard') {
    openWgEditModal(item)
  } else if (item.protocol === 'openvpn') {
    openOvpnEditModal(item)
  } else if (item.protocol === 'ipsec') {
    openIPSecEditTarget(item)
  } else {
    console.warn('[UnifiedExitPointsView] Unknown protocol:', item.protocol)
  }
}

// Navigate to the IPSec exit-points tab with the clicked connection
// highlighted. A toast tells the user we're handing off to the
// protocol-specific page so they don't think the click was a no-op.
const openIPSecEditTarget = (item) => {
  let connId = item.original_id
  if (!connId && typeof item.id === 'string') {
    const match = item.id.match(/(?:ipsec|conn)-(\d+)/)
    if (match) connId = parseInt(match[1], 10)
  }
  if (!connId && (typeof item.id === 'number' || typeof item.id === 'string')) {
    connId = item.id
  }
  showToast('Opening IPSec connection in the IPSec page...', 'info')
  router.push({
    name: 'IPSecClients',
    params: { tab: 'exitpoints' },
    query: connId != null ? { highlight: String(connId) } : undefined
  })
}

// Pull a numeric id out of an exit-like item, regardless of which surface
// it came from. The unified table row delivers `id` as a numeric string
// ("1452804"), the geo-graph node delivers a prefixed string
// ("peer-1452804" / "ovpn-5"), and a few callers pass `original_id` as a
// raw number. Returns 0 (falsy) when nothing valid was found, so callers
// can treat the absence as an error path.
const extractNumericId = (item, prefixRegex) => {
  if (!item) return 0
  if (typeof item.original_id === 'number' && item.original_id > 0) {
    return item.original_id
  }
  const raw = item.id
  if (typeof raw === 'number' && raw > 0) {
    return raw
  }
  if (typeof raw === 'string' && raw.length > 0) {
    if (prefixRegex) {
      const match = raw.match(prefixRegex)
      if (match) {
        const parsed = parseInt(match[1], 10)
        if (!isNaN(parsed) && parsed > 0) return parsed
      }
    }
    // Fall through: bare numeric string from /api/v1/vpn/exits.
    const parsed = parseInt(raw, 10)
    if (!isNaN(parsed) && parsed > 0 && String(parsed) === raw) {
      return parsed
    }
  }
  return 0
}

// Open WireGuard peer edit modal.
// We fetch the full peer record from /api/v1/peers (same source PeersView uses)
// so the shared WireGuardPeerEditModal receives a peer object with all the
// fields it needs: peer_type, user_id, allowed_ips, peer_networks,
// server_networks, persistent_keepalive, interface_role, dns_only, etc.
const openWgEditModal = async (item) => {
  try {
    // Extract numeric peer ID. Three input shapes converge here:
    //   - geo-graph nodes  → id = "peer-1452804" or "wg-1452804"
    //   - geo-graph nodes  → original_id = 1452804 (number)
    //   - /api/v1/vpn/exits rows → id = "1452804" (numeric string, no prefix)
    // The plain numeric-string case is what trips the regex if it tries to
    // match a prefix that isn't there, so we fall through to integer parsing.
    const peerId = extractNumericId(item, /(?:peer|wg)-(\d+)/)
    if (!peerId) {
      console.warn('[UnifiedExitPointsView] Could not determine peer ID for', item)
      showToast('Failed to identify peer', 'error')
      return
    }

    // Fetch the full peer record from the per-id endpoint. This avoids the
    // O(N) full-list scan and returns the same field shape the shared modal
    // expects (peer_type, user_id, allowed_ips array, peer/server_networks,
    // persistent_keepalive, interface_role, dns_only, etc.).
    const fullPeer = await apiRequest(`/api/v1/peers/${peerId}`)

    if (!fullPeer || typeof fullPeer !== 'object' || !fullPeer.id) {
      console.warn('[UnifiedExitPointsView] Peer not found:', peerId)
      showToast('Peer not found', 'error')
      return
    }

    // country_code lives in the unified exits view (from geolocation), not
    // on wireguard_peers. Enrich the peer with it so the shared modal's
    // country chip can render. Falls back to the geo node from the map
    // click when the row isn't in the current page.
    const matchingExit = exits.value.find(e =>
      e.protocol === 'wireguard' && (e.id === peerId || e.peer_id === peerId)
    )
    const countryCode = matchingExit?.country_code || item?.geoData?.country_code
    if (countryCode) {
      fullPeer.country_code = countryCode
    }

    editingWgPeer.value = fullPeer
    editingWgInterfaceRole.value = fullPeer.interface_role || ''
    showWgEditModal.value = true
  } catch (err) {
    console.error('[UnifiedExitPointsView] Failed to open edit modal:', err)
    showToast('Failed to load peer data', 'error')
  }
}

// Shared modal emits 'updated' after a successful PUT and shows its own
// success toast — we just need to refresh the exit-point list so the badge
// (and any sorted/filtered position) reflects the new dns_only state.
const handleWgPeerUpdated = () => {
  fetchExitPoints()
}

// Close WireGuard edit modal
const closeWgEditModal = () => {
  showWgEditModal.value = false
  editingWgPeer.value = null
  editingWgInterfaceRole.value = ''
}

// Open OpenVPN exit edit modal
const openOvpnEditModal = async (item) => {
  try {
    // Same ID extractor as the WireGuard branch — handles geo-graph nodes
    // (`ovpn-5` / numeric `original_id`) and unified-list rows (numeric
    // string `"5"`). The earlier version required `item.provider_id` to
    // be present on the row, but `/api/v1/vpn/exits` does not expose it,
    // so we look it up server-side from the exit record below.
    const exitId = extractNumericId(item, /ovpn-(\d+)/)
    if (!exitId) {
      console.error('[UnifiedExitPointsView] Could not determine exit ID for:', item)
      showToast('Failed to identify exit point', 'error')
      return
    }

    // Fetch the full exit record by ID — this is the canonical source for
    // the provider linkage (`provider_id`) plus all the fields the editor
    // modal needs (config_blob, dns_only, etc.).
    const exit = await openvpnOverlayApi.getExit(exitId)
    if (!exit || !exit.id) {
      console.error('[UnifiedExitPointsView] Exit not found:', exitId)
      showToast('Exit point not found', 'error')
      return
    }

    // Resolve the provider for the modal. Prefer the exit's reported
    // provider_id; fall back to scanning all providers if the exit row
    // was created before that field was populated (defensive only).
    let provider = null
    if (exit.provider_id) {
      try {
        provider = await openvpnOverlayApi.getProvider(exit.provider_id)
      } catch {
        provider = null
      }
    }
    if (!provider) {
      const providersResponse = await openvpnOverlayApi.getProviders()
      const providers = providersResponse.providers || []
      provider = providers.find(p => p.id === exit.provider_id) || null
    }
    if (!provider) {
      console.error('[UnifiedExitPointsView] Provider not found for exit:', exitId)
      showToast('OpenVPN provider not found for this exit', 'error')
      return
    }

    editingOvpnProvider.value = provider
    editingOvpnExit.value = exit
    showOvpnEditModal.value = true
  } catch (err) {
    console.error('[UnifiedExitPointsView] Failed to fetch exit:', err)
    showToast('Failed to load exit point data', 'error')
  }
}

// Handle OpenVPN exit updated
const handleOvpnExitUpdated = () => {
  showOvpnEditModal.value = false
  editingOvpnExit.value = null
  editingOvpnProvider.value = null
  showToast('Exit point updated successfully', 'success')
  fetchExitPoints()
}

// Stabilized stats update - waits for stats to be stable before displaying
const updateStatsWithStabilization = (newStats) => {
  // Clear existing timer
  if (statsStabilizeTimer.value) {
    clearTimeout(statsStabilizeTimer.value)
  }

  // Check if stats are the same as pending (stable)
  if (pendingStats.value &&
      pendingStats.value.healthy_exits === newStats.healthy_exits &&
      pendingStats.value.countries_count === newStats.countries_count &&
      pendingStats.value.openvpn_count === newStats.openvpn_count) {
    // Stats are stable - apply immediately
    stats.value = newStats
    pendingStats.value = null
    return
  }

  // New stats value - wait for stabilization
  pendingStats.value = newStats

  // Set timer to apply stats after delay if they remain stable
  statsStabilizeTimer.value = setTimeout(() => {
    if (pendingStats.value) {
      stats.value = pendingStats.value
      pendingStats.value = null
    }
  }, STATS_STABILIZE_DELAY)
}

const fetchExitPoints = async () => {
  loading.value = true
  error.value = null
  try {
    const params = {
      page: 1,
      page_size: 1000 // Fetch all for client-side sorting
    }
    if (filters.protocol) params.protocol = filters.protocol
    // health_status filter applied client-side (matches display logic: online/degraded/offline)
    if (filters.search) params.search = filters.search

    const response = await unifiedVpnApi.listExitPoints(params)
    let allExits = response.exits || []
    loadCatalogStatus()

    // Client-side status filter matching the table display logic
    if (filters.health_status) {
      allExits = allExits.filter(exit => {
        const status = getExitStatusIndicator(exit)
        return status.label.toLowerCase() === filters.health_status
      })
    }

    exits.value = allExits
    totalItems.value = response.total || 0

    // Use atomic stats from backend with stabilization to prevent flapping
    if (response.stats) {
      const newStats = {
        healthy_exits: response.stats.healthy_exits || 0,
        countries_count: response.stats.countries_count || 0,
        wireguard_count: response.stats.wireguard_count || 0,
        openvpn_count: response.stats.openvpn_count || 0,
        ipsec_count: response.stats.ipsec_count || 0
      }

      // First load - apply immediately
      if (stats.value.healthy_exits === 0 && stats.value.countries_count === 0) {
        stats.value = newStats
      } else {
        // Subsequent loads - use stabilization
        updateStatsWithStabilization(newStats)
      }
    }
  } catch (err) {
    console.error('Failed to fetch exit points:', err)
    error.value = err.message || 'Failed to load exit points'
  } finally {
    loading.value = false
  }
}

// ---------------------------------------------------------------------------
// Exit-point deletion (single + multi).
// A unified row's `id` is the per-protocol entity id (exit_id from the
// unified_provider_exits view), so each delete is dispatched to that protocol's
// existing endpoint. All three backends are AGENT-FIRST: they tear down the
// namespace + routing rules on the agent and only remove the DB row after the
// agent acknowledges. Because we await each call, the record is gone only after
// the agent confirms cleanup -- exactly the "DB delete after agent OK" contract.
const selectedExitKeys = ref(new Set())
const showDeleteConfirm = ref(false)
const pendingDeleteExits = ref([])
const deleting = ref(false)

const exitKey = (exit) => `${exit.protocol}-${exit.id}`
const isExitSelected = (exit) => selectedExitKeys.value.has(exitKey(exit))

const toggleExitSelection = (exit) => {
  const next = new Set(selectedExitKeys.value)
  const key = exitKey(exit)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  selectedExitKeys.value = next
}

const pageAllSelected = computed(() =>
  paginatedExits.value.length > 0 && paginatedExits.value.every(isExitSelected)
)
const pageSomeSelected = computed(() =>
  paginatedExits.value.some(isExitSelected) && !pageAllSelected.value
)

const toggleSelectAllOnPage = () => {
  const next = new Set(selectedExitKeys.value)
  if (pageAllSelected.value) {
    paginatedExits.value.forEach(e => next.delete(exitKey(e)))
  } else {
    paginatedExits.value.forEach(e => next.add(exitKey(e)))
  }
  selectedExitKeys.value = next
}
const clearExitSelection = () => { selectedExitKeys.value = new Set() }

// Selected rows resolved back to objects (across pages), only those still listed.
const selectedExits = computed(() => sortedExits.value.filter(isExitSelected))

// Dispatch one delete to the matching protocol endpoint (all agent-first).
const deleteOneExit = async (exit) => {
  if (exit.protocol === 'wireguard') {
    const peerId = extractNumericId(exit, /(?:peer|wg)-(\d+)/)
    if (!peerId) throw new Error('could not resolve WireGuard peer id')
    return overlayApi.deletePeer(peerId)
  }
  if (exit.protocol === 'openvpn') {
    const exitId = extractNumericId(exit, /ovpn-(\d+)/)
    if (!exitId) throw new Error('could not resolve OpenVPN exit id')
    return openvpnOverlayApi.deleteExit(exitId)
  }
  if (exit.protocol === 'ipsec') {
    const exitId = extractNumericId(exit, /(?:ipsec|conn)-(\d+)/)
    if (!exitId) throw new Error('could not resolve IPSec exit id')
    return deleteIPSecOverlayExit(exitId)
  }
  throw new Error(`unknown protocol: ${exit.protocol}`)
}

const requestDeleteExits = (exitsToDelete) => {
  const list = (Array.isArray(exitsToDelete) ? exitsToDelete : [exitsToDelete]).filter(Boolean)
  if (list.length === 0) return
  pendingDeleteExits.value = list
  showDeleteConfirm.value = true
}

const deleteConfirmMessage = computed(() => {
  const n = pendingDeleteExits.value.length
  if (n === 1) {
    const e = pendingDeleteExits.value[0]
    return `Delete exit point "${e.exit_name || e.id}"? Its namespace and routing rules are torn down on the agent first; the record is removed only after the agent confirms. This cannot be undone.`
  }
  return `Delete ${n} exit points? For each, the namespace and routing rules are torn down on the agent first; records are removed only after the agent confirms. This cannot be undone.`
})

// Delete sequentially so each agent teardown completes (and its DB row is gone)
// before the next begins -- clearer failure attribution and no agent-command pileup.
const confirmDeleteExits = async () => {
  if (deleting.value) return
  deleting.value = true
  const list = pendingDeleteExits.value
  let ok = 0
  const failed = []
  for (const exit of list) {
    try {
      await deleteOneExit(exit)
      ok++
      const next = new Set(selectedExitKeys.value)
      next.delete(exitKey(exit))
      selectedExitKeys.value = next
    } catch (e) {
      failed.push(`${exit.exit_name || exit.id}: ${e?.message || 'failed'}`)
    }
  }
  deleting.value = false
  showDeleteConfirm.value = false
  pendingDeleteExits.value = []

  if (failed.length === 0) {
    showToast(ok === 1 ? 'Exit point deleted' : `${ok} exit points deleted`, 'success')
  } else if (ok === 0) {
    showToast(`Delete failed -- ${failed[0]}`, 'error')
  } else {
    showToast(`${ok} deleted, ${failed.length} failed (${failed[0]})`, 'warning')
  }

  await fetchExitPoints()
  await fetchStats()
}

const fetchStats = async () => {
  try {
    const response = await unifiedVpnApi.getExitPointStats()
    stats.value = response
  } catch (err) {
    console.error('Failed to fetch exit point stats:', err)
  }
}

// History methods
const loadHistory = async () => {
  historyLoading.value = true
  historyError.value = ''

  try {
    const params = {
      limit: historyPageSize.value,
      offset: (historyCurrentPage.value - 1) * historyPageSize.value,
      hours: parseInt(historyFilters.value.hours)
    }

    if (historyFilters.value.eventType) {
      params.event_type = historyFilters.value.eventType
    }

    const response = await overlayApi.getEndpointHistory(params)
    historyData.value = response.history || []
    historyTotalCount.value = response.total_count || 0
    // Store stats from API response for accurate totals across all pages
    if (response.stats) {
      historyStatsFromApi.value = response.stats
    }
  } catch (err) {
    historyError.value = err.message || 'Failed to load history'
    console.error('Failed to load history:', err)
  } finally {
    historyLoading.value = false
  }
}

// Filter history by event type (called when clicking stat cards)
const filterByEventType = (eventType) => {
  // Toggle filter: if already selected, clear it to show all
  if (historyFilters.value.eventType === eventType) {
    historyFilters.value.eventType = ''
  } else {
    historyFilters.value.eventType = eventType
  }
  // Reset to first page when filtering
  historyCurrentPage.value = 1
  loadHistory()
}

const historyPreviousPage = () => {
  if (historyCurrentPage.value > 1) {
    historyCurrentPage.value--
    loadHistory()
  }
}

const historyNextPage = () => {
  if (historyCurrentPage.value * historyPageSize.value < historyTotalCount.value) {
    historyCurrentPage.value++
    loadHistory()
  }
}

const historyTotalPages = computed(() => Math.ceil(historyTotalCount.value / historyPageSize.value))

const historyStats = computed(() => {
  // Use API stats when available (accurate totals for the entire time range)
  if (historyStatsFromApi.value) {
    return {
      healthChanges: historyStatsFromApi.value.health_changes,
      reroutes: historyStatsFromApi.value.client_reroutes,
      assignments: historyStatsFromApi.value.client_assignments
    }
  }
  // Fallback to counting current page data
  const healthChanges = historyData.value.filter(e => e.event_type === 'health_change').length
  const reroutes = historyData.value.filter(e => e.event_type === 'client_reroute').length
  const assignments = historyData.value.filter(e => e.event_type === 'client_assignment').length
  return { healthChanges, reroutes, assignments }
})

const sortHistoryBy = (column) => {
  if (historySortColumn.value === column) {
    if (historySortOrder.value === 'asc') {
      historySortOrder.value = 'desc'
    } else if (historySortOrder.value === 'desc') {
      historySortColumn.value = 'created_at'
      historySortOrder.value = 'desc'
    }
  } else {
    historySortColumn.value = column
    historySortOrder.value = 'asc'
  }
}

const sortedHistoryData = computed(() => {
  if (!historySortColumn.value || !historySortOrder.value) {
    return historyData.value
  }

  return [...historyData.value].sort((a, b) => {
    const column = historySortColumn.value
    let aVal = a[column]
    let bVal = b[column]

    if (aVal == null) aVal = ''
    if (bVal == null) bVal = ''

    if (typeof aVal === 'string') aVal = aVal.toLowerCase()
    if (typeof bVal === 'string') bVal = bVal.toLowerCase()

    if (aVal < bVal) return historySortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return historySortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

const formatHistoryDate = (timestamp) => {
  if (!timestamp) return ''
  try {
    return format(parseISO(timestamp), 'MMM d, yyyy HH:mm')
  } catch {
    return timestamp
  }
}

const formatHistoryTime = (timestamp) => {
  if (!timestamp) return 'Unknown'
  try {
    return formatDistanceToNow(parseISO(timestamp), { addSuffix: true })
  } catch {
    return timestamp
  }
}

// Compact date + time for the "last latency update" line in the table.
// Returns '' for null/missing/invalid timestamps so nothing renders.
const formatLatencyUpdated = (timestamp) => {
  if (!timestamp) return ''
  try {
    return format(parseISO(timestamp), 'MMM d, HH:mm:ss')
  } catch {
    return ''
  }
}

const getHistoryEventIcon = (type) => {
  switch (type) {
    case 'health_change': return ExclamationTriangleIcon
    case 'client_assignment': return CheckCircleIcon
    case 'client_reroute': return ArrowsRightLeftIcon
    case 'activated': return CheckCircleIcon
    case 'deactivated': return XCircleIcon
    default: return BoltIcon
  }
}

const getHistoryEventIconClass = (type) => {
  switch (type) {
    case 'health_change': return 'bg-warning-500'
    case 'client_assignment': return 'bg-success-500'
    case 'client_reroute': return 'bg-primary-500'
    case 'activated': return 'bg-success-500'
    case 'deactivated': return 'bg-error-500'
    default: return 'bg-surface-tertiary'
  }
}

const getHistoryEventBadgeClass = (type) => {
  switch (type) {
    case 'health_change': return 'bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-300'
    case 'client_assignment': return 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-300'
    case 'client_reroute': return 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
    case 'activated': return 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-300'
    case 'deactivated': return 'bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-300'
    default: return 'bg-surface-tertiary text-text-secondary'
  }
}

const formatHistoryEventType = (type) => {
  switch (type) {
    case 'health_change': return 'Health Change'
    case 'client_assignment': return 'Client Assignment'
    case 'client_reroute': return 'Client Reroute'
    case 'activated': return 'Activated'
    case 'deactivated': return 'Deactivated'
    default: return type
  }
}

// Health change direction helper - determines if a health change is an upgrade, downgrade, or unknown
const getHealthChangeDirection = (oldStatus, newStatus) => {
  // Priority: healthy/connected > degraded > unhealthy > offline > unknown
  const statusPriority = {
    'healthy': 4,
    'connected': 4,
    'degraded': 3,
    'unhealthy': 2,
    'offline': 1,
    'unknown': 0
  }

  const oldPriority = statusPriority[oldStatus] ?? 0
  const newPriority = statusPriority[newStatus] ?? 0

  if (newPriority > oldPriority) return 'upgrade'
  if (newPriority < oldPriority) return 'downgrade'
  return 'unknown'
}

// Format status transition summary (e.g., "unhealthy → healthy")
const formatStatusTransition = (entry) => {
  if (entry.event_type !== 'health_change') return null
  if (!entry.old_status && !entry.new_status) return null

  const oldStatus = entry.old_status || 'unknown'
  const newStatus = entry.new_status || 'unknown'
  return `${oldStatus} → ${newStatus}`
}

// Get formatted label for health change direction
const formatHealthChangeLabel = (entry) => {
  if (entry.event_type !== 'health_change') {
    return formatHistoryEventType(entry.event_type)
  }

  const direction = getHealthChangeDirection(entry.old_status, entry.new_status)
  if (direction === 'upgrade') return 'Upgrade'
  if (direction === 'downgrade') return 'Downgrade'
  return 'Health Change'
}

// Get badge class for health change based on direction (upgrade=green, downgrade=red)
const getHealthChangeBadgeClass = (entry) => {
  if (entry.event_type !== 'health_change') {
    return getHistoryEventBadgeClass(entry.event_type)
  }

  const direction = getHealthChangeDirection(entry.old_status, entry.new_status)

  if (direction === 'upgrade') {
    return 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10'
  }
  if (direction === 'downgrade') {
    return 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10'
  }
  // unknown
  return 'text-warning-700 bg-warning-50 ring-warning-600/20 dark:text-warning-400 dark:bg-warning-400/10'
}

// Format trigger reason for display
const formatTrigger = (trigger) => {
  const labels = {
    'health_check': 'Health Check',
    'health_check_stabilized': 'Health Check',
    'direct_health_checker': 'Health Check',
    'unhealthy_exit': 'Unhealthy Exit',
    'round_robin_rotation': 'Round Robin',
    'manual': 'Manual'
  }
  return labels[trigger] || trigger || '-'
}

// Get badge class for trigger reason
const getTriggerBadgeClass = (trigger) => {
  const classes = {
    'health_check': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'health_check_stabilized': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'direct_health_checker': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'unhealthy_exit': 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10',
    'round_robin_rotation': 'text-secondary-700 bg-secondary-50 ring-secondary-600/20 dark:text-secondary-400 dark:bg-secondary-400/10',
    'manual': 'text-info-700 bg-info-50 ring-info-600/20 dark:text-info-400 dark:bg-info-400/10'
  }
  return classes[trigger] || 'text-text-secondary bg-surface-tertiary ring-border'
}

// Latency progress bar class
const getLatencyBarClass = (latency) => {
  if (latency < 50) return 'bg-success-500'
  if (latency < 100) return 'bg-primary-500'
  if (latency < 200) return 'bg-warning-500'
  return 'bg-error-500'
}

const exportHistoryToCSV = () => {
  if (historyData.value.length === 0) return

  const headers = ['Timestamp', 'Event Type', 'Exit Point', 'Country', 'Old Status', 'New Status', 'Trigger Reason', 'Latency (ms)']
  const rows = historyData.value.map(entry => [
    entry.created_at,
    entry.event_type,
    entry.exit_peer_name || entry.peer_name || '',
    entry.exit_country || '',
    entry.old_status || '',
    entry.new_status || '',
    entry.trigger_reason || '',
    entry.latency_ms ? entry.latency_ms.toFixed(1) : ''
  ])

  const csv = [headers.join(','), ...rows.map(r => r.map(v => `"${v}"`).join(','))].join('\n')
  const blob = new Blob([csv], { type: 'text/csv' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `exit-history-${new Date().toISOString().split('T')[0]}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

// Watchers
watch([() => filters.protocol, () => filters.health_status], () => {
  currentPage.value = 1
  fetchExitPoints()
})

watch(() => filters.interface_name, () => {
  currentPage.value = 1
})

watch(() => filters.search, () => {
  const timeout = setTimeout(() => {
    currentPage.value = 1
    fetchExitPoints()
  }, 300)
  return () => clearTimeout(timeout)
})

// Lifecycle
onMounted(() => {
  fetchExitPoints()
  fetchStats()
})
</script>

<style scoped>
.geo-mismatch {
  font-size: 11px;
  font-family: var(--mono);
  padding: 1px 6px;
  border-radius: 4px;
  color: var(--warn-fg);
  border: 1px solid var(--warn-fg);
  white-space: nowrap;
}
</style>
