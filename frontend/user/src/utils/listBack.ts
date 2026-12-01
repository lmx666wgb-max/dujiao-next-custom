import type { RouteLocationRaw, Router } from 'vue-router'

/** 商品列表相关路由：从这些页面进入详情后，「返回商品列表」应优先走浏览器后退以恢复位置 */
export const PRODUCT_LIST_ROUTE_NAMES = new Set(['home', 'products', 'category-products'])

/** 面包屑「返回上一级」可恢复的列表页（商品/文章/公告/订单） */
export const BREADCRUMB_BACK_ROUTE_NAMES = new Set([
  ...PRODUCT_LIST_ROUTE_NAMES,
  'blog',
  'notice',
  'personal-center-orders',
])

const readPreviousPath = (): string | null => {
  if (typeof window === 'undefined') return null
  const back = (window.history.state as Record<string, unknown> | null)?.back
  return typeof back === 'string' && back ? back : null
}

/** 上一页是否是允许恢复位置的列表页 */
export function canGoBackToPreviousList(
  router: Router,
  names: ReadonlySet<string> = PRODUCT_LIST_ROUTE_NAMES,
): boolean {
  const previous = readPreviousPath()
  if (!previous) return false
  try {
    const resolved = router.resolve(previous)
    return names.has(String(resolved.name))
  } catch {
    return false
  }
}

/**
 * 优先返回浏览器上一页（保留原列表位置），没有列表历史时再跳到 fallback。
 * @returns 是否执行了 router.back()
 */
export function goBackToPreviousList(
  router: Router,
  fallback: RouteLocationRaw,
  names: ReadonlySet<string> = PRODUCT_LIST_ROUTE_NAMES,
): boolean {
  if (canGoBackToPreviousList(router, names)) {
    router.back()
    return true
  }
  router.push(fallback)
  return false
}
