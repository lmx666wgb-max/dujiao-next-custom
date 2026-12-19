import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { arrivalReminderAPI } from './api'
import { useUserAuthStore } from '@/stores/userAuth'
import { toast } from '@/composables/useToast'
import { useAppStore } from '@/stores/app'
import {
    getAllowedEmailDomainsFromConfig,
    isEmailDomainNotAllowedError,
    isUnsupportedEmailDomain,
} from '@/utils/emailPolicy'

/** 全局共享的订阅状态：列表里同一商品可能同时出现在多个分组/卡片中 */
const subscribedProductIds = reactive(new Set<number>())
const pendingStatusIds = new Set<number>()
const pendingToggleIds = reactive(new Set<number>())
const emailBlocked = ref(false)
let statusFlushTimer: number | null = null

const normalizeId = (value: unknown) => {
    const id = Number(value)
    return Number.isFinite(id) && id > 0 ? id : 0
}

async function flushStatus() {
    statusFlushTimer = null
    const ids = Array.from(pendingStatusIds)
    pendingStatusIds.clear()
    if (!ids.length || !localStorage.getItem('user_token')) return

    try {
        const response = await arrivalReminderAPI.list(ids)
        const payload = response?.data?.data
        const subscribed = Array.isArray(payload)
            ? payload
            : Array.isArray(payload?.product_ids)
                ? payload.product_ids
                : []
        for (const raw of subscribed) {
            const id = normalizeId(raw)
            if (id) subscribedProductIds.add(id)
        }
    } catch {
        // 状态查询失败不影响商品展示；点击时会再次请求并提示错误
    }
}

export function useArrivalReminder() {
    const { t } = useI18n()
    const router = useRouter()
    const route = useRoute()
    const userAuthStore = useUserAuthStore()
    const appStore = useAppStore()

    const isSubscribed = (productId: unknown) => {
        const id = normalizeId(productId)
        return id > 0 && subscribedProductIds.has(id)
    }

    const isToggling = (productId: unknown) => {
        const id = normalizeId(productId)
        return id > 0 && pendingToggleIds.has(id)
    }

    /** 商品卡挂载时按批合并查询，避免每张卡各发一条请求 */
    const ensureStatus = (productId: unknown) => {
        const id = normalizeId(productId)
        if (!id || !userAuthStore.isAuthenticated || subscribedProductIds.has(id)) return
        pendingStatusIds.add(id)
        if (statusFlushTimer !== null) return
        statusFlushTimer = window.setTimeout(() => {
            void flushStatus()
        }, 0)
    }

    const goToLogin = () => {
        const redirect = route.fullPath || '/'
        router.push(`/auth/login?redirect=${encodeURIComponent(redirect)}`)
    }

    const toggle = async (product: any) => {
        const id = normalizeId(product?.id)
        if (!id) return

        if (!userAuthStore.isAuthenticated) {
            toast.info(t('arrivalReminder.loginRequired'))
            goToLogin()
            return
        }

        const currentEmail = String(userAuthStore.user?.email || '').trim()
        if (isUnsupportedEmailDomain(currentEmail, getAllowedEmailDomainsFromConfig(appStore.config))) {
            emailBlocked.value = true
            toast.error(t('arrivalReminder.emailDomainRequired'))
            return
        }

        if (pendingToggleIds.has(id)) return
        const nextSubscribed = !subscribedProductIds.has(id)
        pendingToggleIds.add(id)

        // 先落 UI 状态，保证点击立即有反馈；失败再回滚
        if (nextSubscribed) subscribedProductIds.add(id)
        else subscribedProductIds.delete(id)

        try {
            if (nextSubscribed) await arrivalReminderAPI.enable(id)
            else await arrivalReminderAPI.disable(id)

            emailBlocked.value = false
            toast.arrival(t(nextSubscribed ? 'arrivalReminder.enabled' : 'arrivalReminder.disabled'))
        } catch (err: any) {
            if (nextSubscribed) subscribedProductIds.delete(id)
            else subscribedProductIds.add(id)
            if (isEmailDomainNotAllowedError(err)) {
                emailBlocked.value = true
                toast.error(t('arrivalReminder.emailDomainRequired'))
            } else {
                toast.error(t('arrivalReminder.failed'))
            }
        } finally {
            pendingToggleIds.delete(id)
        }
    }

    return {
        isSubscribed,
        isToggling,
        ensureStatus,
        emailBlocked,
        toggle,
    }
}
