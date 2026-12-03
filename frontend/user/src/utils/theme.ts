import { ref, watch } from 'vue'
import { useAppStore } from '../stores/app'
import { isFeatureFlagEnabled } from '../features/feature-flags/useFeatureFlags'

const THEME_KEY = 'dujiao_theme'

type Theme = 'light' | 'dark'

interface ViewTransitionLike {
    finished: Promise<void>
}

type DocumentWithViewTransition = Document & {
    startViewTransition?: (callback: () => void) => ViewTransitionLike
}

const getSystemTheme = (): Theme => {
    if (typeof window === 'undefined') return 'light'
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

const getSavedTheme = (): Theme | null => {
    if (typeof window === 'undefined') return null
    try {
        const saved = localStorage.getItem(THEME_KEY)
        return saved === 'light' || saved === 'dark' ? saved : null
    } catch {
        return null
    }
}

const savedTheme = getSavedTheme()
const theme = ref<Theme>(savedTheme ?? getSystemTheme())
let hasExplicitPreference = Boolean(savedTheme)

const updateThemeColor = (newTheme: Theme) => {
    if (typeof document === 'undefined') return
    const meta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')
    if (!meta) return
    const probe = document.body ?? document.documentElement
    const pageColor = getComputedStyle(probe).getPropertyValue('--ui-bg-page').trim()
    meta.setAttribute('content', pageColor || (newTheme === 'dark' ? '#000000' : '#f5f5f7'))
}

const applyTheme = (newTheme: Theme) => {
    if (typeof document === 'undefined') return
    const root = document.documentElement
    root.classList.toggle('dark', newTheme === 'dark')
    root.style.colorScheme = newTheme
    updateThemeColor(newTheme)
}

// 同步应用：View Transition 的 update 回调里必须立刻完成 class 切换
watch(theme, applyTheme, { immediate: true, flush: 'sync' })

if (typeof window !== 'undefined') {
    const media = window.matchMedia('(prefers-color-scheme: dark)')
    const handleSystemThemeChange = (event: MediaQueryListEvent) => {
        // 用户没有主动选过主题时，继续跟随系统
        if (!hasExplicitPreference) theme.value = event.matches ? 'dark' : 'light'
    }
    if (typeof media.addEventListener === 'function') {
        media.addEventListener('change', handleSystemThemeChange)
    }
}

interface ThemeOrigin {
    x: number
    y: number
    radius: number
}

const getThemeOrigin = (event?: Event): ThemeOrigin => {
    const target =
        event?.currentTarget instanceof HTMLElement
            ? event.currentTarget
            : document.querySelector<HTMLElement>('[data-theme-toggle]')
    const rect = target?.getBoundingClientRect()
    const x = rect ? rect.left + rect.width / 2 : window.innerWidth - 40
    const y = rect ? rect.top + rect.height / 2 : 40
    const radius =
        Math.hypot(
            Math.max(x, window.innerWidth - x),
            Math.max(y, window.innerHeight - y),
        ) + 24
    return { x, y, radius }
}

const setThemeOrigin = ({ x, y, radius }: ThemeOrigin) => {
    const root = document.documentElement
    root.style.setProperty('--theme-switch-x', `${x}px`)
    root.style.setProperty('--theme-switch-y', `${y}px`)
    root.style.setProperty('--theme-switch-radius', `${radius}px`)
}

const clearThemeOrigin = () => {
    const root = document.documentElement
    root.style.removeProperty('--theme-switch-x')
    root.style.removeProperty('--theme-switch-y')
    root.style.removeProperty('--theme-switch-radius')
}

const fadeThemeChange = (newTheme: Theme) => {
    if (typeof window === 'undefined' || typeof document === 'undefined') {
        theme.value = newTheme
        return
    }

    const root = document.documentElement
    root.classList.add('theme-switching')
    theme.value = newTheme

    const cleanup = () => root.classList.remove('theme-switching')

    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        cleanup()
        return
    }

    const app = document.getElementById('app')
    if (app && typeof app.animate === 'function') {
        app.animate(
            [
                { opacity: 0.82 },
                { opacity: 1 },
            ],
            { duration: 180, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' },
        ).finished
            .catch(() => undefined)
            .finally(cleanup)
        // 动画事件在少数环境里可能不触发，兜底释放过渡保护
        window.setTimeout(cleanup, 260)
        return
    }

    window.setTimeout(cleanup, 80)
}

let isSwitchingTheme = false

const toggleTheme = (event?: Event) => {
    if (isSwitchingTheme) return

    const nextTheme: Theme = theme.value === 'dark' ? 'light' : 'dark'
    hasExplicitPreference = true
    try {
        localStorage.setItem(THEME_KEY, nextTheme)
    } catch {
        /* 隐私模式下写入失败时只保留当前会话 */
    }

    // 开关只约束 Prism 外壳，classic 仍保留作者原主题动画。
    const prismActive = typeof document !== 'undefined' && document.body.classList.contains('prism-tokens')
    if (prismActive && !isFeatureFlagEnabled(useAppStore().config, 'prism_theme_transition')) {
        theme.value = nextTheme
        return
    }

    const reduceMotion =
        typeof window !== 'undefined' &&
        window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const doc = document as DocumentWithViewTransition
    const startViewTransition = doc.startViewTransition

    if (!reduceMotion && typeof startViewTransition === 'function') {
        isSwitchingTheme = true
        const root = document.documentElement
        root.classList.add('theme-switching')
        try {
            setThemeOrigin(getThemeOrigin(event))
            const transition = startViewTransition.call(doc, () => {
                // 同步 watcher 会在这里立刻切 class，View Transition 才能抓到新主题快照
                theme.value = nextTheme
            })
            transition.finished
                .catch(() => undefined)
                .finally(() => {
                    root.classList.remove('theme-switching')
                    isSwitchingTheme = false
                    clearThemeOrigin()
                })
            return
        } catch {
            root.classList.remove('theme-switching')
            isSwitchingTheme = false
            clearThemeOrigin()
        }
    }

    fadeThemeChange(nextTheme)
}

export const useTheme = () => {
    return {
        theme,
        toggleTheme,
    }
}
