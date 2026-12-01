import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'

/**
 * 横向导航「放不下就折叠成更多」的测量逻辑。
 *
 * 用法：给行容器绑定 rowRef，并保证它自身有确定宽度（如 flex-1 + min-w-0，
 * 或父级块级元素的整宽），否则它会被内容撑开、永远算出「都放得下」。
 * 行内每个可折叠项加 `data-ov-item`，用 `v-show="index < visibleCount"` 控制显隐；
 * 「更多」触发器要常驻 DOM（无溢出时用 absolute + opacity-0 藏起来），
 * 这样它的宽度随时可量，不会因为显隐来回抖动。
 */
export interface OverflowCollapseOptions {
  /** 横向排列的行容器 */
  rowRef: Ref<HTMLElement | null | undefined>
  /** 当前项目总数 */
  count: Ref<number>
  /** 「更多」触发器，用于读取真实宽度 */
  moreRef?: Ref<HTMLElement | null | undefined>
  /** 触发器还没量到时的兜底宽度 */
  fallbackReserve?: number
}

export function useOverflowCollapse(options: OverflowCollapseOptions) {
  const { locale } = useI18n()

  const visibleCount = ref(options.count.value)
  const itemWidths = ref<number[]>([])
  const hasOverflow = computed(() => visibleCount.value < options.count.value)

  let frame = 0
  let observer: ResizeObserver | null = null
  // 测量期间禁止 fit 改写 visibleCount，否则会把刚展开的项又收回去、量到 0 宽
  let measuring = false

  const readGap = (el: HTMLElement) => {
    const raw = getComputedStyle(el).columnGap
    const gap = Number.parseFloat(raw)
    return Number.isFinite(gap) ? gap : 0
  }

  /** 重新量宽度：先全部展开（display:none 的项量出来是 0），量完再按空间收起来 */
  const remeasure = async (): Promise<void> => {
    const el = options.rowRef.value
    const total = options.count.value
    if (!el || total <= 0) {
      itemWidths.value = []
      visibleCount.value = 0
      return
    }
    visibleCount.value = total
    measuring = true
    try {
      await nextTick()
      const nodes = el.querySelectorAll<HTMLElement>('[data-ov-item]')
      itemWidths.value = Array.from(nodes).map((node) => node.offsetWidth)
    } finally {
      measuring = false
    }
    fit()
  }

  const fit = () => {
    if (measuring) return
    const el = options.rowRef.value
    const total = options.count.value
    if (!el) return
    if (total <= 0) {
      visibleCount.value = 0
      return
    }
    const available = el.clientWidth
    // 容器不可见（如桌面导航在手机断点下 display:none）时不判定，等它出现再算
    if (available <= 0) return

    const widths = itemWidths.value
    if (widths.length !== total || widths.some((width) => width <= 0)) {
      void remeasure()
      return
    }

    const gap = readGap(el)
    const moreWidth = options.moreRef?.value?.offsetWidth || options.fallbackReserve || 72

    let sum = 0
    for (let i = 0; i < total; i += 1) sum += widths[i] ?? 0
    if (sum + gap * (total - 1) <= available) {
      visibleCount.value = total
      return
    }

    let used = 0
    let fitCount = 0
    while (fitCount < total) {
      const next = used + (fitCount > 0 ? gap : 0) + (widths[fitCount] ?? 0)
      // 还要留出「更多」按钮和它前面那道间距
      if (next + gap + moreWidth > available) break
      used = next
      fitCount += 1
    }
    visibleCount.value = Math.max(1, fitCount)
  }

  const scheduleFit = () => {
    if (typeof requestAnimationFrame !== 'function') {
      fit()
      return
    }
    if (frame) cancelAnimationFrame(frame)
    frame = requestAnimationFrame(() => {
      frame = 0
      fit()
    })
  }

  onMounted(() => {
    void remeasure()
    const el = options.rowRef.value
    if (el && typeof ResizeObserver !== 'undefined') {
      observer = new ResizeObserver(() => scheduleFit())
      observer.observe(el)
    }
    // 字体/图标加载完成后文案宽度会变，补测一次
    if (typeof document !== 'undefined' && document.fonts?.ready) {
      void document.fonts.ready.then(() => remeasure()).catch(() => undefined)
    }
  })

  onBeforeUnmount(() => {
    observer?.disconnect()
    observer = null
    if (frame) cancelAnimationFrame(frame)
  })

  watch(options.count, () => {
    void remeasure()
  })

  watch(locale, () => {
    void remeasure()
  })

  return { visibleCount, hasOverflow, remeasure, refit: scheduleFit }
}
