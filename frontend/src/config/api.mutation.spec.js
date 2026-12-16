import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { apiRequest, API_MUTATION_EVENT } from './api'

const okResponse = () => ({
  ok: true,
  status: 200,
  headers: { get: () => 'application/json' },
  json: async () => ({}),
  text: async () => '{}',
  clone() { return this },
})

describe('apiRequest mutation event', () => {
  let events
  const listener = (e) => events.push(e.detail.method)

  beforeEach(() => {
    events = []
    window.addEventListener(API_MUTATION_EVENT, listener)
    global.fetch = vi.fn(async () => okResponse())
  })

  afterEach(() => {
    window.removeEventListener(API_MUTATION_EVENT, listener)
  })

  it('fires for successful write requests', async () => {
    await apiRequest('/api/v1/peers', { method: 'POST', data: {} })
    await apiRequest('/api/v1/peers/1', { method: 'delete' })
    expect(events).toEqual(['POST', 'delete'])
  })

  it('does not fire for reads', async () => {
    await apiRequest('/api/v1/peers')
    await apiRequest('/api/v1/peers', { method: 'GET' })
    expect(events).toEqual([])
  })

  it('does not fire when the write fails', async () => {
    global.fetch = vi.fn(async () => ({
      ok: false, status: 400, statusText: 'Bad Request',
      json: async () => ({ message: 'bad' }), text: async () => 'bad',
    }))
    await expect(apiRequest('/api/v1/peers', { method: 'POST' })).rejects.toThrow()
    expect(events).toEqual([])
  })
})

describe('apiRequest error code', () => {
  it('passes the code of an error answer on to the caller', async () => {
    global.fetch = vi.fn(async () => ({
      ok: false, status: 409, statusText: 'Conflict',
      json: async () => ({ success: false, code: 'site_offline', message: 'Site x is offline' }),
      text: async () => '',
    }))
    const err = await apiRequest('/api/v1/ipsec/interfaces/4', { method: 'DELETE' }).catch((e) => e)
    expect(err.status).toBe(409)
    expect(err.code).toBe('site_offline')
    expect(err.message).toContain('Site x is offline')
  })
})
