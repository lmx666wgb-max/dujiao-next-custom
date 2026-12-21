export type SMTPChannelKey = 'domestic' | 'overseas'

export interface SMTPChannelForm {
  enabled: boolean
  host: string
  port: number
  username: string
  password: string
  has_password: boolean
  from: string
  from_name: string
  use_tls: boolean
  use_ssl: boolean
}

export interface SMTPRoutingForm {
  enabled: boolean
  default_channel: SMTPChannelKey
  domestic_domains: string[]
  overseas_domains: string[]
}

export interface SMTPVerifyCodeRetryForm {
  enabled: boolean
  switch_on_attempt: number
  failover_enabled: boolean
}

export interface SMTPVerifyCodeForm {
  expire_minutes: number
  send_interval_seconds: number
  max_attempts: number
  length: number
}

export interface SMTPLegacyMigration {
  migrated: boolean
  sender_domain: string
  target_channel: SMTPChannelKey
  unrecognized: boolean
}

export interface SMTPDefaultDomains {
  domestic_domains: string[]
  overseas_domains: string[]
}

export interface SMTPAdminData {
  enabled: boolean
  order_notification_enabled: boolean
  channels: Record<SMTPChannelKey, SMTPChannelForm>
  routing: SMTPRoutingForm
  verify_code_retry: SMTPVerifyCodeRetryForm
  verify_code: SMTPVerifyCodeForm
  legacy_migration: SMTPLegacyMigration | null
  default_domains: SMTPDefaultDomains
}

export const DEFAULT_DOMESTIC_DOMAINS = [
  'qq.com',
  'foxmail.com',
  'vip.qq.com',
  '163.com',
  '126.com',
  'vip.163.com',
  'vip.126.com',
  'yeah.net',
  '188.com',
  '139.com',
  '189.cn',
  'sina.com',
  'sina.cn',
  'sohu.com',
  '21cn.com',
]

export const DEFAULT_OVERSEAS_DOMAINS = [
  'gmail.com',
  'googlemail.com',
  'outlook.com',
  'hotmail.com',
  'live.com',
  'msn.com',
  'icloud.com',
  'me.com',
  'mac.com',
  'yahoo.com',
  'yahoo.co.jp',
  'ymail.com',
  'proton.me',
  'protonmail.com',
  'aol.com',
  'gmx.com',
  'mail.com',
  'zoho.com',
  'yandex.com',
  'fastmail.com',
]

export function createDefaultSMTPChannel(): SMTPChannelForm {
  return {
    enabled: false,
    host: '',
    port: 587,
    username: '',
    password: '',
    has_password: false,
    from: '',
    from_name: '',
    use_tls: true,
    use_ssl: false,
  }
}

export function createDefaultSMTPData(): SMTPAdminData {
  return {
    enabled: false,
    order_notification_enabled: true,
    channels: {
      domestic: createDefaultSMTPChannel(),
      overseas: createDefaultSMTPChannel(),
    },
    routing: {
      enabled: true,
      default_channel: 'domestic',
      domestic_domains: [...DEFAULT_DOMESTIC_DOMAINS],
      overseas_domains: [...DEFAULT_OVERSEAS_DOMAINS],
    },
    verify_code_retry: {
      enabled: true,
      switch_on_attempt: 3,
      failover_enabled: true,
    },
    verify_code: {
      expire_minutes: 10,
      send_interval_seconds: 60,
      max_attempts: 5,
      length: 6,
    },
    legacy_migration: null,
    default_domains: {
      domestic_domains: [...DEFAULT_DOMESTIC_DOMAINS],
      overseas_domains: [...DEFAULT_OVERSEAS_DOMAINS],
    },
  }
}

function asRecord(raw: unknown): Record<string, unknown> {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return {}
  return raw as Record<string, unknown>
}

function toText(raw: unknown, fallback = ''): string {
  return typeof raw === 'string' ? raw : fallback
}

function toBool(raw: unknown, fallback: boolean): boolean {
  if (typeof raw === 'boolean') return raw
  if (typeof raw === 'number') return raw !== 0
  if (typeof raw === 'string') {
    const normalized = raw.trim().toLowerCase()
    if (normalized === 'true' || normalized === '1' || normalized === 'yes' || normalized === 'on') return true
    if (normalized === 'false' || normalized === '0' || normalized === 'no' || normalized === 'off') return false
  }
  return fallback
}

function toNumber(raw: unknown, fallback: number): number {
  if (typeof raw === 'number' && Number.isFinite(raw)) return raw
  if (typeof raw === 'string' && raw.trim() !== '') {
    const parsed = Number(raw)
    if (Number.isFinite(parsed)) return parsed
  }
  return fallback
}

function toStringList(raw: unknown, fallback: string[]): string[] {
  if (!Array.isArray(raw)) return [...fallback]
  const seen = new Set<string>()
  const result: string[] = []
  for (const item of raw) {
    if (typeof item !== 'string') continue
    const normalized = normalizeDomainRuleInput(item)
    if (!normalized || seen.has(normalized)) continue
    seen.add(normalized)
    result.push(normalized)
  }
  return result
}

function normalizeChannel(raw: unknown, fallback: SMTPChannelForm): SMTPChannelForm {
  const record = asRecord(raw)
  const port = toNumber(record.port, fallback.port)
  return {
    enabled: toBool(record.enabled, fallback.enabled),
    host: toText(record.host, '').trim(),
    port: port > 0 && port <= 65535 ? Math.trunc(port) : fallback.port,
    username: toText(record.username, '').trim(),
    password: '',
    has_password: toBool(record.has_password, false) || toText(record.password, '') !== '',
    from: toText(record.from, '').trim(),
    from_name: toText(record.from_name, '').trim(),
    use_tls: toBool(record.use_tls, fallback.use_tls),
    use_ssl: toBool(record.use_ssl, fallback.use_ssl),
  }
}

function normalizeKey(raw: unknown): SMTPChannelKey {
  return String(raw ?? '').trim().toLowerCase() === 'overseas' ? 'overseas' : 'domestic'
}

export function normalizeSMTPData(raw: unknown): SMTPAdminData {
  const defaults = createDefaultSMTPData()
  const record = asRecord(raw)
  if (Object.keys(record).length === 0) return defaults

  const result: SMTPAdminData = {
    enabled: toBool(record.enabled, false),
    order_notification_enabled: toBool(record.order_notification_enabled, true),
    channels: {
      domestic: normalizeChannel(asRecord(record.channels).domestic, defaults.channels.domestic),
      overseas: normalizeChannel(asRecord(record.channels).overseas, defaults.channels.overseas),
    },
    routing: { ...defaults.routing },
    verify_code_retry: { ...defaults.verify_code_retry },
    verify_code: { ...defaults.verify_code },
    legacy_migration: null,
    default_domains: {
      domestic_domains: [...DEFAULT_DOMESTIC_DOMAINS],
      overseas_domains: [...DEFAULT_OVERSEAS_DOMAINS],
    },
  }

  // 兼容旧版后端返回的扁平字段（仅用于读取，不会写回）。
  if (!('channels' in record) && (record.host || record.from || record.username)) {
    result.channels.domestic = normalizeChannel({
      enabled: true,
      host: record.host,
      port: record.port,
      username: record.username,
      password: '',
      has_password: record.has_password,
      from: record.from,
      from_name: record.from_name,
      use_tls: record.use_tls,
      use_ssl: record.use_ssl,
    }, defaults.channels.domestic)
  }

  const routing = asRecord(record.routing)
  if (Object.keys(routing).length > 0) {
    result.routing = {
      enabled: toBool(routing.enabled, defaults.routing.enabled),
      default_channel: normalizeKey(routing.default_channel),
      domestic_domains: 'domestic_domains' in routing
        ? toStringList(routing.domestic_domains, [])
        : [...result.routing.domestic_domains],
      overseas_domains: 'overseas_domains' in routing
        ? toStringList(routing.overseas_domains, [])
        : [...result.routing.overseas_domains],
    }
  }

  const retry = asRecord(record.verify_code_retry)
  if (Object.keys(retry).length > 0) {
    const switchAt = Math.trunc(toNumber(retry.switch_on_attempt, 3))
    result.verify_code_retry = {
      enabled: toBool(retry.enabled, defaults.verify_code_retry.enabled),
      switch_on_attempt: switchAt >= 2 && switchAt <= 5 ? switchAt : 3,
      failover_enabled: toBool(retry.failover_enabled, defaults.verify_code_retry.failover_enabled),
    }
  }

  const verifyCode = asRecord(record.verify_code)
  if (Object.keys(verifyCode).length > 0) {
    const length = Math.trunc(toNumber(verifyCode.length, defaults.verify_code.length))
    result.verify_code = {
      expire_minutes: Math.max(1, Math.trunc(toNumber(verifyCode.expire_minutes, defaults.verify_code.expire_minutes))),
      send_interval_seconds: Math.max(1, Math.trunc(toNumber(verifyCode.send_interval_seconds, defaults.verify_code.send_interval_seconds))),
      max_attempts: Math.max(1, Math.trunc(toNumber(verifyCode.max_attempts, defaults.verify_code.max_attempts))),
      length: length >= 4 && length <= 10 ? length : defaults.verify_code.length,
    }
  }

  const defaultDomains = asRecord(record.default_domains)
  if (Object.keys(defaultDomains).length > 0) {
    result.default_domains = {
      domestic_domains: toStringList(defaultDomains.domestic_domains, DEFAULT_DOMESTIC_DOMAINS),
      overseas_domains: toStringList(defaultDomains.overseas_domains, DEFAULT_OVERSEAS_DOMAINS),
    }
  }

  const migration = asRecord(record.legacy_migration)
  if (toBool(migration.migrated, false)) {
    result.legacy_migration = {
      migrated: true,
      sender_domain: toText(migration.sender_domain, '').trim().toLowerCase(),
      target_channel: normalizeKey(migration.target_channel),
      unrecognized: toBool(migration.unrecognized, false),
    }
  }

  return result
}

export function normalizeDomainRuleInput(raw: string): string {
  return raw.trim().toLowerCase().replace(/^@+/, '').replace(/\.+$/, '')
}

export function isValidDomainRule(domain: string): boolean {
  if (!domain || domain.length > 253) return false
  const labels = domain.split('.')
  if (labels.length < 2) return false
  for (const label of labels) {
    if (!label || label.length > 63) return false
    if (!/^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?$/.test(label)) return false
  }
  return true
}

export function isChannelConfigured(channel: SMTPChannelForm): boolean {
  return channel.enabled &&
    channel.host.trim() !== '' &&
    channel.from.trim() !== '' &&
    Number(channel.port) > 0 && Number(channel.port) <= 65535
}

export function isChannelFilled(channel: SMTPChannelForm): boolean {
  return channel.host.trim() !== '' ||
    channel.from.trim() !== '' ||
    channel.username.trim() !== '' ||
    channel.from_name.trim() !== '' ||
    channel.has_password
}

export function createDefaultData(): SMTPAdminData {
  return createDefaultSMTPData()
}