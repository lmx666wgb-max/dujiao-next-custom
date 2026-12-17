<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminOrder } from '@/api/types'
import { Check, Copy, Inbox, Loader2, Pencil, RefreshCw, Search, SlidersHorizontal, X } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import EmailTypoInput from '@/components/common/EmailTypoInput.vue'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Sheet, SheetContent, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { copyText } from '@/utils/clipboard'
import { orderStatusLabel } from '@/utils/status'
import { detectEmailTypo } from '@/utils/emailTypo'
import { formatMoney, getLocalizedText, toRFC3339 } from '@/utils/format'
import { resolveFulfillmentEntry, type FulfillmentEntryMode } from '@/utils/fulfillmentEntry'
import OrderDetailDialog from './components/OrderDetailDialog.vue'
import OrderFulfillmentModal from './components/OrderFulfillmentModal.vue'

const loading = ref(true)
const loadError = ref('')
const { refreshing, refreshList } = useListRefresh()
const orders = ref<AdminOrder[]>([])
const pagination = ref({
  page: 1,
  page_size: 15,
  total: 0,
  total_page: 1,
})
const filtersOpen = ref(false)
const filters = reactive({
  orderNo: '',
  guestEmail: '',
  createdFrom: '',
  createdTo: '',
  status: '',
  userId: '',
  userKeyword: '',
  productKeyword: '',
  sortBy: '',
  sortOrder: '',
})
const activeFilterCount = computed(() => [
  filters.userId,
  filters.userKeyword,
  filters.guestEmail,
  filters.productKeyword,
  filters.createdFrom,
  filters.createdTo,
  filters.status === '__all__' ? '' : filters.status,
  filters.sortBy === '__all__' ? '' : filters.sortBy,
].filter((value) => String(value || '').trim()).length)
const advancedDraft = reactive({
  userId: '',
  userKeyword: '',
  guestEmail: '',
  productKeyword: '',
  createdFrom: '',
  createdTo: '',
  status: '',
  sortBy: '',
})

const handleCopyOrderNo = async (orderNo: string) => {
  try { await copyText(orderNo) } catch {}
}
const statusEdits = reactive<Record<number, string>>({})
const statusEditorId = ref<number | null>(null)
const statusSavingId = ref<number | null>(null)
const statusError = ref('')
const statusSheetOpen = ref(false)
const statusSheetOrderId = ref<number | null>(null)
const statusSheetOrder = computed(
  () => orders.value.find((order) => order.id === statusSheetOrderId.value) || null
)
const showDetail = ref(false)
const showFulfillmentModal = ref(false)
const detailOrder = ref<AdminOrder | null>(null)
const fulfillmentOrder = ref<AdminOrder | null>(null)
const fulfillmentParentId = ref<number | null>(null)
const fulfillmentPreferredOrderId = ref<number | null>(null)
const fulfillmentReturnToDetail = ref(false)
const maxRefundDays = ref(30)
const route = useRoute()
const { t } = useI18n()

const normalizeMaxRefundDays = (raw: unknown) => {
  const parsed = Number(raw)
  if (!Number.isFinite(parsed)) return 30
  const normalized = Math.trunc(parsed)
  if (normalized < 0) return 30
  if (normalized > 3650) return 3650
  return normalized
}

const normalizeFilterValue = (value: string) => (value === '__all__' ? '' : value)

const parseSortValue = (value: string) => {
  if (!value) return {}
  const lastUnderscore = value.lastIndexOf('_')
  if (lastUnderscore <= 0) return {}
  const order = value.slice(lastUnderscore + 1)
  if (order !== 'asc' && order !== 'desc') return {}
  const field = value.slice(0, lastUnderscore)
  return { sort_by: field, sort_order: order }
}

const toQueryText = (value: unknown) => {
  if (Array.isArray(value)) return String(value[0] || '').trim()
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

const fetchOrders = async (page = 1, options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  loadError.value = ''
  try {
    const response = await adminAPI.getOrders({
      page,
      page_size: pagination.value.page_size,
      status: normalizeFilterValue(filters.status) || undefined,
      user_id: filters.userId || undefined,
      user_keyword: filters.userKeyword || undefined,
      order_no: filters.orderNo || undefined,
      guest_email: filters.guestEmail || undefined,
      product_keyword: filters.productKeyword || undefined,
      created_from: toRFC3339(filters.createdFrom),
      created_to: toRFC3339(filters.createdTo),
      ...parseSortValue(normalizeFilterValue(filters.sortBy)),
    })
    orders.value = response.data.data || []
    pagination.value = response.data.pagination || pagination.value
    orders.value.forEach((order) => {
      statusEdits[order.id] = order.status
    })
  } catch (error) {
    loadError.value = t('admin.orders.loadFailed')
    if (!options.preserveRows) {
      orders.value = []
      pagination.value = { page: 1, page_size: pagination.value.page_size, total: 0, total_page: 0 }
    }
  } finally {
    if (!options.preserveRows) loading.value = false
  }
}

const fetchRefundConfig = async () => {
  try {
    const res = await adminAPI.getSettings({ key: 'order_config' })
    maxRefundDays.value = normalizeMaxRefundDays(res.data?.data?.max_refund_days)
  } catch {
    maxRefundDays.value = 30
  }
}

const handleSearch = () => {
  fetchOrders(1)
}
const debouncedSearch = useDebounceFn(handleSearch, 300)

const openAdvancedFilters = () => {
  Object.assign(advancedDraft, {
    userId: filters.userId,
    userKeyword: filters.userKeyword,
    guestEmail: filters.guestEmail,
    productKeyword: filters.productKeyword,
    createdFrom: filters.createdFrom,
    createdTo: filters.createdTo,
    status: filters.status,
    sortBy: filters.sortBy,
  })
  filtersOpen.value = true
}

const applyAdvancedFilters = () => {
  Object.assign(filters, advancedDraft)
  filtersOpen.value = false
  fetchOrders(1)
}

const resetAdvancedFilters = () => {
  advancedDraft.userId = ''
  advancedDraft.userKeyword = ''
  advancedDraft.guestEmail = ''
  advancedDraft.productKeyword = ''
  advancedDraft.createdFrom = ''
  advancedDraft.createdTo = ''
  advancedDraft.status = ''
  advancedDraft.sortBy = ''
  filters.userId = ''
  filters.userKeyword = ''
  filters.guestEmail = ''
  filters.productKeyword = ''
  filters.createdFrom = ''
  filters.createdTo = ''
  filters.status = ''
  filters.sortBy = ''
  filtersOpen.value = false
  fetchOrders(1)
}

const refresh = () => {
  refreshList(() => fetchOrders(pagination.value.page, { preserveRows: true }))
}

const changePage = (page: number) => {
  if (page < 1 || page > pagination.value.total_page) return
  fetchOrders(page)
}

const pageSizeOptions = [15, 30, 50, 100]

const changePageSize = (size: number) => {
  if (size === pagination.value.page_size) return
  pagination.value.page_size = size
  fetchOrders(1)
}

const canUpdateStatus = (order: AdminOrder) => {
  if (!order) return false
  return order.status !== 'completed' && order.status !== 'canceled' && order.status !== 'partially_refunded' && order.status !== 'refunded'
}

const openStatusEditor = (order: AdminOrder) => {
  statusEdits[order.id] = order.status
  statusError.value = ''
  statusEditorId.value = order.id
}

const closeStatusEditor = () => {
  statusEditorId.value = null
  statusError.value = ''
}

const setStatusEditorOpen = (order: AdminOrder, open: boolean) => {
  if (open) openStatusEditor(order)
  else if (statusEditorId.value === order.id) closeStatusEditor()
}

const openStatusSheet = (order: AdminOrder) => {
  statusEdits[order.id] = order.status
  statusError.value = ''
  statusSheetOrderId.value = order.id
  statusSheetOpen.value = true
}

const closeStatusSheet = () => {
  statusSheetOpen.value = false
  statusSheetOrderId.value = null
  statusError.value = ''
}

const statusDirty = (order: AdminOrder) => Boolean(statusEdits[order.id]) && statusEdits[order.id] !== order.status

const updateStatus = async (order: AdminOrder) => {
  if (!canUpdateStatus(order) || !statusDirty(order)) return
  const status = statusEdits[order.id]
  if (!status) return
  statusSavingId.value = order.id
  statusError.value = ''
  try {
    await adminAPI.updateOrderStatus(order.id, { status })
    closeStatusEditor()
    closeStatusSheet()
    await fetchOrders(pagination.value.page)
  } catch {
    statusError.value = t('admin.orders.updateStatusFailed')
  } finally {
    statusSavingId.value = null
  }
}

type FulfillmentAction = { label: string; mode: FulfillmentEntryMode; targetOrderId: number }

const fulfillmentAction = (order: AdminOrder | null): FulfillmentAction | null => {
  const entry = resolveFulfillmentEntry(order)
  if (!order || !entry) return null

  if (Array.isArray(order.children) && order.children.length > 0) {
    if (entry.mode === 'create') {
      return {
        label: entry.totalCount > 1
          ? t('admin.orders.fulfillmentActionChildCount', { pending: entry.pendingCount, total: entry.totalCount })
          : order.status === 'fulfilling'
            ? t('admin.orders.fulfillmentActionContinue')
            : t('admin.orders.fulfillmentActionCreate'),
        mode: entry.mode,
        targetOrderId: entry.targetOrderId,
      }
    }
    return {
      label: entry.mode === 'view'
        ? t('admin.orders.fulfillmentActionReadonly')
        : t('admin.orders.fulfillmentActionView'),
      mode: entry.mode,
      targetOrderId: entry.targetOrderId,
    }
  }

  if (entry.mode === 'create') {
    return {
      label: order.status === 'fulfilling'
        ? t('admin.orders.fulfillmentActionContinue')
        : t('admin.orders.fulfillmentActionCreate'),
      mode: entry.mode,
      targetOrderId: entry.targetOrderId,
    }
  }

  return {
    label: entry.mode === 'view'
      ? t('admin.orders.fulfillmentActionReadonly')
      : t('admin.orders.fulfillmentActionView'),
    mode: entry.mode,
    targetOrderId: entry.targetOrderId,
  }
}

const handleFulfillmentAction = (order: AdminOrder) => {
  const action = fulfillmentAction(order)
  if (!action) return
  fulfillmentReturnToDetail.value = false
  openFulfillment(order, undefined, action.targetOrderId)
}

const openDetail = (order: AdminOrder) => {
  detailOrder.value = order
  showDetail.value = true
}

const openDetailById = (orderId: number) => {
  if (!orderId || orderId <= 0) return
  detailOrder.value = { id: orderId } as AdminOrder
  showDetail.value = true
}

const openFulfillment = (order: AdminOrder, parentId?: number, preferredOrderId?: number) => {
  showDetail.value = false
  fulfillmentParentId.value = parentId || null
  fulfillmentPreferredOrderId.value = preferredOrderId || null
  fulfillmentOrder.value = order
  showFulfillmentModal.value = true
}

const handleDetailClose = (value: boolean) => {
  showDetail.value = value
  if (!value) {
    detailOrder.value = null
  }
}

const handleFulfillmentClose = (value: boolean) => {
  showFulfillmentModal.value = value
  if (!value) {
    fulfillmentOrder.value = null
    fulfillmentParentId.value = null
    fulfillmentPreferredOrderId.value = null
    fulfillmentReturnToDetail.value = false
  }
}

const handleFulfillmentViewDetail = (order: AdminOrder) => {
  detailOrder.value = order
  showDetail.value = true
}

const handleFulfillmentSuccess = (parentId?: number | null) => {
  showFulfillmentModal.value = false
  fulfillmentOrder.value = null
  fulfillmentParentId.value = null
  fulfillmentPreferredOrderId.value = null
  const shouldReturnToDetail = fulfillmentReturnToDetail.value
  fulfillmentReturnToDetail.value = false
  if (shouldReturnToDetail && parentId) {
    detailOrder.value = { id: parentId } as AdminOrder
    showDetail.value = true
  }
  fetchOrders(pagination.value.page)
}

const handleDetailOpenFulfillment = (order: AdminOrder, parentId?: number) => {
  fulfillmentReturnToDetail.value = true
  openFulfillment(order, parentId || order.id, order.id)
}

const statusLabel = (status: string) => orderStatusLabel(t, status)

const statusOptions = computed(() => [
  { value: 'pending_payment', label: t('order.status.pending_payment'), tone: 'warn' },
  { value: 'paid', label: t('order.status.paid'), tone: 'ok' },
  { value: 'fulfilling', label: t('order.status.fulfilling'), tone: 'warn' },
  { value: 'partially_delivered', label: t('order.status.partially_delivered'), tone: 'partial' },
  { value: 'delivered', label: t('order.status.delivered'), tone: 'ok' },
  { value: 'completed', label: t('order.status.completed'), tone: 'ok' },
  { value: 'refunded', label: t('order.status.refunded'), tone: 'info' },
  { value: 'partially_refunded', label: t('order.status.partially_refunded'), tone: 'info' },
  { value: 'canceled', label: t('order.status.canceled'), tone: 'mute' },
])

const orderStatusTone = (status?: string) => {
  switch (status) {
    case 'paid':
    case 'delivered':
    case 'completed':
      return 'ok'
    case 'pending_payment':
    case 'fulfilling':
      return 'warn'
    case 'partially_delivered':
      return 'partial'
    case 'refunded':
    case 'partially_refunded':
      return 'info'
    default:
      return 'mute'
  }
}

const orderActionTone = (order: AdminOrder) => {
  if (!fulfillmentAction(order)) return 'view'
  if (order.status === 'partially_delivered') return 'partial'
  if (order.status === 'fulfilling') return 'continue'
  return 'delivery'
}

const formatOrderDay = (raw?: string) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const orderItemTitle = (order: any) => getLocalizedText(order.items?.[0]?.title) || '-'
const orderItemExtra = (order: any) => Math.max(0, (order.items?.length || 0) - 1)
const orderUserLabel = (order: any) =>
  order.user_id
    ? [order.user_display_name || '-', order.user_email].filter(Boolean).join(' · ')
    : `${t('admin.orders.guestLabel')}: ${order.guest_email || '-'}`

const orderUserEmail = (order: any) => (order.user_id ? order.user_email : order.guest_email) || ''
const orderEmailHasTypo = (order: any) => Boolean(detectEmailTypo(orderUserEmail(order)))

onMounted(() => {
  const initialUserId = toQueryText(route.query.user_id)
  filters.userId = initialUserId

  fetchRefundConfig()
  fetchOrders()

  const orderId = Number(route.query.order_id)
  if (Number.isFinite(orderId) && orderId > 0) {
    openDetailById(orderId)
  }
})

watch(
  () => route.query.order_id,
  (value) => {
    const orderId = Number(value)
    if (Number.isFinite(orderId) && orderId > 0) {
      openDetailById(orderId)
    }
  }
)

watch(
  () => route.query.user_id,
  (value) => {
    filters.userId = toQueryText(value)
    fetchOrders(1)
  }
)
</script>

<template>
  <div class="space-y-5 md:space-y-6">
    <header class="flex flex-row items-center justify-between gap-3">
      <div class="min-w-0">
        <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <h1 class="text-ui-2xl font-semibold tracking-tight text-foreground">{{ t('admin.orders.title') }}</h1>
          <span class="text-sm text-muted-foreground">{{ t('admin.orders.summary', { count: pagination.total }) }}</span>
        </div>
      </div>
      <Button variant="outline" size="sm" class="paper-input h-9 shrink-0 gap-1.5 px-2.5 sm:px-3" :disabled="refreshing" @click="refresh">
        <RefreshCw class="h-3.5 w-3.5" :class="refreshing ? 'animate-spin' : ''" />
        <span class="hidden sm:inline">{{ t('admin.common.refresh') }}</span>
      </Button>
    </header>

    <div class="paper-card p-3 md:p-4">
      <div class="flex flex-col gap-2.5 lg:flex-row lg:items-center">
        <div class="flex gap-2">
          <div class="relative min-w-0 flex-1 lg:max-w-sm">
            <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              v-model="filters.orderNo"
              class="paper-input h-11 pl-9 md:h-10"
              :placeholder="t('admin.orders.filterOrderNo')"
              @update:modelValue="debouncedSearch"
            />
          </div>
          <Button variant="outline" class="paper-input h-11 shrink-0 gap-1.5 px-3 md:hidden" @click="openAdvancedFilters">
            <SlidersHorizontal class="h-4 w-4" />
            <span>{{ t('admin.orders.filterButton') }}</span>
            <span v-if="activeFilterCount" class="paper-accent-bg inline-flex min-w-4 items-center justify-center rounded-full px-1 text-ui-2xs leading-4">{{ activeFilterCount }}</span>
          </Button>
        </div>
        <div class="hidden gap-2 md:flex md:flex-wrap md:items-center">
          <Select v-model="filters.status" @update:modelValue="handleSearch">
            <SelectTrigger class="paper-input h-11 w-full md:h-10 sm:w-40">
              <SelectValue :placeholder="t('admin.orders.filterStatusAll')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.orders.filterStatusAll') }}</SelectItem>
              <SelectItem value="pending_payment">{{ t('order.status.pending_payment') }}</SelectItem>
              <SelectItem value="paid">{{ t('order.status.paid') }}</SelectItem>
              <SelectItem value="fulfilling">{{ t('order.status.fulfilling') }}</SelectItem>
              <SelectItem value="partially_delivered">{{ t('order.status.partially_delivered') }}</SelectItem>
              <SelectItem value="partially_refunded">{{ t('order.status.partially_refunded') }}</SelectItem>
              <SelectItem value="delivered">{{ t('order.status.delivered') }}</SelectItem>
              <SelectItem value="completed">{{ t('order.status.completed') }}</SelectItem>
              <SelectItem value="canceled">{{ t('order.status.canceled') }}</SelectItem>
              <SelectItem value="refunded">{{ t('order.status.refunded') }}</SelectItem>
            </SelectContent>
          </Select>
          <Select v-model="filters.sortBy" @update:modelValue="handleSearch">
            <SelectTrigger class="paper-input h-11 w-full md:h-10 sm:w-44">
              <SelectValue :placeholder="t('admin.orders.sortDefault')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.orders.sortDefault') }}</SelectItem>
              <SelectItem value="created_at_desc">{{ t('admin.orders.sortCreatedDesc') }}</SelectItem>
              <SelectItem value="created_at_asc">{{ t('admin.orders.sortCreatedAsc') }}</SelectItem>
              <SelectItem value="updated_at_desc">{{ t('admin.orders.sortUpdatedDesc') }}</SelectItem>
              <SelectItem value="updated_at_asc">{{ t('admin.orders.sortUpdatedAsc') }}</SelectItem>
              <SelectItem value="total_amount_desc">{{ t('admin.orders.sortAmountDesc') }}</SelectItem>
              <SelectItem value="total_amount_asc">{{ t('admin.orders.sortAmountAsc') }}</SelectItem>
            </SelectContent>
          </Select>
          <Button variant="outline" class="paper-input col-span-2 h-11 gap-2 sm:col-span-1 md:h-10" @click="openAdvancedFilters">
            <SlidersHorizontal class="h-4 w-4" />
            {{ t('admin.orders.advancedFilters') }}
            <span v-if="activeFilterCount" class="paper-accent-bg inline-flex min-w-5 items-center justify-center rounded-full px-1.5 text-ui-xs leading-5">{{ activeFilterCount }}</span>
          </Button>
        </div>
      </div>
    </div>

    <div v-if="loadError" class="paper-alert bad flex items-center justify-between gap-3">
      <span>{{ loadError }}</span>
      <Button variant="outline" size="xs" @click="refresh">{{ t('admin.common.refresh') }}</Button>
    </div>

    <div class="paper-table-wrap relative hidden overflow-x-auto md:block">
      <Table class="orders-text-table min-w-[980px]">
        <TableHeader class="text-ui-xs uppercase tracking-[0.08em] text-muted-foreground">
          <TableRow>
            <TableHead class="min-w-[160px] px-3 py-2">{{ t('admin.orders.table.orderNo') }}</TableHead>
            <TableHead class="min-w-[200px] px-3 py-2">{{ t('admin.orders.table.items') }}</TableHead>
            <TableHead class="min-w-[210px] px-3 py-2">{{ t('admin.orders.table.user') }}</TableHead>
            <TableHead class="px-3 py-2 text-right">{{ t('admin.orders.table.amount') }}</TableHead>
            <TableHead class="min-w-[90px] px-3 py-2">{{ t('admin.orders.table.status') }}</TableHead>
            <TableHead class="px-3 py-2 whitespace-nowrap">{{ t('admin.orders.table.createdAt') }}</TableHead>
            <TableHead class="px-3 py-2 text-right">{{ t('admin.orders.table.action') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-[var(--paper-line)]">
          <TableRow v-if="loading">
            <TableCell :colspan="7" class="p-0"><TableSkeleton :columns="7" :rows="5" /></TableCell>
          </TableRow>
          <TableRow v-else-if="orders.length === 0">
            <TableCell colspan="7" class="px-4 py-12">
              <div class="text-center">
                <div class="paper-state-icon mx-auto"><Inbox class="h-5 w-5 text-muted-foreground" /></div>
                <p class="mt-3 text-sm font-medium text-foreground">{{ t('admin.orders.empty') }}</p>
                <Button v-if="activeFilterCount" variant="outline" size="sm" class="mt-3" @click="resetAdvancedFilters">{{ t('admin.orders.resetFilters') }}</Button>
              </div>
            </TableCell>
          </TableRow>
          <TableRow v-for="order in orders" :key="order.id" class="hover:bg-muted/30">
            <TableCell class="min-w-[160px] px-3 py-2">
              <div class="flex items-center gap-1.5">
                <span class="paper-mono truncate text-ui-xs font-medium text-foreground">{{ order.order_no }}</span>
                <button type="button" class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md border border-[var(--paper-line)] text-muted-foreground transition-colors hover:border-[var(--paper-line-strong)] hover:text-foreground" :title="t('admin.common.copy')" @click="handleCopyOrderNo(order.order_no)">
                  <Copy class="h-3 w-3" />
                </button>
              </div>
            </TableCell>
            <TableCell class="min-w-[200px] px-3 py-2">
              <div class="flex min-w-0 items-center gap-1 text-ui-xs text-foreground">
                <span class="truncate">{{ orderItemTitle(order) }}</span>
                <span v-if="orderItemExtra(order)" class="shrink-0 text-ui-xs text-muted-foreground">+{{ orderItemExtra(order) }}</span>
              </div>
            </TableCell>
            <TableCell class="min-w-[210px] px-3 py-2">
              <div class="flex min-w-0 items-center gap-1.5">
                <div class="truncate text-ui-xs text-muted-foreground" :title="orderUserLabel(order)">{{ orderUserLabel(order) }}</div>
                <span
                  v-if="orderEmailHasTypo(order)"
                  data-email-typo-badge
                  class="shrink-0 rounded-full border border-amber-300/80 bg-amber-50 px-1.5 py-0.5 text-[10px] font-medium leading-none text-amber-700 dark:border-amber-700/70 dark:bg-amber-950/40 dark:text-amber-200"
                >
                  {{ t('emailTypo.suspectedBadge') }}
                </span>
              </div>
            </TableCell>
            <TableCell class="paper-mono whitespace-nowrap px-3 py-2 text-right text-ui-xs font-semibold text-foreground">{{ formatMoney(order.total_amount, order.currency) }}</TableCell>
            <TableCell class="px-3 py-2">
              <Popover
                v-if="canUpdateStatus(order)"
                :open="statusEditorId === order.id"
                @update:open="(value) => setStatusEditorOpen(order, value)"
              >
                <PopoverTrigger as-child>
                  <button
                    type="button"
                    class="order-status-trigger"
                    :class="{ 'is-open': statusEditorId === order.id }"
                    :aria-label="t('admin.orders.update')"
                  >
                    <span class="mobile-dense-status" :class="orderStatusTone(order.status)">{{ statusLabel(order.status) }}</span>
                    <Pencil class="order-status-pencil" :stroke-width="2" />
                  </button>
                </PopoverTrigger>
                <PopoverContent align="start" :side-offset="8" class="order-status-popover p-0" @open-auto-focus.prevent>
                  <div class="order-status-panel">
                    <div class="order-status-head">
                      <span>{{ t('admin.orders.update') }}</span>
                      <button type="button" class="order-status-close" @click="closeStatusEditor">
                        <X class="h-3.5 w-3.5" />
                      </button>
                    </div>
                    <p class="order-status-hint">{{ t('admin.orders.updateStatusHint', { status: statusLabel(order.status) }) }}</p>
                    <div class="order-status-grid">
                      <button
                        v-for="option in statusOptions"
                        :key="option.value"
                        type="button"
                        class="order-status-chip"
                        :class="[option.tone, { selected: statusEdits[order.id] === option.value }]"
                        @click="statusEdits[order.id] = option.value"
                      >
                        <span class="order-status-chip-dot" />
                        <span>{{ option.label }}</span>
                        <Check v-if="statusEdits[order.id] === option.value" class="order-status-chip-check" :stroke-width="2.5" />
                      </button>
                    </div>
                    <p v-if="statusError" class="order-status-error">{{ statusError }}</p>
                    <div class="order-status-actions">
                      <Button variant="outline" size="sm" class="h-8 flex-1 text-xs" @click="closeStatusEditor">{{ t('admin.common.cancel') }}</Button>
                      <Button size="sm" class="h-8 flex-1 text-xs" :disabled="!statusDirty(order) || statusSavingId === order.id" @click="updateStatus(order)">
                        <Loader2 v-if="statusSavingId === order.id" class="mr-1 h-3.5 w-3.5 animate-spin" />
                        {{ t('admin.common.save') }}
                      </Button>
                    </div>
                  </div>
                </PopoverContent>
              </Popover>
              <span v-else class="mobile-dense-status" :class="orderStatusTone(order.status)">{{ statusLabel(order.status) }}</span>
            </TableCell>
            <TableCell class="whitespace-nowrap px-3 py-2 font-mono text-ui-xs text-muted-foreground">{{ formatOrderDay(order.created_at) }}</TableCell>
            <TableCell class="px-3 py-2 text-right">
              <button v-if="fulfillmentAction(order)" type="button" class="order-row-action" :class="orderActionTone(order)" @click="handleFulfillmentAction(order)">
                {{ fulfillmentAction(order)?.label }}
              </button>
              <button v-else type="button" class="order-row-action view" @click="openDetail(order)">{{ t('admin.orders.viewDetails') }}</button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <ListPagination :page="pagination.page" :total-page="pagination.total_page" :total="pagination.total" :page-size="pagination.page_size" :page-size-options="pageSizeOptions" @change-page="changePage" @change-page-size="changePageSize" />
    </div>

    <div class="md:hidden">
      <template v-if="loading">
        <div class="mobile-dense-list">
          <div v-for="index in 4" :key="`order-mobile-skeleton-${index}`" class="mobile-dense-row">
            <div class="paper-skeleton h-3 w-2/3" />
            <div class="paper-skeleton mt-2 h-3 w-1/2" />
          </div>
        </div>
      </template>
      <div v-else-if="orders.length === 0" class="mobile-dense-list px-4 py-10 text-center">
        <div class="paper-state-icon mx-auto"><Inbox class="h-5 w-5 text-muted-foreground" /></div>
        <p class="mt-3 text-sm font-medium text-foreground">{{ t('admin.orders.empty') }}</p>
        <Button v-if="activeFilterCount" variant="outline" size="sm" class="mt-3" @click="resetAdvancedFilters">{{ t('admin.orders.resetFilters') }}</Button>
      </div>
      <div v-else class="mobile-dense-list">
        <article v-for="order in orders" :key="`mobile-order-${order.id}`" class="mobile-dense-row" @click="openDetail(order)">
          <div class="flex min-w-0 items-center gap-2">
            <span class="mobile-dense-title min-w-0 font-mono">{{ order.order_no }}</span>
            <button
              v-if="canUpdateStatus(order)"
              type="button"
              class="order-status-trigger mobile-dense-status"
              :class="orderStatusTone(order.status)"
              @click.stop="openStatusSheet(order)"
            >
              {{ statusLabel(order.status) }}
              <Pencil class="order-status-pencil" :stroke-width="2" />
            </button>
            <span v-else class="mobile-dense-status" :class="orderStatusTone(order.status)">{{ statusLabel(order.status) }}</span>
            <span class="mobile-dense-money ml-auto">{{ formatMoney(order.total_amount, order.currency) }}</span>
          </div>
          <div class="mt-0.5 flex min-w-0 items-center justify-between gap-2">
            <span class="mobile-dense-meta min-w-0">{{ orderItemTitle(order) }}<template v-if="orderItemExtra(order)"> +{{ orderItemExtra(order) }}</template></span>
            <span class="mobile-dense-meta shrink-0 font-mono">{{ formatOrderDay(order.created_at) }}</span>
          </div>
          <div class="order-mobile-bottom mobile-dense-meta">
            <div class="flex min-w-0 flex-1 items-center gap-1.5">
              <span class="order-mobile-user">{{ orderUserLabel(order) }}</span>
              <span
                v-if="orderEmailHasTypo(order)"
                data-email-typo-badge
                class="shrink-0 rounded-full border border-amber-300/80 bg-amber-50 px-1.5 py-0.5 text-[10px] font-medium leading-none text-amber-700 dark:border-amber-700/70 dark:bg-amber-950/40 dark:text-amber-200"
              >
                {{ t('emailTypo.suspectedBadge') }}
              </span>
            </div>
            <button v-if="fulfillmentAction(order)" type="button" class="order-mobile-action" :class="orderActionTone(order)" @click.stop="handleFulfillmentAction(order)">
              {{ fulfillmentAction(order)?.label }}
            </button>
            <button v-else type="button" class="order-mobile-action view" @click.stop="openDetail(order)">{{ t('admin.orders.viewDetails') }}</button>
          </div>
        </article>
      </div>
      <div class="paper-table-wrap mt-2">
        <ListPagination :page="pagination.page" :total-page="pagination.total_page" :total="pagination.total" :page-size="pagination.page_size" :page-size-options="pageSizeOptions" @change-page="changePage" @change-page-size="changePageSize" />
      </div>
    </div>

    <Sheet v-model:open="filtersOpen">
      <SheetContent side="right" class="flex w-[calc(100vw-1rem)] max-w-md flex-col overflow-hidden p-0 max-md:inset-y-auto max-md:bottom-0 max-md:left-0 max-md:h-[90vh] max-md:w-full max-md:max-w-none max-md:rounded-t-[26px] max-md:border-l-0 max-md:border-t sm:max-w-md">
        <div class="paper-sheet-handle shrink-0 md:hidden" />
        <SheetHeader class="shrink-0 border-b border-[var(--paper-line)] px-5 py-4 text-left">
          <SheetTitle class="text-base font-semibold">{{ t('admin.orders.advancedFilters') }}</SheetTitle>
          <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.orders.filterPanelHint') }}</p>
        </SheetHeader>
        <div class="min-h-0 flex-1 space-y-5 overflow-y-auto px-5 py-5">
          <div class="grid grid-cols-1 gap-2">
            <div class="space-y-1.5">
              <label class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.table.status') }}</label>
              <Select v-model="advancedDraft.status">
                <SelectTrigger class="paper-input h-10 w-full">
                  <SelectValue :placeholder="t('admin.orders.filterStatusAll')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="__all__">{{ t('admin.orders.filterStatusAll') }}</SelectItem>
                  <SelectItem value="pending_payment">{{ t('order.status.pending_payment') }}</SelectItem>
                  <SelectItem value="paid">{{ t('order.status.paid') }}</SelectItem>
                  <SelectItem value="fulfilling">{{ t('order.status.fulfilling') }}</SelectItem>
                  <SelectItem value="partially_delivered">{{ t('order.status.partially_delivered') }}</SelectItem>
                  <SelectItem value="partially_refunded">{{ t('order.status.partially_refunded') }}</SelectItem>
                  <SelectItem value="delivered">{{ t('order.status.delivered') }}</SelectItem>
                  <SelectItem value="completed">{{ t('order.status.completed') }}</SelectItem>
                  <SelectItem value="canceled">{{ t('order.status.canceled') }}</SelectItem>
                  <SelectItem value="refunded">{{ t('order.status.refunded') }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="space-y-1.5">
              <label class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.sortLabel') }}</label>
              <Select v-model="advancedDraft.sortBy">
                <SelectTrigger class="paper-input h-10 w-full">
                  <SelectValue :placeholder="t('admin.orders.sortDefault')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="__all__">{{ t('admin.orders.sortDefault') }}</SelectItem>
                  <SelectItem value="created_at_desc">{{ t('admin.orders.sortCreatedDesc') }}</SelectItem>
                  <SelectItem value="created_at_asc">{{ t('admin.orders.sortCreatedAsc') }}</SelectItem>
                  <SelectItem value="updated_at_desc">{{ t('admin.orders.sortUpdatedDesc') }}</SelectItem>
                  <SelectItem value="updated_at_asc">{{ t('admin.orders.sortUpdatedAsc') }}</SelectItem>
                  <SelectItem value="total_amount_desc">{{ t('admin.orders.sortAmountDesc') }}</SelectItem>
                  <SelectItem value="total_amount_asc">{{ t('admin.orders.sortAmountAsc') }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.filterUserId') }}</label>
            <Input v-model="advancedDraft.userId" class="paper-input h-10" :placeholder="t('admin.orders.filterUserId')" />
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.filterUserKeyword') }}</label>
            <Input v-model="advancedDraft.userKeyword" class="paper-input h-10" :placeholder="t('admin.orders.filterUserKeyword')" />
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.filterGuestEmail') }}</label>
            <EmailTypoInput v-model="advancedDraft.guestEmail" type="email" class="paper-input h-10" :placeholder="t('admin.orders.filterGuestEmail')" />
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.filterProductKeyword') }}</label>
            <Input v-model="advancedDraft.productKeyword" class="paper-input h-10" :placeholder="t('admin.orders.filterProductKeyword')" />
          </div>
          <div class="space-y-2">
            <label class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.filterCreatedRange') }}</label>
            <div class="grid grid-cols-1 gap-2">
              <Input v-model="advancedDraft.createdFrom" type="datetime-local" class="paper-input h-10" :placeholder="t('admin.orders.filterCreatedFrom')" />
              <Input v-model="advancedDraft.createdTo" type="datetime-local" class="paper-input h-10" :placeholder="t('admin.orders.filterCreatedTo')" />
            </div>
          </div>
        </div>
        <div class="flex shrink-0 gap-2 border-t border-[var(--paper-line)] bg-card px-5 py-4">
          <Button variant="outline" class="h-11 flex-1 md:h-10" @click="resetAdvancedFilters">{{ t('admin.orders.resetFilters') }}</Button>
          <Button class="h-11 flex-1 md:h-10" @click="applyAdvancedFilters">{{ t('admin.orders.applyFilters') }}</Button>
        </div>
      </SheetContent>
    </Sheet>

    <Sheet v-model:open="statusSheetOpen">
      <SheetContent side="bottom" class="max-h-[88vh] overflow-y-auto rounded-t-[26px] border-l-0 border-t p-0" @open-auto-focus.prevent>
        <div class="paper-sheet-handle mx-auto mt-2 md:hidden" />
        <SheetHeader class="px-5 pb-2 pt-3 text-left">
          <SheetTitle class="text-base font-semibold">{{ t('admin.orders.update') }}</SheetTitle>
          <p v-if="statusSheetOrder" class="mt-1 text-xs text-muted-foreground">
            {{ statusSheetOrder.order_no }} · {{ t('admin.orders.currentStatus') }} {{ statusLabel(statusSheetOrder.status) }}
          </p>
        </SheetHeader>
        <div class="px-5 py-4">
          <div class="order-status-grid">
            <button
              v-for="option in statusOptions"
              :key="`sheet-${option.value}`"
              type="button"
              class="order-status-chip"
              :class="[option.tone, { selected: statusSheetOrder && statusEdits[statusSheetOrder.id] === option.value }]"
              @click="statusSheetOrder && (statusEdits[statusSheetOrder.id] = option.value)"
            >
              <span class="order-status-chip-dot" />
              <span>{{ option.label }}</span>
              <Check v-if="statusSheetOrder && statusEdits[statusSheetOrder.id] === option.value" class="order-status-chip-check" :stroke-width="2.5" />
            </button>
          </div>
          <p v-if="statusError" class="order-status-error">{{ statusError }}</p>
        </div>
        <div class="flex gap-2 border-t border-[var(--paper-line)] bg-card px-5 py-4">
          <Button variant="outline" class="h-11 flex-1" @click="closeStatusSheet">{{ t('admin.common.cancel') }}</Button>
          <Button class="h-11 flex-1" :disabled="!statusSheetOrder || !statusDirty(statusSheetOrder) || statusSavingId === statusSheetOrder.id" @click="statusSheetOrder && updateStatus(statusSheetOrder)">
            <Loader2 v-if="statusSheetOrder && statusSavingId === statusSheetOrder.id" class="mr-1 h-4 w-4 animate-spin" />
            {{ t('admin.common.save') }}
          </Button>
        </div>
      </SheetContent>
    </Sheet>

    <OrderDetailDialog
      :model-value="showDetail"
      :order="detailOrder"
      :layer="showFulfillmentModal ? 'nested' : 'base'"
      site-currency=""
      :max-refund-days="maxRefundDays"
      @update:model-value="handleDetailClose"
      @refresh="refresh"
      @open-fulfillment="handleDetailOpenFulfillment"
    />

    <OrderFulfillmentModal
      :model-value="showFulfillmentModal"
      :order="fulfillmentOrder"
      :preferred-order-id="fulfillmentPreferredOrderId"
      site-currency=""
      :parent-id="fulfillmentParentId"
      @update:model-value="handleFulfillmentClose"
      @view-detail="handleFulfillmentViewDetail"
      @success="handleFulfillmentSuccess"
    />
  </div>
</template>
