// @vitest-environment jsdom
/**
 * Breadcrumbs — unit tests
 *
 * The breadcrumbs computed derives a trail from the current route's path
 * (title-casing dash-separated segments, skipping `dashboard`, always
 * prepending Home) and lets `route.meta.breadcrumbs` override it entirely.
 * We mock vue-router's useRoute so the route is deterministic per test.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

// Mutable route object the mocked useRoute returns.
const mockRoute = { path: '/dashboard', meta: {} }
vi.mock('vue-router', () => ({
  useRoute: () => mockRoute,
}))

import Breadcrumbs from './Breadcrumbs.vue'

const RouterLinkStub = {
  name: 'router-link',
  props: ['to'],
  template: '<a :href="typeof to === \'string\' ? to : \'#\'"><slot /></a>',
}

function mountCrumbs(route) {
  mockRoute.path = route.path
  mockRoute.meta = route.meta || {}
  return mount(Breadcrumbs, {
    global: {
      stubs: {
        'router-link': RouterLinkStub,
      },
    },
  })
}

describe('Breadcrumbs', () => {
  it('shows only "Home" on the dashboard route', () => {
    const wrapper = mountCrumbs({ path: '/dashboard' })
    const items = wrapper.findAll('li')
    expect(items.length).toBe(1)
    expect(items[0].text()).toBe('Home')
  })

  it('title-cases and joins dash-separated path segments', () => {
    const wrapper = mountCrumbs({ path: '/web-access/resources' })
    const labels = wrapper.findAll('li').map(li => li.text())
    expect(labels).toEqual(['Home', 'Web Access', 'Resources'])
  })

  it('renders the last segment as the current (non-link) page', () => {
    const wrapper = mountCrumbs({ path: '/servers/add' })
    const last = wrapper.findAll('li').at(-1)
    expect(last.find('a').exists()).toBe(false)
    expect(last.find('[aria-current="page"]').exists()).toBe(true)
    expect(last.text()).toBe('Add')
  })

  it('renders non-final segments as router-links with the cumulative path', () => {
    const wrapper = mountCrumbs({ path: '/servers/add' })
    const links = wrapper.findAll('a')
    // Home + "Servers" are links; "Add" is the current page (no link).
    expect(links.map(a => a.attributes('href'))).toEqual(['/dashboard', '/servers'])
  })

  it('inserts a separator before every item except the first', () => {
    const wrapper = mountCrumbs({ path: '/web-access/resources' })
    // 3 crumbs -> 2 separator chevrons (the ChevronRightIcon carries `.mx-2`).
    expect(wrapper.findAll('svg.mx-2').length).toBe(2)
  })

  it('lets route.meta.breadcrumbs fully override the derived trail', () => {
    const override = [
      { label: 'Custom', to: '/x' },
      { label: 'Trail', to: '/x/y' },
    ]
    const wrapper = mountCrumbs({ path: '/anything/else', meta: { breadcrumbs: override } })
    const labels = wrapper.findAll('li').map(li => li.text())
    expect(labels).toEqual(['Custom', 'Trail'])
  })
})
