/**
 * 路由滚动与页面过渡的时序协调。
 *
 * 背景：`scrollBehavior` 在导航确认时就会执行，而 `<Transition mode="out-in">`
 * 会让旧页面继续停留 200ms 才挂载新页面。两者叠加会出现「旧页面被滚到顶部」
 * 的闪烁。这里的约定是：滚动属于「已提交的新页面」，等新组件插入 DOM
 * （Transition 的 before-enter）后再让 scrollBehavior 应用位置。
 */

let resolveCommit: (() => void) | null = null
let timer: number | undefined

const COMMIT_TIMEOUT = 500

function clearPending() {
    if (timer !== undefined) {
        window.clearTimeout(timer)
        timer = undefined
    }
    resolveCommit = null
}

/** 等待新页面插入 DOM；被新的导航覆盖或超时则立即放行，避免滚动被卡死 */
export function waitPageCommit(): Promise<void> {
    if (typeof window === 'undefined') return Promise.resolve()
    // 上一次导航若还没提交（被中断/替换），先放行，避免旧 Promise 影响新导航
    resolveCommit?.()

    return new Promise<void>((resolve) => {
        const finish = () => {
            clearPending()
            resolve()
        }
        resolveCommit = finish
        timer = window.setTimeout(finish, COMMIT_TIMEOUT)
    })
}

/** 由页面 Transition 的 before-enter 调用：旧页面已移除、新页面已插入且尚未绘制 */
export function resolvePageCommit() {
    resolveCommit?.()
}
