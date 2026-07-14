// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// useWebSocket wraps a singleton browser WebSocket. We mock ONLY the app-local
// URL builder (@/config/api). The WebSocket global is a browser primitive (not
// a shared app/library module): we stub it with snapshot + restore.
vi.mock('@/config/api.js', () => ({
  buildWSUrl: (path) => `ws://test.local${path}`
}))

import { useWebSocket } from './useWebSocket'

// Minimal fake WebSocket capturing sends and exposing lifecycle triggers.
class FakeWebSocket {
  static CONNECTING = 0
  static OPEN = 1
  static CLOSING = 2
  static CLOSED = 3
  constructor (url) {
    FakeWebSocket.instances.push(this)
    this.url = url
    this.readyState = FakeWebSocket.OPEN
    this.sent = []
    this.onopen = null
    this.onmessage = null
    this.onerror = null
    this.onclose = null
  }
  send (data) { this.sent.push(data) }
  close () { this.readyState = FakeWebSocket.CLOSED }
}
FakeWebSocket.instances = []

let realWebSocket

describe('useWebSocket singleton', () => {
  beforeEach(() => {
    realWebSocket = global.WebSocket
    FakeWebSocket.instances = []
    global.WebSocket = FakeWebSocket
    vi.useFakeTimers()
    localStorage.clear()
    // ensure a clean singleton between tests
    useWebSocket().disconnect()
  })
  afterEach(() => {
    useWebSocket().disconnect()
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    global.WebSocket = realWebSocket
  })

  it('exposes the expected surface', () => {
    const ws = useWebSocket()
    expect(typeof ws.connect).toBe('function')
    expect(typeof ws.disconnect).toBe('function')
    expect(typeof ws.on).toBe('function')
    expect(typeof ws.send).toBe('function')
    expect(ws.connected.value).toBe(false)
  })

  it('connect() opens exactly one socket using the app-local URL builder', () => {
    const ws = useWebSocket()
    ws.connect()
    ws.connect() // second call must be a no-op (singleton guard)
    expect(FakeWebSocket.instances).toHaveLength(1)
    expect(FakeWebSocket.instances[0].url).toBe('ws://test.local/ws/metrics')
  })

  it('marks connected on open without sending any auth frame (cookie handshake auth)', () => {
    // Auth is carried by the httpOnly auth-token cookie on the WS handshake; the
    // client must NOT read a JS-readable token or send an in-band auth frame.
    localStorage.setItem('auth-token', 'tok-123')
    const ws = useWebSocket()
    ws.connect()
    FakeWebSocket.instances[0].onopen()
    expect(ws.connected.value).toBe(true)
    expect(FakeWebSocket.instances[0].sent).toHaveLength(0)
  })

  it('sends no auth frame on open when no token is present either', () => {
    const ws = useWebSocket()
    ws.connect()
    FakeWebSocket.instances[0].onopen()
    expect(FakeWebSocket.instances[0].sent).toHaveLength(0)
  })

  it('routes incoming messages to all handlers registered for that type', () => {
    const ws = useWebSocket()
    ws.connect()
    const sock = FakeWebSocket.instances[0]
    const h1 = vi.fn()
    const h2 = vi.fn()
    ws.on('metric', h1)
    ws.on('metric', h2)
    sock.onmessage({ data: JSON.stringify({ type: 'metric', data: { cpu: 5 } }) })
    expect(h1).toHaveBeenCalledWith({ cpu: 5 })
    expect(h2).toHaveBeenCalledWith({ cpu: 5 })
  })

  it('on() returns an unsubscribe function that stops further delivery', () => {
    const ws = useWebSocket()
    ws.connect()
    const sock = FakeWebSocket.instances[0]
    const handler = vi.fn()
    const off = ws.on('evt', handler)
    off()
    sock.onmessage({ data: JSON.stringify({ type: 'evt', data: 1 }) })
    expect(handler).not.toHaveBeenCalled()
  })

  it('silently ignores pong frames and unparseable payloads', () => {
    const ws = useWebSocket()
    ws.connect()
    const sock = FakeWebSocket.instances[0]
    const handler = vi.fn()
    ws.on('pong', handler)
    sock.onmessage({ data: JSON.stringify({ type: 'pong' }) })
    expect(handler).not.toHaveBeenCalled()
    expect(() => sock.onmessage({ data: 'not-json{' })).not.toThrow()
  })

  it('send() transmits when connected and warns (no throw) when not', () => {
    const ws = useWebSocket()
    ws.connect()
    const sock = FakeWebSocket.instances[0]
    sock.onopen()
    sock.sent.length = 0 // drop the auth frame (none here, but be explicit)
    ws.send({ type: 'ping' })
    expect(JSON.parse(sock.sent[0])).toEqual({ type: 'ping' })

    ws.disconnect()
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    expect(() => ws.send({ type: 'ping' })).not.toThrow()
    expect(warn).toHaveBeenCalled()
    warn.mockRestore()
  })

  it('disconnect() closes the socket and resets connection state', () => {
    const ws = useWebSocket()
    ws.connect()
    const sock = FakeWebSocket.instances[0]
    sock.onopen()
    expect(ws.connected.value).toBe(true)
    ws.disconnect()
    expect(ws.connected.value).toBe(false)
    expect(sock.readyState).toBe(FakeWebSocket.CLOSED)
  })

  it('defers close for a socket still in CONNECTING state', () => {
    const ws = useWebSocket()
    ws.connect()
    const sock = FakeWebSocket.instances[0]
    sock.readyState = FakeWebSocket.CONNECTING
    ws.disconnect()
    // close is deferred to onopen; firing it should close without error
    expect(typeof sock.onopen).toBe('function')
    expect(() => sock.onopen()).not.toThrow()
    expect(sock.readyState).toBe(FakeWebSocket.CLOSED)
  })
})
