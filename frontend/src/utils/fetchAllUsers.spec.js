import { describe, it, expect, vi, beforeEach } from 'vitest'

vi.mock('@/config/api', () => ({ apiRequest: vi.fn() }))
import { apiRequest } from '@/config/api'
import { fetchAllUsers } from './fetchAllUsers'
import { apiErrorText } from './apiErrorText'

const users = (from, n) => Array.from({ length: n }, (_, i) => ({ id: `u${from + i}` }))

describe('fetchAllUsers', () => {
  beforeEach(() => apiRequest.mockReset())

  it('reads every page until total_count', async () => {
    apiRequest
      .mockResolvedValueOnce({ users: users(0, 100), total_count: 230 })
      .mockResolvedValueOnce({ users: users(100, 100), total_count: 230 })
      .mockResolvedValueOnce({ users: users(200, 30), total_count: 230 })
    const all = await fetchAllUsers(new URLSearchParams('search=a'))
    expect(all).toHaveLength(230)
    expect(apiRequest).toHaveBeenCalledTimes(3)
    expect(apiRequest.mock.calls[2][0]).toContain('page=3')
    expect(apiRequest.mock.calls[0][0]).toContain('page_size=100')
    expect(apiRequest.mock.calls[0][0]).toContain('search=a')
  })

  it('stops after a short page', async () => {
    apiRequest.mockResolvedValueOnce({ users: users(0, 7), total_count: 7 })
    expect(await fetchAllUsers()).toHaveLength(7)
    expect(apiRequest).toHaveBeenCalledTimes(1)
  })
})

describe('apiErrorText', () => {
  it('drops the HTTP prefix', () => {
    expect(apiErrorText(new Error('HTTP 403: Cannot change your own role'))).toBe('Cannot change your own role')
    expect(apiErrorText('x')).toBe('')
  })
})
