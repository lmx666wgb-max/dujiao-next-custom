export interface GuestOrderAuth {
  email: string
  order_password: string
}

const GUEST_ORDER_AUTH_KEY = 'guest_order_auth'
const GUEST_RESUME_TOKEN_KEY = 'guest_pay_resume'
export const GUEST_RESUME_QUERY_KEY = 'pay_resume'
export const GUEST_RESUME_HEADER = 'X-Guest-Pay-Resume'
const EMPTY_GUEST_ORDER_AUTH: GuestOrderAuth = {
  email: '',
  order_password: '',
}

type GuestOrderAuthStorage = 'sessionStorage' | 'localStorage'

let volatileGuestOrderAuth: GuestOrderAuth | null = null

const normalizeGuestOrderAuth = (auth: Partial<GuestOrderAuth>): GuestOrderAuth => ({
  email: typeof auth.email === 'string' ? auth.email : '',
  order_password: typeof auth.order_password === 'string' ? auth.order_password : '',
})

const cloneGuestOrderAuth = (auth: GuestOrderAuth): GuestOrderAuth => ({ ...auth })

const parseGuestOrderAuth = (raw: string | null): GuestOrderAuth | null => {
  if (!raw) return null
  try {
    const parsed = JSON.parse(raw) as Partial<GuestOrderAuth>
    return normalizeGuestOrderAuth(parsed)
  } catch {
    return null
  }
}

const readStorage = (storageName: GuestOrderAuthStorage, key: string): string | null => {
  try {
    return window[storageName].getItem(key)
  } catch {
    return null
  }
}

const writeStorage = (storageName: GuestOrderAuthStorage, key: string, value: string) => {
  try {
    window[storageName].setItem(key, value)
  } catch {
    // 浏览器禁用存储时由当前页面内存状态继续承接。
  }
}

const removeStorage = (storageName: GuestOrderAuthStorage, key: string) => {
  try {
    window[storageName].removeItem(key)
  } catch {
    // 浏览器禁用存储时只保留当前页面内存状态。
  }
}

// loadGuestOrderAuth 优先读取当前标签页的 sessionStorage，并执行一次旧版
// localStorage -> sessionStorage 迁移。迁移后立即删除长期存储中的游客凭据。
export const loadGuestOrderAuth = (): GuestOrderAuth => {
  if (typeof window === 'undefined') {
    return cloneGuestOrderAuth(EMPTY_GUEST_ORDER_AUTH)
  }
  if (volatileGuestOrderAuth) {
    return cloneGuestOrderAuth(volatileGuestOrderAuth)
  }

  const sessionRaw = readStorage('sessionStorage', GUEST_ORDER_AUTH_KEY)
  const legacyRaw = readStorage('localStorage', GUEST_ORDER_AUTH_KEY)
  const sessionAuth = parseGuestOrderAuth(sessionRaw)
  const legacyAuth = parseGuestOrderAuth(legacyRaw)
  const parsed = sessionAuth || legacyAuth

  if (parsed) {
    volatileGuestOrderAuth = cloneGuestOrderAuth(parsed)
  }
  if (!sessionAuth && legacyAuth) {
    writeStorage('sessionStorage', GUEST_ORDER_AUTH_KEY, JSON.stringify(legacyAuth))
  }
  if (legacyRaw !== null) {
    removeStorage('localStorage', GUEST_ORDER_AUTH_KEY)
  }
  return cloneGuestOrderAuth(volatileGuestOrderAuth || EMPTY_GUEST_ORDER_AUTH)
}

export const saveGuestOrderAuth = (auth: GuestOrderAuth) => {
  if (typeof window === 'undefined') return
  const normalized = normalizeGuestOrderAuth(auth)
  volatileGuestOrderAuth = cloneGuestOrderAuth(normalized)
  writeStorage('sessionStorage', GUEST_ORDER_AUTH_KEY, JSON.stringify(normalized))
  // 不回退到 localStorage，避免把游客订单凭据重新变成长生命周期数据。
  removeStorage('localStorage', GUEST_ORDER_AUTH_KEY)
}

let volatileResumeToken = ''

const readResumeToken = (): string => {
  if (typeof window === 'undefined') return volatileResumeToken
  if (volatileResumeToken) return volatileResumeToken
  const value = readStorage('sessionStorage', GUEST_RESUME_TOKEN_KEY)
    || readStorage('localStorage', GUEST_RESUME_TOKEN_KEY)
    || ''
  if (value) volatileResumeToken = value
  return value
}

// 从支付渠道同步回跳 URL 中提取加密的游客凭证，存到同源存储供游客接口携带。
export const captureGuestPayResumeFromLocation = (search?: string): string => {
  if (typeof window === 'undefined') return ''
  const query = typeof search === 'string' ? search : window.location.search
  try {
    const params = new URLSearchParams(query.startsWith('?') ? query.slice(1) : query)
    const token = String(params.get(GUEST_RESUME_QUERY_KEY) || '').trim()
    if (token) {
      volatileResumeToken = token
      writeStorage('sessionStorage', GUEST_RESUME_TOKEN_KEY, token)
      writeStorage('localStorage', GUEST_RESUME_TOKEN_KEY, token)
      return token
    }
  } catch {
    // ignore malformed query
  }
  return readResumeToken()
}

export const getGuestPayResumeToken = (): string => readResumeToken()

export const clearGuestPayResumeToken = () => {
  volatileResumeToken = ''
  if (typeof window === 'undefined') return
  removeStorage('sessionStorage', GUEST_RESUME_TOKEN_KEY)
  removeStorage('localStorage', GUEST_RESUME_TOKEN_KEY)
}

export const clearGuestOrderAuth = () => {
  volatileGuestOrderAuth = null
  if (typeof window === 'undefined') return
  removeStorage('sessionStorage', GUEST_ORDER_AUTH_KEY)
  removeStorage('localStorage', GUEST_ORDER_AUTH_KEY)
}
