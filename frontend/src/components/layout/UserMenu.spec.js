// @vitest-environment jsdom
/**
 * UserMenu — unit tests
 *
 * The component's real logic is the `userName` computed fallback chain
 * (firstName+lastName -> firstName -> name -> username -> 'User', tolerant
 * of camelCase and snake_case), the `userEmail` default, and the dark/light
 * toggle label gated on `isDark`.
 *
 * The auth store and useTheme composable are APP-LOCAL — we mock them so we
 * can drive `user` / `isDark` per test. Headless UI (@headlessui/vue) and
 * vue-router are SHARED libs and are NEVER vi.mock'd here; we stub the
 * Menu/MenuItems primitives via mount-scoped global.stubs so the menu
 * contents always render (no portal/transition needed for logic).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref } from 'vue'
import { mount } from '@vue/test-utils'

// Mutable mock state the mocked modules read.
const authState = { user: null }
const themeState = { isDark: false }
const toggleTheme = vi.fn()

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState,
}))
vi.mock('@/composables/useTheme', () => ({
  // Return a genuine ref so the template auto-unwraps `isDark` (a plain
  // object would be truthy and break the `!isDark` branch).
  useTheme: () => ({
    isDark: ref(themeState.isDark),
    toggleTheme,
  }),
}))

import UserMenu from './UserMenu.vue'

// Mount-scoped stubs — Headless UI Menu primitives render their slots so the
// inner buttons/labels are present in the DOM. v-slot scopes get a minimal
// `{ active, close }` so template destructuring doesn't blow up.
const menuStubs = {
  Menu: {
    template: '<div><slot :close="() => {}" /></div>',
  },
  MenuButton: { template: '<button><slot /></button>' },
  MenuItems: { template: '<div><slot /></div>' },
  MenuItem: {
    template: '<div><slot :active="false" /></div>',
  },
}

function mountMenu() {
  return mount(UserMenu, {
    global: {
      stubs: {
        ...menuStubs,
        // vue-router's <router-link>/router not needed; $router.push is via
        // useRouter mock-free since we never click. Provide a no-op $router.
      },
      mocks: {
        $router: { push: vi.fn() },
      },
    },
  })
}

beforeEach(() => {
  authState.user = null
  themeState.isDark = false
  toggleTheme.mockClear()
})
afterEach(() => {
  vi.clearAllMocks()
})

describe('UserMenu', () => {
  it('falls back to "User" and the placeholder email when no user', () => {
    const wrapper = mountMenu()
    expect(wrapper.text()).toContain('User')
    expect(wrapper.text()).toContain('user@example.com')
  })

  it('joins first + last name (snake_case)', () => {
    authState.user = { first_name: 'Ada', last_name: 'Lovelace', email: 'ada@x.io' }
    const wrapper = mountMenu()
    expect(wrapper.text()).toContain('Ada Lovelace')
    expect(wrapper.text()).toContain('ada@x.io')
  })

  it('joins first + last name (camelCase)', () => {
    authState.user = { firstName: 'Grace', lastName: 'Hopper' }
    const wrapper = mountMenu()
    expect(wrapper.text()).toContain('Grace Hopper')
  })

  it('uses firstName alone when lastName is absent', () => {
    authState.user = { firstName: 'Solo' }
    const wrapper = mountMenu()
    expect(wrapper.text()).toContain('Solo')
  })

  it('falls back to name, then username, in that order', () => {
    authState.user = { name: 'Display Name' }
    expect(mountMenu().text()).toContain('Display Name')

    authState.user = { username: 'just_a_handle' }
    expect(mountMenu().text()).toContain('just_a_handle')
  })

  it('shows "Dark Mode" when light and "Light Mode" when dark', () => {
    themeState.isDark = false
    expect(mountMenu().text()).toContain('Dark Mode')

    themeState.isDark = true
    const darkWrapper = mountMenu()
    expect(darkWrapper.text()).toContain('Light Mode')
    expect(darkWrapper.text()).not.toContain('Dark Mode')
  })

  it('always renders the Sign out and User Settings actions', () => {
    const wrapper = mountMenu()
    expect(wrapper.text()).toContain('Sign out')
    expect(wrapper.text()).toContain('User Settings')
  })
})
