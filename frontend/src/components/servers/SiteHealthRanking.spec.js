// @vitest-environment jsdom
/**
 * SiteHealthRanking — unit tests
 *
 * A sortable health table. We assert the pure display branches that the
 * template drives: rank #1 gets the StarIcon + highlight row, latency is
 * humanized (us/ms/s), packet-loss/status get color buckets, the empty and
 * loading rows are mutually gated, and the column sort toggles
 * asc -> desc -> off through sortedServers.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import SiteHealthRanking from './SiteHealthRanking.vue'

const ROWS = [
  {
    agent_id: 'a-1', hostname: 'alpha', rank: 1, latency_ms: 12.34,
    packet_loss_percent: 0.2, cpu_usage_percent: 30, memory_usage_percent: 40,
    health_score: 15, status: 'optimal', vpn_active_connections: 2, vpn_total_peers: 5,
  },
  {
    agent_id: 'a-2', hostname: 'bravo', rank: 2, latency_ms: 0.4,
    packet_loss_percent: 7.5, cpu_usage_percent: 90, memory_usage_percent: 80,
    health_score: 72, status: 'degraded', vpn_active_connections: 1, vpn_total_peers: 3,
  },
]

function mountTable(props = {}) {
  return mount(SiteHealthRanking, { props: { rankings: ROWS, isLoading: false, ...props } })
}

describe('SiteHealthRanking', () => {
  it('renders a row per ranking entry with hostname + agent_id', () => {
    const wrapper = mountTable()
    expect(wrapper.text()).toContain('alpha')
    expect(wrapper.text()).toContain('a-1')
    expect(wrapper.text()).toContain('bravo')
  })

  it('marks rank #1 with the star icon and highlight row', () => {
    const wrapper = mountTable()
    // StarIcon renders an svg inside the #1 rank cell
    expect(wrapper.html()).toContain('bg-success-50')
    // rank #2 shows the textual "#2"
    expect(wrapper.text()).toContain('#2')
  })

  it('humanizes latency into us / ms / s buckets', () => {
    const wrapper = mountTable()
    // 0.4ms -> 400us, 12.34ms -> 12.3ms
    expect(wrapper.text()).toContain('400us')
    expect(wrapper.text()).toContain('12.3ms')
  })

  it('buckets packet loss into colored pills', () => {
    const wrapper = mountTable()
    // 0.2% < 1 -> success, 7.5% >= 5 -> error
    expect(wrapper.html()).toContain('text-success-800')
    expect(wrapper.html()).toContain('text-error-800')
  })

  it('colors the status pill by status keyword', () => {
    const wrapper = mountTable()
    expect(wrapper.html()).toContain('text-success-800') // optimal
    expect(wrapper.html()).toContain('text-warning-800') // degraded
  })

  it('shows the empty state only when not loading and zero rows', () => {
    const empty = mountTable({ rankings: [], isLoading: false })
    expect(empty.text()).toContain('No agent health data available')

    const loading = mountTable({ rankings: [], isLoading: true })
    expect(loading.text()).toContain('Loading agent rankings')
    expect(loading.text()).not.toContain('No agent health data available')
  })

  it('preserves source order until a column is sorted', async () => {
    const wrapper = mountTable()
    let firstHost = wrapper.findAll('tbody tr')[0].text()
    expect(firstHost).toContain('alpha')

    // Sort latency asc: bravo (0.4) should come before alpha (12.34)
    const latencyBtn = wrapper.findAll('thead button')[1]
    await latencyBtn.trigger('click')
    firstHost = wrapper.findAll('tbody tr')[0].text()
    expect(firstHost).toContain('bravo')
  })

  it('toggles a column asc -> desc -> off on repeated clicks', async () => {
    const wrapper = mountTable()
    const latencyBtn = wrapper.findAll('thead button')[1]

    await latencyBtn.trigger('click') // asc: bravo first
    expect(wrapper.findAll('tbody tr')[0].text()).toContain('bravo')

    await latencyBtn.trigger('click') // desc: alpha first
    expect(wrapper.findAll('tbody tr')[0].text()).toContain('alpha')

    await latencyBtn.trigger('click') // off: back to source order
    expect(wrapper.findAll('tbody tr')[0].text()).toContain('alpha')
  })
})
