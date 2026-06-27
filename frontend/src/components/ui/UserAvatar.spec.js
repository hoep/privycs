// @vitest-environment jsdom
/**
 * UserAvatar — unit tests
 *
 * Asserts the real source behavior: initials fall-through via useAvatar's
 * generateInitials, avatar <img> branch vs initials <span> branch, and the
 * size-driven class maps. The useAvatar composable pulls in a Pinia store +
 * useToast, so we mock the module to expose only the pure generateInitials
 * (the component only consumes generateInitials).
 */
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

// Mock the composable so mounting doesn't require Pinia / router / api.
vi.mock('@/composables/useAvatar', () => ({
  useAvatar: () => ({
    generateInitials: (firstName, lastName) => {
      if (!firstName && !lastName) return 'AU'
      const first = firstName ? firstName.charAt(0).toUpperCase() : ''
      const last = lastName ? lastName.charAt(0).toUpperCase() : ''
      if (first && last) return first + last
      if (first) return first + (firstName.length > 1 ? firstName.charAt(1).toUpperCase() : 'U')
      return lastName.length > 1
        ? lastName.charAt(0).toUpperCase() + lastName.charAt(1).toUpperCase()
        : last + 'U'
    },
  }),
}))

import UserAvatar from './UserAvatar.vue'

function mountAvatar(props = {}) {
  return mount(UserAvatar, { props })
}

describe('UserAvatar', () => {
  it('renders initials from first + last name when no avatar', () => {
    const wrapper = mountAvatar({ firstName: 'Jane', lastName: 'Doe' })
    expect(wrapper.find('img').exists()).toBe(false)
    const span = wrapper.find('span')
    expect(span.exists()).toBe(true)
    expect(span.text()).toBe('JD')
  })

  it('falls back to "AU" when no name provided', () => {
    const wrapper = mountAvatar()
    expect(wrapper.find('span').text()).toBe('AU')
  })

  it('renders an <img> when avatar prop is set and hides initials', () => {
    const wrapper = mountAvatar({ avatar: 'data:image/png;base64,AAA', firstName: 'Jane', lastName: 'Doe' })
    const img = wrapper.find('img')
    expect(img.exists()).toBe(true)
    expect(img.attributes('src')).toBe('data:image/png;base64,AAA')
    expect(img.attributes('alt')).toBe('Jane Doe')
    expect(wrapper.find('span').exists()).toBe(false)
  })

  it('uses transparent background in avatar mode, primary background in initials mode', () => {
    const withAvatar = mountAvatar({ avatar: 'x' })
    expect(withAvatar.classes()).toContain('bg-transparent')

    const initialsOnly = mountAvatar({ firstName: 'A' })
    expect(initialsOnly.classes()).toContain('bg-primary-500')
  })

  it('applies the size class map for the default and explicit sizes', () => {
    expect(mountAvatar().classes()).toContain('h-12') // md default
    expect(mountAvatar({ size: 'xs' }).classes()).toContain('h-6')
    expect(mountAvatar({ size: 'xl' }).classes()).toContain('h-20')
  })

  it('applies the text-size class map to the initials span', () => {
    const sm = mountAvatar({ firstName: 'A', size: 'sm' })
    expect(sm.find('span').classes()).toContain('text-sm')
    const xl = mountAvatar({ firstName: 'A', size: 'xl' })
    expect(xl.find('span').classes()).toContain('text-2xl')
  })
})
