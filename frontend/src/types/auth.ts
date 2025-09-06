// Authentication Types - Privycs 2.0
// ULTRATHINK: Type-safe authentication system

export interface User {
  id: string
  email: string
  firstName: string
  lastName: string
  displayName: string
  avatar?: string
  roles: string[]
  permissions?: string[]
  isActive: boolean
  lastLoginAt?: Date
  createdAt: Date
  updatedAt: Date
}

export interface LoginCredentials {
  email: string
  password: string
  rememberMe?: boolean
}

export interface RegisterData {
  email: string
  password: string
  firstName: string
  lastName: string
  terms: boolean
}

export interface AuthToken {
  accessToken: string
  refreshToken: string
  expiresIn: number
  tokenType: string
}

export interface AuthResponse {
  user: User
  accessToken: string
  refreshToken: string
  expiresIn: number
}

export interface PasswordChangeRequest {
  oldPassword: string
  newPassword: string
  confirmPassword: string
}

export interface ForgotPasswordRequest {
  email: string
}

export interface ResetPasswordRequest {
  token: string
  password: string
  confirmPassword: string
}

export interface MFASetupRequest {
  secret: string
  code: string
}

export interface MFAVerifyRequest {
  code: string
}

// Role-based access control
export enum UserRole {
  ADMIN = 'admin',
  MANAGER = 'manager',
  USER = 'user',
  VIEWER = 'viewer'
}

export enum Permission {
  // Server management
  SERVERS_READ = 'servers:read',
  SERVERS_WRITE = 'servers:write',
  SERVERS_DELETE = 'servers:delete',
  
  // Interface management
  INTERFACES_READ = 'interfaces:read',
  INTERFACES_WRITE = 'interfaces:write',
  INTERFACES_DELETE = 'interfaces:delete',
  
  // User management
  USERS_READ = 'users:read',
  USERS_WRITE = 'users:write',
  USERS_DELETE = 'users:delete',
  
  // Security
  SECURITY_READ = 'security:read',
  SECURITY_WRITE = 'security:write',
  AUDIT_READ = 'audit:read',
  
  // Analytics
  ANALYTICS_READ = 'analytics:read',
  
  // Settings
  SETTINGS_READ = 'settings:read',
  SETTINGS_WRITE = 'settings:write',
}