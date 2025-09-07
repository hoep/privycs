<template>
  <div class="page-container">
    <div class="page-header">
      <h1 class="page-title">User Management</h1>
      <p class="page-subtitle">Manage user accounts and access permissions</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-4 gap-6">
      <!-- User Stats -->
      <div class="lg:col-span-4 grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div class="stat-card">
          <div class="stat-icon bg-primary-100 text-primary-600">
            <UserGroupIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ totalUsers }}</div>
            <div class="stat-label">Total Users</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-secondary-100 text-secondary-600">
            <CheckCircleIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ activeUsers }}</div>
            <div class="stat-label">Active Users</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-warning-100 text-warning-600">
            <ClockIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ onlineUsers }}</div>
            <div class="stat-label">Online Now</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-danger-100 text-danger-600">
            <ExclamationTriangleIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ pendingUsers }}</div>
            <div class="stat-label">Pending Approval</div>
          </div>
        </div>
      </div>

      <!-- Users List -->
      <div class="lg:col-span-3">
        <div class="card">
          <div class="card-header">
            <h2 class="card-title">Users</h2>
            <button class="btn btn-primary btn-sm">
              <UserPlusIcon class="h-4 w-4 mr-2" />
              Add User
            </button>
          </div>
          <div class="card-content">
            <div class="space-y-4">
              <div
                v-for="user in users"
                :key="user.id"
                class="user-item"
              >
                <div class="flex items-center">
                  <div class="user-avatar">
                    <span class="user-initials">{{ user.initials }}</span>
                  </div>
                  <div class="ml-3">
                    <h3 class="text-sm font-medium text-text">{{ user.name }}</h3>
                    <p class="text-xs text-text-muted">{{ user.email }}</p>
                  </div>
                </div>
                <div class="flex items-center space-x-4">
                  <span class="text-xs text-text-muted">{{ user.role }}</span>
                  <div class="flex items-center space-x-2">
                    <div class="user-status" :class="user.status === 'online' ? 'online' : 'offline'"></div>
                    <span class="badge" :class="getBadgeClass(user.status)">
                      {{ user.status }}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- User Management Tools -->
      <div class="lg:col-span-1">
        <div class="card">
          <div class="card-header">
            <h2 class="card-title">Management</h2>
          </div>
          <div class="card-content">
            <div class="space-y-3">
              <button class="action-button">
                <UserPlusIcon class="h-5 w-5" />
                <span>Create User</span>
              </button>
              <button class="action-button">
                <KeyIcon class="h-5 w-5" />
                <span>Manage Roles</span>
              </button>
              <button class="action-button">
                <ShieldCheckIcon class="h-5 w-5" />
                <span>Permissions</span>
              </button>
              <button class="action-button">
                <ChartBarIcon class="h-5 w-5" />
                <span>User Activity</span>
              </button>
              <button class="action-button">
                <DocumentIcon class="h-5 w-5" />
                <span>Export Users</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  UserGroupIcon,
  CheckCircleIcon,
  ClockIcon,
  ExclamationTriangleIcon,
  UserPlusIcon,
  KeyIcon,
  ShieldCheckIcon,
  ChartBarIcon,
  DocumentIcon
} from '@heroicons/vue/24/outline'

// Real user data from API
const users = ref([])
const totalUsers = ref(0)
const activeUsers = ref(0)
const onlineUsers = ref(0)
const pendingUsers = ref(0)

// Load real user data from API
const loadUsersData = async () => {
  try {
    const response = await fetch('/api/users')
    if (!response.ok) {
      throw new Error('Failed to fetch users data')
    }
    
    const data = await response.json()
    users.value = data.map((user: any) => ({
      id: user.id,
      name: `${user.firstName} ${user.lastName}`,
      email: user.email,
      initials: `${user.firstName.charAt(0)}${user.lastName.charAt(0)}`,
      role: user.roles.includes('admin') ? 'Administrator' : 'User',
      status: user.isActive ? 'online' : 'offline'
    }))
    
    // Calculate real stats from user data
    totalUsers.value = users.value.length
    activeUsers.value = users.value.filter((user: any) => user.status === 'online').length
    onlineUsers.value = activeUsers.value // Same as active for now
    pendingUsers.value = 0 // Would need to implement pending status
    
    console.log('Real users data loaded:', data)
  } catch (error) {
    console.error('Failed to load users data:', error)
    // Keep empty arrays if API fails - no fake data fallback
  }
}

onMounted(() => {
  loadUsersData()
  console.log('Users page mounted - loading real data')
})

function getBadgeClass(status: string) {
  switch (status) {
    case 'online':
      return 'badge-success'
    case 'offline':
      return 'badge-secondary'
    case 'pending':
      return 'badge-warning'
    default:
      return 'badge-secondary'
  }
}
</script>

<style scoped>
.user-item {
  @apply flex items-center justify-between p-3 rounded-lg border border-border hover:bg-surface-secondary transition-colors;
}

.user-avatar {
  @apply w-8 h-8 rounded-full bg-primary-100 flex items-center justify-center;
}

.user-initials {
  @apply text-xs font-medium text-primary-600;
}

.user-status {
  @apply w-2 h-2 rounded-full;
}

.user-status.online {
  @apply bg-green-500;
}

.user-status.offline {
  @apply bg-gray-400;
}

.action-button {
  @apply w-full flex items-center space-x-3 px-3 py-2 text-left text-sm text-text-secondary hover:text-text hover:bg-surface-secondary rounded-md transition-colors;
}
</style>