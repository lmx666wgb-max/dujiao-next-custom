<template>
  <div class="space-y-3 md:space-y-4">
    <PanelHeading :title="t('orders.title')" :description="t('orders.subtitle')" :icon="ShoppingBag">
      <template #actions>
        <span
          v-if="activeLoading && !activeLoaded"
          class="h-6 w-20 animate-pulse rounded-full bg-muted"
          aria-hidden="true"
        ></span>
        <Badge v-else-if="activePagination.total > 0" variant="neutral" size="sm" class="rounded-full">
          {{ t('orders.pageInfo', { page: activePagination.page, total: activePageTotal }) }}
        </Badge>
        <router-link to="/products" class="orders-continue-link">
          <span>{{ t('orders.continueShopping') }}</span>
          <ArrowRight class="h-3.5 w-3.5" aria-hidden="true" />
        </router-link>
      </template>
    </PanelHeading>

    <!-- Tab 切换：桌面端用内容宽度的紧凑分段控件，移动端保持全宽 -->
    <div class="flex gap-1 rounded-[10px] bg-secondary p-1 md:inline-flex md:w-auto">
      <button
        type="button"
        class="h-9 flex-1 rounded-[8px] px-5 text-[13px] font-semibold text-center transition-colors md:min-w-[152px] md:flex-none"
        :class="activeTab === 'product' ? 'bg-primary/10 text-primary shadow-xs' : 'text-muted-foreground hover:text-foreground'"
        :aria-pressed="activeTab === 'product'"
        @click="switchTab('product')"
      >
        {{ t('orders.tabs.product') }}
      </button>
      <button
        type="button"
        class="h-9 flex-1 rounded-[8px] px-5 text-[13px] font-semibold text-center transition-colors md:min-w-[152px] md:flex-none"
        :class="activeTab === 'recharge' ? 'bg-primary/10 text-primary shadow-xs' : 'text-muted-foreground hover:text-foreground'"
        :aria-pressed="activeTab === 'recharge'"
        @click="switchTab('recharge')"
      >
        {{ t('orders.tabs.recharge') }}
      </button>
    </div>

    <!-- 普通订单 Tab -->
    <template v-if="activeTab === 'product'">
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <StatCard :label="t('orders.stats.totalMatched')" :value="orderPagination.total" :icon="ShoppingBag" tone="info" mono />
        <StatCard :label="t('orders.stats.currentPage')" :value="orders.length" :icon="Layers" tone="neutral" mono />
        <StatCard :label="t('orders.stats.pendingPayment')" :value="pendingPaymentCount" :icon="Clock" tone="warning" mono />
        <StatCard :label="t('orders.stats.finished')" :value="finishedCount" :icon="CheckCircle2" tone="success" mono />
      </div>

      <div class="prism-card rounded-[16px] bg-card p-4 md:p-5">
        <div class="flex flex-col gap-3 lg:flex-row lg:items-end">
          <div class="w-full lg:max-w-sm">
            <Label class="mb-1 block text-xs font-semibold text-muted-foreground">{{ t('orders.filters.keyword') }}</Label>
            <Input
              v-model="orderFilters.orderNo"
              type="text"
              :placeholder="t('orders.filters.orderNoPlaceholder')"
              class="h-11"
              @input="handleOrderNoInput"
              @keyup.enter="applyOrderFilters"
            />
          </div>

          <div class="w-full lg:w-56">
            <Label class="mb-1 block text-xs font-semibold text-muted-foreground">{{ t('orders.filters.status') }}</Label>
            <Select v-model="orderStatusProxy">
              <SelectTrigger class="h-11 w-full"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="item in orderStatusOptions" :key="item.value || 'all'" :value="item.value || 'all'">
                  {{ item.label }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="flex w-full flex-wrap items-center gap-2 lg:w-auto">
            <Button type="button" class="h-11 font-bold" @click="applyOrderFilters">
              {{ t('orders.filters.search') }}
            </Button>
            <Button type="button" variant="outline" class="h-11 font-semibold" @click="resetOrderFilters">
              {{ t('orders.filters.reset') }}
            </Button>
            <Button type="button" variant="outline" class="h-11 font-semibold" @click="refreshOrdersCurrentPage">
              {{ t('orders.filters.refresh') }}
            </Button>
          </div>
        </div>

        <div v-if="hasOrderActiveFilters" class="mt-3 text-xs text-muted-foreground">
          {{ t('orders.filters.current', { orderNo: orderFilters.orderNo || t('orders.filters.any'), status: currentOrderStatusLabel }) }}
        </div>
      </div>

      <div v-if="orderLoading && !orderLoaded" class="space-y-3 md:space-y-4">
        <div v-for="i in 3" :key="i" class="theme-skeleton h-24 rounded-[16px]"></div>
      </div>

      <EmptyState
        v-else-if="orders.length === 0"
        fill="panel"
        icon="order"
        :description="hasOrderActiveFilters ? t('orders.emptyFiltered') : t('orders.empty')"
        :action-label="t('orders.emptyAction')"
        action-to="/products"
      />

      <div v-else class="space-y-3 md:space-y-4">
        <div
          v-for="order in orders"
          :key="order.order_no"
          class="prism-card prism-card-pad rounded-[16px] bg-card transition-colors hover:border-primary/30"
        >
          <div class="flex flex-col gap-3 md:flex-row md:items-center md:justify-between md:gap-4">
            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2 md:justify-start md:gap-3">
                <div class="min-w-0 break-all font-mono text-[11px] text-muted-foreground md:break-normal md:text-xs">
                  {{ t('orders.orderNo') }}：<span class="font-semibold text-foreground">{{ order.order_no }}</span>
                </div>
                <Badge :variant="statusVariant(order.status)" size="sm" class="shrink-0">
                  {{ statusLabel(order.status) }}
                </Badge>
              </div>

              <div v-if="orderItems(order).length" class="mt-2 space-y-1">
                <div
                  v-for="(item, index) in orderItems(order)"
                  :key="`${order.order_no}-${index}`"
                  class="flex items-start justify-between gap-3 text-xs md:text-sm"
                >
                  <span class="min-w-0 break-words text-foreground">{{ itemTitle(item) }}</span>
                  <span class="shrink-0 font-mono text-[11px] text-muted-foreground md:text-xs">× {{ item.quantity || 1 }}</span>
                </div>
              </div>

              <div class="mt-2.5">
                <div class="text-lg font-bold leading-none tracking-[-0.02em] tabular-nums text-foreground md:text-xl">
                  {{ formatMoney(order.total_amount, order.currency) }}
                </div>
                <div v-if="hasDiscount(order)" class="mt-2 flex flex-wrap gap-2 text-xs text-muted-foreground">
                  <Badge v-if="hasDiscountAmount(order.discount_amount)" variant="success" size="sm">
                    {{ t('orderDetail.couponDiscountLabel') }}：{{ formatDiscountMoney(order.discount_amount, order.currency) }}
                  </Badge>
                  <Badge v-if="hasDiscountAmount(order.promotion_discount_amount)" variant="danger" size="sm">
                    {{ t('orderDetail.promotionDiscountLabel') }}：{{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}
                  </Badge>
                </div>
                <div class="mt-1.5 text-[11px] text-muted-foreground md:text-xs">{{ formatDate(order.created_at) }}</div>
              </div>
            </div>

            <div class="flex w-full flex-wrap items-center gap-2 md:w-auto md:shrink-0 md:justify-end md:gap-2.5">
              <Button v-if="order.status === 'pending_payment'" as-child size="sm" class="h-10 flex-1 rounded-[10px] text-xs font-semibold md:flex-none">
                <router-link :to="`/pay?order_no=${order.order_no}`">{{ t('orders.payNow') }}</router-link>
              </Button>
              <Button v-if="canViewPickup(order.status)" as-child size="sm" class="h-10 flex-1 rounded-[10px] text-xs font-semibold md:flex-none">
                <router-link :to="`/orders/${order.order_no}/pickup`">{{ t('orderPickup.viewDelivered') }}</router-link>
              </Button>
              <Button as-child variant="outline" size="sm" class="h-10 shrink-0 rounded-[10px] text-xs font-semibold md:flex-none" :class="orderPickupActionClass(order)">
                <router-link :to="`/orders/${order.order_no}`">{{ t('orders.viewDetails') }}</router-link>
              </Button>
            </div>
          </div>
        </div>
      </div>

      <PaginationNav
        :current-page="orderPagination.page"
        :total-pages="orderPagination.total_page"
        :loading="orderLoading"
        :scroll-top="false"
        @change-page="changeOrderPage"
      />
    </template>

    <!-- 充值订单 Tab -->
    <template v-if="activeTab === 'recharge'">
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-3">
        <StatCard :label="t('orders.stats.totalMatched')" :value="rechargePagination.total" :icon="Wallet" tone="info" mono />
        <StatCard :label="t('orders.stats.currentPage')" :value="rechargeOrders.length" :icon="Layers" tone="neutral" mono />
        <StatCard :label="t('orders.stats.pendingPayment')" :value="rechargePendingCount" :icon="Clock" tone="warning" mono />
      </div>

      <div class="prism-card rounded-[16px] bg-card p-4 md:p-5">
        <div class="flex flex-col gap-3 lg:flex-row lg:items-end">
          <div class="w-full lg:max-w-sm">
            <Label class="mb-1 block text-xs font-semibold text-muted-foreground">{{ t('orders.rechargeFilters.keyword') }}</Label>
            <Input
              v-model="rechargeFilters.rechargeNo"
              type="text"
              :placeholder="t('orders.rechargeFilters.rechargeNoPlaceholder')"
              class="h-11"
              @input="handleRechargeNoInput"
              @keyup.enter="applyRechargeFilters"
            />
          </div>

          <div class="w-full lg:w-56">
            <Label class="mb-1 block text-xs font-semibold text-muted-foreground">{{ t('orders.filters.status') }}</Label>
            <Select v-model="rechargeStatusProxy">
              <SelectTrigger class="h-11 w-full"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="item in rechargeStatusOptions" :key="item.value || 'all'" :value="item.value || 'all'">
                  {{ item.label }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="flex w-full flex-wrap items-center gap-2 lg:w-auto">
            <Button type="button" class="h-11 font-bold" @click="applyRechargeFilters">
              {{ t('orders.filters.search') }}
            </Button>
            <Button type="button" variant="outline" class="h-11 font-semibold" @click="resetRechargeFilters">
              {{ t('orders.filters.reset') }}
            </Button>
            <Button type="button" variant="outline" class="h-11 font-semibold" @click="refreshRechargeCurrentPage">
              {{ t('orders.filters.refresh') }}
            </Button>
          </div>
        </div>
      </div>

      <div v-if="rechargeLoading && !rechargeLoaded" class="space-y-3 md:space-y-4">
        <div v-for="i in 3" :key="i" class="theme-skeleton h-24 rounded-[16px]"></div>
      </div>

      <EmptyState
        v-else-if="rechargeOrders.length === 0"
        fill="panel"
        icon="order"
        :description="t('orders.rechargeEmpty')"
        :action-label="t('orders.rechargeEmptyAction')"
        action-to="/me/wallet"
      />

      <div v-else class="space-y-3 md:space-y-4">
        <div
          v-for="ro in rechargeOrders"
          :key="ro.recharge_no"
          class="prism-card prism-card-pad rounded-[16px] bg-card transition-colors hover:border-primary/30"
        >
          <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
            <div>
              <div class="text-xs tabular-nums text-muted-foreground">{{ t('personalCenter.wallet.rechargeNoLabel') }}：{{ ro.recharge_no }}</div>
              <div class="mt-2 text-lg font-bold text-foreground">{{ formatMoney(ro.amount, ro.currency) }}</div>
              <div class="mt-2 text-xs text-muted-foreground">{{ formatDate(ro.created_at) }}</div>
            </div>

            <div class="flex flex-wrap items-center gap-3">
              <Badge :variant="rechargeStatusVariant(ro.status)" size="sm">
                {{ rechargeStatusText(ro.status) }}
              </Badge>
              <Button as-child variant="outline" size="sm">
                <router-link :to="`/recharge-orders/${ro.recharge_no}`">{{ t('orders.viewDetails') }}</router-link>
              </Button>
              <Button v-if="ro.status === 'pending'" as-child size="sm">
                <router-link :to="`/recharge-orders/${ro.recharge_no}`">{{ t('orders.payNow') }}</router-link>
              </Button>
            </div>
          </div>
        </div>
      </div>

      <PaginationNav
        :current-page="rechargePagination.page"
        :total-pages="rechargePagination.total_page"
        :loading="rechargeLoading"
        :scroll-top="false"
        @change-page="changeRechargePage"
      />
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ShoppingBag, Layers, Clock, CheckCircle2, Wallet, ArrowRight } from 'lucide-vue-next'
import { userOrderAPI } from '@/api'
import { walletAPI } from '@/api/wallet'
import { orderStatusVariant, orderStatusLabel, type BadgeTone } from '@/utils/status'
import { debounceAsync } from '@/utils/debounce'
import { amountToCents } from '@/utils/money'
import { formatCurrency } from '@/utils/currency'
import { getLocalizedText } from '@/utils/resellerSiteConfig'
import { canViewPickupByStatus } from '@/composables/useOrderDelivery'
import { isFeatureFlagEnabled } from '@/features/feature-flags/featureFlags'
import { useAppStore } from '@/stores/app'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Input } from '@/components/ui/input'
import EmptyState from '../components/EmptyState.vue'
import PaginationNav from '../components/PaginationNav.vue'
import PanelHeading from '../components/shared/PanelHeading.vue'
import StatCard from '../components/shared/StatCard.vue'

const { t } = useI18n()
const appStore = useAppStore()


// ========== Tab 状态 ==========
const activeTab = ref<'product' | 'recharge'>('product')

const switchTab = (tab: 'product' | 'recharge') => {
  if (activeTab.value === tab) return
  activeTab.value = tab
  if (tab === 'product' && !orderLoaded.value) {
    loadOrders(1)
  }
  if (tab === 'recharge' && !rechargeLoaded.value) {
    loadRechargeOrders(1)
  }
}

const activePagination = computed(() =>
  activeTab.value === 'product' ? orderPagination.value : rechargePagination.value,
)

// ========== 普通订单 ==========
const orderLoading = ref(true)
const orderLoaded = ref(false)
const orders = ref<any[]>([])
const orderPagination = ref({ page: 1, page_size: 20, total: 0, total_page: 1 })
const orderFilters = reactive({ orderNo: '', status: '' })
const orderStats = ref<Record<string, number>>({})

const orderStatusOptions = computed(() => [
  { value: '', label: t('orders.filters.statusAll') },
  { value: 'pending_payment', label: t('order.status.pending_payment') },
  { value: 'paid', label: t('order.status.paid') },
  { value: 'fulfilling', label: t('order.status.fulfilling') },
  { value: 'partially_delivered', label: t('order.status.partially_delivered') },
  { value: 'partially_refunded', label: t('order.status.partially_refunded') },
  { value: 'delivered', label: t('order.status.delivered') },
  { value: 'completed', label: t('order.status.completed') },
  { value: 'expired', label: t('order.status.expired') },
  { value: 'canceled', label: t('order.status.canceled') },
  { value: 'refunded', label: t('order.status.refunded') },
])

const hasOrderActiveFilters = computed(() => Boolean(orderFilters.orderNo || orderFilters.status))
const currentOrderStatusLabel = computed(() => {
  const selected = orderStatusOptions.value.find((item) => item.value === orderFilters.status)
  return selected?.label || t('orders.filters.statusAll')
})
const pendingPaymentCount = computed(() => orderStats.value['pending_payment'] || 0)
const finishedCount = computed(
  () =>
    (orderStats.value['delivered'] || 0) +
    (orderStats.value['completed'] || 0) +
    (orderStats.value['partially_refunded'] || 0) +
    (orderStats.value['refunded'] || 0),
)

const loadOrders = async (page = 1) => {
  orderLoading.value = true
  try {
    const response = await userOrderAPI.list({
      page,
      page_size: orderPagination.value.page_size,
      status: orderFilters.status || undefined,
      order_no: orderFilters.orderNo || undefined,
    })
    orders.value = response.data.data || []
    orderPagination.value = response.data.pagination || orderPagination.value
    orderLoaded.value = true
  } catch {
    orders.value = []
  } finally {
    orderLoading.value = false
  }
  loadOrderStats()
}

// 按状态聚合的全量统计（不受分页与状态筛选影响，仅复用关键词筛选）
const loadOrderStats = async () => {
  try {
    const response = await userOrderAPI.stats({ order_no: orderFilters.orderNo || undefined })
    orderStats.value = response.data.data?.by_status || {}
  } catch {
    orderStats.value = {}
  }
}

const debouncedLoadOrders = debounceAsync(loadOrders, 300)

const changeOrderPage = (page: number) => {
  if (page < 1 || page > orderPagination.value.total_page) return
  debouncedLoadOrders(page)
}
const applyOrderFilters = () => loadOrders(1)
const handleOrderNoInput = () => debouncedLoadOrders(1)
const handleOrderStatusChange = () => loadOrders(1)
const orderStatusProxy = computed({
  get: () => orderFilters.status || 'all',
  set: (v: string) => {
    orderFilters.status = v === 'all' ? '' : v
    handleOrderStatusChange()
  },
})
const resetOrderFilters = () => {
  orderFilters.orderNo = ''
  orderFilters.status = ''
  loadOrders(1)
}
const refreshOrdersCurrentPage = () => loadOrders(orderPagination.value.page)

const statusLabel = (status: string) => orderStatusLabel(t, status)
const statusVariant = (status: string) => orderStatusVariant(status)
const canViewPickup = (status?: string) => canViewPickupByStatus(status)
const orderItems = (order: any) => (Array.isArray(order?.items) ? order.items : [])
const itemTitle = (item: any) => getLocalizedText(item?.title, appStore.locale) || t('guestOrders.itemFallback')
const orderPickupActionClass = (order: any) =>
  order.status === 'pending_payment' || canViewPickup(order.status) ? '' : 'border-transparent bg-primary text-primary-foreground shadow-xs hover:opacity-90'

// ========== 充值订单 ==========
const rechargeLoading = ref(false)
const rechargeLoaded = ref(false)
const rechargeOrders = ref<any[]>([])
const rechargePagination = ref({ page: 1, page_size: 20, total: 0, total_page: 1 })
const rechargeFilters = reactive({ rechargeNo: '', status: '' })
const rechargeStats = ref<Record<string, number>>({})

const activeLoaded = computed(() =>
  activeTab.value === 'product' ? orderLoaded.value : rechargeLoaded.value,
)
const activeLoading = computed(() =>
  activeTab.value === 'product' ? orderLoading.value : rechargeLoading.value,
)
const activePageTotal = computed(() => Math.max(1, activePagination.value.total_page || 1))

const rechargeStatusOptions = computed(() => [
  { value: '', label: t('orders.filters.statusAll') },
  { value: 'pending', label: t('personalCenter.wallet.rechargeStatus.pending') },
  { value: 'success', label: t('personalCenter.wallet.rechargeStatus.success') },
  { value: 'partially_refunded', label: t('personalCenter.wallet.rechargeStatus.partially_refunded') },
  { value: 'refunded', label: t('personalCenter.wallet.rechargeStatus.refunded') },
  { value: 'failed', label: t('personalCenter.wallet.rechargeStatus.failed') },
  { value: 'expired', label: t('personalCenter.wallet.rechargeStatus.expired') },
])

const rechargePendingCount = computed(() => rechargeStats.value['pending'] || 0)

const loadRechargeOrders = async (page = 1) => {
  rechargeLoading.value = true
  try {
    const response = await walletAPI.rechargeOrders({
      page,
      page_size: rechargePagination.value.page_size,
      status: rechargeFilters.status || undefined,
      recharge_no: rechargeFilters.rechargeNo || undefined,
    })
    rechargeOrders.value = response.data.data || []
    rechargePagination.value = response.data.pagination || rechargePagination.value
    rechargeLoaded.value = true
  } catch {
    rechargeOrders.value = []
  } finally {
    rechargeLoading.value = false
  }
  loadRechargeStats()
}

// 按状态聚合的全量统计（不受分页与状态筛选影响，仅复用关键词筛选）
const loadRechargeStats = async () => {
  try {
    const response = await walletAPI.rechargeStats({ recharge_no: rechargeFilters.rechargeNo || undefined })
    rechargeStats.value = response.data.data?.by_status || {}
  } catch {
    rechargeStats.value = {}
  }
}

const debouncedLoadRechargeOrders = debounceAsync(loadRechargeOrders, 300)

const changeRechargePage = (page: number) => {
  if (page < 1 || page > rechargePagination.value.total_page) return
  debouncedLoadRechargeOrders(page)
}
const applyRechargeFilters = () => loadRechargeOrders(1)
const handleRechargeNoInput = () => debouncedLoadRechargeOrders(1)
const handleRechargeStatusChange = () => loadRechargeOrders(1)
const rechargeStatusProxy = computed({
  get: () => rechargeFilters.status || 'all',
  set: (v: string) => {
    rechargeFilters.status = v === 'all' ? '' : v
    handleRechargeStatusChange()
  },
})
const resetRechargeFilters = () => {
  rechargeFilters.rechargeNo = ''
  rechargeFilters.status = ''
  loadRechargeOrders(1)
}
const refreshRechargeCurrentPage = () => loadRechargeOrders(rechargePagination.value.page)

const rechargeStatusText = (status?: string) => {
  const normalized = String(status || '').toLowerCase()
  const key = `personalCenter.wallet.rechargeStatus.${normalized}`
  const translated = t(key)
  if (translated === key) return normalized || '-'
  return translated
}

const rechargeStatusVariant = (status?: string): BadgeTone => {
  const normalized = String(status || '').toLowerCase()
  if (normalized === 'success') return 'success'
  if (normalized === 'refunded') return 'info'
  if (normalized === 'failed' || normalized === 'expired') return 'danger'
  return 'warning'
}

// ========== 共用工具 ==========
const formatMoney = (amount?: string, currency?: string) => {
  if (amount === null || amount === undefined || amount === '') return '-'
  return formatCurrency(amount, currency, appStore.locale, isFeatureFlagEnabled(appStore.config, 'currency_format'))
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

onMounted(() => {
  loadOrders(1)
})

onUnmounted(() => {
  debouncedLoadOrders.cancel()
  debouncedLoadRechargeOrders.cancel()
})
</script>

<style scoped>
.orders-continue-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  height: 34px;
  padding: 0 14px;
  border: 1px solid color-mix(in oklab, var(--ui-accent) 18%, transparent);
  border-radius: 9999px;
  background: var(--ui-accent-soft);
  color: var(--ui-accent);
  font-size: 12px;
  font-weight: 700;
  line-height: 1;
  text-decoration: none;
  box-shadow: var(--ui-shadow-soft);
  transition:
    background-color 0.18s ease,
    transform 0.18s ease;
}

.orders-continue-link:hover {
  background: color-mix(in oklab, var(--ui-accent-soft) 72%, var(--ui-bg-elevated));
}

.orders-continue-link:focus-visible {
  outline: 2px solid var(--ui-accent);
  outline-offset: 2px;
}

.orders-continue-link svg {
  transition: transform 0.18s ease;
}

.orders-continue-link:hover svg {
  transform: translateX(2px);
}
</style>
