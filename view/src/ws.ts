import { parseJSONLossless } from '@/jsonLossless'

export type AuthState = {
  token: string
  username: string
  role: string
  totp_enabled: boolean
}

const AUTH_KEY = 'dc_auth'

export function loadAuth(): AuthState | null {
  try {
    const raw = localStorage.getItem(AUTH_KEY)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

export function saveAuth(auth: AuthState | null) {
  if (!auth) localStorage.removeItem(AUTH_KEY)
  else localStorage.setItem(AUTH_KEY, JSON.stringify(auth))
}

type Handler = (data: any) => void
export type WSEvent = { id: string; event: string; data: any }
type EventHandler = (ev: WSEvent) => void

class WSClient {
  private ws: WebSocket | null = null
  private pending = new Map<string, { resolve: Handler; reject: Handler }>()
  private seq = 0
  private auth: AuthState | null = loadAuth()
  private openPromise: Promise<void> | null = null
  private listeners = new Set<() => void>()
  private eventListeners = new Set<EventHandler>()
  private openListeners = new Set<() => void>()

  onEvent(fn: EventHandler) {
    this.eventListeners.add(fn)
    return () => {
      this.eventListeners.delete(fn)
    }
  }

  /** 每次 WebSocket 建立连接（含断线重连）后触发，用于重新订阅等需要恢复的状态 */
  onOpen(fn: () => void) {
    this.openListeners.add(fn)
    return () => {
      this.openListeners.delete(fn)
    }
  }

  getAuth() {
    return this.auth
  }

  setAuth(auth: AuthState | null) {
    this.auth = auth
    saveAuth(auth)
    this.listeners.forEach((fn) => fn())
  }

  onAuthChange(fn: () => void) {
    this.listeners.add(fn)
    return () => {
      this.listeners.delete(fn)
    }
  }

  private handleUnauthorized() {
    if (!this.auth) return
    this.setAuth(null)
    import('@/router').then((m) => {
      if (m.default.currentRoute.value.path !== '/login') {
        m.default.push('/login')
      }
    })
  }

  connect() {
    if (this.ws && (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)) {
      return this.openPromise ?? Promise.resolve()
    }
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    const url = `${proto}://${location.host}/ws`
    this.openPromise = new Promise((resolve, reject) => {
      const sock = new WebSocket(url)
      this.ws = sock
      sock.onopen = () => {
        resolve()
        this.openListeners.forEach((fn) => {
          try {
            fn()
          } catch {
            /* ignore listener errors */
          }
        })
      }
      sock.onerror = () => reject(new Error('websocket error'))
      sock.onclose = () => {
        this.ws = null
        this.openPromise = null
        for (const [, p] of this.pending) p.reject(new Error('connection closed'))
        this.pending.clear()
        setTimeout(() => {
          this.connect().catch(() => {})
        }, 1500)
      }
      sock.onmessage = (ev) => {
        try {
          const raw = String(ev.data)
          // lua_print / lua_task_print 仅包含纯文本日志，直接用原生 JSON.parse，避免高频输出时触发全文本正则扫描
          const msg = (raw.includes('"event":"lua_print"') || raw.includes('"event":"lua_task_print"'))
            ? JSON.parse(raw)
            : parseJSONLossless(raw)
          if (msg.event) {
            this.eventListeners.forEach((fn) => fn({ id: String(msg.id || ''), event: String(msg.event), data: msg.data }))
            return
          }
          const p = this.pending.get(msg.id)
          if (!p) return
          this.pending.delete(msg.id)
          if (msg.ok) {
            p.resolve(msg.data)
            return
          }
          const errMsg = String(msg.error || 'request failed')
          if (errMsg === 'unauthorized') {
            this.handleUnauthorized()
          }
          p.reject(new Error(errMsg))
        } catch {
          /* ignore */
        }
      }
    })
    return this.openPromise
  }

  /**
   * 发送请求。传入 signal 后可手动取消：abort 时向服务端发送 cancel，
   * 服务端中止执行并返回「已取消」；若服务端 15s 内无响应则本地直接以「已取消」结束。
   */
  async request(action: string, extra: Record<string, unknown> = {}, opts?: { signal?: AbortSignal }) {
    const signal = opts?.signal
    if (signal?.aborted) throw new Error('已取消')
    await this.connect()
    const id = String(++this.seq)
    const payload: Record<string, unknown> = { id, action, ...extra }
    if (action !== 'login' && this.auth?.token) payload.token = this.auth.token
    return new Promise<any>((resolve, reject) => {
      let fallback: ReturnType<typeof setTimeout> | null = null
      const cleanup = () => {
        if (fallback) clearTimeout(fallback)
        signal?.removeEventListener('abort', onAbort)
      }
      const onAbort = () => {
        this.sendCancel(id)
        fallback = setTimeout(() => {
          if (this.pending.delete(id)) reject(new Error('已取消（服务端未及时响应）'))
        }, 15000)
      }
      this.pending.set(id, {
        resolve: (d) => {
          cleanup()
          resolve(d)
        },
        reject: (e) => {
          cleanup()
          reject(e)
        },
      })
      signal?.addEventListener('abort', onAbort)
      this.ws!.send(JSON.stringify(payload))
    })
  }

  private sendCancel(target: string) {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) return
    const id = String(++this.seq)
    this.pending.set(id, { resolve: () => {}, reject: () => {} })
    const payload: Record<string, unknown> = { id, action: 'cancel', payload: { target } }
    if (this.auth?.token) payload.token = this.auth.token
    this.ws.send(JSON.stringify(payload))
  }
}

export const ws = new WSClient()
