<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import {
  AlertTriangle,
  ChevronLeft,
  CircleHelp,
  Package,
  Plus,
  RefreshCw,
  Save,
  Search,
  Trash2,
  X,
} from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import type { AdminMemberLevel, AdminProduct, AdminProductSKU, AdminUser, AdminUserProductPrice } from '@/api/types'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Sheet, SheetContent, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { formatMoney, getLocalizedText } from '@/utils/format'
import { notifyError, notifySuccess } from '@/utils/notify'
import { confirmAction } from '@/utils/confirm'
import { formatWholesaleSkuLabel, listActiveWholesaleSkus } from '@/utils/wholesalePricing'

interface PriceDraft {
  key: string
  id?: number
  product_id: number
  sku_id: number
  product_name: string
  sku_label: string
  base_amount: number | null
  member_amount: number | null
  price: string
  saved_price: number | null
  is_new: boolean
}

interface BatchPreviewItem {
  key: string
  existing_key?: string
  product_id: number
  sku_id: number
  product_name: string
  sku_label: string
  base_amount: number | null
  member_amount: number | null
  price: number
  state: 'new' | 'update'
}

const { t, locale } = useI18n()

const siteCurrency = ref('CNY')
const formatPrice = (amount: number | string | null | undefined) => {
  if (amount === null || amount === undefined || amount === '') return '-'
  return formatMoney(amount, siteCurrency.value)
}
const round2 = (value: number) => Math.round((value + Number.EPSILON) * 100) / 100
const priceInput = (value: number) => String(round2(value))
const productName = (product?: AdminProduct | null) =>
  product ? getLocalizedText(product.title || {}) || `#${product.id}` : '-'

// --- 会员等级与用户 ---
const memberLevels = ref<AdminMemberLevel[]>([])
const userKeyword = ref('')
const userResults = ref<AdminUser[]>([])
const userSearching = ref(false)
const selectedUser = ref<AdminUser | null>(null)

const loadMemberLevels = async () => {
  try {
    const res = await adminAPI.getMemberLevels({ page: 1, page_size: 100 })
    memberLevels.value = res.data.data || []
  } catch {
    memberLevels.value = []
  }
}

const selectedLevel = computed(() => {
  if (!selectedUser.value) return null
  return (
    memberLevels.value.find((level) => level.id === selectedUser.value?.member_level_id) ||
    memberLevels.value.find((level) => level.is_default) ||
    null
  )
})
const memberRate = computed(() => {
  const rate = Number(selectedLevel.value?.discount_rate ?? 100)
  return rate > 0 && rate <= 100 ? rate : 100
})
const selectedLevelLabel = computed(() =>
  selectedLevel.value ? getLocalizedText(selectedLevel.value.name || {}) || `#${selectedLevel.value.id}` : '—',
)
const selectedUserWallet = computed(() => formatPrice(selectedUser.value?.wallet_balance ?? 0))

const searchUsers = async () => {
  const keyword = userKeyword.value.trim()
  if (!keyword) {
    userResults.value = []
    return
  }
  userSearching.value = true
  try {
    const res = await adminAPI.getUsers({ page: 1, page_size: 8, keyword })
    userResults.value = res.data.data || []
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message)
    userResults.value = []
  } finally {
    userSearching.value = false
  }
}
const debouncedSearchUsers = useDebounceFn(searchUsers, 300)

const userLabel = (user: AdminUser) => `#${user.id} ${user.email}${user.display_name ? ` (${user.display_name})` : ''}`

const pickUser = (user: AdminUser) => {
  selectedUser.value = user
  userKeyword.value = ''
  userResults.value = []
  newRows.value = []
  rows.value = []
  selectedKeys.value = []
  pagination.page = 1
  fetchPrices()
}

const clearUser = () => {
  selectedUser.value = null
  prices.value = []
  rows.value = []
  newRows.value = []
  selectedKeys.value = []
  pagination.total = 0
}

// --- 专属价矩阵 ---
const loading = ref(false)
const prices = ref<AdminUserProductPrice[]>([])
const rows = ref<PriceDraft[]>([])
const newRows = ref<PriceDraft[]>([])
const searchKeyword = ref('')
const listFilter = ref<'all' | 'set' | 'unset'>('all')
const selectedKeys = ref<string[]>([])
const pagination = reactive({ page: 1, page_size: 20, total: 0, total_page: 0 })
const pageSizeOptions = [10, 20, 50, 100]

const memberAmount = (base: number | null) => (base === null ? null : round2(base * (memberRate.value / 100)))

const mapRow = (row: AdminUserProductPrice): PriceDraft => {
  const base = Number(row.sku_id ? row.sku_price_amount : row.product_price_amount)
  const saved = Number(row.price_amount)
  return {
    key: `row-${row.id}`,
    id: row.id,
    product_id: row.product_id,
    sku_id: row.sku_id,
    product_name: getLocalizedText(row.product_title || {}) || `#${row.product_id}`,
    sku_label: row.sku_id
      ? row.sku_code || row.sku_spec_values
        ? formatWholesaleSkuLabel(
            { id: row.sku_id, sku_code: row.sku_code, spec_values: row.sku_spec_values },
            String(locale.value || 'zh-CN'),
          )
        : `#${row.sku_id}`
      : t('admin.userPrices.skuAll'),
    base_amount: Number.isFinite(base) ? base : null,
    member_amount: Number.isFinite(base) ? memberAmount(base) : null,
    price: priceInput(saved),
    saved_price: Number.isFinite(saved) ? saved : null,
    is_new: false,
  }
}

const fetchPrices = async () => {
  if (!selectedUser.value) return
  loading.value = true
  try {
    const res = await adminAPI.getUserProductPrices({
      user_id: selectedUser.value.id,
      page: pagination.page,
      page_size: pagination.page_size,
    })
    prices.value = res.data.data || []
    rows.value = prices.value.map(mapRow)
    if (res.data.pagination) Object.assign(pagination, res.data.pagination)
    selectedKeys.value = []
  } catch {
    prices.value = []
    rows.value = []
  } finally {
    loading.value = false
  }
}

const changePage = (page: number) => {
  if (page < 1 || page > pagination.total_page) return
  pagination.page = page
  fetchPrices()
}

const changePageSize = (size: number) => {
  if (size === pagination.page_size) return
  pagination.page_size = size
  pagination.page = 1
  fetchPrices()
}

const allRows = computed(() => [...newRows.value, ...rows.value])
const filteredRows = computed(() => {
  const keyword = searchKeyword.value.trim().toLowerCase()
  return allRows.value.filter((row) => {
    if (listFilter.value === 'set' && row.is_new) return false
    if (listFilter.value === 'unset' && !row.is_new) return false
    if (!keyword) return true
    return `${row.product_name} ${row.sku_label} #${row.product_id}`.toLowerCase().includes(keyword)
  })
})
const dirtyRows = computed(() => allRows.value.filter(isRowDirty))
const dirtyCount = computed(() => dirtyRows.value.length)
const highPriceCount = computed(() => dirtyRows.value.filter(isPriceHigh).length)

function isRowDirty(row: PriceDraft) {
  if (row.is_new) return true
  const raw = String(row.price ?? '').trim()
  if (!raw) return row.saved_price !== null
  return Number(raw) !== row.saved_price
}

function isPriceHigh(row: PriceDraft) {
  const value = Number(row.price)
  return Number.isFinite(value) && row.base_amount !== null && value > row.base_amount
}

const isProductConfigured = (productId: number) => allRows.value.some((row) => row.product_id === productId)

const findDraft = (productId: number, skuId: number) =>
  allRows.value.find((row) => row.product_id === productId && row.sku_id === skuId)

const toggleRow = (key: string) => {
  selectedKeys.value = selectedKeys.value.includes(key)
    ? selectedKeys.value.filter((item) => item !== key)
    : [...selectedKeys.value, key]
}
const allVisibleSelected = computed(
  () => filteredRows.value.length > 0 && filteredRows.value.every((row) => selectedKeys.value.includes(row.key)),
)
const toggleAllVisible = () => {
  selectedKeys.value = allVisibleSelected.value ? [] : filteredRows.value.map((row) => row.key)
}

const removeRow = async (row: PriceDraft) => {
  if (row.is_new) {
    newRows.value = newRows.value.filter((item) => item.key !== row.key)
    return
  }
  const confirmed = await confirmAction({
    description: t('admin.userPrices.confirmDelete'),
    confirmText: t('admin.common.delete'),
    variant: 'destructive',
  })
  if (!confirmed) return
  try {
    await adminAPI.deleteUserProductPrice(row.id!)
    notifySuccess(t('admin.userPrices.deleteSuccess'))
    await fetchPrices()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message)
  }
}

const bulkRemove = async () => {
  const chosen = allRows.value.filter((row) => selectedKeys.value.includes(row.key))
  if (!chosen.length) return
  const confirmed = await confirmAction({
    description: t('admin.userPrices.bulkDeleteConfirm', { count: chosen.length }),
    confirmText: t('admin.common.delete'),
    variant: 'destructive',
  })
  if (!confirmed) return
  const newKeys = chosen.filter((row) => row.is_new).map((row) => row.key)
  newRows.value = newRows.value.filter((row) => !newKeys.includes(row.key))
  const savedRows = chosen.filter((row) => !row.is_new)
  try {
    await Promise.all(savedRows.map((row) => adminAPI.deleteUserProductPrice(row.id!)))
    notifySuccess(t('admin.userPrices.deleteSuccess'))
    selectedKeys.value = []
    await fetchPrices()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message)
  }
}

const saveChanges = async () => {
  if (!selectedUser.value || submitting.value) return
  const toSave: { user_id: number; product_id: number; sku_id: number; price_amount: number }[] = []
  const toDelete: PriceDraft[] = []
  const blankNewKeys: string[] = []
  for (const row of dirtyRows.value) {
    const raw = String(row.price ?? '').trim()
    if (!raw) {
      if (row.is_new) blankNewKeys.push(row.key)
      else toDelete.push(row)
      continue
    }
    const value = Number(raw)
    if (!Number.isFinite(value) || value <= 0) {
      notifyError(t('admin.userPrices.errors.invalidPriceNamed', { name: row.product_name }))
      return
    }
    if (Math.abs(value * 100 - Math.round(value * 100)) > 1e-6) {
      notifyError(t('admin.userPrices.errors.priceDecimals', { name: row.product_name }))
      return
    }
    toSave.push({
      user_id: selectedUser.value.id,
      product_id: row.product_id,
      sku_id: row.sku_id,
      price_amount: round2(value),
    })
  }
  const high = dirtyRows.value.filter((row) => String(row.price ?? '').trim() && isPriceHigh(row))
  if (high.length) {
    const confirmed = await confirmAction({
      description: t('admin.userPrices.highPriceConfirm', { count: high.length }),
      confirmText: t('admin.userPrices.save'),
    })
    if (!confirmed) return
  }
  submitting.value = true
  try {
    // 一次保存只发一个批量请求；清空已有价格的行走删除。
    if (toSave.length) {
      await adminAPI.batchUpsertUserProductPrices({ prices: toSave })
    }
    if (toDelete.length) {
      await Promise.all(toDelete.map((row) => adminAPI.deleteUserProductPrice(row.id!)))
    }
    if (blankNewKeys.length) {
      newRows.value = newRows.value.filter((row) => !blankNewKeys.includes(row.key))
    }
    notifySuccess(t('admin.userPrices.saveSuccess'))
    newRows.value = []
    selectedKeys.value = []
    await fetchPrices()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message)
  } finally {
    submitting.value = false
  }
}

// --- 批量添加抽屉 ---
const showBatch = ref(false)
const batchStep = ref<'select' | 'preview'>('select')
const batchKeyword = ref('')
const batchResults = ref<AdminProduct[]>([])
const batchSearching = ref(false)
const batchFilter = ref<'all' | 'unset'>('all')
const batchSelected = ref<number[]>([])
const batchProducts = reactive<Record<number, AdminProduct>>({})
const batchSkuIds = reactive<Record<number, number[]>>({})
const batchSkuMode = ref<'all' | 'specific'>('all')
const batchStrategy = ref<'fixed' | 'basePercent' | 'memberPercent' | 'member'>('member')
const batchValue = ref<number | string>('')
const batchPreview = ref<BatchPreviewItem[]>([])

const batchVisibleResults = computed(() =>
  batchFilter.value === 'unset'
    ? batchResults.value.filter((product) => !isProductConfigured(product.id))
    : batchResults.value,
)
const selectedBatchProducts = computed(() =>
  batchSelected.value
    .map((id) => batchProducts[id] || batchResults.value.find((product) => product.id === id))
    .filter((product): product is AdminProduct => Boolean(product)),
)
const allBatchVisibleSelected = computed(
  () =>
    batchVisibleResults.value.length > 0 &&
    batchVisibleResults.value.every((product) => batchSelected.value.includes(product.id)),
)
const batchPreviewHighCount = computed(
  () => batchPreview.value.filter((item) => item.base_amount !== null && item.price > item.base_amount).length,
)

const searchBatchProducts = async () => {
  batchSearching.value = true
  try {
    const res = await adminAPI.getProducts({
      page: 1,
      page_size: 20,
      search: batchKeyword.value.trim() || undefined,
    })
    batchResults.value = res.data.data || []
    for (const product of batchResults.value) {
      if (product.skus) batchProducts[product.id] = product
    }
  } catch {
    batchResults.value = []
  } finally {
    batchSearching.value = false
  }
}
const debouncedBatchSearch = useDebounceFn(searchBatchProducts, 300)

const ensureProduct = async (product: AdminProduct) => {
  if (batchProducts[product.id]?.skus) return batchProducts[product.id]
  if (product.skus) {
    batchProducts[product.id] = product
    return product
  }
  try {
    const res = await adminAPI.getProduct(product.id)
    const full = (res.data.data as AdminProduct) || product
    batchProducts[product.id] = full
    return full
  } catch {
    batchProducts[product.id] = product
    return product
  }
}

const toggleBatchProduct = async (product: AdminProduct) => {
  if (batchSelected.value.includes(product.id)) {
    batchSelected.value = batchSelected.value.filter((id) => id !== product.id)
    return
  }
  batchSelected.value = [...batchSelected.value, product.id]
  await ensureProduct(product)
}

const toggleAllBatchVisible = async () => {
  if (allBatchVisibleSelected.value) {
    const visibleIds = batchVisibleResults.value.map((product) => product.id)
    batchSelected.value = batchSelected.value.filter((id) => !visibleIds.includes(id))
    return
  }
  const missing = batchVisibleResults.value.filter((product) => !batchSelected.value.includes(product.id))
  batchSelected.value = [...batchSelected.value, ...missing.map((product) => product.id)]
  await Promise.all(missing.map((product) => ensureProduct(product)))
}

const activeSkusOf = (product?: AdminProduct | null): AdminProductSKU[] =>
  product ? (listActiveWholesaleSkus(product) as AdminProductSKU[]) : []

const skuChecked = (productId: number, skuId: number) =>
  (batchSkuIds[productId] || []).includes(skuId)
const toggleSku = (productId: number, skuId: number) => {
  const current = batchSkuIds[productId] || []
  batchSkuIds[productId] = current.includes(skuId)
    ? current.filter((id) => id !== skuId)
    : [...current, skuId]
}
const allSkusChecked = (product: AdminProduct) => {
  const skus = activeSkusOf(product)
  return skus.length > 0 && skus.every((sku) => skuChecked(product.id, sku.id))
}
const toggleAllSkus = (product: AdminProduct) => {
  batchSkuIds[product.id] = allSkusChecked(product) ? [] : activeSkusOf(product).map((sku) => sku.id)
}

const openBatch = () => {
  showBatch.value = true
  batchStep.value = 'select'
  batchKeyword.value = ''
  batchResults.value = []
  batchSelected.value = []
  batchFilter.value = 'all'
  batchSkuMode.value = 'all'
  batchStrategy.value = 'member'
  batchValue.value = ''
  batchPreview.value = []
  for (const key of Object.keys(batchProducts)) delete batchProducts[Number(key)]
  for (const key of Object.keys(batchSkuIds)) delete batchSkuIds[Number(key)]
  searchBatchProducts()
}

const resolveBatchPrice = (base: number | null, member: number | null) => {
  if (base === null) return NaN
  if (batchStrategy.value === 'fixed') return Number(batchValue.value)
  if (batchStrategy.value === 'basePercent') return base * (Number(batchValue.value) / 100)
  if (batchStrategy.value === 'memberPercent') return (member ?? base) * (Number(batchValue.value) / 100)
  return member ?? base
}

const buildBatchPreview = () => {
  if (!batchSelected.value.length) {
    notifyError(t('admin.userPrices.batch.errors.noProducts'))
    return
  }
  if (batchStrategy.value !== 'member') {
    const value = Number(batchValue.value)
    if (!Number.isFinite(value) || value <= 0) {
      notifyError(t('admin.userPrices.batch.errors.invalidValue'))
      return
    }
    if (batchStrategy.value !== 'fixed' && value > 100) {
      notifyError(t('admin.userPrices.batch.errors.invalidPercent'))
      return
    }
  }
  if (batchSkuMode.value === 'specific') {
    const missing = selectedBatchProducts.value.find((product) => !(batchSkuIds[product.id] || []).length)
    if (missing) {
      notifyError(t('admin.userPrices.batch.errors.noSku', { name: productName(missing) }))
      return
    }
  }
  const items = new Map<string, BatchPreviewItem>()
  for (const product of selectedBatchProducts.value) {
    const scopes =
      batchSkuMode.value === 'specific'
        ? activeSkusOf(product)
            .filter((sku) => skuChecked(product.id, sku.id))
            .map((sku) => ({
              sku_id: sku.id,
              sku_label: formatWholesaleSkuLabel(sku, String(locale.value || 'zh-CN')),
              base: Number(sku.price_amount),
            }))
        : [{ sku_id: 0, sku_label: t('admin.userPrices.skuAll'), base: Number(product.price_amount) }]
    for (const scope of scopes) {
      const base = Number.isFinite(scope.base) ? scope.base : null
      const member = memberAmount(base)
      const price = round2(resolveBatchPrice(base, member))
      if (!Number.isFinite(price) || price <= 0) {
        notifyError(t('admin.userPrices.errors.invalidPriceNamed', { name: `${productName(product)} · ${scope.sku_label}` }))
        return
      }
      const existing = findDraft(product.id, scope.sku_id)
      const key = `${product.id}:${scope.sku_id}`
      items.set(key, {
        key,
        existing_key: existing?.key,
        product_id: product.id,
        sku_id: scope.sku_id,
        product_name: productName(product),
        sku_label: scope.sku_label,
        base_amount: base,
        member_amount: member,
        price,
        state: existing && !existing.is_new ? 'update' : 'new',
      })
    }
  }
  batchPreview.value = [...items.values()]
  if (!batchPreview.value.length) {
    notifyError(t('admin.userPrices.batch.errors.noProducts'))
    return
  }
  batchStep.value = 'preview'
}

const confirmBatch = () => {
  let added = 0
  let updated = 0
  for (const item of batchPreview.value) {
    const existing =
      (item.existing_key ? allRows.value.find((row) => row.key === item.existing_key) : undefined) ||
      findDraft(item.product_id, item.sku_id)
    if (existing) {
      existing.price = priceInput(item.price)
      updated += 1
      continue
    }
    newRows.value.push({
      key: `new:${item.product_id}:${item.sku_id}`,
      product_id: item.product_id,
      sku_id: item.sku_id,
      product_name: item.product_name,
      sku_label: item.sku_label,
      base_amount: item.base_amount,
      member_amount: item.member_amount,
      price: priceInput(item.price),
      saved_price: null,
      is_new: true,
    })
    added += 1
  }
  showBatch.value = false
  batchStep.value = 'select'
  notifySuccess(t('admin.userPrices.batch.added', { added, updated }))
}

const fetchSiteCurrency = async () => {
  try {
    const res = await adminAPI.getSettings({ key: 'site_config' })
    const raw = String((res.data?.data as Record<string, unknown> | undefined)?.currency || 'CNY').trim().toUpperCase()
    siteCurrency.value = /^[A-Z]{3}$/.test(raw) ? raw : 'CNY'
  } catch {
    siteCurrency.value = 'CNY'
  }
}

onMounted(() => {
  fetchSiteCurrency()
  loadMemberLevels()
})

const submitting = ref(false)
const ruleKeys = ['admin.userPrices.ruleExclusive', 'admin.userPrices.ruleLowerOnly', 'admin.userPrices.ruleSkuFirst']
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 class="text-2xl font-semibold">{{ t('admin.userPrices.title') }}</h1>
        <p class="mt-1 text-sm text-muted-foreground">{{ t('admin.userPrices.subtitle') }}</p>
      </div>
      <Button v-if="selectedUser" variant="outline" size="sm" @click="openBatch">
        <Plus class="mr-1 h-4 w-4" />{{ t('admin.userPrices.batch.open') }}
      </Button>
    </div>

    <div class="grid gap-5 lg:grid-cols-[300px_minmax(0,1fr)] lg:items-start">
      <!-- 左侧：用户 -->
      <aside class="space-y-4 lg:sticky lg:top-5">
        <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
          <div class="mb-2 text-sm font-medium">{{ t('admin.userPrices.selectUser') }}</div>
          <div v-if="selectedUser" class="space-y-3">
            <div class="flex items-start gap-3">
              <div class="grid h-10 w-10 shrink-0 place-items-center rounded-xl bg-primary/10 text-sm font-bold text-primary">
                {{ (selectedUser.display_name || selectedUser.email || '?').slice(0, 1).toUpperCase() }}
              </div>
              <div class="min-w-0">
                <div class="break-words text-sm font-semibold">{{ selectedUser.display_name || selectedUser.email }}</div>
                <div class="break-all text-xs text-muted-foreground">{{ selectedUser.email }}</div>
              </div>
            </div>
            <div class="flex flex-wrap gap-1.5">
              <Badge variant="info">#{{ selectedUser.id }}</Badge>
              <Badge variant="neutral">{{ selectedLevelLabel }}</Badge>
              <Badge variant="success">{{ selectedUserWallet }}</Badge>
            </div>
            <Button size="sm" variant="outline" class="w-full" @click="clearUser">
              <X class="mr-1 h-3.5 w-3.5" />{{ t('admin.userPrices.changeUser') }}
            </Button>
          </div>
          <div v-else class="relative">
            <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              v-model="userKeyword"
              class="pl-9"
              :placeholder="t('admin.userPrices.userSearchPlaceholder')"
              @input="debouncedSearchUsers"
              @keyup.enter="searchUsers"
            />
            <div v-if="userResults.length" class="absolute z-10 mt-1 w-full overflow-hidden rounded-lg border border-border bg-popover shadow-md">
              <button
                v-for="user in userResults"
                :key="user.id"
                type="button"
                class="block w-full px-4 py-2 text-left text-sm hover:bg-muted"
                @click="pickUser(user)"
              >
                {{ userLabel(user) }}
              </button>
            </div>
            <div v-else-if="userKeyword.trim() && !userSearching" class="mt-1 text-xs text-muted-foreground">
              {{ t('admin.userPrices.userNotFound') }}
            </div>
          </div>
        </div>

        <div class="rounded-xl border border-status-info-border bg-status-info-bg p-4 text-status-info-fg">
          <div class="flex items-start gap-2">
            <CircleHelp class="mt-0.5 h-4 w-4 shrink-0" />
            <div class="min-w-0">
              <div class="text-xs font-medium">{{ t('admin.userPrices.ruleTitle') }}</div>
              <ul class="mt-1.5 space-y-1 text-[11.5px] leading-5">
                <li v-for="key in ruleKeys" :key="key">{{ t(key) }}</li>
              </ul>
            </div>
          </div>
        </div>
      </aside>

      <!-- 右侧：专属价列表 -->
      <section v-if="selectedUser" class="min-w-0 space-y-3">
        <div class="flex flex-wrap items-center gap-2">
          <div class="flex rounded-lg border border-border bg-muted/30 p-1">
            <button
              v-for="filter in [
                { key: 'all', label: t('admin.userPrices.filters.all') },
                { key: 'set', label: t('admin.userPrices.filters.set') },
                { key: 'unset', label: t('admin.userPrices.filters.unset') },
              ]"
              :key="filter.key"
              type="button"
              class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
              :class="listFilter === filter.key ? 'bg-card text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
              @click="listFilter = filter.key as 'all' | 'set' | 'unset'"
            >
              {{ filter.label }}
            </button>
          </div>
          <div class="relative min-w-[180px] flex-1 sm:max-w-xs">
            <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input v-model="searchKeyword" class="h-9 pl-9" :placeholder="t('admin.userPrices.searchRows')" />
          </div>
          <Button variant="outline" size="sm" :disabled="loading" @click="fetchPrices">
            <RefreshCw class="mr-1 h-4 w-4" :class="{ 'animate-spin': loading }" />{{ t('admin.common.refresh') }}
          </Button>
          <Button v-if="selectedKeys.length" variant="destructive-soft" size="sm" @click="bulkRemove">
            <Trash2 class="mr-1 h-4 w-4" />{{ t('admin.userPrices.bulkDelete', { count: selectedKeys.length }) }}
          </Button>
        </div>

        <div class="flex items-center justify-between gap-3 text-xs text-muted-foreground">
          <span>{{ t('admin.userPrices.matrixHint') }}</span>
          <span v-if="dirtyCount" class="font-medium text-status-warn-fg">{{ t('admin.userPrices.unsavedCount', { count: dirtyCount }) }}</span>
        </div>

        <div class="overflow-x-auto rounded-xl border border-border bg-card">
          <Table :dense="false" class="min-w-[980px] table-fixed">
            <TableHeader class="border-b border-border bg-muted/40 text-xs text-muted-foreground">
              <TableRow>
                <TableHead class="w-10 px-3 py-3">
                  <Checkbox
                    :model-value="allVisibleSelected"
                    :aria-label="t('admin.userPrices.selectAll')"
                    @update:model-value="toggleAllVisible"
                  />
                </TableHead>
                <TableHead class="w-[300px] px-4 py-3">{{ t('admin.userPrices.table.product') }}</TableHead>
                <TableHead class="w-[180px] px-4 py-3">{{ t('admin.userPrices.table.sku') }}</TableHead>
                <TableHead class="w-[110px] px-4 py-3 text-right">{{ t('admin.userPrices.table.basePrice') }}</TableHead>
                <TableHead class="w-[110px] px-4 py-3 text-right">{{ t('admin.userPrices.table.memberPrice') }}</TableHead>
                <TableHead class="w-[160px] px-4 py-3 text-right">{{ t('admin.userPrices.table.userPrice') }}</TableHead>
                <TableHead class="w-[96px] px-4 py-3 text-right">{{ t('admin.userPrices.table.action') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody class="divide-y divide-border">
              <TableRow v-if="loading">
                <TableCell :colspan="7" class="p-0"><TableSkeleton :columns="7" :rows="4" /></TableCell>
              </TableRow>
              <TableRow v-else-if="filteredRows.length === 0">
                <TableCell colspan="7" class="px-6 py-10 text-center text-muted-foreground">
                  {{ listFilter === 'unset' ? t('admin.userPrices.emptyUnset') : t('admin.userPrices.empty') }}
                </TableCell>
              </TableRow>
              <TableRow
                v-for="row in filteredRows"
                v-else
                :key="row.key"
                class="hover:bg-muted/30"
                :class="{ 'bg-primary/[0.03]': row.is_new }"
              >
                <TableCell class="px-3 py-3">
                  <Checkbox
                    :model-value="selectedKeys.includes(row.key)"
                    :aria-label="t('admin.userPrices.selectRow')"
                    @update:model-value="toggleRow(row.key)"
                  />
                </TableCell>
                <TableCell class="px-4 py-3">
                  <div class="flex min-w-0 items-center gap-2">
                    <span class="truncate font-medium" :title="row.product_name">{{ row.product_name }}</span>
                    <Badge v-if="row.is_new" variant="info" class="shrink-0">{{ t('admin.userPrices.statusNew') }}</Badge>
                    <Badge v-else-if="isRowDirty(row)" variant="warning" class="shrink-0">{{ t('admin.userPrices.statusDirty') }}</Badge>
                  </div>
                  <div class="font-mono text-xs text-muted-foreground">#{{ row.product_id }}</div>
                </TableCell>
                <TableCell class="px-4 py-3">
                  <div class="truncate text-sm" :title="row.sku_label">{{ row.sku_label }}</div>
                </TableCell>
                <TableCell class="px-4 py-3 text-right font-mono text-sm text-muted-foreground">{{ formatPrice(row.base_amount) }}</TableCell>
                <TableCell class="px-4 py-3 text-right font-mono text-sm text-muted-foreground">{{ formatPrice(row.member_amount) }}</TableCell>
                <TableCell class="px-4 py-3">
                  <div class="flex items-center justify-end gap-1.5">
                    <AlertTriangle v-if="isPriceHigh(row)" class="h-3.5 w-3.5 shrink-0 text-status-warn-fg" :title="t('admin.userPrices.highPriceHint')" />
                    <Input
                      :model-value="row.price"
                      type="number"
                      min="0"
                      step="0.01"
                      class="h-8 w-28 text-right font-mono"
                      :aria-label="t('admin.userPrices.table.userPrice')"
                      :placeholder="t('admin.userPrices.pricePlaceholder')"
                      @update:model-value="row.price = String($event ?? '')"
                    />
                  </div>
                </TableCell>
                <TableCell class="px-4 py-3 text-right">
                  <Button size="sm" variant="ghost" @click="removeRow(row)">
                    <Trash2 class="mr-1 h-3.5 w-3.5" />{{ t('admin.common.delete') }}
                  </Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <ListPagination
            v-if="listFilter === 'all'"
            :page="pagination.page"
            :total-page="pagination.total_page"
            :total="pagination.total"
            :page-size="pagination.page_size"
            :page-size-options="pageSizeOptions"
            @change-page="changePage"
            @change-page-size="changePageSize"
          />
        </div>

        <div
          v-if="dirtyCount"
          class="sticky bottom-4 z-20 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-primary/30 bg-card/95 p-3 shadow-lg backdrop-blur"
        >
          <div class="text-sm">
            <span class="font-medium">{{ t('admin.userPrices.unsavedCount', { count: dirtyCount }) }}</span>
            <span v-if="highPriceCount" class="ml-2 text-xs text-status-warn-fg">{{ t('admin.userPrices.highPriceCount', { count: highPriceCount }) }}</span>
          </div>
          <div class="flex gap-2">
            <Button variant="outline" size="sm" @click="fetchPrices">{{ t('admin.common.cancel') }}</Button>
            <Button size="sm" :disabled="submitting" @click="saveChanges">
              <Save class="mr-1 h-4 w-4" />{{ submitting ? t('admin.userPrices.saving') : t('admin.userPrices.saveChanges') }}
            </Button>
          </div>
        </div>
      </section>

      <section v-else class="grid min-h-[280px] place-items-center rounded-xl border border-dashed border-border bg-muted/20 p-8 text-center">
        <div>
          <Package class="mx-auto h-9 w-9 text-muted-foreground" />
          <p class="mt-3 text-sm font-medium">{{ t('admin.userPrices.pickUserHint') }}</p>
          <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.userPrices.pickUserHintDesc') }}</p>
        </div>
      </section>
    </div>

    <!-- 批量添加抽屉 -->
    <Sheet v-model:open="showBatch">
      <SheetContent side="right" class="flex w-full flex-col p-0 sm:max-w-3xl">
        <SheetHeader class="border-b border-border px-5 py-4">
          <SheetTitle class="flex items-center gap-2">
            <Package class="h-5 w-5" />
            {{ batchStep === 'select' ? t('admin.userPrices.batch.title') : t('admin.userPrices.batch.previewTitle') }}
          </SheetTitle>
          <p class="text-xs text-muted-foreground">
            {{ batchStep === 'select' ? t('admin.userPrices.batch.subtitle') : t('admin.userPrices.batch.previewHint') }}
          </p>
        </SheetHeader>

        <div class="flex-1 overflow-y-auto p-5">
          <template v-if="batchStep === 'select'">
            <div class="flex flex-wrap items-center gap-2">
              <div class="relative min-w-[220px] flex-1">
                <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  v-model="batchKeyword"
                  class="pl-9"
                  :placeholder="t('admin.userPrices.batch.searchPlaceholder')"
                  @input="debouncedBatchSearch"
                  @keyup.enter="searchBatchProducts"
                />
              </div>
              <div class="flex rounded-lg border border-border bg-muted/30 p-1">
                <button
                  v-for="filter in [
                    { key: 'all', label: t('admin.userPrices.filters.all') },
                    { key: 'unset', label: t('admin.userPrices.filters.unset') },
                  ]"
                  :key="filter.key"
                  type="button"
                  class="rounded-md px-3 py-1.5 text-xs font-medium"
                  :class="batchFilter === filter.key ? 'bg-card text-foreground shadow-sm' : 'text-muted-foreground'"
                  @click="batchFilter = filter.key as 'all' | 'unset'"
                >
                  {{ filter.label }}
                </button>
              </div>
            </div>

            <div class="mt-3 flex items-center justify-between text-xs text-muted-foreground">
              <button type="button" class="inline-flex items-center gap-2 font-medium hover:text-foreground" @click="toggleAllBatchVisible">
                <Checkbox :model-value="allBatchVisibleSelected" class="pointer-events-none" />
                {{ t('admin.userPrices.batch.selectAllVisible') }}
              </button>
              <span>{{ t('admin.userPrices.batch.selectedCount', { count: batchSelected.length }) }}</span>
            </div>

            <div class="mt-2 max-h-72 overflow-y-auto rounded-lg border border-border">
              <div v-if="batchSearching" class="p-6 text-center text-sm text-muted-foreground">{{ t('admin.common.loading') }}</div>
              <div v-else-if="batchVisibleResults.length === 0" class="p-6 text-center text-sm text-muted-foreground">
                {{ t('admin.userPrices.batch.noProducts') }}
              </div>
              <div
                v-for="product in batchVisibleResults"
                v-else
                :key="product.id"
                class="flex cursor-pointer items-center gap-3 border-b border-border px-3 py-2.5 last:border-b-0 hover:bg-muted/40"
                @click="toggleBatchProduct(product)"
              >
                <Checkbox :model-value="batchSelected.includes(product.id)" class="pointer-events-none" />
                <div class="min-w-0 flex-1">
                  <div class="truncate text-sm font-medium">#{{ product.id }} {{ productName(product) }}</div>
                  <div class="text-xs text-muted-foreground">{{ formatPrice(product.price_amount) }}</div>
                </div>
                <Badge v-if="isProductConfigured(product.id)" variant="neutral">{{ t('admin.userPrices.batch.configured') }}</Badge>
                <Badge v-if="product.skus?.length" variant="outline">{{ t('admin.userPrices.batch.skuCount', { count: listActiveWholesaleSkus(product).length }) }}</Badge>
              </div>
            </div>

            <div v-if="selectedBatchProducts.length" class="mt-5">
              <div class="mb-2 flex items-center justify-between">
                <div class="text-sm font-medium">{{ t('admin.userPrices.batch.selectedProducts') }}</div>
                <button type="button" class="text-xs text-muted-foreground hover:text-foreground" @click="batchSelected = []">
                  {{ t('admin.userPrices.batch.clearSelected') }}
                </button>
              </div>
              <div class="space-y-2">
                <div v-for="product in selectedBatchProducts" :key="product.id" class="rounded-lg border border-border bg-muted/20 p-3">
                  <div class="flex items-center justify-between gap-2">
                    <div class="min-w-0 truncate text-sm font-medium">#{{ product.id }} {{ productName(product) }}</div>
                    <button type="button" class="text-muted-foreground hover:text-foreground" @click="toggleBatchProduct(product)">
                      <X class="h-4 w-4" />
                    </button>
                  </div>
                  <div v-if="batchSkuMode === 'specific'" class="mt-2">
                    <div class="mb-1 flex items-center justify-between text-xs">
                      <span class="text-muted-foreground">{{ t('admin.userPrices.batch.chooseSkus') }}</span>
                      <button type="button" class="font-medium text-primary" @click="toggleAllSkus(product)">
                        {{ allSkusChecked(product) ? t('admin.userPrices.batch.clearAll') : t('admin.userPrices.batch.selectAll') }}
                      </button>
                    </div>
                    <div v-if="activeSkusOf(product).length" class="grid gap-1 sm:grid-cols-2">
                      <label
                        v-for="sku in activeSkusOf(product)"
                        :key="sku.id"
                        class="flex cursor-pointer items-center gap-2 rounded-md border border-border bg-card px-2 py-1.5 text-xs"
                      >
                        <Checkbox
                          :model-value="skuChecked(product.id, sku.id)"
                          @update:model-value="toggleSku(product.id, sku.id)"
                        />
                        <span class="min-w-0 flex-1 truncate">{{ formatWholesaleSkuLabel(sku, String(locale || 'zh-CN')) }}</span>
                        <span class="shrink-0 font-mono text-muted-foreground">{{ formatPrice(sku.price_amount) }}</span>
                      </label>
                    </div>
                    <div v-else class="text-xs text-muted-foreground">{{ t('admin.userPrices.batch.noSkuOptions') }}</div>
                  </div>
                  <div v-else class="mt-1 text-xs text-muted-foreground">{{ t('admin.userPrices.batch.productLevel') }}</div>
                </div>
              </div>
            </div>

            <div class="mt-5 grid gap-4 rounded-lg border border-border p-4 sm:grid-cols-2">
              <div>
                <div class="mb-1.5 text-xs font-medium text-muted-foreground">{{ t('admin.userPrices.batch.skuScope') }}</div>
                <div class="flex flex-wrap gap-3 text-sm">
                  <label class="flex cursor-pointer items-center gap-2">
                    <input v-model="batchSkuMode" type="radio" value="all" class="accent-[hsl(var(--primary))]" />
                    {{ t('admin.userPrices.batch.skuAll') }}
                  </label>
                  <label class="flex cursor-pointer items-center gap-2">
                    <input v-model="batchSkuMode" type="radio" value="specific" class="accent-[hsl(var(--primary))]" />
                    {{ t('admin.userPrices.batch.skuSpecific') }}
                  </label>
                </div>
              </div>
              <div>
                <div class="mb-1.5 text-xs font-medium text-muted-foreground">{{ t('admin.userPrices.batch.strategy') }}</div>
                <select v-model="batchStrategy" class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm">
                  <option value="fixed">{{ t('admin.userPrices.batch.strategyFixed') }}</option>
                  <option value="basePercent">{{ t('admin.userPrices.batch.strategyBasePercent') }}</option>
                  <option value="memberPercent">{{ t('admin.userPrices.batch.strategyMemberPercent') }}</option>
                  <option value="member">{{ t('admin.userPrices.batch.strategyMember') }}</option>
                </select>
              </div>
              <div v-if="batchStrategy !== 'member'" class="sm:col-span-2">
                <label class="mb-1.5 block text-xs font-medium text-muted-foreground">
                  {{ batchStrategy === 'fixed' ? t('admin.userPrices.batch.fixedValue') : t('admin.userPrices.batch.percentValue') }}
                </label>
                <Input
                  v-model="batchValue"
                  type="number"
                  min="0"
                  :step="batchStrategy === 'fixed' ? '0.01' : '1'"
                  :placeholder="batchStrategy === 'fixed' ? '99.00' : '90'"
                  class="max-w-xs"
                />
              </div>
            </div>
          </template>

          <template v-else>
            <div class="mb-3 flex flex-wrap items-center gap-2 text-xs">
              <Badge variant="info">{{ t('admin.userPrices.batch.previewRows', { count: batchPreview.length }) }}</Badge>
              <Badge v-if="batchPreviewHighCount" variant="warning">{{ t('admin.userPrices.highPriceCount', { count: batchPreviewHighCount }) }}</Badge>
              <span class="text-muted-foreground">{{ t('admin.userPrices.batch.memberNote', { rate: memberRate }) }}</span>
            </div>
            <div class="overflow-x-auto rounded-lg border border-border">
              <Table :dense="false" class="min-w-[640px] table-fixed">
                <TableHeader class="bg-muted/40 text-xs text-muted-foreground">
                  <TableRow>
                    <TableHead class="w-[220px] px-3 py-2">{{ t('admin.userPrices.table.product') }}</TableHead>
                    <TableHead class="w-[150px] px-3 py-2">{{ t('admin.userPrices.table.sku') }}</TableHead>
                    <TableHead class="w-[85px] px-3 py-2 text-right">{{ t('admin.userPrices.table.basePrice') }}</TableHead>
                    <TableHead class="w-[85px] px-3 py-2 text-right">{{ t('admin.userPrices.table.memberPrice') }}</TableHead>
                    <TableHead class="w-[100px] px-3 py-2 text-right">{{ t('admin.userPrices.table.userPrice') }}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody class="divide-y divide-border">
                  <TableRow v-for="item in batchPreview" :key="item.key">
                    <TableCell class="px-3 py-2">
                      <div class="truncate text-sm" :title="item.product_name">{{ item.product_name }}</div>
                      <Badge :variant="item.state === 'update' ? 'warning' : 'info'" class="mt-1">
                        {{ item.state === 'update' ? t('admin.userPrices.batch.stateUpdate') : t('admin.userPrices.statusNew') }}
                      </Badge>
                    </TableCell>
                    <TableCell class="px-3 py-2"><div class="truncate text-xs" :title="item.sku_label">{{ item.sku_label }}</div></TableCell>
                    <TableCell class="px-3 py-2 text-right font-mono text-sm text-muted-foreground">{{ formatPrice(item.base_amount) }}</TableCell>
                    <TableCell class="px-3 py-2 text-right font-mono text-sm text-muted-foreground">{{ formatPrice(item.member_amount) }}</TableCell>
                    <TableCell class="px-3 py-2 text-right font-mono text-sm font-medium">
                      <span :class="{ 'text-status-warn-fg': item.base_amount !== null && item.price > item.base_amount }">
                        {{ formatPrice(item.price) }}
                      </span>
                    </TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
          </template>
        </div>

        <div class="flex items-center justify-between gap-2 border-t border-border px-5 py-4">
          <Button v-if="batchStep === 'preview'" variant="outline" @click="batchStep = 'select'">
            <ChevronLeft class="mr-1 h-4 w-4" />{{ t('admin.userPrices.batch.back') }}
          </Button>
          <span v-else />
          <div class="flex gap-2">
            <Button variant="outline" @click="showBatch = false">{{ t('admin.common.cancel') }}</Button>
            <Button v-if="batchStep === 'select'" :disabled="!batchSelected.length" @click="buildBatchPreview">
              {{ t('admin.userPrices.batch.preview') }}
            </Button>
            <Button v-else @click="confirmBatch">
              {{ t('admin.userPrices.batch.confirm', { count: batchPreview.length }) }}
            </Button>
          </div>
        </div>
      </SheetContent>
    </Sheet>
  </div>
</template>
