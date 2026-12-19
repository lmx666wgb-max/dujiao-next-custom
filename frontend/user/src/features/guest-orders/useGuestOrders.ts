import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { guestOrderAPI } from '@/api'
import { orderStatusVariant, orderStatusLabel } from '@/utils/status'
import { debounceAsync } from '@/utils/debounce'
import { formatCurrency } from '@/utils/currency'
import { getLocalizedText } from '@/utils/resellerSiteConfig'
import { clearGuestOrderAuth, loadGuestOrderAuth, saveGuestOrderAuth } from '@/utils/guestOrderAuth'
import { detectEmailTypo, normalizeEmail } from '@/utils/emailTypo'
import { useAppStore } from '@/stores/app'
import { useFeatureFlags } from '@/features/feature-flags/useFeatureFlags'
import { useEmailNotAllowedDialog } from '@/composables/useEmailNotAllowedDialog'
import {
  getAllowedEmailDomainsFromConfig,
  isEmailDomainNotAllowedError,
  isUnsupportedEmailDomain,
} from '@/utils/emailPolicy'

export interface GuestLookupItem {
  title?: Record<string, string>
  quantity?: number
}

export interface GuestLookupOrder {
  order_no: string
  status: string
  currency: string
  total_amount: string
  created_at: string
  items?: GuestLookupItem[]
  detail_access: 'guest' | 'login'
  can_pay?: boolean
}

/**
 * Prism 本地游客订单查询/列表逻辑。
 *
 * 作者共享层仍保留 `composables/useGuestOrders` 给 classic / vault 使用；
 * Prism 只改这里，避免两边字段和展示规则互相牵连。
 */
export function useGuestOrders() {
  const { t } = useI18n()
  const appStore = useAppStore()
  const featureFlags = useFeatureFlags()
  const { openEmailNotAllowed } = useEmailNotAllowedDialog()
  const summaryEnabled = computed(() => featureFlags.enabled('guest_order_summary'))

  const savedAuth = ref<{ email: string; order_password: string }>({ email: '', order_password: '' })
  const email = ref('')
  const orderPassword = ref('')
  const orderNo = ref('')
  const searchedEmail = ref('')
  const dismissedSavedEmail = ref('')
  const guestPasswordRequired = computed(() => Boolean(appStore.config?.guest_order_password_required))
  const loading = ref(false)
  const error = ref('')
  const orders = ref<GuestLookupOrder[]>([])

  const loadSavedAuth = () => {
    savedAuth.value = loadGuestOrderAuth()
    email.value = savedAuth.value.email
    orderPassword.value = savedAuth.value.order_password
  }

  const hasSavedAuth = computed(() => Boolean(savedAuth.value.email && (!guestPasswordRequired.value || savedAuth.value.order_password)))
  const savedEmailTypo = computed(() => detectEmailTypo(savedAuth.value.email))
  const savedTypoVisible = computed(
    () => hasSavedAuth.value
      && Boolean(savedEmailTypo.value)
      && normalizeEmail(email.value) === normalizeEmail(savedAuth.value.email)
      && dismissedSavedEmail.value !== savedEmailTypo.value?.email,
  )
  const searchedEmailTypo = computed(() => detectEmailTypo(searchedEmail.value))
  const dismissSavedTypo = () => {
    if (savedEmailTypo.value) dismissedSavedEmail.value = savedEmailTypo.value.email
  }
  const ignoreSavedEmailTypo = (normalizedEmail: string) => {
    dismissedSavedEmail.value = normalizedEmail
  }

  const persistAuth = () => {
    const payload = {
      email: email.value,
      order_password: orderPassword.value,
    }
    saveGuestOrderAuth(payload)
    savedAuth.value = payload
  }

  const clearSaved = () => {
    clearGuestOrderAuth()
    savedAuth.value = { email: '', order_password: '' }
    email.value = ''
    orderPassword.value = ''
    orderNo.value = ''
    searchedEmail.value = ''
    dismissedSavedEmail.value = ''
    orders.value = []
    error.value = ''
  }

  const handleSearch = async () => {
    error.value = ''
    if (!email.value.trim() || (guestPasswordRequired.value && !orderPassword.value.trim())) {
      error.value = guestPasswordRequired.value ? t('guestOrders.errors.missing') : t('guestOrders.errors.missingEmail')
      return
    }
    const currentEmail = email.value.trim()
    if (isUnsupportedEmailDomain(currentEmail, getAllowedEmailDomainsFromConfig(appStore.config))) {
      openEmailNotAllowed({ email: currentEmail })
      return
    }
    persistAuth()
    await debouncedLoadOrders()
  }

  const loadOrders = async () => {
    loading.value = true
    searchedEmail.value = email.value.trim()
    try {
      const response = await guestOrderAPI.list({
        email: email.value,
        order_password: orderPassword.value,
        order_no: orderNo.value || undefined,
        page: 1,
        page_size: 3,
      })
      orders.value = response.data.data || []
      if (orderNo.value && orders.value.length === 0) {
        error.value = t('guestOrders.errors.notFound')
      }
    } catch (err: any) {
      orders.value = []
      if (isEmailDomainNotAllowedError(err)) {
        error.value = ''
        openEmailNotAllowed({ email: email.value.trim() })
      } else {
        error.value = err.message || t('guestOrders.errors.searchFailed')
      }
    } finally {
      loading.value = false
    }
  }

  const debouncedLoadOrders = debounceAsync(loadOrders, 300)

  const emptyMessage = computed(() => {
    if (orderNo.value) {
      return t('guestOrders.emptyOrderNo')
    }
    if (searchedEmail.value) {
      return t('emailTypo.emptyTitle')
    }
    return t('guestOrders.empty')
  })

  const emptyDescription = computed(() => {
    if (orderNo.value) {
      return t('guestOrders.emptyOrderNo')
    }
    if (searchedEmail.value) {
      return t('emailTypo.emptyDescription')
    }
    return t('emptyState.ordersHint')
  })

  const applySavedEmailFix = async (suggestion?: string) => {
    const target = suggestion || savedEmailTypo.value?.suggestion
    if (!target) return
    email.value = target
    dismissedSavedEmail.value = savedEmailTypo.value?.email || ''
    await handleSearch()
  }

  const statusLabel = (status: string) => orderStatusLabel(t, status)
  const statusVariant = (status: string) => orderStatusVariant(status)

  // vault 模板：BadgeTone → vault pill 类名（classic 不使用）
  const statusPillClass = (status?: string) => {
    const map: Record<string, string> = {
      success: 'pill-done',
      warning: 'pill-low',
      danger: 'pill-sale',
      info: 'pill-stock',
      accent: 'pill-sale',
      neutral: 'pill-out',
    }
    return map[orderStatusVariant(status)] || 'pill-out'
  }

  const formatMoney = (amount?: string, currency?: string) => {
    if (amount === null || amount === undefined || amount === '') return '-'
    return formatCurrency(amount, currency, appStore.locale, featureFlags.enabled('currency_format'))
  }

  const orderItems = (order: GuestLookupOrder) => order.items || []
  const visibleOrderItems = (order: GuestLookupOrder) => summaryEnabled.value ? orderItems(order).slice(0, 3) : orderItems(order)
  const hiddenItemCount = (order: GuestLookupOrder) => summaryEnabled.value ? Math.max(0, orderItems(order).length - 3) : 0
  const itemTitle = (item: GuestLookupItem) => getLocalizedText(item.title, appStore.locale) || t('guestOrders.itemFallback')

  const requiresLogin = (order: GuestLookupOrder) => order.detail_access === 'login'
  const canGuestPay = (order: GuestLookupOrder) => order.can_pay === true
  const loginLink = (order: GuestLookupOrder) => ({
    name: 'user-login',
    query: { redirect: `/orders/${order.order_no}` },
  })

  const formatDate = (raw?: string) => {
    if (!raw) return ''
    const date = new Date(raw)
    if (Number.isNaN(date.getTime())) return raw
    return date.toLocaleString(appStore.locale)
  }

  onMounted(() => {
    loadSavedAuth()
    if (hasSavedAuth.value) {
      debouncedLoadOrders()
    }
  })

  onUnmounted(() => {
    debouncedLoadOrders.cancel()
  })

  return {
    savedAuth,
    email,
    orderPassword,
    orderNo,
    loading,
    error,
    orders,
    hasSavedAuth,
    savedEmailTypo,
    savedTypoVisible,
    searchedEmail,
    searchedEmailTypo,
    dismissSavedTypo,
    ignoreSavedEmailTypo,
    applySavedEmailFix,
    guestPasswordRequired,
    clearSaved,
    handleSearch,
    emptyMessage,
    emptyDescription,
    statusLabel,
    statusVariant,
    statusPillClass,
    formatMoney,
    orderItems,
    visibleOrderItems,
    hiddenItemCount,
    itemTitle,
    requiresLogin,
    canGuestPay,
    loginLink,
    formatDate,
  }
}
