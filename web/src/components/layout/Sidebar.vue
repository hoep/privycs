<template>
  <aside
    :class="[
      'sidebar flex flex-col h-screen bg-white dark:bg-slate-900 border-r border-gray-200 dark:border-slate-800',
      collapsed ? 'w-20' : 'w-72',
      'transform transition-all duration-300 ease-in-out fixed inset-y-0 left-0 z-50'
    ]"
  >
    <!-- Logo Section -->
    <div class="flex items-center h-16 px-6 border-b border-gray-200 dark:border-slate-800 bg-white dark:bg-slate-900">
      <img
        src="https://tailwindui.com/img/logos/mark.svg?color=indigo&shade=600"
        alt="Privycs"
        class="h-8 w-8 flex-shrink-0"
      />
      <Transition name="fade">
        <div v-if="!collapsed" class="ml-3 flex-1 overflow-hidden whitespace-nowrap">
          <h1 class="text-lg font-bold text-gray-900 dark:text-white">Privycs</h1>
          <p class="text-xs text-primary-500 font-medium">Secure.Private.Simple.</p>
        </div>
      </Transition>

      <!-- Toggle Button -->
      <!-- Only show toggle on desktop -->
      <button
        @click="toggleSidebar"
        class="ml-auto p-1.5 rounded-lg hover:bg-gray-100 dark:hover:bg-slate-800 transition-colors hidden lg:block"
        :class="collapsed ? 'ml-0' : ''"
      >
        <Bars3Icon v-if="collapsed" class="h-5 w-5 text-gray-500" />
        <ChevronLeftIcon v-else class="h-5 w-5 text-gray-500" />
      </button>
    </div>

    <!-- Navigation Items -->
    <nav class="flex-1 px-3 py-4 space-y-1 overflow-y-auto scrollbar-hide">
      <template v-for="item in navigationItems" :key="item.name">
        <!-- Regular menu item (no children) -->
        <router-link
          v-if="!item.children"
          :to="item.to"
          v-slot="{ isActive }"
          custom
        >
          <a
            :class="[
              'group flex items-center px-3 py-2.5 text-sm font-medium rounded-lg transition-colors cursor-pointer',
              isActive 
                ? 'bg-primary-50 dark:bg-primary-900/10 text-primary-600 dark:text-primary-400' 
                : 'text-gray-700 dark:text-gray-400 hover:bg-gray-50 dark:hover:bg-slate-800 hover:text-gray-900 dark:hover:text-white',
              collapsed ? 'justify-center' : ''
            ]"
            @click="handleNavClick(item.to)"
          >
            <component
              :is="item.icon"
              :class="[
                'flex-shrink-0 transition-colors',
                collapsed ? 'h-6 w-6' : 'h-5 w-5',
                isActive ? 'text-primary-600 dark:text-primary-400' : 'text-gray-400 group-hover:text-gray-500 dark:group-hover:text-gray-300'
              ]"
            />
            <Transition name="fade">
              <span v-if="!collapsed" class="ml-3 whitespace-nowrap">
                {{ item.name }}
              </span>
            </Transition>

            <!-- Badge -->
            <Transition name="fade">
              <span
                v-if="!collapsed && item.badge"
                :class="['ml-auto inline-flex items-center px-2 py-0.5 rounded text-xs font-medium', item.badgeClass || 'bg-primary-100 text-primary-600 dark:bg-primary-900/20 dark:text-primary-400']"
              >
                {{ item.badge }}
              </span>
            </Transition>
          </a>
        </router-link>

        <!-- Expandable menu item (VPN) -->
        <div v-else>
          <div
            :class="[
              'group flex items-center px-3 py-2.5 text-sm font-medium rounded-lg cursor-pointer transition-colors',
              isVPNRouteActive ? 'bg-primary-50 dark:bg-primary-900/10 text-primary-600 dark:text-primary-400' : 'text-gray-700 dark:text-gray-400 hover:bg-gray-50 dark:hover:bg-slate-800',
              collapsed ? 'justify-center' : ''
            ]"
            @click="toggleVPNMenu"
          >
            <component
              :is="item.icon"
              :class="[
                'flex-shrink-0 transition-colors',
                collapsed ? 'h-6 w-6' : 'h-5 w-5',
                isVPNRouteActive ? 'text-primary-600 dark:text-primary-400' : 'text-gray-400 group-hover:text-gray-500 dark:group-hover:text-gray-300'
              ]"
            />
            <Transition name="fade">
              <div v-if="!collapsed" class="ml-3 flex-1 flex items-center justify-between whitespace-nowrap">
                <span>{{ item.name }}</span>
                <ChevronRightIcon 
                  :class="['h-4 w-4 text-gray-400 transition-transform duration-200', vpnMenuExpanded ? 'rotate-90' : '']" 
                />
              </div>
            </Transition>
          </div>

          <!-- Submenu -->
          <Transition
            enter-active-class="transition-all duration-200 ease-in-out"
            enter-from-class="max-h-0 opacity-0"
            enter-to-class="max-h-96 opacity-100"
            leave-active-class="transition-all duration-200 ease-in-out"
            leave-from-class="max-h-96 opacity-100"
            leave-to-class="max-h-0 opacity-0"
          >
            <div v-if="vpnMenuExpanded && !collapsed" class="ml-4 mt-1 space-y-1 pl-4 border-l border-gray-200 dark:border-slate-800">
              <template v-for="child in item.children" :key="child.name">
                <router-link
                  :to="child.to"
                  v-slot="{ isActive }"
                  custom
                >
                  <a
                    :class="[
                      'group flex items-center px-3 py-2 text-sm font-medium rounded-md cursor-pointer transition-colors',
                      isActive 
                        ? 'text-primary-600 dark:text-primary-400 bg-primary-50 dark:bg-primary-900/10' 
                        : 'text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white hover:bg-gray-50 dark:hover:bg-slate-800'
                    ]"
                    @click="handleNavClick(child.to)"
                  >
                    <component
                      v-if="child.icon"
                      :is="child.icon"
                      :class="['flex-shrink-0 mr-3 h-4 w-4', isActive ? 'text-primary-600' : 'text-gray-400']" 
                    />
                    <span class="truncate">{{ child.name }}</span>
                    <span v-if="child.badge" class="ml-auto text-xs bg-gray-100 dark:bg-slate-700 text-gray-600 dark:text-gray-300 px-1.5 py-0.5 rounded">
                        {{ child.badge }}
                    </span>
                  </a>
                </router-link>
              </template>
            </div>
          </Transition>
        </div>
      </template>
    </nav>

    <!-- Bottom User Section -->
    <div class="border-t border-gray-200 dark:border-slate-800 p-4 bg-white dark:bg-slate-900">
      <div 
        class="flex items-center px-2 py-2 rounded-lg hover:bg-gray-50 dark:hover:bg-slate-800 cursor-pointer transition-colors"
        :class="collapsed ? 'justify-center' : ''"
      >
        <UserAvatar 
            :first-name="user.firstName" 
            :last-name="user.lastName" 
            size="sm" 
        />
        <Transition name="fade">
          <div v-if="!collapsed" class="ml-3 min-w-0 overflow-hidden">
            <p class="text-sm font-medium text-gray-900 dark:text-white truncate">{{ user.firstName }} {{ user.lastName }}</p>
            <p class="text-xs text-gray-500 truncate">{{ user.email }}</p>
          </div>
        </Transition>
      </div>
    </div>
  </aside>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import UserAvatar from '@/components/ui/UserAvatar.vue'
import {
  HomeIcon,
  ServerIcon,
  UserGroupIcon,
  UsersIcon,
  KeyIcon,
  ChartBarIcon,
  ShieldCheckIcon,
  BellIcon,
  Cog6ToothIcon,
  DocumentTextIcon,
  WrenchScrewdriverIcon,
  GlobeAltIcon,
  Bars3Icon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ArrowsRightLeftIcon,
  LockClosedIcon,
} from '@heroicons/vue/24/outline'

const props = defineProps({
  collapsed: Boolean
})

const emit = defineEmits(['toggle'])

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

// Mock user from store
const user = computed(() => authStore.user)

const vpnMenuExpanded = ref(true)

const toggleSidebar = () => emit('toggle')
const toggleVPNMenu = () => vpnMenuExpanded.value = !vpnMenuExpanded.value

const handleNavClick = (path) => {
    router.push(path)
}

const isVPNRouteActive = computed(() => route.path.startsWith('/vpn'))

const navigationItems = [
  { name: 'Dashboard', to: '/dashboard', icon: HomeIcon },
  { name: 'Sites', to: '/sites', icon: ServerIcon, badge: '3' },
  { 
      name: 'VPN', 
      to: '/vpn', 
      icon: KeyIcon,
      children: [
          { name: 'WG Interfaces', to: '/vpn/wireguard', icon: GlobeAltIcon, badge: '2' },
          { name: 'WG Peers', to: '/vpn/peers', icon: UsersIcon, badge: '12' },
      ]
  },
  { name: 'Users', to: '/users', icon: UserGroupIcon, badge: '5' },
  { name: 'Access Control', to: '/access', icon: ShieldCheckIcon, badge: '8' },
  { name: 'Alerts', to: '/alerts', icon: BellIcon, badge: '0' },
  { name: 'Analytics', to: '/analytics', icon: ChartBarIcon },
  { name: 'Documentation', to: '/docs', icon: DocumentTextIcon },
]
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.scrollbar-hide::-webkit-scrollbar {
    display: none;
}
.scrollbar-hide {
    -ms-overflow-style: none;
    scrollbar-width: none;
}
</style>
