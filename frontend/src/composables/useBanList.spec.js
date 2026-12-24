import { beforeEach, describe, expect, it, vi } from 'vitest'
import { effectScope, nextTick, ref } from 'vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...args) => apiRequest(...args) }))

import { useBanList } from './useBanList'

const settle = async () => { for (let i = 0; i < 5; i++) await nextTick() }
const lastQuery = () => new URLSearchParams(apiRequest.mock.calls.at(-1)[0].split('?')[1])
const site = ref('')
let list, scope, loaded

beforeEach(async () => {
  site.value = ''
  loaded = vi.fn()
  apiRequest.mockReset().mockResolvedValue({ bans: [{ id: 1 }], total: 25 })
  scope?.stop()
  scope = effectScope()
  list = scope.run(() => useBanList('automatic', () => site.value, loaded))
  await list.load()
})

describe('useBanList', () => {
  it('asks for one page', async () => {
    expect(Object.fromEntries(lastQuery())).toEqual({ kind: 'automatic', limit: '10', offset: '0' })
    expect([list.first, list.last, list.totalPages]).toEqual([1, 10, 3])
    expect(loaded).toHaveBeenCalledWith([{ id: 1 }])
    list.page = 3
    await settle()
    expect(lastQuery().get('offset')).toBe('20')
    expect(list.last).toBe(25)
  })

  it('starts at page 1 again when the site or the order changes', async () => {
    list.page = 3
    await settle()
    site.value = 'site-a'
    await settle()
    expect(list.page).toBe(1)
    expect(lastQuery().get('agent_id')).toBe('site-a')
    list.sortBy('ip')
    await settle()
    expect([lastQuery().get('sort'), lastQuery().get('order')]).toEqual(['ip', 'asc'])
    list.sortBy('ip')
    list.sortBy('ip')
    expect(list.sortColumn).toBe(null)
  })

  it('goes back when the last page has become empty', async () => {
    list.page = 3
    await settle()
    apiRequest.mockResolvedValue({ bans: [], total: 15 })
    await list.load()
    await settle()
    expect(list.page).toBe(2)
  })

  it('keeps the page and gives the reason when loading fails', async () => {
    apiRequest.mockRejectedValue(new Error('HTTP 500: database is starting'))
    await list.load()
    expect(list.bans).toHaveLength(1)
    expect(list.error).toBe('database is starting')
  })

  it('ignores an answer that a newer request has overtaken', async () => {
    let answerOld
    apiRequest.mockReturnValueOnce(new Promise(resolve => { answerOld = resolve }))
    const old = list.load()
    apiRequest.mockResolvedValueOnce({ bans: [{ id: 2 }], total: 1 })
    await list.load()
    answerOld({ bans: [{ id: 9 }], total: 99 })
    await old
    expect(list.bans).toEqual([{ id: 2 }])
  })
})
