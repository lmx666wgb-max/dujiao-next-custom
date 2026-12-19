<script setup lang="ts">
import { computed, ref, reactive, watch, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { sourceCollectAPI, type SourcePrefill } from '@/api/sourcecollect'
import type { AdminProduct, AdminCategory, AdminProductSKU, AdminPaymentChannel, LocalizedText } from '@/api/types'
import MediaPicker from '@/components/admin/MediaPicker.vue'
import RichEditor from '@/components/RichEditor.vue'
// image utils removed - MediaPicker handles image display
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import DialogCloseButton from '@/components/ui/DialogCloseButton.vue'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { notifyError } from '@/utils/notify'
import { confirmAction } from '@/utils/confirm'
import { getLocalizedText } from '@/utils/format'
import { buildAdminCategoryPath, createAdminCategoryChildCountMap, createAdminCategoryMap, flattenAdminCategories, isAdminProductCategorySelectable } from '@/utils/category'

const props = defineProps<{
  modelValue: boolean
  productId: number | null
  categories: AdminCategory[]
  siteCurrency: string
  supportedLocales: string[]
  sourceContext?: SourcePrefill | null
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  success: []
}>()

const { t, locale } = useI18n()
const submitting = ref(false)
const isEditing = ref(false)
const detailLoading = ref(false)
let productDetailRequestSeq = 0
const bindSourceOnCreate = ref(true)
const sourceLabel = computed(() => {
  if (locale.value === 'en-US') return { title: 'Source', bind: 'Bind this source after saving', linked: 'Prefilled from source' }
  if (locale.value === 'zh-TW') return { title: '貨源', bind: '保存後綁定此貨源', linked: '已從貨源帶入資料' }
  return { title: '货源', bind: '保存后绑定此货源', linked: '已从货源带入资料' }
})
const originalManualStockTotal = ref<number | null>(null)
const paymentChannels = ref<AdminPaymentChannel[]>([])
const editingIsMapped = ref(false)
const slugGenerating = ref(false)
let slugRequestSeq = 0
const initialCategoryID = ref<number | null>(null)
const newTag = ref('')
const currentLang = ref('zh-CN')
const formScrollRef = ref<HTMLElement | null>(null)
const activeSection = ref('product-section-basic')
const initialSnapshot = ref('')
const closeConfirmOpen = ref(false)

const formSections = computed(() => [
  { id: 'product-section-basic', label: t('admin.products.modal.sections.basic') },
  { id: 'product-section-pricing', label: t('admin.products.modal.sections.pricing') },
  { id: 'product-section-delivery', label: t('admin.products.modal.sections.delivery') },
  { id: 'product-section-content', label: t('admin.products.modal.sections.content') },
  { id: 'product-section-publish', label: t('admin.products.modal.sections.publish') },
])

const scrollToSection = (sectionId: string) => {
  const container = formScrollRef.value
  const target = document.getElementById(sectionId)
  if (!container || !target) return
  activeSection.value = sectionId
  const top = target.getBoundingClientRect().top - container.getBoundingClientRect().top + container.scrollTop - 12
  container.scrollTo({ top: Math.max(top, 0), behavior: 'smooth' })
}

const updateActiveSection = () => {
  const container = formScrollRef.value
  if (!container) return
  const threshold = container.getBoundingClientRect().top + 48
  let current = formSections.value[0]?.id || ''
  for (const section of formSections.value) {
    const target = document.getElementById(section.id)
    if (target && target.getBoundingClientRect().top <= threshold) {
      current = section.id
    }
  }
  activeSection.value = current
}

const languages = computed(() => [
  { code: 'zh-CN', name: t('admin.common.lang.zhCN') },
  { code: 'zh-TW', name: t('admin.common.lang.zhTW') },
  { code: 'en-US', name: t('admin.common.lang.enUS') },
])

const categoryMap = computed(() => createAdminCategoryMap(props.categories))
const categoryChildCountMap = computed(() => createAdminCategoryChildCountMap(props.categories))
const categoryOptions = computed(() => flattenAdminCategories(props.categories).map((item) => ({
  ...item,
  selectable: isProductCategorySelectable(item.category.id),
})))

const getCategoryOptionLabel = (category: AdminCategory) => {
  return buildAdminCategoryPath(category, categoryMap.value, (item) => getLocalizedText(item.name))
}

const getCategoryOptionName = (category: AdminCategory) => {
  return getLocalizedText(category.name)
}

const getCategoryLeafTip = () => {
  if (locale.value === 'en-US') {
    return 'Root categories with child categories cannot receive products directly. Choose a leaf category.'
  }
  if (locale.value === 'zh-TW') {
    return '已有二級分類的一級分類不能直接掛商品，請選擇末級分類'
  }
  return '已有二级分类的一级分类不能直接挂商品，请选择末级分类'
}

const getCategoryRequiredError = () => {
  if (locale.value === 'en-US') return 'Please select a category'
  if (locale.value === 'zh-TW') return '請選擇商品分類'
  return '请选择商品分类'
}

const isProductCategorySelectable = (categoryID: number | null | undefined) => {
  const normalizedCategoryID = Number(categoryID)
  if (!Number.isFinite(normalizedCategoryID) || normalizedCategoryID <= 0) return false

  const exactCategoryID = Math.floor(normalizedCategoryID)
  const category = categoryMap.value.get(exactCategoryID)
  if (!category) return false

  return isAdminProductCategorySelectable(category, categoryChildCountMap.value) || initialCategoryID.value === exactCategoryID
}

type SKUFormItem = {
  id: number
  sku_code: string
  spec_values: Record<string, string>
  spec_key_values: Record<string, string>
  price_amount: number
  cost_price_amount: number
  manual_stock_total: number
  // 打开编辑框时的库存；保存时未改动则不提交，后端保留期间被下单预占后的实时库存
  original_manual_stock_total: number | null
  // 返利比例（%）：空字符串表示继承商品/全站比例，0 表示该规格不参与返利
  affiliate_rate_percent: number | ''
  is_active: boolean
  sort_order: number
}

type AffiliateMode = 'inherit' | 'disabled' | 'custom'

type ComboDimensionValue = {
  key: string
  label: Record<string, string>
}

type ComboDimension = {
  key: string
  label: Record<string, string>
  values: ComboDimensionValue[]
}

type ComboMode = 'flat' | 'combo'

// 后端用 NULL 表示继承、0 表示不参与，接口以两位小数字符串返回，缺省/null 都视为继承。
const parseOptionalRate = (raw: unknown): number | '' => {
  if (raw === null || raw === undefined || raw === '') return ''
  const value = Number(raw)
  return Number.isFinite(value) ? value : ''
}

const resolveAffiliateMode = (raw: unknown): AffiliateMode => {
  const rate = parseOptionalRate(raw)
  if (rate === '') return 'inherit'
  return rate === 0 ? 'disabled' : 'custom'
}

const isValidAffiliateRate = (value: number) => Number.isFinite(value) && value >= 0 && value <= 100

type ManualFormField = {
  key: string
  type: string
  required: boolean
  label: LocalizedText
  placeholder: LocalizedText
  regex: string
  min: string
  max: string
  max_len: string
  options_text: string
}

const createEmptyLocaleText = () => ({
  'zh-CN': '',
  'zh-TW': '',
  'en-US': '',
})

// resolveEditableSKURows 把接口返回的 SKU 列表转换为表单可编辑的规格行。
//
// 单规格商品在后端固定表示为「恰好一行 DEFAULT」，它承载价格与库存，并不是一条用户可见的
// 规格。若把它填进规格列表，用户删掉它再保存时会被后端重新生成，表现为「关不掉规格配置」，
// 所以这里只隐藏「有且仅有一行且编码为 DEFAULT」的情况；多规格中恰好叫 DEFAULT 的自定义
// 编码属于真实规格，照常展示。
const resolveEditableSKURows = (product: AdminProduct): SKUFormItem[] => {
  const rows = Array.isArray(product.skus) ? product.skus : []
  const isSingleSpecMode = rows.length === 1 && String(rows[0]?.sku_code || '').trim().toUpperCase() === 'DEFAULT'
  if (isSingleSpecMode) return []
  return rows.map((item: AdminProductSKU) => createSKUFormItem(item))
}

const createSKUFormItem = (raw?: Partial<AdminProductSKU> & { spec_key_values?: Record<string, unknown> }): SKUFormItem => ({
  id: Number(raw?.id || 0),
  sku_code: String(raw?.sku_code || '').trim(),
  spec_values: {
    ...createEmptyLocaleText(),
    ...Object.keys(raw?.spec_values || {}).reduce((result: Record<string, string>, key) => {
      const text = String(raw?.spec_values?.[key] ?? '').trim()
      if (text) {
        result[key] = text
      }
      return result
    }, {}),
  },
  spec_key_values: Object.keys(raw?.spec_key_values || {}).reduce((result: Record<string, string>, key) => {
    const value = String(raw?.spec_key_values?.[key] ?? '').trim()
    if (value) result[key] = value
    return result
  }, {}),
  price_amount: Number(raw?.price_amount || 0),
  cost_price_amount: Number(raw?.cost_price_amount || 0),
  manual_stock_total: toSafeStockTotal(raw?.manual_stock_total),
  original_manual_stock_total: raw?.id ? toSafeStockTotal(raw?.manual_stock_total) : null,
  affiliate_rate_percent: parseOptionalRate(raw?.affiliate_rate_percent),
  is_active: raw?.is_active ?? true,
  sort_order: Number(raw?.sort_order || 0),
})

const form = reactive({
  id: 0,
  title: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' } as LocalizedText,
  slug: '',
  seo_meta: { keywords: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' }, description: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' } } as { keywords: LocalizedText; description: LocalizedText; [key: string]: LocalizedText },
  description: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' } as LocalizedText,
  content: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' } as LocalizedText,
  instructions: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' } as LocalizedText,
  price_amount: 0,
  cost_price_amount: 0,
  images: [] as string[],
  tags: [] as string[],
  purchase_type: 'member',
  min_purchase_quantity: '' as number | '',
  max_purchase_quantity: '' as number | '',
  stock_display_mode: 'exact',
  fulfillment_type: 'manual',
  manual_stock_total: 0,
  spec_mode: 'flat' as ComboMode,
  spec_dimensions: [] as ComboDimension[],
  skus: [] as SKUFormItem[],
  category_id: null as number | null,
  payment_channel_ids: [] as number[],
  affiliate_mode: 'disabled' as AffiliateMode,
  affiliate_rate_percent: '' as number | '',
  is_active: true,
  sort_order: 0,
  manual_form_schema: { fields: [] as ManualFormField[] },
})

const formSnapshot = () => JSON.stringify(form)
const captureInitialSnapshot = () => {
  initialSnapshot.value = formSnapshot()
}
const isFormDirty = computed(() => Boolean(initialSnapshot.value) && formSnapshot() !== initialSnapshot.value)
const hasSeoContent = computed(() =>
  ['zh-CN', 'zh-TW', 'en-US'].some((lang) => Boolean(form.seo_meta.keywords[lang] || form.seo_meta.description[lang]))
)

const loadPaymentChannels = async () => {
  try {
    const res = await adminAPI.getPaymentChannels({ page: 1, page_size: 200 })
    paymentChannels.value = (res.data?.data ?? []).filter((ch: AdminPaymentChannel) => ch.is_active)
  } catch {
    paymentChannels.value = []
  }
}

const parsePaymentChannelIDs = (raw: string | number[] | null | undefined): number[] => {
  if (!raw) return []
  if (Array.isArray(raw)) return raw.filter((id) => Number.isFinite(id) && id > 0)
  if (typeof raw === 'string') {
    const trimmed = raw.trim()
    if (!trimmed || trimmed === '[]') return []
    try {
      const parsed = JSON.parse(trimmed)
      if (Array.isArray(parsed)) return parsed.filter((id: unknown) => typeof id === 'number' && id > 0)
    } catch { /* ignore */ }
  }
  return []
}

const togglePaymentChannel = (channelId: number) => {
  const idx = form.payment_channel_ids.indexOf(channelId)
  if (idx >= 0) {
    form.payment_channel_ids.splice(idx, 1)
  } else {
    form.payment_channel_ids.push(channelId)
  }
}

const getCurrentLangName = () => {
  return languages.value.find((item) => item.code === currentLang.value)?.name || t('admin.common.lang.zhCN')
}

const emptyI18nString = () => ({ 'zh-CN': '', 'zh-TW': '', 'en-US': '' })

const normalizeSeoMeta = (raw: Record<string, LocalizedText> | null | undefined) => {
  if (!raw) return { keywords: emptyI18nString(), description: emptyI18nString() }
  const normalize = (val: string | LocalizedText | null | undefined) => {
    if (!val) return emptyI18nString()
    if (typeof val === 'string') {
      return { 'zh-CN': val, 'zh-TW': '', 'en-US': '' }
    }
    if (typeof val === 'object') {
      return { 'zh-CN': val['zh-CN'] || '', 'zh-TW': val['zh-TW'] || '', 'en-US': val['en-US'] || '' }
    }
    return emptyI18nString()
  }
  return {
    keywords: normalize(raw.keywords),
    description: normalize(raw.description),
  }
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

const createManualFormField = () => ({
  key: '',
  type: 'text',
  required: false,
  label: createEmptyLocaleText(),
  placeholder: createEmptyLocaleText(),
  regex: '',
  min: '',
  max: '',
  max_len: '',
  options_text: '',
})

const manualFieldTypeOptions = computed(() => [
  { value: 'text', label: t('admin.products.form.manualFormFieldTypes.text') },
  { value: 'textarea', label: t('admin.products.form.manualFormFieldTypes.textarea') },
  { value: 'phone', label: t('admin.products.form.manualFormFieldTypes.phone') },
  { value: 'email', label: t('admin.products.form.manualFormFieldTypes.email') },
  { value: 'number', label: t('admin.products.form.manualFormFieldTypes.number') },
  { value: 'select', label: t('admin.products.form.manualFormFieldTypes.select') },
  { value: 'radio', label: t('admin.products.form.manualFormFieldTypes.radio') },
  { value: 'checkbox', label: t('admin.products.form.manualFormFieldTypes.checkbox') },
])

const stockDisplayModeOptions = computed(() => [
  { value: 'exact', label: t('admin.products.form.stockDisplayModes.exact') },
  { value: 'status', label: t('admin.products.form.stockDisplayModes.status') },
  { value: 'range', label: t('admin.products.form.stockDisplayModes.range') },
  { value: 'hidden', label: t('admin.products.form.stockDisplayModes.hidden') },
])

const normalizeLocaleText = (value: unknown) => {
  const result: Record<string, string> = {}
  const obj = (value && typeof value === 'object' ? value : {}) as Record<string, string>
  for (const code of ['zh-CN', 'zh-TW', 'en-US']) {
    const text = String(obj[code] || '').trim()
    if (text) {
      result[code] = text
    }
  }
  return result
}

const normalizeSpecValues = (value: unknown) => {
  const result: Record<string, string> = {}
  if (!value || typeof value !== 'object') {
    return result
  }
  const obj = value as Record<string, unknown>
  Object.keys(obj).forEach((key) => {
    const text = String(obj[key] ?? '').trim()
    if (text) {
      result[key] = text
    }
  })
  return result
}

const parseManualOptions = (value: unknown) => {
  if (Array.isArray(value)) {
    return value.map((item) => String(item || '').trim()).filter(Boolean)
  }
  return []
}

const parseManualFormSchemaForEdit = (rawSchema: Record<string, unknown> | null | undefined) => {
  const rawFields = Array.isArray(rawSchema?.fields) ? (rawSchema!.fields as Record<string, unknown>[]) : []
  const fields = rawFields.map((rawField: Record<string, unknown>) => {
    const type = String(rawField?.type || 'text').trim() || 'text'
    return {
      key: String(rawField?.key || '').trim(),
      type,
      required: Boolean(rawField?.required),
      label: {
        ...createEmptyLocaleText(),
        ...((rawField?.label || {}) as Record<string, string>),
      },
      placeholder: {
        ...createEmptyLocaleText(),
        ...((rawField?.placeholder || {}) as Record<string, string>),
      },
      regex: String(rawField?.regex || '').trim(),
      min: rawField?.min == null ? '' : String(rawField.min),
      max: rawField?.max == null ? '' : String(rawField.max),
      max_len: rawField?.max_len == null ? '' : String(rawField.max_len),
      options_text: parseManualOptions(rawField?.options).join('\n'),
    }
  })
  return { fields }
}

const normalizeManualFormSchemaForSubmit = () => {
  if (form.fulfillment_type !== 'manual') {
    return { fields: [] }
  }
  const fields = (form.manual_form_schema?.fields || [])
    .map((field: ManualFormField) => {
      const key = String(field?.key || '').trim()
      const type = String(field?.type || 'text').trim() || 'text'
      if (!key) {
        return null
      }
      const normalized: Record<string, unknown> = {
        key,
        type,
        required: Boolean(field?.required),
      }
      const label = normalizeLocaleText(field?.label)
      if (Object.keys(label).length) {
        normalized.label = label
      }
      const placeholder = normalizeLocaleText(field?.placeholder)
      if (Object.keys(placeholder).length) {
        normalized.placeholder = placeholder
      }
      const regex = String(field?.regex || '').trim()
      if (regex) {
        normalized.regex = regex
      }
      const min = Number(field?.min)
      if (Number.isFinite(min) && field?.min !== '') {
        normalized.min = min
      }
      const max = Number(field?.max)
      if (Number.isFinite(max) && field?.max !== '') {
        normalized.max = max
      }
      const maxLen = Number(field?.max_len)
      if (Number.isInteger(maxLen) && maxLen > 0) {
        normalized.max_len = maxLen
      }
      if (type === 'select' || type === 'radio' || type === 'checkbox') {
        const options = String(field?.options_text || '')
          .split(/\n|,/)
          .map((item) => item.trim())
          .filter(Boolean)
        if (options.length) {
          normalized.options = Array.from(new Set(options))
        }
      }
      return normalized
    })
    .filter(Boolean)

  return { fields }
}

const addManualFormField = () => {
  form.manual_form_schema.fields.push(createManualFormField())
}

const removeManualFormField = (index: number) => {
  form.manual_form_schema.fields.splice(index, 1)
}

const addSKU = () => {
  form.skus.push(
    createSKUFormItem({
      sku_code: `SKU-${form.skus.length + 1}`,
      price_amount: Number(form.price_amount || 0),
      manual_stock_total: toSafeStockTotal(form.manual_stock_total),
      is_active: true,
      sort_order: form.skus.length,
    })
  )
}

const removeSKU = (index: number) => {
  form.skus.splice(index, 1)
}

const COMBO_LOCALES = ['zh-CN', 'zh-TW', 'en-US'] as const
let comboKeySeq = 0
const createComboKey = (prefix: string) =>
  `${prefix}_${Date.now().toString(36)}${(++comboKeySeq).toString(36)}${Math.random().toString(36).slice(2, 5)}`

const createEmptyComboLabel = (): Record<string, string> => ({ 'zh-CN': '', 'zh-TW': '', 'en-US': '' })

const normalizeComboLabelForEdit = (raw: unknown): Record<string, string> => {
  if (typeof raw === 'string') {
    return { 'zh-CN': raw.trim(), 'zh-TW': raw.trim(), 'en-US': raw.trim() }
  }
  const source = (raw && typeof raw === 'object' ? raw : {}) as Record<string, unknown>
  const result: Record<string, string> = {}
  for (const locale of COMBO_LOCALES) {
    const text = String(source[locale] ?? '').trim()
    if (text) result[locale] = text
  }
  if (!result['zh-CN']) {
    const fallback = Object.values(source).map((item) => String(item ?? '').trim()).find(Boolean)
    if (fallback) result['zh-CN'] = fallback
  }
  if (result['zh-CN']) {
    for (const locale of COMBO_LOCALES) {
      if (!result[locale]) result[locale] = result['zh-CN']
    }
  }
  return result
}

const normalizeComboLabelForSubmit = (label: Record<string, string>): Record<string, string> => {
  const zh = String(label?.['zh-CN'] || '').trim()
  const current = String(label?.[currentLang.value] || '').trim()
  const base = zh || current
  if (!base) {
    throw new Error(t('admin.products.errors.comboIncomplete'))
  }
  const result: Record<string, string> = { 'zh-CN': base }
  for (const locale of COMBO_LOCALES) {
    const text = String(label?.[locale] || '').trim()
    result[locale] = text || base
  }
  return result
}

const createComboDimension = (): ComboDimension => ({
  key: createComboKey('d'),
  label: { ...createEmptyComboLabel(), 'zh-CN': '' },
  values: [{ key: createComboKey('v'), label: createEmptyComboLabel() }],
})

const parseComboDimensionsForEdit = (raw: unknown): ComboDimension[] => {
  let source = raw
  if (typeof source === 'string') {
    try {
      source = JSON.parse(source)
    } catch {
      source = null
    }
  }
  const rows = Array.isArray(source)
    ? source
    : source && typeof source === 'object' && Array.isArray((source as Record<string, unknown>).dimensions)
      ? ((source as Record<string, unknown>).dimensions as unknown[])
      : []
  return rows.map((row) => {
    const dim = (row && typeof row === 'object' ? row : {}) as Record<string, unknown>
    const valueRows = Array.isArray(dim.values) ? dim.values : []
    const values = valueRows.map((valueRow) => {
      const value = (valueRow && typeof valueRow === 'object' ? valueRow : {}) as Record<string, unknown>
      return {
        key: String(value.key || '').trim() || createComboKey('v'),
        label: normalizeComboLabelForEdit(value.label),
      }
    })
    return {
      key: String(dim.key || '').trim() || createComboKey('d'),
      label: normalizeComboLabelForEdit(dim.label),
      values: values.length ? values : [{ key: createComboKey('v'), label: createEmptyComboLabel() }],
    }
  })
}

const addComboDimension = () => {
  if (editingIsMapped.value) return
  if (form.spec_dimensions.length >= 3) return
  form.spec_dimensions.push(createComboDimension())
}

const removeComboDimension = (index: number) => {
  if (editingIsMapped.value) return
  form.spec_dimensions.splice(index, 1)
}

const addComboValue = (dimensionIndex: number) => {
  if (editingIsMapped.value) return
  const dim = form.spec_dimensions[dimensionIndex]
  if (!dim || dim.values.length >= 30) return
  dim.values.push({ key: createComboKey('v'), label: createEmptyComboLabel() })
}

const removeComboValue = (dimensionIndex: number, valueIndex: number) => {
  if (editingIsMapped.value) return
  form.spec_dimensions[dimensionIndex]?.values.splice(valueIndex, 1)
}

const setSpecMode = (mode: ComboMode) => {
  if (editingIsMapped.value || form.spec_mode === mode) return
  form.spec_mode = mode
  if (mode === 'combo' && form.spec_dimensions.length === 0) {
    form.spec_dimensions.push(createComboDimension())
  }
}

const comboCandidateCount = computed(() => {
  if (!form.spec_dimensions.length) return 0
  return form.spec_dimensions.reduce((total, dim) => total * Math.max(dim.values.length, 0), 1)
})

const activeComboCount = computed(() => form.skus.filter((sku) => Boolean(sku.is_active)).length)

const comboKeyValuesKey = (values: Record<string, string>) =>
  Object.keys(values).sort().map((key) => `${key}=${values[key]}`).join('|')

const comboDisplayLabelForSku = (sku: SKUFormItem) => {
  const parts: string[] = []
  for (const dim of form.spec_dimensions) {
    const valueKey = sku.spec_key_values?.[dim.key]
    if (!valueKey) continue
    const value = dim.values.find((item) => item.key === valueKey)
    if (!value) continue
    const label = value.label?.[currentLang.value] || value.label?.['zh-CN'] || valueKey
    if (label) parts.push(label)
  }
  return parts.join(' / ') || sku.sku_code || '-'
}

const buildComboDimensionsForSubmit = () => {
  if (form.spec_mode !== 'combo') return {} as Record<string, unknown>
  if (!form.spec_dimensions.length) {
    throw new Error(t('admin.products.errors.comboIncomplete'))
  }
  if (form.spec_dimensions.length > 3) {
    throw new Error(t('admin.products.errors.comboIncomplete'))
  }
  if (comboCandidateCount.value > 200) {
    throw new Error(t('admin.products.errors.comboTooMany'))
  }
  const dimensions = form.spec_dimensions.map((dim) => {
    const label = normalizeComboLabelForSubmit(dim.label)
    if (!dim.values.length) {
      throw new Error(t('admin.products.errors.comboIncomplete'))
    }
    const seenLabels = new Set<string>()
    const values = dim.values.map((value) => {
      const valueLabel = normalizeComboLabelForSubmit(value.label)
      const labelKey = (valueLabel['zh-CN'] || '').toLowerCase()
      if (seenLabels.has(labelKey)) {
        throw new Error(t('admin.products.errors.comboDuplicateValue'))
      }
      seenLabels.add(labelKey)
      return { key: value.key, label: valueLabel }
    })
    return { key: dim.key, label, values }
  })
  return { version: 1, dimensions }
}

const generateComboSKUs = () => {
  if (editingIsMapped.value) return
  try {
    const payload = buildComboDimensionsForSubmit() as { dimensions?: Array<{ key: string; values: Array<{ key: string; label: Record<string, string> }> }> }
    const dims = payload.dimensions || []
    if (!dims.length) return
    const combos: Array<Record<string, string>> = []
    const walk = (dimensionIndex: number, picked: Record<string, string>) => {
      if (dimensionIndex >= dims.length) {
        combos.push({ ...picked })
        return
      }
      const dim = dims[dimensionIndex]!
      for (const value of dim.values) {
        walk(dimensionIndex + 1, { ...picked, [dim.key]: value.key })
      }
    }
    walk(0, {})
    if (combos.length > 200) {
      throw new Error(t('admin.products.errors.comboTooMany'))
    }

    const existingByKey = new Map<string, SKUFormItem>()
    for (const sku of form.skus) {
      if (sku.spec_key_values && Object.keys(sku.spec_key_values).length) {
        existingByKey.set(comboKeyValuesKey(sku.spec_key_values), sku)
      }
    }
    const usedCodes = new Set(form.skus.map((sku) => String(sku.sku_code || '').trim().toLowerCase()).filter(Boolean))
    let codeSeq = form.skus.length + 1
    const nextCode = () => {
      let candidate = `SKU-${codeSeq++}`
      while (usedCodes.has(candidate.toLowerCase())) {
        candidate = `SKU-${codeSeq++}`
      }
      usedCodes.add(candidate.toLowerCase())
      return candidate
    }

    const firstExisting = form.skus.find((sku) => Number(sku.price_amount || 0) > 0)
    const defaultPrice = Number(form.price_amount || 0) || Number(firstExisting?.price_amount || 0) || 0
    const defaultCost = Number(form.cost_price_amount || 0) || Number(firstExisting?.cost_price_amount || 0) || 0
    const defaultStock = form.fulfillment_type === 'manual' ? toSafeStockTotal(form.manual_stock_total) : 0

    const displayByLocale: Record<string, Record<string, string>> = { 'zh-CN': {}, 'zh-TW': {}, 'en-US': {} }
    for (const dim of dims) {
      for (const value of dim.values) {
        for (const locale of COMBO_LOCALES) {
          const text = value.label[locale] || value.label['zh-CN'] || value.key
          const localeMap = displayByLocale[locale]
          if (localeMap) localeMap[`${dim.key}:${value.key}`] = text
        }
      }
    }

    const nextSkus = combos.map((selection, index) => {
      const key = comboKeyValuesKey(selection)
      const existing = existingByKey.get(key)
      const specValues: Record<string, string> = {}
      for (const locale of COMBO_LOCALES) {
        const localeMap = displayByLocale[locale] || {}
        const parts = dims.map((dim) => {
          const valueKey = selection[dim.key] || ''
          return localeMap[`${dim.key}:${valueKey}`] || ''
        }).filter(Boolean)
        specValues[locale] = parts.join(' / ')
      }
      if (existing) {
        return {
          ...existing,
          spec_key_values: { ...selection },
          spec_values: specValues,
          sort_order: existing.sort_order || index,
        }
      }
      return createSKUFormItem({
        sku_code: nextCode(),
        spec_values: specValues,
        spec_key_values: { ...selection },
        price_amount: defaultPrice,
        cost_price_amount: defaultCost,
        manual_stock_total: defaultStock,
        is_active: true,
        sort_order: index,
      })
    })
    form.skus = nextSkus
  } catch (error) {
    notifyError(error instanceof Error ? error.message : t('admin.products.errors.comboIncomplete'))
  }
}

const removeComboSKU = (index: number) => {
  if (editingIsMapped.value) return
  form.skus.splice(index, 1)
}

// 商品级返利比例：继承 → null，不参与 → 0，自定义 → 校验后的数值。
// 必须显式提交 null：后端把缺省/null 都视为继承，但 0 必须与它区分开。
const resolveAffiliateRateForSubmit = (): number | null => {
  if (form.affiliate_mode === 'inherit') return null
  if (form.affiliate_mode === 'disabled') return 0
  const rate = Number(form.affiliate_rate_percent)
  if (form.affiliate_rate_percent === '' || !isValidAffiliateRate(rate)) {
    throw new Error(t('admin.products.errors.affiliateRateInvalid'))
  }
  return rate
}

const normalizeSKUsForSubmit = () => {
  if (!form.skus.length) {
    return [] as Array<Record<string, unknown>>
  }

  const seenCode = new Set<string>()
  const normalized = form.skus.map((item, index) => {
    const skuCode = String(item.sku_code || '').trim()
    if (!skuCode) {
      throw new Error(t('admin.products.errors.skuCodeRequired', { index: index + 1 }))
    }
    const codeKey = skuCode.toLowerCase()
    if (seenCode.has(codeKey)) {
      throw new Error(t('admin.products.errors.skuCodeDuplicate', { code: skuCode }))
    }
    seenCode.add(codeKey)

    const priceAmount = Number(item.price_amount)
    if (!Number.isFinite(priceAmount) || priceAmount <= 0) {
      throw new Error(t('admin.products.errors.skuPriceInvalid', { index: index + 1 }))
    }

    const isActive = Boolean(item.is_active)
    const manualStockTotal = form.fulfillment_type === 'manual' ? toSafeStockTotal(item.manual_stock_total) : 0
    const stockUnchanged = item.id > 0 && form.fulfillment_type === 'manual' && manualStockTotal === item.original_manual_stock_total
    const specValues = normalizeSpecValues(item.spec_values)
    const specKeyValues = Object.keys(item.spec_key_values || {}).reduce((result: Record<string, string>, key) => {
      const value = String(item.spec_key_values?.[key] || '').trim()
      if (value) result[key] = value
      return result
    }, {})
    if (form.spec_mode === 'combo') {
      if (!form.spec_dimensions.length) {
        throw new Error(t('admin.products.errors.comboIncomplete'))
      }
      for (const dim of form.spec_dimensions) {
        if (!specKeyValues[dim.key]) {
          throw new Error(t('admin.products.errors.comboNeedGenerate'))
        }
      }
    }
    const skuAffiliateRate = parseOptionalRate(item.affiliate_rate_percent)
    if (skuAffiliateRate !== '' && !isValidAffiliateRate(skuAffiliateRate)) {
      throw new Error(t('admin.products.errors.skuAffiliateRateInvalid', { index: index + 1 }))
    }

    return {
      id: item.id > 0 ? item.id : undefined,
      sku_code: skuCode,
      spec_values: specValues,
      ...(form.spec_mode === 'combo' ? { spec_key_values: specKeyValues } : {}),
      price_amount: priceAmount,
      cost_price_amount: Number(item.cost_price_amount) || 0,
      manual_stock_total: stockUnchanged ? undefined : manualStockTotal,
      affiliate_rate_percent: skuAffiliateRate === '' ? null : skuAffiliateRate,
      is_active: isActive,
      sort_order: Number(item.sort_order) || 0,
    }
  })

  if (!normalized.some((item) => item.is_active)) {
    throw new Error(t('admin.products.errors.skuNeedActive'))
  }
  return normalized
}

const isTextLikeField = (fieldType: string) => {
  return fieldType === 'text' || fieldType === 'textarea' || fieldType === 'phone' || fieldType === 'email'
}

const randomFiveDigitSlug = () => String(Math.floor(10000 + Math.random() * 90000))

const fillAutoSlug = async () => {
  const requestId = ++slugRequestSeq
  const localCandidate = randomFiveDigitSlug()
  slugGenerating.value = true
  if (!form.slug) form.slug = localCandidate
  try {
    const res = await adminAPI.generateProductSlug()
    const generated = String(res?.data?.data?.slug || '').trim()
    if (requestId !== slugRequestSeq) return
    if (generated && (!form.slug || form.slug === localCandidate)) {
      form.slug = generated
    }
  } catch {
    // 接口失败时保留本地候选；保存仍由后端兜底生成/查重。
  } finally {
    if (requestId === slugRequestSeq) slugGenerating.value = false
  }
}

const resetForm = async () => {
  initialCategoryID.value = null
  originalManualStockTotal.value = null
  Object.assign(form, {
    id: 0,
    title: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
    slug: '',
    seo_meta: { keywords: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' }, description: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' } },
    description: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
    content: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
    instructions: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
    price_amount: 0,
    cost_price_amount: 0,
    images: [],
    tags: [],
    purchase_type: 'member',
    min_purchase_quantity: '',
    max_purchase_quantity: '',
    stock_display_mode: 'exact',
    fulfillment_type: 'manual',
    manual_stock_total: 0,
    spec_mode: 'flat',
    spec_dimensions: [],
    skus: [],
    category_id: null,
    payment_channel_ids: [],
    affiliate_mode: 'disabled',
    affiliate_rate_percent: '',
    is_active: true,
    sort_order: 0,
    manual_form_schema: { fields: [] },
  })
  await fillAutoSlug()
  const source = props.sourceContext
  if (source) {
    bindSourceOnCreate.value = source.default_bind_on_create !== false
    form.title['zh-CN'] = String(source.name || '')
    const html = String(source.description_html || source.description || '')
    form.content['zh-CN'] = html
    form.description['zh-CN'] = String(source.description || '').slice(0, 300)
    form.price_amount = Number(source.suggested_price || 0)
    form.cost_price_amount = Number(source.source_price || 0)
    form.manual_stock_total = Number(source.suggested_stock ?? 0)
    form.is_active = !source.default_inactive
    form.fulfillment_type = 'manual'
    form.spec_mode = 'flat'
    form.spec_dimensions = []
    form.skus = []
  }
  captureInitialSnapshot()
}

const populateForm = (product: AdminProduct) => {
  slugRequestSeq++
  slugGenerating.value = false
  initialCategoryID.value = Number(product.category_id || 0) || null
  originalManualStockTotal.value = resolveManualStockMetrics(product).total
  let imagesList: string[] = []
  if (product.images) {
    if (Array.isArray(product.images)) {
      imagesList = product.images
    } else if ((product.images as any).images && Array.isArray((product.images as any).images)) {
      imagesList = (product.images as any).images
    }
  }

  let tagsList: string[] = []
  if (product.tags) {
    if (Array.isArray(product.tags)) {
      tagsList = product.tags
    } else if ((product.tags as any).tags && Array.isArray((product.tags as any).tags)) {
      tagsList = (product.tags as any).tags
    }
  }

  const comboDims = parseComboDimensionsForEdit((product as any).spec_dimensions)
  Object.assign(form, {
    spec_mode: (comboDims.length ? 'combo' : 'flat') as ComboMode,
    spec_dimensions: comboDims,
    id: product.id,
    title: product.title || { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
    slug: product.slug,
    seo_meta: normalizeSeoMeta(product.seo_meta),
    description: product.description || { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
    content: product.content || { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
    instructions: (product as AdminProduct & { instructions?: LocalizedText }).instructions || { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
    price_amount: Number(product.price_amount || 0),
    cost_price_amount: Number(product.cost_price_amount || 0),
    images: imagesList,
    tags: tagsList,
    purchase_type: product.purchase_type || 'member',
    min_purchase_quantity: Number(product.min_purchase_quantity || 0) > 0 ? Math.floor(Number(product.min_purchase_quantity || 0)) : '',
    max_purchase_quantity: Number(product.max_purchase_quantity || 0) > 0 ? Math.floor(Number(product.max_purchase_quantity || 0)) : '',
    stock_display_mode: product.stock_display_mode || 'exact',
    fulfillment_type: product.fulfillment_type || 'manual',
    manual_stock_total: resolveManualStockMetrics(product).total,
    skus: resolveEditableSKURows(product),
    category_id: Number(product.category_id || 0) || null,
    payment_channel_ids: parsePaymentChannelIDs(product.payment_channel_ids),
    affiliate_mode: resolveAffiliateMode(product.affiliate_rate_percent),
    affiliate_rate_percent: resolveAffiliateMode(product.affiliate_rate_percent) === 'custom' ? parseOptionalRate(product.affiliate_rate_percent) : '',
    is_active: product.is_active ?? true,
    sort_order: Number(product.sort_order || 0),
    manual_form_schema: parseManualFormSchemaForEdit(product.manual_form_schema),
  })
  captureInitialSnapshot()
}

const closeModal = () => {
  emit('update:modelValue', false)
}

const requestClose = async () => {
  if (submitting.value || closeConfirmOpen.value) return
  if (detailLoading.value || !isFormDirty.value) {
    closeModal()
    return
  }
  closeConfirmOpen.value = true
  try {
    const confirmed = await confirmAction({
      title: t('admin.products.modal.discardTitle'),
      description: t('admin.products.modal.discardDescription'),
      confirmText: t('admin.products.modal.discardConfirm'),
      cancelText: t('admin.products.modal.discardCancel'),
      variant: 'destructive',
    })
    if (confirmed) closeModal()
  } finally {
    closeConfirmOpen.value = false
  }
}

const handleBeforeUnload = (event: BeforeUnloadEvent) => {
  if (!props.modelValue || !isFormDirty.value) return
  event.preventDefault()
  event.returnValue = ''
}

onMounted(() => {
  window.addEventListener('beforeunload', handleBeforeUnload)
})

onBeforeUnmount(() => {
  window.removeEventListener('beforeunload', handleBeforeUnload)
})

onBeforeRouteLeave(async () => {
  if (!props.modelValue || submitting.value || !isFormDirty.value) return true
  if (closeConfirmOpen.value) return false
  closeConfirmOpen.value = true
  try {
    return await confirmAction({
      title: t('admin.products.modal.discardTitle'),
      description: t('admin.products.modal.discardDescription'),
      confirmText: t('admin.products.modal.discardConfirm'),
      cancelText: t('admin.products.modal.discardCancel'),
      variant: 'destructive',
    })
  } finally {
    closeConfirmOpen.value = false
  }
})

const handleSubmit = async () => {
  if (detailLoading.value || submitting.value) return
  submitting.value = true
  try {
    const normalizedCategoryID = Number(form.category_id)
    if (!Number.isFinite(normalizedCategoryID) || normalizedCategoryID <= 0) {
      throw new Error(getCategoryRequiredError())
    }
    if (!isProductCategorySelectable(normalizedCategoryID)) {
      throw new Error(getCategoryLeafTip())
    }

    const normalizedSKUs = normalizeSKUsForSubmit()
    const activeSKU = normalizedSKUs.find((item) => item.is_active)
    let effectivePrice = Number(form.price_amount)
    let effectiveCostPrice = Number(form.cost_price_amount)
    if (normalizedSKUs.length > 0) {
      const priceSource = activeSKU || normalizedSKUs[0]!
      effectivePrice = Number(priceSource.price_amount)
      effectiveCostPrice = Number(priceSource.cost_price_amount || 0)
    }
    const normalizedMinPurchaseQuantity = Number(form.min_purchase_quantity)
    const normalizedMaxPurchaseQuantity = Number(form.max_purchase_quantity)
    const minPurchaseQuantityValue = Number.isFinite(normalizedMinPurchaseQuantity) && normalizedMinPurchaseQuantity > 0
      ? Math.floor(normalizedMinPurchaseQuantity)
      : 0
    const maxPurchaseQuantityValue = Number.isFinite(normalizedMaxPurchaseQuantity) && normalizedMaxPurchaseQuantity > 0
      ? Math.floor(normalizedMaxPurchaseQuantity)
      : 0
    if (minPurchaseQuantityValue > 0 && maxPurchaseQuantityValue > 0 && minPurchaseQuantityValue > maxPurchaseQuantityValue) {
      throw new Error(t('admin.products.form.purchaseLimitInvalid'))
    }
    const effectiveManualStockTotal = normalizedSKUs.length
      ? (() => {
          const activeRows = normalizedSKUs.filter((item) => item.is_active)
          const stockOf = (item: (typeof activeRows)[number]) =>
            toSafeStockTotal(item.manual_stock_total ?? form.skus.find((sku) => sku.id === item.id)?.original_manual_stock_total)
          if (activeRows.some((item) => stockOf(item) === -1)) {
            return -1
          }
          return activeRows.reduce((sum, item) => sum + stockOf(item), 0)
        })()
      : toSafeStockTotal(form.manual_stock_total)
    const productStockUnchanged = isEditing.value && !normalizedSKUs.length && effectiveManualStockTotal === originalManualStockTotal.value

    const payload = {
      spec_dimensions: buildComboDimensionsForSubmit(),
      slug: String(form.slug || '').trim(),
      category_id: Math.floor(normalizedCategoryID),
      seo_meta: form.seo_meta,
      title: form.title,
      description: form.description,
      content: form.content,
      instructions: form.instructions,
      price_amount: effectivePrice,
      cost_price_amount: effectiveCostPrice,
      images: form.images,
      tags: form.tags,
      purchase_type: form.purchase_type,
      min_purchase_quantity: minPurchaseQuantityValue,
      max_purchase_quantity: maxPurchaseQuantityValue,
      stock_display_mode: form.stock_display_mode,
      fulfillment_type: form.fulfillment_type,
      manual_stock_total: productStockUnchanged ? undefined : effectiveManualStockTotal,
      skus: normalizedSKUs,
      payment_channel_ids: form.payment_channel_ids.length > 0 ? form.payment_channel_ids : [],
      affiliate_rate_percent: resolveAffiliateRateForSubmit(),
      is_active: form.is_active,
      sort_order: Number(form.sort_order) || 0,
      manual_form_schema: normalizeManualFormSchemaForSubmit(),
    }

    let createdProductId = 0
    if (isEditing.value) {
      await adminAPI.updateProduct(form.id, payload as unknown as Partial<AdminProduct>)
    } else {
      const createRes: any = await adminAPI.createProduct(payload as unknown as Partial<AdminProduct>)
      const created = createRes?.data?.data
      createdProductId = Number(created?.id || 0)
      if (createdProductId && props.sourceContext && bindSourceOnCreate.value) {
        let createdSkus: any[] = Array.isArray(created?.skus) ? created.skus : []
        if (!createdSkus.length) {
          try {
            const detailRes: any = await adminAPI.getProduct(createdProductId)
            createdSkus = Array.isArray(detailRes?.data?.data?.skus) ? detailRes.data.data.skus : []
          } catch { /* 商品已创建，规格读取失败时保留未绑定状态 */ }
        }
        const activeSkus = createdSkus.filter((sku: any) => sku && Number(sku.id) > 0 && sku.is_active !== false)
        let bound = 0
        for (const sku of activeSkus) {
          try {
            await sourceCollectAPI.createBinding({
              local_sku_id: Number(sku.id),
              source_goods_id: props.sourceContext.goods_id,
            })
            bound++
          } catch (bindErr: any) {
            if (!isNotifiedError(bindErr)) {
              notifyError(bindErr?.message || '货源绑定失败')
            }
          }
        }
        if (activeSkus.length && bound === 0) {
          notifyError('商品已创建，但货源绑定失败，请到货源绑定页重试')
        }
      }
    }
    closeModal()
    emit('success')
  } catch (err: any) {
    if (isNotifiedError(err)) return
    notifyError(t('admin.products.errors.operationFailed', { message: err?.message || '' }))
  } finally {
    submitting.value = false
  }
}

const addTag = () => {
  if (newTag.value.trim() && !form.tags.includes(newTag.value.trim())) {
    form.tags.push(newTag.value.trim())
    newTag.value = ''
  }
}

const removeTag = (index: number) => {
  form.tags.splice(index, 1)
}

const loadProductForEdit = async (id: number) => {
  const seq = ++productDetailRequestSeq
  detailLoading.value = true
  try {
    const res = await adminAPI.getProduct(id)
    if (seq !== productDetailRequestSeq || !props.modelValue) return
    const product = res.data.data
    editingIsMapped.value = Boolean(product.is_mapped)
    populateForm(product)
    await nextTick()
    formScrollRef.value?.scrollTo({ top: 0 })
    updateActiveSection()
  } catch (err: any) {
    if (seq !== productDetailRequestSeq || !props.modelValue) return
    if (isNotifiedError(err)) return
    notifyError(t('admin.products.errors.operationFailed', { message: err?.message || '' }))
    closeModal()
  } finally {
    if (seq === productDetailRequestSeq) {
      detailLoading.value = false
    }
  }
}

// 统一监听打开状态与商品 ID，避免两个 watcher 重复请求或在加载期间显示空表单。
watch(
  () => [props.modelValue, props.productId] as const,
  async ([visible, newId]) => {
    if (!visible) {
      productDetailRequestSeq++
      detailLoading.value = false
      return
    }
    currentLang.value = 'zh-CN'
    const editMode = newId != null && newId > 0
    if (editMode) {
      isEditing.value = true
      detailLoading.value = true
    }
    await nextTick()
    formScrollRef.value?.scrollTo({ top: 0 })
    activeSection.value = formSections.value[0]?.id || 'product-section-basic'
    if (paymentChannels.value.length === 0) {
      loadPaymentChannels()
    }
    if (editMode) {
      await loadProductForEdit(newId as number)
    } else {
      productDetailRequestSeq++
      detailLoading.value = false
      isEditing.value = false
      editingIsMapped.value = false
      await resetForm()
      nextTick(updateActiveSection)
    }
  }
)
</script>

<template>
  <Dialog :open="modelValue" @update:open="(value) => { if (!value && !closeConfirmOpen) requestClose() }">
    <DialogContent
      :show-close="false"
      class="flex h-[100dvh] max-h-[100dvh] w-screen max-w-none grid-cols-1 flex-col gap-0 overflow-hidden rounded-none border-0 p-0 md:left-1/2 md:top-1/2 md:h-auto md:max-h-[calc(100dvh-2rem)] md:w-[calc(100vw-1rem)] md:max-w-5xl md:-translate-x-1/2 md:-translate-y-1/2 md:rounded-xl md:border"
      @interact-outside="(e) => e.preventDefault()"
    >
      <header class="flex shrink-0 flex-col gap-3 border-b border-border bg-background/95 px-4 py-3 backdrop-blur sm:px-6 sm:py-4">
        <div class="flex items-start justify-between gap-3">
          <DialogHeader class="min-w-0 text-left">
            <DialogTitle class="text-ui-xl">{{ isEditing ? t('admin.products.modal.editTitle') : t('admin.products.modal.createTitle') }}</DialogTitle>
            <p class="mt-1 truncate text-ui-xs text-muted-foreground">{{ t('admin.products.modal.editHint') }}</p>
          </DialogHeader>
          <DialogCloseButton
            class="-mr-1 shrink-0"
            :label="t('admin.common.close')"
            @click="requestClose"
          />
        </div>
        <div class="flex gap-1 overflow-x-auto pb-0.5 sm:gap-2">
          <button
            v-for="lang in languages"
            :key="lang.code"
            type="button"
            class="h-11 shrink-0 rounded-lg px-3 text-ui-sm font-medium transition-colors sm:h-9 sm:px-4"
            :class="currentLang === lang.code ? 'bg-primary/10 text-primary' : 'text-muted-foreground hover:bg-secondary hover:text-foreground'"
            @click="currentLang = lang.code"
          >
            {{ lang.name }}
          </button>
        </div>
        <div
          v-if="sourceContext && !isEditing"
          class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-muted/30 px-3 py-2 text-xs"
        >
          <div class="flex min-w-0 items-center gap-2">
            <span class="shrink-0 rounded-full bg-primary/10 px-2 py-0.5 font-medium text-primary">{{ sourceLabel.linked }}</span>
            <span class="truncate text-muted-foreground">{{ sourceLabel.title }}：{{ sourceContext.site_name }} · {{ sourceContext.name }}</span>
          </div>
          <label class="flex shrink-0 cursor-pointer items-center gap-2 text-foreground">
            <Checkbox v-model="bindSourceOnCreate" />
            <span>{{ sourceLabel.bind }}</span>
          </label>
        </div>
      </header>
      <form id="product-edit-form" class="flex min-h-0 flex-1 flex-col" :aria-busy="detailLoading" @submit.prevent="handleSubmit">
        <div class="flex min-h-0 flex-1">
          <nav class="hidden w-40 shrink-0 overflow-y-auto border-r border-border px-2 py-4 md:block" :aria-label="t('admin.products.modal.sections.label')">
            <button
              v-for="section in formSections"
              :key="section.id"
              type="button"
              class="mb-1 flex min-h-9 w-full items-center rounded-lg px-3 text-left text-ui-sm transition-colors"
              :class="activeSection === section.id ? 'bg-primary/10 font-semibold text-primary' : 'text-muted-foreground hover:bg-secondary hover:text-foreground'"
              @click="scrollToSection(section.id)"
            >
              {{ section.label }}
            </button>
          </nav>
          <div ref="formScrollRef" class="min-h-0 flex-1 overflow-y-auto scroll-smooth px-4 py-4 sm:px-6" @scroll.passive="updateActiveSection">
            <div class="sticky top-0 z-10 -mx-4 mb-4 flex gap-1 overflow-x-auto border-b border-border bg-background/95 px-4 py-2 backdrop-blur md:hidden">
              <button
                v-for="section in formSections"
                :key="section.id"
                type="button"
                class="h-9 shrink-0 rounded-full px-3 text-ui-xs transition-colors"
                :class="activeSection === section.id ? 'bg-primary/10 font-semibold text-primary' : 'text-muted-foreground hover:bg-secondary'"
                @click="scrollToSection(section.id)"
              >
                {{ section.label }}
              </button>
            </div>
            <div v-if="detailLoading" class="flex min-h-[240px] flex-col items-center justify-center gap-3 py-12 text-ui-sm text-muted-foreground" role="status" aria-live="polite">
              <span class="h-5 w-5 animate-spin rounded-full border-2 border-current border-t-transparent" aria-hidden="true"></span>
              <span>{{ t('admin.common.loading') }}</span>
            </div>
            <div v-else class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div id="product-section-basic" class="col-span-1 md:col-span-2 scroll-mt-4">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.title', { lang: getCurrentLangName() }) }}</label>
            <Input v-model="form.title[currentLang]" required :placeholder="t('admin.products.form.titlePlaceholder')" />
          </div>

          <div class="col-span-1">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.slug') }}</label>
            <Input v-model="form.slug" :placeholder="t('admin.products.form.slugPlaceholder')" />
            <p class="mt-1 text-ui-xs text-muted-foreground">{{ slugGenerating ? t('admin.products.form.slugGenerating') : t('admin.products.form.slugTip') }}</p>
          </div>

          <div class="col-span-1">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.category') }}</label>
            <Select
              :model-value="form.category_id ? String(form.category_id) : '__none__'"
              @update:modelValue="(value) => { form.category_id = value && value !== '__none__' ? Number(value) : null }"
            >
              <SelectTrigger class="h-9 w-full">
                <SelectValue :placeholder="t('admin.products.form.categoryPlaceholder')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">{{ t('admin.products.form.categoryPlaceholder') }}</SelectItem>
                <SelectItem
                  v-for="item in categoryOptions"
                  :key="item.category.id"
                  :value="String(item.category.id)"
                  :disabled="!item.selectable"
                  :class="item.depth > 0 ? 'pl-6' : ''"
                >
                  {{ item.depth > 0 ? getCategoryOptionName(item.category) : getCategoryOptionLabel(item.category) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <p class="mt-1 text-ui-xs text-muted-foreground">{{ getCategoryLeafTip() }}</p>
          </div>

          <details class="col-span-1 rounded-xl md:col-span-2 border border-border bg-muted/20 p-4" :open="hasSeoContent">
            <summary class="cursor-pointer select-none text-ui-sm font-semibold text-foreground">{{ t('admin.products.form.seoMeta') }}</summary>
            <div class="mt-4 space-y-4">
              <div>
                <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.seoMetaKeywords', { lang: getCurrentLangName() }) }}</label>
                <Input v-model="form.seo_meta.keywords[currentLang]" :placeholder="t('admin.products.form.seoMetaKeywordsPlaceholder')" />
                <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.seoMetaKeywordsTip') }}</p>
              </div>
              <div>
                <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.seoMetaDescription', { lang: getCurrentLangName() }) }}</label>
                <Textarea v-model="form.seo_meta.description[currentLang]" :placeholder="t('admin.products.form.seoMetaDescriptionPlaceholder')" class="min-h-[80px]" />
                <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.seoMetaDescriptionTip') }}</p>
              </div>
            </div>
          </details>


          <div class="col-span-1">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.purchaseType') }}</label>
            <Select v-model="form.purchase_type">
              <SelectTrigger class="h-9 w-full">
                <SelectValue :placeholder="t('admin.products.purchaseType.member')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="member">{{ t('admin.products.purchaseType.member') }}</SelectItem>
                <SelectItem value="guest">{{ t('admin.products.purchaseType.guest') }}</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="col-span-1">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.minPurchaseQuantity') }}</label>
            <Input
              v-model.number="form.min_purchase_quantity"
              type="number"
              min="1"
              :placeholder="t('admin.products.form.minPurchaseQuantityPlaceholder')"
            />
            <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.minPurchaseQuantityTip') }}</p>
          </div>

          <div class="col-span-1">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.maxPurchaseQuantity') }}</label>
            <Input
              v-model.number="form.max_purchase_quantity"
              type="number"
              min="1"
              :placeholder="t('admin.products.form.maxPurchaseQuantityPlaceholder')"
            />
            <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.maxPurchaseQuantityTip') }}</p>
          </div>

          <div class="col-span-1">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.stockDisplayMode') }}</label>
            <Select v-model="form.stock_display_mode">
              <SelectTrigger class="h-9 w-full">
                <SelectValue :placeholder="t('admin.products.form.stockDisplayModes.exact')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="item in stockDisplayModeOptions" :key="item.value" :value="item.value">
                  {{ item.label }}
                </SelectItem>
              </SelectContent>
            </Select>
            <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.stockDisplayModeTip') }}</p>
          </div>

          <div class="col-span-1">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.fulfillmentType') }}</label>
            <Select v-model="form.fulfillment_type" :disabled="editingIsMapped">
              <SelectTrigger class="h-9 w-full">
                <SelectValue :placeholder="t('admin.products.fulfillmentType.manual')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="manual">{{ t('admin.products.fulfillmentType.manual') }}</SelectItem>
                <SelectItem value="auto">{{ t('admin.products.fulfillmentType.auto') }}</SelectItem>
              </SelectContent>
            </Select>
            <p v-if="editingIsMapped" class="mt-1 text-ui-xs text-indigo-600">{{ t('admin.products.mappedFulfillmentLocked') }}</p>
          </div>

          <div class="col-span-1">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.manualStockTotal') }}</label>
            <Input
              v-model.number="form.manual_stock_total"
              type="number"
              min="-1"
              :placeholder="t('admin.products.form.manualStockTotalPlaceholder')"
              :disabled="form.skus.length > 0"
            />
            <p v-if="form.skus.length > 0" class="mt-1 text-ui-xs text-muted-foreground">
              {{ t('admin.products.form.manualStockTotalSkuTip') }}
            </p>
            <p v-else class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.manualStockTotalTip') }}</p>
          </div>

          <div id="product-section-pricing" class="col-span-1 scroll-mt-4">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.priceAmount') }}</label>
            <Input
              v-model.number="form.price_amount"
              type="number"
              step="0.01"
              min="0"
              required
              :placeholder="t('admin.products.form.priceAmountPlaceholder')"
              :disabled="form.skus.length > 0"
            />
            <p v-if="form.skus.length > 0" class="mt-1 text-ui-xs text-muted-foreground">
              {{ t('admin.products.form.priceAmountSkuTip') }}
            </p>
            <p v-else class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.priceAmountTip') }}</p>
          </div>

          <div class="col-span-1">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.costPriceAmount') }}</label>
            <Input
              v-model.number="form.cost_price_amount"
              type="number"
              step="0.01"
              min="0"
              :placeholder="t('admin.products.form.costPriceAmountPlaceholder')"
              :disabled="form.skus.length > 0 || editingIsMapped"
            />
            <p v-if="form.skus.length > 0" class="mt-1 text-ui-xs text-muted-foreground">
              {{ t('admin.products.form.costPriceAmountSkuTip') }}
            </p>
            <p v-else-if="editingIsMapped" class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.costPriceAutoFromUpstream') }}</p>
          </div>

          <div class="col-span-1">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.sortOrder') }}</label>
            <Input v-model.number="form.sort_order" type="number" placeholder="0" />
            <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.sortTip') }}</p>
          </div>

          <div id="product-section-delivery" class="col-span-1 space-y-6 scroll-mt-4 md:col-span-2">
          <div v-if="form.fulfillment_type === 'manual' || editingIsMapped" class="rounded-xl border border-border bg-muted/20 p-4 space-y-4">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-ui-sm font-semibold text-foreground">{{ t('admin.products.form.manualFormSchemaTitle') }}</h3>
                <p class="text-ui-xs text-muted-foreground mt-1">{{ t('admin.products.form.manualFormSchemaTip') }}</p>
                <p v-if="editingIsMapped" class="mt-1 text-ui-xs text-indigo-600">{{ t('admin.products.mappedFormSchemaLocked') }}</p>
              </div>
              <Button v-if="!editingIsMapped" type="button" size="sm" variant="outline" @click="addManualFormField">
                {{ t('admin.products.form.manualFormAddField') }}
              </Button>
            </div>

            <div v-if="!form.manual_form_schema.fields.length" class="rounded-lg border border-dashed border-border p-4 text-ui-xs text-muted-foreground">
              {{ t('admin.products.form.manualFormEmpty') }}
            </div>

            <div v-for="(field, index) in form.manual_form_schema.fields" :key="index" class="rounded-lg border border-border bg-background p-4 space-y-3">
              <div class="flex items-center justify-between">
                <div class="text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.manualFormFieldTitle', { index: index + 1 }) }}</div>
                <Button v-if="!editingIsMapped" type="button" variant="destructive-soft" size="sm" @click="removeManualFormField(index)">
                  {{ t('admin.products.form.manualFormRemoveField') }}
                </Button>
              </div>

              <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
                <div>
                  <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.manualFormFieldKey') }}</label>
                  <Input v-model="field.key" :placeholder="t('admin.products.form.manualFormFieldKeyPlaceholder')" :disabled="editingIsMapped" />
                </div>
                <div>
                  <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.manualFormFieldType') }}</label>
                  <Select v-model="field.type" :disabled="editingIsMapped">
                    <SelectTrigger class="h-9">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem v-for="typeItem in manualFieldTypeOptions" :key="typeItem.value" :value="typeItem.value">{{ typeItem.label }}</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <div class="flex items-end">
                  <div class="inline-flex items-center gap-2">
                    <Switch v-model="field.required" :disabled="editingIsMapped" />
                    <Label class="text-ui-sm text-muted-foreground">{{ t('admin.products.form.manualFormFieldRequired') }}</Label>
                  </div>
                </div>
              </div>

              <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                <div>
                  <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.manualFormFieldLabel', { lang: getCurrentLangName() }) }}</label>
                  <Input v-model="field.label[currentLang]" :placeholder="t('admin.products.form.manualFormFieldLabelPlaceholder')" :disabled="editingIsMapped" />
                </div>
                <div>
                  <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.manualFormFieldPlaceholder', { lang: getCurrentLangName() }) }}</label>
                  <Input v-model="field.placeholder[currentLang]" :placeholder="t('admin.products.form.manualFormFieldPlaceholderPlaceholder')" :disabled="editingIsMapped" />
                </div>
              </div>

              <div v-if="isTextLikeField(field.type)" class="grid grid-cols-1 md:grid-cols-2 gap-3">
                <div>
                  <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.manualFormFieldRegex') }}</label>
                  <Input v-model="field.regex" :placeholder="t('admin.products.form.manualFormFieldRegexPlaceholder')" :disabled="editingIsMapped" />
                </div>
                <div>
                  <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.manualFormFieldMaxLength') }}</label>
                  <Input v-model="field.max_len" type="number" min="1" :placeholder="t('admin.products.form.manualFormFieldMaxLengthPlaceholder')" :disabled="editingIsMapped" />
                </div>
              </div>

              <div v-if="field.type === 'number'" class="grid grid-cols-1 md:grid-cols-2 gap-3">
                <div>
                  <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.manualFormFieldMin') }}</label>
                  <Input v-model="field.min" type="number" :placeholder="t('admin.products.form.manualFormFieldMinPlaceholder')" :disabled="editingIsMapped" />
                </div>
                <div>
                  <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.manualFormFieldMax') }}</label>
                  <Input v-model="field.max" type="number" :placeholder="t('admin.products.form.manualFormFieldMaxPlaceholder')" :disabled="editingIsMapped" />
                </div>
              </div>

              <div v-if="field.type === 'select' || field.type === 'radio' || field.type === 'checkbox'">
                <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.manualFormFieldOptions') }}</label>
                <Textarea v-model="field.options_text" rows="4" :placeholder="t('admin.products.form.manualFormFieldOptionsPlaceholder')" :disabled="editingIsMapped" />
                <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.manualFormFieldOptionsTip') }}</p>
              </div>
            </div>
          </div>

          <div class="col-span-1 md:col-span-2 rounded-xl border border-border bg-muted/20 p-4 space-y-4">
            <div class="flex items-start justify-between gap-3">
              <div>
                <h3 class="text-ui-sm font-semibold text-foreground">{{ t('admin.products.form.skuTitle') }}</h3>
                <p class="text-ui-xs text-muted-foreground mt-1">{{ t('admin.products.form.skuTip') }}</p>
                <p v-if="editingIsMapped" class="mt-1 text-ui-xs text-indigo-600">{{ t('admin.products.mappedSkuLocked') }}</p>
              </div>
              <div v-if="!editingIsMapped" class="inline-flex shrink-0 rounded-lg border border-border bg-background p-0.5" role="group">
                <button
                  type="button"
                  data-combo-mode="flat"
                  class="h-8 rounded-md px-3 text-ui-xs font-semibold transition-colors"
                  :class="form.spec_mode !== 'combo' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'"
                  @click="setSpecMode('flat')"
                >
                  {{ t('admin.products.form.specModeFlat') }}
                </button>
                <button
                  type="button"
                  data-combo-mode="combo"
                  class="h-8 rounded-md px-3 text-ui-xs font-semibold transition-colors"
                  :class="form.spec_mode === 'combo' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'"
                  @click="setSpecMode('combo')"
                >
                  {{ t('admin.products.form.specModeCombo') }}
                </button>
              </div>
            </div>

            <!-- 普通规格：保持现有逐行 SKU 编辑 -->
            <template v-if="form.spec_mode !== 'combo'">
              <div v-if="!editingIsMapped" class="flex justify-end">
                <Button type="button" size="sm" variant="outline" @click="addSKU">
                  {{ t('admin.products.form.skuAdd') }}
                </Button>
              </div>

              <div v-for="(sku, index) in form.skus" :key="`sku-${index}-${sku.id || 0}`" class="rounded-lg border border-border bg-background p-4 space-y-3">
                <div class="flex items-center justify-between">
                  <div class="text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.skuItemTitle', { index: index + 1 }) }}</div>
                  <Button v-if="!editingIsMapped" type="button" size="sm" variant="destructive-soft" @click="removeSKU(index)">
                    {{ t('admin.products.form.skuRemove') }}
                  </Button>
                </div>

                <div class="grid grid-cols-1 gap-x-4 gap-y-3.5 md:grid-cols-12">
                  <div class="md:col-span-3">
                    <label class="mb-1.5 block whitespace-nowrap text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.skuCode') }}</label>
                    <Input v-model="sku.sku_code" :placeholder="t('admin.products.form.skuCodePlaceholder')" :disabled="editingIsMapped" />
                  </div>
                  <div class="md:col-span-5">
                    <label class="mb-1.5 block whitespace-nowrap text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.skuSpec', { lang: getCurrentLangName() }) }}</label>
                    <Input v-model="sku.spec_values[currentLang]" :placeholder="t('admin.products.form.skuSpecPlaceholder')" :disabled="editingIsMapped" />
                  </div>
                  <div class="md:col-span-2">
                    <label class="mb-1.5 block whitespace-nowrap text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.skuPrice') }}</label>
                    <Input v-model.number="sku.price_amount" type="number" step="0.01" min="0" :placeholder="t('admin.products.form.skuPricePlaceholder')" />
                  </div>
                  <div class="md:col-span-2">
                    <label class="mb-1.5 block whitespace-nowrap text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.skuCostPrice') }}</label>
                    <Input v-model.number="sku.cost_price_amount" type="number" step="0.01" min="0" :placeholder="t('admin.products.form.skuCostPricePlaceholder')" :disabled="editingIsMapped" />
                    <p v-if="editingIsMapped" class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.costPriceAutoFromUpstream') }}</p>
                  </div>
                  <div v-if="form.fulfillment_type === 'manual'" class="md:col-span-3">
                    <label class="mb-1.5 block whitespace-nowrap text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.skuManualStock') }}</label>
                    <Input v-model.number="sku.manual_stock_total" type="number" min="-1" :placeholder="t('admin.products.form.skuManualStockPlaceholder')" />
                  </div>
                  <div :class="form.fulfillment_type === 'manual' ? 'md:col-span-4' : 'md:col-span-7'">
                    <label class="mb-1.5 block whitespace-nowrap text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.skuAffiliateRate') }}</label>
                    <Input v-model.number="sku.affiliate_rate_percent" type="number" min="0" max="100" step="0.01" :placeholder="t('admin.products.form.skuAffiliateRatePlaceholder')" :disabled="form.affiliate_mode === 'disabled'" />
                    <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.skuAffiliateRateTip') }}</p>
                  </div>
                  <div class="grid grid-cols-1 gap-3.5 sm:grid-cols-2 md:col-span-5">
                    <div>
                      <label class="mb-1.5 block whitespace-nowrap text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.skuSort') }}</label>
                      <Input v-model.number="sku.sort_order" type="number" :placeholder="t('admin.products.form.skuSortPlaceholder')" />
                      <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.skuSortTip') }}</p>
                    </div>
                    <div>
                      <label class="mb-1.5 block whitespace-nowrap text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.skuStatus') }}</label>
                      <div class="flex h-9 items-center justify-between gap-2 rounded-md border border-input bg-background px-3">
                        <span class="whitespace-nowrap text-ui-sm text-foreground">{{ t('admin.products.form.skuActive') }}</span>
                        <Switch v-model="sku.is_active" />
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </template>

            <!-- 组合规格：维度 + 一键生成全部组合 + 逐行停用/删除 -->
            <template v-else>
              <div class="rounded-xl border border-border bg-background p-3.5 space-y-3">
                <div class="flex items-center justify-between gap-2">
                  <h4 class="text-ui-xs font-semibold text-foreground">{{ t('admin.products.form.comboDimensionsTitle') }}</h4>
                  <span class="text-ui-xs text-muted-foreground">
                    {{ t('admin.products.form.comboDimensionCount', { dims: form.spec_dimensions.length, count: comboCandidateCount }) }}
                  </span>
                </div>

                <div
                  v-for="(dim, dimIndex) in form.spec_dimensions"
                  :key="`dim-${dim.key}`"
                  class="flex flex-col gap-2.5 rounded-lg border border-border bg-muted/10 p-3 lg:flex-row lg:items-start"
                >
                  <div class="flex items-center gap-2 lg:w-14 lg:pt-6">
                    <span class="inline-flex h-6 items-center rounded-full bg-primary/10 px-2 text-[11px] font-semibold text-primary">
                      {{ t('admin.products.form.comboDimensionIndex', { index: dimIndex + 1 }) }}
                    </span>
                  </div>
                  <div class="w-full shrink-0 lg:w-36">
                    <label class="mb-1.5 block text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.comboDimensionName') }}</label>
                    <Input v-model="dim.label[currentLang]" :placeholder="t('admin.products.form.comboDimensionNamePlaceholder')" :disabled="editingIsMapped" class="h-8" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <label class="mb-1.5 block text-ui-xs font-medium text-muted-foreground">{{ t('admin.products.form.comboDimensionValues') }}</label>
                    <div class="flex flex-wrap items-center gap-1.5">
                      <div
                        v-for="(value, valueIndex) in dim.values"
                        :key="`value-${value.key}`"
                        class="inline-flex h-8 items-center gap-0.5 rounded-md border border-border bg-background pl-2 pr-0.5"
                      >
                        <input
                          v-model="value.label[currentLang]"
                          class="h-7 w-24 min-w-0 border-0 bg-transparent px-0.5 text-ui-xs text-foreground outline-none"
                          :placeholder="t('admin.products.form.comboDimensionValuePlaceholder')"
                          :disabled="editingIsMapped"
                        />
                        <button
                          v-if="!editingIsMapped"
                          type="button"
                          class="grid h-6 w-6 place-items-center rounded text-muted-foreground hover:bg-muted hover:text-foreground"
                          :aria-label="t('admin.products.form.comboRemoveValue')"
                          @click="removeComboValue(dimIndex, valueIndex)"
                        >
                          ×
                        </button>
                      </div>
                      <Button v-if="!editingIsMapped" type="button" size="sm" variant="outline" class="h-8" @click="addComboValue(dimIndex)">
                        {{ t('admin.products.form.comboAddValue') }}
                      </Button>
                    </div>
                  </div>
                  <Button
                    v-if="!editingIsMapped"
                    type="button"
                    size="sm"
                    variant="ghost"
                    class="self-end text-muted-foreground lg:self-start lg:mt-5"
                    @click="removeComboDimension(dimIndex)"
                  >
                    {{ t('admin.products.form.comboRemoveDimension') }}
                  </Button>
                </div>

                <div v-if="!form.spec_dimensions.length" class="rounded-lg border border-dashed border-border px-3 py-4 text-center text-ui-xs text-muted-foreground">
                  {{ t('admin.products.form.comboEmptyDimensions') }}
                </div>

                <div class="flex flex-wrap items-center justify-between gap-2 border-t border-border/60 pt-3">
                  <span class="text-ui-xs text-muted-foreground">{{ t('admin.products.form.comboHint') }}</span>
                  <div v-if="!editingIsMapped" class="flex flex-wrap items-center gap-2">
                    <Button type="button" size="sm" variant="outline" @click="addComboDimension">
                      {{ t('admin.products.form.comboAddDimension') }}
                    </Button>
                    <Button type="button" size="sm" variant="outline" class="border-primary/50 text-primary hover:bg-primary/5" data-combo-generate @click="generateComboSKUs">
                      {{ t('admin.products.form.comboGenerate') }}
                    </Button>
                  </div>
                </div>
              </div>

              <div>
                <div class="mb-2 flex items-center justify-between gap-2">
                  <div class="flex items-baseline gap-2">
                    <h4 class="text-ui-xs font-semibold text-foreground">{{ t('admin.products.form.comboListTitle') }}</h4>
                    <span class="text-ui-xs text-muted-foreground">
                      {{ t('admin.products.form.comboListCount', { total: form.skus.length, active: activeComboCount }) }}
                    </span>
                  </div>
                </div>
                <div class="overflow-x-auto rounded-lg border border-border bg-background">
                  <div class="min-w-[820px]">
                    <div class="grid grid-cols-[minmax(140px,1.3fr)_minmax(118px,1fr)_82px_82px_72px_76px_58px_64px_32px] items-center gap-2 bg-muted/40 px-3 py-2 text-[11px] font-medium text-muted-foreground">
                      <span>{{ t('admin.products.form.comboColumnSpec') }}</span>
                      <span>{{ t('admin.products.form.skuCode') }}</span>
                      <span>{{ t('admin.products.form.skuPrice') }}</span>
                      <span>{{ t('admin.products.form.skuCostPrice') }}</span>
                      <span>{{ t('admin.products.form.skuManualStockShort') }}</span>
                      <span>{{ t('admin.products.form.skuAffiliateShort') }}</span>
                      <span>{{ t('admin.products.form.skuSortShort') }}</span>
                      <span>{{ t('admin.products.form.skuStatus') }}</span>
                      <span></span>
                    </div>
                    <div
                      v-for="(sku, index) in form.skus"
                      :key="`combo-sku-${index}-${sku.id || 0}`"
                      class="grid grid-cols-[minmax(140px,1.3fr)_minmax(118px,1fr)_82px_82px_72px_76px_58px_64px_32px] items-center gap-2 border-t border-border/60 px-3 py-2"
                      :class="!sku.is_active ? 'bg-muted/20' : ''"
                      data-combo-row
                    >
                      <div class="flex min-w-0 flex-wrap gap-1">
                        <span
                          v-for="(part, partIndex) in comboDisplayLabelForSku(sku).split(' / ')"
                          :key="partIndex"
                          class="inline-flex h-6 max-w-full items-center truncate rounded-md border border-border bg-muted/40 px-1.5 text-[11.5px] font-semibold text-foreground"
                        >
                          {{ part }}
                        </span>
                      </div>
                      <Input v-model="sku.sku_code" :placeholder="t('admin.products.form.skuCodePlaceholder')" :disabled="editingIsMapped" class="h-8 text-xs" />
                      <Input v-model.number="sku.price_amount" type="number" step="0.01" min="0" :placeholder="t('admin.products.form.skuPricePlaceholder')" class="h-8 text-xs" />
                      <Input v-model.number="sku.cost_price_amount" type="number" step="0.01" min="0" :placeholder="t('admin.products.form.skuCostPricePlaceholder')" :disabled="editingIsMapped" class="h-8 text-xs" />
                      <Input v-model.number="sku.manual_stock_total" type="number" min="-1" :disabled="form.fulfillment_type !== 'manual'" :placeholder="t('admin.products.form.skuManualStockPlaceholder')" class="h-8 text-xs" />
                      <Input v-model.number="sku.affiliate_rate_percent" type="number" min="0" max="100" step="0.01" :disabled="form.affiliate_mode === 'disabled'" :placeholder="t('admin.products.form.skuAffiliateRatePlaceholder')" class="h-8 text-xs" />
                      <Input v-model.number="sku.sort_order" type="number" :placeholder="t('admin.products.form.skuSortPlaceholder')" class="h-8 text-xs" />
                      <div class="flex justify-center">
                        <Switch v-model="sku.is_active" :disabled="editingIsMapped" />
                      </div>
                      <button
                        v-if="!editingIsMapped"
                        type="button"
                        class="grid h-7 w-7 place-items-center rounded text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                        :aria-label="t('admin.products.form.skuRemove')"
                        @click="removeComboSKU(index)"
                      >
                        <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                          <path d="M4 7h16" /><path d="M10 11v6M14 11v6" /><path d="M6 7l1 12a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2l1-12" /><path d="M9 7V4h6v3" />
                        </svg>
                      </button>
                    </div>
                    <div v-if="!form.skus.length" class="border-t border-border/60 px-3 py-6 text-center text-ui-xs text-muted-foreground">
                      {{ t('admin.products.form.comboListEmpty') }}
                    </div>
                  </div>
                </div>
              </div>
            </template>
          </div>
          </div>

          <div class="col-span-1 md:col-span-2">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.images') }}</label>
            <MediaPicker v-model="form.images" :multiple="true" scene="product" />
          </div>

          <div class="col-span-1 md:col-span-2">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.description', { lang: getCurrentLangName() }) }}</label>
            <Textarea v-model="form.description[currentLang]" rows="3" :placeholder="t('admin.products.form.descriptionPlaceholder')" />
          </div>

          <div id="product-section-content" class="col-span-1 scroll-mt-4 md:col-span-2">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.content', { lang: getCurrentLangName() }) }}</label>
            <RichEditor :model-value="form.content[currentLang] || ''" @update:model-value="(v: string) => form.content[currentLang] = v" :placeholder="t('admin.products.form.contentPlaceholder')" />
            <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.contentTip') }}</p>
          </div>

          <div class="col-span-1 md:col-span-2">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.instructions', { lang: getCurrentLangName() }) }}</label>
            <RichEditor :model-value="form.instructions[currentLang] || ''" @update:model-value="(v: string) => form.instructions[currentLang] = v" :placeholder="t('admin.products.form.instructionsPlaceholder')" />
            <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.instructionsTip') }}</p>
          </div>

          <div class="col-span-1 md:col-span-2">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.tags') }}</label>
            <div class="flex flex-wrap gap-2 mb-2">
              <span v-for="(tag, index) in form.tags" :key="index" class="rounded-lg border border-border px-3 py-1 text-ui-xs text-muted-foreground flex items-center gap-1">
                {{ tag }}
                <button type="button" class="touch-target -mr-1 inline-flex h-6 w-6 items-center justify-center rounded text-ui-xs hover:bg-muted hover:text-foreground" @click="removeTag(index)">&times;</button>
              </span>
            </div>
            <div class="flex flex-col gap-2 sm:flex-row">
              <Input v-model="newTag" :placeholder="t('admin.products.form.tagsPlaceholder')" @keydown.enter.prevent="addTag" />
              <Button type="button" variant="outline" class="w-full sm:w-auto" @click="addTag">{{ t('admin.products.actions.addTag') }}</Button>
            </div>
          </div>

          <div v-if="paymentChannels.length > 0" class="col-span-1 md:col-span-2">
            <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.paymentChannels') }}</label>
            <div class="flex flex-wrap gap-2">
              <div v-for="ch in paymentChannels" :key="ch.id" class="inline-flex items-center gap-1.5 rounded-lg border border-border px-3 py-1.5 text-ui-xs cursor-pointer select-none" :class="form.payment_channel_ids.includes(ch.id) ? 'bg-primary/10 border-primary text-primary' : 'text-muted-foreground hover:border-primary/40'" @click="togglePaymentChannel(ch.id)">
                <Checkbox
                  :model-value="form.payment_channel_ids.includes(ch.id)"
                  @update:model-value="() => togglePaymentChannel(ch.id)"
                  @click.stop
                />
                {{ ch.name }}
              </div>
            </div>
            <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.paymentChannelsTip') }}</p>
          </div>

          <details class="col-span-1 rounded-xl border border-border bg-muted/20 p-4" :open="form.affiliate_mode === 'custom'">
            <summary class="cursor-pointer select-none text-ui-sm font-semibold text-foreground">{{ t('admin.products.form.affiliateMode') }}</summary>
            <div class="mt-4 space-y-4">
              <div>
                <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.affiliateMode') }}</label>
                <Select v-model="form.affiliate_mode">
                  <SelectTrigger class="h-9 w-full">
                    <SelectValue :placeholder="t('admin.products.form.affiliateModeInherit')" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="inherit">{{ t('admin.products.form.affiliateModeInherit') }}</SelectItem>
                    <SelectItem value="disabled">{{ t('admin.products.form.affiliateModeDisabled') }}</SelectItem>
                    <SelectItem value="custom">{{ t('admin.products.form.affiliateModeCustom') }}</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div v-if="form.affiliate_mode === 'custom'">
                <label class="block text-ui-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.products.form.affiliateRate') }}</label>
                <Input v-model.number="form.affiliate_rate_percent" type="number" min="0.01" max="100" step="0.01" />
                <p class="mt-1 text-ui-xs text-muted-foreground">{{ t('admin.products.form.affiliateRateHint') }}</p>
              </div>
            </div>
          </details>

          <div id="product-section-publish" class="col-span-1 flex scroll-mt-4 flex-col items-start gap-4 border-t border-border pt-4 sm:flex-row sm:flex-wrap sm:items-center sm:gap-6 md:col-span-2">
            <div class="inline-flex items-center gap-2">
              <Switch id="is_active" v-model="form.is_active" />
              <Label for="is_active" class="text-ui-sm text-muted-foreground select-none">{{ t('admin.products.form.activeNow') }}</Label>
            </div>
          </div>
            </div>
          </div>
        </div>

        <footer class="flex shrink-0 flex-row gap-3 border-t border-border bg-background px-4 py-3 pb-[calc(0.75rem+env(safe-area-inset-bottom))] sm:justify-end sm:px-6 sm:py-4">
          <Button type="button" variant="outline" class="h-11 flex-1 text-ui-md sm:h-9 sm:w-auto sm:flex-none" @click="requestClose">{{ t('admin.common.cancel') }}</Button>
          <Button type="submit" class="h-11 flex-1 text-ui-md sm:h-9 sm:w-auto sm:flex-none" :disabled="submitting || detailLoading">
            {{ submitting ? t('admin.products.actions.submitting') : isEditing ? t('admin.products.actions.saveChanges') : t('admin.products.actions.createNow') }}
          </Button>
        </footer>
      </form>
    </DialogContent>
  </Dialog>
</template>
