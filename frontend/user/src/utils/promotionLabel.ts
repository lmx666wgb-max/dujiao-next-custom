export type PromotionRuleLike = {
  id?: number | string
  type?: string
  per_order_limit?: number | string | null
  daily_limit?: number | string | null
  per_user_total_limit?: number | string | null
  total_quota?: number | string | null
  promotion_type?: string
  promotion_per_order_limit?: number | string | null
  promotion_daily_limit?: number | string | null
  promotion_per_user_total_limit?: number | string | null
  promotion_total_quota?: number | string | null
}

export type PromotionSkuLike = {
  id?: number | string
  promotion_id?: number | string | null
  promotion_price_amount?: number | string | null
}

type Translate = (key: string) => string

const positiveNumber = (value: unknown) => {
  const num = Number(value ?? 0)
  return Number.isFinite(num) && num > 0
}

/**
 * 根据活动类型与限购配置返回前台标签 i18n key。
 * 优先级：任一项限购配置 > 仅活动总量 > 普通活动。
 */
export function getPromotionLabelKey(rule?: PromotionRuleLike | null): string {
  const type = String(rule?.type ?? rule?.promotion_type ?? '').trim().toLowerCase()
  const hasPurchaseLimit =
    positiveNumber(rule?.per_order_limit ?? rule?.promotion_per_order_limit) ||
    positiveNumber(rule?.daily_limit ?? rule?.promotion_daily_limit) ||
    positiveNumber(rule?.per_user_total_limit ?? rule?.promotion_per_user_total_limit)
  const hasTotalQuota = positiveNumber(rule?.total_quota ?? rule?.promotion_total_quota)

  if (type === 'percent') {
    if (hasPurchaseLimit) return 'products.promotionTagPercentLimited'
    if (hasTotalQuota) return 'products.promotionTagPercentQuota'
    return 'products.promotionTagPercent'
  }
  if (type === 'fixed') {
    if (hasPurchaseLimit) return 'products.promotionTagFixedLimited'
    if (hasTotalQuota) return 'products.promotionTagFixedQuota'
    return 'products.promotionTagFixed'
  }
  if (hasPurchaseLimit) return 'products.promotionTagLimited'
  if (hasTotalQuota) return 'products.promotionTagQuota'
  return 'products.promotionTag'
}

export function resolvePromotionLabel(rule: PromotionRuleLike | null | undefined, t: Translate): string {
  return t(getPromotionLabelKey(rule))
}

/** 列表卡片：根据商品级展示活动匹配对应规则 */
export function pickPromotionRuleForProduct(product: unknown): PromotionRuleLike | null {
  const p = (product ?? {}) as {
    promotion_id?: number | string | null
    promotion_type?: string | null
    promotion_rules?: PromotionRuleLike[] | PromotionRuleLike | null
  }
  const rules = Array.isArray(p.promotion_rules)
    ? p.promotion_rules
    : p.promotion_rules
      ? [p.promotion_rules]
      : []
  const promotionId = Number(p.promotion_id ?? 0)
  if (promotionId > 0) {
    const matched = rules.find((rule) => Number(rule?.id ?? 0) === promotionId)
    if (matched) return matched
  }
  const promotionType = String(p.promotion_type ?? '').trim().toLowerCase()
  if (promotionType) {
    const matched = rules.find((rule) => String(rule?.type ?? '').trim().toLowerCase() === promotionType)
    if (matched) return matched
    if (rules.length === 0) return { type: promotionType }
  }
  return rules[0] ?? null
}

/** 详情/快捷购买：根据当前命中活动的 SKU 匹配对应规则 */
export function pickPromotionRuleForSku(
  product: unknown,
  sku: PromotionSkuLike | null | undefined,
  applicableRules: PromotionRuleLike[] | null | undefined,
): PromotionRuleLike | null {
  const rules = Array.isArray(applicableRules) ? applicableRules : []
  if (rules.length > 0) {
    const skuPromotionId = Number(sku?.promotion_id ?? 0)
    if (skuPromotionId > 0) {
      const matched = rules.find((rule) => Number(rule?.id ?? 0) === skuPromotionId)
      if (matched) return matched
    }
    const p = (product ?? {}) as { promotion_id?: number | string | null }
    const productPromotionId = Number(p.promotion_id ?? 0)
    if (productPromotionId > 0) {
      const matched = rules.find((rule) => Number(rule?.id ?? 0) === productPromotionId)
      if (matched) return matched
    }
    return rules[0] ?? null
  }
  const p = (product ?? {}) as { promotion_type?: string | null }
  if (String(p.promotion_type ?? '').trim()) {
    return { type: String(p.promotion_type).trim() }
  }
  return null
}