export const EMAIL_DOMAIN_NOT_ALLOWED_CODE = 'error.email_domain_not_allowed'

export const DEFAULT_ALLOWED_EMAIL_DOMAINS = [
  'qq.com',
  'vip.qq.com',
  'foxmail.com',
  '163.com',
  '126.com',
  'vip.163.com',
  'vip.126.com',
  'gmail.com',
] as const

export const normalizeEmailDomain = (value: unknown): string =>
  String(value || '').trim().replace(/^@+/, '').toLowerCase()

export const normalizeAllowedEmailDomains = (raw: unknown): string[] => {
  const source = Array.isArray(raw) ? raw : []
  const seen = new Set<string>()
  const domains: string[] = []
  source.forEach((item) => {
    const domain = normalizeEmailDomain(item)
    if (!domain || seen.has(domain)) return
    seen.add(domain)
    domains.push(domain)
  })
  return domains.length > 0 ? domains : [...DEFAULT_ALLOWED_EMAIL_DOMAINS]
}

export const getAllowedEmailDomainsFromConfig = (config: any): string[] =>
  normalizeAllowedEmailDomains(config?.allowed_email_domains)

export const getEmailDomain = (email: unknown): string => {
  const normalized = String(email || '').trim().toLowerCase()
  const at = normalized.lastIndexOf('@')
  if (at <= 0 || at === normalized.length - 1) return ''
  return normalized.slice(at + 1)
}

/** 判断邮箱是否带有“不在白名单内”的域名；无域名/格式错误返回 false，由常规格式校验处理。 */
export const isUnsupportedEmailDomain = (email: unknown, allowedDomains: unknown): boolean => {
  const domain = getEmailDomain(email)
  if (!domain) return false
  return !normalizeAllowedEmailDomains(allowedDomains).includes(domain)
}

export const getApiErrorCode = (err: any): string =>
  String(err?.errorCode || err?.error_code || '').trim()

export const isEmailDomainNotAllowedError = (err: any): boolean => {
  if (getApiErrorCode(err) === EMAIL_DOMAIN_NOT_ALLOWED_CODE) return true
  const message = String(err?.message || '').trim().toLowerCase()
  if (!message) return false
  return (
    message.includes('email_domain_not_allowed') ||
    message.includes('暂不支持该邮箱') ||
    message.includes('不支援此郵箱') ||
    message.includes('email domain is not allowed') ||
    message.includes('email domain not allowed')
  )
}

/** 仅用于界面展示失败邮箱；身份真实性始终以后端校验为准。 */
export const extractGoogleCredentialEmail = (credential: unknown): string => {
  try {
    const parts = String(credential || '').split('.')
    if (parts.length < 2) return ''
    const tokenPart = parts[1] || ''
    if (!tokenPart) return ''
    const base64 = tokenPart.replace(/-/g, '+').replace(/_/g, '/')
    const padded = base64 + '='.repeat((4 - (base64.length % 4)) % 4)
    const binary = atob(padded)
    const bytes = Uint8Array.from(binary, (char) => char.charCodeAt(0))
    const payload = JSON.parse(new TextDecoder().decode(bytes))
    return typeof payload?.email === 'string' ? payload.email.trim().toLowerCase() : ''
  } catch {
    return ''
  }
}

export const disableGoogleAutoSelect = (): void => {
  if (typeof window === 'undefined') return
  try {
    ;(window as any).google?.accounts?.id?.disableAutoSelect?.()
  } catch {
    // ignore GIS unavailability
  }
}

export const TG_EMAIL_BIND_REDIRECT_KEY = 'tg_email_bind_redirect'