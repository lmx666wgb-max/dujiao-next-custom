const GUEST_QUERY_TOKEN_KEY = 'guest_order_query_token'

export function loadGuestQueryToken(): string {
  try {
    return String(sessionStorage.getItem(GUEST_QUERY_TOKEN_KEY) || '')
  } catch {
    return ''
  }
}

export function saveGuestQueryToken(token: string) {
  try {
    if (token) sessionStorage.setItem(GUEST_QUERY_TOKEN_KEY, token)
    else sessionStorage.removeItem(GUEST_QUERY_TOKEN_KEY)
  } catch {
    // ignore storage failures
  }
}

export function clearGuestQueryToken() {
  saveGuestQueryToken('')
}
