import test from 'node:test'
import assert from 'node:assert/strict'
import {
  GUEST_PASSWORD_MIN_LENGTH,
  isGuestPasswordRequired,
  isGuestPasswordValid,
  resolvePaymentBlock,
  validateGuestPassword,
} from '../src/features/guest-checkout/guestCheckoutPolicy.ts'

test('guest password requirement follows site config', () => {
  assert.equal(isGuestPasswordRequired(undefined), false)
  assert.equal(isGuestPasswordRequired({}), false)
  assert.equal(isGuestPasswordRequired({ guest_order_password_required: false }), false)
  assert.equal(isGuestPasswordRequired({ guest_order_password_required: true }), true)
})

test('guest password validation keeps optional mode permissive', () => {
  assert.equal(validateGuestPassword('', false), null)
  assert.equal(validateGuestPassword('short', false), null)
  assert.equal(isGuestPasswordValid('', false), true)
})

test('guest password validation enforces required and minimum length', () => {
  assert.equal(validateGuestPassword('', true), 'missing')
  assert.equal(validateGuestPassword('   ', true), 'missing')
  assert.equal(validateGuestPassword('12345', true), 'tooShort')
  assert.equal(validateGuestPassword('123456', true), null)
  assert.equal(isGuestPasswordValid('12345', true), false)
  assert.equal(GUEST_PASSWORD_MIN_LENGTH, 6)
})

test('payment block reports wallet insufficiency first', () => {
  assert.equal(
    resolvePaymentBlock({
      walletOnlyPayment: true,
      expectedOnlinePayCents: 1,
      requiresOnlineChannel: true,
      paymentChannelCount: 0,
    }),
    'walletInsufficient',
  )
  assert.equal(
    resolvePaymentBlock({
      walletOnlyPayment: true,
      expectedOnlinePayCents: 0,
      requiresOnlineChannel: false,
      paymentChannelCount: 0,
    }),
    null,
  )
})

test('payment block reports missing online channels only when required', () => {
  assert.equal(
    resolvePaymentBlock({
      walletOnlyPayment: false,
      expectedOnlinePayCents: 100,
      requiresOnlineChannel: true,
      paymentChannelCount: 0,
    }),
    'noPaymentChannels',
  )
  assert.equal(
    resolvePaymentBlock({
      walletOnlyPayment: false,
      expectedOnlinePayCents: 0,
      requiresOnlineChannel: false,
      paymentChannelCount: 0,
    }),
    null,
  )
  assert.equal(
    resolvePaymentBlock({
      walletOnlyPayment: false,
      expectedOnlinePayCents: 100,
      requiresOnlineChannel: true,
      paymentChannelCount: 2,
    }),
    null,
  )
})
