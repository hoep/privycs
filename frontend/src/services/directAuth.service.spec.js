import { describe, it, expect, beforeEach } from 'vitest'
import directAuth from './directAuth.service'

// directAuth.service.js is a self-contained client-side mock auth provider
// (no network client to stub). These tests pin its current behaviour.

describe('directAuth.service', () => {
  describe('login', () => {
    it('should return tokens and a sanitized user for valid admin credentials', async () => {
      const res = await directAuth.login({
        email: 'admin@privycs.com',
        password: 'admin123'
      })

      expect(res.success).toBe(true)
      expect(res.expiresIn).toBe(3600)
      expect(typeof res.accessToken).toBe('string')
      expect(res.accessToken.startsWith('access_')).toBe(true)
      expect(res.refreshToken.startsWith('refresh_')).toBe(true)
      // password must never be echoed back in the user object
      expect(res.user).not.toHaveProperty('password')
      expect(res.user.email).toBe('admin@privycs.com')
      expect(res.user.roles).toContain('admin')
    })

    it('should reject an unknown email', async () => {
      await expect(
        directAuth.login({ email: 'nobody@privycs.com', password: 'x' })
      ).rejects.toThrow('Invalid email or password')
    })

    it('should reject a wrong password', async () => {
      await expect(
        directAuth.login({ email: 'user@privycs.com', password: 'wrong' })
      ).rejects.toThrow('Invalid email or password')
    })
  })

  describe('refreshToken', () => {
    it('should issue new tokens for a valid refresh token', async () => {
      const res = await directAuth.refreshToken('refresh_user_demo_001_abc_123')
      expect(res.accessToken.startsWith('access_')).toBe(true)
      expect(res.refreshToken.startsWith('refresh_')).toBe(true)
      expect(res.expiresIn).toBe(3600)
    })

    it('should reject a token that is missing or not prefixed with refresh_', async () => {
      await expect(directAuth.refreshToken('access_bad')).rejects.toThrow('Invalid refresh token')
      await expect(directAuth.refreshToken('')).rejects.toThrow('Invalid refresh token')
    })
  })

  describe('logout', () => {
    it('should resolve with success', async () => {
      await expect(directAuth.logout('session-1')).resolves.toEqual({ success: true })
    })
  })

  describe('generateToken', () => {
    it('should embed the type and user id and produce unique values', () => {
      const a = directAuth.generateToken('access', 'u1')
      const b = directAuth.generateToken('access', 'u1')
      expect(a.startsWith('access_u1_')).toBe(true)
      expect(a).not.toBe(b)
    })
  })

  describe('healthCheck', () => {
    it('should report a healthy direct-auth-service', async () => {
      const res = await directAuth.healthCheck()
      expect(res.status).toBe('healthy')
      expect(res.service).toBe('direct-auth-service')
      expect(typeof res.timestamp).toBe('string')
    })
  })
})
