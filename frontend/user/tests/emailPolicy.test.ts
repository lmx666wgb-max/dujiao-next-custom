import test from 'node:test'
import assert from 'node:assert/strict'
import {
  DEFAULT_ALLOWED_EMAIL_DOMAINS,
  EMAIL_DOMAIN_NOT_ALLOWED_CODE,
  getAllowedEmailDomainsFromConfig,
  getEmailDomain,
  isEmailDomainNotAllowedError,
  isUnsupportedEmailDomain,
  normalizeAllowedEmailDomains,
} from '../src/utils/emailPolicy.ts'

test('falls back to default allowlist when config is empty', () => {
  assert.deepEqual(normalizeAllowedEmailDomains([]), [...DEFAULT_ALLOWED_EMAIL_DOMAINS])
  assert.deepEqual(getAllowedEmailDomainsFromConfig({}), [...DEFAULT_ALLOWED_EMAIL_DOMAINS])
  assert.deepEqual(getAllowedEmailDomainsFromConfig({ allowed_email_domains: null }), [...DEFAULT_ALLOWED_EMAIL_DOMAINS])
})

test('normalizes and deduplicates configured domains', () => {
  assert.deepEqual(
    normalizeAllowedEmailDomains([' QQ.COM ', '@163.com', 'qq.com', '', 'vip.163.com']),
    ['qq.com', '163.com', 'vip.163.com'],
  )
})

test('matches domains exactly with lowercase and no subdomain wildcard', () => {
  assert.equal(getEmailDomain(' User@QQ.COM '), 'qq.com')
  assert.equal(isUnsupportedEmailDomain('user@qq.com', DEFAULT_ALLOWED_EMAIL_DOMAINS), false)
  assert.equal(isUnsupportedEmailDomain('user@vip.qq.com', DEFAULT_ALLOWED_EMAIL_DOMAINS), false)
  assert.equal(isUnsupportedEmailDomain('user@mail.qq.com', DEFAULT_ALLOWED_EMAIL_DOMAINS), true)
  assert.equal(isUnsupportedEmailDomain('user@outlook.com', DEFAULT_ALLOWED_EMAIL_DOMAINS), true)
  assert.equal(isUnsupportedEmailDomain('user@login.local', DEFAULT_ALLOWED_EMAIL_DOMAINS), true)
})

test('ignores malformed values without a domain for domain-policy checks', () => {
  assert.equal(getEmailDomain('not-an-email'), '')
  assert.equal(isUnsupportedEmailDomain('not-an-email', DEFAULT_ALLOWED_EMAIL_DOMAINS), false)
  assert.equal(isUnsupportedEmailDomain('@qq.com', DEFAULT_ALLOWED_EMAIL_DOMAINS), false)
})

test('recognizes backend email domain error code', () => {
  assert.equal(isEmailDomainNotAllowedError({ errorCode: EMAIL_DOMAIN_NOT_ALLOWED_CODE }), true)
  assert.equal(isEmailDomainNotAllowedError({ error_code: EMAIL_DOMAIN_NOT_ALLOWED_CODE }), true)
  assert.equal(isEmailDomainNotAllowedError({ message: '暂不支持该邮箱' }), true)
  assert.equal(isEmailDomainNotAllowedError({ errorCode: 'error.email_invalid' }), false)
})