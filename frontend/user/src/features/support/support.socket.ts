import type { SupportEvent, SupportSession } from './support.types'

export interface SupportSocketHandlers {
  onJoined?: () => void
  onDisconnected?: () => void
  onReconnected?: () => void
  onMessage?: (data: unknown) => void
  onTyping?: (data: unknown) => void
  onConversationUpdate?: (data: unknown) => void
  onError?: (message: string) => void
}

const RECONNECT_DELAYS = [1000, 2000, 5000, 10000, 30000]
const PING_INTERVAL = 10000
const PONG_TIMEOUT = 30000

export class SupportSocket {
  private session: SupportSession
  private handlers: SupportSocketHandlers
  private ws: WebSocket | null = null
  private closed = true
  private attempts = 0
  private pingTimer: number | undefined
  private reconnectTimer: number | undefined
  private pongDeadline = 0

  constructor(session: SupportSession, handlers: SupportSocketHandlers) {
    this.session = session
    this.handlers = handlers
  }

  connect(): void {
    this.closed = false
    this.open()
  }

  disconnect(): void {
    this.closed = true
    this.clearTimers()
    if (this.ws) {
      this.ws.onclose = null
      this.ws.close()
      this.ws = null
    }
  }

  private open(): void {
    if (this.closed) return
    this.clearTimers()
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const url = `${protocol}//${window.location.host}${this.session.ws_path}`
    let socket: WebSocket
    try {
      socket = new WebSocket(url)
    } catch {
      this.scheduleReconnect()
      return
    }
    this.ws = socket

    socket.onopen = () => {
      if (this.ws !== socket) return
      this.pongDeadline = Date.now() + PONG_TIMEOUT
      socket.send(JSON.stringify({
        type: 'join',
        token: this.session.session_token,
        data: { inbox_id: this.session.inbox_id },
      }))
      this.startPing()
    }

    socket.onmessage = (event) => {
      if (this.ws !== socket) return
      let payload: SupportEvent
      try {
        payload = JSON.parse(String(event.data)) as SupportEvent
      } catch {
        return
      }
      switch (payload.type) {
        case 'pong':
          this.pongDeadline = Date.now() + PONG_TIMEOUT
          break
        case 'joined':
          this.pongDeadline = Date.now() + PONG_TIMEOUT
          this.handlers.onJoined?.()
          if (this.attempts > 0) {
            this.attempts = 0
            this.handlers.onReconnected?.()
          }
          break
        case 'new_message':
          this.handlers.onMessage?.(payload.data)
          break
        case 'typing':
          this.handlers.onTyping?.(payload.data)
          break
        case 'conversation_update':
          this.handlers.onConversationUpdate?.(payload.data)
          break
        case 'error':
          this.handlers.onError?.(String((payload.data as any)?.message || '客服连接异常'))
          break
      }
    }

    socket.onclose = () => {
      if (this.ws !== socket) return
      this.ws = null
      this.clearTimers()
      this.handlers.onDisconnected?.()
      this.scheduleReconnect()
    }

    socket.onerror = () => {
      // onclose 会统一处理重连。
    }
  }

  private startPing(): void {
    this.pingTimer = window.setInterval(() => {
      if (!this.ws || this.ws.readyState !== WebSocket.OPEN) return
      if (Date.now() > this.pongDeadline) {
        this.ws.close()
        return
      }
      this.ws.send(JSON.stringify({ type: 'ping' }))
    }, PING_INTERVAL)
  }

  private scheduleReconnect(): void {
    if (this.closed || this.reconnectTimer) return
    const delay = RECONNECT_DELAYS[Math.min(this.attempts, RECONNECT_DELAYS.length - 1)]
    this.attempts += 1
    this.reconnectTimer = window.setTimeout(() => {
      this.reconnectTimer = undefined
      this.open()
    }, delay)
  }

  private clearTimers(): void {
    if (this.pingTimer) {
      window.clearInterval(this.pingTimer)
      this.pingTimer = undefined
    }
    if (this.reconnectTimer) {
      window.clearTimeout(this.reconnectTimer)
      this.reconnectTimer = undefined
    }
  }
}
