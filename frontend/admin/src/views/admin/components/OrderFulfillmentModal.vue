<script setup lang="ts">
import { computed, reactive, ref, watch, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminDeliveryTemplate, AdminFulfillmentRevision, AdminOrder } from '@/api/types'
import IdCell from '@/components/IdCell.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Card, CardContent } from '@/components/ui/card'
import { Textarea } from '@/components/ui/textarea'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { formatDate } from '@/utils/format'

const props = defineProps<{
  modelValue: boolean
  order: AdminOrder | null
  siteCurrency: string
  parentId?: number | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success', parentId?: number | null): void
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
let previewTimer: ReturnType<typeof setTimeout> | null = null

const fulfillmentForm = reactive({
  templateId: 'auto',
  cardsText: '',
  variables: {} as Record<string, string>,
  changeNote: '',
})

const existingFulfillment = computed(() => selectedOrder.value?.fulfillment || null)
const isEdit = computed(() => !!existingFulfillment.value)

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
  fulfillmentForm.changeNote = ''
  fulfillmentError.value = ''
  fulfillmentSuccess.value = ''
  previewContent.value = ''
  previewWarnings.value = []
  previewError.value = ''
  revisions.value = []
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
  const deliveryData = (fulfillment.delivery_data || {}) as Record<string, unknown>
  const values: Record<string, string> = {}
  for (const [key, value] of Object.entries(deliveryData)) {
    if (key === 'entries') continue
    if (typeof value === 'string') values[key] = value
  }
  fulfillmentForm.variables = values
}

const schedulePreview = () => {
  if (previewTimer) clearTimeout(previewTimer)
  previewTimer = setTimeout(() => {
    void fetchPreview()
  }, 350)
}

const fetchPreview = async () => {
  if (!selectedOrder.value) return
  if (!selectedTemplate.value && !templateContent.value) {
    previewContent.value = ''
    return
  }
  if (hasCardsToken.value && cardLines.value.length === 0) {
    previewContent.value = ''
    previewWarnings.value = []
    previewError.value = ''
    return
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
  } catch (err: any) {
    previewContent.value = ''
    previewWarnings.value = []
    previewError.value = err?.message || t('admin.orders.fulfillmentPreviewFailed')
  } finally {
    previewLoading.value = false
  }
}

const submitFulfillment = async () => {
  if (!selectedOrder.value) return
  fulfillmentError.value = ''
  fulfillmentSuccess.value = ''
  if (hasCardsToken.value && cardLines.value.length === 0) {
    fulfillmentError.value = t('admin.orders.fulfillmentCardsRequired')
    return
  }
  if (!previewContent.value && !isEdit.value && !fulfillmentForm.cardsText.trim()) {
    fulfillmentError.value = t('admin.orders.fulfillmentSubmitRequired')
    return
  }
  fulfillmentSubmitting.value = true
  try {
    const payload = {
      cards_text: fulfillmentForm.cardsText.trim(),
      template_id: selectedTemplate.value?.id,
      delivery_data: buildDeliveryData(),
      change_note: fulfillmentForm.changeNote.trim(),
    }
    if (isEdit.value) {
      await adminAPI.updateFulfillment(Number(selectedOrder.value.id), payload)
      fulfillmentSuccess.value = t('admin.orders.fulfillmentUpdateSuccess')
    } else {
      await adminAPI.createFulfillment({
        order_id: Number(selectedOrder.value.id),
        ...payload,
      })
      fulfillmentSuccess.value = t('admin.orders.fulfillmentSuccess')
    }
    emit('success', props.parentId)
  } catch (err: any) {
    fulfillmentError.value = err?.message || (isEdit.value ? t('admin.orders.fulfillmentUpdateFailed') : t('admin.orders.fulfillmentFailed'))
  } finally {
    fulfillmentSubmitting.value = false
  }
}

const handleClose = () => {
  emit('update:modelValue', false)
  selectedOrder.value = null
  detailError.value = ''
  if (previewTimer) clearTimeout(previewTimer)
  resetForm()
}

const open = async () => {
  const order = props.order
  if (!order) return
  const orderId = order.id
  resetForm()
  await Promise.all([fetchOrderDetail(orderId), loadTemplates()])
  hydrateFromFulfillment()
  await loadRevisions(orderId)
  schedulePreview()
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
    <DialogScrollContent class="w-[calc(100vw-0.75rem)] max-w-5xl p-4 sm:p-6">
      <DialogHeader>
        <DialogTitle class="flex flex-wrap items-center gap-2">
          <span>{{ isEdit ? t('admin.orders.fulfillmentEditTitle') : t('admin.orders.fulfillmentCreateTitle') }}</span>
          <span v-if="existingFulfillment" class="inline-flex rounded-full border border-border bg-muted/40 px-2 py-0.5 text-xs font-normal text-muted-foreground">
            {{ t('admin.orders.fulfillmentHistoryVersion', { version: existingFulfillment.current_version || 1 }) }}
          </span>
        </DialogTitle>
      </DialogHeader>

      <div class="space-y-4">
        <div v-if="detailLoading" class="h-24 rounded-lg border border-border bg-muted/40 animate-pulse"></div>
        <div v-else-if="detailError" class="rounded-lg border border-danger-border bg-danger-bg p-3 text-sm text-danger-fg">
          {{ detailError }}
        </div>
        <div v-else-if="selectedOrder" class="space-y-4">
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <Card class="rounded-lg border-border bg-background shadow-none">
              <CardContent class="p-3">
                <div class="text-xs text-muted-foreground">{{ t('admin.orders.table.id') }}</div>
                <div class="mt-1 font-mono text-foreground"><IdCell :value="selectedOrder?.id ?? ''" /></div>
              </CardContent>
            </Card>
            <Card class="rounded-lg border-border bg-background shadow-none">
              <CardContent class="p-3">
                <div class="text-xs text-muted-foreground">{{ t('admin.orders.detailOrderNo') }}</div>
                <div class="mt-1 font-mono text-foreground">{{ selectedOrder.order_no }}</div>
              </CardContent>
            </Card>
            <Card class="rounded-lg border-border bg-background shadow-none">
              <CardContent class="p-3">
                <div class="text-xs text-muted-foreground">{{ t('admin.orders.fulfillmentTemplate') }}</div>
                <div class="mt-1 truncate text-foreground">{{ selectedTemplate?.name || t('admin.orders.fulfillmentTemplateAuto') }}</div>
              </CardContent>
            </Card>
          </div>

          <form class="grid grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(280px,0.72fr)]" @submit.prevent="submitFulfillment">
            <div class="space-y-4">
              <div class="space-y-1.5">
                <label class="block text-xs font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentTemplate') }}</label>
                <Select v-model="fulfillmentForm.templateId">
                  <SelectTrigger class="h-9 w-full">
                    <SelectValue :placeholder="t('admin.orders.fulfillmentTemplateAuto')" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="auto">{{ t('admin.orders.fulfillmentTemplateAuto') }}</SelectItem>
                    <SelectItem v-for="item in templates" :key="item.id" :value="String(item.id)">
                      {{ item.name }} · v{{ item.version }}{{ item.is_default ? ` · ${t('admin.deliveryTemplates.defaultBadge')}` : '' }}
                    </SelectItem>
                  </SelectContent>
                </Select>
                <p class="text-xs text-muted-foreground">{{ t('admin.orders.fulfillmentTemplateHint') }}</p>
              </div>

              <div class="space-y-1.5">
                <div class="flex items-center justify-between gap-3">
                  <label class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentCardsSource') }}</label>
                  <span class="text-xs text-muted-foreground">{{ t('admin.orders.fulfillmentCardsCount', { count: cardLines.length }) }}</span>
                </div>
                <Textarea
                  v-model="fulfillmentForm.cardsText"
                  rows="6"
                  class="font-mono text-xs"
                  :placeholder="t('admin.orders.fulfillmentCardsSourcePlaceholder')"
                />
                <p class="text-xs text-muted-foreground">{{ t('admin.orders.fulfillmentCardsSourceHint') }}</p>
              </div>

              <div class="rounded-lg border border-border bg-muted/20 p-3 space-y-3">
                <div>
                  <div class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentVariables') }}</div>
                  <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.orders.fulfillmentVariablesHint') }}</p>
                </div>
                <div v-if="readOnlyTokens.length" class="flex flex-wrap gap-1.5">
                  <span
                    v-for="token in readOnlyTokens"
                    :key="token"
                    class="inline-flex rounded-full border border-border bg-background px-2 py-0.5 font-mono text-[11px] text-muted-foreground"
                  >
                    {{ token }} · {{ t('admin.orders.fulfillmentVariableReadonly') }}
                  </span>
                </div>
                <div v-if="inputVariables.length" class="space-y-3">
                  <div v-for="key in inputVariables" :key="key" class="space-y-1.5">
                    <label class="block font-mono text-[11px] text-muted-foreground">{{ key }}</label>
                    <Textarea
                      v-if="key === 'note'"
                      v-model="fulfillmentForm.variables[key]"
                      rows="2"
                      :placeholder="t('admin.orders.fulfillmentVariableNote')"
                    />
                    <Input v-else v-model="fulfillmentForm.variables[key]" :placeholder="variablePlaceholder(key)" />
                  </div>
                </div>
                <p v-else class="text-xs text-muted-foreground">{{ t('admin.orders.fulfillmentVariablesEmpty') }}</p>
              </div>

              <div v-if="!hasCardsToken" class="rounded-lg border border-status-warn-border bg-status-warn-bg px-3 py-2 text-xs text-status-warn-fg">
                {{ t('admin.orders.fulfillmentMissingCards') }}
              </div>
              <div v-if="unknownTokens.length" class="rounded-lg border border-status-warn-border bg-status-warn-bg px-3 py-2 text-xs text-status-warn-fg">
                {{ t('admin.orders.fulfillmentUnknownVariables', { vars: unknownTokens.join('、') }) }}
              </div>

              <div class="space-y-1.5">
                <label class="block text-xs font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentChangeNote') }}</label>
                <Input v-model="fulfillmentForm.changeNote" :placeholder="t('admin.orders.fulfillmentChangeNotePlaceholder')" />
              </div>
            </div>

            <div class="space-y-4">
              <div class="rounded-lg border border-border bg-background p-3">
                <div class="flex items-center justify-between gap-2">
                  <div>
                    <div class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentPreview') }}</div>
                    <p class="mt-1 text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentPreviewHint') }}</p>
                  </div>
                  <Button type="button" size="sm" variant="outline" :disabled="previewLoading" @click="fetchPreview">
                    {{ previewLoading ? t('admin.orders.fulfillmentPreviewRefresh') : t('admin.orders.fulfillmentPreviewRefresh') }}
                  </Button>
                </div>
                <div v-if="previewError" class="mt-3 rounded-md border border-danger-border bg-danger-bg p-2 text-xs text-danger-fg">
                  {{ previewError }}
                </div>
                <pre v-else-if="previewContent" class="mt-3 max-h-72 overflow-auto whitespace-pre-wrap break-words rounded-md bg-muted/30 p-3 font-mono text-xs text-foreground">{{ previewContent }}</pre>
                <p v-else class="mt-3 rounded-md bg-muted/30 p-3 text-xs text-muted-foreground">{{ t('admin.orders.fulfillmentPreviewEmpty') }}</p>
                <div v-if="previewWarnings.length" class="mt-2 flex flex-wrap gap-1.5">
                  <span v-for="warning in previewWarnings" :key="warning" class="rounded-full border border-status-warn-border bg-status-warn-bg px-2 py-0.5 text-[11px] text-status-warn-fg">
                    {{ warning }}
                  </span>
                </div>
              </div>

              <div v-if="isEdit" class="rounded-lg border border-border bg-background p-3">
                <div class="text-xs font-medium text-muted-foreground">{{ t('admin.orders.fulfillmentHistory') }}</div>
                <p class="mt-1 text-[11px] text-muted-foreground">{{ t('admin.orders.fulfillmentHistoryHint') }}</p>
                <div v-if="revisionsLoading" class="mt-3 h-16 animate-pulse rounded-md bg-muted/40"></div>
                <p v-else-if="revisions.length === 0" class="mt-3 text-xs text-muted-foreground">{{ t('admin.orders.fulfillmentHistoryEmpty') }}</p>
                <div v-else class="mt-3 max-h-72 space-y-2 overflow-auto">
                  <details v-for="revision in revisions" :key="revision.id" class="rounded-md border border-border bg-muted/20 p-2">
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
              <div v-if="fulfillmentError" class="mb-3 rounded-lg border border-danger-border bg-danger-bg p-3 text-sm text-danger-fg">
                {{ fulfillmentError }}
              </div>
              <div v-if="fulfillmentSuccess" class="mb-3 rounded-lg border border-status-ok-border bg-status-ok-bg p-3 text-sm text-status-ok-fg">
                {{ fulfillmentSuccess }}
              </div>
              <div class="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
                <Button type="button" variant="outline" size="sm" class="w-full sm:w-auto" @click="resetForm">
                  {{ t('admin.common.reset') }}
                </Button>
                <Button type="submit" size="sm" class="w-full sm:w-auto" :disabled="fulfillmentSubmitting || templatesLoading">
                  {{ fulfillmentSubmitting
                    ? (isEdit ? t('admin.orders.fulfillmentUpdating') : t('admin.orders.fulfillmentSubmitting'))
                    : (isEdit ? t('admin.orders.fulfillmentUpdate') : t('admin.orders.fulfillmentSubmit')) }}
                </Button>
              </div>
            </div>
          </form>
        </div>
      </div>
    </DialogScrollContent>
  </Dialog>
</template>
