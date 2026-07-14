// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { defineComponent, h } from 'vue'
import { mount } from '@vue/test-utils'

// useAlertLoader spins up a Web Worker imported via the Vite `?worker` suffix.
// We mock ONLY that app-local worker module with a controllable fake Worker so
// we can (a) capture postMessage payloads and (b) push messages back into the
// composable's onmessage handler to exercise the dispatch switch. No shared lib
// (vue, pinia, axios, ...) is mocked.

const workers = []
vi.mock('../workers/alertLoader.worker.js?worker', () => {
  class FakeAlertWorker {
    constructor () {
      this.posted = []
      this.onmessage = null
      this.onerror = null
      this.terminated = false
      workers.push(this)
    }
    postMessage (msg) { this.posted.push(msg) }
    terminate () { this.terminated = true }
    // test helpers
    emit (data) { this.onmessage && this.onmessage({ data }) }
    emitError (err) { this.onerror && this.onerror(err) }
  }
  return { default: FakeAlertWorker }
})

import { useAlertLoader } from './useAlertLoader'

// Mount the composable inside a host component so onUnmounted cleanup runs.
function setup () {
  let api
  const Comp = defineComponent({
    setup () { api = useAlertLoader(); return () => h('div') }
  })
  const wrapper = mount(Comp)
  return { api, wrapper }
}

describe('useAlertLoader', () => {
  beforeEach(() => {
    workers.length = 0
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.spyOn(console, 'warn').mockImplementation(() => {})
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('exposes initial empty reactive state', () => {
    const { api, wrapper } = setup()
    expect(api.isLoading.value).toBe(false)
    expect(api.suricataAlerts.value).toEqual([])
    expect(api.crowdsecAlerts.value).toEqual([])
    expect(api.crowdsecDecisions.value).toEqual([])
    expect(api.errors.value).toEqual([])
    wrapper.unmount()
  })

  it('initWorker creates exactly one worker and is idempotent', () => {
    const { api, wrapper } = setup()
    api.initWorker()
    api.initWorker()
    expect(workers.length).toBe(1)
    wrapper.unmount()
  })

  it('LOADING messages set isLoading and the loading message', () => {
    const { api, wrapper } = setup()
    api.initWorker()
    workers[0].emit({ type: 'LOADING', message: 'fetching...' })
    expect(api.isLoading.value).toBe(true)
    expect(api.loadingMessage.value).toBe('fetching...')
    wrapper.unmount()
  })

  it('SURICATA_ALERTS_LOADED appends alerts and stamps the agent id', () => {
    const { api, wrapper } = setup()
    api.initWorker()
    workers[0].emit({
      type: 'SURICATA_ALERTS_LOADED',
      agentId: 'agent-A',
      alerts: [{ sid: 1 }, { sid: 2 }]
    })
    expect(api.suricataAlerts.value).toHaveLength(2)
    expect(api.suricataAlerts.value[0]).toMatchObject({ sid: 1, agent_id: 'agent-A' })
    // A second batch appends rather than replacing.
    workers[0].emit({
      type: 'SURICATA_ALERTS_LOADED',
      agentId: 'agent-B',
      alerts: [{ sid: 3 }]
    })
    expect(api.suricataAlerts.value).toHaveLength(3)
    expect(api.suricataAlerts.value[2]).toMatchObject({ sid: 3, agent_id: 'agent-B' })
    wrapper.unmount()
  })

  it('records typed errors for each *_ERROR channel', () => {
    const { api, wrapper } = setup()
    api.initWorker()
    workers[0].emit({ type: 'SURICATA_ALERTS_ERROR', agentId: 'a1', error: 'e1' })
    workers[0].emit({ type: 'CROWDSEC_ALERTS_ERROR', agentId: 'a2', error: 'e2' })
    workers[0].emit({ type: 'CROWDSEC_DECISIONS_ERROR', agentId: 'a3', error: 'e3' })
    expect(api.errors.value).toEqual([
      { type: 'suricata', agentId: 'a1', error: 'e1' },
      { type: 'crowdsec_alerts', agentId: 'a2', error: 'e2' },
      { type: 'crowdsec_decisions', agentId: 'a3', error: 'e3' }
    ])
    wrapper.unmount()
  })

  it('CROWDSEC alerts and decisions accumulate into their own arrays', () => {
    const { api, wrapper } = setup()
    api.initWorker()
    workers[0].emit({ type: 'CROWDSEC_ALERTS_LOADED', alerts: [{ id: 'al1' }] })
    workers[0].emit({ type: 'CROWDSEC_DECISIONS_LOADED', decisions: [{ id: 'd1' }, { id: 'd2' }] })
    expect(api.crowdsecAlerts.value).toEqual([{ id: 'al1' }])
    expect(api.crowdsecDecisions.value).toEqual([{ id: 'd1' }, { id: 'd2' }])
    wrapper.unmount()
  })

  it('ERROR message records a worker error and clears loading', () => {
    const { api, wrapper } = setup()
    api.initWorker()
    api.isLoading.value = true
    workers[0].emit({ type: 'ERROR', error: 'kaboom' })
    expect(api.isLoading.value).toBe(false)
    expect(api.errors.value).toEqual([{ type: 'worker', error: 'kaboom' }])
    wrapper.unmount()
  })

  it('onerror handler records a worker error from the event', () => {
    const { api, wrapper } = setup()
    api.initWorker()
    workers[0].emitError({ message: 'worker-crashed' })
    expect(api.errors.value).toEqual([{ type: 'worker', error: 'worker-crashed' }])
    expect(api.isLoading.value).toBe(false)
    wrapper.unmount()
  })

  it('loadCrowdSecAlertsForAgents posts one LOAD message per agent with payload', async () => {
    const { api, wrapper } = setup()
    await api.loadCrowdSecAlertsForAgents(
      [{ id: 'x' }, { id: 'y' }], 'tok', 'http://api', 50
    )
    const posts = workers[0].posted.filter(p => p.type === 'LOAD_CROWDSEC_ALERTS')
    expect(posts).toHaveLength(2)
    expect(posts[0].payload).toEqual({ agentId: 'x', token: 'tok', apiUrl: 'http://api', limit: 50 })
    expect(api.isLoading.value).toBe(true)
    wrapper.unmount()
  })

  it('loadCrowdSecDecisionsForAgents posts a decisions request per agent', async () => {
    const { api, wrapper } = setup()
    await api.loadCrowdSecDecisionsForAgents([{ id: 'z' }], 'tk', 'http://u')
    const posts = workers[0].posted.filter(p => p.type === 'LOAD_CROWDSEC_DECISIONS')
    expect(posts).toHaveLength(1)
    expect(posts[0].payload).toEqual({ agentId: 'z', token: 'tk', apiUrl: 'http://u' })
    wrapper.unmount()
  })

  it('terminateWorker terminates the worker and unmount cleans it up', () => {
    const { api, wrapper } = setup()
    api.initWorker()
    const w = workers[0]
    api.terminateWorker()
    expect(w.terminated).toBe(true)
    // A re-init after termination creates a fresh worker.
    api.initWorker()
    expect(workers.length).toBe(2)
    wrapper.unmount()
    expect(workers[1].terminated).toBe(true)
  })

  it('loadSuricataAlertsForAgents resolves once alerts arrive', async () => {
    vi.useFakeTimers()
    const { api, wrapper } = setup()
    const promise = api.loadSuricataAlertsForAgents([{ id: 'a1' }], 'tok', 'http://api')
    // The worker should have received exactly one LOAD message.
    const posts = workers[0].posted.filter(p => p.type === 'LOAD_SURICATA_ALERTS')
    expect(posts).toHaveLength(1)
    // Simulate the worker delivering alerts, then advance the poll interval.
    workers[0].emit({ type: 'SURICATA_ALERTS_LOADED', agentId: 'a1', alerts: [{ sid: 7 }] })
    await vi.advanceTimersByTimeAsync(150)
    const result = await promise
    expect(result).toHaveLength(1)
    expect(api.isLoading.value).toBe(false)
    vi.useRealTimers()
    wrapper.unmount()
  })
})
