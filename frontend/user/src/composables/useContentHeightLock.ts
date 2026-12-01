import { computed, nextTick, onBeforeUnmount, ref, type Ref } from 'vue'

/**
 * 异步内容区高度锁。
 *
 * 列表类页面在「旧内容 → 加载中 → 新内容/空状态」切换时，如果新内容更矮，
 * 浏览器会立刻把滚动位置夹到新的最大滚动值，用户看到的就是页面突然往上跳。
 *
 * 用法：
 *   const resultsRef = ref<HTMLElement | null>(null)
 *   const { hold, release, style } = useContentHeightLock(resultsRef)
 *
 *   loading 开始时 hold()：记录当前内容高度并作为 min-height 撑住；
 *   数据落定后 release()：等一帧再撤掉，避免撤掉的瞬间再次触发夹取。
 *   空状态需要先把视口滚到结果区标题，再延迟 release，保证落点可控。
 */
export function useContentHeightLock(target: Ref<HTMLElement | null>) {
  const lockedHeight = ref(0)
  let releaseTimer: ReturnType<typeof setTimeout> | null = null
  let frame = 0

  const clearPending = () => {
    if (releaseTimer) {
      clearTimeout(releaseTimer)
      releaseTimer = null
    }
    if (frame) {
      cancelAnimationFrame(frame)
      frame = 0
    }
  }

  const hold = () => {
    clearPending()
    const element = target.value
    if (!element) return
    const height = Math.ceil(element.getBoundingClientRect().height)
    if (height > 0) lockedHeight.value = height
  }

  const release = (delay = 0) => {
    clearPending()
    releaseTimer = setTimeout(async () => {
      releaseTimer = null
      await nextTick()
      frame = requestAnimationFrame(() => {
        frame = 0
        lockedHeight.value = 0
      })
    }, delay)
  }

  const style = computed(() =>
    lockedHeight.value > 0 ? { minHeight: `${lockedHeight.value}px` } : undefined,
  )

  onBeforeUnmount(clearPending)

  return { lockedHeight, hold, release, style }
}
