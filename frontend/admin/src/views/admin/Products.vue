<script setup lang="ts">
import { ref, reactive, computed, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminProduct, AdminCategory, AdminProductSKU } from '@/api/types'
import { getFirstImageUrl } from '@/utils/image'
import { formatMoney, getLocalizedText } from '@/utils/format'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { MoreHorizontal } from 'lucide-vue-next'
import { notifyError, notifySuccess } from '@/utils/notify'
import TableSkeleton from '@/components/TableSkeleton.vue'
import IdCell from '@/components/IdCell.vue'
import ListPagination from '@/components/ListPagination.vue'
import type { ListFetchOptions } from '@/composables/useListRefresh'
import { confirmAction } from '@/utils/confirm'
import ProductEditModal from './components/ProductEditModal.vue'
import { buildAdminCategoryPath, createAdminCategoryMap, createAdminCategoryChildCountMap, flattenAdminCategories, isAdminProductCategorySelectable } from '@/utils/category'
import { formatWholesaleTierScopeLabel, wholesaleTierScopeValue } from '@/utils/wholesalePricing'

const { t, locale } = useI18n()
const loading = ref(false)
const searchQuery = ref('')
const stockStatus = ref('all')
const stockSummary = ref({ need: 0, zero: 0 })
const statusFilter = ref('all')
const wholesaleStatus = ref('all')
const categoryFilter = ref('all')
const route = useRoute()
const router = useRouter()

const showModal = ref(false)
const editingProductId = ref<number | null>(null)
const duplicatingProductId = ref<number | null>(null)
const desktopActionMenu = ref<number | null>(null)
const mobileActionMenu = ref<number | null>(null)
const mobileFiltersOpen = ref(false)

const products = ref<AdminProduct[]>([])
const categories = ref<AdminCategory[]>([])
const categoryMap = ref(new Map<number, AdminCategory>())
const categoryChildCountMap = ref(new Map<number, number>())
const orderedCategories = ref<AdminCategory[]>([])
const pagination = reactive({
  page: 1,
  page_size: 15,
  total: 0,
  total_page: 0,
})

// --- Batch ---
const selectedIds = ref<Set<number>>(new Set())
const batchOperating = ref(false)
const batchCategoryId = ref('')
const batchStockDisplayMode = ref('')
const stockDisplayModes = ['exact', 'status', 'range', 'hidden']
const batchPurchaseType = ref('')
const purchaseTypes = ['member', 'guest']

const allSelected = computed(() => products.value.length > 0 && products.value.every((p) => selectedIds.value.has(p.id)))

const toggleSelectAll = () => {
  selectedIds.value = allSelected.value ? new Set() : new Set(products.value.map((p) => p.id))
}

const toggleSelect = (id: number) => {
  const next = new Set(selectedIds.value)
  next.has(id) ? next.delete(id) : next.add(id)
  selectedIds.value = next
}

const runBatch = async (ids: number[], call: (ids: number[]) => Promise<any>, resultKey: string) => {
  batchOperating.value = true
  try {
    const res = await call(ids)
    const data = res.data.data as { success_count?: number } | null
    notifySuccess(t(resultKey, { success: data?.success_count || 0, total: ids.length }))
    selectedIds.value = new Set()
    fetchProducts()
    fetchStockSummary()
  } catch (err: any) { notifyError(err?.response?.data?.message || err?.message) } finally { batchOperating.value = false }
}

const handleBatchStatus = async (isActive: boolean) => {
  const ids = Array.from(selectedIds.value)
  if (!ids.length) return
  await runBatch(ids, (ids) => adminAPI.batchUpdateProductStatus(ids, isActive), 'admin.products.batch.statusResult')
}

const handleBatchCategory = async () => {
  const ids = Array.from(selectedIds.value)
  if (!ids.length || !batchCategoryId.value) return
  await runBatch(ids, (ids) => adminAPI.batchUpdateProductCategory(ids, Number(batchCategoryId.value)), 'admin.products.batch.categoryResult')
  batchCategoryId.value = ''
}

const handleBatchStockDisplay = async () => {
  const ids = Array.from(selectedIds.value)
  if (!ids.length || !batchStockDisplayMode.value) return
  await runBatch(ids, (ids) => adminAPI.batchUpdateProductStockDisplay(ids, batchStockDisplayMode.value), 'admin.products.batch.stockDisplayResult')
  batchStockDisplayMode.value = ''
}

const handleBatchPurchaseType = async () => {
  const ids = Array.from(selectedIds.value)
  if (!ids.length || !batchPurchaseType.value) return
  await runBatch(ids, (ids) => adminAPI.batchUpdateProductPurchaseType(ids, batchPurchaseType.value), 'admin.products.batch.purchaseTypeResult')
  batchPurchaseType.value = ''
}

const handleBatchDelete = async () => {
  const ids = Array.from(selectedIds.value)
  if (!ids.length) return
  const confirmed = await confirmAction({ description: t('admin.products.batch.deleteConfirm', { count: ids.length }), confirmText: t('admin.common.delete'), variant: 'destructive' })
  if (!confirmed) return
  await runBatch(ids, adminAPI.batchDeleteProducts, 'admin.products.batch.deleteResult')
}

const siteCurrency = ref('CNY')

const formatPrice = (amount: number | string, currency: string) => {
  return formatMoney(amount, currency)
}

const formatWholesaleSummary = (product: AdminProduct) => {
  const tiers = Array.isArray(product.wholesale_prices) ? product.wholesale_prices : []
  if (!tiers.length) return ''
  return tiers
    .slice()
    .sort((a, b) => {
      const scopeA = wholesaleTierScopeValue(a)
      const scopeB = wholesaleTierScopeValue(b)
      if (scopeA !== scopeB) return scopeA.localeCompare(scopeB)
      return Number(a.min_quantity || 0) - Number(b.min_quantity || 0)
    })
    .map((tier) => {
      const scope = formatWholesaleTierScopeLabel(
        product,
        tier,
        String(locale.value || 'zh-CN'),
        t('admin.wholesalePrices.modal.skuAll'),
      )
      return `${scope} ≥${Number(tier.min_quantity || 0)} ${formatPrice(tier.unit_price, siteCurrency.value)}`
    })
    .join(' / ')
}

const toSafeInt = (value: unknown) => {
  const num = Number(value)
  if (!Number.isFinite(num)) return 0
  return Math.max(Math.floor(num), 0)
}

const toSafeStockTotal = (value: unknown) => {
  const num = Number(value)
  if (!Number.isFinite(num)) return 0
  const integer = Math.floor(num)
  if (integer === -1) return -1
  return Math.max(integer, 0)
}

const isNotifiedError = (error: unknown) => {
  return Boolean((error as { __notified?: boolean } | null)?.__notified)
}

const resolveManualStockMetrics = (product: AdminProduct) => {
  const skuRows = Array.isArray(product?.skus) ? product.skus : []
  const activeRows = skuRows.filter((item: AdminProductSKU) => Boolean(item?.is_active))
  if (!activeRows.length) {
    return {
      total: toSafeStockTotal(product?.manual_stock_total),
      locked: toSafeInt(product?.manual_stock_locked),
      sold: toSafeInt(product?.manual_stock_sold),
    }
  }

  const locked = activeRows.reduce((sum: number, item: AdminProductSKU) => sum + toSafeInt(item?.manual_stock_locked), 0)
  const sold = activeRows.reduce((sum: number, item: AdminProductSKU) => sum + toSafeInt(item?.manual_stock_sold), 0)
  if (activeRows.some((item: AdminProductSKU) => toSafeStockTotal(item?.manual_stock_total) === -1)) {
    return { total: -1, locked, sold }
  }
  const total = activeRows.reduce((sum: number, item: AdminProductSKU) => sum + toSafeStockTotal(item?.manual_stock_total), 0)
  return { total, locked, sold }
}

// 密集列表只显示一个可扫读的库存数字，详细锁定/已售留到详情弹窗。
const productStockValue = (product: AdminProduct) => {
  if (product.fulfillment_type === 'auto') return toSafeInt(product?.auto_stock_available)
  const metrics = resolveManualStockMetrics(product)
  return metrics.total
}

const productStockLabel = (product: AdminProduct) => {
  const value = productStockValue(product)
  if (value === -1) return '∞'
  if (value <= 0) return '缺货'
  if (value <= 5) return '仅剩'
  return ''
}

const productStockValueText = (product: AdminProduct) => {
  const value = productStockValue(product)
  if (value === -1) return '不限'
  return String(Math.max(value, 0))
}

const productStockText = (product: AdminProduct) => {
  const label = productStockLabel(product)
  const value = productStockValueText(product)
  return label ? `${label} ${value}` : value
}

const productSoldValue = (product: AdminProduct) => {
  if (product.fulfillment_type === 'auto') return toSafeInt(product?.auto_stock_sold)
  return resolveManualStockMetrics(product).sold
}

const productStatusText = (product: AdminProduct) =>
  product.is_active ? t('admin.products.status.active') : t('admin.products.status.inactive')

const productStatusClass = (product: AdminProduct) => (product.is_active ? 'ok' : 'mute')

const productStockClass = (product: AdminProduct) => {
  const value = productStockValue(product)
  if (value === -1) return 'mute'
  return value <= 0 ? 'bad' : value <= 5 ? 'warn' : 'ok'
}

const pad2 = (value: number) => String(value).padStart(2, '0')

const formatDenseDate = (raw?: string) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return `${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}`
}

const fetchProducts = async (options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  selectedIds.value = new Set()
  try {
    const res = await adminAPI.getProducts({
      page: pagination.page,
      page_size: pagination.page_size,
      search: searchQuery.value,
      stock_status: stockStatus.value,
      is_active: statusQueryValue(),
      wholesale: wholesaleStatus.value,
      category_id: categoryFilter.value === 'all' ? undefined : categoryFilter.value,
    })
    products.value = res.data.data || []
    if (res.data.pagination) {
      Object.assign(pagination, res.data.pagination)
    }
  } catch (err) {
    if (!options.preserveRows) products.value = []
  } finally {
    if (!options.preserveRows) loading.value = false
  }
}

const fetchStockSummary = async () => {
  try {
    const res = await adminAPI.getDashboardOverview({ range: '7d' })
    const kpi = (res.data?.data as { kpi?: { low_stock_products?: number; out_of_stock_products?: number } } | undefined)?.kpi
    const low = Number(kpi?.low_stock_products || 0)
    const out = Number(kpi?.out_of_stock_products || 0)
    stockSummary.value = { need: low + out, zero: out }
  } catch {
    stockSummary.value = { need: 0, zero: 0 }
  }
}

const showLowStock = () => {
  searchQuery.value = ''
  stockStatus.value = 'low'
  statusFilter.value = 'all'
  wholesaleStatus.value = 'all'
  categoryFilter.value = 'all'
  pagination.page = 1
  if (route.query.wholesale !== undefined) {
    router.replace({ query: { ...route.query, wholesale: undefined } })
    return
  }
  fetchProducts()
}

const fetchCategories = async () => {
  try {
    const res = await adminAPI.getCategories({ type: 'product' })
    categories.value = res.data.data || []
    categoryMap.value = createAdminCategoryMap(categories.value)
    categoryChildCountMap.value = createAdminCategoryChildCountMap(categories.value)
    orderedCategories.value = flattenAdminCategories(categories.value).map((item) => item.category)
  } catch (err) {
    categories.value = []
    categoryMap.value = new Map()
    categoryChildCountMap.value = new Map()
    orderedCategories.value = []
  }
}

const getProductCategoryLabel = (category?: AdminCategory) => {
  if (!category) return ''
  return buildAdminCategoryPath(category, categoryMap.value, (item) => getLocalizedText(item.name))
}

const categoryBadgeTones = [
  'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-300',
  'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300',
  'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300',
  'border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300',
  'border-violet-500/30 bg-violet-500/10 text-violet-700 dark:text-violet-300',
  'border-slate-400/40 bg-slate-500/10 text-slate-700 dark:text-slate-300',
]

const productCategoryBadgeClass = (category?: AdminCategory) => {
  if (!category) return categoryBadgeTones[5]
  return categoryBadgeTones[Math.abs(Number(category.id || 0)) % categoryBadgeTones.length]
}

const fetchSiteCurrency = async () => {
  try {
    const response = await adminAPI.getSettings({ key: 'site_config' })
    const data = response.data?.data as Record<string, unknown> | undefined
    const raw = String(data?.currency || 'CNY').trim().toUpperCase()
    siteCurrency.value = /^[A-Z]{3}$/.test(raw) ? raw : 'CNY'
  } catch {
    siteCurrency.value = 'CNY'
  }
}

const handleSearch = () => {
  pagination.page = 1
  fetchProducts()
}
const debouncedSearch = useDebounceFn(handleSearch, 300)

// 上架状态三态：'all' 不下发参数，'active' → is_active=1，'inactive' → is_active=0
const statusQueryValue = () => {
  if (statusFilter.value === 'active') return '1'
  if (statusFilter.value === 'inactive') return '0'
  return undefined
}

const syncWholesaleStatusFromRoute = (value: unknown) => {
  const raw = Array.isArray(value) ? value[0] : value
  const normalized = String(raw ?? '').trim().toLowerCase()
  if (['1', 'true', 'yes', 'enabled'].includes(normalized)) {
    wholesaleStatus.value = 'enabled'
  } else if (['0', 'false', 'no', 'disabled'].includes(normalized)) {
    wholesaleStatus.value = 'disabled'
  } else {
    wholesaleStatus.value = 'all'
  }
}

const wholesaleQueryValue = () => {
  if (wholesaleStatus.value === 'enabled') return '1'
  if (wholesaleStatus.value === 'disabled') return '0'
  return undefined
}

const handleWholesaleStatusChange = () => {
  pagination.page = 1
  const current = Array.isArray(route.query.wholesale) ? route.query.wholesale[0] : route.query.wholesale
  const nextWholesale = wholesaleQueryValue()
  if ((current || undefined) !== nextWholesale) {
    router.replace({ query: { ...route.query, wholesale: nextWholesale } })
    return
  }
  fetchProducts()
}

const resetFilters = () => {
  searchQuery.value = ''
  stockStatus.value = 'all'
  statusFilter.value = 'all'
  wholesaleStatus.value = 'all'
  categoryFilter.value = 'all'
  pagination.page = 1
  if (route.query.wholesale !== undefined) {
    router.replace({ query: { ...route.query, wholesale: undefined } })
  } else {
    fetchProducts({ preserveRows: true })
  }
  nextTick(() => {
    const input = document.getElementById('admin-products-search') as HTMLInputElement | null
    input?.focus()
  })
}

const changePage = (page: number) => {
  pagination.page = page
  fetchProducts()
}

const pageSizeOptions = [15, 30, 50, 100]

const changePageSize = (size: number) => {
  if (size === pagination.page_size) return
  pagination.page_size = size
  pagination.page = 1
  fetchProducts()
}

const closeActionMenus = () => {
  desktopActionMenu.value = null
  mobileActionMenu.value = null
}

const openCreateModal = () => {
  closeActionMenus()
  editingProductId.value = null
  showModal.value = true
}

const openEditById = (rawId: unknown) => {
  const id = Number(rawId)
  if (!Number.isFinite(id) || id <= 0) return
  closeActionMenus()
  editingProductId.value = id
  showModal.value = true
}

const handleModalSuccess = () => {
  fetchProducts()
  fetchStockSummary()
}

const handleDelete = async (product: AdminProduct) => {
  const confirmed = await confirmAction({ description: t('admin.products.confirmDelete', { name: getLocalizedText(product.title) }), confirmText: t('admin.common.delete'), variant: 'destructive' })
  if (!confirmed) return
  try {
    await adminAPI.deleteProduct(product.id)
    fetchProducts()
    fetchStockSummary()
  } catch (err: any) {
    if (isNotifiedError(err)) return
    notifyError(t('admin.products.errors.deleteFailed', { message: err?.message || '' }))
  }
}

const handleDuplicate = async (product: AdminProduct) => {
  if (duplicatingProductId.value !== null) return
  duplicatingProductId.value = product.id
  try {
    const res = await adminAPI.duplicateProduct(product.id)
    const duplicated = res.data.data
    notifySuccess(t('admin.products.actions.duplicateSuccess'))
    await fetchProducts({ preserveRows: true })
    fetchStockSummary()
    if (duplicated?.id) openEditById(duplicated.id)
  } catch (err: any) {
    if (isNotifiedError(err)) return
    notifyError(t('admin.products.errors.duplicateFailed', { message: err?.response?.data?.message || err?.message || '' }))
  } finally {
    duplicatingProductId.value = null
  }
}

const toggleStatus = async (product: AdminProduct) => {
  const newStatus = !product.is_active
  try {
    product.is_active = newStatus
    await adminAPI.patchProduct(product.id, { is_active: newStatus })
    fetchStockSummary()
    // 上架状态筛选生效时，该行已不满足筛选条件，需要重新拉取以免列表与筛选结果不符
    if (statusFilter.value !== 'all') fetchProducts({ preserveRows: true })
  } catch (err: any) {
    product.is_active = !newStatus
    if (isNotifiedError(err)) return
    notifyError(t('admin.products.errors.updateFailed', { message: err?.message || '' }))
  }
}

const startEditCategory = (product: AdminProduct) => {
  openEditById(product.id)
}

onMounted(() => {
  window.addEventListener('resize', closeActionMenus)
  window.addEventListener('scroll', closeActionMenus, true)
  syncWholesaleStatusFromRoute(route.query.wholesale)
  fetchProducts()
  fetchCategories()
  fetchSiteCurrency()
  fetchStockSummary()
  if (route.query.action === 'create') {
    openCreateModal()
    router.replace({ query: { ...route.query, action: undefined } })
  }
  if (route.query.product_id) {
    openEditById(route.query.product_id)
  }
})

watch(
  () => route.query.product_id,
  (value) => {
    if (value) {
      openEditById(value)
    }
  }
)

watch(
  () => route.fullPath,
  () => closeActionMenus()
)

onBeforeUnmount(() => {
  window.removeEventListener('resize', closeActionMenus)
  window.removeEventListener('scroll', closeActionMenus, true)
})

watch(
  () => route.query.wholesale,
  (value) => {
    syncWholesaleStatusFromRoute(value)
    pagination.page = 1
    fetchProducts()
  }
)
</script>

<template>
  <div class="space-y-6">
    <div class="space-y-2.5">
      <div class="flex items-center justify-between gap-3">
        <div class="min-w-0">
          <h1 class="text-ui-2xl font-semibold leading-tight">{{ t('admin.products.title') }}</h1>
          <p class="mt-1 hidden truncate text-ui-xs text-muted-foreground md:block">{{ t('admin.products.total', { count: pagination.total }) }}</p>
        </div>
        <Button class="w-auto shrink-0" @click="openCreateModal">{{ t('admin.products.create') }}</Button>
      </div>

      <button
        v-if="stockSummary.need > 0"
        type="button"
        class="stock-alert-bar"
        :title="t('admin.products.stockAlert.onlyLow')"
        @click="showLowStock"
      >
        <span class="stock-alert-icon">!</span>
        <span class="stock-alert-title">{{ t('admin.products.stockAlert.title') }}</span>
        <span class="stock-alert-need"><b>{{ stockSummary.need }}</b>{{ t('admin.products.stockAlert.needSuffix') }}</span>
        <span class="stock-alert-zero"><b>{{ stockSummary.zero }}</b>{{ t('admin.products.stockAlert.zeroSuffix') }}</span>
        <span class="stock-alert-go">{{ t('admin.products.stockAlert.onlyLow') }} →</span>
      </button>
    </div>

    <div class="rounded-xl border border-border bg-card p-3 shadow-sm">
      <div class="flex items-center gap-2 md:hidden">
        <div class="relative min-w-0 flex-1">
          <div class="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground">
            <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
          </div>
          <Input v-model="searchQuery" class="h-9 pl-9" :placeholder="t('admin.products.searchPlaceholder')" @update:modelValue="debouncedSearch" @keydown.enter="handleSearch" />
        </div>
        <Button variant="outline" size="sm" class="h-9 shrink-0 gap-1.5" @click="mobileFiltersOpen = !mobileFiltersOpen">
          <span class="text-xs">{{ mobileFiltersOpen ? '收起' : '筛选' }}</span>
        </Button>
      </div>
      <div
        class="md:flex md:flex-wrap md:items-center md:gap-3"
        :class="mobileFiltersOpen ? 'grid grid-cols-2 gap-2 pt-2' : 'hidden'"
      >
        <div class="relative col-span-2 hidden w-full md:block md:w-80">
          <div class="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground">
            <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
          </div>
          <Input
            id="admin-products-search"
            v-model="searchQuery"
            class="pl-9"
            :placeholder="t('admin.products.searchPlaceholder')"
            @update:modelValue="debouncedSearch"
            @keydown.enter="handleSearch"
          />
        </div>
        <div class="hidden w-full md:block md:w-56">
          <Select v-model="stockStatus" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.products.filters.stockStatusPlaceholder')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('admin.products.filters.stockStatusAll') }}</SelectItem>
              <SelectItem value="low">{{ t('admin.products.stockStatus.low') }}</SelectItem>
              <SelectItem value="normal">{{ t('admin.products.stockStatus.normal') }}</SelectItem>
              <SelectItem value="unlimited">{{ t('admin.products.stockStatus.unlimited') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="col-span-1 w-full md:w-56">
          <Select v-model="categoryFilter" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.products.filters.categoryPlaceholder')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('admin.products.filters.categoryAll') }}</SelectItem>
              <SelectItem
                v-for="item in flattenAdminCategories(categories).map(i => ({ ...i, selectable: isAdminProductCategorySelectable(i.category, categoryChildCountMap) }))"
                :key="item.category.id"
                :value="String(item.category.id)"
                :disabled="!item.selectable"
                :class="item.depth > 0 ? 'pl-5' : ''"
              >
                {{ buildAdminCategoryPath(item.category, categoryMap, (c) => getLocalizedText(c.name)) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="col-span-1 w-full md:w-48">
          <Select v-model="statusFilter" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.products.filters.statusPlaceholder')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('admin.products.filters.statusAll') }}</SelectItem>
              <SelectItem value="active">{{ t('admin.products.filters.statusActive') }}</SelectItem>
              <SelectItem value="inactive">{{ t('admin.products.filters.statusInactive') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="hidden w-full md:block md:w-48">
          <Select v-model="wholesaleStatus" @update:modelValue="handleWholesaleStatusChange">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.products.filters.wholesalePlaceholder')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('admin.products.filters.wholesaleAll') }}</SelectItem>
              <SelectItem value="enabled">{{ t('admin.products.filters.wholesaleEnabled') }}</SelectItem>
              <SelectItem value="disabled">{{ t('admin.products.filters.wholesaleDisabled') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <Button variant="outline" size="sm" class="hidden h-9 w-full sm:block sm:w-auto" @click="resetFilters">
          {{ t('admin.common.reset') }}
        </Button>
      </div>
    </div>

    <!-- Batch action bar -->
    <div v-if="selectedIds.size > 0" class="flex flex-wrap items-center gap-3 rounded-xl border border-primary/20 bg-primary/5 px-4 py-3">
      <span class="text-sm font-medium">{{ t('admin.products.batch.selected', { count: selectedIds.size }) }}</span>
      <div class="flex flex-wrap items-center gap-2">
        <Button size="sm" variant="outline" :disabled="batchOperating" @click="handleBatchStatus(true)">{{ t('admin.products.batch.activate') }}</Button>
        <Button size="sm" variant="outline" :disabled="batchOperating" @click="handleBatchStatus(false)">{{ t('admin.products.batch.deactivate') }}</Button>
        <div class="flex items-center gap-1">
          <Select v-model="batchCategoryId">
            <SelectTrigger class="h-8 w-[160px] text-xs"><SelectValue :placeholder="t('admin.products.batch.categoryPlaceholder')" /></SelectTrigger>
            <SelectContent>
              <SelectItem
                v-for="item in flattenAdminCategories(categories).map(i => ({ ...i, selectable: isAdminProductCategorySelectable(i.category, categoryChildCountMap) }))"
                :key="item.category.id"
                :value="String(item.category.id)"
                :disabled="!item.selectable"
                :class="item.depth > 0 ? 'pl-5' : ''"
              >
                {{ buildAdminCategoryPath(item.category, categoryMap, (c) => getLocalizedText(c.name)) }}
              </SelectItem>
            </SelectContent>
          </Select>
          <Button size="sm" variant="outline" :disabled="batchOperating || !batchCategoryId" @click="handleBatchCategory">{{ t('admin.products.batch.moveCategory') }}</Button>
        </div>
        <div class="flex items-center gap-1">
          <Select v-model="batchStockDisplayMode">
            <SelectTrigger class="h-8 w-[140px] text-xs"><SelectValue :placeholder="t('admin.products.batch.stockDisplayPlaceholder')" /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="mode in stockDisplayModes" :key="mode" :value="mode">{{ t(`admin.products.form.stockDisplayModes.${mode}`) }}</SelectItem>
            </SelectContent>
          </Select>
          <Button size="sm" variant="outline" :disabled="batchOperating || !batchStockDisplayMode" @click="handleBatchStockDisplay">{{ t('admin.products.batch.applyStockDisplay') }}</Button>
        </div>
        <div class="flex items-center gap-1">
          <Select v-model="batchPurchaseType">
            <SelectTrigger class="h-8 w-[140px] text-xs"><SelectValue :placeholder="t('admin.products.batch.purchaseTypePlaceholder')" /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="type in purchaseTypes" :key="type" :value="type">{{ t(`admin.products.purchaseType.${type}`) }}</SelectItem>
            </SelectContent>
          </Select>
          <Button size="sm" variant="outline" :disabled="batchOperating || !batchPurchaseType" @click="handleBatchPurchaseType">{{ t('admin.products.batch.applyPurchaseType') }}</Button>
        </div>
        <Button size="sm" variant="destructive-soft" :disabled="batchOperating" @click="handleBatchDelete">{{ t('admin.products.batch.delete') }}</Button>
      </div>
      <button class="ml-auto text-xs text-muted-foreground hover:text-foreground" @click="selectedIds = new Set()">{{ t('admin.products.batch.clearSelection') }}</button>
    </div>

    <div class="hidden overflow-hidden rounded-xl border border-border bg-card md:block">
      <Table :dense="false" class="min-w-[1060px] table-fixed">
        <colgroup>
          <col style="width: 48px" />
          <col />
          <col class="w-[164px] 2xl:w-[200px]" />
          <col style="width: 132px" />
          <col style="width: 112px" />
          <col style="width: 80px" />
          <col style="width: 92px" />
          <col style="width: 116px" />
          <col style="width: 104px" />
        </colgroup>
        <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
          <TableRow class="h-10">
            <TableHead class="px-2 py-2">
              <Checkbox :model-value="allSelected ? true : (selectedIds.size > 0 ? 'indeterminate' : false)" @update:model-value="toggleSelectAll" />
            </TableHead>
            <TableHead class="px-3 py-2">{{ t('admin.products.table.name') }}</TableHead>
            <TableHead class="px-3 py-2 text-center">{{ t('admin.products.table.category') }}</TableHead>
            <TableHead class="px-3 py-2 text-right">{{ t('admin.products.table.price') }}</TableHead>
            <TableHead class="px-3 py-2 text-center">库存</TableHead>
            <TableHead class="px-3 py-2 text-right">已售</TableHead>
            <TableHead class="px-3 py-2 text-center">{{ t('admin.products.table.status') }}</TableHead>
            <TableHead class="px-3 py-2 text-right">更新</TableHead>
            <TableHead class="px-3 py-2 text-right">{{ t('admin.products.table.action') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-border">
          <TableRow v-if="loading">
            <TableCell :colspan="9" class="p-0">
              <TableSkeleton :columns="9" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="products.length === 0">
            <TableCell colspan="9" class="px-6 py-10 text-center text-muted-foreground">{{ t('admin.products.empty') }}</TableCell>
          </TableRow>
          <TableRow v-for="product in products" :key="product.id" class="h-14 hover:bg-muted/30">
            <TableCell class="px-2 py-2 align-middle">
              <Checkbox :model-value="selectedIds.has(product.id)" @update:model-value="() => toggleSelect(product.id)" />
            </TableCell>
            <TableCell class="px-3 py-2 align-middle">
              <div class="flex min-w-0 items-center gap-2.5">
                <div class="flex h-8 w-8 shrink-0 items-center justify-center overflow-hidden rounded-md border border-border bg-muted/40 text-ui-xs text-muted-foreground">
                  <img v-if="getFirstImageUrl(product.images)" :src="getFirstImageUrl(product.images)" alt="" loading="lazy" class="h-full w-full object-cover" />
                  <span v-else>{{ t('admin.common.noImage') }}</span>
                </div>
                <div class="flex min-w-0 flex-1 flex-col justify-center gap-0.5">
                  <div class="flex min-w-0 items-center gap-2">
                    <span class="min-w-0 truncate text-ui-xs font-medium text-foreground" :title="getLocalizedText(product.title)">{{ getLocalizedText(product.title) }}</span>
                    <span class="shrink-0 rounded-full border border-border bg-card px-1.5 py-px text-[10px] font-medium text-muted-foreground">
                      {{ product.fulfillment_type === 'auto' ? t('admin.products.fulfillmentType.auto') : t('admin.products.fulfillmentType.manual') }}
                    </span>
                  </div>
                  <div class="flex min-w-0 items-center gap-1.5">
                    <IdCell :value="product.id" />
                    <span class="min-w-0 truncate font-mono text-[10px] text-muted-foreground" :title="product.slug">/{{ product.slug }}</span>
                  </div>
                </div>
              </div>
            </TableCell>
            <TableCell class="px-3 py-2 text-center align-middle">
              <button
                type="button"
                class="inline-flex max-w-full items-center truncate rounded-full border px-2 py-0.5 text-[11px] font-medium transition-colors hover:brightness-95"
                :class="productCategoryBadgeClass(product.category)"
                :title="t('admin.common.clickToEdit')"
                @click="startEditCategory(product)"
              >
                <span class="truncate">{{ product.category ? getProductCategoryLabel(product.category) : t('admin.products.uncategorized') }}</span>
              </button>
            </TableCell>
            <TableCell class="px-3 py-2 text-right align-middle">
              <div class="inline-flex flex-col items-end gap-0.5 whitespace-nowrap">
                <span class="font-medium tabular-nums text-foreground">{{ formatPrice(product.price_amount, siteCurrency) }}</span>
                <span v-if="formatWholesaleSummary(product)" class="inline-flex rounded-full bg-muted/70 px-1.5 py-px text-[10px] text-status-ok-fg dark:text-status-ok-fg">批</span>
              </div>
            </TableCell>
            <TableCell class="whitespace-nowrap px-3 py-2 text-center align-middle">
              <span class="stock-pill" :class="productStockClass(product)">
                <span v-if="productStockLabel(product)" class="stock-pill-label">{{ productStockLabel(product) }}</span>
                <b class="stock-pill-value">{{ productStockValueText(product) }}</b>
              </span>
            </TableCell>
            <TableCell class="whitespace-nowrap px-3 py-2 text-right align-middle tabular-nums text-muted-foreground">{{ productSoldValue(product).toLocaleString() }}</TableCell>
            <TableCell class="px-3 py-2 text-center align-middle">
              <button type="button" class="inline-flex items-center gap-1.5 text-ui-xs font-semibold" :class="product.is_active ? 'text-[var(--paper-ok)]' : 'text-[var(--paper-ink-3)]'" :title="product.is_active ? t('admin.products.status.clickToDeactivate') : t('admin.products.status.clickToActivate')" @click="toggleStatus(product)">
                <span class="state-dot" :class="product.is_active ? 'ok' : ''"></span>
                {{ productStatusText(product) }}
              </button>
            </TableCell>
            <TableCell class="whitespace-nowrap px-3 py-2 text-right align-middle tabular-nums text-muted-foreground">{{ formatDenseDate(product.updated_at) }}</TableCell>
            <TableCell class="px-3 py-2 text-right align-middle">
              <div class="flex items-center justify-end gap-1.5">
                <button type="button" class="text-ui-xs font-semibold text-[var(--paper-accent)] hover:underline" @click="openEditById(product.id)">{{ t('admin.products.actions.edit') }}</button>
                <Popover :open="desktopActionMenu === product.id" @update:open="(value) => { desktopActionMenu = value ? product.id : null; if (value) mobileActionMenu = null }">
                  <PopoverTrigger as-child>
                    <button type="button" class="touch-target inline-flex h-6 w-6 items-center justify-center rounded-md border border-[var(--paper-line)] text-muted-foreground transition-colors hover:border-[var(--paper-line-strong)] hover:text-foreground" :title="t('admin.products.table.action')">
                      <MoreHorizontal class="h-3.5 w-3.5" />
                    </button>
                  </PopoverTrigger>
                  <PopoverContent align="end" class="paper-popover w-36 p-1.5" :side-offset="5">
                    <button
                      type="button"
                      class="flex h-8 w-full items-center rounded-md px-2 text-left text-xs text-foreground hover:bg-secondary/70 disabled:cursor-not-allowed disabled:opacity-40"
                      :disabled="Boolean(product.is_mapped) || duplicatingProductId !== null"
                      @click="desktopActionMenu = null; handleDuplicate(product)"
                    >
                      {{ duplicatingProductId === product.id ? t('admin.products.actions.duplicating') : t('admin.products.actions.duplicate') }}
                    </button>
                    <button type="button" class="flex h-8 w-full items-center rounded-md px-2 text-left text-xs text-danger-fg hover:bg-danger-hover" @click="desktopActionMenu = null; handleDelete(product)">
                      {{ t('admin.products.actions.delete') }}
                    </button>
                  </PopoverContent>
                </Popover>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <div class="border-t border-[var(--paper-line)]">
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

    <div class="md:hidden">
      <div class="mobile-dense-list">
        <template v-if="loading">
          <div v-for="index in 5" :key="`product-mobile-skeleton-${index}`" class="mobile-dense-row">
            <div class="paper-skeleton h-3 w-2/3" />
            <div class="paper-skeleton mt-2 h-3 w-1/2" />
          </div>
        </template>
        <div v-else-if="products.length === 0" class="px-4 py-10 text-center text-sm text-muted-foreground">
          {{ t('admin.products.empty') }}
        </div>
        <template v-else>
          <article v-for="product in products" :key="`product-mobile-${product.id}`" class="mobile-dense-row">
          <div class="flex min-w-0 items-start gap-2.5">
            <div class="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-border bg-muted/40 text-ui-xs text-muted-foreground">
              <img v-if="getFirstImageUrl(product.images)" :src="getFirstImageUrl(product.images)" class="h-full w-full object-cover" />
              <span v-else>{{ t('admin.common.noImage') }}</span>
            </div>
            <div class="min-w-0 flex-1">
              <div class="flex min-w-0 items-center gap-2">
                <span class="mobile-dense-title min-w-0">{{ getLocalizedText(product.title) }}</span>
                <span class="mobile-dense-status" :class="productStatusClass(product)">{{ productStatusText(product) }}</span>
                <Popover :open="mobileActionMenu === product.id" @update:open="(value) => { mobileActionMenu = value ? product.id : null; if (value) desktopActionMenu = null }">
                  <PopoverTrigger as-child>
                    <button type="button" class="touch-target ml-auto flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-muted-foreground">
                      <MoreHorizontal class="h-4 w-4" />
                    </button>
                  </PopoverTrigger>
                  <PopoverContent align="end" class="paper-popover w-36 p-1.5" :side-offset="5">
                    <button type="button" class="flex h-8 w-full items-center rounded-md px-2 text-left text-xs text-foreground hover:bg-secondary/70" @click="mobileActionMenu = null; openEditById(product.id)">
                      {{ t('admin.products.actions.edit') }}
                    </button>
                    <button type="button" class="flex h-8 w-full items-center rounded-md px-2 text-left text-xs text-foreground hover:bg-secondary/70 disabled:cursor-not-allowed disabled:opacity-40" :disabled="Boolean(product.is_mapped) || duplicatingProductId !== null" @click="mobileActionMenu = null; handleDuplicate(product)">
                      {{ duplicatingProductId === product.id ? t('admin.products.actions.duplicating') : t('admin.products.actions.duplicate') }}
                    </button>
                    <button type="button" class="flex h-8 w-full items-center rounded-md px-2 text-left text-xs text-danger-fg hover:bg-danger-hover" @click="mobileActionMenu = null; handleDelete(product)">
                      {{ t('admin.products.actions.delete') }}
                    </button>
                  </PopoverContent>
                </Popover>
              </div>
              <div class="mt-1 flex min-w-0 items-center justify-between gap-2">
                <div class="flex min-w-0 items-center gap-1.5">
                  <IdCell :value="product.id" />
                  <span class="min-w-0 truncate font-mono text-[10px] text-muted-foreground">{{ product.slug }}</span>
                </div>
                <span class="mobile-dense-money shrink-0">{{ formatPrice(product.price_amount, siteCurrency) }}</span>
              </div>
              <div class="mt-1 flex min-w-0 items-center gap-1.5">
                <span class="inline-flex max-w-[40%] items-center truncate rounded-full border px-1.5 py-px text-[10px] font-medium" :class="productCategoryBadgeClass(product.category)">
                  <span class="truncate">{{ product.category ? getProductCategoryLabel(product.category) : t('admin.products.uncategorized') }}</span>
                </span>
                <span class="shrink-0 rounded-full border border-border bg-muted/40 px-1.5 py-px text-[10px] text-muted-foreground">
                  {{ product.fulfillment_type === 'auto' ? t('admin.products.fulfillmentType.auto') : t('admin.products.fulfillmentType.manual') }}
                </span>
                <span class="mobile-dense-meta shrink-0 whitespace-nowrap">库存 <span class="mobile-stock-pill" :class="productStockClass(product)">{{ productStockText(product) }}</span></span>
                <span class="mobile-dense-meta shrink-0">已售 {{ productSoldValue(product) }}</span>
              </div>
            </div>
          </div>
        </article>
        </template>
      </div>
      <div class="mt-2 overflow-hidden rounded-xl border border-border bg-card">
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

    <ProductEditModal
      v-model="showModal"
      :product-id="editingProductId"
      :categories="orderedCategories"
      :site-currency="siteCurrency"
      :supported-locales="['zh-CN', 'zh-TW', 'en-US']"
      @success="handleModalSuccess"
    />
  </div>
</template>
