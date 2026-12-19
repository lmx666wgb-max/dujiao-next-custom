<script setup lang="ts">
import { computed, reactive, ref, watch, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { Eye } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import type { AdminDeliveryTemplate, AdminFulfillmentRevision, AdminOrder } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { formatDate, formatMoney, getLocalizedText } from '@/utils/format'
import { fulfillmentStatusLabel, fulfillmentTypeLabel } from '@/utils/fulfillment'
import { canEditFulfillment, resolveFulfillmentEntry } from '@/utils/fulfillmentEntry'
import { orderStatusClass, orderStatusLabel } from '@/utils/status'
import OrderUpstreamLinks from '@/components/admin/OrderUpstreamLinks.vue'

const props = defineProps<{
  modelValue: boolean
  order: AdminOrder | null
  siteCurrency: string
  parentId?: number | null
  preferredOrderId?: number | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success', parentId?: number | null): void
  (e: 'viewDetail', order: AdminOrder): void
}>()

const { t } = useI18n()

const SYSTEM_VARIABLES = new Set([
  'cards',
  'card_count',
  'product_name',
  'order_no',
  'buyer_email',
  'delivery_time',
  'shop_name',
  'order_url',
])

const detailLoading = ref(false)
const detailError = ref('')
const selectedOrder = ref<AdminOrder | null>(null)
const templates = ref<AdminDeliveryTemplate[]>([])
const templatesLoading = ref(false)
const revisions = ref<AdminFulfillmentRevision[]>([])
const revisionsLoading = ref(false)
const fulfillmentSubmitting = ref(false)
const fulfillmentError = ref('')
const fulfillmentSuccess = ref('')
const previewContent = ref('')
const previewWarnings = ref<string[]>([])
const previewLoading = ref(false)
const previewError = ref('')
const templatePanelOpen = ref(false)
const templateError = ref('')
const appliedTemplateId = ref<number | null>(null)
const confirmOpen = ref(false)
const activeOrderId = ref<number | null>(null)
const targetSwitching = ref(false)
const originalSnapshot = ref({ payload: '', note: '' })
let previewTimer: ReturnType<typeof setTimeout> | null = null
let loadSequence = 0

const fulfillmentForm = reactive({
  templateId: 'auto',
  cardsText: '',
  variables: {} as Record<string, string>,
  payloadText: '',
  changeNote: '',
})

const existingFulfillment = computed(() => selectedOrder.value?.fulfillment || null)
const isEdit = computed(() => !!existingFulfillment.value)
const isReadonly = computed(
  () => Boolean(existingFulfillment.value) && !canEditFulfillment(selectedOrder.value)
)
const initialEntry = computed(() => resolveFulfillmentEntry(props.order, props.preferredOrderId))
const targetOrders = computed(() => {
  const entry = initialEntry.value
  if (entry?.targets?.length) return entry.targets
  return props.order ? [props.order] : []
})
const showTargetPicker = computed(() => targetOrders.value.length > 1)
const isDirty = computed(
  () =>
    fulfillmentForm.payloadText !== originalSnapshot.value.payload ||
    fulfillmentForm.changeNote.trim() !== originalSnapshot.value.note
)

const buyerEmail = computed(() => selectedOrder.value?.user_email || selectedOrder.value?.guest_email || '-')
const buyerName = computed(
  () => selectedOrder.value?.user_display_name || (selectedOrder.value?.guest_email ? t('admin.orders.fulfillmentGuestBuyer') : '-')
)
const orderItems = computed(() => {
  const direct = selectedOrder.value?.items || []
  if (direct.length) return direct
  return (selectedOrder.value?.children || []).flatMap((child) => child.items || [])
})
const orderSkuIds = computed(() =>
  orderItems.value
    .map((item: any) => Number(item?.sku_id || item?.sku_snapshot?.sku_id || 0))
    .filter((id) => Number.isFinite(id) && id > 0)
)
const productTitle = computed(() => {
  const title = orderItems.value[0]?.title
  return getLocalizedText(title) || '-'
})
const deliveryType = computed(
  () => existingFulfillment.value?.type || orderItems.value[0]?.fulfillment_type || 'manual'
)
const deliveryTypeText = computed(() => fulfillmentTypeLabel(t, deliveryType.value, 'admin.orders'))
const deliveryStatusText = computed(() => {
  if (existingFulfillment.value) return fulfillmentStatusLabel(t, existingFulfillment.value.status, 'admin.orders')
  return orderStatusLabel(t, selectedOrder.value?.status)
})
const currentVersion = computed(() => Math.max(Number(existingFulfillment.value?.current_version || 1), 1))
const editedTimes = computed(() => Math.max(currentVersion.value - 1, 0))
const nextVersion = computed(() => currentVersion.value + 1)
const payloadLineCount = computed(() => (fulfillmentForm.payloadText ? fulfillmentForm.payloadText.split(/\r?\n/).length : 0))
const payloadCharCount = computed(() => fulfillmentForm.payloadText.length)
const originalPayload = computed(() => existingFulfillment.value?.payload || existingFulfillment.value?.content || '')
const originalLineCount = computed(
  () => existingFulfillment.value?.payload_line_count || (originalPayload.value ? originalPayload.value.split(/\r?\n/).length : 0)
)
const currentTemplateName = computed(() => selectedTemplate.value?.name || existingFulfillment.value?.template_name || '-')

const targetLabel = (target: AdminOrder) => {
  const parentNo = props.order?.order_no || ''
  const suffix = parentNo && target.order_no?.startsWith(`${parentNo}-`)
    ? target.order_no.slice(parentNo.length + 1)
    : target.order_no?.split('-').pop() || String(target.id)
  return t('admin.orders.fulfillmentTargetChild', { no: suffix })
}

const targetMeta = (target: AdminOrder) => {
  if (target.fulfillment) {
    const version = Math.max(Number(target.fulfillment.current_version || 1), 1)
    return t('admin.orders.fulfillmentTargetDelivered', { version })
  }
  if (target.status === 'paid' || target.status === 'fulfilling') {
    return t('admin.orders.fulfillmentTargetPending')
  }
  return orderStatusLabel(t, target.status)
}


const cardLines = computed(() =>
  fulfillmentForm.cardsText
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean)
)

const autoMatchedTemplate = computed(() => {
  const productIDs = new Set((selectedOrder.value?.items || []).map((item) => Number(item.product_id)).filter(Boolean))
  const candidates = templates.value.filter(
    (item) => item.enabled && item.delivery_types?.includes('manual')
  )
  let best: AdminDeliveryTemplate | null = null
  let bestScore = -1
  for (const item of candidates) {
    let score = 0
    if (item.scope_type === 'product' && item.scope_ids?.some((id) => productIDs.has(Number(id)))) {
      score = 300
    } else if (item.scope_type === 'all') {
      score = 100
    }
    if (!score) continue
    if (item.is_default) score += 10
    if (score > bestScore) {
      best = item
      bestScore = score
    }
  }
  return best
})

const selectedTemplate = computed(() => {
  if (fulfillmentForm.templateId === 'auto') return autoMatchedTemplate.value
  return templates.value.find((item) => String(item.id) === fulfillmentForm.templateId) || null
})

const templateContent = computed(() => selectedTemplate.value?.content || '')

const variablePlaceholder = (key: string) => `{{ ${key} }}`

const templateTokens = computed(() => {
  const result: string[] = []
  const seen = new Set<string>()
  const pattern = /\{\{\s*([a-zA-Z0-9_]+)\s*\}\}/g
  let match: RegExpExecArray | null
  while ((match = pattern.exec(templateContent.value))) {
    const key = match[1] || ''
    if (!key || key === 'cards' || seen.has(key)) continue
    seen.add(key)
    result.push(key)
  }
  return result
})

const inputVariables = computed(() => templateTokens.value.filter((key) => !SYSTEM_VARIABLES.has(key)))
const readOnlyTokens = computed(() => templateTokens.value.filter((key) => SYSTEM_VARIABLES.has(key)))
const hasCardsToken = computed(() => /\{\{\s*cards\s*\}\}/.test(templateContent.value))
const unknownTokens = computed(() =>
  templateTokens.value.filter(
    (key) => key !== 'note' && !SYSTEM_VARIABLES.has(key) && !selectedTemplate.value?.unknown_variables?.includes(key)
  )
)

const buildDeliveryData = () => {
  const data: Record<string, unknown> = {}
  for (const key of inputVariables.value) {
    const value = String(fulfillmentForm.variables[key] || '').trim()
    if (value) data[key] = value
  }
  return data
}

const resetForm = () => {
  fulfillmentForm.templateId = 'auto'
  fulfillmentForm.cardsText = ''
  fulfillmentForm.variables = {}
  fulfillmentForm.payloadText = ''
  fulfillmentForm.changeNote = ''
  fulfillmentError.value = ''
  fulfillmentSuccess.value = ''
  previewContent.value = ''
  previewWarnings.value = []
  previewError.value = ''
  templateError.value = ''
  templatePanelOpen.value = false
  appliedTemplateId.value = null
  confirmOpen.value = false
  revisions.value = []
  originalSnapshot.value = { payload: '', note: '' }
}

const loadTemplates = async () => {
  templatesLoading.value = true
  try {
    const response = await adminAPI.getDeliveryTemplates({ page: 1, page_size: 100, enabled: true })
    templates.value = response.data.data?.items || []
  } catch {
    templates.value = []
  } finally {
    templatesLoading.value = false
  }
}

const fetchOrderDetail = async (orderId: number) => {
  detailLoading.value = true
  detailError.value = ''
  selectedOrder.value = null
  try {
    const response = await adminAPI.getOrder(orderId)
    selectedOrder.value = response.data.data
  } catch (err: any) {
    detailError.value = err?.message || t('admin.orders.detailFetchFailed')
  } finally {
    detailLoading.value = false
  }
}

const loadRevisions = async (orderId: number) => {
  if (!isEdit.value) return
  revisionsLoading.value = true
  try {
    const response = await adminAPI.getFulfillmentRevisions(orderId)
    revisions.value = response.data.data?.items || []
  } catch {
    revisions.value = []
  } finally {
    revisionsLoading.value = false
  }
}

const hydrateFromFulfillment = () => {
  const fulfillment = existingFulfillment.value
  if (!fulfillment) return
  fulfillmentForm.templateId = fulfillment.template_id ? String(fulfillment.template_id) : 'auto'
  fulfillmentForm.cardsText = fulfillment.cards_text || ''
  fulfillmentForm.payloadText = fulfillment.payload || fulfillment.content || ''
  appliedTemplateId.value = fulfillment.template_id || null
  const deliveryData = (fulfillment.delivery_data || {}) as Record<string, unknown>
  const values: Record<string, string> = {}
  for (const [key, value] of Object.entries(deliveryData)) {
    if (key === 'entries') continue
    if (typeof value === 'string') values[key] = value
  }
  fulfillmentForm.variables = values
  originalSnapshot.value = {
    payload: fulfillmentForm.payloadText,
    note: fulfillmentForm.changeNote.trim(),
  }
}

const schedulePreview = () => {
  if (previewTimer) clearTimeout(previewTimer)
  previewTimer = setTimeout(() => {
    void fetchPreview()
  }, 350)
}

const fetchPreview = async (): Promise<boolean> => {
  if (!selectedOrder.value) return false
  templateError.value = ''
  if (!selectedTemplate.value && !templateContent.value) {
    previewContent.value = ''
    previewError.value = t('admin.orders.fulfillmentTemplateRequired')
    return false
  }
  if (hasCardsToken.value && cardLines.value.length === 0) {
    previewContent.value = ''
    previewWarnings.value = []
    previewError.value = ''
    templateError.value = t('admin.orders.fulfillmentCardsRequired')
    return false
  }
  previewLoading.value = true
  previewError.value = ''
  try {
    const response = await adminAPI.previewDeliveryTemplate({
      template_id: selectedTemplate.value?.id,
      content: templateContent.value,
      order_id: Number(selectedOrder.value.id),
      cards_text: fulfillmentForm.cardsText,
      delivery_data: buildDeliveryData(),
    })
    previewContent.value = response.data.data?.content || ''
    previewWarnings.value = response.data.data?.warnings || []
    return Boolean(previewContent.value)
  } catch (err: any) {
    previewContent.value = ''
    previewWarnings.value = []
    previewError.value = err?.message || t('admin.orders.fulfillmentPreviewFailed')
    return false
  } finally {
    previewLoading.value = false
  }
}

const applyTemplateToPayload = async () => {
  if (!selectedTemplate.value && !templateContent.value) {
    templateError.value = t('admin.orders.fulfillmentTemplateRequired')
    return
  }
  if (hasCardsToken.value && cardLines.value.length === 0) {
    templateError.value = t('admin.orders.fulfillmentCardsRequired')
    return
  }
  const ok = await fetchPreview()
  if (!ok) {
    templateError.value = previewError.value || t('admin.orders.fulfillmentTemplateApplyEmpty')
    return
  }
  fulfillmentForm.payloadText = previewContent.value
  appliedTemplateId.value = selectedTemplate.value?.id || null
  templatePanelOpen.value = false
}

const toggleTemplatePanel = () => {
  templatePanelOpen.value = !templatePanelOpen.value
  templateError.value = ''
}

const doSubmit = async () => {
  if (!selectedOrder.value || isReadonly.value || targetSwitching.value) return
  const orderId = activeOrderId.value || Number(selectedOrder.value.id)
  fulfillmentError.value = ''
  fulfillmentSuccess.value = ''
  if (!fulfillmentForm.payloadText.trim()) {
    fulfillmentError.value = t('admin.orders.fulfillmentPayloadRequired')
    confirmOpen.value = false
    return
  }
  fulfillmentSubmitting.value = true
  try {
    const payload = {
      payload: fulfillmentForm.payloadText,
      cards_text: fulfillmentForm.cardsText.trim(),
      template_id: appliedTemplateId.value || undefined,
      delivery_data: buildDeliveryData(),
      change_note: fulfillmentForm.changeNote.trim(),
    }
    if (isEdit.value) {
      await adminAPI.updateFulfillment(orderId, payload)
      fulfillmentSuccess.value = t('admin.orders.fulfillmentUpdateSuccess')
    } else {
      await adminAPI.createFulfillment({
        order_id: orderId,
        ...payload,
      })
      fulfillmentSuccess.value = t('admin.orders.fulfillmentSuccess')
    }
    confirmOpen.value = false
    emit('success', props.parentId)
  } catch (err: any) {
    fulfillmentError.value = err?.message || (isEdit.value ? t('admin.orders.fulfillmentUpdateFailed') : t('admin.orders.fulfillmentFailed'))
  } finally {
    fulfillmentSubmitting.value = false
  }
}

const requestSubmit = () => {
  fulfillmentError.value = ''
  if (!selectedOrder.value || isReadonly.value || targetSwitching.value) return
  if (!fulfillmentForm.payloadText.trim()) {
    fulfillmentError.value = t('admin.orders.fulfillmentPayloadRequired')
    return
  }
  if (isEdit.value) {
    confirmOpen.value = true
    return
  }
  void doSubmit()
}

const handleClose = () => {
  loadSequence += 1
  emit('update:modelValue', false)
  selectedOrder.value = null
  activeOrderId.value = null
  detailError.value = ''
  confirmOpen.value = false
  targetSwitching.value = false
  if (previewTimer) clearTimeout(previewTimer)
  resetForm()
}

const loadTargetOrder = async (orderId: number) => {
  if (!props.modelValue) return
  const sequence = ++loadSequence
  targetSwitching.value = true
  detailError.value = ''
  resetForm()
  activeOrderId.value = orderId
  try {
    await fetchOrderDetail(orderId)
    if (sequence !== loadSequence || !props.modelValue) return
    hydrateFromFulfillment()
    await loadRevisions(orderId)
    if (sequence !== loadSequence || !props.modelValue) return
    schedulePreview()
  } finally {
    if (sequence === loadSequence) targetSwitching.value = false
  }
}

const switchTarget = async (orderId: number) => {
  if (!orderId || orderId === activeOrderId.value || targetSwitching.value || fulfillmentSubmitting.value) return
  if (isDirty.value && !window.confirm(t('admin.orders.fulfillmentTargetSwitchDirty'))) return
  await loadTargetOrder(orderId)
}

const open = async () => {
  const order = props.order
  if (!order) return
  const entry = resolveFulfillmentEntry(order, props.preferredOrderId)
  const targetOrderId = entry?.targetOrderId || order.id
  targetSwitching.value = false
  await loadTemplates()
  if (!props.modelValue) return
  await loadTargetOrder(targetOrderId)
}

watch(
  () => props.modelValue,
  (isOpen) => {
    if (isOpen) {
      void open()
    } else {
      handleClose()
    }
  }
)

watch(
  () => [fulfillmentForm.templateId, fulfillmentForm.cardsText, JSON.stringify(fulfillmentForm.variables)],
  () => {
    if (props.modelValue) schedulePreview()
  }
)

onBeforeUnmount(() => {
  if (previewTimer) clearTimeout(previewTimer)
})
</script>

<template>
  <Dialog :open="modelValue" @update:open="(value) => { if (!value) handleClose() }">
    <DialogScrollContent class="max-h-[94vh] w-[calc(100vw-0.5rem)] max-w-[1120px] overflow-y-auto p-4 max-md:my-0 max-md:mb-0 max-md:max-h-[94vh] max-md:self-end max-md:rounded-b-none max-md:rounded-t-2xl sm:p-6">
      <DialogHeader class="border-b border-border pb-4">
        <div class="flex flex-wrap items-center gap-2 pr-14 md:pr-12">
          <DialogTitle class="text-lg">
            {{ isReadonly
              ? t('admin.orders.fulfillmentReadonlyTitle')
              : (isEdit ? t('admin.orders.fulfillmentWorkbenchEditTitle') : t('admin.orders.fulfillmentWorkbenchCreateTitle')) }}
          </DialogTitle>
          <span :class="orderStatusClass(selectedOrder?.status)" class="text-[11px]">{{ orderStatusLabel(t, selectedOrder?.status) }}</span>
          <span v-if="isEdit && editedTimes > 0" class="inline-flex rounded-full border border-border bg-muted/40 px-2 py-0.5 text-[11px] text-muted-foreground">
            {{ t('admin.orders.fulfillmentEditedTimes', { count: editedTimes }) }}
          </span>
          <Button
            v-if="selectedOrder"
            variant="outline"
            size="sm"
            class="ml-auto h-8 shrink-0 gap-1 px-2.5 text-[11px]"
            @click="emit('viewDetail', selectedOrder)"
          >
            <Eye class="h-3.5 w-3.5" />
            {{ t('admin.orders.viewOrderDetail') }}
          </Button>
        </div>
        <p v-if="selectedOrder" class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
          <span class="font-mono text-foreground">{{ selectedOrder.order_no }}</span>
          <span>·</span>
          <span class="max-w-[280px] truncate">{{ productTitle }}</span>
          <span>·</span>
          <span class="truncate">{{ buyerEmail }}</span>
        </p>
      </DialogHeader>

      <div class="space-y-4">
        <div v-if="showTargetPicker" class="rounded-xl border border-border bg-muted/20 px-3 py-2.5">
          <div class="flex flex-wrap items-center gap-2">
            <span class="shrink-0 text-[11px] font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentTargetTitle') }}</span>
            <div class="flex min-w-0 flex-wrap gap-1.5">
              <button
                v-for="target in targetOrders"
                :key="target.id"
                type="button"
                class="inline-flex min-w-0 items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11px] transition-colors"
                :class="target.id === activeOrderId
                  ? 'border-[var(--paper-accent)] bg-[var(--paper-accent-soft)] font-semibold text-[var(--paper-accent)]'
                  : 'border-border bg-background text-muted-foreground hover:border-[var(--paper-accent)] hover:text-foreground'"
                :disabled="targetSwitching || fulfillmentSubmitting"
                @click="switchTarget(target.id)"
              >
                <span class="font-mono">{{ targetLabel(target) }}</span>
                <span class="h-1 w-1 shrink-0 rounded-full bg-current opacity-30" aria-hidden="true"></span>
                <span class="opacity-70">{{ targetMeta(target) }}</span>
              </button>
            </div>
            <span v-if="targetSwitching" class="text-[11px] text-muted-foreground">{{ t('admin.common.loading') }}</span>
          </div>
        </div>

        <div v-if="detailLoading" class="h-24 animate-pulse rounded-xl border border-border bg-muted/40"></div>
        <div v-else-if="detailError" class="rounded-xl border border-danger-border bg-danger-bg p-3 text-sm text-danger-fg">
          {{ detailError }}
        </div>
        <div v-else-if="selectedOrder" class="space-y-4">
          <div class="grid grid-cols-2 gap-2.5 lg:grid-cols-4">
            <div class="rounded-xl border border-border bg-background p-3">
              <div class="text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentBuyerCard') }}</div>
              <div class="mt-1 truncate text-sm font-medium text-foreground">{{ buyerName }}</div>
              <div class="mt-0.5 truncate text-[11px] text-muted-foreground">{{ buyerEmail }}</div>
            </div>
            <div class="rounded-xl border border-border bg-background p-3">
              <div class="text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentAmountCard') }}</div>
              <div class="mt-1 text-sm font-semibold text-foreground">{{ formatMoney(selectedOrder.total_amount, selectedOrder.currency || siteCurrency) }}</div>
              <div class="mt-0.5 text-[11px] text-muted-foreground">{{ selectedOrder.currency }}</div>
            </div>
            <div class="rounded-xl border border-border bg-background p-3">
              <div class="text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentMethodCard') }}</div>
              <div class="mt-1 text-sm font-medium text-foreground">{{ deliveryTypeText }}</div>
              <div class="mt-0.5 truncate text-[11px] text-muted-foreground">{{ currentTemplateName }}</div>
            </div>
            <div class="rounded-xl border border-border bg-background p-3">
              <div class="text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentStatusCard') }}</div>
              <div class="mt-1 flex items-center gap-2 text-sm font-medium text-foreground">
                <span class="truncate">{{ deliveryStatusText }}</span>
                <span class="rounded-full bg-muted px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">v{{ currentVersion }}</span>
              </div>
              <div class="mt-0.5 text-[11px] text-muted-foreground">
                {{ isEdit ? t('admin.orders.fulfillmentStatusCardHint') : t('admin.orders.fulfillmentStatusCardHintCreate') }}
              </div>
            </div>
          </div>

          <div v-if="orderSkuIds.length" class="rounded-xl border border-border bg-background px-3 py-2.5">
            <OrderUpstreamLinks :sku-ids="orderSkuIds" compact />
          </div>

          <div
            v-if="isEdit && !isReadonly"
            class="rounded-xl border border-status-warn-border bg-status-warn-bg px-4 py-3 text-xs text-status-warn-fg"
          >
            {{ t('admin.orders.fulfillmentEditWarning') }}
          </div>
          <div
            v-if="isReadonly"
            class="rounded-xl border border-border bg-muted/30 px-4 py-3 text-xs text-muted-foreground"
          >
            {{ t('admin.orders.fulfillmentReadonlyHint') }}
          </div>

          <form class="grid grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1fr)_320px]" @submit.prevent="requestSubmit">
            <div class="min-w-0 space-y-4">
              <div class="overflow-hidden rounded-xl border border-border bg-background">
                <div class="flex flex-wrap items-start justify-between gap-3 border-b border-border px-4 py-3">
                  <div class="min-w-0">
                    <div class="text-sm font-semibold text-foreground">{{ t('admin.orders.fulfillmentPayloadTitle') }}</div>
                    <p class="mt-0.5 text-[11px] text-muted-foreground">{{ isReadonly ? t('admin.orders.fulfillmentReadonlyHint') : t('admin.orders.fulfillmentPayloadHint') }}</p>
                  </div>
                  <Button v-if="!isReadonly" type="button" size="sm" variant="outline" class="shrink-0" @click="toggleTemplatePanel">
                    {{ templatePanelOpen ? t('admin.orders.fulfillmentTemplatePanelClose') : t('admin.orders.fulfillmentTemplatePanel') }}
                  </Button>
                </div>

                <div v-if="templatePanelOpen && !isReadonly" class="space-y-3 border-b border-border bg-muted/20 p-4">
                  <div class="space-y-1.5">
                    <label class="block text-[11px] font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentTemplate') }}</label>
                    <Select v-model="fulfillmentForm.templateId">
                      <SelectTrigger class="h-9 w-full bg-background" :disabled="templatesLoading">
                        <SelectValue :placeholder="t('admin.orders.fulfillmentTemplateAuto')" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="auto">{{ t('admin.orders.fulfillmentTemplateAuto') }}</SelectItem>
                        <SelectItem v-for="item in templates" :key="item.id" :value="String(item.id)">
                          {{ item.name }} · v{{ item.version }}{{ item.is_default ? ` · ${t('admin.deliveryTemplates.defaultBadge')}` : '' }}
                        </SelectItem>
                      </SelectContent>
                    </Select>
                    <p class="text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentTemplateHint') }}</p>
                  </div>

                  <div class="space-y-1.5">
                    <div class="flex items-center justify-between gap-3">
                      <label class="text-[11px] font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentCardsSource') }}</label>
                      <span class="text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentCardsCount', { count: cardLines.length }) }}</span>
                    </div>
                    <Textarea
                      v-model="fulfillmentForm.cardsText"
                      rows="3"
                      class="bg-background font-mono text-xs"
                      :placeholder="t('admin.orders.fulfillmentCardsSourcePlaceholder')"
                    />
                    <p class="text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentCardsSourceHint') }}</p>
                  </div>

                  <div class="space-y-2">
                    <div class="flex items-center justify-between gap-2">
                      <div class="text-[11px] font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentVariables') }}</div>
                      <span class="text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentVariablesHint') }}</span>
                    </div>
                    <div v-if="readOnlyTokens.length" class="flex flex-wrap gap-1.5">
                      <span
                        v-for="token in readOnlyTokens"
                        :key="token"
                        class="inline-flex rounded-full border border-border bg-background px-2 py-0.5 font-mono text-[10px] text-muted-foreground"
                      >
                        {{ token }} · {{ t('admin.orders.fulfillmentVariableReadonly') }}
                      </span>
                    </div>
                    <div v-if="inputVariables.length" class="grid grid-cols-1 gap-2 sm:grid-cols-2">
                      <div
                        v-for="key in inputVariables"
                        :key="key"
                        class="space-y-1"
                        :class="key === 'note' ? 'sm:col-span-2' : ''"
                      >
                        <label class="block font-mono text-[10px] text-muted-foreground">{{ key }}</label>
                        <Textarea
                          v-if="key === 'note'"
                          v-model="fulfillmentForm.variables[key]"
                          rows="2"
                          class="bg-background text-xs"
                          :placeholder="t('admin.orders.fulfillmentVariableNote')"
                        />
                        <Input v-else v-model="fulfillmentForm.variables[key]" class="h-8 bg-background text-xs" :placeholder="variablePlaceholder(key)" />
                      </div>
                    </div>
                    <p v-else class="text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentVariablesEmpty') }}</p>
                  </div>

                  <div v-if="!hasCardsToken" class="rounded-lg border border-status-warn-border bg-status-warn-bg px-3 py-2 text-[11px] text-status-warn-fg">
                    {{ t('admin.orders.fulfillmentMissingCards') }}
                  </div>
                  <div v-if="unknownTokens.length" class="rounded-lg border border-status-warn-border bg-status-warn-bg px-3 py-2 text-[11px] text-status-warn-fg">
                    {{ t('admin.orders.fulfillmentUnknownVariables', { vars: unknownTokens.join('、') }) }}
                  </div>
                  <div v-if="templateError" class="rounded-lg border border-danger-border bg-danger-bg px-3 py-2 text-[11px] text-danger-fg">
                    {{ templateError }}
                  </div>

                  <div class="flex flex-col gap-2 sm:flex-row sm:justify-end">
                    <Button type="button" size="sm" variant="outline" :disabled="previewLoading" @click="fetchPreview">
                      {{ t('admin.orders.fulfillmentPreviewRefresh') }}
                    </Button>
                    <Button type="button" size="sm" :disabled="previewLoading" @click="applyTemplateToPayload">
                      {{ t('admin.orders.fulfillmentTemplateApply') }}
                    </Button>
                  </div>

                  <div v-if="previewError" class="rounded-lg border border-danger-border bg-danger-bg p-2 text-[11px] text-danger-fg">
                    {{ previewError }}
                  </div>
                  <pre v-else-if="previewContent" class="max-h-40 overflow-auto whitespace-pre-wrap break-words rounded-lg border border-border bg-background p-3 font-mono text-[11px] text-foreground">{{ previewContent }}</pre>
                  <div v-if="previewWarnings.length" class="flex flex-wrap gap-1.5">
                    <span v-for="warning in previewWarnings" :key="warning" class="rounded-full border border-status-warn-border bg-status-warn-bg px-2 py-0.5 text-[10px] text-status-warn-fg">
                      {{ warning }}
                    </span>
                  </div>
                </div>

                <div class="space-y-2 p-4">
                  <Textarea
                    v-model="fulfillmentForm.payloadText"
                    :rows="templatePanelOpen ? 6 : 12"
                    :readonly="isReadonly"
                    class="resize-y font-mono text-[13px] leading-6 read-only:bg-muted/20"
                    :class="templatePanelOpen ? 'min-h-[150px]' : 'min-h-[260px]'"
                    :placeholder="t('admin.orders.fulfillmentPayloadPlaceholder')"
                  />
                  <div class="flex flex-wrap items-center justify-between gap-2 text-[11px] text-muted-foreground">
                    <span>{{ t('admin.orders.fulfillmentPayloadCount', { lines: payloadLineCount, chars: payloadCharCount }) }}</span>
                    <span>{{ isReadonly ? t('admin.orders.fulfillmentVariableReadonly') : t('admin.orders.fulfillmentPayloadEditHint') }}</span>
                  </div>
                </div>
              </div>

              <div v-if="!isReadonly" class="space-y-1.5">
                <label class="block text-xs font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentChangeNote') }}</label>
                <Input v-model="fulfillmentForm.changeNote" :placeholder="t('admin.orders.fulfillmentChangeNotePlaceholder')" />
              </div>
            </div>

            <div class="min-w-0 space-y-4">
              <div class="rounded-xl border border-border bg-background p-4">
                <div class="text-sm font-semibold text-foreground">{{ t('admin.orders.fulfillmentDeliveryInfo') }}</div>
                <dl class="mt-3 space-y-2 text-xs">
                  <div class="flex items-start justify-between gap-3">
                    <dt class="shrink-0 text-muted-foreground">{{ t('admin.orders.detailFulfillmentType') }}</dt>
                    <dd class="text-right text-foreground">{{ deliveryTypeText }}</dd>
                  </div>
                  <div class="flex items-start justify-between gap-3">
                    <dt class="shrink-0 text-muted-foreground">{{ t('admin.orders.fulfillmentCurrentTemplate') }}</dt>
                    <dd class="max-w-[190px] truncate text-right text-foreground">{{ currentTemplateName }}</dd>
                  </div>
                  <div class="flex items-start justify-between gap-3">
                    <dt class="shrink-0 text-muted-foreground">{{ t('admin.orders.fulfillmentCurrentVersion') }}</dt>
                    <dd class="font-mono text-foreground">v{{ currentVersion }}</dd>
                  </div>
                  <div class="flex items-start justify-between gap-3">
                    <dt class="shrink-0 text-muted-foreground">{{ t('admin.orders.fulfillmentCardsSource') }}</dt>
                    <dd class="text-foreground">{{ cardLines.length }} 条</dd>
                  </div>
                </dl>
                <p class="mt-3 rounded-lg bg-muted/30 p-2.5 text-[11px] leading-5 text-muted-foreground">
                  {{ isReadonly ? t('admin.orders.fulfillmentReadonlyHint') : t('admin.orders.fulfillmentNotifyNote') }}
                </p>
              </div>

              <div class="rounded-xl border border-border bg-muted/20 p-4">
                <div class="text-sm font-semibold text-foreground">{{ t('admin.orders.fulfillmentRulesTitle') }}</div>
                <p class="mt-2 text-[11px] leading-5 text-muted-foreground">{{ t('admin.orders.fulfillmentRules') }}</p>
              </div>

              <div v-if="isEdit" class="rounded-xl border border-border bg-background p-4">
                <div class="flex items-center justify-between gap-2">
                  <div class="text-sm font-semibold text-foreground">{{ t('admin.orders.fulfillmentHistory') }}</div>
                  <span class="text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentHistoryCount', { count: revisions.length }) }}</span>
                </div>
                <p class="mt-1 text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentHistoryHint') }}</p>
                <div v-if="revisionsLoading" class="mt-3 h-16 animate-pulse rounded-lg bg-muted/40"></div>
                <p v-else-if="revisions.length === 0" class="mt-3 text-xs text-muted-foreground">{{ t('admin.orders.fulfillmentHistoryEmpty') }}</p>
                <div v-else class="mt-3 max-h-[360px] space-y-2 overflow-auto pr-1">
                  <details v-for="revision in revisions" :key="revision.id" class="rounded-lg border border-border bg-muted/20 p-2.5">
                    <summary class="cursor-pointer text-xs text-foreground">
                      <span class="font-mono">v{{ revision.version }}</span>
                      <span class="ml-2 text-muted-foreground">{{ formatDate(revision.created_at) }}</span>
                      <span v-if="revision.version === existingFulfillment?.current_version" class="ml-2 rounded-full border border-status-ok-border bg-status-ok-bg px-1.5 py-0.5 text-[10px] text-status-ok-fg">
                        {{ t('admin.orders.fulfillmentHistoryCurrent') }}
                      </span>
                      <span v-if="revision.change_note" class="mt-1 block truncate text-[11px] text-muted-foreground">{{ revision.change_note }}</span>
                    </summary>
                    <div class="mt-2 space-y-1 text-[11px] text-muted-foreground">
                      <div>{{ revision.template_name || '-' }} · v{{ revision.template_version || 1 }}</div>
                      <div v-if="revision.change_note">{{ revision.change_note }}</div>
                    </div>
                    <pre class="mt-2 max-h-40 overflow-auto whitespace-pre-wrap break-words rounded bg-background p-2 font-mono text-[11px] text-foreground">{{ revision.payload }}</pre>
                    <pre v-if="revision.cards_text" class="mt-2 max-h-28 overflow-auto whitespace-pre-wrap break-words rounded bg-background p-2 font-mono text-[11px] text-muted-foreground">{{ revision.cards_text }}</pre>
                  </details>
                </div>
              </div>
            </div>

            <div class="lg:col-span-2">
              <div v-if="fulfillmentError" class="mb-3 rounded-xl border border-danger-border bg-danger-bg p-3 text-sm text-danger-fg">
                {{ fulfillmentError }}
              </div>
              <div v-if="fulfillmentSuccess" class="mb-3 rounded-xl border border-status-ok-border bg-status-ok-bg p-3 text-sm text-status-ok-fg">
                {{ fulfillmentSuccess }}
              </div>
              <div class="flex flex-col-reverse gap-3 border-t border-border pt-4 sm:flex-row sm:justify-end">
                <Button type="button" variant="outline" size="sm" class="w-full sm:w-auto" @click="handleClose">
                  {{ isReadonly ? t('admin.common.close') : t('admin.common.cancel') }}
                </Button>
                <Button
                  v-if="!isReadonly"
                  type="submit"
                  size="sm"
                  class="w-full sm:w-auto"
                  :disabled="fulfillmentSubmitting || targetSwitching"
                >
                  {{ fulfillmentSubmitting
                    ? (isEdit ? t('admin.orders.fulfillmentUpdating') : t('admin.orders.fulfillmentSubmitting'))
                    : (isEdit ? t('admin.orders.fulfillmentUpdate') : t('admin.orders.fulfillmentWorkbenchDeliver')) }}
                </Button>
              </div>
            </div>
          </form>
        </div>
      </div>

      <Teleport to="body">
        <div
          v-if="confirmOpen"
          class="fixed inset-0 z-[80] flex items-end justify-center bg-black/45 p-0 backdrop-blur-[1px] sm:items-center sm:p-4"
          @click.self="confirmOpen = false"
        >
          <div class="w-full max-w-md rounded-t-2xl border border-border bg-background p-5 shadow-2xl sm:rounded-2xl">
            <div class="text-base font-semibold text-foreground">{{ t('admin.orders.fulfillmentConfirmTitle') }}</div>
            <p class="mt-1 text-xs leading-5 text-muted-foreground">{{ t('admin.orders.fulfillmentConfirmDesc') }}</p>
            <div class="mt-4 space-y-1.5 rounded-xl border border-border bg-muted/30 p-3 text-xs">
              <div class="flex justify-between gap-3"><span class="text-muted-foreground">{{ t('admin.orders.detailOrderNo') }}</span><span class="font-mono text-foreground">{{ selectedOrder?.order_no }}</span></div>
              <div class="flex justify-between gap-3"><span class="text-muted-foreground">{{ t('admin.orders.fulfillmentBuyerCard') }}</span><span class="truncate text-foreground">{{ buyerEmail }}</span></div>
              <div class="flex justify-between gap-3"><span class="text-muted-foreground">{{ t('admin.orders.fulfillmentConfirmLines') }}</span><span class="text-foreground">{{ originalLineCount }} → {{ payloadLineCount }}</span></div>
              <div class="flex justify-between gap-3"><span class="text-muted-foreground">{{ t('admin.orders.fulfillmentConfirmVersion') }}</span><span class="font-mono text-foreground">v{{ currentVersion }} → v{{ nextVersion }}</span></div>
            </div>
            <div class="mt-5 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
              <Button type="button" variant="outline" size="sm" @click="confirmOpen = false">{{ t('admin.common.cancel') }}</Button>
              <Button type="button" size="sm" :disabled="fulfillmentSubmitting" @click="doSubmit">
                {{ fulfillmentSubmitting ? t('admin.orders.fulfillmentUpdating') : t('admin.orders.fulfillmentConfirmSave') }}
              </Button>
            </div>
          </div>
        </div>
      </Teleport>
    </DialogScrollContent>
  </Dialog>
</template>
