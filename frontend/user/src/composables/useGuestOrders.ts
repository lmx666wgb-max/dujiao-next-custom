import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { guestOrderAPI } from '../api'
import { orderStatusVariant, orderStatusLabel } from '../utils/status'
import { debounceAsync } from '../utils/debounce'
import { amountToCents } from '../utils/money'
import { formatCurrency } from '../utils/currency'
import { clearGuestOrderAuth, loadGuestOrderAuth, saveGuestOrderAuth } from '../utils/guestOrderAuth'
import { clearGuestQueryToken, loadGuestQueryToken, saveGuestQueryToken } from '../utils/guestQueryAuth'
import { useAppStore } from '../stores/app'

type GuestQueryState = 'loading' | 'disabled' | 'locked' | 'ready'

/**
 * 游客订单查询/列表逻辑（classic + vault 共用）。
 */
export function useGuestOrders() {
  const { t } = useI18n()
  const appStore = useAppStore()

  const savedAuth = ref<{ email: string; order_password: string }>({ email: '', order_password: '' })
  const email = ref('')
  const orderPassword = ref('')
  const orderNo = ref('')
  const loading = ref(false)
  const error = ref('')
  const orders = ref<any[]>([])
  const queryState = ref<GuestQueryState>('loading')
  const queryPassword = ref('')
  const unlocking = ref(false)
  const queryPasswordError = ref('')
  const pagination = ref({
    page: 1,
    page_size: 3,
    total: 0,
    total_page: 1,
  })

  const guestQueryConfig = computed(() => {
    const config = appStore.config?.guest_order_query as Record<string, any> | undefined
    return {
      enabled: config?.enabled !== false,
      password_required: config?.password_required === true,
      max_orders: Number(config?.max_orders || 3),
    }
  })

  const loadSavedAuth = () => {
    savedAuth.value = loadGuestOrderAuth()
    email.value = savedAuth.value.email
    orderPassword.value = savedAuth.value.order_password
  }

  const hasSavedAuth = computed(() => Boolean(savedAuth.value.email || savedAuth.value.order_password))

  const persistAuth = () => {
    const payload = {
      email: email.value,
      order_password: orderPassword.value,
    }
    saveGuestOrderAuth(payload)
    savedAuth.value = payload
  }

  const syncQueryState = () => {
    if (!guestQueryConfig.value.enabled) {
      queryState.value = 'disabled'
      return
    }
    if (guestQueryConfig.value.password_required && !loadGuestQueryToken()) {
      queryState.value = 'locked'
      return
    }
    queryState.value = 'ready'
  }

  const refreshQueryState = async () => {
    try {
      await appStore.loadConfig(true)
    } catch {
      // 配置读取失败时沿用当前缓存判断。
    }
    syncQueryState()
  }

  const clearSaved = () => {
    clearGuestOrderAuth()
    savedAuth.value = { email: '', order_password: '' }
    email.value = ''
    orderPassword.value = ''
    orderNo.value = ''
    orders.value = []
    pagination.value = {
      page: 1,
      page_size: 3,
      total: 0,
      total_page: 1,
    }
    error.value = ''
  }

  const handleSearch = async () => {
    error.value = ''
    if (queryState.value === 'disabled' || queryState.value === 'locked') return
    if (!email.value || !orderPassword.value) {
      error.value = t('guestOrders.errors.missing')
      return
    }
    persistAuth()
    await debouncedLoadOrders(1)
  }

  const unlockQuery = async () => {
    queryPasswordError.value = ''
    if (!queryPassword.value.trim()) {
      queryPasswordError.value = t('guestOrders.errors.queryPasswordRequired')
      return
    }
    unlocking.value = true
    try {
      const response = await guestOrderAPI.unlock(queryPassword.value.trim())
      const token = String(response.data?.data?.token || '')
      saveGuestQueryToken(token)
      queryPassword.value = ''
      syncQueryState()
      if (hasSavedAuth.value) {
        await loadOrders(1)
      }
    } catch (err: any) {
      if (err?.status === 403) {
        await refreshQueryState()
      }
      queryPasswordError.value = err?.message || t('guestOrders.errors.queryPasswordInvalid')
    } finally {
      unlocking.value = false
    }
  }

  const loadOrders = async (_page: number) => {
    if (queryState.value === 'disabled' || queryState.value === 'locked') return
    loading.value = true
    try {
      const response = await guestOrderAPI.list({
        email: email.value,
        order_password: orderPassword.value,
        order_no: orderNo.value || undefined,
        page: 1,
        page_size: 3,
      })
      orders.value = response.data.data || []
      pagination.value = {
        ...(response.data.pagination || pagination.value),
        page: 1,
        page_size: 3,
      }
      if (orderNo.value && orders.value.length === 0) {
        error.value = t('guestOrders.errors.notFound')
      }
    } catch (err: any) {
      if (err?.status === 403) {
        orders.value = []
        clearGuestQueryToken()
        await refreshQueryState()
        error.value = ''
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
    return t('guestOrders.empty')
  })

  const changePage = (page: number) => {
    if (page < 1 || page > pagination.value.total_page) return
    debouncedLoadOrders(page)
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
    return formatCurrency(amount, currency, appStore.locale)
  }

  const formatDiscountMoney = (amount?: string, currency?: string) => {
    return hasDiscountAmount(amount) ? `-${formatMoney(amount, currency)}` : formatMoney(amount, currency)
  }

  const hasDiscountAmount = (amount?: string) => {
    if (amount === null || amount === undefined || amount === '') return false
    const valueCents = amountToCents(amount)
    return valueCents !== null && valueCents > 0
  }

  const hasDiscount = (order: any) => {
    if (!order) return false
    return hasDiscountAmount(order.discount_amount) || hasDiscountAmount(order.promotion_discount_amount)
  }

  const formatDate = (raw?: string) => {
    if (!raw) return ''
    const date = new Date(raw)
    if (Number.isNaN(date.getTime())) return raw
    return date.toLocaleString()
  }

  onMounted(async () => {
    loadSavedAuth()
    try {
      await appStore.loadConfig()
    } catch {
      // 配置读取失败时保持旧行为，让查询请求自行返回错误。
    }
    syncQueryState()
    if (queryState.value === 'ready' && hasSavedAuth.value) {
      debouncedLoadOrders(1)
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
    pagination,
    hasSavedAuth,
    queryState,
    queryPassword,
    unlocking,
    queryPasswordError,
    guestQueryConfig,
    clearSaved,
    handleSearch,
    unlockQuery,
    emptyMessage,
    changePage,
    statusLabel,
    statusVariant,
    statusPillClass,
    formatMoney,
    formatDiscountMoney,
    hasDiscountAmount,
    hasDiscount,
    formatDate,
  }
}
