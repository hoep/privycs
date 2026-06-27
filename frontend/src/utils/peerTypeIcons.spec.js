import { describe, it, expect } from 'vitest'
import {
  PEER_TYPES,
  getPeerType,
  getPeerTypeIcon,
  getPeerTypeColor,
  getAllPeerTypes,
  getSelectablePeerTypes,
  getPeerTypeAvatarClasses,
  getPeerTypeIconClasses
} from './peerTypeIcons'

describe('peerTypeIcons', () => {
  it('every PEER_TYPES entry exposes a consistent value/label/icon/color/description', () => {
    for (const [key, def] of Object.entries(PEER_TYPES)) {
      expect(def.value).toBe(key)
      expect(typeof def.label).toBe('string')
      expect(def.icon).toBeTruthy()
      expect(typeof def.color).toBe('string')
      expect(typeof def.description).toBe('string')
    }
  })

  it('getPeerType returns the matching definition for a known type', () => {
    expect(getPeerType('mobile')).toBe(PEER_TYPES.mobile)
    expect(getPeerType('server').label).toBe('Server')
  })

  it('getPeerType falls back to the "other" definition for unknown types', () => {
    expect(getPeerType('does-not-exist')).toBe(PEER_TYPES.other)
    expect(getPeerType(undefined)).toBe(PEER_TYPES.other)
  })

  it('getPeerTypeIcon resolves the icon component, falling back to other', () => {
    expect(getPeerTypeIcon('laptop')).toBe(PEER_TYPES.laptop.icon)
    expect(getPeerTypeIcon('bogus')).toBe(PEER_TYPES.other.icon)
  })

  it('getPeerTypeColor returns the configured color token name', () => {
    expect(getPeerTypeColor('vpn_exit')).toBe(PEER_TYPES.vpn_exit.color)
    expect(getPeerTypeColor('bogus')).toBe(PEER_TYPES.other.color)
  })

  it('getAllPeerTypes returns every defined peer type', () => {
    const all = getAllPeerTypes()
    expect(all).toHaveLength(Object.keys(PEER_TYPES).length)
    expect(all).toContain(PEER_TYPES.iot)
  })

  it('getSelectablePeerTypes excludes the internal openvpn_client type', () => {
    const selectable = getSelectablePeerTypes()
    const values = selectable.map(t => t.value)
    expect(values).not.toContain('openvpn_client')
    expect(values).toContain('mobile')
    expect(selectable).toHaveLength(getAllPeerTypes().length - 1)
  })

  it('getPeerTypeAvatarClasses includes the size class and shared layout classes', () => {
    const cls = getPeerTypeAvatarClasses('server', 'lg')
    expect(cls).toContain('w-10 h-10')
    expect(cls).toContain('rounded-full')
    expect(cls).toContain('flex items-center justify-center')
    expect(cls).toContain('flex-shrink-0')
  })

  it('getPeerTypeAvatarClasses defaults to the md size when omitted', () => {
    expect(getPeerTypeAvatarClasses('mobile')).toContain('w-8 h-8')
  })

  it('getPeerTypeIconClasses maps size variants and defaults to md', () => {
    expect(getPeerTypeIconClasses('sm')).toBe('w-3 h-3')
    expect(getPeerTypeIconClasses('xl')).toBe('w-6 h-6')
    expect(getPeerTypeIconClasses()).toBe('w-4 h-4')
  })
})
