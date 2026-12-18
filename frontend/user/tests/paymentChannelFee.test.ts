import test from 'node:test'
import assert from 'node:assert/strict'
import { calculateChannelFeeCents, resolveChannelFeeDisplay } from '../src/utils/paymentChannelFee.ts'

test('merchant bearer and legacy channels hide surcharge fields and show free', () => {
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'merchant_absorbed', fee_rate: '6.00', fixed_fee: '0.50' }),
    { free: true, rate: null, fixed: null },
  )
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: '', fee_rate: '6.00', fixed_fee: '0.50' }),
    { free: true, rate: null, fixed: null },
  )
})

test('customer surcharge with empty or zero fields shows free', () => {
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'customer_surcharge', fee_rate: '', fixed_fee: '0' }),
    { free: true, rate: null, fixed: null },
  )
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'customer_surcharge', fee_rate: null, fixed_fee: '' }),
    { free: true, rate: null, fixed: null },
  )
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'customer_surcharge', fee_rate: '0.00', fixed_fee: '0.00' }),
    { free: true, rate: null, fixed: null },
  )
})

test('customer surcharge hides missing or zero parts and formats positive parts', () => {
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'customer_surcharge', fee_rate: '6.00', fixed_fee: '0' }),
    { free: false, rate: '6', fixed: null },
  )
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'customer_surcharge', fee_rate: '2.50', fixed_fee: '' }),
    { free: false, rate: '2.5', fixed: null },
  )
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'customer_surcharge', fee_rate: '0.13', fixed_fee: null }),
    { free: false, rate: '0.13', fixed: null },
  )
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'customer_surcharge', fee_rate: '', fixed_fee: '1' }),
    { free: false, rate: null, fixed: '1.00' },
  )
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'customer_surcharge', fee_rate: '6.00', fixed_fee: '0.50' }),
    { free: false, rate: '6', fixed: '0.50' },
  )
})

test('customer surcharge ignores invalid and negative fields', () => {
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'customer_surcharge', fee_rate: '-2', fixed_fee: 'abc' }),
    { free: true, rate: null, fixed: null },
  )
  assert.deepEqual(
    resolveChannelFeeDisplay({ fee_policy: 'legacy_customer_surcharge', fee_rate: '6.00', fixed_fee: '0' }),
    { free: false, rate: '6', fixed: null },
  )
})

test('customer surcharge fee estimation matches backend calculation', () => {
  const rateChannel = { fee_policy: 'customer_surcharge', fee_rate: '6.00', fixed_fee: '0' }
  assert.equal(calculateChannelFeeCents(rateChannel, 199), 12)
  assert.equal(calculateChannelFeeCents(rateChannel, 150), 9)
  assert.equal(calculateChannelFeeCents(rateChannel, 25), 2)
  assert.equal(calculateChannelFeeCents({ fee_policy: 'customer_surcharge', fee_rate: '', fixed_fee: '1.00' }, 199), 100)
  assert.equal(calculateChannelFeeCents({ fee_policy: 'customer_surcharge', fee_rate: '6.00', fixed_fee: '1.00' }, 199), 112)
})

test('fee estimation ignores free, invalid and non-positive amounts', () => {
  assert.equal(calculateChannelFeeCents({ fee_policy: 'merchant_absorbed', fee_rate: '6.00', fixed_fee: '1.00' }, 199), 0)
  assert.equal(calculateChannelFeeCents({ fee_policy: 'customer_surcharge', fee_rate: '', fixed_fee: '0' }, 199), 0)
  assert.equal(calculateChannelFeeCents({ fee_policy: 'customer_surcharge', fee_rate: '-2', fixed_fee: 'abc' }, 199), 0)
  assert.equal(calculateChannelFeeCents({ fee_policy: 'customer_surcharge', fee_rate: '6.00', fixed_fee: '0' }, 0), 0)
  assert.equal(calculateChannelFeeCents({ fee_policy: 'customer_surcharge', fee_rate: '6.00', fixed_fee: '0' }, -100), 0)
  assert.equal(calculateChannelFeeCents(null, 199), 0)
})