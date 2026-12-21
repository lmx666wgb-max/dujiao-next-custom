import { describe, expect, it } from 'vitest'
import {
  createDefaultSMTPData,
  isChannelConfigured,
  isChannelFilled,
  isValidDomainRule,
  normalizeDomainRuleInput,
  normalizeSMTPData,
} from './smtpSettings'

describe('smtpSettings', () => {
  it('normalizes v2 masked response without leaking passwords', () => {
    const data = normalizeSMTPData({
      enabled: true,
      order_notification_enabled: false,
      channels: {
        domestic: {
          enabled: true,
          host: 'smtp.qq.com',
          port: 465,
          username: 'sender@qq.com',
          password: '',
          has_password: true,
          from: 'sender@qq.com',
          from_name: '喵喵小店',
          use_tls: false,
          use_ssl: true,
        },
        overseas: {},
      },
      routing: {
        enabled: true,
        default_channel: 'domestic',
        domestic_domains: ['QQ.com', ' @163.com ', 'qq.com'],
        overseas_domains: ['gmail.com'],
      },
      verify_code_retry: {
        enabled: true,
        switch_on_attempt: 4,
        failover_enabled: false,
      },
      legacy_migration: {
        migrated: true,
        sender_domain: 'qq.com',
        target_channel: 'domestic',
        unrecognized: false,
      },
    })

    expect(data.channels.domestic.password).toBe('')
    expect(data.channels.domestic.has_password).toBe(true)
    expect(isChannelConfigured(data.channels.domestic)).toBe(true)
    expect(isChannelFilled(data.channels.overseas)).toBe(false)
    expect(data.routing.domestic_domains).toEqual(['qq.com', '163.com'])
    expect(data.verify_code_retry.switch_on_attempt).toBe(4)
    expect(data.verify_code_retry.failover_enabled).toBe(false)
    expect(data.legacy_migration?.target_channel).toBe('domestic')
  })

  it('falls back to legacy flat smtp fields as a domestic channel', () => {
    const data = normalizeSMTPData({
      enabled: true,
      host: 'smtp.example.com',
      port: 587,
      username: 'mailer@example.com',
      has_password: true,
      from: 'mailer@example.com',
      from_name: 'Shop',
      use_tls: true,
      use_ssl: false,
    })

    expect(data.channels.domestic.host).toBe('smtp.example.com')
    expect(data.channels.domestic.enabled).toBe(true)
    expect(data.channels.domestic.has_password).toBe(true)
    expect(data.channels.overseas.host).toBe('')
  })

  it('clamps invalid retry and verify code values', () => {
    const data = normalizeSMTPData({
      verify_code_retry: { enabled: true, switch_on_attempt: 9, failover_enabled: true },
      verify_code: { expire_minutes: 0, send_interval_seconds: -1, max_attempts: 0, length: 99 },
    })
    expect(data.verify_code_retry.switch_on_attempt).toBe(3)
    expect(data.verify_code).toEqual({
      expire_minutes: 1,
      send_interval_seconds: 1,
      max_attempts: 1,
      length: 6,
    })
  })

  it('validates and normalizes domain rules like the backend', () => {
    expect(normalizeDomainRuleInput('  @Example.COM. ')).toBe('example.com')
    expect(isValidDomainRule('example.com')).toBe(true)
    expect(isValidDomainRule('sub.example-1.cn')).toBe(true)
    expect(isValidDomainRule('localhost')).toBe(false)
    expect(isValidDomainRule('-bad.example.com')).toBe(false)
    expect(isValidDomainRule('bad_.example.com')).toBe(false)
  })

  it('keeps empty routing lists when explicitly provided', () => {
    const data = normalizeSMTPData({
      channels: {},
      routing: { enabled: false, default_channel: 'overseas', domestic_domains: [], overseas_domains: [] },
    })
    expect(data.routing.domestic_domains).toEqual([])
    expect(data.routing.overseas_domains).toEqual([])
    expect(data.routing.default_channel).toBe('overseas')
    expect(createDefaultSMTPData().routing.domestic_domains.length).toBeGreaterThan(0)
  })
})