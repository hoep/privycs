// Router Configuration - Privycs 2.0
// Structured routing with authentication guards

import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

// Route definitions
const routes: RouteRecordRaw[] = [
  // Auth routes (no authentication required)
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/LoginView.vue'),
    meta: {
      layout: 'auth',
      requiresAuth: false,
      title: 'Login'
    }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/auth/RegisterView.vue'),
    meta: {
      layout: 'auth',
      requiresAuth: false,
      title: 'Register'
    }
  },
  {
    path: '/forgot-password',
    name: 'ForgotPassword',
    component: () => import('@/views/auth/ForgotPasswordView.vue'),
    meta: {
      layout: 'auth',
      requiresAuth: false,
      title: 'Forgot Password'
    }
  },
  {
    path: '/oauth/callback',
    name: 'OAuthCallback',
    component: () => import('@/views/auth/OAuthCallbackView.vue'),
    meta: {
      layout: 'auth',
      requiresAuth: false,
      title: 'OAuth Login'
    }
  },

  // Protected routes (authentication required)
  {
    path: '/',
    redirect: '/dashboard'
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/DashboardView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Dashboard'
    }
  },

  // Site Management
  {
    path: '/sites',
    name: 'Sites',
    component: () => import('@/views/ServersView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Sites'
    }
  },
  {
    path: '/sites/:serverId',
    component: () => import('@/views/servers/ServerDetailView.vue'),
    meta: {
      requiresAuth: true
    },
    children: [
      {
        path: '',
        redirect: { name: 'server-overview' }
      },
      {
        path: 'overview',
        name: 'server-overview',
        component: () => import('@/views/servers/tabs/ServerOverviewTab.vue'),
        meta: {
          requiresAuth: true,
          title: 'Server Overview'
        }
      },
      {
        path: 'config',
        name: 'server-config',
        component: () => import('@/views/servers/config/ServerConfigLayout.vue'),
        meta: {
          requiresAuth: true,
          title: 'Server Configuration'
        },
        children: [
          {
            path: '',
            redirect: { name: 'server-config-endpoints' }
          },
          {
            path: 'endpoints',
            name: 'server-config-endpoints',
            component: () => import('@/views/servers/config/EndpointsConfig.vue'),
            meta: { requiresAuth: true, title: 'Endpoints Configuration' }
          },
          {
            path: 'system',
            name: 'server-config-system',
            component: () => import('@/views/servers/config/SystemConfig.vue'),
            meta: { requiresAuth: true, title: 'System Configuration' }
          },
          {
            path: 'monitoring',
            name: 'server-config-monitoring',
            component: () => import('@/views/servers/config/MonitoringConfig.vue'),
            meta: { requiresAuth: true, title: 'Monitoring Intervals' }
          },
          {
            path: 'vpn',
            name: 'server-config-vpn',
            component: () => import('@/views/servers/config/VPNConfig.vue'),
            meta: { requiresAuth: true, title: 'VPN Configuration' }
          },
          {
            path: 'firewall',
            name: 'server-config-firewall',
            component: () => import('@/views/servers/config/FirewallConfig.vue'),
            meta: { requiresAuth: true, title: 'Firewall Configuration' }
          },
          {
            path: 'security',
            name: 'server-config-security',
            component: () => import('@/views/servers/config/SecurityConfig.vue'),
            meta: { requiresAuth: true, title: 'Security Configuration' }
          },
          {
            path: 'routing',
            name: 'server-config-routing',
            component: () => import('@/views/servers/config/RoutingConfig.vue'),
            meta: { requiresAuth: true, title: 'Routing Configuration' }
          },
          {
            path: 'drift',
            name: 'server-config-drift',
            component: () => import('@/views/servers/config/DriftConfig.vue'),
            meta: { requiresAuth: true, title: 'Drift Detection' }
          },
          {
            path: 'history',
            name: 'server-config-history',
            component: () => import('@/views/servers/config/HistoryConfig.vue'),
            meta: { requiresAuth: true, title: 'Configuration History' }
          }
        ]
      },
      {
        path: 'routing',
        name: 'server-routing',
        component: () => import('@/views/servers/tabs/ServerRoutingTab.vue'),
        meta: {
          requiresAuth: true,
          title: 'Server Routing'
        }
      },
      {
        path: 'monitoring',
        name: 'server-monitoring',
        component: () => import('@/views/servers/tabs/ServerMonitoringTab.vue'),
        meta: {
          requiresAuth: true,
          title: 'Server Monitoring'
        }
      },
      {
        path: 'logs',
        name: 'server-logs',
        component: () => import('@/views/servers/tabs/ServerLogsTab.vue'),
        meta: {
          requiresAuth: true,
          title: 'Server Logs'
        }
      }
    ]
  },
  // Network Interfaces
  {
    path: '/interfaces',
    name: 'Interfaces',
    component: () => import('@/views/InterfacesView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Interfaces'
    }
  },
  // VPN Peers
  {
    path: '/peers',
    name: 'Peers',
    component: () => import('@/views/PeersView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Peers'
    }
  },
  // User Management
  {
    path: '/users',
    name: 'Users',
    component: () => import('@/views/UsersView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Users'
    }
  },
  // Access Control
  {
    path: '/access-control',
    name: 'AccessControl',
    component: () => import('@/views/AccessControlView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Access Control'
    }
  },
  // Security Center
  {
    path: '/security',
    name: 'Security',
    component: () => import('@/views/SecurityView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Security'
    }
  },
  // Security Alerts
  {
    path: '/alerts',
    name: 'Alerts',
    component: () => import('@/views/AlertsView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Security Alerts'
    }
  },
  // Analytics Center
  {
    path: '/analytics',
    name: 'Analytics',
    component: () => import('@/views/AnalyticsView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Analytics'
    }
  },
  // Site Health Monitoring (Agent→Gateway Connectivity)
  {
    path: '/sites/health',
    name: 'SiteHealth',
    component: () => import('@/views/servers/SiteHealth.vue'),
    meta: {
      requiresAuth: true,
      title: 'Site Health'
    }
  },
  // Connectivity (Routing Architecture)
  {
    path: '/connectivity',
    redirect: '/connectivity/networks',
    meta: {
      requiresAuth: true
    }
  },
  {
    path: '/connectivity/networks',
    name: 'Networks',
    component: () => import('@/views/connectivity/NetworksView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Networks'
    }
  },
  {
    path: '/connectivity/templates',
    name: 'RouteTemplates',
    component: () => import('@/views/connectivity/RouteTemplatesView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Route Templates'
    }
  },
  {
    path: '/connectivity/groups',
    name: 'AgentGroups',
    component: () => import('@/views/connectivity/AgentGroupsView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Agent Groups'
    }
  },
  {
    path: '/connectivity/network-groups',
    name: 'NetworkGroups',
    component: () => import('@/views/connectivity/NetworkGroupsView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Network Groups'
    }
  },
  {
    path: '/connectivity/assignments',
    name: 'RouteAssignments',
    component: () => import('@/views/connectivity/RouteAssignmentsView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Route Assignments'
    }
  },
  // Access Control
  {
    path: '/access',
    name: 'AccessControl',
    component: () => import('@/views/AccessControlView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Access Control'
    }
  },
  // Documentation
  {
    path: '/documentation',
    name: 'Documentation',
    component: () => import('@/views/DocumentationView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Documentation'
    }
  },
  // Maintenance (System & Worker Management)
  {
    path: '/maintenance',
    name: 'Maintenance',
    component: () => import('@/views/maintenance/MaintenanceView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Maintenance'
    }
  },
  // Settings (Unified Settings)
  {
    path: '/settings',
    name: 'Settings',
    component: () => import('@/views/SettingsViewNew.vue'),
    meta: {
      requiresAuth: true,
      title: 'Settings'
    },
    children: [
      {
        path: '',
        component: () => import('@/views/settings/SettingsLayout.vue'),
        children: [
          {
            path: '',
            redirect: { name: 'settings-ssl' }
          },
          {
            path: 'ssl',
            name: 'settings-ssl',
            component: () => import('@/views/settings/SSLConfiguration.vue'),
            meta: { requiresAuth: true, title: 'SSL Configuration' }
          },
          {
            path: 'system',
            name: 'settings-system',
            component: () => import('@/views/UnifiedSettingsView.vue'),
            meta: { requiresAuth: true, title: 'System Configuration', defaultTab: 'system' }
          },
          {
            path: 'oauth',
            name: 'settings-oauth',
            component: () => import('@/views/settings/OAuthProviders.vue'),
            meta: { requiresAuth: true, title: 'OAuth Providers' }
          },
          {
            path: 'email',
            name: 'settings-email',
            component: () => import('@/views/settings/EmailSettings.vue'),
            meta: { requiresAuth: true, title: 'Email & SMTP Configuration' }
          },
          {
            path: 'tools',
            name: 'settings-tools',
            component: () => import('@/views/settings/ToolsSettings.vue'),
            meta: { requiresAuth: true, title: 'Tools' }
          },
          {
            path: 'data-retention',
            name: 'settings-data-retention',
            component: () => import('@/views/settings/DataRetention.vue'),
            meta: { requiresAuth: true, title: 'Data Retention' }
          },
          {
            path: 'overlay-providers',
            name: 'settings-overlay-providers',
            component: () => import('@/views/overlay/OverlayProviderList.vue'),
            meta: { requiresAuth: true, title: 'Overlay Providers' }
          },
          {
            path: 'overlay-peers',
            name: 'settings-overlay-peers',
            component: () => import('@/views/overlay/OverlayPeerManagement.vue'),
            meta: { requiresAuth: true, title: 'Overlay Peer Management' }
          },
          {
            path: 'overlay-network',
            name: 'settings-overlay-network',
            component: () => import('@/views/settings/OverlayNetworkSettings.vue'),
            meta: { requiresAuth: true, title: 'Overlay Network Configuration' }
          }
        ]
      }
    ]
  },
  // User Settings (for user dropdown)
  {
    path: '/user-settings',
    name: 'UserSettings',
    component: () => import('@/views/UserSettingsView.vue'),
    meta: {
      requiresAuth: true,
      title: 'User Settings'
    }
  },

  // Error pages
  {
    path: '/403',
    name: 'Forbidden',
    component: () => import('@/views/errors/ForbiddenView.vue'),
    meta: {
      title: 'Access Denied'
    }
  },
  {
    path: '/404',
    name: 'NotFound',
    component: () => import('@/views/errors/NotFoundView.vue'),
    meta: {
      title: 'Page Not Found'
    }
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/404'
  }
]

// Create router instance
const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    } else {
      return { top: 0 }
    }
  }
})

// Navigation guards
router.beforeEach(async (to, from, next) => {
  // Check if route requires authentication
  if (to.meta.requiresAuth) {
    // Initialize auth store only for protected routes
    const authStore = useAuthStore()
    if (!authStore.isInitialized) {
      await authStore.initAuth()
    }

    // Simple token check - if token exists, allow access
    const hasToken = !!authStore.token || !!localStorage.getItem('auth-token')

    if (!hasToken) {
      return next({
        name: 'Login',
        query: { redirect: to.fullPath }
      })
    }
  }

  next()
})

// After navigation hook for analytics
router.afterEach((to, from) => {
  // Track page view (integrate with analytics service)
  if (import.meta.env.PROD) {
    // TODO: Send to analytics service
  }
})

export default router
