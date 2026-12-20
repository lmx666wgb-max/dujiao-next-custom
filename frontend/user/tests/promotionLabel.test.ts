import test from 'node:test'
import assert from 'node:assert/strict'
import {
  getPromotionLabelKey,
  pickPromotionRuleForProduct,
  pickPromotionRuleForSku,
  resolvePromotionLabel,
} from '../src/utils/promotionLabel.ts'

const t = (key: string) => key

test('promotion labels distinguish type and limit configuration', () => {
  assert.equal(getPromotionLabelKey({ type: 'special_price' }), 'products.promotionTag')
  assert.equal(getPromotionLabelKey({ type: 'special_price', total_quota: 20 }), 'products.promotionTagQuota')
  assert.equal(getPromotionLabelKey({ type: 'special_price', per_order_limit: 2, total_quota: 20 }), 'products.promotionTagLimited')

  assert.equal(getPromotionLabelKey({ type: 'percent' }), 'products.promotionTagPercent')
  assert.equal(getPromotionLabelKey({ type: 'percent', total_quota: 10 }), 'products.promotionTagPercentQuota')
  assert.equal(getPromotionLabelKey({ type: 'percent', daily_limit: 3, total_quota: 10 }), 'products.promotionTagPercentLimited')

  assert.equal(getPromotionLabelKey({ type: 'fixed' }), 'products.promotionTagFixed')
  assert.equal(getPromotionLabelKey({ type: 'fixed', total_quota: 5 }), 'products.promotionTagFixedQuota')
  assert.equal(getPromotionLabelKey({ type: 'fixed', per_user_total_limit: 1 }), 'products.promotionTagFixedLimited')
})

test('promotion label supports checkout preview fields and zero values', () => {
  assert.equal(resolvePromotionLabel({ promotion_type: 'percent', promotion_total_quota: 8 }, t), 'products.promotionTagPercentQuota')
  assert.equal(
    resolvePromotionLabel({
      promotion_type: 'fixed',
      promotion_per_order_limit: 0,
      promotion_daily_limit: 0,
      promotion_per_user_total_limit: 0,
      promotion_total_quota: 0,
    }, t),
    'products.promotionTagFixed',
  )
})

test('product and sku rule matching selects the effective rule', () => {
  const rules = [
    { id: 1, type: 'special_price', per_order_limit: 0, total_quota: 0 },
    { id: 2, type: 'fixed', total_quota: 10 },
  ]
  assert.equal(pickPromotionRuleForProduct({ promotion_id: 2, promotion_type: 'fixed', promotion_rules: rules })?.id, 2)

  const matchedSkuRule = pickPromotionRuleForSku(
    { promotion_id: 1, promotion_type: 'special_price' },
    { id: 50, promotion_id: 2, promotion_price_amount: '8.90' },
    [rules[1]],
  )
  assert.equal(matchedSkuRule?.id, 2)
  assert.equal(getPromotionLabelKey(matchedSkuRule), 'products.promotionTagFixedQuota')
})