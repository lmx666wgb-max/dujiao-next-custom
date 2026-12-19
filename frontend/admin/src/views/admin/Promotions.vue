<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { adminAPI } from '@/api/admin'
import type { AdminPromotion, AdminPromotionUsage, AdminProduct } from '@/api/types'
import IdCell from '@/components/IdCell.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Dialog, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { formatDate, getLocalizedText } from '@/utils/format'
import { notifyError } from '@/utils/notify'
import { confirmAction } from '@/utils/confirm'
import { useFormValidation, rules } from '@/composables/useFormValidation'

const loading = ref(true)
const { refreshing, refreshList } = useListRefresh()
const promotions = ref<AdminPromotion[]>([])
const pagination = ref({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})
const filters = reactive({
  id: '',
  name: '',
  scopeRefId: '__all__',
  isActive: '__all__',
})
const autoOpenId = ref<number | null>(null)
const normalizeFilterValue = (value: string) => (value === '__all__' ? '' : value)
const normalizeScopeFilterValue = (value: string) => (value === '__all__' ? '' : value)

const showModal = ref(false)
const submitting = ref(false)
const error = ref('')
const isEditing = ref(false)
const editingId = ref<number | null>(null)
const productKeyword = ref('')
const productOptions = ref<AdminProduct[]>([])
const productOptionsLoading = ref(false)
const modalScopeValue = ref('__none__')
const form = reactive({
  name: '',
  type: 'percent',
  scope_ref_id: 0,
  value: 0,
  min_amount: 0,
  starts_at: '',
  ends_at: '',
  is_active: true,
  per_order_limit: 0,
  daily_limit: 0,
  per_user_total_limit: 0,
  total_quota: 0,
  allow_coupon_stack: true,
  scope_sku_ids: [] as number[],
})
const modalQuota = reactive({
  locked_quantity: 0,
  sold_quantity: 0,
  total_quota: 0,
})
const usagesVisible = ref(false)
const usagesLoading = ref(false)
const usages = ref<AdminPromotionUsage[]>([])
const usagesPromotionName = ref('')
const usagesPromotion = ref<AdminPromotion | null>(null)
const usagesPage = ref(1)
const usagesTotal = ref(0)
const usagesTotalPage = ref(1)
const usagesPageSize = 20
const usageFilter = reactive({
  status: '__all__',
  userId: '',
  orderId: '',
})
const loadUsages = async (page = 1) => {
  if (!usagesPromotion.value) return
  usagesLoading.value = true
  try {
    const res = await adminAPI.getPromotionUsages(usagesPromotion.value.id, {
      page,
      page_size: usagesPageSize,
      status: usageFilter.status === '__all__' ? undefined : usageFilter.status,
      user_id: usageFilter.userId.trim() || undefined,
      order_id: usageFilter.orderId.trim() || undefined,
    })
    usages.value = Array.isArray(res.data.data) ? res.data.data : []
    const pag = res.data?.pagination || {}
    usagesPage.value = Number(pag.page || page)
    usagesTotal.value = Number(pag.total || usages.value.length)
    usagesTotalPage.value = Math.max(1, Number(pag.total_page || 1))
  } catch {
    usages.value = []
    usagesTotal.value = 0
    usagesTotalPage.value = 1
  } finally {
    usagesLoading.value = false
  }
}
const openUsages = async (promo: AdminPromotion) => {
  usagesVisible.value = true
  usagesPromotionName.value = promo.name
  usagesPromotion.value = promo
  usageFilter.status = '__all__'
  usageFilter.userId = ''
  usageFilter.orderId = ''
  await loadUsages(1)
}
const searchUsages = () => loadUsages(1)
const changeUsagesPage = (page: number) => {
  if (page < 1 || page > usagesTotalPage.value) return
  void loadUsages(page)
}
const usageStatusLabel = (status: string) => ({ locked: '待支付占用', consumed: '已支付消耗', released: '已释放' }[status] || status)
const usageStatusClass = (status: string) => {
  if (status === 'consumed') return 'border-status-ok-border bg-status-ok-bg text-status-ok-fg'
  if (status === 'locked') return 'border-status-warn-border bg-status-warn-bg text-status-warn-fg'
  return 'border-border bg-muted/30 text-muted-foreground'
}
const usageSummary = computed(() => {
  const promo = usagesPromotion.value
  const total = Number(promo?.total_quota || 0)
  const locked = Number(promo?.locked_quantity || 0)
  const sold = Number(promo?.sold_quantity || 0)
  const used = locked + sold
  return {
    total,
    locked,
    sold,
    remaining: total > 0 ? Math.max(0, total - used) : null,
  }
})
const { t } = useI18n()
const route = useRoute()

const promotionSchema = {
  name: [rules.required()],
  type: [rules.required()],
  value: [rules.required(), rules.numeric(), rules.min(0)],
}
const { errors, validate, clearErrors } = useFormValidation(promotionSchema)

const applyRouteFilter = () => {
  const rawId = route.query.id || route.query.promotion_id
  const parsed = Number(rawId)
  if (Number.isFinite(parsed) && parsed > 0) {
    filters.id = String(parsed)
    autoOpenId.value = parsed
    return
  }
  filters.id = ''
}

const discountTypeLabel = (type: string) => {
  const map: Record<string, string> = {
    percent: t('admin.common.discountTypes.percent'),
    fixed: t('admin.common.discountTypes.fixed'),
    special_price: '特价',
  }
  return map[type] || type
}

const parseSkuIDs = (raw?: string): number[] => {
  if (!raw) return []
  try {
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.map((id) => Number(id)).filter((id) => Number.isFinite(id) && id > 0)
  } catch {
    return []
  }
}

const formatMoney = (value: unknown) => {
  const amount = Number(value)
  if (!Number.isFinite(amount)) return '-'
  return `¥${amount.toFixed(2)}`
}

const formatSkuLabel = (sku: any) => {
  const spec = sku?.spec_values && typeof sku.spec_values === 'object'
    ? Object.values(sku.spec_values).filter(Boolean).join(' / ')
    : ''
  return spec || sku?.sku_code || `规格 #${sku?.id ?? '-'}`
}

const formatSkuList = (product: AdminProduct | null | undefined, ids: number[]) => {
  if (!product || !ids.length) return ''
  const skus = Array.isArray(product.skus) ? product.skus : []
  return ids.map((id) => {
    const sku = skus.find((item) => Number(item.id) === Number(id))
    return sku ? formatSkuLabel(sku) : `规格 #${id}`
  }).join('、')
}

const formatPromotionSpecs = (promo: AdminPromotion) => {
  const ids = parseSkuIDs(promo.scope_sku_ids)
  if (!ids.length) return { text: '全部规格', count: 0 }
  const product = productOptions.value.find((item) => Number(item.id) === Number(promo.scope_ref_id))
  const names = formatSkuList(product, ids)
  if (!names) return { text: `已选 ${ids.length} 个规格`, count: ids.length }
  const parts = names.split('、')
  const text = parts.length > 2 ? `${parts.slice(0, 2).join('、')} 等 ${ids.length} 个规格` : names
  return { text, count: ids.length }
}

const formatLimitSummary = (promo: AdminPromotion) => {
  const parts: string[] = []
  if (Number(promo.per_order_limit || 0) > 0) parts.push(`每单 ${promo.per_order_limit}`)
  if (Number(promo.daily_limit || 0) > 0) parts.push(`每日 ${promo.daily_limit}`)
  if (Number(promo.per_user_total_limit || 0) > 0) parts.push(`累计 ${promo.per_user_total_limit}`)
  return parts.length ? parts.join(' · ') : '不限购'
}

const quotaInfo = (promo: AdminPromotion) => {
  const total = Number(promo.total_quota || 0)
  const locked = Number(promo.locked_quantity || 0)
  const sold = Number(promo.sold_quantity || 0)
  const used = locked + sold
  const remaining = total > 0 ? Math.max(0, total - used) : 0
  const percent = total > 0 ? Math.min(100, Math.round((used / total) * 100)) : 0
  return { total, locked, sold, used, remaining, percent }
}

const promotionStatus = (promo: AdminPromotion) => {
  if (!promo.is_active) return { label: '已停用', cls: 'border-border bg-muted/30 text-muted-foreground' }
  const info = quotaInfo(promo)
  if (info.total > 0 && info.used >= info.total) return { label: '已抢完', cls: 'border-danger-border bg-danger-bg text-danger-fg' }
  const now = Date.now()
  if (promo.starts_at && now < new Date(promo.starts_at).getTime()) return { label: '未开始', cls: 'border-status-warn-border bg-status-warn-bg text-status-warn-fg' }
  if (promo.ends_at && now > new Date(promo.ends_at).getTime()) return { label: '已结束', cls: 'border-border bg-muted/30 text-muted-foreground' }
  return { label: '进行中', cls: 'border-status-ok-border bg-status-ok-bg text-status-ok-fg' }
}

const promotionValueHint = computed(() => {
  switch (String(form.type || '').trim()) {
    case 'percent':
      return t('admin.promotions.modal.valueHintPercent')
    case 'fixed':
      return t('admin.promotions.modal.valueHintFixed')
    case 'special_price':
      return t('admin.promotions.modal.valueHintSpecialPrice')
    default:
      return t('admin.promotions.modal.valueHintDefault')
  }
})

const parsePriceNumber = (value: unknown) => {
  const parsed = Number(value)
  if (!Number.isFinite(parsed) || parsed < 0) return null
  return parsed
}

const selectedScopeProduct = computed(() => {
  const id = Number(modalScopeValue.value)
  if (!Number.isFinite(id) || id <= 0) return null
  return productOptions.value.find((item) => Number(item?.id || 0) === Math.floor(id)) || null
})

const selectedScopeReferenceUnitPrice = computed(() => {
  const product = selectedScopeProduct.value
  if (!product) return null

  const skuPrices: number[] = []
  const skus = Array.isArray(product?.skus) ? product.skus : []
  skus.forEach((sku) => {
    if (sku?.is_active === false) return
    const amount = parsePriceNumber(sku?.price_amount)
    if (amount === null) return
    skuPrices.push(amount)
  })
  if (skuPrices.length > 0) {
    return Math.min(...skuPrices)
  }
  return parsePriceNumber(product?.price_amount)
})

const fixedDiscountRisk = computed(() => {
  if (String(form.type || '').trim() !== 'fixed') return null
  const discountValue = parsePriceNumber(form.value)
  const referencePrice = selectedScopeReferenceUnitPrice.value
  if (discountValue === null || referencePrice === null) return null
  if (discountValue < referencePrice) return null
  return {
    discountValue: discountValue.toFixed(2),
    referencePrice: referencePrice.toFixed(2),
  }
})

const activeModalSkus = computed(() => {
  const skus = selectedScopeProduct.value?.skus
  return Array.isArray(skus) ? skus.filter((sku) => sku.is_active !== false) : []
})

const modalSelectedSkus = computed(() => {
  const all = activeModalSkus.value
  if (!all.length) return []
  if (!form.scope_sku_ids.length) return all
  const selected = new Set(form.scope_sku_ids)
  return all.filter((sku) => selected.has(Number(sku.id)))
})

const promoUnitPriceForSku = (sku: any) => {
  const original = parsePriceNumber(sku?.price_amount)
  const rawValue = parsePriceNumber(form.value)
  if (original === null || rawValue === null || rawValue <= 0) return null
  switch (String(form.type || '').trim()) {
    case 'special_price':
      return Math.max(0, rawValue)
    case 'fixed':
      return Math.max(0, original - rawValue)
    case 'percent':
      return Math.max(0, original * (100 - Math.min(100, rawValue)) / 100)
    default:
      return null
  }
}

const modalPriceReference = computed(() => {
  const skus = modalSelectedSkus.value
  if (!skus.length) return null
  const originals: number[] = []
  const promoPrices: number[] = []
  const costs: number[] = []
  skus.forEach((sku) => {
    const original = parsePriceNumber(sku?.price_amount)
    if (original !== null) originals.push(original)
    const promoPrice = promoUnitPriceForSku(sku)
    if (promoPrice !== null) promoPrices.push(promoPrice)
    const cost = parsePriceNumber(sku?.cost_price_amount)
    if (cost !== null) costs.push(cost)
  })
  if (!originals.length || !promoPrices.length) return null
  return {
    original: Math.min(...originals),
    promo: Math.min(...promoPrices),
    cost: costs.length ? Math.min(...costs) : null,
  }
})

const modalCostWarning = computed(() => {
  let maxGap = 0
  modalSelectedSkus.value.forEach((sku) => {
    const promoPrice = promoUnitPriceForSku(sku)
    const cost = parsePriceNumber(sku?.cost_price_amount)
    if (promoPrice !== null && cost !== null && cost > promoPrice) {
      maxGap = Math.max(maxGap, cost - promoPrice)
    }
  })
  return maxGap > 0 ? maxGap : null
})

const toggleModalSku = (skuID: number, checked: boolean) => {
  const id = Number(skuID)
  if (!Number.isFinite(id) || id <= 0) return
  const set = new Set(form.scope_sku_ids)
  if (checked) set.add(id)
  else set.delete(id)
  form.scope_sku_ids = Array.from(set)
}

const clearModalSkuScope = () => {
  form.scope_sku_ids = []
}

const toggleFromAllSku = (skuID: number, checked: boolean) => {
  if (checked) return
  const all = activeModalSkus.value.map((sku) => Number(sku.id)).filter((id) => Number.isFinite(id) && id > 0)
  if (all.length <= 1) return
  const id = Number(skuID)
  form.scope_sku_ids = all.filter((item) => item !== id)
}

const resetForm = () => {
  form.name = ''
  form.type = 'percent'
  form.scope_ref_id = 0
  form.value = 0
  form.min_amount = 0
  form.starts_at = ''
  form.ends_at = ''
  form.is_active = true
  form.per_order_limit = 0
  form.daily_limit = 0
  form.per_user_total_limit = 0
  form.total_quota = 0
  form.allow_coupon_stack = true
  form.scope_sku_ids = []
  modalQuota.locked_quantity = 0
  modalQuota.sold_quantity = 0
  modalQuota.total_quota = 0
  modalScopeValue.value = '__none__'
}

const toISO = (raw: string) => {
  if (!raw) return ''
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toISOString()
}

const toLocalInput = (raw?: string) => {
  if (!raw) return ''
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return ''
  const offset = date.getTimezoneOffset()
  const local = new Date(date.getTime() - offset * 60000)
  return local.toISOString().slice(0, 16)
}

const parseScopeFilterID = () => {
  const normalized = normalizeScopeFilterValue(filters.scopeRefId)
  if (!normalized) return 0
  const parsed = Number(normalized)
  if (!Number.isFinite(parsed) || parsed <= 0) return 0
  return Math.floor(parsed)
}

const buildProductLabel = (product: AdminProduct) => {
  const id = Number(product?.id || 0)
  const name = getLocalizedText(product?.title || {})
  if (id > 0 && name) return `#${id} ${name}`
  if (id > 0) return `#${id}`
  return name || '-'
}

const ensureReferencedProductsInOptions = (rows: AdminProduct[]) => {
  const ids: number[] = []
  const scopeFilterID = parseScopeFilterID()
  if (scopeFilterID > 0) ids.push(scopeFilterID)
  if (form.scope_ref_id > 0) ids.push(Math.floor(form.scope_ref_id))

  if (!ids.length) return rows
  const exists = new Set(
    rows.map((item) => Number(item?.id || 0)).filter((id: number) => Number.isFinite(id) && id > 0)
  )
  ids.forEach((id) => {
    if (exists.has(id)) return
    rows.unshift({
      id,
      title: {
        'zh-CN': `#${id}`,
        'zh-TW': `#${id}`,
        'en-US': `#${id}`,
      },
    } as unknown as AdminProduct)
    exists.add(id)
  })
  return rows
}

const loadProductOptions = async () => {
  productOptionsLoading.value = true
  try {
    const keyword = String(productKeyword.value || '').trim()
    const rows: AdminProduct[] = []
    let page = 1
    let totalPage = 1
    do {
      const response = await adminAPI.getProducts({
        page,
        page_size: 100,
        search: keyword || undefined,
      })
      const list = Array.isArray(response.data.data) ? response.data.data : []
      rows.push(...list)
      totalPage = Number(response.data?.pagination?.total_page || 1)
      page += 1
    } while (page <= totalPage && page <= 20)

    const dedup = new Map<number, AdminProduct>()
    rows.forEach((item) => {
      const id = Number(item?.id || 0)
      if (!Number.isFinite(id) || id <= 0) return
      if (!dedup.has(id)) dedup.set(id, item)
    })
    productOptions.value = ensureReferencedProductsInOptions(Array.from(dedup.values()))
  } catch {
    productOptions.value = ensureReferencedProductsInOptions([])
  } finally {
    productOptionsLoading.value = false
  }
}

const handleSearchProducts = async () => {
  await loadProductOptions()
}

const resolveProductNameByID = (rawProductID: number | string) => {
  const productID = Number(rawProductID)
  if (!Number.isFinite(productID) || productID <= 0) return ''
  const target = productOptions.value.find((item) => Number(item?.id || 0) === Math.floor(productID))
  if (!target) return ''
  return getLocalizedText(target?.title || {})
}

const formatPromotionScope = (rawScopeID: number | string) => {
  const scopeID = Number(rawScopeID || 0)
  if (!Number.isFinite(scopeID) || scopeID <= 0) return '-'
  const productName = resolveProductNameByID(scopeID)
  if (productName) return `#${Math.floor(scopeID)} ${productName}`
  return `#${Math.floor(scopeID)}`
}

const fetchPromotions = async (page = 1, options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  try {
    const normalizedIsActive = normalizeFilterValue(filters.isActive)
    const normalizedScope = normalizeScopeFilterValue(filters.scopeRefId)
    const isActiveValue = normalizedIsActive === '' ? undefined : normalizedIsActive === 'true'
    const response = await adminAPI.getPromotions({
      page,
      page_size: pagination.value.page_size,
      id: filters.id || undefined,
      name: filters.name.trim() || undefined,
      scope_ref_id: normalizedScope || undefined,
      is_active: isActiveValue,
    })
    promotions.value = response.data.data || []
    pagination.value = response.data.pagination || pagination.value
    if (autoOpenId.value) {
      const target = promotions.value.find((item) => item.id === autoOpenId.value)
      if (target) {
        openEditModal(target)
      }
      autoOpenId.value = null
    }
  } catch {
    if (!options.preserveRows) promotions.value = []
  } finally {
    if (!options.preserveRows) loading.value = false
  }
}

const handleSearch = () => {
  fetchPromotions(1)
}

const refresh = () => {
  refreshList(() => fetchPromotions(pagination.value.page, { preserveRows: true }))
}

const changePage = (page: number) => {
  if (page < 1 || page > pagination.value.total_page) return
  fetchPromotions(page)
}

const pageSizeOptions = [10, 20, 50, 100]

const changePageSize = (size: number) => {
  if (size === pagination.value.page_size) return
  pagination.value.page_size = size
  fetchPromotions(1)
}

const openCreateModal = () => {
  error.value = ''
  clearErrors()
  isEditing.value = false
  editingId.value = null
  resetForm()
  showModal.value = true
  void loadProductOptions()
}

const openEditModal = (promo: AdminPromotion) => {
  error.value = ''
  isEditing.value = true
  editingId.value = promo.id
  form.name = promo.name || ''
  form.type = promo.type || 'percent'
  form.scope_ref_id = promo.scope_ref_id || 0
  modalScopeValue.value = form.scope_ref_id > 0 ? String(form.scope_ref_id) : '__none__'
  form.value = promo.value || 0
  form.min_amount = promo.min_amount || 0
  form.starts_at = toLocalInput(promo.starts_at)
  form.ends_at = toLocalInput(promo.ends_at)
  form.is_active = Boolean(promo.is_active)
  form.per_order_limit = Number(promo.per_order_limit || 0)
  form.daily_limit = Number(promo.daily_limit || 0)
  form.per_user_total_limit = Number(promo.per_user_total_limit || 0)
  form.total_quota = Number(promo.total_quota || 0)
  form.allow_coupon_stack = promo.allow_coupon_stack !== false
  form.scope_sku_ids = parseSkuIDs(promo.scope_sku_ids)
  modalQuota.locked_quantity = Number(promo.locked_quantity || 0)
  modalQuota.sold_quantity = Number(promo.sold_quantity || 0)
  modalQuota.total_quota = Number(promo.total_quota || 0)
  showModal.value = true
  void loadProductOptions()
}

const closeModal = () => {
  showModal.value = false
  isEditing.value = false
  editingId.value = null
  clearErrors()
}

const handleSubmit = async () => {
  error.value = ''
  if (!validate({ ...form } as Record<string, unknown>)) return
  const scopeRefID = Number(modalScopeValue.value)
  if (!Number.isFinite(scopeRefID) || scopeRefID <= 0) {
    error.value = t('admin.promotions.errors.scopeRequired')
    return
  }
  form.scope_ref_id = Math.floor(scopeRefID)
  submitting.value = true
  try {
    const payload = {
      name: form.name.trim(),
      type: form.type,
      scope_ref_id: Number(form.scope_ref_id),
      value: Number(form.value),
      min_amount: Number(form.min_amount || 0),
      starts_at: form.starts_at ? toISO(form.starts_at) : '',
      ends_at: form.ends_at ? toISO(form.ends_at) : '',
      is_active: form.is_active,
      per_order_limit: Number(form.per_order_limit || 0),
      daily_limit: Number(form.daily_limit || 0),
      per_user_total_limit: Number(form.per_user_total_limit || 0),
      total_quota: Number(form.total_quota || 0),
      allow_coupon_stack: form.allow_coupon_stack,
      scope_sku_ids: form.scope_sku_ids.length ? JSON.stringify(form.scope_sku_ids) : '',
    }
    if (isEditing.value && editingId.value) {
      await adminAPI.updatePromotion(editingId.value, payload)
    } else {
      await adminAPI.createPromotion(payload)
    }
    closeModal()
    fetchPromotions(1)
  } catch (err: any) {
    error.value =
      err.message ||
      (isEditing.value ? t('admin.promotions.errors.updateFailed') : t('admin.promotions.errors.createFailed'))
  } finally {
    submitting.value = false
  }
}

const handleDelete = async (promo: AdminPromotion) => {
  const confirmed = await confirmAction({ description: t('admin.promotions.confirmDelete', { name: promo.name }), confirmText: t('admin.common.delete'), variant: 'destructive' })
  if (!confirmed) return
  try {
    await adminAPI.deletePromotion(promo.id)
    fetchPromotions(pagination.value.page)
  } catch (err: any) {
    const message = err.message || t('admin.promotions.errors.deleteFailed')
    notifyError(message)
  }
}

const handleScopeFilterChange = () => {
  fetchPromotions(1)
}

const handleModalScopeChange = (value: unknown) => {
  const normalized = String(value ?? '')
  modalScopeValue.value = normalized
  form.scope_sku_ids = []
  const parsed = Number(normalized)
  if (!Number.isFinite(parsed) || parsed <= 0) {
    form.scope_ref_id = 0
    return
  }
  form.scope_ref_id = Math.floor(parsed)
}

onMounted(async () => {
  applyRouteFilter()
  await loadProductOptions()
  fetchPromotions()
})

watch(
  () => route.query.id,
  () => {
    applyRouteFilter()
    fetchPromotions(1)
  }
)

watch(
  () => route.query.promotion_id,
  () => {
    applyRouteFilter()
    fetchPromotions(1)
  }
)
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <h1 class="text-2xl font-semibold">{{ t('admin.promotions.title') }}</h1>
      <Button size="sm" class="w-full gap-2 sm:w-auto" @click="openCreateModal">
        <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
        {{ t('admin.promotions.create') }}
      </Button>
    </div>

    <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
      <div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center">
        <div class="w-full md:w-60">
          <Input
            v-model="filters.name"
            :placeholder="t('admin.promotions.filterNamePlaceholder')"
            @keyup.enter="handleSearch"
          />
        </div>
        <div class="flex w-full flex-col gap-2 md:w-72 sm:flex-row sm:items-center">
          <Input
            v-model="productKeyword"
            :placeholder="t('admin.promotions.filterScopeSearchPlaceholder')"
            @keyup.enter="handleSearchProducts"
          />
          <Button
            size="sm"
            class="w-full sm:w-auto"
            variant="outline"
            :disabled="productOptionsLoading"
            @click="handleSearchProducts"
          >
            {{ productOptionsLoading ? t('admin.common.loading') : t('admin.promotions.filterScopeSearchAction') }}
          </Button>
        </div>
        <div class="w-full md:w-60">
          <Select v-model="filters.scopeRefId" @update:modelValue="handleScopeFilterChange">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.promotions.filterScope')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.promotions.filterScopeAll') }}</SelectItem>
              <SelectItem v-for="product in productOptions" :key="`promotion-filter-product-${product.id}`" :value="String(product.id)">
                {{ buildProductLabel(product) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="w-full md:w-48">
          <Select v-model="filters.isActive" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
            <SelectValue :placeholder="t('admin.promotions.filterStatusAll')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.promotions.filterStatusAll') }}</SelectItem>
              <SelectItem value="true">{{ t('admin.common.enabled') }}</SelectItem>
              <SelectItem value="false">{{ t('admin.common.disabled') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="hidden flex-1 sm:block"></div>
        <Button size="sm" class="w-full sm:w-auto" :disabled="refreshing" @click="refresh">{{ t('admin.common.refresh') }}</Button>
      </div>
    </div>

    <div class="rounded-xl border border-border bg-card overflow-x-auto">
      <Table class="min-w-[1040px]">
        <TableHeader class="border-b border-border bg-muted/40 text-xs text-muted-foreground">
          <TableRow>
            <TableHead class="w-14 px-4 py-3">{{ t('admin.promotions.table.id') }}</TableHead>
            <TableHead class="min-w-[120px] px-4 py-3">{{ t('admin.promotions.table.name') }}</TableHead>
            <TableHead class="min-w-[84px] px-4 py-3">优惠</TableHead>
            <TableHead class="min-w-[140px] px-4 py-3">参与商品 / 规格</TableHead>
            <TableHead class="min-w-[108px] px-4 py-3">限购规则</TableHead>
            <TableHead class="min-w-[136px] px-4 py-3">名额进度</TableHead>
            <TableHead class="min-w-[116px] px-4 py-3">{{ t('admin.promotions.table.period') }}</TableHead>
            <TableHead class="w-20 px-4 py-3">活动状态</TableHead>
            <TableHead class="min-w-[172px] px-4 py-3 text-right">{{ t('admin.promotions.table.action') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-border">
          <TableRow v-if="loading">
            <TableCell :colspan="9" class="p-0">
              <TableSkeleton :columns="9" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="promotions.length === 0">
            <TableCell colspan="9" class="px-6 py-8 text-center text-muted-foreground">{{ t('admin.promotions.empty') }}</TableCell>
          </TableRow>
          <TableRow v-for="promo in promotions" :key="promo.id" class="hover:bg-muted/30">
            <TableCell class="px-4 py-4">
              <IdCell :value="promo.id" />
            </TableCell>
            <TableCell class="min-w-[120px] px-4 py-4">
              <div class="break-words font-medium text-foreground">{{ promo.name }}</div>
            </TableCell>
            <TableCell class="min-w-[84px] px-4 py-4">
              <div class="whitespace-nowrap text-xs text-muted-foreground">{{ discountTypeLabel(promo.type) }}</div>
              <div class="mt-0.5 whitespace-nowrap font-mono text-sm text-foreground">
                {{ promo.type === 'special_price' ? formatMoney(promo.value) : (promo.type === 'fixed' ? `-${formatMoney(promo.value)}` : `${promo.value}%`) }}
              </div>
            </TableCell>
            <TableCell class="min-w-[140px] px-4 py-4 text-xs text-muted-foreground">
              <div class="break-words text-foreground/90">{{ formatPromotionScope(promo.scope_ref_id) }}</div>
              <div class="mt-1 break-words" :title="formatPromotionSpecs(promo).text">
                {{ formatPromotionSpecs(promo).count ? formatPromotionSpecs(promo).text : '全部规格' }}
              </div>
            </TableCell>
            <TableCell class="min-w-[108px] px-4 py-4 text-xs leading-5 text-muted-foreground">
              <div class="whitespace-nowrap">{{ formatLimitSummary(promo) }}</div>
              <div v-if="promo.min_amount && Number(promo.min_amount) > 0" class="whitespace-nowrap text-[11px]">门槛 {{ formatMoney(promo.min_amount) }}</div>
            </TableCell>
            <TableCell class="min-w-[136px] px-4 py-4">
              <template v-if="quotaInfo(promo).total > 0">
                <div class="whitespace-nowrap text-xs text-foreground">已售 {{ quotaInfo(promo).sold }} / {{ quotaInfo(promo).total }}</div>
                <div class="mt-1.5 overflow-hidden rounded-full bg-muted" style="display: block; width: 100%; min-width: 96px; height: 6px;">
                  <div
                    class="rounded-full bg-primary"
                    :style="{ display: 'block', width: `${quotaInfo(promo).percent}%`, minWidth: quotaInfo(promo).percent > 0 ? '6px' : '0', height: '6px' }"
                  ></div>
                </div>
                <div class="mt-1.5 whitespace-nowrap text-[11px] text-muted-foreground">占用 {{ quotaInfo(promo).locked }} · 剩余 {{ quotaInfo(promo).remaining }}</div>
              </template>
              <template v-else>
                <div class="whitespace-nowrap text-xs text-muted-foreground">不限名额</div>
                <div class="mt-1 whitespace-nowrap text-[11px] text-muted-foreground">占用 {{ quotaInfo(promo).locked }} · 已售 {{ quotaInfo(promo).sold }}</div>
              </template>
            </TableCell>
            <TableCell class="min-w-[116px] px-4 py-4 text-xs leading-5 text-muted-foreground">
              <template v-if="!promo.starts_at && !promo.ends_at">
                <div class="whitespace-nowrap">长期有效</div>
              </template>
              <template v-else>
                <div class="whitespace-nowrap">起 {{ formatDate(promo.starts_at) || '立即' }}</div>
                <div class="whitespace-nowrap">止 {{ formatDate(promo.ends_at) || '不限' }}</div>
              </template>
            </TableCell>
            <TableCell class="w-20 px-4 py-4">
              <span
                class="inline-flex whitespace-nowrap rounded-full border px-2.5 py-1 text-xs"
                :class="promotionStatus(promo).cls"
              >
                {{ promotionStatus(promo).label }}
              </span>
            </TableCell>
            <TableCell class="min-w-[172px] px-4 py-4 text-right">
              <div class="flex items-center justify-end gap-1.5 whitespace-nowrap">
                <Button size="sm" class="px-2.5" variant="outline" @click="openEditModal(promo)">{{ t('admin.promotions.actions.edit') }}</Button>
                <Button size="sm" class="px-2.5" variant="outline" @click="openUsages(promo)">使用记录</Button>
                <Button size="sm" class="px-2.5" variant="destructive-soft" @click="handleDelete(promo)">{{ t('admin.promotions.actions.delete') }}</Button>
              </div>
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

    <Dialog v-model:open="showModal" @update:open="(value) => { if (!value) closeModal() }">
      <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-3xl p-4 sm:p-6" @interact-outside="(e) => e.preventDefault()">
        <DialogHeader>
          <DialogTitle>{{ isEditing ? t('admin.promotions.modal.editTitle') : t('admin.promotions.modal.title') }}</DialogTitle>
        </DialogHeader>
        <form class="space-y-4" @submit.prevent="handleSubmit">
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">{{ t('admin.promotions.modal.name') }} *</label>
              <Input v-model="form.name" required :placeholder="t('admin.promotions.modal.namePlaceholder')" />
              <p v-if="errors.name" class="text-xs text-danger-fg mt-1">{{ errors.name }}</p>
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">{{ t('admin.promotions.modal.type') }} *</label>
              <Select v-model="form.type">
                <SelectTrigger class="h-9 w-full">
                  <SelectValue :placeholder="t('admin.common.discountTypes.percent')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="percent">{{ t('admin.common.discountTypes.percent') }}</SelectItem>
                  <SelectItem value="fixed">{{ t('admin.common.discountTypes.fixed') }}</SelectItem>
                  <SelectItem value="special_price">特价（直接设活动价）</SelectItem>
                </SelectContent>
              </Select>
              <p v-if="errors.type" class="text-xs text-danger-fg mt-1">{{ errors.type }}</p>
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">{{ form.type === 'special_price' ? '活动价（元）' : t('admin.promotions.modal.value') }} *</label>
              <Input v-model.number="form.value" type="number" step="0.01" required placeholder="10" />
              <p v-if="errors.value" class="text-xs text-danger-fg mt-1">{{ errors.value }}</p>
              <p class="mt-1 text-[11px] leading-5 text-muted-foreground">{{ promotionValueHint }}</p>
              <p v-if="modalPriceReference" class="mt-1 text-[11px] leading-5 text-muted-foreground">
                原价 {{ formatMoney(modalPriceReference.original) }} 起 · 活动价 {{ formatMoney(modalPriceReference.promo) }} 起<template v-if="modalPriceReference.cost !== null"> · 成本价 {{ formatMoney(modalPriceReference.cost) }} 起</template>
              </p>
              <div
                v-if="modalCostWarning !== null"
                class="mt-2 rounded-md border border-status-warn-border bg-status-warn-bg px-3 py-2 text-[11px] leading-5 text-status-warn-fg"
              >
                低于成本价 {{ formatMoney(modalCostWarning) }}/件（仅提醒，不阻止保存）
              </div>
              <div
                v-if="fixedDiscountRisk"
                class="mt-2 rounded-md border border-status-warn-border bg-status-warn-bg px-3 py-2 text-[11px] leading-5 text-status-warn-fg"
              >
                <div class="font-medium">{{ t('admin.promotions.modal.riskHintTitle') }}</div>
                <div class="mt-1">
                  {{ t('admin.promotions.modal.riskHintFixedMayZero', { value: fixedDiscountRisk.discountValue, price: fixedDiscountRisk.referencePrice }) }}
                </div>
                <div class="mt-1">{{ t('admin.promotions.modal.riskHintReferencePrice') }}</div>
              </div>
            </div>
            <div class="md:col-span-2">
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">{{ t('admin.promotions.modal.scope') }} *</label>
              <div class="space-y-2">
                <div class="flex flex-col gap-2 sm:flex-row sm:items-center">
                  <Input
                    v-model="productKeyword"
                    :placeholder="t('admin.promotions.modal.scopeSearchPlaceholder')"
                    @keyup.enter="handleSearchProducts"
                  />
                  <Button
                    class="w-full sm:w-auto"
                    type="button"
                    size="sm"
                    variant="outline"
                    :disabled="productOptionsLoading"
                    @click="handleSearchProducts"
                  >
                    {{ productOptionsLoading ? t('admin.common.loading') : t('admin.promotions.modal.scopeSearchAction') }}
                  </Button>
                </div>
                <Select v-model="modalScopeValue" @update:modelValue="handleModalScopeChange">
                  <SelectTrigger class="h-9 w-full">
                    <SelectValue :placeholder="t('admin.promotions.modal.scopePlaceholder')" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__none__">{{ t('admin.promotions.modal.scopePlaceholder') }}</SelectItem>
                    <SelectItem v-for="product in productOptions" :key="`promotion-modal-product-${product.id}`" :value="String(product.id)">
                      {{ buildProductLabel(product) }}
                    </SelectItem>
                  </SelectContent>
                </Select>

                <div v-if="selectedScopeProduct" class="rounded-lg border border-border bg-muted/20 p-3">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div class="text-xs font-medium text-foreground">
                      参与规格
                      <span class="ml-1 rounded-full bg-muted px-2 py-0.5 text-[11px] font-normal text-muted-foreground">
                        {{ form.scope_sku_ids.length ? `已选 ${form.scope_sku_ids.length} / ${activeModalSkus.length} 个规格` : '全部规格' }}
                      </span>
                    </div>
                    <Button v-if="form.scope_sku_ids.length" type="button" size="sm" variant="outline" @click="clearModalSkuScope">
                      恢复全部规格
                    </Button>
                  </div>
                  <div v-if="activeModalSkus.length" class="mt-2 grid max-h-44 grid-cols-1 gap-1.5 overflow-auto pr-1 sm:grid-cols-2">
                    <label
                      v-for="sku in activeModalSkus"
                      :key="`promo-scope-sku-${sku.id}`"
                      class="flex cursor-pointer items-center justify-between gap-2 rounded-md border border-border bg-card px-2.5 py-2 text-xs hover:bg-muted/40"
                    >
                      <span class="flex min-w-0 items-center gap-2">
                        <Checkbox
                          :model-value="!form.scope_sku_ids.length || form.scope_sku_ids.includes(Number(sku.id))"
                          @update:model-value="(v) => form.scope_sku_ids.length ? toggleModalSku(sku.id, !!v) : toggleFromAllSku(sku.id, !!v)"
                        />
                        <span class="truncate">{{ formatSkuLabel(sku) }}</span>
                      </span>
                      <span class="shrink-0 font-mono text-[11px] text-muted-foreground">
                        {{ formatMoney(sku.price_amount) }}<template v-if="Number(sku.cost_price_amount || 0) > 0"> / 成本 {{ formatMoney(sku.cost_price_amount) }}</template>
                      </span>
                    </label>
                  </div>
                  <p v-else class="mt-2 text-[11px] text-muted-foreground">该商品暂无可选规格，默认全部规格参与。</p>
                  <p v-if="form.scope_sku_ids.length" class="mt-2 text-[11px] text-muted-foreground">
                    仅勾选的规格参与活动；如需改为其它规格，可先恢复全部再重新勾选。
                  </p>
                </div>
              </div>
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">{{ t('admin.promotions.modal.minAmount') }}</label>
              <Input v-model.number="form.min_amount" type="number" step="0.01" placeholder="0" />
              <p class="mt-1 text-[11px] leading-5 text-muted-foreground">{{ t('admin.promotions.modal.minAmountHint') }}</p>
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">{{ t('admin.promotions.modal.startsAt') }}</label>
              <Input v-model="form.starts_at" type="datetime-local" />
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">{{ t('admin.promotions.modal.endsAt') }}</label>
              <Input v-model="form.ends_at" type="datetime-local" />
            </div>
            <div v-if="isEditing" class="md:col-span-2 rounded-lg border border-border bg-muted/20 px-3 py-2.5 text-xs text-muted-foreground">
              <span class="font-medium text-foreground">名额占用</span>
              <span class="ml-2">已占用 {{ modalQuota.locked_quantity }}</span>
              <span class="ml-3">已消耗 {{ modalQuota.sold_quantity }}</span>
              <span class="ml-3">活动总量 {{ modalQuota.total_quota > 0 ? modalQuota.total_quota : '不限' }}</span>
              <span class="ml-3">剩余 {{ modalQuota.total_quota > 0 ? Math.max(0, modalQuota.total_quota - modalQuota.locked_quantity - modalQuota.sold_quantity) : '不限' }}</span>
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">每单限购（0 不限）</label>
              <Input v-model.number="form.per_order_limit" type="number" min="0" step="1" />
              <p class="mt-1 text-[11px] text-muted-foreground">同一订单内每件活动商品最多可买数量</p>
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">每日限购（0 不限）</label>
              <Input v-model.number="form.daily_limit" type="number" min="0" step="1" />
              <p class="mt-1 text-[11px] text-muted-foreground">每个用户每天 0 点重置</p>
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">每人累计限购（0 不限）</label>
              <Input v-model.number="form.per_user_total_limit" type="number" min="0" step="1" />
              <p class="mt-1 text-[11px] text-muted-foreground">每个用户整个活动周期内累计上限</p>
            </div>
            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">活动总名额（0 不限）</label>
              <Input v-model.number="form.total_quota" type="number" min="0" step="1" />
              <p class="mt-1 text-[11px] text-muted-foreground">所有用户共享的总库存名额</p>
            </div>
            <div class="grid grid-cols-1 gap-3 md:col-span-2 sm:grid-cols-2">
              <div class="flex items-center gap-2 rounded-lg border border-border bg-muted/20 px-3 py-2.5">
                <Switch v-model="form.allow_coupon_stack" />
                <span class="text-xs text-muted-foreground">允许与优惠券叠加</span>
              </div>
              <div class="flex items-center gap-2 rounded-lg border border-border bg-muted/20 px-3 py-2.5">
                <Switch v-model="form.is_active" />
                <span class="text-xs text-muted-foreground">{{ t('admin.common.enabled') }}</span>
              </div>
            </div>
          </div>

          <div v-if="error" class="rounded-lg border border-danger-border bg-danger-bg p-3 text-sm text-danger-fg">
            {{ error }}
          </div>

          <div class="sticky bottom-0 z-10 -mx-4 -mb-4 mt-2 flex flex-col-reverse gap-3 border-t border-border bg-card px-4 py-3 sm:-mx-6 sm:-mb-6 sm:flex-row sm:justify-end sm:px-6">
            <Button class="w-full sm:w-auto" type="button" variant="outline" @click="closeModal">{{ t('admin.common.cancel') }}</Button>
            <Button class="w-full sm:w-auto" type="submit" :disabled="submitting">{{ t('admin.common.save') }}</Button>
          </div>
        </form>
      </DialogScrollContent>
    </Dialog>

    <Dialog v-model:open="usagesVisible">
      <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-3xl p-4 sm:p-6">
        <DialogHeader><DialogTitle>使用记录 · {{ usagesPromotionName }}</DialogTitle></DialogHeader>
        <div class="space-y-3">
          <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
            <div class="rounded-lg border border-border bg-card px-3 py-2.5">
              <div class="text-[11px] text-muted-foreground">活动总量</div>
              <div class="mt-0.5 text-base font-semibold text-foreground">{{ usageSummary.total > 0 ? usageSummary.total : '不限' }}</div>
            </div>
            <div class="rounded-lg border border-status-warn-border bg-status-warn-bg/50 px-3 py-2.5">
              <div class="text-[11px] text-muted-foreground">待支付占用</div>
              <div class="mt-0.5 text-base font-semibold text-status-warn-fg">{{ usageSummary.locked }}</div>
            </div>
            <div class="rounded-lg border border-status-ok-border bg-status-ok-bg/50 px-3 py-2.5">
              <div class="text-[11px] text-muted-foreground">已支付消耗</div>
              <div class="mt-0.5 text-base font-semibold text-status-ok-fg">{{ usageSummary.sold }}</div>
            </div>
            <div class="rounded-lg border border-border bg-card px-3 py-2.5">
              <div class="text-[11px] text-muted-foreground">剩余名额</div>
              <div class="mt-0.5 text-base font-semibold text-foreground">{{ usageSummary.remaining === null ? '不限' : usageSummary.remaining }}</div>
            </div>
          </div>

          <div class="flex flex-col gap-2 sm:flex-row sm:items-center">
            <div class="w-full sm:w-36">
              <Select v-model="usageFilter.status" @update:modelValue="searchUsages">
                <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="__all__">全部状态</SelectItem>
                  <SelectItem value="locked">待支付占用</SelectItem>
                  <SelectItem value="consumed">已支付消耗</SelectItem>
                  <SelectItem value="released">已释放</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <Input v-model="usageFilter.userId" class="w-full sm:w-32" placeholder="用户 ID" @keyup.enter="searchUsages" />
            <Input v-model="usageFilter.orderId" class="w-full sm:w-32" placeholder="订单 ID" @keyup.enter="searchUsages" />
            <Button size="sm" class="w-full sm:w-auto" :disabled="usagesLoading" @click="searchUsages">查询</Button>
          </div>

          <div class="max-h-[42vh] overflow-auto rounded-lg border border-border">
            <Table>
              <TableHeader class="border-b border-border bg-muted/40">
                <TableRow>
                  <TableHead class="px-3 py-2">用户</TableHead>
                  <TableHead class="px-3 py-2">订单</TableHead>
                  <TableHead class="px-3 py-2">数量</TableHead>
                  <TableHead class="px-3 py-2">状态</TableHead>
                  <TableHead class="px-3 py-2">日期</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-if="usagesLoading"><TableCell colspan="5" class="py-6 text-center text-muted-foreground">加载中…</TableCell></TableRow>
                <TableRow v-else-if="usages.length === 0"><TableCell colspan="5" class="py-6 text-center text-muted-foreground">暂无使用记录</TableCell></TableRow>
                <TableRow v-for="row in usages" :key="row.id" class="border-b border-border last:border-b-0">
                  <TableCell class="px-3 py-2.5 text-xs text-foreground">#{{ row.user_id }}</TableCell>
                  <TableCell class="px-3 py-2.5 text-xs text-foreground">#{{ row.order_id }}</TableCell>
                  <TableCell class="px-3 py-2.5 text-xs text-foreground">{{ row.quantity }}</TableCell>
                  <TableCell class="px-3 py-2.5">
                    <span class="inline-flex whitespace-nowrap rounded-full border px-2 py-0.5 text-[11px]" :class="usageStatusClass(row.status)">
                      {{ usageStatusLabel(row.status) }}
                    </span>
                  </TableCell>
                  <TableCell class="px-3 py-2.5 text-xs text-muted-foreground">{{ row.stat_date }}</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>

          <div class="flex flex-col gap-2 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
            <span>共 {{ usagesTotal }} 条 · 待支付占用会在取消或超时后释放，支付后计入消耗、不返还。</span>
            <div class="flex items-center gap-2">
              <Button size="sm" variant="outline" :disabled="usagesLoading || usagesPage <= 1" @click="changeUsagesPage(usagesPage - 1)">上一页</Button>
              <span class="whitespace-nowrap">{{ usagesPage }} / {{ usagesTotalPage }}</span>
              <Button size="sm" variant="outline" :disabled="usagesLoading || usagesPage >= usagesTotalPage" @click="changeUsagesPage(usagesPage + 1)">下一页</Button>
            </div>
          </div>
        </div>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
