/**
 * SKU 选择区的纯展示规则（与商品详情页 / 快捷购买弹窗共用）。
 *
 * 当前版本：每个 SKU 是一行独立选项，选中结果始终通过 sku_id 表达。
 * 下一版组合 SKU：后台把维度组合生成唯一 SKU 行后，这里仍按稳定 sku_id 做匹配与分页；
 * 组合维度分组只负责生成 / 过滤选项，不改变选中值必须是 sku_id 的契约，也不改变
 * 订单、活动限定 SKU、库存校验对 sku_id 的依赖。
 */

export interface SkuSelectionRow {
  id?: any
  is_active?: any
}

export interface SkuVisibilityOptions {
  /** 桌面端（>=640px）沿用原每行最多 4 个、超过 8 个折叠两行的规则 */
  isDesktop: boolean
  /** 用户是否手动展开了全部规格 */
  expanded: boolean
}

export const SKU_DESKTOP_COLLAPSE_THRESHOLD = 8
export const SKU_DESKTOP_VISIBLE_LIMIT = 8
export const SKU_MOBILE_COLLAPSE_THRESHOLD = 6
export const SKU_MOBILE_VISIBLE_LIMIT = 4

const toSkuId = (value: unknown): number => {
  const id = Math.trunc(Number(value || 0))
  return Number.isFinite(id) && id > 0 ? id : 0
}

export const getSkuCollapseThreshold = (isDesktop: boolean): number => (
  isDesktop ? SKU_DESKTOP_COLLAPSE_THRESHOLD : SKU_MOBILE_COLLAPSE_THRESHOLD
)

export const getSkuVisibleLimit = (isDesktop: boolean): number => (
  isDesktop ? SKU_DESKTOP_VISIBLE_LIMIT : SKU_MOBILE_VISIBLE_LIMIT
)

export const hasSkuOverflow = (total: number, isDesktop: boolean): boolean => (
  Number(total) > getSkuCollapseThreshold(isDesktop)
)

/**
 * 返回当前应收起的 SKU 选项。
 * 收起状态下如果已选 SKU 不在可见范围内，会把已选项置顶显示，避免选中态被隐藏；
 * 再点“收起”仍保持收起，用户随时可以重新展开选择全部规格。
 */
export function selectVisibleSkuRows<T extends SkuSelectionRow>(
  rows: T[],
  selectedSkuId: unknown,
  options: SkuVisibilityOptions,
): T[] {
  const list = Array.isArray(rows) ? rows : []
  const total = list.length
  if (!hasSkuOverflow(total, options.isDesktop) || options.expanded) return list

  const limit = getSkuVisibleLimit(options.isDesktop)
  const firstPage = list.slice(0, limit)
  const skuId = toSkuId(selectedSkuId)
  if (skuId <= 0) return firstPage

  const selectedIndex = list.findIndex((row) => toSkuId(row?.id) === skuId)
  const selectedRow = list[selectedIndex]
  if (selectedRow && selectedIndex >= limit) {
    return [selectedRow, ...firstPage.slice(0, limit - 1)]
  }
  return firstPage
}

/** 桌面端沿用现有列数策略；手机端固定两列，由外层 grid-cols-2 控制 */
export const getSkuGridClass = (count: number): string => {
  if (count <= 1) return ''
  if (count === 2) return 'sm:grid-cols-2'
  if (count === 3) return 'sm:grid-cols-3'
  return 'sm:grid-cols-2 lg:grid-cols-4'
}