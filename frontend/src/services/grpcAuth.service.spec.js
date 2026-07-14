// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// grpcAuth.service.js wires a singleton against generated gRPC-Web stubs.
// We mock ONLY the app-local generated proto modules (not any shared lib):
//   - ../proto/generated/proto/common/common_pb.js
//   - ../proto/generated/proto/user/user_pb.js
//   - ../proto/generated/proto/user/user_grpc_web_pb.js
// The two *_pb side-effect imports populate window.proto with builder classes;
// we replicate that here. The grpc client's RPC methods are driven through a
// shared `rpcImpl` we can swap per-test to resolve or reject the callback.

// Establish the global proto namespace BEFORE the service module is imported.
// The service captures `const { proto } = window` at module top-level, which the
// ESM loader runs before any non-hoisted top-level statement here, so the
// assignment must live inside a vi.hoisted() block.
vi.hoisted(() => {
  const mk = () => {
    const m = {}
    ;['setMetadata', 'setEmail', 'setPassword', 'setDeviceId', 'setRememberMe',
      'setRefreshToken', 'setToken', 'setSessionId', 'setService',
      'setRequestId', 'setTimestamp', 'setClientInfo'].forEach((n) => { m[n] = () => {} })
    return m
  }
  globalThis.proto = {
    privycs: {
      user: { v1: {
        LoginRequest: function () { return mk() },
        RefreshTokenRequest: function () { return mk() },
        LogoutRequest: function () { return mk() },
        ValidateTokenRequest: function () { return mk() }
      } },
      common: { v1: {
        RequestMetadata: function () { return mk() },
        HealthCheckRequest: function () { return mk() }
      } }
    }
  }
})

// rpcImpl(methodName, request, metadata) -> { err, response }. Shared, swappable
// per-test. Routed through a hoisted global hook so the (also hoisted) vi.mock
// factory and the singleton-constructing import can both read it.
const hooks = vi.hoisted(() => {
  const h = {
    rpcImpl: () => ({ err: null, response: {} }),
    ctorArgs: []
  }
  globalThis.__grpcTestHooks = {
    rpc: (...a) => h.rpcImpl(...a),
    ctor: (args) => h.ctorArgs.push(args)
  }
  return h
})
function setRpc (fn) { hooks.rpcImpl = fn }

vi.mock('../proto/generated/proto/common/common_pb.js', () => ({}))
vi.mock('../proto/generated/proto/user/user_pb.js', () => ({}))
vi.mock('../proto/generated/proto/user/user_grpc_web_pb.js', () => {
  class FakeUserServiceClient {
    constructor (...args) { window.__grpcTestHooks.ctor(args) }
    _invoke (name, request, meta, cb) {
      const { err, response } = window.__grpcTestHooks.rpc(name, request, meta)
      cb(err, response)
    }
    login (req, meta, cb) { this._invoke('login', req, meta, cb) }
    refreshToken (req, meta, cb) { this._invoke('refreshToken', req, meta, cb) }
    logout (req, meta, cb) { this._invoke('logout', req, meta, cb) }
    validateToken (req, meta, cb) { this._invoke('validateToken', req, meta, cb) }
    healthCheck (req, meta, cb) { this._invoke('healthCheck', req, meta, cb) }
  }
  return { UserServiceClient: FakeUserServiceClient }
})

import grpcAuth from './grpcAuth.service'

// Build a fake gRPC response object exposing the getters the service reads.
function userResponse (overrides = {}) {
  const user = {
    getId: () => 'u-1',
    getEmail: () => 'a@b.com',
    getUsername: () => 'alice',
    getFirstName: () => 'Alice',
    getLastName: () => 'Smith',
    getRolesList: () => ['admin'],
    getIsActive: () => true,
    getEmailVerified: () => true
  }
  return {
    getUser: () => user,
    getAccessToken: () => 'access-tok',
    getRefreshToken: () => 'refresh-tok',
    getExpiresIn: () => 3600,
    getMfaRequired: () => false,
    getMfaToken: () => '',
    ...overrides
  }
}

describe('grpcAuth.service', () => {
  beforeEach(() => {
    setRpc(() => ({ err: null, response: {} }))
    localStorage.clear()
    vi.spyOn(console, 'error').mockImplementation(() => {})
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('constructs the client against window.location.origin', () => {
    // The singleton was created at import time.
    expect(hooks.ctorArgs.length).toBeGreaterThanOrEqual(1)
    expect(hooks.ctorArgs[0][0]).toBe(window.location.origin)
  })

  it('login maps a successful gRPC response into the frontend shape', async () => {
    setRpc(() => ({ err: null, response: userResponse() }))
    const res = await grpcAuth.login({ email: 'a@b.com', password: 'pw', rememberMe: true })

    expect(res.success).toBe(true)
    expect(res.accessToken).toBe('access-tok')
    expect(res.refreshToken).toBe('refresh-tok')
    expect(res.expiresIn).toBe(3600)
    expect(res.user).toMatchObject({
      id: 'u-1', email: 'a@b.com', username: 'alice',
      firstName: 'Alice', lastName: 'Smith', roles: ['admin'],
      isActive: true, emailVerified: true
    })
    expect(res.mfaRequired).toBe(false)
  })

  it('login translates UNAUTHENTICATED (code 16) into a friendly error', async () => {
    setRpc(() => ({ err: Object.assign(new Error('x'), { code: 16 }), response: null }))
    await expect(grpcAuth.login({ email: 'a', password: 'b' }))
      .rejects.toThrow('Invalid email or password')
  })

  it('login translates INVALID_ARGUMENT (code 3) and UNAVAILABLE (code 14)', async () => {
    setRpc(() => ({ err: Object.assign(new Error('x'), { code: 3 }), response: null }))
    await expect(grpcAuth.login({ email: 'a', password: 'b' }))
      .rejects.toThrow('Please check your login credentials')

    setRpc(() => ({ err: Object.assign(new Error('x'), { code: 14 }), response: null }))
    await expect(grpcAuth.login({ email: 'a', password: 'b' }))
      .rejects.toThrow('Authentication service is currently unavailable')
  })

  it('login falls back to the raw error message for unmapped codes', async () => {
    setRpc(() => ({ err: Object.assign(new Error('boom'), { code: 99 }), response: null }))
    await expect(grpcAuth.login({ email: 'a', password: 'b' }))
      .rejects.toThrow('boom')
  })

  it('refreshToken returns the new token triple', async () => {
    setRpc(() => ({
      err: null,
      response: {
        getAccessToken: () => 'a2',
        getRefreshToken: () => 'r2',
        getExpiresIn: () => 1800
      }
    }))
    const res = await grpcAuth.refreshToken('old-refresh')
    expect(res).toEqual({ accessToken: 'a2', refreshToken: 'r2', expiresIn: 1800 })
  })

  it('refreshToken rejects when the RPC fails', async () => {
    setRpc(() => ({ err: new Error('refresh-down'), response: null }))
    await expect(grpcAuth.refreshToken('x')).rejects.toThrow('refresh-down')
  })

  it('logout resolves to { success: true } on a clean RPC', async () => {
    setRpc(() => ({ err: null, response: {} }))
    await expect(grpcAuth.logout('sess-1')).resolves.toEqual({ success: true })
  })

  it('validateToken maps validity fields from the response', async () => {
    setRpc(() => ({
      err: null,
      response: {
        getValid: () => true,
        getUserId: () => 'u-9',
        getPermissionsList: () => ['read', 'write'],
        getExpiresAt: () => 12345
      }
    }))
    const res = await grpcAuth.validateToken('tok')
    expect(res).toEqual({
      valid: true, userId: 'u-9', permissions: ['read', 'write'], expiresAt: 12345
    })
  })

  it('healthCheck returns an unhealthy object instead of throwing on error', async () => {
    setRpc(() => ({ err: new Error('no-svc'), response: null }))
    const res = await grpcAuth.healthCheck()
    expect(res.status).toBe('unhealthy')
    expect(res.error).toBe('no-svc')
  })

  it('getDeviceId generates and persists a stable id in localStorage', () => {
    expect(localStorage.getItem('privycs_device_id')).toBeNull()
    const id1 = grpcAuth.getDeviceId()
    expect(id1).toMatch(/^device_/)
    expect(localStorage.getItem('privycs_device_id')).toBe(id1)
    // Second call returns the persisted value, not a fresh one.
    expect(grpcAuth.getDeviceId()).toBe(id1)
  })

  it('generateRequestId produces unique prefixed ids', () => {
    const a = grpcAuth.generateRequestId()
    const b = grpcAuth.generateRequestId()
    expect(a).toMatch(/^req_/)
    expect(a).not.toBe(b)
  })
})
