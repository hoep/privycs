// Authentication Types - Privycs 2.0
// Type-safe authentication system

export interface User {
  id: string
  email: string
  first_name: string
  last_name: string
  role: string
  is_active: boolean
  mfa_enabled: boolean
  totp_enabled: boolean
  passkey_enabled: boolean
  last_login?: string
  created_at: string
  updated_at: string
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
  success: boolean
  token: string
  refresh_token: string
  user: User
  message: string
  requires_mfa?: boolean
  available_methods?: string[]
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