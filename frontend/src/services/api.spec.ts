import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// api.ts depends on the app-local auth store only. Mock that module (app-local,
// not a shared lib) so we never have to touch vue-router / pinia internals.
const mockAuthStore = {
  token: null as string | null,
  refreshAccessToken: vi.fn(),
  logout: vi.fn()
}
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => mockAuthStore
}))

import { apiService } from './api'

// Snapshot the real fetch so we can restore it after every test.
const realFetch = globalThis.fetch

function jsonResponse (body: unknown, init: { status?: number; ok?: boolean } = {}) {
  const status = init.status ?? 200
  return {
    status,
    ok: init.ok ?? status < 400,
    json: vi.fn().mockResolvedValue(body)
  }
}

describe('apiService (ApiService HTTP client)', () => {
  let fetchMock: ReturnType<typeof vi.fn>

  beforeEach(() => {
    mockAuthStore.token = null
    mockAuthStore.refreshAccessToken = vi.fn()
    mockAuthStore.logout = vi.fn()
    fetchMock = vi.fn()
    globalThis.fetch = fetchMock as unknown as typeof fetch
  })

  afterEach(() => {
    globalThis.fetch = realFetch
    vi.clearAllMocks()
  })

  it('get() issues a GET and returns the parsed JSON body', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ hello: 'world' }))
    const res = await apiService.get('/things')
    expect(res).toEqual({ hello: 'world' })
    const [, opts] = fetchMock.mock.calls[0]
    expect(opts.method).toBe('GET')
  })

  it('sets a JSON content-type header on every request', async () => {
    fetchMock.mockResolvedValue(jsonResponse({}))
    await apiService.get('/x')
    const [, opts] = fetchMock.mock.calls[0]
    expect((opts.headers as Headers).get('Content-Type')).toBe('application/json')
  })

  it('omits Authorization when no token is present', async () => {
    fetchMock.mockResolvedValue(jsonResponse({}))
    await apiService.get('/x')
    const [, opts] = fetchMock.mock.calls[0]
    expect((opts.headers as Headers).get('Authorization')).toBeNull()
  })

  it('adds a Bearer Authorization header when a token exists', async () => {
    mockAuthStore.token = 'tok-abc'
    fetchMock.mockResolvedValue(jsonResponse({}))
    await apiService.get('/secure')
    const [, opts] = fetchMock.mock.calls[0]
    expect((opts.headers as Headers).get('Authorization')).toBe('Bearer tok-abc')
  })

  it('post() serializes the body as JSON', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ id: 1 }))
    await apiService.post('/create', { name: 'a' })
    const [, opts] = fetchMock.mock.calls[0]
    expect(opts.method).toBe('POST')
    expect(opts.body).toBe(JSON.stringify({ name: 'a' }))
  })

  it('post() without data leaves the body undefined', async () => {
    fetchMock.mockResolvedValue(jsonResponse({}))
    await apiService.post('/ping')
    const [, opts] = fetchMock.mock.calls[0]
    expect(opts.body).toBeUndefined()
  })

  it('put() and delete() use their respective HTTP verbs', async () => {
    fetchMock.mockResolvedValue(jsonResponse({}))
    await apiService.put('/u/1', { v: 2 })
    expect(fetchMock.mock.calls[0][1].method).toBe('PUT')
    await apiService.delete('/u/1')
    expect(fetchMock.mock.calls[1][1].method).toBe('DELETE')
  })

  it('on 401 it refreshes the token and retries with the new token', async () => {
    mockAuthStore.token = 'old-token'
    mockAuthStore.refreshAccessToken.mockImplementation(async () => {
      mockAuthStore.token = 'new-token'
    })
    fetchMock
      .mockResolvedValueOnce(jsonResponse(null, { status: 401, ok: false }))
      .mockResolvedValueOnce(jsonResponse({ retried: true }, { status: 200, ok: true }))

    const res = await apiService.get('/protected')

    expect(mockAuthStore.refreshAccessToken).toHaveBeenCalledTimes(1)
    expect(fetchMock).toHaveBeenCalledTimes(2)
    const [, retryOpts] = fetchMock.mock.calls[1]
    expect((retryOpts.headers as Headers).get('Authorization')).toBe('Bearer new-token')
    expect(res).toEqual({ retried: true })
  })

  it('on 401 it logs out and throws when the refresh fails', async () => {
    mockAuthStore.token = 'old-token'
    mockAuthStore.refreshAccessToken.mockRejectedValue(new Error('refresh blew up'))
    fetchMock.mockResolvedValue(jsonResponse(null, { status: 401, ok: false }))

    await expect(apiService.get('/protected')).rejects.toThrow('Authentication failed')
    expect(mockAuthStore.logout).toHaveBeenCalledTimes(1)
  })

  it('does not attempt a refresh on 401 when there was no token to begin with', async () => {
    mockAuthStore.token = null
    fetchMock.mockResolvedValue(jsonResponse({ anon: true }, { status: 401, ok: false }))
    const res = await apiService.get('/maybe')
    expect(mockAuthStore.refreshAccessToken).not.toHaveBeenCalled()
    expect(res).toEqual({ anon: true })
  })
})
