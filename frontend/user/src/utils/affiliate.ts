import type { RouteLocationNormalizedLoaded, RouteLocationNormalized } from 'vue-router'
import { affiliateAPI } from '../api'
import { useAppStore } from '../stores/app'

const AFFILIATE_STORAGE_KEY = 'dj_affiliate_attribution'
const AFFILIATE_VISITOR_KEY = 'dj_affiliate_visitor_key'
const AFFILIATE_TTL_MS = 30 * 24 * 60 * 60 * 1000

type AffiliateAttribution = {
    code: string
    expires_at: number
}

const normalizeAffiliateCode = (raw: string) => {
    const value = String(raw || '').trim().toUpperCase()
    if (!/^[A-Z0-9]{4,32}$/.test(value)) {
        return ''
    }
    return value
}

const readAttribution = (): AffiliateAttribution | null => {
    if (typeof window === 'undefined') return null
    const raw = localStorage.getItem(AFFILIATE_STORAGE_KEY)
    if (!raw) return null
    try {
        const parsed = JSON.parse(raw) as Partial<AffiliateAttribution>
        const code = normalizeAffiliateCode(String(parsed.code || ''))
        const expiresAt = Number(parsed.expires_at || 0)
        const appStore = useAppStore()
        if (!code || !Number.isFinite(expiresAt) || expiresAt <= appStore.getServerTime()) {
            localStorage.removeItem(AFFILIATE_STORAGE_KEY)
            return null
        }
        return {
            code,
            expires_at: expiresAt,
        }
    } catch {
        localStorage.removeItem(AFFILIATE_STORAGE_KEY)
        return null
    }
}

const writeAttribution = (code: string) => {
    if (typeof window === 'undefined') return
    const payload: AffiliateAttribution = {
        code,
        expires_at: useAppStore().getServerTime() + AFFILIATE_TTL_MS,
    }
    localStorage.setItem(AFFILIATE_STORAGE_KEY, JSON.stringify(payload))
    // 同步一份短生命周期 Cookie，供 Google/Telegram 等需要服务端回调的注册入口读取。
    // 它不参与价格计算，只用于新用户首次建号时绑定推广关系。
    if (typeof document !== 'undefined') {
        document.cookie = `dj_affiliate_code=${encodeURIComponent(code)}; Path=/; Max-Age=${Math.floor(AFFILIATE_TTL_MS / 1000)}; SameSite=Lax`
    }
}

const ensureVisitorKey = () => {
    if (typeof window === 'undefined') return ''
    const existing = String(localStorage.getItem(AFFILIATE_VISITOR_KEY) || '').trim()
    if (existing) return existing
    const next = `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 12)}`
    localStorage.setItem(AFFILIATE_VISITOR_KEY, next)
    return next
}

const resolveQueryCode = (route: RouteLocationNormalizedLoaded | RouteLocationNormalized) => {
    const raw = Array.isArray(route.query.aff) ? route.query.aff[0] : route.query.aff
    if (!raw) return ''
    return normalizeAffiliateCode(String(raw))
}

export const getAffiliateCode = () => {
    const attribution = readAttribution()
    return attribution?.code || ''
}

export const getAffiliateVisitorKey = () => {
    if (typeof window === 'undefined') return ''
    const existing = String(localStorage.getItem(AFFILIATE_VISITOR_KEY) || '').trim()
    if (existing) return existing
    return ensureVisitorKey()
}

export const clearAffiliateCode = () => {
    if (typeof window === 'undefined') return
    localStorage.removeItem(AFFILIATE_STORAGE_KEY)
    if (typeof document !== 'undefined') {
        document.cookie = 'dj_affiliate_code=; Path=/; Max-Age=0; SameSite=Lax'
    }
}

export const captureAffiliateFromRoute = async (route: RouteLocationNormalizedLoaded | RouteLocationNormalized) => {
    const code = resolveQueryCode(route)
    if (!code) return

    try {
        const response = await affiliateAPI.trackClick({
            affiliate_code: code,
            visitor_key: ensureVisitorKey(),
            landing_path: route.fullPath || route.path || '/',
            referrer: typeof document !== 'undefined' ? document.referrer : '',
        })
        // 只有服务端确认推广码有效且推广账号可推广时才落本地归因。
        // 否则一个失效/伪造的 ?aff= 会把用户已有的 30 天有效归因覆盖掉。
        if (response?.data?.data?.valid === true) {
            writeAttribution(code)
        }
    } catch {
        // 网络失败时保留原有归因，不能用未经验证的推广码覆盖。
    }
}
