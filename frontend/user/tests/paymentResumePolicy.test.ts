import test from 'node:test'
import assert from 'node:assert/strict'
import {
  clearPaymentReturnPrompt,
  consumePaymentReturnPrompt,
  getCachedPaymentRestorePolicy,
  getPaymentResetPolicy,
  hasPaymentAutoLaunched,
  hasPaymentReturnPrompt,
  isCustomerSurchargePayment,
  isInactiveLatestPayment,
  isRedirectPaymentInteractionMode,
  markPaymentAutoLaunched,
  markPaymentReturnPrompt,
  resolveCheckoutPaymentRedirectURL,
  resolvePaymentAttemptKey,
  resolvePaymentAttemptKeyFromPayment,
  resolvePaymentInteractionLabelKey,
  resolvePaymentLaunchDecision,
  resolvePaymentLinkNavigationTarget,
  resolvePaymentPresentationMode,
  resolvePaymentResultTitleKey,
  shouldAutoLaunchPaymentOnce,
  shouldAutoOpenPaymentLink,
  shouldPromptPaymentResultDialog,
} from '../src/utils/paymentResumePolicy.ts'

const createMemoryStorage = () => {
  const values = new Map<string, string>()
  return {
    getItem: (key: string) => values.get(key) ?? null,
    setItem: (key: string, value: string) => {
      values.set(key, value)
    },
    removeItem: (key: string) => {
      values.delete(key)
    },
  }
}

test('manual payment method changes do not auto resume the latest payment', () => {
  assert.deepEqual(getPaymentResetPolicy('change_payment_method'), {
    resumeLatestPayment: false,
    clearSelectedChannel: true,
    stopActivePaymentWatch: true,
  })
})

test('route changes keep the normal latest payment resume behavior', () => {
  assert.deepEqual(getPaymentResetPolicy('route_change'), {
    resumeLatestPayment: true,
    clearSelectedChannel: false,
    stopActivePaymentWatch: false,
  })
})

test('cached payment restore resumes status watching without opening a cashier', () => {
  assert.deepEqual(getCachedPaymentRestorePolicy(), {
    startActivePaymentWatch: true,
    autoOpenPayLink: false,
  })
})

test('Alipay page and WAP modes use redirect presentation while QR stays scannable', () => {
  assert.equal(resolvePaymentPresentationMode('qr'), 'qr')
  assert.equal(resolvePaymentPresentationMode('redirect'), 'redirect')
  assert.equal(resolvePaymentPresentationMode('wap'), 'redirect')
  assert.equal(resolvePaymentPresentationMode('page'), 'redirect')
  assert.equal(isRedirectPaymentInteractionMode(' WAP '), true)
  assert.equal(isRedirectPaymentInteractionMode('qr'), false)
  assert.equal(resolvePaymentInteractionLabelKey('qr'), 'payment.modeQr')
  assert.equal(resolvePaymentInteractionLabelKey('wap'), 'payment.modeWap')
  assert.equal(resolvePaymentInteractionLabelKey('page'), 'payment.modePage')
  assert.equal(resolvePaymentResultTitleKey('qr'), 'payment.resultTitle')
  assert.equal(resolvePaymentResultTitleKey('wap'), 'payment.modeWap')
  assert.equal(resolvePaymentResultTitleKey('page'), 'payment.modePage')
})

test('redirect-style payments auto open regardless of customer fee policy', () => {
  assert.equal(
    shouldAutoOpenPaymentLink({ interaction_mode: 'redirect', pay_url: 'https://pay.example.com' }),
    true,
  )
  assert.equal(
    shouldAutoOpenPaymentLink({ interaction_mode: 'wap', pay_url: 'https://pay.example.com/alipay-wap' }),
    true,
  )
  assert.equal(
    shouldAutoOpenPaymentLink({ interaction_mode: 'page', pay_url: 'https://pay.example.com/alipay-page' }),
    true,
  )
  assert.equal(
    shouldAutoOpenPaymentLink({ interaction_mode: 'qr', pay_url: 'https://pay.example.com' }),
    false,
  )
  assert.equal(
    shouldAutoOpenPaymentLink({ interaction_mode: 'redirect', pay_url: '   ' }),
    false,
  )
  assert.equal(
    shouldAutoOpenPaymentLink({ interaction_mode: 'redirect', pay_url: 'https://pay.example.com', fee_policy: 'customer_surcharge' }),
    true,
  )
  assert.equal(
    shouldAutoOpenPaymentLink({ interaction_mode: 'redirect', pay_url: 'https://pay.example.com', fee_policy: 'legacy_customer_surcharge' }),
    true,
  )
  assert.equal(isCustomerSurchargePayment({ fee_policy: 'merchant_absorbed' }), false)
  assert.equal(isCustomerSurchargePayment({ fee_policy: 'legacy_customer_surcharge' }), true)
})

test('checkout only redirects to safe redirect-style payment URLs', () => {
  assert.equal(
    resolveCheckoutPaymentRedirectURL({ interaction_mode: 'redirect', pay_url: ' https://pay.example.com/submit ' }),
    'https://pay.example.com/submit',
  )
  assert.equal(
    resolveCheckoutPaymentRedirectURL({ interaction_mode: 'wap', pay_url: 'http://pay.example.com/wap' }),
    'http://pay.example.com/wap',
  )
  assert.equal(
    resolveCheckoutPaymentRedirectURL({ interaction_mode: 'page', pay_url: '/api/v1/payments/epay-form?token=abc' }),
    '/api/v1/payments/epay-form?token=abc',
  )
  assert.equal(
    resolveCheckoutPaymentRedirectURL({ interaction_mode: 'redirect', pay_url: 'https://pay.example.com', fee_policy: 'customer_surcharge' }),
    'https://pay.example.com',
  )
  assert.equal(resolveCheckoutPaymentRedirectURL({ interaction_mode: 'qr', pay_url: 'https://pay.example.com' }), '')
  assert.equal(resolveCheckoutPaymentRedirectURL({ interaction_mode: 'redirect', pay_url: '   ' }), '')
  assert.equal(resolveCheckoutPaymentRedirectURL({ interaction_mode: 'redirect', pay_url: 'javascript:alert(1)' }), '')
  assert.equal(resolveCheckoutPaymentRedirectURL({ interaction_mode: 'redirect', pay_url: '//evil.example.com' }), '')
  assert.equal(resolveCheckoutPaymentRedirectURL({ order_no: 'DJ1', payment_error: 'failed' }), '')
  assert.equal(resolveCheckoutPaymentRedirectURL(null), '')
})

test('automatic cashier navigation uses the current tab to avoid popup blocking', () => {
  assert.equal(resolvePaymentLinkNavigationTarget(true), 'current-tab')
  assert.equal(resolvePaymentLinkNavigationTarget(false), 'new-window')
})

test('auto launch requires launch flag, redirect payment and a fresh payment attempt', () => {
  const storage = createMemoryStorage()
  const payment = { payment_id: 88, interaction_mode: 'redirect', pay_url: 'https://pay.example.com/88' }

  assert.equal(shouldAutoLaunchPaymentOnce(payment, false, storage, 'DJ1'), false)
  assert.equal(shouldAutoLaunchPaymentOnce(payment, true, storage, 'DJ1'), true)

  const key = resolvePaymentAttemptKeyFromPayment('DJ1', payment)
  assert.equal(key, 'DJ1:88')
  assert.equal(resolvePaymentAttemptKey('DJ1', 0), '')
  assert.equal(markPaymentAutoLaunched(storage, key), true)
  assert.equal(hasPaymentAutoLaunched(storage, key), true)
  assert.equal(shouldAutoLaunchPaymentOnce(payment, true, storage, 'DJ1'), false)
  // 同一订单的新支付尝试仍然允许首次自动跳转一次
  assert.equal(
    shouldAutoLaunchPaymentOnce({ ...payment, payment_id: 89, pay_url: 'https://pay.example.com/89' }, true, storage, 'DJ1'),
    true,
  )
  // 二维码支付或非法链接永不自动跳转
  assert.equal(
    shouldAutoLaunchPaymentOnce({ ...payment, interaction_mode: 'qr' }, true, storage, 'DJ2'),
    false,
  )
  assert.equal(
    shouldAutoLaunchPaymentOnce({ ...payment, pay_url: 'javascript:alert(1)' }, true, storage, 'DJ2'),
    false,
  )
  assert.equal(shouldAutoLaunchPaymentOnce(payment, true, null, 'DJ1'), false)
})

test('return prompt is per payment attempt and is consumed once', () => {
  const storage = createMemoryStorage()
  assert.equal(hasPaymentReturnPrompt(storage, 'DJ1:88'), false)
  assert.equal(markPaymentReturnPrompt(storage, 'DJ1:88'), true)
  assert.equal(hasPaymentReturnPrompt(storage, 'DJ1:88'), true)
  assert.equal(consumePaymentReturnPrompt(storage, 'DJ1:88'), true)
  assert.equal(hasPaymentReturnPrompt(storage, 'DJ1:88'), false)
  assert.equal(consumePaymentReturnPrompt(storage, 'DJ1:88'), false)

  markPaymentReturnPrompt(storage, 'DJ1:89')
  clearPaymentReturnPrompt(storage, 'DJ1:89')
  assert.equal(hasPaymentReturnPrompt(storage, 'DJ1:89'), false)
})

test('inactive latest payment responses and prompt eligibility are explicit', () => {
  assert.equal(isInactiveLatestPayment({ status: 'superseded' }), true)
  assert.equal(isInactiveLatestPayment({ status: ' INACTIVE ' }), true)
  assert.equal(isInactiveLatestPayment({ status: 'pending' }), false)
  assert.equal(isInactiveLatestPayment(null), false)
  assert.equal(shouldPromptPaymentResultDialog({ interaction_mode: 'redirect', pay_url: 'https://pay.example.com' }), true)
  assert.equal(shouldPromptPaymentResultDialog({ interaction_mode: 'qr', pay_url: 'https://pay.example.com' }), false)
})

test('launch overlay waits before auto jump and never auto jumps after timeout or suppression', () => {
  assert.equal(
    resolvePaymentLaunchDecision({ shouldAutoLaunch: true, phase: 'waiting', suppressed: false }),
    'auto-launch',
  )
  assert.equal(
    resolvePaymentLaunchDecision({ shouldAutoLaunch: true, phase: 'idle', suppressed: false }),
    'auto-launch',
  )
  assert.equal(
    resolvePaymentLaunchDecision({ shouldAutoLaunch: true, phase: 'timeout', suppressed: false }),
    'manual-only',
  )
  assert.equal(
    resolvePaymentLaunchDecision({ shouldAutoLaunch: true, phase: 'idle', suppressed: true }),
    'manual-only',
  )
  assert.equal(
    resolvePaymentLaunchDecision({ shouldAutoLaunch: true, phase: 'timeout', suppressed: true }),
    'manual-only',
  )
  assert.equal(
    resolvePaymentLaunchDecision({ shouldAutoLaunch: false, phase: 'waiting', suppressed: false }),
    'none',
  )
  assert.equal(
    resolvePaymentLaunchDecision({ shouldAutoLaunch: false, phase: 'timeout', suppressed: true }),
    'none',
  )
})
