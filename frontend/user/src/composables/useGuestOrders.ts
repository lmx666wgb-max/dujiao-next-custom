import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { guestOrderAPI } from '../api'
import { orderStatusVariant, orderStatusLabel } from '../utils/status'
import { debounceAsync } from '../utils/debounce'
import { amountToCents } from '../utils/money'
import { formatCurrency } from '../utils/currency'
import { clearGuestOrderAuth, loadGuestOrderAuth, saveGuestOrderAuth } from '../utils/guestOrderAuth'
import { useAppStore } from '../stores/app'

type GuestQueryState = 'loading' | 'disabled' | 'ready'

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
    queryState.value = guestQueryConfig.value.enabled ? 'ready' : 'disabled'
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
    if (queryState.value !== 'ready') return
    if (!email.value || !orderPassword.value) {
      error.value = t('guestOrders.errors.missing')
      return
    }
    persistAuth()
    await debouncedLoadOrders(1)
  }

  const loadOrders = async (_page: number) => {
    if (queryState.value !== 'ready') return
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
    clearSaved,
    handleSearch,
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
