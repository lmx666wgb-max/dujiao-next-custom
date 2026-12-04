<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminOrder, AdminOrderItem } from '@/api/types'
import IdCell from '@/components/IdCell.vue'
import { Copy, Inbox, MoreHorizontal, RefreshCw, Search, SlidersHorizontal } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Sheet, SheetContent, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { copyText } from '@/utils/clipboard'
import {
  orderStatusClass,
  orderStatusLabel,
} from '@/utils/status'
import { formatDate, formatMoney, getLocalizedText, toRFC3339 } from '@/utils/format'
import { formatSkuDisplayLabel } from '@/utils/sku'
import OrderDetailDialog from './components/OrderDetailDialog.vue'
import OrderFulfillmentModal from './components/OrderFulfillmentModal.vue'
import { adminUrl } from '@/utils/adminBase'

const loading = ref(true)
const loadError = ref('')
const { refreshing, refreshList } = useListRefresh()
const orders = ref<AdminOrder[]>([])
const pagination = ref({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})
const filtersOpen = ref(false)
const lastSyncedAt = ref('')
const lastSyncedLabel = computed(() => (lastSyncedAt.value ? formatDate(lastSyncedAt.value) : '—'))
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
].filter((value) => String(value || '').trim()).length)
const advancedDraft = reactive({
  userId: '',
  userKeyword: '',
  guestEmail: '',
  productKeyword: '',
  createdFrom: '',
  createdTo: '',
})

const handleCopyOrderNo = async (orderNo: string) => {
  try { await copyText(orderNo) } catch {}
}
const statusEdits = reactive<Record<number, string>>({})
const expandedStatus = reactive<Record<number, boolean>>({})
const actionMenu = ref<number | null>(null)
const showDetail = ref(false)
const showFulfillmentModal = ref(false)
const selectedOrder = ref<AdminOrder | null>(null)
const fulfillmentParentId = ref<number | null>(null)
const maxRefundDays = ref(30)
const route = useRoute()
const { t, locale } = useI18n()
const userDetailLink = (userId: number) => adminUrl(`/users/${userId}`)

const itemSkuLabel = (item: AdminOrderItem & Record<string, unknown>) =>
  formatSkuDisplayLabel((item as any)?.sku_snapshot, locale.value)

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
    lastSyncedAt.value = new Date().toISOString()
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
  filters.userId = ''
  filters.userKeyword = ''
  filters.guestEmail = ''
  filters.productKeyword = ''
  filters.createdFrom = ''
  filters.createdTo = ''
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

const pageSizeOptions = [10, 20, 50, 100]

const changePageSize = (size: number) => {
  if (size === pagination.value.page_size) return
  pagination.value.page_size = size
  fetchOrders(1)
}

const canUpdateStatus = (order: AdminOrder) => {
  if (!order) return false
  return order.status !== 'completed' && order.status !== 'canceled' && order.status !== 'partially_refunded' && order.status !== 'refunded'
}

const toggleStatusEditor = (order: AdminOrder) => {
  expandedStatus[order.id] = !expandedStatus[order.id]
}

const updateStatus = async (order: AdminOrder) => {
  if (!canUpdateStatus(order)) return
  const status = statusEdits[order.id]
  if (!status || status === order.status) return
  await adminAPI.updateOrderStatus(order.id, { status })
  fetchOrders(pagination.value.page)
}

const markCompleted = async (order: AdminOrder) => {
  if (!order || order.status !== 'delivered') return
  await adminAPI.updateOrderStatus(order.id, { status: 'completed' })
  fetchOrders(pagination.value.page)
}

const canCreateFulfillment = (order: AdminOrder | null) => {
  if (!order) return false
  if (order.fulfillment) return false
  if (order.parent_id == null && Array.isArray(order.children) && order.children.length > 0) return false
  if (Array.isArray(order.items) && order.items.length > 0 && !order.items.every((item: AdminOrderItem) => item.fulfillment_type === 'manual')) {
    return false
  }
  return order.status === 'paid' || order.status === 'fulfilling'
}

const openDetail = (order: AdminOrder) => {
  showFulfillmentModal.value = false
  selectedOrder.value = order
  showDetail.value = true
}

const openDetailById = (orderId: number) => {
  if (!orderId || orderId <= 0) return
  showFulfillmentModal.value = false
  selectedOrder.value = { id: orderId } as AdminOrder
  showDetail.value = true
}

const openFulfillment = (order: AdminOrder, parentId?: number) => {
  showDetail.value = false
  fulfillmentParentId.value = parentId || null
  selectedOrder.value = order
  showFulfillmentModal.value = true
}

const handleDetailClose = (value: boolean) => {
  showDetail.value = value
  if (!value) {
    selectedOrder.value = null
  }
}

const handleFulfillmentClose = (value: boolean) => {
  showFulfillmentModal.value = value
  if (!value) {
    selectedOrder.value = null
    fulfillmentParentId.value = null
  }
}

const handleFulfillmentSuccess = (parentId?: number | null) => {
  showFulfillmentModal.value = false
  fulfillmentParentId.value = null
  if (parentId) {
    // Re-open detail dialog for the parent order
    selectedOrder.value = { id: parentId } as AdminOrder
    showDetail.value = true
  }
  fetchOrders(pagination.value.page)
}

const handleDetailOpenFulfillment = (order: AdminOrder, parentId?: number) => {
  openFulfillment(order, parentId)
}

const statusLabel = (status: string) => orderStatusLabel(t, status)

const statusClass = (status: string) => orderStatusClass(status)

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
    <header class="flex flex-row items-start justify-between gap-3">
      <div class="min-w-0">
        <div class="text-[10px] font-medium uppercase tracking-[0.16em] text-muted-foreground">ORDERS / FULFILLMENT</div>
        <div class="mt-1 flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <h1 class="text-2xl font-semibold tracking-tight text-foreground md:text-[28px]">{{ t('admin.orders.title') }}</h1>
          <span class="text-sm text-muted-foreground">{{ t('admin.orders.summary', { count: pagination.total }) }}</span>
        </div>
        <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.orders.lastSynced', { time: lastSyncedLabel }) }}</p>
      </div>
      <Button variant="outline" size="sm" class="paper-input h-9 shrink-0 gap-1.5 px-2.5 sm:px-3" :disabled="refreshing" @click="refresh">
        <RefreshCw class="h-3.5 w-3.5" :class="refreshing ? 'animate-spin' : ''" />
        <span class="hidden sm:inline">{{ t('admin.common.refresh') }}</span>
      </Button>
    </header>

    <div class="paper-card p-3 md:p-4">
      <div class="flex flex-col gap-2.5 lg:flex-row lg:items-center">
        <div class="relative min-w-0 flex-1 lg:max-w-sm">
          <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            v-model="filters.orderNo"
            class="paper-input h-11 pl-9 md:h-10"
            :placeholder="t('admin.orders.filterOrderNo')"
            @update:modelValue="debouncedSearch"
          />
        </div>
        <div class="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap sm:items-center">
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
            <span v-if="activeFilterCount" class="paper-accent-bg inline-flex min-w-5 items-center justify-center rounded-full px-1.5 text-[10px] leading-5">{{ activeFilterCount }}</span>
          </Button>
        </div>
      </div>
    </div>

    <div v-if="loadError" class="paper-alert bad flex items-center justify-between gap-3">
      <span>{{ loadError }}</span>
      <Button variant="outline" size="xs" @click="refresh">{{ t('admin.common.refresh') }}</Button>
    </div>

    <div class="paper-table-wrap relative hidden overflow-x-auto md:block">
      <Table class="min-w-[1040px]">
        <TableHeader class="text-[11px] uppercase tracking-[0.08em] text-muted-foreground">
          <TableRow>
            <TableHead class="px-4 py-3">{{ t('admin.orders.table.id') }}</TableHead>
            <TableHead class="min-w-[150px] px-4 py-3">{{ t('admin.orders.table.orderNo') }}</TableHead>
            <TableHead class="min-w-[180px] px-4 py-3">{{ t('admin.orders.table.items') }}</TableHead>
            <TableHead class="min-w-[170px] px-4 py-3">{{ t('admin.orders.table.user') }}</TableHead>
            <TableHead class="hidden px-4 py-3 2xl:table-cell">{{ t('admin.orders.table.ip') }}</TableHead>
            <TableHead class="px-4 py-3 text-right">{{ t('admin.orders.table.amount') }}</TableHead>
            <TableHead class="min-w-[92px] px-4 py-3">{{ t('admin.orders.table.status') }}</TableHead>
            <TableHead class="px-4 py-3 whitespace-nowrap">{{ t('admin.orders.table.createdAt') }}</TableHead>
            <TableHead class="hidden px-4 py-3 whitespace-nowrap 2xl:table-cell">{{ t('admin.orders.table.updatedAt') }}</TableHead>
            <TableHead class="sticky right-0 z-10 w-14 px-4 py-3 text-right">{{ t('admin.orders.table.action') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-[var(--paper-line)]">
          <TableRow v-if="loading">
            <TableCell :colspan="10" class="p-0">
              <TableSkeleton :columns="10" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="orders.length === 0">
            <TableCell colspan="10" class="px-4 py-12">
              <div class="flex flex-col items-center gap-3 text-center">
                <div class="paper-state-icon">
                  <Inbox class="h-5 w-5 text-muted-foreground" />
                </div>
                <p class="text-sm font-medium text-foreground">{{ t('admin.orders.empty') }}</p>
                <Button v-if="activeFilterCount" variant="outline" size="sm" @click="resetAdvancedFilters">{{ t('admin.orders.resetFilters') }}</Button>
              </div>
            </TableCell>
          </TableRow>
          <TableRow v-for="order in orders" :key="order.id">
            <TableCell class="px-4 py-3">
              <IdCell :value="order.id" />
            </TableCell>
            <TableCell class="min-w-[150px] px-4 py-3">
              <div class="flex items-center gap-1.5">
                <span class="paper-mono break-all text-xs font-medium text-foreground">{{ order.order_no }}</span>
                <button
                  type="button"
                  class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md border border-[var(--paper-line)] text-muted-foreground transition-colors hover:border-[var(--paper-line-strong)] hover:text-foreground"
                  :title="t('admin.common.copy')"
                  @click="handleCopyOrderNo(order.order_no)"
                >
                  <Copy class="h-3 w-3" />
                </button>
              </div>
            </TableCell>
            <TableCell class="min-w-[180px] px-4 py-3">
              <div v-if="order.items && order.items.length > 0" class="space-y-1.5">
                <div v-for="item in order.items" :key="item.id" class="min-w-0">
                  <div class="line-clamp-1 text-xs text-foreground">{{ getLocalizedText(item.title) || '-' }}</div>
                  <div class="mt-0.5 flex items-center gap-1.5 text-[10px] text-muted-foreground">
                    <span v-if="itemSkuLabel(item)" class="truncate">{{ itemSkuLabel(item) }}</span>
                    <span>x{{ item.quantity }}</span>
                  </div>
                </div>
              </div>
              <span v-else class="text-xs text-muted-foreground">-</span>
            </TableCell>
            <TableCell class="min-w-[170px] px-4 py-3 text-xs">
              <div v-if="order.user_id">
                <div class="break-words font-medium text-foreground">{{ order.user_display_name || '-' }}</div>
                <div class="break-all text-muted-foreground">{{ order.user_email || '-' }}</div>
                <a :href="userDetailLink(order.user_id)" target="_blank" rel="noopener" class="paper-accent mt-0.5 inline-block underline-offset-4 hover:underline">
                  #{{ order.user_id }}
                </a>
              </div>
              <div v-else class="break-all text-muted-foreground">{{ t('admin.orders.guestLabel') }}: {{ order.guest_email || '-' }}</div>
            </TableCell>
            <TableCell class="hidden px-4 py-3 text-xs text-muted-foreground 2xl:table-cell">{{ order.client_ip || '-' }}</TableCell>
            <TableCell class="paper-mono whitespace-nowrap px-4 py-3 text-right text-xs font-medium text-foreground">{{ formatMoney(order.total_amount, order.currency) }}</TableCell>
            <TableCell class="px-4 py-3">
              <span class="inline-flex whitespace-nowrap rounded-full border px-2.5 py-1 text-[11px] font-medium" :class="statusClass(order.status)">
                {{ statusLabel(order.status) }}
              </span>
            </TableCell>
            <TableCell class="whitespace-nowrap px-4 py-3 text-xs text-muted-foreground">{{ formatDate(order.created_at) }}</TableCell>
            <TableCell class="hidden whitespace-nowrap px-4 py-3 text-xs text-muted-foreground 2xl:table-cell">{{ formatDate(order.updated_at) }}</TableCell>
            <TableCell class="sticky right-0 z-10 px-4 py-3 text-right">
              <Popover :open="actionMenu === order.id" @update:open="(value) => { actionMenu = value ? order.id : null }">
                <PopoverTrigger as-child>
                  <Button size="xs" variant="ghost" class="h-8 w-8 p-0" :title="t('admin.orders.table.action')">
                    <MoreHorizontal class="h-4 w-4" />
                    <span class="sr-only">{{ t('admin.orders.table.action') }}</span>
                  </Button>
                </PopoverTrigger>
                <PopoverContent align="end" class="paper-popover w-56 border-[var(--paper-line-strong)] bg-card p-1.5 shadow-xl" :side-offset="6">
                  <div class="space-y-0.5">
                    <Button variant="ghost" size="sm" class="h-8 w-full justify-start px-2 text-xs" @click="actionMenu = null; openDetail(order)">
                      {{ t('admin.orders.view') }}
                    </Button>
                    <Button v-if="canCreateFulfillment(order)" variant="ghost" size="sm" class="h-8 w-full justify-start px-2 text-xs" @click="actionMenu = null; openFulfillment(order)">
                      {{ t('admin.orders.fulfillmentCreate') }}
                    </Button>
                    <Button v-if="order.status === 'delivered'" variant="ghost" size="sm" class="h-8 w-full justify-start px-2 text-xs" @click="actionMenu = null; markCompleted(order)">
                      {{ t('admin.orders.markCompleted') }}
                    </Button>
                  </div>
                  <div v-if="canUpdateStatus(order)" class="mt-1.5 border-t border-[var(--paper-line)] pt-2">
                    <div class="px-2 pb-1.5 text-[10px] font-semibold uppercase tracking-[0.08em] text-muted-foreground">{{ t('admin.orders.update') }}</div>
                    <div class="flex items-center gap-1.5 px-1">
                      <Select v-model="statusEdits[order.id]">
                        <SelectTrigger class="paper-input h-11 flex-1 text-xs">
                          <SelectValue :placeholder="t('admin.orders.filterStatusAll')" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="pending_payment">{{ t('order.status.pending_payment') }}</SelectItem>
                          <SelectItem value="paid">{{ t('order.status.paid') }}</SelectItem>
                          <SelectItem value="fulfilling">{{ t('order.status.fulfilling') }}</SelectItem>
                          <SelectItem value="partially_delivered">{{ t('order.status.partially_delivered') }}</SelectItem>
                          <SelectItem value="partially_refunded">{{ t('order.status.partially_refunded') }}</SelectItem>
                          <SelectItem value="delivered">{{ t('order.status.delivered') }}</SelectItem>
                          <SelectItem value="completed">{{ t('order.status.completed') }}</SelectItem>
                          <SelectItem v-if="order.status === 'pending_payment'" value="canceled">{{ t('order.status.canceled') }}</SelectItem>
                          <SelectItem value="refunded">{{ t('order.status.refunded') }}</SelectItem>
                        </SelectContent>
                      </Select>
                      <Button size="xs" variant="outline" @click="actionMenu = null; updateStatus(order)">{{ t('admin.common.save') }}</Button>
                    </div>
                  </div>
                </PopoverContent>
              </Popover>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <ListPagination
        :page="pagination.page"
        :total-page="pagination.total_page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        :page-size-options="pageSizeOptions"
        @change-page="changePage"
        @change-page-size="changePageSize"
      />
    </div>

    <div class="space-y-2.5 md:hidden">
      <template v-if="loading">
        <div v-for="index in 4" :key="`order-skeleton-${index}`" class="paper-order-card">
          <div class="paper-skeleton h-3 w-2/3" />
          <div class="paper-skeleton mt-3 h-3 w-1/2" />
          <div class="paper-skeleton mt-3 h-8 w-full" />
        </div>
      </template>
      <div v-else-if="orders.length === 0" class="paper-order-card flex flex-col items-center gap-3 px-4 py-10 text-center">
        <div class="paper-state-icon">
          <Inbox class="h-5 w-5 text-muted-foreground" />
        </div>
        <p class="text-sm font-medium text-foreground">{{ t('admin.orders.empty') }}</p>
        <Button v-if="activeFilterCount" variant="outline" size="sm" @click="resetAdvancedFilters">{{ t('admin.orders.resetFilters') }}</Button>
      </div>
      <article v-for="order in orders" :key="`mobile-order-${order.id}`" class="paper-order-card">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <div class="paper-mono truncate text-[11px] font-medium text-foreground">{{ order.order_no }}</div>
            <div class="mt-0.5 text-[10px] text-muted-foreground">{{ formatDate(order.created_at) }}</div>
          </div>
          <span class="inline-flex shrink-0 whitespace-nowrap rounded-full border px-2.5 py-1 text-[11px] font-medium" :class="statusClass(order.status)">
            {{ statusLabel(order.status) }}
          </span>
        </div>
        <div class="mt-2.5 flex items-start justify-between gap-3">
          <div class="min-w-0">
            <div class="line-clamp-1 text-xs font-medium text-foreground">
              {{ getLocalizedText(order.items?.[0]?.title) || '-' }}
              <span v-if="(order.items?.length || 0) > 1" class="text-muted-foreground">+{{ (order.items?.length || 1) - 1 }}</span>
            </div>
            <div class="mt-0.5 truncate text-[10px] text-muted-foreground">
              <template v-if="order.user_id">{{ order.user_display_name || order.user_email || `#${order.user_id}` }}</template>
              <template v-else>{{ t('admin.orders.guestLabel') }}: {{ order.guest_email || '-' }}</template>
            </div>
          </div>
          <div class="paper-mono shrink-0 text-sm font-semibold text-foreground">{{ formatMoney(order.total_amount, order.currency) }}</div>
        </div>
        <div class="mt-2.5 flex flex-wrap items-center justify-end gap-1.5 border-t border-[var(--paper-line)] pt-2">
          <Button v-if="canCreateFulfillment(order)" size="xs" variant="secondary" class="h-11 px-3" @click="openFulfillment(order)">
            {{ t('admin.orders.fulfillmentCreate') }}
          </Button>
          <Button v-if="order.status === 'delivered'" size="xs" variant="outline" class="h-11 px-3" @click="markCompleted(order)">
            {{ t('admin.orders.markCompleted') }}
          </Button>
          <Button v-if="canUpdateStatus(order)" size="xs" variant="ghost" class="h-11 px-3" @click="toggleStatusEditor(order)">
            {{ t('admin.orders.update') }}
          </Button>
          <Button size="xs" variant="outline" class="h-11 px-3" @click="openDetail(order)">
            {{ t('admin.orders.view') }}
          </Button>
        </div>
        <div v-if="canUpdateStatus(order) && expandedStatus[order.id]" class="mt-2 flex items-center gap-1.5">
          <Select v-model="statusEdits[order.id]">
            <SelectTrigger class="paper-input h-11 flex-1 text-xs">
              <SelectValue :placeholder="t('admin.orders.filterStatusAll')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="pending_payment">{{ t('order.status.pending_payment') }}</SelectItem>
              <SelectItem value="paid">{{ t('order.status.paid') }}</SelectItem>
              <SelectItem value="fulfilling">{{ t('order.status.fulfilling') }}</SelectItem>
              <SelectItem value="partially_delivered">{{ t('order.status.partially_delivered') }}</SelectItem>
              <SelectItem value="partially_refunded">{{ t('order.status.partially_refunded') }}</SelectItem>
              <SelectItem value="delivered">{{ t('order.status.delivered') }}</SelectItem>
              <SelectItem value="completed">{{ t('order.status.completed') }}</SelectItem>
              <SelectItem v-if="order.status === 'pending_payment'" value="canceled">{{ t('order.status.canceled') }}</SelectItem>
              <SelectItem value="refunded">{{ t('order.status.refunded') }}</SelectItem>
            </SelectContent>
          </Select>
          <Button size="xs" variant="outline" class="h-11 px-3" @click="updateStatus(order)">
            {{ t('admin.common.save') }}
          </Button>
        </div>
      </article>
      <div class="paper-table-wrap">
        <ListPagination
          :page="pagination.page"
          :total-page="pagination.total_page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          :page-size-options="pageSizeOptions"
          @change-page="changePage"
          @change-page-size="changePageSize"
        />
      </div>
    </div>

    <Sheet v-model:open="filtersOpen">
      <SheetContent side="right" class="flex w-[calc(100vw-1rem)] max-w-md flex-col overflow-hidden p-0 max-md:inset-y-auto max-md:bottom-0 max-md:left-0 max-md:h-[90vh] max-md:w-full max-md:max-w-none max-md:rounded-t-[26px] max-md:border-l-0 max-md:border-t sm:max-w-md [&>button]:flex [&>button]:h-8 [&>button]:w-8 [&>button]:items-center [&>button]:justify-center [&>button]:p-0">
        <div class="paper-sheet-handle shrink-0 md:hidden" />
        <SheetHeader class="shrink-0 border-b border-[var(--paper-line)] px-5 py-4 text-left">
          <SheetTitle class="text-base font-semibold">{{ t('admin.orders.advancedFilters') }}</SheetTitle>
          <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.orders.filterPanelHint') }}</p>
        </SheetHeader>
        <div class="min-h-0 flex-1 space-y-5 overflow-y-auto px-5 py-5">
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
            <Input v-model="advancedDraft.guestEmail" class="paper-input h-10" :placeholder="t('admin.orders.filterGuestEmail')" />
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

    <OrderDetailDialog
      :model-value="showDetail"
      :order="selectedOrder"
      site-currency=""
      :max-refund-days="maxRefundDays"
      @update:model-value="handleDetailClose"
      @refresh="refresh"
      @open-fulfillment="handleDetailOpenFulfillment"
    />

    <OrderFulfillmentModal
      :model-value="showFulfillmentModal"
      :order="selectedOrder"
      site-currency=""
      :parent-id="fulfillmentParentId"
      @update:model-value="handleFulfillmentClose"
      @success="handleFulfillmentSuccess"
    />
  </div>
</template>
