import test from 'node:test'
import assert from 'node:assert/strict'
import { defaultFeatureFlags, isFeatureFlagEnabled, normalizeFeatureFlags } from '../src/features/feature-flags/featureFlags.ts'

test('feature flags default to all enabled', () => {
  const flags = normalizeFeatureFlags(undefined)
  for (const [key, value] of Object.entries(defaultFeatureFlags)) {
    assert.equal(flags[key as keyof typeof defaultFeatureFlags], value, `${key} should default to true`)
  }
})

test('explicit false wins and missing keys keep defaults', () => {
  const flags = normalizeFeatureFlags({ fly_to_cart: false, unknown_key: false })
  assert.equal(flags.fly_to_cart, false)
  assert.equal(flags.arrival_reminder, true)
  assert.equal((flags as Record<string, boolean>).unknown_key, undefined)
})

test('non-boolean values fall back to defaults', () => {
  const flags = normalizeFeatureFlags({ currency_format: 'false', scroll_restoration: 0 })
  assert.equal(flags.currency_format, true)
  assert.equal(flags.scroll_restoration, true)
})

test('config lookup handles unloaded or missing config', () => {
  assert.equal(isFeatureFlagEnabled(undefined, 'prism_theme_transition'), true)
  assert.equal(isFeatureFlagEnabled({}, 'prism_theme_transition'), true)
  assert.equal(isFeatureFlagEnabled({ storefront_feature_flags: { prism_theme_transition: false } }, 'prism_theme_transition'), false)
  assert.equal(isFeatureFlagEnabled({ storefront_feature_flags: { prism_theme_transition: 'false' } }, 'prism_theme_transition'), true)
})

test('unknown flag keys are false', () => {
  assert.equal(isFeatureFlagEnabled({}, 'not_a_flag' as never), false)
})
