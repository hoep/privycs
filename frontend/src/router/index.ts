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
  
  // Server Management
  {
    path: '/servers',
    name: 'Servers',
    component: () => import('@/views/ServersView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Servers'
    }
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
  // Settings (Server Settings)
  {
    path: '/settings',
    name: 'Settings',
    component: () => import('@/views/ServerSettingsView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Server Settings'
    }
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
  const authStore = useAuthStore()
  
  // Check if route requires authentication
  if (to.meta.requiresAuth) {
    // Check if user is authenticated
    if (!authStore.isAuthenticated) {
      // Redirect to login with return URL
      return next({
        name: 'Login',
        query: { redirect: to.fullPath }
      })
    }
    
    // Check role requirements
    if (to.meta.requiresRole) {
      const requiredRole = to.meta.requiresRole as string
      if (!authStore.hasRole(requiredRole)) {
        // Redirect to forbidden page
        return next({ name: 'Forbidden' })
      }
    }
  }
  
  // If authenticated and trying to access auth pages, redirect to dashboard
  if (!to.meta.requiresAuth && authStore.isAuthenticated && to.name !== 'Dashboard') {
    if (['Login', 'Register', 'ForgotPassword'].includes(to.name as string)) {
      return next({ name: 'Dashboard' })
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