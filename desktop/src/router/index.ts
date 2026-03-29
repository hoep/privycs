import { createRouter, createWebHashHistory } from 'vue-router'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: '/',
      redirect: '/connection',
    },
    {
      path: '/enrollment',
      name: 'enrollment',
      component: () => import('@/views/EnrollmentFlow.vue'),
    },
    {
      path: '/connection',
      name: 'connection',
      component: () => import('@/views/ConnectionView.vue'),
    },
    {
      path: '/servers',
      name: 'servers',
      component: () => import('@/views/ServerSelector.vue'),
    },
    {
      path: '/protocol',
      name: 'protocol',
      component: () => import('@/views/ProtocolSelector.vue'),
    },
    {
      path: '/settings',
      name: 'settings',
      component: () => import('@/views/SettingsView.vue'),
    },
    {
      path: '/logs',
      name: 'logs',
      component: () => import('@/views/LogsView.vue'),
    },
  ],
})

export default router
