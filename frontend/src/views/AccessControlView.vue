<template>
  <div class="page-container">
    <div class="page-header">
      <h1 class="page-title">Access Control</h1>
      <p class="page-subtitle">Manage permissions and access policies</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Access Control Overview -->
      <div class="lg:col-span-3 grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        <div class="stat-card">
          <div class="stat-icon bg-primary-100 text-primary-600">
            <KeyIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ totalRoles }}</div>
            <div class="stat-label">Roles Defined</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-secondary-100 text-secondary-600">
            <LockClosedIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ activePolicies }}</div>
            <div class="stat-label">Active Policies</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-warning-100 text-warning-600">
            <ExclamationTriangleIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ pendingRequests }}</div>
            <div class="stat-label">Pending Requests</div>
          </div>
        </div>
      </div>

      <!-- Roles Management -->
      <div class="lg:col-span-2">
        <div class="card mb-6">
          <div class="card-header">
            <h2 class="card-title">Roles & Permissions</h2>
            <button class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4 mr-2" />
              Create Role
            </button>
          </div>
          <div class="card-content">
            <div class="space-y-4">
              <div
                v-for="role in roles"
                :key="role.id"
                class="role-item"
              >
                <div>
                  <h3 class="text-sm font-medium text-text">{{ role.name }}</h3>
                  <p class="text-xs text-text-muted">{{ role.description }}</p>
                  <div class="flex flex-wrap gap-1 mt-2">
                    <span
                      v-for="permission in role.permissions"
                      :key="permission"
                      class="permission-badge"
                    >
                      {{ permission }}
                    </span>
                  </div>
                </div>
                <div class="flex items-center space-x-2">
                  <span class="text-xs text-text-muted">{{ role.users }} users</span>
                  <button class="btn btn-secondary btn-xs">Edit</button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Access Policies -->
        <div class="card">
          <div class="card-header">
            <h2 class="card-title">Access Policies</h2>
            <button class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4 mr-2" />
              New Policy
            </button>
          </div>
          <div class="card-content">
            <div class="space-y-3">
              <div
                v-for="policy in policies"
                :key="policy.id"
                class="policy-item"
              >
                <div>
                  <h4 class="text-sm font-medium text-text">{{ policy.name }}</h4>
                  <p class="text-xs text-text-muted">{{ policy.description }}</p>
                </div>
                <span class="badge" :class="policy.status === 'active' ? 'badge-success' : 'badge-warning'">
                  {{ policy.status }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Quick Actions -->
      <div class="lg:col-span-1">
        <div class="card">
          <div class="card-header">
            <h2 class="card-title">Quick Actions</h2>
          </div>
          <div class="card-content">
            <div class="space-y-3">
              <button class="action-button">
                <UserGroupIcon class="h-5 w-5" />
                <span>Assign Roles</span>
              </button>
              <button class="action-button">
                <Cog6ToothIcon class="h-5 w-5" />
                <span>Policy Settings</span>
              </button>
              <button class="action-button">
                <ChartBarIcon class="h-5 w-5" />
                <span>Access Reports</span>
              </button>
              <button class="action-button">
                <DocumentIcon class="h-5 w-5" />
                <span>Audit Log</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import {
  KeyIcon,
  LockClosedIcon,
  ExclamationTriangleIcon,
  PlusIcon,
  UserGroupIcon,
  Cog6ToothIcon,
  ChartBarIcon,
  DocumentIcon
} from '@heroicons/vue/24/outline'

const roles = ref([
  {
    id: 1,
    name: 'Administrator',
    description: 'Full system access and management',
    permissions: ['read', 'write', 'delete', 'admin'],
    users: 3
  },
  {
    id: 2,
    name: 'VPN Manager',
    description: 'Manage VPN servers and configurations',
    permissions: ['read', 'write', 'vpn-manage'],
    users: 5
  },
  {
    id: 3,
    name: 'User',
    description: 'Basic VPN access',
    permissions: ['read', 'vpn-connect'],
    users: 15
  }
])

const policies = ref([
  {
    id: 1,
    name: 'VPN Access Policy',
    description: 'Controls VPN server access',
    status: 'active'
  },
  {
    id: 2,
    name: 'Admin Panel Access',
    description: 'Controls admin interface access',
    status: 'active'
  },
  {
    id: 3,
    name: 'API Access Policy',
    description: 'Controls API endpoint access',
    status: 'inactive'
  }
])

const totalRoles = ref(8)
const activePolicies = ref(12)
const pendingRequests = ref(3)
</script>

<style scoped>
.role-item {
  @apply flex items-start justify-between p-3 rounded-lg border border-border hover:bg-surface-secondary transition-colors;
}

.policy-item {
  @apply flex items-center justify-between p-2 rounded border border-border;
}

.permission-badge {
  @apply inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-primary-100 text-primary-700;
}

.action-button {
  @apply w-full flex items-center space-x-3 px-3 py-2 text-left text-sm text-text-secondary hover:text-text hover:bg-surface-secondary rounded-md transition-colors;
}
</style>
