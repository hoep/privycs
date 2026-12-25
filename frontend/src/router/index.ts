// Router Configuration - Privycs
// Structured routing with authentication guards

import { tr } from '@/i18n'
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
      title: tr('Login')
    }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/auth/RegisterView.vue'),
    meta: {
      layout: 'auth',
      requiresAuth: false,
      title: tr('Register')
    }
  },
  {
    path: '/forgot-password',
    name: 'ForgotPassword',
    component: () => import('@/views/auth/ForgotPasswordView.vue'),
    meta: {
      layout: 'auth',
      requiresAuth: false,
      title: tr('Forgot Password')
    }
  },
  {
    path: '/reset-password',
    name: 'ResetPassword',
    component: () => import('@/views/auth/ResetPasswordView.vue'),
    meta: {
      layout: 'auth',
      requiresAuth: false,
      title: tr('Reset Password')
    }
  },
  {
    path: '/oauth/callback',
    name: 'OAuthCallback',
    component: () => import('@/views/auth/OAuthCallbackView.vue'),
    meta: {
      layout: 'auth',
      requiresAuth: false,
      title: tr('OAuth Login')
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
      title: tr('Dashboard')
    }
  },

  // Site Management
  {
    path: '/sites',
    redirect: '/sites/overview'
  },
  {
    path: '/sites/:tab(overview|site-health|enrollment)',
    name: 'Sites',
    component: () => import('@/views/ServersView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Sites')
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
          title: tr('Server Overview')
        }
      },
      {
        path: 'config',
        name: 'server-config',
        component: () => import('@/views/servers/config/ServerConfigLayout.vue'),
        meta: {
          requiresAuth: true,
          title: tr('Server Configuration')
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
            meta: { requiresAuth: true, title: tr('Endpoints Configuration') }
          },
          {
            path: 'system',
            name: 'server-config-system',
            component: () => import('@/views/servers/config/SystemConfig.vue'),
            meta: { requiresAuth: true, title: tr('System Configuration') }
          },
          {
            path: 'port-forwards',
            name: 'server-config-port-forwards',
            component: () => import('@/views/servers/tabs/ServerPortForwardsTab.vue'),
            meta: { requiresAuth: true, title: tr('Published Services') }
          },
          {
            path: 'vpn-software',
            name: 'server-config-vpn-software',
            component: () => import('@/views/servers/config/VpnSoftwareConfig.vue'),
            meta: { requiresAuth: true, title: tr('VPN Software') }
          },
          {
            path: 'monitoring',
            name: 'server-config-monitoring',
            component: () => import('@/views/servers/config/MonitoringConfig.vue'),
            meta: { requiresAuth: true, title: tr('Monitoring Intervals') }
          },
          {
            path: 'vpn',
            name: 'server-config-vpn',
            component: () => import('@/views/servers/config/VPNConfig.vue'),
            meta: { requiresAuth: true, title: tr('VPN Configuration') }
          },
          {
            path: 'firewall',
            name: 'server-config-firewall',
            component: () => import('@/views/servers/config/FirewallConfig.vue'),
            meta: { requiresAuth: true, title: tr('Firewall Configuration') }
          },
          {
            path: 'security',
            name: 'server-config-security',
            component: () => import('@/views/servers/config/SecurityConfig.vue'),
            meta: { requiresAuth: true, title: tr('Security Configuration') }
          },
          {
            path: 'routing',
            name: 'server-config-routing',
            component: () => import('@/views/servers/config/RoutingConfig.vue'),
            meta: { requiresAuth: true, title: tr('Routing Configuration') }
          },
          {
            path: 'drift',
            name: 'server-config-drift',
            component: () => import('@/views/servers/config/DriftConfig.vue'),
            meta: { requiresAuth: true, title: tr('Drift Detection') }
          },
          {
            path: 'history',
            name: 'server-config-history',
            component: () => import('@/views/servers/config/HistoryConfig.vue'),
            meta: { requiresAuth: true, title: tr('Configuration History') }
          },
          {
            path: 'overlay',
            name: 'server-config-overlay',
            component: () => import('@/views/servers/config/OverlayConfig.vue'),
            meta: { requiresAuth: true, title: tr('Overlay Configuration') }
          },
          {
            path: 'dns',
            name: 'server-config-dns',
            component: () => import('@/views/servers/config/DnsConfig.vue'),
            meta: { requiresAuth: true, title: tr('DNS Configuration') }
          },
          {
            path: 'nat-traversal',
            name: 'server-config-nat-traversal',
            component: () => import('@/views/servers/config/NatTraversalConfig.vue'),
            meta: { requiresAuth: true, title: tr('NAT Traversal') }
          },
          {
            path: 'log-rotation',
            name: 'server-config-log-rotation',
            component: () => import('@/views/servers/config/security/LogRotationConfig.vue'),
            meta: { requiresAuth: true, title: tr('Log Rotation') }
          },
          {
            path: 'logging',
            name: 'server-config-logging',
            component: () => import('@/views/servers/config/LoggingConfig.vue'),
            meta: { requiresAuth: true, title: tr('Logging & Debug') }
          }
        ]
      },
      {
        path: 'routing',
        name: 'server-routing',
        component: () => import('@/views/servers/tabs/ServerRoutingTab.vue'),
        meta: {
          requiresAuth: true,
          title: tr('Server Routing')
        }
      },
      {
        path: 'monitoring',
        name: 'server-monitoring',
        component: () => import('@/views/servers/tabs/ServerMonitoringTab.vue'),
        meta: {
          requiresAuth: true,
          title: tr('Server Monitoring')
        }
      },
      {
        path: 'updates',
        name: 'server-updates',
        component: () => import('@/views/servers/tabs/SiteUpdatesTab.vue'),
        meta: {
          requiresAuth: true,
          title: tr('Server Updates')
        }
      },
      {
        path: 'logs',
        name: 'server-logs',
        component: () => import('@/views/servers/tabs/ServerLogsTab.vue'),
        meta: {
          requiresAuth: true,
          title: tr('Server Logs')
        }
      }
    ]
  },

  // ============================================================================
  // VPN MANAGEMENT (WireGuard + OpenVPN)
  // ============================================================================

  // VPN Overview Dashboard
  {
    path: '/vpn',
    name: 'VPNOverview',
    component: () => import('@/views/vpn/VPNOverview.vue'),
    meta: {
      requiresAuth: true,
      title: tr('VPN Overview')
    }
  },
  {
    path: '/vpn/active-shields',
    name: 'ActiveShields',
    component: () => import('@/views/vpn/ActiveShields.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Active Shields')
    }
  },

  {
    // The standalone ConnectClientsView is a thin wrapper around ConnectClientsTab
    // that never wired the tab's edit/delete/manage-routing events (those emit to a
    // parent), so all per-client actions were dead. The unified connect tab renders
    // the SAME tab WITH all handlers + modals wired, so redirect there instead of
    // duplicating that modal infrastructure.
    path: '/vpn/connect-clients',
    redirect: '/vpn/unified/connections/connect'
  },

  // WireGuard Management
  {
    path: '/vpn/wireguard',
    redirect: '/vpn/wireguard/interfaces',
    meta: {
      requiresAuth: true
    }
  },
  {
    path: '/vpn/wireguard/interfaces',
    name: 'WireGuardInterfaces',
    component: () => import('@/views/InterfacesView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('WireGuard Interfaces')
    }
  },
  {
    path: '/vpn/wireguard/peers',
    redirect: '/vpn/wireguard/peers/clients'
  },
  {
    path: '/vpn/wireguard/peers/:tab(clients|connect|exitpoints|geo|templates)',
    name: 'WireGuardPeers',
    component: () => import('@/views/PeersView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('WireGuard Peers')
    }
  },
  {
    path: '/vpn/wireguard/interfaces/:id',
    redirect: '/vpn/wireguard/interfaces',
    meta: {
      requiresAuth: true
    }
  },

  // OpenVPN Management
  {
    path: '/vpn/openvpn',
    redirect: '/vpn/openvpn/interfaces',
    meta: {
      requiresAuth: true
    }
  },
  {
    path: '/vpn/openvpn/interfaces',
    name: 'OpenVPNInterfaces',
    component: () => import('@/views/vpn/openvpn/OpenVPNInterfaces.vue'),
    meta: {
      requiresAuth: true,
      title: tr('OpenVPN Interfaces')
    }
  },
  {
    path: '/vpn/openvpn/interfaces/add',
    name: 'AddOpenVPNInterface',
    component: () => import('@/views/vpn/openvpn/AddOpenVPNInterface.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Add OpenVPN Interface')
    }
  },
  {
    path: '/vpn/openvpn/interfaces/:id',
    redirect: '/vpn/openvpn/interfaces',
    meta: {
      requiresAuth: true
    }
  },
  {
    path: '/vpn/openvpn/clients',
    redirect: '/vpn/openvpn/clients/overview'
  },
  {
    path: '/vpn/openvpn/clients/:tab(overview|exit-points|geo|templates)',
    name: 'OpenVPNClients',
    component: () => import('@/views/vpn/openvpn/OpenVPNClients.vue'),
    meta: {
      requiresAuth: true,
      title: tr('OpenVPN Clients')
    }
  },
  {
    path: '/vpn/openvpn/clients/:id',
    name: 'OpenVPNClientDetail',
    component: () => import('@/views/vpn/openvpn/OpenVPNClientDetail.vue'),
    meta: {
      requiresAuth: true,
      title: tr('OpenVPN Client Detail')
    }
  },
  {
    path: '/vpn/openvpn/pki',
    name: 'OpenVPNPKI',
    component: () => import('@/views/vpn/openvpn/OpenVPNPKI.vue'),
    meta: {
      requiresAuth: true,
      title: tr('OpenVPN PKI Management')
    }
  },
  {
    path: '/vpn/openvpn/pki/cas/:id',
    name: 'OpenVPNCADetail',
    component: () => import('@/views/vpn/openvpn/OpenVPNCADetail.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Certificate Authority Detail')
    }
  },
  {
    path: '/vpn/openvpn/pki/cas',
    redirect: '/vpn/openvpn/pki'
  },
  {
    path: '/vpn/openvpn/pki/cas/',
    redirect: '/vpn/openvpn/pki'
  },

  // Unified Certificates Management (OpenVPN + IPSec)
  {
    path: '/vpn/certificates',
    redirect: '/vpn/certificates/cas'
  },
  {
    path: '/vpn/certificates/:tab(cas|list)',
    name: 'UnifiedCertificates',
    component: () => import('@/views/vpn/certificates/UnifiedCertificatesView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('VPN Certificates')
    }
  },

  // IPSec/IKEv2 Management
  {
    path: '/vpn/ipsec',
    redirect: '/vpn/ipsec/interfaces',
    meta: {
      requiresAuth: true
    }
  },
  {
    path: '/vpn/ipsec/interfaces',
    name: 'IPSecInterfaces',
    component: () => import('@/views/vpn/ipsec/IPSecInterfaces.vue'),
    meta: {
      requiresAuth: true,
      title: tr('IPSec Interfaces')
    }
  },
  {
    path: '/vpn/ipsec/interfaces/add',
    name: 'AddIPSecInterface',
    component: () => import('@/views/vpn/ipsec/AddIPSecInterface.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Add IPSec Interface')
    }
  },
  {
    // Legacy IPSec-specific detail path. UnifiedInterfaceDetail.vue reads
    // route.params.protocol; mounting it directly here would call the
    // unified API with protocol=undefined and render an empty shell.
    // Redirect into the canonical unified path which carries the protocol
    // segment so the component can fetch correctly.
    path: '/vpn/ipsec/interfaces/:id',
    redirect: to => `/vpn/unified/interfaces/ipsec/${to.params.id}`,
    meta: {
      requiresAuth: true
    }
  },
  {
    path: '/vpn/ipsec/connections',
    redirect: '/vpn/ipsec/clients'
  },
  {
    path: '/vpn/ipsec/clients',
    redirect: '/vpn/ipsec/clients/overview'
  },
  {
    path: '/vpn/ipsec/clients/:tab(overview|exitpoints|geo|templates)',
    name: 'IPSecClients',
    component: () => import('@/views/vpn/ipsec/IPSecClients.vue'),
    meta: {
      requiresAuth: true,
      title: tr('IPSec Clients')
    }
  },
  {
    path: '/vpn/ipsec/connections/:id',
    redirect: to => `/vpn/ipsec/clients/${to.params.id}`
  },
  {
    path: '/vpn/ipsec/clients/:id',
    name: 'IPSecClientDetail',
    component: () => import('@/views/vpn/unified/UnifiedConnectionDetail.vue'),
    meta: {
      requiresAuth: true,
      title: tr('IPSec Client Detail')
    }
  },
  // ============================================================================
  // UNIFIED VPN MANAGEMENT (Protocol-Agnostic)
  // ============================================================================

  // Unified VPN Overview - redirects to interfaces
  {
    path: '/vpn/unified',
    redirect: '/vpn/unified/interfaces',
    meta: {
      requiresAuth: true
    }
  },

  // Unified VPN Interfaces (WireGuard + OpenVPN combined view)
  {
    path: '/vpn/unified/interfaces',
    name: 'UnifiedInterfaces',
    component: () => import('@/views/vpn/unified/UnifiedInterfacesView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('VPN Interfaces')
    }
  },

  // Unified VPN Interface Detail
  {
    path: '/vpn/unified/interfaces/:protocol/:id',
    name: 'UnifiedInterfaceDetail',
    component: () => import('@/views/vpn/unified/UnifiedInterfaceDetail.vue'),
    meta: {
      requiresAuth: true,
      title: tr('VPN Interface Detail')
    }
  },

  // Unified VPN Connections (WireGuard Peers + OpenVPN Clients combined)
  {
    path: '/vpn/unified/connections',
    redirect: '/vpn/unified/connections/overview'
  },
  {
    path: '/vpn/unified/connections/:tab(overview|connect|templates|site-to-site|gap-analyzer|migration-jobs)',
    name: 'UnifiedConnections',
    component: () => import('@/views/vpn/unified/UnifiedConnectionsView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('VPN Connections')
    }
  },

  // Unified VPN Connection Detail
  {
    path: '/vpn/unified/connections/:protocol/:id',
    name: 'UnifiedConnectionDetail',
    component: () => import('@/views/vpn/unified/UnifiedConnectionDetail.vue'),
    meta: {
      requiresAuth: true,
      title: tr('VPN Connection Detail')
    }
  },

  // Unified VPN Exit Points (WireGuard + OpenVPN overlay exits combined)
  {
    path: '/vpn/unified/exits',
    name: 'UnifiedExitPoints',
    component: () => import('@/views/vpn/unified/UnifiedExitPointsView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('VPN Exit Points')
    }
  },

  // Overlay Providers (Multi-hop VPN Exit Points). The old page
  // (views/overlay/OverlayProvidersUnified.vue) had no menu entry and its
  // actions were stubs or called routes that no longer exist (audit
  // 2026-12-21); exits are managed on /vpn/unified/exits.
  {
    path: '/overlay',
    redirect: '/vpn/unified/exits'
  },
  {
    path: '/overlay/providers',
    name: 'OverlayProviders',
    redirect: '/vpn/unified/exits'
  },

  // Legacy redirect - overlay exits are now in OpenVPN Clients tab
  {
    path: '/vpn/overlay/exits',
    redirect: '/vpn/openvpn/clients'
  },
  {
    path: '/vpn/openvpn-overlay',
    redirect: '/vpn/unified/exits'
  },

  // Backwards compatibility redirects
  {
    path: '/interfaces',
    redirect: '/vpn/wireguard/interfaces'
  },
  {
    path: '/peers',
    redirect: '/vpn/wireguard/peers'
  },

  // Web Access (browser-based reverse proxy)
  {
    path: '/web-access',
    name: 'WebAccess',
    component: () => import('@/views/WebAccessView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Web Access')
    }
  },

  // User Management
  {
    path: '/users',
    redirect: '/users/list'
  },
  {
    path: '/users/:tab(list|groups|devices|ldap)',
    name: 'Users',
    component: () => import('@/views/UsersView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Users')
    }
  },
  // Access Control
  {
    path: '/access-control',
    redirect: '/access-control/network-access'
  },
  {
    path: '/access-control/:tab(network-access|firewall-rules|access-topology|device-posture|traffic-flows|api-keys)',
    name: 'AccessControl',
    component: () => import('@/views/AccessControlView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Access Control')
    }
  },
  // Security Center
  {
    path: '/security',
    redirect: '/security/metrics'
  },
  {
    path: '/security/:tab(metrics|bans|intrusion|analytics|audit|geo)',
    name: 'Security',
    component: () => import('@/views/SecurityView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Security')
    }
  },
  // Audit Log
  {
    path: '/audit-log',
    name: 'AuditLog',
    component: () => import('@/views/AuditLogView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Audit Log')
    }
  },
  // Security Alerts
  {
    path: '/alerts',
    name: 'Alerts',
    component: () => import('@/views/AlertsView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Security Alerts')
    }
  },
  // Stored alerts and what was sent to whom
  {
    path: '/notifications',
    name: 'Notifications',
    component: () => import('@/views/NotificationsView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Notifications')
    }
  },
  // Analytics Center
  {
    path: '/analytics',
    redirect: '/analytics/security'
  },
  {
    path: '/analytics/:tab(security|network|vpn|peers|fragmentation|live-traffic|live-attacks)',
    name: 'Analytics',
    component: () => import('@/views/AnalyticsView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Analytics')
    }
  },
  // Site Health - redirect to /sites/site-health child route
  {
    path: '/sites/health',
    redirect: '/sites/site-health'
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
      title: tr('Networks')
    }
  },
  {
    path: '/connectivity/templates',
    name: 'RouteTemplates',
    component: () => import('@/views/connectivity/RouteTemplatesView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Route Templates')
    }
  },
  {
    path: '/connectivity/groups',
    name: 'AgentGroups',
    component: () => import('@/views/connectivity/AgentGroupsView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Agent Groups')
    }
  },
  {
    path: '/connectivity/network-groups',
    name: 'NetworkGroups',
    component: () => import('@/views/connectivity/NetworkGroupsView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Network Groups')
    }
  },
  {
    path: '/connectivity/assignments',
    name: 'RouteAssignments',
    component: () => import('@/views/connectivity/RouteAssignmentsView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Route Assignments')
    }
  },
  {
    path: '/connectivity/domain-routing',
    name: 'DomainRouting',
    component: () => import('@/views/connectivity/DomainRoutingView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Domain Routing')
    }
  },
  {
    path: '/connectivity/services',
    name: 'ServiceDiscovery',
    component: () => import('@/views/connectivity/ServiceDiscoveryView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Service Discovery')
    }
  },
  {
    path: '/connectivity/site-to-site',
    name: 'SiteToSite',
    component: () => import('@/views/connectivity/SiteToSiteView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Site-to-Site')
    }
  },
  // Legacy redirect - access control moved to /access-control
  {
    path: '/access',
    redirect: '/access-control'
  },
  // Documentation
  {
    path: '/documentation',
    name: 'Documentation',
    component: () => import('@/views/DocumentationView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Documentation')
    }
  },
  // Maintenance (System & Worker Management)
  {
    path: '/maintenance',
    redirect: '/maintenance/aggregation'
  },
  {
    path: '/maintenance/:tab(aggregation|database|backup)',
    name: 'Maintenance',
    component: () => import('@/views/maintenance/MaintenanceView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Maintenance')
    }
  },
  // Tools
  {
    path: '/tools',
    redirect: '/tools/subnet-calculator'
  },
  {
    path: '/tools/:tab(subnet-calculator|mtu-discovery)',
    name: 'Tools',
    component: () => import('@/views/tools/ToolsView.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Tools')
    }
  },
  // Settings (Unified Settings)
  {
    path: '/settings',
    name: 'Settings',
    component: () => import('@/views/SettingsViewNew.vue'),
    meta: {
      requiresAuth: true,
      title: tr('Settings')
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
            meta: { requiresAuth: true, title: tr('SSL Configuration') }
          },
          {
            path: 'system',
            name: 'settings-system',
            component: () => import('@/views/UnifiedSettingsView.vue'),
            meta: { requiresAuth: true, title: tr('System Configuration'), defaultTab: 'system' }
          },
          {
            path: 'oauth',
            name: 'settings-oauth',
            component: () => import('@/views/settings/OAuthProviders.vue'),
            meta: { requiresAuth: true, title: tr('OAuth Providers') }
          },
          {
            path: 'email',
            name: 'settings-email',
            component: () => import('@/views/settings/EmailSettings.vue'),
            meta: { requiresAuth: true, title: tr('Email & SMTP Configuration') }
          },
          {
            path: 'tools',
            name: 'settings-tools',
            component: () => import('@/views/settings/ToolsSettings.vue'),
            meta: { requiresAuth: true, title: tr('Tools') }
          },
          {
            path: 'data-retention',
            name: 'settings-data-retention',
            component: () => import('@/views/settings/DataRetention.vue'),
            meta: { requiresAuth: true, title: tr('Data Retention') }
          },
          {
            path: 'dns',
            name: 'settings-dns',
            component: () => import('@/views/settings/DnsSettingsView.vue'),
            meta: { requiresAuth: true, title: tr('DNS Configuration') }
          },
          {
            path: 'threat-intel',
            name: 'settings-threat-intel',
            component: () => import('@/views/settings/ThreatIntelSettings.vue'),
            meta: { requiresAuth: true, title: tr('Threat Intelligence') }
          },
          {
            path: 'disk-cleanup',
            name: 'settings-disk-cleanup',
            component: () => import('@/views/settings/DiskCleanupSettings.vue'),
            meta: { requiresAuth: true, title: tr('Disk Cleanup') }
          },
          {
            path: 'maintenance',
            name: 'settings-maintenance',
            component: () => import('@/views/settings/DatabaseMaintenance.vue'),
            meta: { requiresAuth: true, title: tr('Database Maintenance') }
          },
          {
            path: 'encryption',
            name: 'settings-encryption',
            component: () => import('@/views/settings/EncryptionSettings.vue'),
            meta: { requiresAuth: true, title: tr('Encryption') }
          },
          {
            path: 'updates',
            name: 'settings-updates',
            component: () => import('@/views/settings/SystemUpdates.vue'),
            meta: { requiresAuth: true, title: tr('System Updates') }
          },
          {
            path: 'nat-traversal',
            name: 'settings-nat-traversal',
            component: () => import('@/views/settings/NATTraversalSettings.vue'),
            meta: { requiresAuth: true, title: tr('NAT Traversal') }
          },
          {
            path: 'web-access',
            name: 'settings-web-access',
            component: () => import('@/views/settings/WebAccessSettings.vue'),
            meta: { requiresAuth: true, title: tr('Web Access') }
          },
          {
            path: 'branding',
            name: 'settings-branding',
            component: () => import('@/views/settings/Custom404Settings.vue'),
            meta: { requiresAuth: true, title: tr('Custom 404') }
          },
          {
            path: 'log-rotation',
            name: 'settings-log-rotation',
            component: () => import('@/views/settings/LogRotationSettings.vue'),
            meta: { requiresAuth: true, title: tr('Log Rotation') }
          },
          {
            path: 'digital-twin',
            name: 'settings-digital-twin',
            component: () => import('@/views/settings/DigitalTwinSettings.vue'),
            meta: { requiresAuth: true, title: tr('Digital Twin Autosync') }
          },
          {
            path: 'compliance',
            name: 'settings-compliance',
            component: () => import('@/views/settings/ComplianceReporting.vue'),
            meta: { requiresAuth: true, title: tr('Compliance Reporting') }
          }
        ]
      }
    ]
  },
  // Legacy redirect - LDAP sync moved to /users/ldap
  {
    path: '/settings/ldap-sync',
    redirect: '/users/ldap'
  },
  // User Settings (for user dropdown)
  {
    path: '/user-settings/:tab?',
    name: 'UserSettings',
    component: () => import('@/views/UserSettingsView.vue'),
    props: true,
    meta: {
      requiresAuth: true,
      title: tr('User Settings')
    }
  },

  // TV device-code linking ("Link a TV"). Accessible to any logged-in user
  // (portalRoute so the 'user' role passes the guard); standalone card layout.
  {
    path: '/link',
    name: 'LinkTV',
    component: () => import('@/views/LinkTVView.vue'),
    meta: {
      requiresAuth: true,
      portalRoute: true,
      hideSidebar: true,
      // Console "auth" chrome (animated mesh + card), matching the login redesign.
      layout: 'auth',
      title: tr('Link a TV')
    }
  },

  // User Self-Service Portal
  {
    path: '/portal',
    name: 'PortalDashboard',
    component: () => import('@/views/portal/PortalDashboard.vue'),
    meta: {
      requiresAuth: true,
      portalRoute: true,
      hideSidebar: true,
      layout: 'blank',
      title: tr('My Dashboard')
    }
  },
  {
    path: '/portal/devices',
    name: 'PortalDevices',
    component: () => import('@/views/portal/PortalDevices.vue'),
    meta: {
      requiresAuth: true,
      portalRoute: true,
      hideSidebar: true,
      layout: 'blank',
      title: tr('My Devices')
    }
  },
  {
    path: '/portal/security',
    name: 'PortalSecurity',
    component: () => import('@/views/portal/PortalSecurity.vue'),
    meta: {
      requiresAuth: true,
      portalRoute: true,
      hideSidebar: true,
      layout: 'blank',
      title: tr('Security Settings')
    }
  },
  // API-only user landing page (no sidebar, auth layout)
  {
    path: '/api-access',
    name: 'APIAccess',
    component: () => import('@/views/portal/APIAccessView.vue'),
    meta: {
      requiresAuth: true,
      hideSidebar: true,
      title: tr('API Access')
    }
  },

  // Error pages
  {
    path: '/403',
    name: 'Forbidden',
    component: () => import('@/views/errors/ForbiddenView.vue'),
    meta: {
      title: tr('Access Denied')
    }
  },
  {
    path: '/404',
    name: 'NotFound',
    component: () => import('@/views/errors/NotFoundView.vue'),
    meta: {
      title: tr('Page Not Found')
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

    // initAuth() above hydrated the user from the httpOnly auth-token cookie via
    // /api/v1/auth/me. isAuthenticated is keyed off user.value, so this reliably
    // distinguishes a real cookie-backed session from a logged-out visitor (a
    // csrf-token cookie alone is set for everyone and must NOT gate access).
    if (!authStore.isAuthenticated) {
      return next({
        name: 'Login',
        query: { redirect: to.fullPath }
      })
    }

    // Role-based routing enforcement
    const userRole = authStore.user?.role || ''

    if (userRole === 'api') {
      // API users can only see the API access page
      if (to.name !== 'APIAccess') {
        return next({ name: 'APIAccess' })
      }
    } else if (userRole === 'user') {
      // User role can only access portal routes
      if (!to.meta.portalRoute && to.name !== 'APIAccess') {
        return next({ name: 'PortalDashboard' })
      }
    }
    // admin role has unrestricted access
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
