<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { formatMoney, getLocalizedText } from '@/utils/format'
import { formatSkuDisplayLabel } from '@/utils/sku'
import type { AdminDashboardInventoryAlert } from '@/api/types'

interface DashboardAlertItem {
  type: string
  level: string
  value: number
}

interface DashboardFunnel {
  orders_created: number
  payments_created: number
  payments_success: number
  orders_paid: number
  orders_completed: number
  payment_conversion_rate: string
  completion_rate: string
}

interface DashboardOverview {
  range: string
  from: string
  to: string
  timezone: string
  currency?: string
  kpi: {
    orders_total: number
    paid_orders: number
    completed_orders: number
    pending_payment_orders: number
    processing_orders: number
    gmv_paid: string
    total_cost: string
    payment_fee: string
    total_profit: string
    profit_margin: string
    payments_total: number
    payments_success: number
    payments_failed: number
    payment_success_rate: string
    new_users: number
    active_products: number
    out_of_stock_products: number
    low_stock_products: number
    out_of_stock_skus: number
    low_stock_skus: number
    auto_available_secrets: number
    manual_available_units: number
    total_user_balance: string
  }
  funnel: DashboardFunnel
  alerts: DashboardAlertItem[]
}

interface DashboardTrendPoint {
  date: string
  orders_total: number
  orders_paid: number
  payments_success: number
  payments_failed: number
  gmv_paid: string
  profit: string
}

interface DashboardTrends {
  range: string
  from: string
  to: string
  timezone: string
  points: DashboardTrendPoint[]
}

interface DashboardProductRanking {
  product_id: number
  sku_id?: number
  sku_code?: string
  sku_spec_values?: Record<string, unknown>
  title: string
  paid_orders: number
  quantity: number
  paid_amount: string
  total_cost: string
  profit: string
}

interface DashboardChannelRanking {
  channel_id: number
  channel_name: string
  provider_type: string
  channel_type: string
  success_count: number
  failed_count: number
  success_amount: string
  success_rate: string
}

interface DashboardRankings {
  range: string
  from: string
  to: string
  timezone: string
  top_products: DashboardProductRanking[]
  top_channels: DashboardChannelRanking[]
}

const { t, locale, availableLocales } = useI18n()

const rankingSkuLabel = (item: DashboardProductRanking) =>
  formatSkuDisplayLabel({ sku_code: item.sku_code, spec_values: item.sku_spec_values }, locale.value)

const loadingOverview = ref(false)
const loadingTrends = ref(false)
const loadingRankings = ref(false)
const loadingInventoryAlerts = ref(false)
const dashboardError = ref('')
const overview = ref<DashboardOverview | null>(null)
const trends = ref<DashboardTrends | null>(null)
const rankings = ref<DashboardRankings | null>(null)
const inventoryAlerts = ref<AdminDashboardInventoryAlert[]>([])
const inventoryAlertsDisplayLimit = ref(10)

const filters = reactive({
  range: '7d',
  from: '',
  to: '',
})

const rangeOptions = computed(() => [
  { value: 'today', label: t('admin.dashboard.range.today') },
  { value: '7d', label: t('admin.dashboard.range.last7Days') },
  { value: '30d', label: t('admin.dashboard.range.last30Days') },
  { value: 'custom', label: t('admin.dashboard.range.custom') },
])

const isCustomRange = computed(() => filters.range === 'custom')

const trendPoints = computed(() => trends.value?.points || [])

const maxOrderTrend = computed(() => {
  let maxValue = 1
  trendPoints.value.forEach((point) => {
    maxValue = Math.max(maxValue, point.orders_total, point.orders_paid)
  })
  return maxValue
})

const maxPaymentTrend = computed(() => {
  let maxValue = 1
  trendPoints.value.forEach((point) => {
    maxValue = Math.max(maxValue, point.payments_success, point.payments_failed)
  })
  return maxValue
})

const funnelSteps = computed(() => {
  const funnel = overview.value?.funnel
  if (!funnel) return []
  return [
    { key: 'ordersCreated', label: t('admin.dashboard.funnel.ordersCreated'), value: funnel.orders_created },
    { key: 'paymentsCreated', label: t('admin.dashboard.funnel.paymentsCreated'), value: funnel.payments_created },
    { key: 'paymentsSuccess', label: t('admin.dashboard.funnel.paymentsSuccess'), value: funnel.payments_success },
    { key: 'ordersPaid', label: t('admin.dashboard.funnel.ordersPaid'), value: funnel.orders_paid },
    { key: 'ordersCompleted', label: t('admin.dashboard.funnel.ordersCompleted'), value: funnel.orders_completed },
  ]
})

const maxFunnelValue = computed(() => {
  let maxValue = 1
  funnelSteps.value.forEach((item) => {
    maxValue = Math.max(maxValue, item.value)
  })
  return maxValue
})

const insightTab = ref<'products' | 'channels' | 'funnel'>('products')
const insightTabs = computed(() => [
  { value: 'products' as const, label: t('admin.dashboard.insightProducts') },
  { value: 'channels' as const, label: t('admin.dashboard.insightChannels') },
  { value: 'funnel' as const, label: t('admin.dashboard.insightFunnel') },
])

const activeRangeLabel = computed(() => {
  return rangeOptions.value.find((item) => item.value === filters.range)?.label || t('admin.dashboard.filters.range')
})

const todayLabel = computed(() => {
  return new Intl.DateTimeFormat(locale.value, {
    month: 'long',
    day: 'numeric',
    weekday: 'short',
  }).format(new Date())
})

const periodLabel = computed(() => {
  return `${shortDate(overview.value?.from)} – ${shortDate(overview.value?.to)}`
})

const healthItems = computed(() => {
  const kpi = overview.value?.kpi
  return [
    {
      label: t('admin.dashboard.kpi.pendingOrders'),
      value: kpi?.pending_payment_orders ?? '—',
      tone: (kpi?.pending_payment_orders ?? 0) > 0 ? 'warn' : 'ok',
    },
    {
      label: t('admin.dashboard.kpi.processingOrders'),
      value: kpi?.processing_orders ?? '—',
      tone: (kpi?.processing_orders ?? 0) > 0 ? 'info' : 'ok',
    },
    {
      label: t('admin.dashboard.kpi.newUsers'),
      value: kpi?.new_users ?? '—',
      tone: 'info',
    },
    {
      label: t('admin.dashboard.kpi.activeProducts'),
      value: kpi?.active_products ?? '—',
      tone: 'ok',
    },
    {
      label: t('admin.dashboard.kpi.outOfStockProducts'),
      value: kpi?.out_of_stock_products ?? '—',
      tone: (kpi?.out_of_stock_products ?? 0) > 0 ? 'bad' : 'ok',
    },
    {
      label: t('admin.dashboard.kpi.lowStockProducts'),
      value: kpi?.low_stock_products ?? '—',
      tone: (kpi?.low_stock_products ?? 0) > 0 ? 'warn' : 'ok',
    },
    {
      label: t('admin.dashboard.kpi.autoAvailableSecrets'),
      value: kpi?.auto_available_secrets ?? '—',
      tone: 'info',
    },
    {
      label: t('admin.dashboard.kpi.manualAvailableUnits'),
      value: kpi?.manual_available_units ?? '—',
      tone: 'info',
    },
    {
      label: t('admin.dashboard.kpi.totalUserBalance'),
      value: formatMoney(kpi?.total_user_balance, overview.value?.currency),
      tone: 'neutral',
    },
    {
      label: t('admin.dashboard.kpi.totalCost'),
      value: formatMoney(kpi?.total_cost, overview.value?.currency),
      tone: 'neutral',
    },
  ]
})

const orderProgress = computed(() => {
  const total = overview.value?.kpi.orders_total || 0
  const paid = overview.value?.kpi.paid_orders || 0
  if (!total) return 0
  return Math.min(100, Math.max(0, (paid / total) * 100))
})

const profitProgress = computed(() => {
  const margin = Number(overview.value?.kpi.profit_margin || 0)
  return Math.min(100, Math.max(0, Number.isFinite(margin) ? margin : 0))
})

const CHART_WIDTH = 620
const CHART_HEIGHT = 136
const CHART_PAD = 8

const buildLinePath = (values: number[], maxValue = 1) => {
  if (values.length === 0) return ''
  const safeMax = Math.max(1, maxValue)
  const innerWidth = CHART_WIDTH - CHART_PAD * 2
  const innerHeight = CHART_HEIGHT - CHART_PAD * 2
  const step = values.length > 1 ? innerWidth / (values.length - 1) : 0
  return values
    .map((value, index) => {
      const x = CHART_PAD + step * index
      const y = CHART_HEIGHT - CHART_PAD - (Math.max(0, value) / safeMax) * innerHeight
      return `${index === 0 ? 'M' : 'L'}${x.toFixed(1)},${y.toFixed(1)}`
    })
    .join(' ')
}

const buildAreaPath = (linePath: string) => {
  if (!linePath) return ''
  return `${linePath} L${CHART_WIDTH - CHART_PAD},${CHART_HEIGHT - CHART_PAD} L${CHART_PAD},${CHART_HEIGHT - CHART_PAD} Z`
}

const gmvSeries = computed(() => trendPoints.value.map((point) => Number(point.gmv_paid) || 0))
const maxGmvTrend = computed(() => Math.max(1, ...gmvSeries.value))
const heroLinePath = computed(() => buildLinePath(gmvSeries.value.slice(-14), maxGmvTrend.value))
const heroAreaPath = computed(() => buildAreaPath(heroLinePath.value))

const orderTotalLinePath = computed(() =>
  buildLinePath(trendPoints.value.map((point) => point.orders_total), maxOrderTrend.value),
)
const orderPaidLinePath = computed(() =>
  buildLinePath(trendPoints.value.map((point) => point.orders_paid), maxOrderTrend.value),
)
const paymentSuccessLinePath = computed(() =>
  buildLinePath(trendPoints.value.map((point) => point.payments_success), maxPaymentTrend.value),
)
const paymentFailedLinePath = computed(() =>
  buildLinePath(trendPoints.value.map((point) => point.payments_failed), maxPaymentTrend.value),
)
const orderTotalAreaPath = computed(() => buildAreaPath(orderTotalLinePath.value))
const paymentSuccessAreaPath = computed(() => buildAreaPath(paymentSuccessLinePath.value))

const trendTotals = computed(() => {
  return trendPoints.value.reduce(
    (acc, point) => {
      acc.orders += point.orders_total
      acc.paid += point.orders_paid
      acc.success += point.payments_success
      acc.failed += point.payments_failed
      return acc
    },
    { orders: 0, paid: 0, success: 0, failed: 0 },
  )
})

const toneClass = (tone: string) => {
  if (tone === 'ok') return 'ok'
  if (tone === 'warn') return 'warn'
  if (tone === 'bad') return 'bad'
  if (tone === 'info') return 'info'
  return ''
}

const funnelWidth = (value: number) => `${Math.max(4, Math.round((value / maxFunnelValue.value) * 100))}%`

const shortDate = (value?: string) => {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleDateString(undefined, { month: '2-digit', day: '2-digit' })
}

const makeRangeDate = (raw: string, endOfDay: boolean) => {
  if (!raw) return undefined
  const suffix = endOfDay ? 'T23:59:59' : 'T00:00:00'
  const date = new Date(`${raw}${suffix}`)
  if (Number.isNaN(date.getTime())) return undefined
  return date.toISOString()
}

const buildQuery = (forceRefresh = false) => {
  const params: Record<string, any> = {
    range: filters.range,
    tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
  }

  if (isCustomRange.value) {
    const from = makeRangeDate(filters.from, false)
    const to = makeRangeDate(filters.to, true)
    if (!from || !to) {
      return null
    }
    params.from = from
    params.to = to
  }

  if (forceRefresh) {
    params.force_refresh = true
  }

  return params
}

const loadOverview = async (forceRefresh = false) => {
  loadingOverview.value = true
  try {
    const params = buildQuery(forceRefresh)
    if (!params) {
      dashboardError.value = t('admin.dashboard.errors.customRangeRequired')
      overview.value = null
      return
    }
    const response = await adminAPI.getDashboardOverview(params)
    overview.value = response.data.data as unknown as DashboardOverview
  } finally {
    loadingOverview.value = false
  }
}

const loadTrends = async (forceRefresh = false) => {
  loadingTrends.value = true
  try {
    const params = buildQuery(forceRefresh)
    if (!params) {
      trends.value = null
      return
    }
    const response = await adminAPI.getDashboardTrends(params)
    trends.value = response.data.data as unknown as DashboardTrends
  } finally {
    loadingTrends.value = false
  }
}

const loadRankings = async (forceRefresh = false) => {
  loadingRankings.value = true
  try {
    const params = buildQuery(forceRefresh)
    if (!params) {
      rankings.value = null
      return
    }
    const response = await adminAPI.getDashboardRankings(params)
    rankings.value = response.data.data as unknown as DashboardRankings
  } finally {
    loadingRankings.value = false
  }
}

const loadInventoryAlerts = async () => {
  loadingInventoryAlerts.value = true
  try {
    const response = await adminAPI.getDashboardInventoryAlerts()
    inventoryAlerts.value = (response.data.data as unknown as AdminDashboardInventoryAlert[]) || []
  } catch {
    inventoryAlerts.value = []
  } finally {
    loadingInventoryAlerts.value = false
  }
}

const loadDashboard = async (forceRefresh = false) => {
  dashboardError.value = ''
  try {
    await Promise.all([loadOverview(forceRefresh), loadTrends(forceRefresh), loadRankings(forceRefresh), loadInventoryAlerts()])
  } catch (error: any) {
    dashboardError.value = error?.message || t('admin.dashboard.errors.fetchFailed')
  }
}

const handleRangeChange = (value: unknown) => {
  const nextValue = String(value || '').trim() || '7d'
  filters.range = nextValue
  if (nextValue !== 'custom') {
    filters.from = ''
    filters.to = ''
    loadDashboard()
    return
  }

  const today = new Date()
  const start = new Date(today)
  start.setDate(start.getDate() - 6)
  filters.from = start.toISOString().slice(0, 10)
  filters.to = today.toISOString().slice(0, 10)
  loadDashboard()
}

const handleCustomRangeChange = () => {
  if (!isCustomRange.value) return
  loadDashboard()
}

const refreshDashboard = () => {
  loadDashboard(true)
}

const alertClass = (level: string) => {
  if (level === 'error') return 'paper-alert bad'
  if (level === 'warning') return 'paper-alert warn'
  return 'paper-alert'
}

const alertLabel = (type: string) => {
  const key = `admin.dashboard.alertTypes.${type}`
  const translated = t(key)
  return translated === key ? type : translated
}

const inventoryAlertLabel = (item: AdminDashboardInventoryAlert) => {
  return item.alert_type === 'out_of_stock_products'
    ? t('admin.dashboard.inventoryAlerts.outOfStock')
    : t('admin.dashboard.inventoryAlerts.lowStock')
}

const inventoryAlertBadgeClass = (item: AdminDashboardInventoryAlert) => {
  return item.alert_type === 'out_of_stock_products'
    ? 'paper-badge bad'
    : 'paper-badge warn'
}

const skuSpecLabel = (item: AdminDashboardInventoryAlert) => {
  const specs = item.sku_spec_values
  if (!specs) return ''
  if (availableLocales.some((language) => language in specs)) {
    return specs[locale.value]?.trim() ?? ''
  }
  return Object.values(specs).join(' / ')
}

const displayedInventoryAlerts = computed(() => {
  return inventoryAlerts.value.slice(0, inventoryAlertsDisplayLimit.value)
})

const hasMoreInventoryAlerts = computed(() => {
  return inventoryAlerts.value.length > inventoryAlertsDisplayLimit.value
})

const loadMoreInventoryAlerts = () => {
  inventoryAlertsDisplayLimit.value += 10
}

const quickActions = computed(() => [
  { label: t('admin.nav.orders'), path: '/orders' },
  { label: t('admin.nav.payments'), path: '/payments' },
  { label: t('admin.nav.products'), path: '/products' },
  { label: t('admin.nav.cardSecrets'), path: '/card-secrets' },
  { label: t('admin.nav.users'), path: '/users' },
])

const channelLabel = (item: DashboardChannelRanking) => {
  if (item.channel_name) return item.channel_name
  return `${item.provider_type || '-'} / ${item.channel_type || '-'}`
}

onMounted(() => {
  loadDashboard()
})
</script>

<template>
  <div class="space-y-5 md:space-y-6">
    <div class="flex flex-col gap-4 xl:flex-row xl:items-end xl:justify-between">
      <div class="min-w-0">
        <div class="paper-overline">WORKSPACE / OVERVIEW</div>
        <div class="mt-1 flex flex-wrap items-end gap-x-3 gap-y-1">
          <h1 class="text-[26px] font-bold leading-tight tracking-[-0.03em] md:text-[29px]">{{ t('admin.dashboard.title') }}</h1>
          <span class="pb-1 text-xs text-muted-foreground">{{ todayLabel }}</span>
        </div>
        <p class="mt-1 text-xs text-muted-foreground md:text-sm">{{ t('admin.dashboard.subtitle') }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <span class="hidden items-center gap-1.5 rounded-full border border-border bg-card/70 px-2.5 py-1 text-[10px] text-muted-foreground md:inline-flex">
          <span class="state-dot ok"></span>
          {{ t('admin.dashboard.realtime') }}
        </span>
        <div class="w-[140px] sm:w-[150px]">
          <Select v-model="filters.range" @update:modelValue="handleRangeChange">
            <SelectTrigger class="h-9">
              <SelectValue :placeholder="t('admin.dashboard.filters.range')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="item in rangeOptions" :key="item.value" :value="item.value">
                {{ item.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
        <Input
          v-if="isCustomRange"
          v-model="filters.from"
          type="date"
          class="paper-input h-9 w-full sm:w-[150px]"
          :placeholder="t('admin.dashboard.filters.from')"
          @update:modelValue="handleCustomRangeChange"
        />
        <Input
          v-if="isCustomRange"
          v-model="filters.to"
          type="date"
          class="paper-input h-9 w-full sm:w-[150px]"
          :placeholder="t('admin.dashboard.filters.to')"
          @update:modelValue="handleCustomRangeChange"
        />
        <Button size="sm" variant="outline" class="h-9 w-auto" :disabled="loadingOverview || loadingTrends || loadingRankings" @click="refreshDashboard">
          {{ t('admin.dashboard.actions.refreshNow') }}
        </Button>
      </div>
    </div>

    <div v-if="dashboardError" class="paper-alert bad px-4 py-3 text-sm text-[var(--paper-bad)]">
      {{ dashboardError }}
    </div>

    <div class="grid grid-cols-2 gap-3 md:grid-cols-4 md:gap-4 [&>*]:min-w-0">
      <Card class="paper-hero col-span-2 min-w-0 overflow-hidden xl:col-span-2">
        <CardContent class="relative p-4 md:p-6">
          <div class="flex items-start justify-between gap-4">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <span class="paper-overline">{{ t('admin.dashboard.kpi.gmvPaid') }}</span>
                <span class="paper-badge">{{ activeRangeLabel }}</span>
              </div>
              <div class="mt-2 text-[32px] font-bold leading-none tracking-[-0.045em] md:text-[44px]">
                {{ formatMoney(overview?.kpi.gmv_paid, overview?.currency) }}
              </div>
              <div class="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1.5 text-[10px] text-muted-foreground">
                <span>
                  {{ t('admin.dashboard.kpi.paymentSuccessRate') }}
                  <b class="ml-0.5 font-mono font-semibold text-[var(--paper-accent)]">{{ overview?.kpi.payment_success_rate ?? '—' }}%</b>
                </span>
                <span>{{ t('admin.dashboard.kpi.paymentsSuccess') }}: <b class="font-mono font-semibold text-foreground">{{ overview?.kpi.payments_success ?? '—' }}</b></span>
                <span>{{ t('admin.dashboard.kpi.paymentsFailed') }}: <b class="font-mono font-semibold text-[var(--paper-bad)]">{{ overview?.kpi.payments_failed ?? '—' }}</b></span>
              </div>
            </div>
            <div class="hidden shrink-0 flex-col items-end gap-1.5 sm:flex">
              <span class="inline-flex items-center gap-1.5 rounded-full border border-[var(--paper-line)] bg-card/70 px-2 py-1 text-[9px] font-medium text-muted-foreground">
                <span class="state-dot ok"></span>
                {{ t('admin.dashboard.realtime') }}
              </span>
              <span class="paper-mono text-[9px] text-muted-foreground">{{ periodLabel }}</span>
            </div>
          </div>

          <div v-if="heroLinePath" class="mt-3 h-10 w-full md:mt-4 md:h-14">
            <svg :viewBox="`0 0 ${CHART_WIDTH} ${CHART_HEIGHT}`" preserveAspectRatio="none" class="h-full w-full" aria-hidden="true">
              <defs>
                <linearGradient id="dashboardHeroArea" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stop-color="var(--paper-accent)" stop-opacity="0.20" />
                  <stop offset="100%" stop-color="var(--paper-accent)" stop-opacity="0" />
                </linearGradient>
              </defs>
              <path :d="heroAreaPath" fill="url(#dashboardHeroArea)" />
              <path :d="heroLinePath" class="paper-chart-line" stroke="var(--paper-accent)" />
            </svg>
          </div>

          <div class="mt-4 hidden grid-cols-3 divide-x divide-[var(--paper-line)] border-t border-[var(--paper-line)] pt-3 md:grid">
            <div class="pr-3">
              <div class="paper-overline">{{ t('admin.dashboard.kpi.paymentFee') }}</div>
              <div class="paper-mono mt-1 text-[11px] font-semibold">{{ formatMoney(overview?.kpi.payment_fee, overview?.currency) }}</div>
            </div>
            <div class="px-3">
              <div class="paper-overline">{{ t('admin.dashboard.kpi.totalCost') }}</div>
              <div class="paper-mono mt-1 text-[11px] font-semibold">{{ formatMoney(overview?.kpi.total_cost, overview?.currency) }}</div>
            </div>
            <div class="pl-3">
              <div class="paper-overline">{{ t('admin.dashboard.kpi.totalUserBalance') }}</div>
              <div class="paper-mono mt-1 text-[11px] font-semibold">{{ formatMoney(overview?.kpi.total_user_balance, overview?.currency) }}</div>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card class="paper-kpi paper-kpi-warm min-w-0">
        <CardContent class="flex h-full flex-col p-4 md:p-5">
          <div class="paper-overline">ORDERS / {{ activeRangeLabel }}</div>
          <div class="mt-2 text-[26px] font-bold leading-none tracking-[-0.04em] md:text-[31px]">{{ overview?.kpi.orders_total ?? '—' }}</div>
          <div class="mt-1 text-[10px] text-muted-foreground">{{ t('admin.dashboard.kpi.paidOrders') }}: {{ overview?.kpi.paid_orders ?? '—' }}</div>
          <div class="mt-auto pt-3 md:pt-6">
            <div class="flex items-center justify-between text-[10px]">
              <span class="text-muted-foreground">{{ t('admin.dashboard.kpi.paidOrders') }}</span>
              <span class="paper-mono font-semibold">{{ Math.round(orderProgress) }}%</span>
            </div>
            <div class="mt-2 h-1 overflow-hidden rounded-full bg-[var(--paper-line)]">
              <div class="h-full rounded-full bg-[var(--paper-accent)] transition-[width] duration-500" :style="{ width: `${orderProgress}%` }"></div>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card class="paper-kpi paper-kpi-cool min-w-0">
        <CardContent class="flex h-full flex-col p-4 md:p-5">
          <div class="paper-overline">PROFIT / {{ activeRangeLabel }}</div>
          <div class="mt-2 text-[26px] font-bold leading-none tracking-[-0.04em] md:text-[31px]">{{ formatMoney(overview?.kpi.total_profit, overview?.currency) }}</div>
          <div class="mt-1 text-[10px] text-muted-foreground">{{ t('admin.dashboard.kpi.profitMargin') }}: {{ overview?.kpi.profit_margin ?? '—' }}%</div>
          <div class="mt-auto pt-3 md:pt-6">
            <div class="flex items-center justify-between text-[10px]">
              <span class="text-muted-foreground">{{ t('admin.dashboard.kpi.profitMargin') }}</span>
              <span class="paper-mono font-semibold">{{ overview?.kpi.profit_margin ?? '—' }}%</span>
            </div>
            <div class="mt-2 h-1 overflow-hidden rounded-full bg-[var(--paper-line)]">
              <div class="h-full rounded-full bg-[var(--paper-accent-2)] transition-[width] duration-500" :style="{ width: `${profitProgress}%` }"></div>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>

    <div class="grid gap-4 xl:grid-cols-3 [&>*]:min-w-0">
      <Card class="min-w-0 xl:col-span-2">
        <CardHeader class="flex flex-row items-start justify-between gap-3 p-5 pb-2">
          <div class="min-w-0">
            <CardTitle class="text-sm">{{ t('admin.dashboard.trendTitle') }}</CardTitle>
            <p class="paper-mono mt-1 text-[9px] text-muted-foreground">{{ periodLabel }} · {{ activeRangeLabel }}</p>
          </div>
          <span class="paper-badge shrink-0">{{ t('admin.dashboard.realtime') }}</span>
        </CardHeader>
        <CardContent class="p-5 pt-2">
          <div v-if="loadingTrends" class="grid gap-3 lg:grid-cols-2">
            <div class="paper-skeleton h-44"></div>
            <div class="paper-skeleton h-44"></div>
          </div>
          <div v-else-if="trendPoints.length === 0" class="py-10 text-center text-xs text-muted-foreground">{{ t('admin.dashboard.emptyTrend') }}</div>
          <div v-else class="grid gap-3 lg:grid-cols-2">
            <div class="paper-chart-box">
              <div class="flex items-start justify-between gap-2">
                <div>
                  <div class="text-[11px] font-semibold">{{ t('admin.dashboard.trends.orderTitle') }}</div>
                  <div class="paper-mono mt-0.5 text-[8px] text-muted-foreground">{{ trendTotals.orders }} / {{ trendTotals.paid }}</div>
                </div>
                <div class="flex flex-col items-end gap-1 text-[9px] text-muted-foreground">
                  <span class="inline-flex items-center gap-1"><span class="h-1.5 w-1.5 rounded-full bg-[var(--paper-accent)]"></span>{{ t('admin.dashboard.trends.ordersTotal') }}</span>
                  <span class="inline-flex items-center gap-1"><span class="h-1.5 w-1.5 rounded-full bg-[var(--paper-accent-2)]"></span>{{ t('admin.dashboard.trends.ordersPaid') }}</span>
                </div>
              </div>
              <div class="mt-2 h-28 w-full">
                <svg :viewBox="`0 0 ${CHART_WIDTH} ${CHART_HEIGHT}`" preserveAspectRatio="none" class="h-full w-full" aria-hidden="true">
                  <defs>
                    <linearGradient id="dashboardOrderArea" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stop-color="var(--paper-accent)" stop-opacity="0.16" />
                      <stop offset="100%" stop-color="var(--paper-accent)" stop-opacity="0" />
                    </linearGradient>
                  </defs>
                  <path :d="orderTotalAreaPath" fill="url(#dashboardOrderArea)" />
                  <path :d="orderTotalLinePath" class="paper-chart-line" stroke="var(--paper-accent)" />
                  <path :d="orderPaidLinePath" class="paper-chart-line" stroke="var(--paper-accent-2)" stroke-dasharray="4 4" />
                </svg>
              </div>
              <div class="mt-1 flex justify-between gap-1 text-[8px] text-muted-foreground">
                <span v-for="(point, index) in trendPoints" :key="`order-date-${point.date}`" :class="{ 'opacity-0': trendPoints.length > 8 && index !== 0 && index !== trendPoints.length - 1 }">{{ shortDate(point.date) }}</span>
              </div>
            </div>

            <div class="paper-chart-box">
              <div class="flex items-start justify-between gap-2">
                <div>
                  <div class="text-[11px] font-semibold">{{ t('admin.dashboard.trends.paymentTitle') }}</div>
                  <div class="paper-mono mt-0.5 text-[8px] text-muted-foreground">{{ trendTotals.success }} / {{ trendTotals.failed }}</div>
                </div>
                <div class="flex flex-col items-end gap-1 text-[9px] text-muted-foreground">
                  <span class="inline-flex items-center gap-1"><span class="h-1.5 w-1.5 rounded-full bg-[var(--paper-accent)]"></span>{{ t('admin.dashboard.trends.paymentsSuccess') }}</span>
                  <span class="inline-flex items-center gap-1"><span class="h-1.5 w-1.5 rounded-full bg-[var(--paper-bad)]"></span>{{ t('admin.dashboard.trends.paymentsFailed') }}</span>
                </div>
              </div>
              <div class="mt-2 h-28 w-full">
                <svg :viewBox="`0 0 ${CHART_WIDTH} ${CHART_HEIGHT}`" preserveAspectRatio="none" class="h-full w-full" aria-hidden="true">
                  <defs>
                    <linearGradient id="dashboardPaymentArea" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stop-color="var(--paper-accent)" stop-opacity="0.16" />
                      <stop offset="100%" stop-color="var(--paper-accent)" stop-opacity="0" />
                    </linearGradient>
                  </defs>
                  <path :d="paymentSuccessAreaPath" fill="url(#dashboardPaymentArea)" />
                  <path :d="paymentSuccessLinePath" class="paper-chart-line" stroke="var(--paper-accent)" />
                  <path :d="paymentFailedLinePath" class="paper-chart-line" stroke="var(--paper-bad)" stroke-dasharray="4 4" />
                </svg>
              </div>
              <div class="mt-1 flex justify-between gap-1 text-[8px] text-muted-foreground">
                <span v-for="(point, index) in trendPoints" :key="`payment-date-${point.date}`" :class="{ 'opacity-0': trendPoints.length > 8 && index !== 0 && index !== trendPoints.length - 1 }">{{ shortDate(point.date) }}</span>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card class="min-w-0">
        <CardHeader class="p-5 pb-2">
          <div class="flex items-center justify-between gap-2">
            <CardTitle class="text-sm">{{ t('admin.dashboard.healthTitle') }}</CardTitle>
            <span class="inline-flex items-center gap-1.5 text-[9px] text-muted-foreground"><span class="state-dot ok"></span>{{ t('admin.dashboard.realtime') }}</span>
          </div>
          <p class="mt-1 text-[10px] text-muted-foreground">{{ t('admin.dashboard.healthSubtitle') }}</p>
        </CardHeader>
        <CardContent class="p-5 pt-2">
          <div class="paper-health-grid">
            <div
              v-for="(item, index) in healthItems"
              :key="item.label"
              class="paper-health-item"
              :class="{ 'mobile-extra': index >= 8 }"
            >
              <span class="paper-health-label">
                <span class="state-dot" :class="toneClass(item.tone)"></span>
                <span class="truncate">{{ item.label }}</span>
              </span>
              <span class="paper-health-value">{{ item.value }}</span>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>

    <div class="grid gap-4 xl:grid-cols-3 [&>*]:min-w-0">
      <Card class="min-w-0 xl:col-span-2">
        <CardHeader class="flex flex-col gap-3 p-5 pb-2 sm:flex-row sm:items-center sm:justify-between">
          <div class="min-w-0">
            <CardTitle class="text-sm">{{ t('admin.dashboard.insightTitle') }}</CardTitle>
            <p class="paper-mono mt-1 text-[9px] text-muted-foreground">{{ periodLabel }}</p>
          </div>
          <div class="paper-insight-tabs">
            <button
              v-for="tab in insightTabs"
              :key="tab.value"
              type="button"
              class="paper-insight-tab"
              :class="{ on: insightTab === tab.value }"
              @click="insightTab = tab.value"
            >
              {{ tab.label }}
            </button>
          </div>
        </CardHeader>
        <CardContent class="p-5 pt-3">
          <div v-if="insightTab === 'products'">
            <div v-if="loadingRankings" class="paper-skeleton h-44"></div>
            <div v-else-if="!rankings || rankings.top_products.length === 0" class="py-10 text-center text-xs text-muted-foreground">{{ t('admin.dashboard.rankings.empty') }}</div>
            <div v-else class="space-y-2">
              <div v-for="(item, index) in rankings.top_products" :key="`${item.product_id}-${item.sku_id || 0}`" class="flex items-start gap-3 rounded-xl border border-[var(--paper-line)] bg-[var(--paper-panel-2)]/40 px-3 py-2.5">
                <span class="paper-mono mt-0.5 w-5 shrink-0 text-[9px] text-muted-foreground">{{ String(index + 1).padStart(2, '0') }}</span>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-xs font-semibold">{{ item.title }}</div>
                  <div v-if="rankingSkuLabel(item)" class="mt-0.5 truncate text-[9px] text-muted-foreground">{{ t('admin.dashboard.rankings.skuLabel') }} · {{ rankingSkuLabel(item) }}</div>
                  <div class="mt-1 flex flex-wrap gap-x-3 gap-y-0.5 text-[9px] text-muted-foreground">
                    <span>{{ t('admin.dashboard.rankings.paidOrders') }} {{ item.paid_orders }}</span>
                    <span>{{ t('admin.dashboard.rankings.quantity') }} {{ item.quantity }}</span>
                  </div>
                </div>
                <div class="shrink-0 text-right">
                  <div class="paper-mono text-xs font-semibold">{{ formatMoney(item.paid_amount, overview?.currency) }}</div>
                  <div class="mt-0.5 text-[9px] text-muted-foreground">{{ t('admin.dashboard.rankings.profit') }} {{ formatMoney(item.profit, overview?.currency) }}</div>
                </div>
              </div>
            </div>
          </div>

          <div v-else-if="insightTab === 'channels'">
            <div v-if="loadingRankings" class="paper-skeleton h-44"></div>
            <div v-else-if="!rankings || rankings.top_channels.length === 0" class="py-10 text-center text-xs text-muted-foreground">{{ t('admin.dashboard.rankings.empty') }}</div>
            <div v-else class="space-y-2">
              <div v-for="(item, index) in rankings.top_channels" :key="`${item.channel_id}-${item.channel_type}`" class="flex items-start gap-3 rounded-xl border border-[var(--paper-line)] bg-[var(--paper-panel-2)]/40 px-3 py-2.5">
                <span class="paper-mono mt-0.5 w-5 shrink-0 text-[9px] text-muted-foreground">{{ String(index + 1).padStart(2, '0') }}</span>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-xs font-semibold">{{ channelLabel(item) }}</div>
                  <div class="mt-1 flex flex-wrap gap-x-3 gap-y-0.5 text-[9px] text-muted-foreground">
                    <span>{{ t('admin.dashboard.rankings.successCount') }} {{ item.success_count }}</span>
                    <span>{{ t('admin.dashboard.rankings.failedCount') }} {{ item.failed_count }}</span>
                  </div>
                </div>
                <div class="shrink-0 text-right">
                  <div class="paper-mono text-xs font-semibold">{{ formatMoney(item.success_amount, overview?.currency) }}</div>
                  <div class="mt-0.5 text-[9px] text-[var(--paper-ok)]">{{ item.success_rate }}%</div>
                </div>
              </div>
            </div>
          </div>

          <div v-else>
            <div v-if="!overview" class="paper-skeleton h-44"></div>
            <div v-else class="space-y-3">
              <div v-for="item in funnelSteps" :key="item.key" class="space-y-1">
                <div class="flex items-center justify-between text-[10px] text-muted-foreground">
                  <span>{{ item.label }}</span>
                  <span class="paper-mono font-semibold text-foreground">{{ item.value }}</span>
                </div>
                <div class="h-1.5 overflow-hidden rounded-full bg-[var(--paper-line)]">
                  <div class="h-full rounded-full bg-[var(--paper-accent)]/75 transition-[width] duration-500" :style="{ width: funnelWidth(item.value) }"></div>
                </div>
              </div>
              <div class="grid grid-cols-2 gap-2 border-t border-[var(--paper-line)] pt-3 text-[10px]">
                <div class="rounded-lg border border-[var(--paper-line)] bg-[var(--paper-panel-2)]/50 px-3 py-2">
                  <div class="text-muted-foreground">{{ t('admin.dashboard.funnel.paymentConversionRate') }}</div>
                  <div class="paper-mono mt-1 text-sm font-semibold">{{ overview.funnel.payment_conversion_rate }}%</div>
                </div>
                <div class="rounded-lg border border-[var(--paper-line)] bg-[var(--paper-panel-2)]/50 px-3 py-2">
                  <div class="text-muted-foreground">{{ t('admin.dashboard.funnel.completionRate') }}</div>
                  <div class="paper-mono mt-1 text-sm font-semibold">{{ overview.funnel.completion_rate }}%</div>
                </div>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card class="min-w-0">
        <CardHeader class="p-5 pb-2">
          <div class="flex items-center justify-between gap-2">
            <CardTitle class="text-sm">{{ t('admin.dashboard.alerts.title') }}</CardTitle>
            <span class="paper-badge" v-if="overview?.alerts?.length || inventoryAlerts.length">{{ (overview?.alerts?.length || 0) + inventoryAlerts.length }}</span>
          </div>
          <p class="mt-1 text-[10px] text-muted-foreground">{{ t('admin.dashboard.healthSubtitle') }}</p>
        </CardHeader>
        <CardContent class="max-h-[460px] space-y-2 overflow-y-auto p-5 pt-2">
          <div v-if="overview && overview.alerts.filter(a => a.type !== 'out_of_stock_products' && a.type !== 'low_stock_products').length > 0" class="space-y-2">
            <div
              v-for="alert in overview.alerts.filter(a => a.type !== 'out_of_stock_products' && a.type !== 'low_stock_products')"
              :key="`${alert.type}-${alert.value}`"
              class="px-3 py-2 text-xs"
              :class="alertClass(alert.level)"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="font-medium">{{ alertLabel(alert.type) }}</span>
                <span class="paper-mono text-[10px]">{{ alert.value }}</span>
              </div>
            </div>
          </div>

          <div v-if="loadingInventoryAlerts && inventoryAlerts.length === 0" class="paper-skeleton h-20"></div>
          <div v-else-if="inventoryAlerts.length > 0" class="space-y-2">
            <div class="paper-overline">{{ t('admin.dashboard.inventoryAlerts.title') }}</div>
            <div
              v-for="(item, idx) in displayedInventoryAlerts"
              :key="`inv-${item.product_id}-${item.sku_id || 0}-${idx}`"
              class="rounded-xl border border-[var(--paper-line)] px-3 py-2 text-xs"
            >
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0 flex-1">
                  <router-link :to="{ path: '/products', query: { product_id: item.product_id } }" class="block truncate font-medium text-[var(--paper-accent)] underline-offset-4 hover:underline">
                    {{ getLocalizedText(item.product_title) }}
                  </router-link>
                  <div v-if="skuSpecLabel(item)" class="mt-0.5 truncate text-[9px] text-muted-foreground">
                    {{ t('admin.dashboard.inventoryAlerts.skuSpec', { spec: skuSpecLabel(item) }) }}
                    <span v-if="item.sku_code" class="ml-1">({{ item.sku_code }})</span>
                  </div>
                </div>
                <div class="flex shrink-0 items-center gap-2">
                  <span class="paper-mono text-[10px] text-muted-foreground">{{ item.available_stock }}</span>
                  <span class="paper-badge" :class="inventoryAlertBadgeClass(item)">{{ inventoryAlertLabel(item) }}</span>
                </div>
              </div>
            </div>
            <Button
              v-if="hasMoreInventoryAlerts"
              variant="outline"
              size="sm"
              class="mt-1 w-full"
              @click="loadMoreInventoryAlerts"
            >
              {{ t('admin.dashboard.inventoryAlerts.loadMore', { count: inventoryAlerts.length - inventoryAlertsDisplayLimit }) }}
            </Button>
          </div>

          <div v-if="(!overview || overview.alerts.length === 0) && inventoryAlerts.length === 0 && !loadingInventoryAlerts" class="py-10 text-center text-xs text-muted-foreground">
            {{ t('admin.dashboard.alerts.empty') }}
          </div>
        </CardContent>
      </Card>
    </div>

    <Card class="min-w-0">
      <CardContent class="flex flex-col gap-3 p-4 md:flex-row md:items-center md:justify-between">
        <div class="flex items-center gap-2">
          <span class="paper-overline">{{ t('admin.dashboard.quickActions.title') }}</span>
          <span class="hidden h-px w-10 bg-[var(--paper-line-strong)] sm:block"></span>
        </div>
        <div class="grid grid-cols-2 gap-2 sm:grid-cols-3 md:flex md:flex-wrap md:justify-end">
          <Button
            v-for="action in quickActions"
            :key="action.path"
            variant="outline"
            size="sm"
            class="justify-start md:justify-center"
            as-child
          >
            <router-link :to="action.path">{{ action.label }}</router-link>
          </Button>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
