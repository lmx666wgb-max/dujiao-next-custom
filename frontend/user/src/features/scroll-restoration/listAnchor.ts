/**
 * 列表页滚动锚点。
 *
 * 离开列表页时记录「视口顶部第一个商品/卡片 + 它距视口的偏移」，
 * 后退返回时按锚点恢复，而不是只记一个像素值：即使图片高度、列表条数变化，
 * 也能回到用户当时看到的那一件商品。
 */

const STATE_KEY = '__djListAnchor'

export interface ListAnchor {
  path: string
  selector: string
  index: number
  offset: number
  top: number
  height: number
}

type HistoryState = Record<string, unknown> & { [STATE_KEY]?: ListAnchor }

const readState = (): HistoryState => {
  const raw = window.history.state
  return raw && typeof raw === 'object' ? (raw as HistoryState) : {}
}

/** 当前 URL 是否列表页（离开这些页面时才记录锚点） */
export const LIST_ANCHOR_ROUTES = new Set([
  'home',
  'products',
  'category-products',
  'blog',
  'notice',
  'personal-center-orders',
])

function cssEscape(value: string): string {
  if (typeof CSS !== 'undefined' && typeof CSS.escape === 'function') return CSS.escape(value)
  return value.replace(/["\\]/g, '\\$&')
}

function resolveCandidate(el: HTMLElement): { selector: string; index: number } | null {
  const anchorKey = el.dataset.listAnchor
  if (anchorKey) {
    const selector = `[data-list-anchor="${cssEscape(anchorKey)}"]`
    const index = Array.from(document.querySelectorAll(selector)).indexOf(el)
    return { selector, index: Math.max(index, 0) }
  }
  if (el.tagName === 'A') {
    const href = el.getAttribute('href')
    if (href) {
      const selector = `a[href="${cssEscape(href)}"]`
      const index = Array.from(document.querySelectorAll(selector)).indexOf(el)
      return { selector, index: Math.max(index, 0) }
    }
  }
  return null
}

/**
 * 在导航离开列表页前调用：把当前可见的第一张卡片写入当前 history entry。
 * 只写当前 entry，不污染目标页；返回该 entry 时 scrollBehavior 读取。
 */
export function captureListAnchor(path = window.location.pathname): void {
  if (typeof window === 'undefined') return

  const candidates = Array.from(
    document.querySelectorAll<HTMLElement>(
      '[data-list-anchor], article.prism-row[role="link"], a[href^="/products/"], a[href^="/blog/"]',
    ),
  )
  const viewportTop = 88
  const picked =
    candidates.find((el) => {
      const rect = el.getBoundingClientRect()
      return rect.bottom > viewportTop && rect.top < window.innerHeight
    }) ?? null

  const anchor: ListAnchor = {
    path,
    selector: '',
    index: 0,
    offset: 0,
    top: Math.round(window.scrollY),
    height: Math.round(document.documentElement.scrollHeight),
  }

  if (picked) {
    const resolved = resolveCandidate(picked)
    if (resolved) {
      anchor.selector = resolved.selector
      anchor.index = resolved.index
      anchor.offset = Math.round(picked.getBoundingClientRect().top)
    }
  }

  const state = readState()
  state[STATE_KEY] = anchor
  try {
    window.history.replaceState(state, '')
  } catch {
    /* 状态写入失败时退化为 savedPosition */
  }
}

/** 读取目标 history entry 中保存的锚点（后退/前进时由 scrollBehavior 调用） */
export function readListAnchor(): ListAnchor | null {
  const anchor = readState()[STATE_KEY]
  return anchor ?? null
}

/** 等锚点元素真正渲染出来（列表接口返回后），最多等 timeoutMs */
export async function waitForListAnchor(anchor: ListAnchor, timeoutMs = 900): Promise<HTMLElement | null> {
  const startedAt = performance.now()
  while (performance.now() - startedAt < timeoutMs) {
    const list = document.querySelectorAll<HTMLElement>(anchor.selector)
    const el = list[anchor.index] ?? list[0]
    if (el) return el
    await new Promise<void>((resolve) => window.requestAnimationFrame(() => resolve()))
  }
  return null
}

/**
 * 等锚点元素的纵向位置稳定（图片/字体/列表高度变化结束），
 * 否则恢复后 banner 一加载又会把商品顶走。
 */
export async function waitForStableAnchor(el: HTMLElement, timeoutMs = 1200): Promise<void> {
  const startedAt = performance.now()
  let lastTop = Number.NaN
  let lastHeight = Number.NaN
  let stableFrames = 0
  while (performance.now() - startedAt < timeoutMs) {
    const top = el.getBoundingClientRect().top
    const height = document.documentElement.scrollHeight
    const steady =
      Number.isFinite(lastTop) &&
      Math.abs(top - lastTop) < 1.5 &&
      Number.isFinite(lastHeight) &&
      Math.abs(height - lastHeight) < 2
    if (steady) {
      stableFrames += 1
      if (stableFrames >= 6) return
    } else {
      stableFrames = 0
    }
    lastTop = top
    lastHeight = height
    await new Promise<void>((resolve) => window.requestAnimationFrame(() => resolve()))
  }
}

/** 把锚点元素对齐到离开时的屏幕位置 */
export function alignToAnchor(anchor: ListAnchor, el: HTMLElement) {
  const target = el.getBoundingClientRect().top + window.scrollY - anchor.offset
  window.scrollTo(0, Math.max(0, target))
}
