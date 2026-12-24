import { describe, it, expect } from 'vitest'
import { banResult, checkBanTarget, ipSortKey, isPrivateBanTarget } from './manualBan'

describe('checkBanTarget', () => {
  it.each(['203.0.113.7', '2001:db8::1', '::ffff:192.0.2.1', '2001:0db8:0000:0000:0000:0000:0000:0001', ' 2001:db8:: '])(
    'accepts the address %s', (ip) => {
      expect(checkBanTarget(ip)).toEqual({ valid: true, isNetwork: false, error: '' })
    })

  it.each([['203.0.113.0/24', true], ['2001:db8::/48', true], ['203.0.113.7/32', false], ['2001:db8::1/128', false]])(
    '%s is a network: %s', (text, isNetwork) => {
      expect(checkBanTarget(text)).toEqual({ valid: true, isNetwork, error: '' })
    })

  it.each(['', 'example.com', '1.2.3', '1.2.3.256', '2001:db8:::1', '1.2.3.4]', 'fe80::1%eth0', '0.0.0.0/0', '10.0.0.0/7', '::/0', '1.2.3.0/33', '1.2.3.0/24/1', '1.2.3.0/', '1.2.3.0/x'])(
    'refuses %s', (text) => {
      const result = checkBanTarget(text)
      expect(result.valid).toBe(false)
      expect(result.error).not.toBe('')
    })
})

it('recognises private targets', () => {
  expect(isPrivateBanTarget('10.1.0.0/16')).toBe(true)
  expect(isPrivateBanTarget('fd00::1')).toBe(true)
  expect(isPrivateBanTarget('203.0.113.7')).toBe(false)
})

it('sorts addresses by value, IPv4 first', () => {
  const list = ['2001:db8::10', '10.0.0.2', '2001:db8::9', '9.255.0.1', '2001:db8:0:0::1', '10.0.0.10/32']
  list.sort((a, b) => (ipSortKey(a) < ipSortKey(b) ? -1 : 1))
  expect(list).toEqual(['9.255.0.1', '10.0.0.2', '10.0.0.10/32', '2001:db8:0:0::1', '2001:db8::9', '2001:db8::10'])
})

describe('banResult', () => {
  it('says that all sites took it over', () => {
    expect(banResult({ message: '1.2.3.4 is banned', synced_agents: ['b'] }))
      .toEqual({ message: '1.2.3.4 is banned. Applied on all sites.', type: 'success' })
  })

  it('names the sites where it failed, is offline or not possible', () => {
    const { message, type } = banResult({
      message: '1.2.3.4 is banned',
      failed_agents: { 'site-a': 'timeout' },
      offline_agents: ['site-b'],
      skipped_agents: { 'site-c': 'not installed' }
    })
    expect(type).toBe('warning')
    expect(message).toContain('Failed on site-a')
    expect(message).toContain('1 site offline (site-b)')
    expect(message).toContain('Not on site-c')
    expect(message).not.toContain('all sites')
  })
})
