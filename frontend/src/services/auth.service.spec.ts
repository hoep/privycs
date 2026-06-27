import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// auth.service.ts imports apiRequest from '../config/api.js' (app-local).
vi.mock('../config/api.js', () => ({ apiRequest: vi.fn() }))

import { apiRequest } from '../config/api.js'
import { authService } from './auth.service'

const mockedApiRequest = vi.mocked(apiRequest)
const lastCall = () => mockedApiRequest.mock.calls[mockedApiRequest.mock.calls.length - 1]

describe('authService', () => {
  beforeEach(() => {
    mockedApiRequest.mockResolvedValue({ token: 't', user: {} })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('login POSTs JSON-stringified credentials and returns the response', async () => {
    const creds = { email: 'a@b.c', password: 'pw' }
    const res = await authService.login(creds as any)
    const [url, opts] = lastCall()
    expect(url).toBe('/api/v1/auth/login')
    expect(opts.method).toBe('POST')
    expect(opts.body).toBe(JSON.stringify(creds))
    expect(res).toEqual({ token: 't', user: {} })
  })

  it('register POSTs the user data to the register endpoint', async () => {
    const data = { email: 'x@y.z', password: 'pw', firstName: 'A' }
    await authService.register(data as any)
    const [url, opts] = lastCall()
    expect(url).toBe('/api/v1/auth/register')
    expect(opts.body).toBe(JSON.stringify(data))
  })

  it('logout sends the token as a Bearer Authorization header', async () => {
    await authService.logout('tok-1')
    const [url, opts] = lastCall()
    expect(url).toBe('/api/v1/auth/logout')
    expect(opts.method).toBe('POST')
    expect(opts.headers.Authorization).toBe('Bearer tok-1')
  })

  it('verifyTOTP carries the intermediate token and the code body', async () => {
    await authService.verifyTOTP('inter-tok', '123456')
    const [url, opts] = lastCall()
    expect(url).toBe('/api/v1/auth/mfa/totp')
    expect(opts.headers.Authorization).toBe('Bearer inter-tok')
    expect(opts.body).toBe(JSON.stringify({ code: '123456' }))
  })

  it('verifyBackupCode targets the backup-code endpoint with the code body', async () => {
    await authService.verifyBackupCode('inter-tok', 'BACKUP-1')
    const [url, opts] = lastCall()
    expect(url).toBe('/api/v1/auth/mfa/backup-code')
    expect(opts.headers.Authorization).toBe('Bearer inter-tok')
    expect(opts.body).toBe(JSON.stringify({ code: 'BACKUP-1' }))
  })

  it('refreshToken wraps the refresh token in a refreshToken body', async () => {
    await authService.refreshToken('refresh-xyz')
    const [url, opts] = lastCall()
    expect(url).toBe('/api/v1/auth/refresh')
    expect(opts.method).toBe('POST')
    expect(opts.body).toBe(JSON.stringify({ refreshToken: 'refresh-xyz' }))
  })

  it('updateProfile PUTs the profile data with an auth header', async () => {
    await authService.updateProfile({ firstName: 'New' } as any, 'tok-2')
    const [url, opts] = lastCall()
    expect(url).toBe('/api/v1/auth/profile')
    expect(opts.method).toBe('PUT')
    expect(opts.headers.Authorization).toBe('Bearer tok-2')
    expect(opts.body).toBe(JSON.stringify({ firstName: 'New' }))
  })

  it('changePassword POSTs old/new passwords with the token header', async () => {
    await authService.changePassword('old', 'new', 'tok-3')
    const [url, opts] = lastCall()
    expect(url).toBe('/api/v1/auth/change-password')
    expect(opts.headers.Authorization).toBe('Bearer tok-3')
    expect(opts.body).toBe(JSON.stringify({ oldPassword: 'old', newPassword: 'new' }))
  })

  it('forgotPassword and resetPassword hit their unauthenticated endpoints', async () => {
    await authService.forgotPassword('me@example.com')
    expect(lastCall()[0]).toBe('/api/v1/auth/forgot-password')
    expect(lastCall()[1].body).toBe(JSON.stringify({ email: 'me@example.com' }))

    await authService.resetPassword('reset-tok', 'newpw')
    expect(lastCall()[0]).toBe('/api/v1/auth/reset-password')
    expect(lastCall()[1].body).toBe(JSON.stringify({ token: 'reset-tok', password: 'newpw' }))
  })

  it('propagates a rejected apiRequest from login', async () => {
    mockedApiRequest.mockRejectedValue(new Error('401'))
    await expect(authService.login({ email: 'a', password: 'b' } as any)).rejects.toThrow('401')
  })
})
