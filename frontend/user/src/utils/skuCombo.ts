export interface ComboSpecValue {
  key: string
  label: Record<string, string>
}

export interface ComboSpecDimension {
  key: string
  label: Record<string, string>
  values: ComboSpecValue[]
}

type LabelInput = Record<string, unknown> | string | null | undefined

const SUPPORTED_LOCALES = ['zh-CN', 'zh-TW', 'en-US'] as const

const normalizeText = (value: unknown) => String(value ?? '').trim()

const normalizeLabel = (raw: LabelInput): Record<string, string> => {
  if (typeof raw === 'string') {
    const text = raw.trim()
    return text ? { 'zh-CN': text, 'zh-TW': text, 'en-US': text } : {}
  }
  if (!raw || typeof raw !== 'object') return {}
  const result: Record<string, string> = {}
  for (const locale of SUPPORTED_LOCALES) {
    const text = normalizeText((raw as Record<string, unknown>)[locale])
    if (text) result[locale] = text
  }
  if (!result['zh-CN']) {
    const fallback = Object.values(raw).map((item) => normalizeText(item)).find(Boolean)
    if (fallback) result['zh-CN'] = fallback
  }
  return result
}

export const normalizeComboDimensions = (raw: unknown): ComboSpecDimension[] => {
  if (typeof raw === 'string') {
    try {
      return normalizeComboDimensions(JSON.parse(raw))
    } catch {
      return []
    }
  }
  const source = Array.isArray(raw)
    ? raw
    : raw && typeof raw === 'object' && Array.isArray((raw as Record<string, unknown>).dimensions)
      ? ((raw as Record<string, unknown>).dimensions as unknown[])
      : []
  const dimensions: ComboSpecDimension[] = []
  for (const dimRaw of source) {
    if (!dimRaw || typeof dimRaw !== 'object') continue
    const dim = dimRaw as Record<string, unknown>
    const key = normalizeText(dim.key)
    if (!key) continue
    const valuesRaw = Array.isArray(dim.values) ? dim.values : []
    const values: ComboSpecValue[] = []
    for (const valueRaw of valuesRaw) {
      if (!valueRaw || typeof valueRaw !== 'object') continue
      const value = valueRaw as Record<string, unknown>
      const valueKey = normalizeText(value.key)
      if (!valueKey) continue
      values.push({ key: valueKey, label: normalizeLabel(value.label as LabelInput) })
    }
    if (!values.length) continue
    dimensions.push({ key, label: normalizeLabel(dim.label as LabelInput), values })
  }
  return dimensions
}

export const resolveComboLabel = (label: Record<string, string>, locale?: string, fallback = ''): string => {
  const normalizedLocale = normalizeText(locale).toLowerCase()
  const chain = normalizedLocale.startsWith('en')
    ? ['en-US', 'zh-CN', 'zh-TW']
    : normalizedLocale.startsWith('zh-tw') || normalizedLocale.startsWith('zh-hk') || normalizedLocale.startsWith('zh-mo')
      ? ['zh-TW', 'zh-CN', 'en-US']
      : ['zh-CN', 'zh-TW', 'en-US']
  for (const code of chain) {
    const text = normalizeText(label[code])
    if (text) return text
  }
  for (const code of SUPPORTED_LOCALES) {
    const text = normalizeText(label[code])
    if (text) return text
  }
  return fallback
}

const readSkuKeyValues = (sku: any): Record<string, string> | null => {
  const raw = sku?.spec_key_values
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return null
  const result: Record<string, string> = {}
  for (const [key, value] of Object.entries(raw)) {
    if (typeof value === 'string' && value.trim()) result[key] = value.trim()
  }
  return Object.keys(result).length ? result : null
}

/**
 * 前台只展示在当前 active SKU 中实际出现的规格值；后台额外定义但未生成组合的值不会出现，
 * 避免用户点到不存在的组合。
 */
export const resolveComboDimensionsForSkus = (raw: unknown, skus: any[]): ComboSpecDimension[] => {
  const dimensions = normalizeComboDimensions(raw)
  if (!dimensions.length || !Array.isArray(skus) || !skus.length) return []
  const used: Record<string, Set<string>> = {}
  for (const sku of skus) {
    const keyValues = readSkuKeyValues(sku)
    if (!keyValues) continue
    for (const [key, value] of Object.entries(keyValues)) {
      if (!used[key]) used[key] = new Set()
      used[key].add(value)
    }
  }
  return dimensions
    .map((dim) => ({
      ...dim,
      values: dim.values.filter((value) => used[dim.key]?.has(value.key)),
    }))
    .filter((dim) => dim.values.length > 0)
}

export const comboSkuKeyValues = (sku: any): Record<string, string> | null => readSkuKeyValues(sku)

export const selectionFromComboSku = (sku: any, dimensions: ComboSpecDimension[]): Record<string, string> => {
  const keyValues = readSkuKeyValues(sku)
  const selection: Record<string, string> = {}
  if (!keyValues) return selection
  for (const dim of dimensions) {
    const value = keyValues[dim.key]
    if (value) selection[dim.key] = value
  }
  return selection
}

const skuMatchesSelection = (sku: any, selection: Record<string, string>): boolean => {
  const keyValues = readSkuKeyValues(sku)
  if (!keyValues) return false
  for (const [key, value] of Object.entries(selection)) {
    if (!value) continue
    if (keyValues[key] !== value) return false
  }
  return true
}

export const findComboSkuForSelection = (
  skus: any[],
  selection: Record<string, string>,
  dimensions: ComboSpecDimension[],
): any | null => {
  if (!Array.isArray(skus) || !dimensions.length || !skus.length) return null
  if (dimensions.some((dim) => !selection[dim.key])) return null
  return skus.find((sku) => {
    const keyValues = readSkuKeyValues(sku)
    if (!keyValues) return false
    return dimensions.every((dim) => keyValues[dim.key] === selection[dim.key])
  }) || null
}

export const isComboValueSelectable = (
  skus: any[],
  dimKey: string,
  valueKey: string,
  isPurchasable: (sku: any) => boolean,
): boolean => {
  if (!Array.isArray(skus) || !dimKey || !valueKey) return false
  return skus.some((sku) => {
    if (!sku || sku.is_active === false) return false
    const keyValues = readSkuKeyValues(sku)
    return keyValues?.[dimKey] === valueKey && isPurchasable(sku)
  })
}

/**
 * 点选某个规格值后的落点：
 * 1) 优先保留其它维度当前已选值，找到包含点击值的可售 SKU；
 * 2) 如果当前其它维度组合不可售，则在包含点击值的可售 SKU 中，优先保留最多已选值的组合；
 * 3) 保证不会出现「每个值都因为当前已选值被禁用」的互锁死路。
 */
export const resolveSelectionForComboValue = (
  dimensions: ComboSpecDimension[],
  skus: any[],
  currentSelection: Record<string, string>,
  dimKey: string,
  valueKey: string,
  isPurchasable: (sku: any) => boolean,
): { selection: Record<string, string>; sku: any } | null => {
  const candidates = (Array.isArray(skus) ? skus : []).filter((sku) => {
    if (!sku || sku.is_active === false) return false
    const keyValues = readSkuKeyValues(sku)
    return keyValues?.[dimKey] === valueKey && isPurchasable(sku)
  })
  if (!candidates.length) return null

  const exact = candidates.find((sku) => skuMatchesSelection(sku, currentSelection))
  let chosen = exact
  if (!chosen) {
    let bestScore = -1
    for (const sku of candidates) {
      const keyValues = readSkuKeyValues(sku) || {}
      let score = 0
      for (const dim of dimensions) {
        if (dim.key === dimKey) continue
        if (currentSelection[dim.key] && keyValues[dim.key] === currentSelection[dim.key]) score += 1
      }
      if (score > bestScore) {
        bestScore = score
        chosen = sku
      }
    }
  }
  if (!chosen) return null
  return { selection: selectionFromComboSku(chosen, dimensions), sku: chosen }
}

export const comboSelectionLabel = (
  dimensions: ComboSpecDimension[],
  selection: Record<string, string>,
  locale?: string,
): string => {
  const parts: string[] = []
  for (const dim of dimensions) {
    const valueKey = selection[dim.key]
    if (!valueKey) continue
    const value = dim.values.find((item) => item.key === valueKey)
    if (!value) continue
    parts.push(resolveComboLabel(value.label, locale, value.key))
  }
  return parts.join(' / ')
}