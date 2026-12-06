export const defaultFeatureFlags = Object.freeze({
  arrival_reminder: true,
  guest_order_summary: true,
  guest_order_balance_pay: true,
  fly_to_cart: true,
  currency_format: true,
  scroll_restoration: true,
  prism_top_actions: true,
  prism_bottom_actions: true,
  prism_theme_transition: true,
  api_access: false,
  reseller_console: false,
})

export type FeatureFlagKey = keyof typeof defaultFeatureFlags
export type FeatureFlagMap = Record<FeatureFlagKey, boolean>

const featureFlagKeys = Object.keys(defaultFeatureFlags) as FeatureFlagKey[]

export const normalizeFeatureFlags = (raw: unknown): FeatureFlagMap => {
  const flags = { ...defaultFeatureFlags } as FeatureFlagMap
  if (!raw || typeof raw !== 'object') return flags
  const source = raw as Record<string, unknown>
  for (const key of featureFlagKeys) {
    if (typeof source[key] === 'boolean') {
      flags[key] = source[key] as boolean
    }
  }
  return flags
}

export const isFeatureFlagEnabled = (config: unknown, key: FeatureFlagKey): boolean => {
  if (!(key in defaultFeatureFlags)) return false
  const source = (config as Record<string, unknown> | undefined)?.storefront_feature_flags
  if (!source || typeof source !== 'object') return defaultFeatureFlags[key]
  const value = (source as Record<string, unknown>)[key]
  return typeof value === 'boolean' ? value : defaultFeatureFlags[key]
}
